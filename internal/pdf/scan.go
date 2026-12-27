package pdf

import (
	"regexp"
	"sort"
	"strings"
)

// RefKind says where in the document a URL reference was found.
type RefKind int

const (
	// RefAttr is an HTML attribute value: src=, <link href=>, SVG <image href=>.
	RefAttr RefKind = iota
	// RefCSS is a CSS url(...) or @import target.
	RefCSS
	// RefSrcset is one candidate URL of a srcset attribute.
	RefSrcset
)

// Ref is one URL occurrence in a document. Start and End are the byte range
// of the raw value (without quotes) in the scanned text.
type Ref struct {
	Start, End int
	Raw        string
	Kind       RefKind
	// Stylesheet marks targets that are CSS by position: <link rel=stylesheet>
	// and @import.
	Stylesheet bool
}

var (
	srcAttrRe    = regexp.MustCompile(`(?i)\bsrc\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	srcsetAttrRe = regexp.MustCompile(`(?i)\bsrcset\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	linkTagRe    = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	imageTagRe   = regexp.MustCompile(`(?i)<image\b[^>]*>`)
	relSheetRe   = regexp.MustCompile(`(?i)\brel\s*=\s*["']?[^"'>]*\bstylesheet\b`)
	hrefAttrRe   = regexp.MustCompile(`(?i)\bhref\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	cssURLRe     = regexp.MustCompile(`(?i)url\(\s*(?:"([^"]*)"|'([^']*)'|([^)\s]*))\s*\)`)
	cssImportRe  = regexp.MustCompile(`(?i)@import\s+(?:"([^"]*)"|'([^']*)')`)

	// srcsetTagRe matches the elements that take a srcset. A value may hold
	// ">" when quoted, and quotes when not.
	srcsetTagRe = regexp.MustCompile(
		`(?i)<(?:img|source)\b(?:=\s*(?:"[^"]*"|'[^']*'|[^\s>"'][^\s>]*)?|"[^"]*"|'[^']*'|[^>"'=])*>`)
	// tagAttrRe matches one attribute of a tag with its value, so that no match
	// starts inside a value.
	tagAttrRe = regexp.MustCompile(`[^\s"'<>/=]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+))?`)
)

// disableSrcset renames the srcset attribute of <img> and <source> to
// data-srcset, so that the engine uses src. Fagus picks a srcset candidate over
// src and shows no image when it is a URL, which it may not load.
func disableSrcset(doc string) string {
	return srcsetTagRe.ReplaceAllStringFunc(doc, func(tag string) string {
		return tagAttrRe.ReplaceAllStringFunc(tag, func(attr string) string {
			name, _, _ := strings.Cut(attr, "=")
			if strings.EqualFold(strings.TrimSpace(name), "srcset") {
				return "data-" + attr
			}
			return attr
		})
	})
}

// groupRange returns the byte range of the first non-empty capture group of a
// submatch index slice, or ok=false when every group is empty.
func groupRange(m []int) (start, end int, ok bool) {
	for i := 2; i+1 < len(m); i += 2 {
		if m[i] >= 0 && m[i+1] > m[i] {
			return m[i], m[i+1], true
		}
	}
	return 0, 0, false
}

// ScanRefs lists the URL references in an HTML document, ordered by position:
// src=, <link href=>, SVG <image href=/xlink:href=>, srcset candidates and
// CSS url(...) / @import anywhere in the text. Detection is regex
// best-effort. Fragments and <a href> are not special-cased here.
func ScanRefs(doc string) []Ref {
	var refs []Ref
	add := func(base int, text string, m []int, kind RefKind, sheet bool) {
		if s, e, ok := groupRange(m); ok {
			refs = append(refs, Ref{base + s, base + e, text[s:e], kind, sheet})
		}
	}
	for _, m := range srcAttrRe.FindAllStringSubmatchIndex(doc, -1) {
		add(0, doc, m, RefAttr, false)
	}
	for _, loc := range linkTagRe.FindAllStringIndex(doc, -1) {
		tag := doc[loc[0]:loc[1]]
		sheet := relSheetRe.MatchString(tag)
		for _, m := range hrefAttrRe.FindAllStringSubmatchIndex(tag, -1) {
			add(loc[0], tag, m, RefAttr, sheet)
		}
	}
	for _, loc := range imageTagRe.FindAllStringIndex(doc, -1) {
		tag := doc[loc[0]:loc[1]]
		for _, m := range hrefAttrRe.FindAllStringSubmatchIndex(tag, -1) {
			add(loc[0], tag, m, RefAttr, false)
		}
	}
	for _, m := range srcsetAttrRe.FindAllStringSubmatchIndex(doc, -1) {
		if s, e, ok := groupRange(m); ok {
			refs = append(refs, scanSrcset(doc, s, e)...)
		}
	}
	refs = append(refs, ScanCSS(doc)...)
	sort.SliceStable(refs, func(i, j int) bool { return refs[i].Start < refs[j].Start })
	return refs
}

// scanSrcset returns one RefSrcset per candidate URL in text[start:end].
func scanSrcset(text string, start, end int) []Ref {
	var refs []Ref
	pos := start
	for pos < end {
		next := strings.IndexByte(text[pos:end], ',')
		cand := end
		if next >= 0 {
			cand = pos + next
		}
		piece := text[pos:cand]
		lead := len(piece) - len(strings.TrimLeft(piece, " \t\r\n\f"))
		if fields := strings.Fields(piece); len(fields) > 0 {
			s := pos + lead
			refs = append(refs, Ref{s, s + len(fields[0]), fields[0], RefSrcset, false})
		}
		pos = cand + 1
	}
	return refs
}

// ScanCSS lists CSS url(...) and @import references in text, ordered by
// position. It is used on stylesheets and, through ScanRefs, on whole documents.
func ScanCSS(text string) []Ref {
	var refs []Ref
	for _, m := range cssURLRe.FindAllStringSubmatchIndex(text, -1) {
		if s, e, ok := groupRange(m); ok {
			refs = append(refs, Ref{s, e, text[s:e], RefCSS, followsImport(text, m[0])})
		}
	}
	for _, m := range cssImportRe.FindAllStringSubmatchIndex(text, -1) {
		if s, e, ok := groupRange(m); ok {
			refs = append(refs, Ref{s, e, text[s:e], RefCSS, true})
		}
	}
	sort.SliceStable(refs, func(i, j int) bool { return refs[i].Start < refs[j].Start })
	return refs
}

// followsImport reports whether the text right before pos ends with @import,
// which makes a url(...) at pos an import target.
func followsImport(text string, pos int) bool {
	from := max(0, pos-32)
	before := strings.TrimRight(text[from:pos], " \t\r\n\f")
	return strings.HasSuffix(strings.ToLower(before), "@import")
}
