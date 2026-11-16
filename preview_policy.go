package goweasy

import (
	"html"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/kodingadventure/goweasy/internal/pdf"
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

var (
	srcAttrRe    = regexp.MustCompile(`(?i)\bsrc\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	srcsetAttrRe = regexp.MustCompile(`(?i)\bsrcset\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	linkTagRe    = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	hrefAttrRe   = regexp.MustCompile(`(?i)\bhref\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	cssURLRe     = regexp.MustCompile(`(?i)url\(\s*(?:"([^"]*)"|'([^']*)'|([^)\s]*))\s*\)`)
	cssImportRe  = regexp.MustCompile(`(?i)@import\s+(?:"([^"]*)"|'([^']*)')`)
)

// firstIndexed returns the first non-empty capture group of a submatch
// index slice taken against s.
func firstIndexed(s string, m []int) string {
	for i := 2; i+1 < len(m); i += 2 {
		if m[i] >= 0 && m[i+1] > m[i] {
			return s[m[i]:m[i+1]]
		}
	}
	return ""
}

// findBlockedURLs lists URLs referenced by the document that p does not
// allow, deduplicated in first-seen order. Detection is regex best-effort:
// src=, <link href=>, srcset=, CSS url(...) and @import. Fragments and <a href>
// are ignored.
func findBlockedURLs(doc string, p pdf.FetchPolicy) []string {
	type hit struct {
		pos int
		url string
	}
	var hits []hit
	add := func(pos int, u string) { hits = append(hits, hit{pos, u}) }
	for _, m := range srcAttrRe.FindAllStringSubmatchIndex(doc, -1) {
		add(m[0], firstIndexed(doc, m))
	}
	for _, loc := range linkTagRe.FindAllStringIndex(doc, -1) {
		tag := doc[loc[0]:loc[1]]
		for _, m := range hrefAttrRe.FindAllStringSubmatchIndex(tag, -1) {
			add(loc[0]+m[0], firstIndexed(tag, m))
		}
	}
	for _, m := range srcsetAttrRe.FindAllStringSubmatchIndex(doc, -1) {
		for _, cand := range strings.Split(firstIndexed(doc, m), ",") {
			if fields := strings.Fields(cand); len(fields) > 0 {
				add(m[0], fields[0])
			}
		}
	}
	for _, m := range cssURLRe.FindAllStringSubmatchIndex(doc, -1) {
		add(m[0], firstIndexed(doc, m))
	}
	for _, m := range cssImportRe.FindAllStringSubmatchIndex(doc, -1) {
		add(m[0], firstIndexed(doc, m))
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].pos < hits[j].pos })
	found := make([]string, len(hits))
	for i, h := range hits {
		found[i] = h.url
	}

	seen := map[string]bool{}
	var blocked []string
	for _, raw := range found {
		u := strings.TrimSpace(html.UnescapeString(raw))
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
