package makereport

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
)

// The designer widget is built by Vite into frontend/build and
// embedded at compile time as a single self-contained IIFE bundle
// (widget.js, CSS inlined) — the mount path (SetBasePath) is a runtime
// choice, not a build-time one, since one build is shared by every
// consumer of this library.
//
//go:embed frontend/build
var embeddedUI embed.FS

// serveUI mounts widget.js (the only embedded frontend artifact) and a
// thin Go-generated HTML shell that loads it and mounts
// <makereport-designer> full-bleed. Both responses are computed once here,
// at Handler time — basePath is fixed for the Engine's
// lifetime (set via SetBasePath before Handler is called), not a
// per-request variable.
func (e *Engine) serveUI(mux *http.ServeMux) {
	uiFS, err := fs.Sub(embeddedUI, "frontend/build")
	if err != nil {
		return
	}
	raw, err := fs.ReadFile(uiFS, "widget.js")
	if err != nil {
		return
	}

	widgetJS := prefixBasePath(raw, e.basePath)
	shellHTML := []byte(buildShellHTML(e.basePath))

	mux.HandleFunc("GET "+e.basePath+"/widget.js", func(w http.ResponseWriter, _ *http.Request) {
		writeBytes(w, "application/javascript; charset=utf-8", widgetJS)
	})

	shell := func(w http.ResponseWriter, _ *http.Request) {
		writeBytes(w, "text/html; charset=utf-8", shellHTML)
	}
	mux.HandleFunc("GET "+e.basePath+"/", shell)
	if e.basePath != "" {
		// Without this ServeMux answers {basePath} with a 301 to {basePath}/.
		mux.HandleFunc("GET "+e.basePath, shell)
	}
}

// prefixBasePath prepends a window.__MAKEREPORT_BASE_PATH__ assignment onto
// the bundled widget IIFE — same mechanism as the old index.html
// injection, now applied to widget.js since it's the only served
// artifact. frontend/src/api/client.ts reads this global unchanged.
func prefixBasePath(js []byte, basePath string) []byte {
	prefix := fmt.Appendf(nil, `window.__MAKEREPORT_BASE_PATH__=%q;`, basePath)
	return append(prefix, js...)
}

// buildShellHTML is the full-page fallback for a consumer who navigates
// directly to {basePath} rather than embedding <MakeReportDesigner/> in
// their own React tree. It is NOT built by Vite — its only job is to
// load widget.js, mount the custom element full-bleed, and have the browser
// ask before it leaves unsaved changes (an embedding app does that itself).
func buildShellHTML(basePath string) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>MakeReport Designer</title>
<style>html,body{margin:0;height:100%%}</style>
</head>
<body>
<script src="%s/widget.js"></script>
<makereport-designer style="display:block;height:100vh"></makereport-designer>
<script>
let dirty = false;
addEventListener("makereport:dirty-change", (e) => { dirty = e.detail.dirty; });
addEventListener("beforeunload", (e) => { if (dirty) e.preventDefault(); });
</script>
</body>
</html>`, basePath)
}
