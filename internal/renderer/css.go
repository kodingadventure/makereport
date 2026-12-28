package renderer

import (
	"fmt"
	"strings"
)

// documentFontCSS emits the body-level font rules derived from document font settings.
// FontID is treated as a CSS font-family value (makereport has no font asset service).
func documentFontCSS(settings *DocumentFontSettings) string {
	fontSize := "11pt"
	if settings != nil && settings.FontSize != "" {
		fontSize = settings.FontSize
	}

	var parts []string
	parts = append(parts, fmt.Sprintf("font-size: %s", fontSize))

	if settings != nil {
		if settings.FontWeight != "" {
			parts = append(parts, "font-weight: "+settings.FontWeight)
		}
		if settings.FontStyle != "" {
			parts = append(parts, "font-style: "+settings.FontStyle)
		}
		if settings.TextDecoration != "" {
			parts = append(parts, "text-decoration: "+settings.TextDecoration)
		}
		if settings.Color != "" {
			parts = append(parts, "color: "+settings.Color)
		}
	}

	fontFamily := "Arial, Helvetica, sans-serif"
	if settings != nil && settings.FontID != "" {
		fontFamily = settings.FontID
	}

	return fmt.Sprintf("body { font-family: %s; %s; }\n", fontFamily, strings.Join(parts, "; "))
}

// BuildFullCSS compiles all CSS rules for a complete document: page setup, base
// styles, document font, header/footer positioning, sections, fields, rows/columns,
// tables, pagination utilities, and misc elements. It is the shared CSS pipeline
// used by both structured and raw render modes. fontFaces is the set of already-
// resolved @font-face rules to emit — every registered Font, present faces only
// (ADR 0002); the caller passes nil/empty when no FontStorage is wired.
func BuildFullCSS(layout LayoutConfig, fontFaces []FontFaceRule) string {
	css := pageCSS(layout) +
		baseCSS() +
		FontFaceCSS(fontFaces) +
		documentFontCSS(layout.Font) +
		headerFooterCSS(layout)
	if !layout.DisableBuiltInStyles {
		css += sectionCSS() + fieldCSS() + rowColumnCSS() + tableCSS()
	}
	css += paginationCSS()
	if !layout.DisableBuiltInStyles {
		css += miscCSS()
	}
	return css
}

// splitMarginShorthand expands a 1/2/3/4-value CSS margin/padding shorthand
// string into explicit top/right/bottom/left values, following standard CSS
// shorthand expansion rules. Malformed input (wrong token count) falls back
// to all-zero sides.
func splitMarginShorthand(value string) (top, right, bottom, left string) {
	tokens := strings.Fields(value)
	switch len(tokens) {
	case 1:
		top, right, bottom, left = tokens[0], tokens[0], tokens[0], tokens[0]
	case 2:
		top, bottom = tokens[0], tokens[0]
		right, left = tokens[1], tokens[1]
	case 3:
		top = tokens[0]
		right, left = tokens[1], tokens[1]
		bottom = tokens[2]
	case 4:
		top, right, bottom, left = tokens[0], tokens[1], tokens[2], tokens[3]
	default:
		top, right, bottom, left = "0", "0", "0", "0"
	}
	return
}

// pageCSS emits the @page rules. Header/footer positioning uses edge boxes
// (@top-left/@bottom-left), not "-corner" boxes: a corner box's width is
// fixed to the page margin, too narrow to hold header/footer content plus
// a continuation notice without silently overflowing. Edge boxes claim the
// full row since no top-center/top-right (etc.) box is ever defined here.
// Each box refers to exactly one running element: Fagus rejects two element()
// values in one content property. A continuation notice therefore gets a
// running element of its own that holds header and notice together — see
// ContinuationCSS.
//
// @top-left/@bottom-left get an explicit vertical-align: the margin box's
// height is always exactly the page's margin-top/margin-bottom — there's no
// way to grow it to fit taller content — and the CSS default is to vertically
// *center* content within that box. Header content is anchored to the top and
// footer content to the bottom, so that both sit flush to their page edge as
// report headers and footers conventionally do.
//
// The alignment only applies to content that fits. Fagus lays taller content
// out from the top of the box downward. A header then runs into the body; a
// footer would run off the page, so headerFooterCSS moves it up.
//
// size holds the lengths themselves: Fagus ignores a size that uses var(), with
// no warning, and prints A4. The --page-width and --page-height properties stay
// for template CSS.
func pageCSS(layout LayoutConfig) string {
	layout.Unwrap()
	pageWidth, pageHeight := pageSizePixels("A4")
	pageMargin := "20mm 15mm"

	if layout.Page != nil {
		// One length alone would be a valid size: a square page.
		if strings.TrimSpace(layout.Page.Width) != "" && strings.TrimSpace(layout.Page.Height) != "" {
			pageWidth = layout.Page.Width
			pageHeight = layout.Page.Height
		}
		if layout.Page.Margin != "" {
			pageMargin = layout.Page.Margin
		}
	}

	marginTop, marginRight, marginBottom, marginLeft := splitMarginShorthand(pageMargin)

	return fmt.Sprintf(`
:root {
  --page-width: %s;
  --page-height: %s;
  --page-margin-top: %s;
  --page-margin-right: %s;
  --page-margin-bottom: %s;
  --page-margin-left: %s;
}

/* Page Setup for printing */
@page {
  bleed: 0;
  size: %s %s;
  margin: %s;

  /* Header and footer positioning — see the pageCSS doc comment. */
  @top-left {
    vertical-align: top;
    content: element(page-header);
  }
  @bottom-left {
    vertical-align: bottom;
    content: element(page-footer);
  }
}
`, pageWidth, pageHeight, marginTop, marginRight, marginBottom, marginLeft,
		pageWidth, pageHeight, pageMargin)
}

