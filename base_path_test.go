package makereport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRegisterRoutes_NoBasePath verifies that leaving the base path unset
// keeps routes exactly where they were before SetBasePath existed:
// API at /api/*, SPA catch-all at the root.
func TestRegisterRoutes_NoBasePath(t *testing.T) {
	engine := New()
	app := newTestApp(engine)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/data-sources", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /api/data-sources: expected 200, got %d", resp.StatusCode)
	}

	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/some/client/route", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /some/client/route: expected SPA fallback 200, got %d", resp.StatusCode)
	}
}

// TestSetBasePath_AddsMissingLeadingSlash verifies that a base path passed
// without a leading slash is normalized to one, so RegisterRoutes always
// mounts under absolute route patterns.
func TestSetBasePath_AddsMissingLeadingSlash(t *testing.T) {
	engine := New()
	engine.SetBasePath("designer")
	app := newTestApp(engine)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/designer/api/data-sources", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /designer/api/data-sources: expected 200, got %d", resp.StatusCode)
	}
}

// TestRegisterRoutes_WithBasePath verifies that setting a base path scopes
// both the API and the SPA catch-all under it, and does not swallow
// unrelated routes outside the prefix.
func TestRegisterRoutes_WithBasePath(t *testing.T) {
	engine := New()
	engine.SetBasePath("/designer")
	app := newTestApp(engine)

	// API reachable under the prefix.
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/designer/api/data-sources", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /designer/api/data-sources: expected 200, got %d", resp.StatusCode)
	}

	// API not reachable at the old unprefixed path.
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/api/data-sources", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode == http.StatusOK {
		t.Errorf("GET /api/data-sources: expected non-200 without prefix, got %d", resp.StatusCode)
	}

	// SPA served at the prefix root and at client-side routes under it.
	for _, path := range []string{"/designer", "/designer/", "/designer/some/client/route"} {
		resp, err = app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s: expected SPA fallback 200, got %d", path, resp.StatusCode)
		}
	}

	// An unrelated route (simulating a consumer's own app route) must not
	// be intercepted by the SPA catch-all.
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/foo", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET /foo: expected 404 (not intercepted by SPA), got %d", resp.StatusCode)
	}
}

// TestServeUI_PrefixesWidgetJSForBasePath verifies that widget.js — the
// only embedded frontend artifact — carries a window.__MAKEREPORT_BASE_PATH__
// assignment prefixed onto the bundled script for the configured base
// path, and that the full-page shell references widget.js under that
// same base path and mounts <makereport-designer>.
func TestServeUI_PrefixesWidgetJSForBasePath(t *testing.T) {
	engine := New()
	engine.SetBasePath("/designer")
	app := newTestApp(engine)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/designer/widget.js", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	js := string(body)
	if !strings.HasPrefix(js, `window.__MAKEREPORT_BASE_PATH__="/designer";`) {
		t.Errorf("expected widget.js prefixed with base path global, got: %.200s", js)
	}

	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/designer/", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	html := string(body)
	if !strings.Contains(html, `src="/designer/widget.js"`) {
		t.Errorf("expected shell to load widget.js under /designer, got: %s", html)
	}
	if !strings.Contains(html, "<makereport-designer") {
		t.Errorf("expected shell to mount <makereport-designer>, got: %s", html)
	}
}

// TestServeUI_NoBasePathServesRootWidgetJS verifies the root-mount
// (no SetBasePath) case: widget.js and the shell are served unprefixed,
// with an empty base path global.
func TestServeUI_NoBasePathServesRootWidgetJS(t *testing.T) {
	engine := New()
	app := newTestApp(engine)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/widget.js", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !strings.HasPrefix(string(body), `window.__MAKEREPORT_BASE_PATH__="";`) {
		t.Errorf("expected empty base path global, got: %.200s", string(body))
	}

	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !strings.Contains(string(body), `src="/widget.js"`) {
		t.Errorf("expected shell to load root widget.js, got: %s", string(body))
	}
}
