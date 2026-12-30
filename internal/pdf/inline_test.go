package pdf

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// reply is a canned response of the fake server.
type reply struct {
	status int // 0 = 200
	ctype  string
	body   string
	header map[string]string
}

type fakeServer struct {
	*httptest.Server
	mu   sync.Mutex
	hits map[string]int
}

func newFakeServer(t *testing.T, routes map[string]reply) *fakeServer {
	t.Helper()
	fs := &fakeServer{hits: map[string]int{}}
	fs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fs.mu.Lock()
		fs.hits[r.URL.Path]++
		fs.mu.Unlock()
		rep, ok := routes[r.URL.RequestURI()]
		if !ok {
			rep, ok = routes[r.URL.Path]
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		for k, v := range rep.header {
			w.Header().Set(k, v)
		}
		if rep.ctype != "" {
			w.Header().Set("Content-Type", rep.ctype)
		} else {
			w.Header()["Content-Type"] = nil // no header, and no server-side sniffing either
		}
		if rep.status != 0 {
			w.WriteHeader(rep.status)
		}
		_, _ = w.Write([]byte(rep.body))
	}))
	t.Cleanup(fs.Close)
	return fs
}

func (fs *fakeServer) hitCount(path string) int {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return fs.hits[path]
}

func (fs *fakeServer) host() string { return strings.TrimPrefix(fs.URL, "http://") }

func (fs *fakeServer) policy() FetchPolicy { return FetchPolicy{AllowedHosts: []string{fs.host()}} }

func inline(t *testing.T, doc string, p FetchPolicy, l FetchLimits) string {
	t.Helper()
	out, err := InlineResources(context.Background(), []byte(doc), p, InlineOptions{FetchLimits: l})
	if err != nil {
		t.Fatalf("InlineResources: %v", err)
	}
	return string(out)
}

// decodeDataURI splits a data: URI into its MIME type and decoded body.
func decodeDataURI(t *testing.T, uri string) (string, string) {
	t.Helper()
	rest, ok := strings.CutPrefix(uri, "data:")
	if !ok {
		t.Fatalf("not a data URI: %.80s", uri)
	}
	meta, payload, ok := strings.Cut(rest, ",")
	if !ok || !strings.HasSuffix(meta, ";base64") {
		t.Fatalf("not a base64 data URI: %.80s", uri)
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("bad base64: %v (%.100s)", err, uri)
	}
	return strings.TrimSuffix(meta, ";base64"), string(raw)
}

var dataURIRe = regexp.MustCompile(`data:[\w/+.;-]+,[A-Za-z0-9+/=]*`)

func dataURIs(s string) []string { return dataURIRe.FindAllString(s, -1) }

func TestInlineAllowedHost(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{
		"/a.png":  {ctype: "image/png", body: "PNG"},
		"/b.svg":  {body: "<svg/>"},                 // MIME from extension
		"/c":      {body: "\x89PNG\r\n\x1a\n rest"}, // MIME sniffed
		"/d.css":  {ctype: "text/css; charset=utf-8", body: "a{}"},
		"/e.woff": {ctype: "", body: "wOFFdata"},
	})
	doc := `<img src="` + srv.URL + `/a.png"><img src='` + srv.URL + `/b.svg'><img src=` + srv.URL + `/c>` +
		`<link rel="stylesheet" href="` + srv.URL + `/d.css"><div style="background:url(` + srv.URL + `/e.woff)">`
	uris := dataURIs(inline(t, doc, srv.policy(), FetchLimits{}))
	wantMIME := []string{"image/png", "image/svg+xml", "image/png", "text/css", "font/woff"}
	if len(uris) != len(wantMIME) {
		t.Fatalf("got %d data URIs, want %d", len(uris), len(wantMIME))
	}
	for i, want := range wantMIME {
		if got, _ := decodeDataURI(t, uris[i]); got != want {
			t.Errorf("uri %d: MIME %q, want %q", i, got, want)
		}
	}
	if _, body := decodeDataURI(t, uris[0]); body != "PNG" {
		t.Errorf("body = %q", body)
	}
}

