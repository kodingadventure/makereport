package makereport

import (
	"html"
	"net/url"
	"strings"

	"github.com/kodingadventure/makereport/internal/pdf"
)

// previewCSP builds the Content-Security-Policy applied to preview HTML.
// Scripts, frames and connections are denied outright; images, fonts and
// styles may load from data: URIs, the absolute baseURL origin and the
// allowed hosts. Only the preview endpoint response carries it — the public
// RenderHTML output is left untouched.
func previewCSP(baseURL string, hosts []string) string {
	var sources []string
	if origin := absoluteOrigin(baseURL); origin != "" {
		sources = append(sources, origin)
	}
	for _, h := range hosts {
		if !strings.Contains(h, ":") {
			h += ":*"
		}
		sources = append(sources, "http://"+h, "https://"+h)
	}
	directive := func(name string, extra ...string) string {
		return strings.Join(append(append([]string{name}, extra...), sources...), " ")
	}
	return strings.Join([]string{
		"default-src 'none'",
		directive("img-src", "data:"),
		directive("font-src", "data:"),
		directive("style-src", "'unsafe-inline'"),
	}, "; ")
}

// absoluteOrigin returns scheme://host[:port] for an absolute baseURL, or "".
func absoluteOrigin(baseURL string) string {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// previewPolicy is the fetch policy used to flag blocked URLs in a preview:
// the allowed hosts plus the baseURL host (assets and fonts are served from
// there in preview mode).
func previewPolicy(baseURL string, hosts []string) pdf.FetchPolicy {
	allowed := append([]string(nil), hosts...)
	if u, err := url.Parse(baseURL); err == nil && u.Scheme != "" && u.Host != "" {
		allowed = append(allowed, strings.ToLower(u.Host))
	}
	return pdf.FetchPolicy{AllowedHosts: allowed}
}

// injectPreviewCSP inserts the CSP meta tag right after the first <head>.
func injectPreviewCSP(doc, csp string) string {
	const head = "<head>"
	i := strings.Index(doc, head)
	if i < 0 {
		return doc
	}
	i += len(head)
	meta := `<meta http-equiv="Content-Security-Policy" content="` + html.EscapeString(csp) + `">`
	return doc[:i] + meta + doc[i:]
}

// findBlockedURLs lists URLs referenced by the document that p does not
// allow, deduplicated in first-seen order. Detection is regex best-effort and
// lives in pdf.ScanRefs: src=, <link href=>, SVG <image href=>, srcset=, CSS
// url(...) and @import. Fragments and <a href> are ignored.
func findBlockedURLs(doc string, p pdf.FetchPolicy) []string {
	seen := map[string]bool{}
	var blocked []string
	for _, ref := range pdf.ScanRefs(doc) {
		u := strings.TrimSpace(html.UnescapeString(ref.Raw))
		if u == "" || strings.HasPrefix(u, "#") || seen[u] {
			continue
		}
		seen[u] = true
		if !p.Allows(u) {
			blocked = append(blocked, u)
		}
	}
	return blocked
}
