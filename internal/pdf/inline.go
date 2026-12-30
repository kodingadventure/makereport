package pdf

import (
	"context"
	"encoding/base64"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// FetchLimits bounds resource fetching per render. A zero or negative value
// selects the default. The root package exposes it as PDFFetchLimits.
type FetchLimits struct {
	Timeout          time.Duration // per resource; default 10s
	MaxResourceBytes int64         // default 10 MiB; a larger resource is skipped
	MaxTotalBytes    int64         // default 50 MiB per render; once spent, the rest is skipped
	MaxCSSDepth      int           // default 5 levels of nested CSS
}

// DefaultFetchLimits returns the limits used for zero fields.
func DefaultFetchLimits() FetchLimits {
	return FetchLimits{
		Timeout:          10 * time.Second,
		MaxResourceBytes: 10 << 20,
		MaxTotalBytes:    50 << 20,
		MaxCSSDepth:      5,
	}
}

func (l FetchLimits) withDefaults() FetchLimits {
	d := DefaultFetchLimits()
	if l.Timeout > 0 {
		d.Timeout = l.Timeout
	}
	if l.MaxResourceBytes > 0 {
		d.MaxResourceBytes = l.MaxResourceBytes
	}
	if l.MaxTotalBytes > 0 {
		d.MaxTotalBytes = l.MaxTotalBytes
	}
	if l.MaxCSSDepth > 0 {
		d.MaxCSSDepth = l.MaxCSSDepth
	}
	return d
}

// InlineOptions configures InlineResources.
type InlineOptions struct {
	FetchLimits
	// HTTPClient is for tests. Nil means a client that never follows
	// redirects (a 3xx response is a failed fetch).
	HTTPClient *http.Client
}

// resource is the outcome of fetching one absolute URL.
type resource struct {
	body []byte
	mime string
	ok   bool
}

type inliner struct {
	ctx    context.Context
	policy FetchPolicy
	limits FetchLimits
	client *http.Client
	total  int64

	fetched map[string]*resource // one fetch per URL per render
	inlined map[string]string    // URL -> data: URI ("" = could not inline)
	active  map[string]bool      // CSS being inlined now (cycle guard)
	usage   []string             // normalized font-family / font values in the render
}

// InlineResources replaces every address p allows with a data: URI, so that a
// renderer that fetches nothing itself still shows images, stylesheets and
// fonts. Addresses that are blocked, relative, unknown to the scanner or that
// fail to load are left as they are. The srcset attributes of the document are
// renamed to data-srcset, so that images come from src. A file: URL from
// p.AllowedURLs that is still in the document afterwards, such as one printed as
// text, is cut to its file name. It returns an error only when ctx is cancelled.
func InlineResources(ctx context.Context, doc []byte, p FetchPolicy, o InlineOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	client := o.HTTPClient
	if client == nil {
		client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	in := &inliner{
		ctx: ctx, policy: p, limits: o.withDefaults(), client: client,
		fetched: map[string]*resource{}, inlined: map[string]string{}, active: map[string]bool{},
	}
	text := string(doc)
	in.gather(text, nil, true, 0, map[string]bool{})
	out := hideFilePaths(disableSrcset(in.rewrite(text, nil, true, 0)), p.AllowedURLs)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []byte(out), nil
}

// hideFilePaths cuts each file: URL in urls to its last path segment wherever
// doc still has it, so the PDF never shows where the server keeps its files.
// The engine could not load these URLs anyway.
func hideFilePaths(doc string, urls []string) string {
	var pairs []string
	for _, raw := range urls {
		if u, err := url.Parse(raw); err == nil && strings.EqualFold(u.Scheme, "file") {
			pairs = append(pairs, raw, path.Base(u.EscapedPath()))
		}
	}
	return strings.NewReplacer(pairs...).Replace(doc)
}

// resolve turns a scanned reference into an absolute URL the policy allows.
// base is the URL of the stylesheet the text came from (nil for the document).
func (in *inliner) resolve(r Ref, base *url.URL, isHTML bool) (*url.URL, bool) {
	if r.Kind == RefSrcset {
		return nil, false // a comma in a data: URI would break the candidate list
	}
	raw := r.Raw
	if isHTML {
		raw = html.UnescapeString(raw)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || raw[0] == '#' {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, false
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if u.Scheme == "" || strings.EqualFold(u.Scheme, "data") || !in.policy.Allows(u.String()) {
		return nil, false
	}
	return u, true
}

// gather fetches the stylesheets reachable from text and records every
// font-family / font declaration, so rewrite knows which @font-face to inline.
func (in *inliner) gather(text string, base *url.URL, isHTML bool, depth int, seen map[string]bool) {
	in.usage = append(in.usage, fontUsage(text)...)
	if depth+1 > in.limits.MaxCSSDepth {
		return
	}
	for _, r := range scan(text, isHTML) {
		if !r.Stylesheet {
			continue
		}
		u, ok := in.resolve(r, base, isHTML)
		if !ok || seen[u.String()] {
			continue
		}
		seen[u.String()] = true
		if res := in.fetch(u); res.ok {
			in.gather(string(res.body), u, false, depth+1, seen)
		}
	}
}

func scan(text string, isHTML bool) []Ref {
	if isHTML {
		return ScanRefs(text)
	}
	return ScanCSS(text)
}

// rewrite replaces the allowed references in text with data: URIs. depth is
// the CSS nesting level of text (0 for the document).
func (in *inliner) rewrite(text string, base *url.URL, isHTML bool, depth int) string {
	faces := fontFaces(text)
	var b strings.Builder
	cursor := 0
	for _, r := range scan(text, isHTML) {
		if r.Start < cursor || in.ctx.Err() != nil {
			continue
		}
		if r.Kind == RefCSS && !in.faceUsed(faces, r.Start) {
			continue
		}
		u, ok := in.resolve(r, base, isHTML)
		if !ok {
			continue
		}
		data, ok := in.inline(u, r.Stylesheet, depth+1)
		if !ok {
			continue
		}
		b.WriteString(text[cursor:r.Start])
		b.WriteString(data)
		cursor = r.End
	}
	b.WriteString(text[cursor:])
	return b.String()
}

// inline returns the data: URI for u, inlining nested CSS first.
func (in *inliner) inline(u *url.URL, sheet bool, depth int) (string, bool) {
	key := u.String()
	if v, ok := in.inlined[key]; ok {
		return v, v != ""
	}
	if in.active[key] {
		return "", false
	}
	res := in.fetch(u)
	if !res.ok {
		in.inlined[key] = ""
		return "", false
	}
	body := res.body
	if sheet || res.mime == "text/css" {
		if depth > in.limits.MaxCSSDepth {
			return "", false
		}
		in.active[key] = true
		body = []byte(in.rewrite(string(res.body), u, false, depth))
		delete(in.active, key)
	}
	data := "data:" + res.mime + ";base64," + base64.StdEncoding.EncodeToString(body)
	in.inlined[key] = data
	return data, true
}

// fetch loads u once per render. Failures are cached too.
func (in *inliner) fetch(u *url.URL) *resource {
	key := u.String()
	if r, ok := in.fetched[key]; ok {
		return r
	}
	r := &resource{}
	in.fetched[key] = r
	if in.ctx.Err() != nil {
		return r
	}
	var body []byte
	var header string
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		body, header = in.fetchHTTP(key)
	case "file":
		body = in.fetchFile(u)
	}
	if body == nil || in.total+int64(len(body)) > in.limits.MaxTotalBytes {
		return r
	}
	in.total += int64(len(body))
	r.body, r.mime, r.ok = body, detectMIME(header, u.Path, body), true
	return r
}

// fetchHTTP does a GET without following redirects; only a 200 counts.
func (in *inliner) fetchHTTP(rawURL string) ([]byte, string) {
	ctx, cancel := context.WithTimeout(in.ctx, in.limits.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, ""
	}
	resp, err := in.client.Do(req)
	if err != nil {
		return nil, ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, ""
	}
	body := in.readLimited(resp.Body)
	return body, resp.Header.Get("Content-Type")
}

// fetchFile reads a file: URL makereport itself emitted (the policy already
// matched it exactly).
func (in *inliner) fetchFile(u *url.URL) []byte {
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		return nil
	}
	p := u.Path
	if runtime.GOOS == "windows" && len(p) > 2 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	return in.readLimited(f)
}

// readLimited reads up to MaxResourceBytes+1 bytes to detect an oversized
// resource; it returns nil when the resource is too big or unreadable.
func (in *inliner) readLimited(r io.Reader) []byte {
	body, err := io.ReadAll(io.LimitReader(r, in.limits.MaxResourceBytes+1))
	if err != nil || int64(len(body)) > in.limits.MaxResourceBytes {
		return nil
	}
	if body == nil {
		body = []byte{}
	}
	return body
}

var extMIME = map[string]string{
	".woff2": "font/woff2",
	".woff":  "font/woff",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
}

// detectMIME picks the Content-Type header, then the extension, then a
// content sniff. Parameters such as charset are dropped.
func detectMIME(header, urlPath string, body []byte) string {
	candidates := []string{header, extMIME[strings.ToLower(path.Ext(urlPath))], mime.TypeByExtension(path.Ext(urlPath))}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if mt, _, err := mime.ParseMediaType(c); err == nil {
			return mt
		}
	}
	mt, _, _ := mime.ParseMediaType(http.DetectContentType(body))
	return mt
}

// fontFace is one @font-face block: its byte range and normalized family.
type fontFace struct {
	start, end int
	family     string
}

var (
	fontFaceRe   = regexp.MustCompile(`(?is)@font-face\s*\{[^}]*\}`)
	faceFamilyRe = regexp.MustCompile(`(?i)font-family\s*:\s*([^;}]*)`)
	fontDeclRe   = regexp.MustCompile(`(?i)(?:^|[^\w-])font(?:-family)?\s*:\s*([^;}{<>]*)`)
)

func fontFaces(text string) []fontFace {
	var faces []fontFace
	for _, loc := range fontFaceRe.FindAllStringIndex(text, -1) {
		f := fontFace{start: loc[0], end: loc[1]}
		if m := faceFamilyRe.FindStringSubmatch(text[loc[0]:loc[1]]); m != nil {
			f.family = normalizeFonts(html.UnescapeString(m[1]))
		}
		faces = append(faces, f)
	}
	return faces
}

// faceUsed reports whether pos lies outside every @font-face block, or in one
// whose family some declaration of the render uses.
func (in *inliner) faceUsed(faces []fontFace, pos int) bool {
	for _, f := range faces {
		if pos < f.start || pos >= f.end {
			continue
		}
		if strings.TrimSpace(f.family) == "" {
			return false
		}
		for _, v := range in.usage {
			if strings.Contains(v, f.family) {
				return true
			}
		}
		return false
	}
	return true
}

// fontUsage returns the normalized values of every font-family and font
// declaration in text, ignoring the declarations inside @font-face blocks.
func fontUsage(text string) []string {
	text = html.UnescapeString(fontFaceRe.ReplaceAllString(text, ""))
	var values []string
	for _, m := range fontDeclRe.FindAllStringSubmatch(text, -1) {
		values = append(values, normalizeFonts(m[1]))
	}
	return values
}

// normalizeFonts lowercases s, turns quotes and commas into spaces and
// collapses whitespace, padded with one space on each side so a family name
// matches as whole words.
func normalizeFonts(s string) string {
	s = strings.NewReplacer(`"`, " ", `'`, " ", ",", " ").Replace(strings.ToLower(s))
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	return " " + strings.Join(fields, " ") + " "
}
