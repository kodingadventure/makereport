package tests

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
)

// onePixelPNG returns a valid 1x1 PNG.
func onePixelPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))))
	return buf.Bytes()
}

// hitServer starts an httptest server that counts requests and serves a PNG.
func hitServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	img := onePixelPNG(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if filepath.Ext(r.URL.Path) == ".css" {
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("body { color: red; }"))
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(img)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func serverHost(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	return u.Host
}

func renderPDFRaw(t *testing.T, engine *makereport.Engine, html, css string) []byte {
	t.Helper()
	pdfBytes, err := engine.RenderPDF(context.Background(), &makereport.ReportConfig{RawHTML: html, RawCSS: css}, nil)
	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(pdfBytes, []byte("%PDF")))
	return pdfBytes
}

// skipWithoutPDFEngine skips a PDF test when there is no PDF engine. CI sets
// MAKEREPORT_REQUIRE_PDF_ENGINE=1 so a broken install fails instead of silently
// skipping every PDF test.
func skipWithoutPDFEngine(t *testing.T) {
	t.Helper()
	if pdfEngineAvailable() {
		return
	}
	if os.Getenv("MAKEREPORT_REQUIRE_PDF_ENGINE") == "1" {
		t.Fatal("no PDF engine available, but MAKEREPORT_REQUIRE_PDF_ENGINE=1")
	}
	t.Skip("no PDF engine available")
}

func TestPDFSecurity_FileAttachmentNotEmbedded(t *testing.T) {
	skipWithoutPDFEngine(t)
	secret := filepath.Join(t.TempDir(), "secret.txt")
	require.NoError(t, os.WriteFile(secret, []byte("TOP-SECRET-CONTENT"), 0o600))

	engine := makereport.New()
	pdfBytes := renderPDFRaw(t, engine, `<link rel="attachment" href="file://`+secret+`"><p>x</p>`, "")

	assert.False(t, bytes.Contains(pdfBytes, []byte("/EmbeddedFile")), "PDF must not embed the attachment")
}

func TestPDFSecurity_ImageBlockedWithoutAllowlist(t *testing.T) {
	skipWithoutPDFEngine(t)
	srv, hits := hitServer(t)

	engine := makereport.New()
	renderPDFRaw(t, engine, `<img src="`+srv.URL+`/a.png">`, "")

	assert.Equal(t, int32(0), hits.Load())
}

func TestPDFSecurity_StylesheetBlockedWithoutAllowlist(t *testing.T) {
	skipWithoutPDFEngine(t)

	// RawCSS is appended after the generated base CSS, where an @import is
	// invalid and silently ignored, so the import is placed in a <style>
	// element of the body to make the fetch actually reachable.
	cases := map[string]string{
		"style import":    `<style>@import url("%s/x.css");</style><p>x</p>`,
		"link stylesheet": `<link rel="stylesheet" href="%s/x.css"><p>x</p>`,
	}
	for name, tpl := range cases {
		t.Run(name, func(t *testing.T) {
			srv, hits := hitServer(t)
			engine := makereport.New()
			renderPDFRaw(t, engine, strings.ReplaceAll(tpl, "%s", srv.URL), "")

			assert.Equal(t, int32(0), hits.Load())
		})
	}
}

func TestPDFSecurity_HTTPAttachmentBlockedWithoutAllowlist(t *testing.T) {
	skipWithoutPDFEngine(t)
	srv, hits := hitServer(t)

	engine := makereport.New()
	renderPDFRaw(t, engine, `<link rel="attachment" href="`+srv.URL+`/leak"><p>x</p>`, "")

	assert.Equal(t, int32(0), hits.Load())
}

func TestPDFSecurity_AllowedHostIsFetched(t *testing.T) {
	skipWithoutPDFEngine(t)
	srv, hits := hitServer(t)

	engine := makereport.New()
	require.NoError(t, engine.SetAllowedHosts(serverHost(t, srv)))
	renderPDFRaw(t, engine, `<img src="`+srv.URL+`/a.png">`, "")

	assert.Equal(t, int32(1), hits.Load())
}