func TestInlineLeavesOtherHostsAndNonFetchable(t *testing.T) {
	allowed := newFakeServer(t, nil)
	other := newFakeServer(t, map[string]reply{"/x.png": {ctype: "image/png", body: "X"}})
	doc := `<img src="` + other.URL + `/x.png"><img src="data:image/png;base64,AAA"><img src="rel/a.png">` +
		`<img srcset="` + allowed.URL + `/s1.png 1x, ` + allowed.URL + `/s2.png 2x">`
	want := strings.Replace(doc, " srcset=", " data-srcset=", 1)
	if got := inline(t, doc, allowed.policy(), FetchLimits{}); got != want {
		t.Errorf("an address changed:\n%s", got)
	}
	if n := other.hitCount("/x.png"); n != 0 {
		t.Errorf("other host called %d times", n)
	}
	if allowed.hitCount("/s1.png")+allowed.hitCount("/s2.png") != 0 {
		t.Error("srcset candidates were fetched")
	}
}

func TestInlineDoesNotFollowRedirects(t *testing.T) {
	target := newFakeServer(t, map[string]reply{"/t.png": {ctype: "image/png", body: "T"}})
	srv := newFakeServer(t, map[string]reply{
		"/r.png": {status: http.StatusFound, header: map[string]string{"Location": target.URL + "/t.png"}},
	})
	doc := `<img src="` + srv.URL + `/r.png">`
	p := FetchPolicy{AllowedHosts: []string{srv.host(), target.host()}}
	if got := inline(t, doc, p, FetchLimits{}); got != doc {
		t.Errorf("document changed: %s", got)
	}
	if n := target.hitCount("/t.png"); n != 0 {
		t.Errorf("redirect target called %d times", n)
	}
}

func TestInlineNon200IsSkipped(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{"/gone.png": {status: http.StatusNotFound, body: "no"}})
	doc := `<img src="` + srv.URL + `/gone.png">`
	if got := inline(t, doc, srv.policy(), FetchLimits{}); got != doc {
		t.Errorf("document changed: %s", got)
	}
}

func TestInlineSkipsOversizedResource(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{
		"/big.png":   {ctype: "image/png", body: strings.Repeat("x", 100)},
		"/small.png": {ctype: "image/png", body: "tiny"},
	})
	doc := `<img src="` + srv.URL + `/big.png"><img src="` + srv.URL + `/small.png">`
	got := inline(t, doc, srv.policy(), FetchLimits{MaxResourceBytes: 10})
	if !strings.Contains(got, srv.URL+"/big.png") {
		t.Error("oversized resource was inlined")
	}
	if uris := dataURIs(got); len(uris) != 1 {
		t.Errorf("want only the small image inlined, got %d data URIs", len(uris))
	}
}

func TestInlineTotalBudget(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{
		"/1.png": {ctype: "image/png", body: strings.Repeat("a", 60)},
		"/2.png": {ctype: "image/png", body: strings.Repeat("b", 60)},
	})
	doc := `<img src="` + srv.URL + `/1.png"><img src="` + srv.URL + `/2.png">`
	got := inline(t, doc, srv.policy(), FetchLimits{MaxTotalBytes: 100})
	if len(dataURIs(got)) != 1 || !strings.Contains(got, srv.URL+"/2.png") {
		t.Errorf("want first inlined and second skipped: %s", got)
	}
}