// baseCSS returns the document reset.
//
// In print, body keeps 1px free on the right. The content area is rarely a
// whole number of pixels wide (A4 with 15mm margins: 680.3px). Fagus, like
// Chrome, snaps the right border of a full-width table to the next whole pixel
// and clips it at the content edge, which leaves a hairline.
func baseCSS() string {
	return `
/* Base document styles */
* {
  box-sizing: border-box;
}

body {
  margin: 0;
  padding: 0;
}

@media print {
  body {
    padding-right: 1px;
  }
}

/* Report container */
#report-preview-content {
  width: 100%;
}
`
}

// headerMarginCSS returns the CSS declarations positioning a header/footer
// running element's content, given an optional override shorthand.
//
// The @top-left/@bottom-left page margin box (see pageCSS) is already
// positioned and sized to match the page's content box: the corner boxes take
// the page's margin-left/margin-right width, leaving the edge box's own
// containing width equal to the content area (verified with Fagus: with no CSS
// on .header/.footer at all, it lines up with, and wraps at the same width as,
// the body content).
//
// So left/right overrides can't be applied as padding — padding only ever
// pushes content further *in* from that already-aligned position, it can
// never reach the true page edge (e.g. overriding to "0" would still land at
// the page margin, not at 0). Overrides are absolute distances from the
// physical page edge instead: margin-left/margin-right of
// calc(override - page-margin) cancels the box's inherent inset and
// re-expresses it in page-edge-relative terms — override 0 becomes
// calc(0 - 20mm) = -20mm, which pulls flush to the true left edge; override
// equal to the page margin becomes 0, i.e. today's default. Top/bottom have
// no such inherent inset — the box already spans the full page-margin-top/
// bottom strip from the true page edge — so they stay literal padding
// within that strip.
func headerMarginCSS(override string) string {
	if override == "" {
		return ""
	}
	top, right, bottom, left := splitMarginShorthand(override)
	return fmt.Sprintf("padding-top: %s; padding-bottom: %s; ", top, bottom) +
		fmt.Sprintf("margin-left: calc(%s - var(--page-margin-left)); ", left) +
		fmt.Sprintf("margin-right: calc(%s - var(--page-margin-right));", right)
}

// headerFooterCSS positions .header/.footer as running elements.
//
// The transform moves a footer taller than the bottom margin up by the excess,
// into the body, so that its last lines are not lost below the page edge (see
// pageCSS). 100% is the footer's own height, so a footer that fits stays put.
// Browsers do not support running elements: in the preview the footer is an
// ordinary block that must not move.
func headerFooterCSS(layout LayoutConfig) string {
	return fmt.Sprintf(`
/* Header and footer positioning */
.header {
  position: running(page-header);
  %s
}

.footer {
  position: running(page-footer);
  %s
}

@supports (position: running(page-footer)) {
  .footer {
    transform: translateY(min(0px, calc(var(--page-margin-bottom) - 100%%)));
  }
}
`, headerMarginCSS(layout.HeaderMargin), headerMarginCSS(layout.FooterMargin))
}

// ContinuationClass is the class of the div that repeats side ("header" or
// "footer") together with its continuation notice, from page 2 onward.
func ContinuationClass(side string) string { return "page-" + side + "-next" }