func TestPDFSecurity_RedirectToDisallowedHostNotFollowed(t *testing.T) {
	skipWithoutPDFEngine(t)
	srvB, hitsB := hitServer(t)
	var hitsA atomic.Int32
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsA.Add(1)
		http.Redirect(w, r, srvB.URL+"/a.png", http.StatusFound)
	}))
	t.Cleanup(srvA.Close)

	engine := makereport.New()
	require.NoError(t, engine.SetAllowedHosts(serverHost(t, srvA)))
	renderPDFRaw(t, engine, `<img src="`+srvA.URL+`/r.png">`, "")

	assert.Equal(t, int32(1), hitsA.Load(), "allowed host should be contacted")
	assert.Equal(t, int32(0), hitsB.Load(), "redirect target must not be fetched")
}

// imageObject matches an image in a PDF; engines differ in the space.
var imageObject = regexp.MustCompile(`/Subtype ?/Image`)

func newStorageWithImage(t *testing.T, engine *makereport.Engine, dir string) string {
	t.Helper()
	storage, err := makereport.NewLocalAssetStorage(dir)
	require.NoError(t, err)
	engine.SetAssetStorage(storage)
	_, err = storage.Create(context.Background(), "logo", "logo.png", "image/png", bytes.NewReader(onePixelPNG(t)))
	require.NoError(t, err)
	return "logo"
}

func TestPDFSecurity_OwnAssetRendersInPDF(t *testing.T) {
	skipWithoutPDFEngine(t)
	engine := makereport.New()
	id := newStorageWithImage(t, engine, t.TempDir())

	pdfBytes := renderPDFRaw(t, engine, `<img src="{{asset "`+id+`"}}">`, "")

	assert.Regexp(t, imageObject, string(pdfBytes), "PDF must contain the asset image")
}

// TestPDFSecurity_AssetAsTextHidesServerPath guards a template that prints
// {{asset}} as text: the PDF must not show where the server keeps its files.
func TestPDFSecurity_AssetAsTextHidesServerPath(t *testing.T) {
	skipWithoutPDFEngine(t)
	engine := makereport.New()
	id := newStorageWithImage(t, engine, t.TempDir())

	pdfBytes := renderPDFRaw(t, engine, `<p>{{asset "`+id+`"}}</p>`, "")

	text := strings.Join(extractPDFPageTexts(t, pdfBytes), "")
	assert.Contains(t, text, id)
	assert.NotContains(t, text, "file:")
	assert.NotContains(t, text, "/")
}

// TestPDFSecurity_ReshapedAssetHidesServerPath guards a template that changes
// the value of {{asset}} before printing it.
func TestPDFSecurity_ReshapedAssetHidesServerPath(t *testing.T) {
	skipWithoutPDFEngine(t)
	engine := makereport.New()
	dir := t.TempDir()
	id := newStorageWithImage(t, engine, dir)
	asset := `(asset "` + id + `")`

	pdfBytes := renderPDFRaw(t, engine,
		`<p>{{uppercase `+asset+`}}</p><p>{{substr `+asset+` 7 500}}</p>`, "")

	text := strings.ToLower(strings.Join(extractPDFPageTexts(t, pdfBytes), ""))
	assert.NotContains(t, text, "file:")
	assert.NotContains(t, text, strings.ToLower(filepath.Base(filepath.Dir(dir))))
}

func TestPDFSecurity_OwnAssetWithRelativeBaseDir(t *testing.T) {
	skipWithoutPDFEngine(t)
	t.Chdir(t.TempDir())
	engine := makereport.New()
	id := newStorageWithImage(t, engine, "assets")

	pdfBytes := renderPDFRaw(t, engine, `<img src="{{asset "`+id+`"}}">`, "")

	assert.Regexp(t, imageObject, string(pdfBytes), "PDF must contain the asset image")
}

// TestPDFSecurity_SrcsetImageUsesSrc guards images that list more sources: the
// engine may load no URL, so it must print the inlined src.
func TestPDFSecurity_SrcsetImageUsesSrc(t *testing.T) {
	skipWithoutPDFEngine(t)
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(onePixelPNG(t))
	const remote = "http://example.invalid/a.png"

	cases := map[string]string{
		"img":     `<img src="` + data + `" srcset="` + remote + ` 1x">`,
		"picture": `<picture><source srcset="` + remote + `"><img src="` + data + `"></picture>`,
	}
	for name, html := range cases {
		t.Run(name, func(t *testing.T) {
			pdfBytes := renderPDFRaw(t, makereport.New(), html, "")

			assert.Regexp(t, imageObject, string(pdfBytes), "PDF must contain the src image")
		})
	}
}