func TestInlineDefaultsAndLimits(t *testing.T) {
	d := DefaultFetchLimits()
	if d.MaxResourceBytes != 10<<20 || d.MaxTotalBytes != 50<<20 || d.MaxCSSDepth != 5 || d.Timeout.Seconds() != 10 {
		t.Errorf("unexpected defaults: %+v", d)
	}
	got := FetchLimits{MaxResourceBytes: -1, MaxCSSDepth: 2}.withDefaults()
	if got.MaxResourceBytes != d.MaxResourceBytes || got.MaxCSSDepth != 2 || got.Timeout != d.Timeout {
		t.Errorf("withDefaults = %+v", got)
	}
	srv := newFakeServer(t, map[string]reply{"/a.png": {ctype: "image/png", body: strings.Repeat("x", 4096)}})
	doc := `<img src="` + srv.URL + `/a.png">`
	if got := inline(t, doc, srv.policy(), FetchLimits{}); len(dataURIs(got)) != 1 {
		t.Error("zero limits must use defaults, not block everything")
	}
}

func TestInlineNestedCSS(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{
		"/css/main.css": {ctype: "text/css", body: `@import "sub.css"; ` +
			`@font-face{font-family:"Brand";src:url(../fonts/brand.woff2) format("woff2")} body{font-family:Brand}`},
		"/css/sub.css":       {ctype: "text/css", body: `i{background:url(../img/a.png)}`},
		"/fonts/brand.woff2": {body: "FONT"},
		"/img/a.png":         {ctype: "image/png", body: "IMG"},
	})
	doc := `<link rel="stylesheet" href="` + srv.URL + `/css/main.css"><p style="font-family: Brand">x</p>`
	out := inline(t, doc, srv.policy(), FetchLimits{})
	uris := dataURIs(out)
	if len(uris) != 1 {
		t.Fatalf("want one top-level data URI, got %d: %s", len(uris), out)
	}
	mime, main := decodeDataURI(t, uris[0])
	if mime != "text/css" {
		t.Errorf("main MIME = %q", mime)
	}
	if strings.Contains(main, srv.URL) {
		t.Errorf("main.css still has remote URLs: %s", main)
	}
	nested := dataURIs(main)
	if len(nested) != 2 {
		t.Fatalf("want sub.css and the font nested, got %d: %s", len(nested), main)
	}
	if m, _ := decodeDataURI(t, nested[0]); m != "text/css" {
		t.Errorf("@import MIME = %q", m)
	}
	m, body := decodeDataURI(t, nested[1])
	if m != "font/woff2" || body != "FONT" {
		t.Errorf("font = %q %q", m, body)
	}
	_, sub := decodeDataURI(t, nested[0])
	if img := dataURIs(sub); len(img) != 1 || !strings.Contains(sub, "data:image/png") {
		t.Errorf("sub.css image not inlined: %s", sub)
	}
}

func TestInlineCSSCycleTerminates(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{
		"/a.css": {ctype: "text/css", body: `@import "b.css"; a{}`},
		"/b.css": {ctype: "text/css", body: `@import "a.css"; b{}`},
	})
	doc := `<link rel="stylesheet" href="` + srv.URL + `/a.css">`
	out := inline(t, doc, srv.policy(), FetchLimits{})
	if len(dataURIs(out)) != 1 {
		t.Errorf("a.css not inlined: %s", out)
	}
	if srv.hitCount("/a.css") != 1 || srv.hitCount("/b.css") != 1 {
		t.Errorf("hits a=%d b=%d, want 1 each", srv.hitCount("/a.css"), srv.hitCount("/b.css"))
	}
}

func TestInlineCSSDepthLimit(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{
		"/1.css": {ctype: "text/css", body: `@import "2.css";`},
		"/2.css": {ctype: "text/css", body: `@import "3.css";`},
		"/3.css": {ctype: "text/css", body: `@import "4.css";`},
		"/4.css": {ctype: "text/css", body: `b{}`},
	})
	doc := `<link rel="stylesheet" href="` + srv.URL + `/1.css">`
	out := inline(t, doc, srv.policy(), FetchLimits{MaxCSSDepth: 2})
	_, c1 := decodeDataURI(t, dataURIs(out)[0])
	_, c2 := decodeDataURI(t, dataURIs(c1)[0])
	if strings.Contains(c2, "data:") || !strings.Contains(c2, `"3.css"`) {
		t.Errorf("3.css must stay a plain URL beyond depth 2: %s", c2)
	}
	if srv.hitCount("/4.css") != 0 {
		t.Error("4.css was fetched beyond the depth limit")
	}
}