// ContinuationCSS makes every page but the first show the running element of
// ContinuationClass(side) instead of the plain header or footer. It follows
// BuildFullCSS, and only when that div exists: a box that refers to a missing
// running element stays empty.
//
// The notice needs a second running element name. Naming both variants alike
// does not hide the notice on page 1: same-named running elements resolve by
// page position, not by source order. The div also carries the side's own
// class, so template CSS for it applies; the two-class selector outranks the
// position that class sets.
func ContinuationCSS(side string) string {
	box := "@top-left"
	if side == "footer" {
		box = "@bottom-left"
	}
	next := ContinuationClass(side)
	return fmt.Sprintf(`
@page {
  %[1]s { content: element(%[3]s); }
}

@page :first {
  %[1]s { content: element(page-%[2]s); }
}

.%[2]s.%[3]s {
  position: running(%[3]s);
}
`, box, side, next)
}

func sectionCSS() string {
	return `
/* Section styles */
.section {
  page-break-inside: avoid;
}

.section-label {
  font-weight: bold;
  margin-bottom: 6pt;
  page-break-after: avoid;
}
`
}

func fieldCSS() string {
	return `
/* Field styles */
.field {
  display: flex;
  gap: 8px;
  margin-bottom: 4pt;
  page-break-inside: avoid;
}

.field-label {
  font-weight: bold;
  min-width: 120pt;
}

.field-value {
  word-wrap: break-word;
}

.field.stacked {
  flex-direction: column;
  gap: 2pt;
}

.field.stacked .field-label {
  min-width: auto;
  margin-bottom: 2pt;
}
`
}

//nolint:funlen
func rowColumnCSS() string {
	return `
/* Row/Column layouts */
.row,
.column {
  display: flex;
  page-break-inside: avoid;
}

.column {
  flex-direction: column;
}

.row.align-start,
.column.align-start {
  align-items: flex-start;
}

.row.align-center,
.column.align-center {
  align-items: center;
}

.row.align-end,
.column.align-end {
  align-items: flex-end;
}

.row.align-stretch,
.column.align-stretch {
  align-items: stretch;
}

.row.justify-start,
.column.justify-start {
  justify-content: flex-start;
}

.row.justify-center,
.column.justify-center {
  justify-content: center;
}

.row.justify-end,
.column.justify-end {
  justify-content: flex-end;
}

.row.justify-space-between,
.column.justify-space-between {
  justify-content: space-between;
}

.row.justify-space-around,
.column.justify-space-around {
  justify-content: space-around;
}

.row.justify-space-evenly,
.column.justify-space-evenly {
  justify-content: space-evenly;
}

.row .col {
  flex: 0 1 auto;
}

.row.gap-xs,
.column.gap-xs {
  gap: 4px;
}

.row.gap-sm,
.column.gap-sm {
  gap: 8px;
}

.row.gap-md,
.column.gap-md {
  gap: 16px;
}

.row.gap-none,
.column.gap-none {
  gap: 0;
}

.row.gap-lg,
.column.gap-lg {
  gap: 24px;
}

.row.gap-xl,
.column.gap-xl {
  gap: 32px;
}
`
}

func tableCSS() string {
	return `
/* Table styles */
table {
  width: 100%;
  border-collapse: collapse;
  page-break-inside: auto;
  margin: 0;
}

table tr {
  page-break-inside: avoid;
  page-break-after: auto;
}

thead {
  display: table-header-group;
}

tbody {
  display: table-row-group;
}

th, td {
  border: 1pt solid #333;
  text-align: left;
  word-wrap: break-word;
}

th {
  font-weight: bold;
  text-align: center;
}

td {
  vertical-align: top;
}
`
}

func paginationCSS() string {
	return `
/* Pagination utilities */
/* Page number element - uses CSS counters for page numbering.
   One class per token, so header, footer and body tokens never collide. */
.page-number {
  white-space: nowrap;
}

.pn-raw-page::after { content: counter(page); }
.pn-raw-total::after { content: counter(pages); }

/* A screen preview is one long page: "1 of 1". PDFs use print media. */
@media screen {
  html {
    counter-reset: page 1 pages 1;
  }
}

.page-break {
  page-break-after: always;
}

.page-break-before {
  page-break-before: always;
}

.avoid-break {
  page-break-inside: avoid;
}
`
}

func miscCSS() string {
	return `
/* Dividers and custom elements */
hr {
  border: none;
  border-top: 1pt solid #999;
  margin: 12pt 0;
  page-break-after: avoid;
}

/* Paragraph text */
p {
  margin: 0;
}

/* Span and inline text */
span {
  word-wrap: break-word;
}

/* Utility for empty state */
.empty-state {
  font-style: italic;
  padding: 12pt;
}
`
}