func TestInlineFileURL(t *testing.T) {
	dir := t.TempDir()
	okPath := filepath.Join(dir, "emitted.png")
	otherPath := filepath.Join(dir, "other.png")
	for _, p := range []string{okPath, otherPath} {
		if err := os.WriteFile(p, []byte("FILE"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	okURL := (&url.URL{Scheme: "file", Path: okPath}).String()
	otherURL := (&url.URL{Scheme: "file", Path: otherPath}).String()
	doc := `<img src="` + okURL + `"><img src="` + otherURL + `">`
	out := inline(t, doc, FetchPolicy{AllowedURLs: []string{okURL}}, FetchLimits{})
	if uris := dataURIs(out); len(uris) != 1 {
		t.Fatalf("want exactly the emitted file inlined: %s", out)
	} else if m, b := decodeDataURI(t, uris[0]); m != "image/png" || b != "FILE" {
		t.Errorf("got %q %q", m, b)
	}
	if !strings.Contains(out, otherURL) {
		t.Error("file URL outside AllowedURLs was changed")
	}
}

func TestInlineHidesFilePaths(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my assets")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	logo := filepath.Join(dir, "logo")
	if err := os.WriteFile(logo, []byte("FILE"), 0o600); err != nil {
		t.Fatal(err)
	}
	logoURL := (&url.URL{Scheme: "file", Path: logo}).String()
	goneURL := logoURL + "-2" // never written, so it cannot be inlined
	p := FetchPolicy{AllowedURLs: []string{logoURL, goneURL}}

	doc := `<img src="` + logoURL + `"><p>` + logoURL + `</p><a href="` + logoURL + `">x</a><img src="` + goneURL + `">`
	out := inline(t, doc, p, FetchLimits{})
	if len(dataURIs(out)) != 1 {
		t.Errorf("the image must still be inlined: %s", out)
	}
	if strings.Contains(out, "file:") || strings.Contains(out, "my%20assets") {
		t.Errorf("a server path is left in the document: %s", out)
	}
	for _, want := range []string{"<p>logo</p>", `<a href="logo">`, `<img src="logo-2">`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}

func TestInlineUnescapesEntities(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{"/q.png?a=1&b=2": {ctype: "image/png", body: "Q"}})
	doc := `<img src="` + srv.URL + `/q.png?a=1&amp;b=2">`
	out := inline(t, doc, srv.policy(), FetchLimits{})
	if uris := dataURIs(out); len(uris) != 1 {
		t.Errorf("entity URL not fetched: %s", out)
	}
}

func TestInlineCancelledContext(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{"/a.png": {ctype: "image/png", body: "A"}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := InlineResources(ctx, []byte(`<img src="`+srv.URL+`/a.png">`), srv.policy(), InlineOptions{})
	if err == nil {
		t.Fatal("want an error for a cancelled context")
	}
	if srv.hitCount("/a.png") != 0 {
		t.Error("server called despite cancelled context")
	}
}

func TestInlineFetchedOncePerRender(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{"/a.png": {ctype: "image/png", body: "A"}})
	doc := `<img src="` + srv.URL + `/a.png"><img src="` + srv.URL + `/a.png">`
	out := inline(t, doc, srv.policy(), FetchLimits{})
	if len(dataURIs(out)) != 2 || srv.hitCount("/a.png") != 1 {
		t.Errorf("uris=%d hits=%d", len(dataURIs(out)), srv.hitCount("/a.png"))
	}
}

func fontDoc(srv *fakeServer, usage string) string {
	return `<style>@font-face{font-family:"Used Font";src:url(` + srv.URL + `/used.woff2)}` +
		`@font-face{font-family:'Spare';src:url(` + srv.URL + `/spare.woff2)}</style>` + usage
}

func fontServer(t *testing.T) *fakeServer {
	return newFakeServer(t, map[string]reply{
		"/used.woff2":  {body: "USED"},
		"/spare.woff2": {body: "SPARE"},
	})
}

func TestInlineOnlyUsedFontViaStyleAttr(t *testing.T) {
	srv := fontServer(t)
	doc := fontDoc(srv, `<p style="font-family: 'used font', serif">x</p>`)
	out := inline(t, doc, srv.policy(), FetchLimits{})
	if len(dataURIs(out)) != 1 || strings.Contains(out, srv.URL+"/used.woff2") {
		t.Errorf("used font not inlined: %s", out)
	}
	if !strings.Contains(out, srv.URL+"/spare.woff2") || !strings.Contains(out, "@font-face{font-family:'Spare'") {
		t.Errorf("unused font-face must stay untouched: %s", out)
	}
	if srv.hitCount("/spare.woff2") != 0 {
		t.Error("unused font was fetched")
	}
}

func TestInlineOnlyUsedFontViaShorthand(t *testing.T) {
	srv := fontServer(t)
	doc := fontDoc(srv, `<style>h1{font: bold 12px/1.4 "Spare", sans-serif}</style>`)
	out := inline(t, doc, srv.policy(), FetchLimits{})
	if !strings.Contains(out, srv.URL+"/used.woff2") || strings.Contains(out, srv.URL+"/spare.woff2") {
		t.Errorf("want only Spare inlined: %s", out)
	}
	if srv.hitCount("/used.woff2") != 0 {
		t.Error("unused font was fetched")
	}
}

func TestInlineFontUsedInFetchedCSS(t *testing.T) {
	srv := newFakeServer(t, map[string]reply{
		"/site.css":    {ctype: "text/css", body: `body{font-family:Spare}`},
		"/used.woff2":  {body: "USED"},
		"/spare.woff2": {body: "SPARE"},
	})
	doc := fontDoc(srv, `<link rel="stylesheet" href="`+srv.URL+`/site.css">`)
	out := inline(t, doc, srv.policy(), FetchLimits{})
	if strings.Contains(out, srv.URL+"/spare.woff2") || !strings.Contains(out, srv.URL+"/used.woff2") {
		t.Errorf("want only Spare inlined: %s", out)
	}
}

func TestInlineFontFaceFamilyDoesNotCountAsUse(t *testing.T) {
	srv := fontServer(t)
	doc := fontDoc(srv, "")
	if got := inline(t, doc, srv.policy(), FetchLimits{}); got != doc {
		t.Errorf("no font is used, document must not change: %s", got)
	}
}

func TestInlineRenamesSrcset(t *testing.T) {
	cases := map[string]struct{ doc, want string }{
		"img with src": {
			`<img src="a.png" srcset="b.png 1x, c.png 2x">`,
			`<img src="a.png" data-srcset="b.png 1x, c.png 2x">`,
		},
		"picture": {
			`<picture><source srcset='b.png' media="print"><img src="a.png"></picture>`,
			`<picture><source data-srcset='b.png' media="print"><img src="a.png"></picture>`,
		},
		"unquoted, upper case": {
			`<IMG SRC=a.png SRCSET = b.png>`,
			`<IMG SRC=a.png data-SRCSET = b.png>`,
		},
		"after values holding > and quotes": {
			`<img alt="a > b" title=it's srcset=b.png>`,
			`<img alt="a > b" title=it's data-srcset=b.png>`,
		},
		"other attributes and values": {
			`<img alt="set srcset=x" data-srcset="y">`,
			`<img alt="set srcset=x" data-srcset="y">`,
		},
		"CSS and text": {
			`<style>img[srcset="x"] { width: 1px }</style><p>srcset="x"</p>`,
			`<style>img[srcset="x"] { width: 1px }</style><p>srcset="x"</p>`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := inline(t, tc.doc, FetchPolicy{}, FetchLimits{}); got != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}
