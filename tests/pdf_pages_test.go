package tests

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/ledongthuc/pdf"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
)

// extractPDFPageTexts renders a generated PDF's plain text per page. Assembled
// HTML string checks can't see what the engine's CSS running-element/paged-
// media machinery actually put on each page — a header/footer/continuation
// notice can look right in the HTML and still land on the wrong page (or no
// page) once paginated. This is the ground truth for that class of bug.
func extractPDFPageTexts(t *testing.T, pdfBytes []byte) []string {
	t.Helper()
	r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	require.NoError(t, err)

	pages := make([]string, r.NumPage())
	for i := 1; i <= r.NumPage(); i++ {
		text, err := r.Page(i).GetPlainText(nil)
		require.NoError(t, err)
		// A run break inside a line, such as the one around a page counter in
		// a Fagus PDF, reads as a newline.
		pages[i-1] = strings.ReplaceAll(text, "\n", "")
	}
	return pages
}

// TestRawModePDFContinuationNoticeAndFooterAcrossPages renders a real,
// multi-page PDF (not just assembled HTML) and inspects each page's actual
// text. It guards two bugs that only showed up in a real PDF:
// the {{#continuationNotice}} marker appearing on every page including the
// first (the running-element ordering trick didn't work — same-named running
// elements are resolved by page position, not source order), and the footer
// disappearing from every page except the last (raw mode wrote the footer's
// running-element div after the multi-page body, so its value wasn't
// established until the document's final page).
func TestRawModePDFContinuationNoticeAndFooterAcrossPages(t *testing.T) {
	skipWithoutPDFEngine(t)

	engine := makereport.New()

	const rowsPerPage = 10
	const totalRows = 25
	rows := make([]map[string]interface{}, 0, totalRows)
	for i := 1; i <= totalRows; i++ {
		rows = append(rows, map[string]interface{}{
			"line":      i,
			"pageBreak": i%rowsPerPage == 0 && i != totalRows,
		})
	}

	config := &makereport.ReportConfig{
		RawHeaderHTML: `<div class="hdr">Invoice` +
			`{{#continuationNotice}} (continued from previous page){{/continuationNotice}}</div>`,
		RawFooterHTML: `<div class="ftr">Page {{#page}} of {{#totalPages}}</div>`,
		RawHTML: `<table><tbody>` +
			`{{#each rows}}<tr><td>Line {{this.line}}</td></tr>` +
			`{{#if this.pageBreak}}</tbody></table><div class="page-break"></div><table><tbody>{{/if}}` +
			`{{/each}}</tbody></table>`,
		Layout: makereport.LayoutConfig{
			Page: &makereport.PageSettings{Size: "A4", Margin: "20mm 15mm"},
		},
	}

	pdfBytes, err := engine.RenderPDF(context.Background(), config, map[string]interface{}{"rows": rows})
	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(pdfBytes, []byte("%PDF")), "output should be a PDF document")

	pages := extractPDFPageTexts(t, pdfBytes)
	require.Greater(t, len(pages), 2, "fixture should force at least 3 pages")

	for i, text := range pages {
		pageNum := i + 1
		require.Contains(t, text, "Invoice", "page %d: header must always be present", pageNum)
		require.True(t, strings.Contains(text, "Page") && strings.Contains(text, "of"),
			"page %d: footer must be present on every page, not just the last", pageNum)

		hasNotice := strings.Contains(text, "continued from previous page")
		if pageNum == 1 {
			require.False(t, hasNotice, "page 1 must not show the continuation notice")
		} else {
			require.True(t, hasNotice, "page %d must show the continuation notice", pageNum)
		}
	}
}

// TestRawModePDFContinuationNoticeInFooterKeepsFooterStyles covers a footer
// notice next to a header without one, and template CSS on .footer: from page
// 2 onward the footer comes from a second element, which must look the same.
func TestRawModePDFContinuationNoticeInFooterKeepsFooterStyles(t *testing.T) {
	skipWithoutPDFEngine(t)

	config := pageTokenConfig()
	config.RawFooterHTML = `<div>NUM[{{#page}}]</div>{{#continuationNotice}}CONTINUED{{/continuationNotice}}`
	config.RawCSS = `.footer { padding-left: 100pt; }`

	pdfBytes, err := makereport.New().RenderPDF(context.Background(), config, nil)
	require.NoError(t, err)

	r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	require.NoError(t, err)
	require.Equal(t, 3, r.NumPage())
	footerX := make([]float64, 3)
	for i, text := range extractPDFPageTexts(t, pdfBytes) {
		require.Equal(t, 1, strings.Count(text, "TOTAL[3]"), "page %d", i+1)
		require.Equal(t, 1, strings.Count(text, fmt.Sprintf("NUM[%d]", i+1)), "page %d", i+1)
		require.Equal(t, i > 0, strings.Contains(text, "CONTINUED"), "page %d", i+1)
		for _, l := range pdfLines(r.Page(i + 1).Content()) {
			if strings.Contains(l.S, "NUM[") {
				footerX[i] = l.X
			}
		}
	}
	require.Greater(t, footerX[0], 100.0)
	require.InDelta(t, footerX[0], footerX[1], 0.5)
	require.InDelta(t, footerX[0], footerX[2], 0.5)
}

// TestRawModeHeaderFooterAlignsWithBodyMargin renders a real PDF and checks
// the header/footer's left text X position against the body's left text X
// position. A regression here (extra padding stacked on top of the page
// margin box's own inset) makes the header/footer sit twice as far from the
// page edge as the body content.
func TestRawModeHeaderFooterAlignsWithBodyMargin(t *testing.T) {
	skipWithoutPDFEngine(t)

	engine := makereport.New()

	config := &makereport.ReportConfig{
		RawHeaderHTML: `<div class="hdr">HEADERTEXT</div>`,
		RawFooterHTML: `<div class="ftr">FOOTERTEXT</div>`,
		RawHTML:       `<div class="body-marker">BODYTEXT</div>`,
		Layout: makereport.LayoutConfig{
			Page: &makereport.PageSettings{Size: "A4", Margin: "20mm"},
		},
	}

	pdfBytes, err := engine.RenderPDF(context.Background(), config, nil)
	require.NoError(t, err)

	r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	require.NoError(t, err)
	require.GreaterOrEqual(t, r.NumPage(), 1)

	lines := pdfLines(r.Page(1).Content())
	findX := func(needle string) float64 {
		for _, l := range lines {
			if strings.Contains(l.S, needle) {
				return l.X
			}
		}
		t.Fatalf("text containing %q not found on page", needle)
		return 0
	}

	bodyX := findX("BODYTEXT")
	headerX := findX("HEADERTEXT")
	footerX := findX("FOOTERTEXT")

	const tolerance = 1.0 // points
	require.InDelta(t, bodyX, headerX, tolerance,
		"header should align with body's left content edge, not sit further right (double-margin regression)")
	require.InDelta(t, bodyX, footerX, tolerance,
		"footer should align with body's left content edge, not sit further right (double-margin regression)")
}

// pdfLine is a reassembled line of text on a PDF page, with the position of
// its first glyph. Y is in PDF space: it increases upward from the page's
// bottom-left corner, so a line's Y exceeding the page height means it
// renders above the physical page — off-canvas.
type pdfLine struct {
	S string
	X float64
	Y float64
}

// pdfLines reassembles a PDF page's per-glyph Text entries into lines by
// grouping consecutive same-Y glyphs. ledongthuc/pdf emits one Text per
// glyph, not per line, so this is needed before substring matching.
func pdfLines(content pdf.Content) []pdfLine {
	var lines []pdfLine
	const yTolerance = 0.5
	for _, text := range content.Text {
		if n := len(lines); n > 0 && math.Abs(lines[n-1].Y-text.Y) < yTolerance {
			lines[n-1].S += text.S
		} else {
			lines = append(lines, pdfLine{S: text.S, X: text.X, Y: text.Y})
		}
	}
	return lines
}

// TestRawModeHeaderMarginOverrideIsAbsoluteFromPageEdge guards the override
// semantics: HeaderMargin/FooterMargin values are absolute distances from
// the physical page edge, not extra padding layered on top of the box's
// already page-margin-aligned default position. An override of "0" must
// therefore land flush against the true page edge (x=0), not at the page
// margin — plain CSS padding could never do this since it can't go negative.
func TestRawModeHeaderMarginOverrideIsAbsoluteFromPageEdge(t *testing.T) {
	skipWithoutPDFEngine(t)

	engine := makereport.New()

	config := &makereport.ReportConfig{
		RawHeaderHTML: `<div class="hdr">HDRFLUSH</div>`,
		RawFooterHTML: `<div class="ftr">FTRDEFAULT</div>`,
		RawHTML:       `<div class="body-marker">BODYCONTENT</div>`,
		Layout: makereport.LayoutConfig{
			Page:         &makereport.PageSettings{Size: "A4", Margin: "20mm"},
			HeaderMargin: "0 0",
		},
	}

	pdfBytes, err := engine.RenderPDF(context.Background(), config, nil)
	require.NoError(t, err)

	r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	require.NoError(t, err)
	require.GreaterOrEqual(t, r.NumPage(), 1)

	lines := pdfLines(r.Page(1).Content())
	findX := func(needle string) float64 {
		for _, l := range lines {
			if strings.Contains(l.S, needle) {
				return l.X
			}
		}
		t.Fatalf("text containing %q not found on page", needle)
		return 0
	}

	const tolerance = 1.0 // points
	require.InDelta(t, 0.0, findX("HDRFLUSH"), tolerance,
		"HeaderMargin override 0 should land flush at the true page edge (x=0), not the page margin")
	require.InDelta(t, findX("BODYCONTENT"), findX("FTRDEFAULT"), tolerance,
		"footer with no override should still align with the body's content edge")
}

// TestRawModeTallHeaderStaysOnPage guards a vertical-space regression: the
// header/footer's available height is exactly the page's top/bottom margin,
// and the CSS default is to vertically *center* content in that space. A
// centered header taller than the configured margin would render partly above
// the physical page (invisible, since it lands at a Y beyond the page height
// in PDF space). It may only run downward, into the body, so at minimum
// nothing silently disappears.
func TestRawModeTallHeaderStaysOnPage(t *testing.T) {
	skipWithoutPDFEngine(t)

	engine := makereport.New()

	config := &makereport.ReportConfig{
		RawHeaderHTML: `<div class="hdr" style="font-size:20pt; line-height:1.4;">` +
			`L1TALL<br>L2TALL<br>L3TALL<br>L4TALL<br>L5TALL</div>`,
		RawHTML: `<div class="body-marker">BODYMARK</div>`,
		Layout: makereport.LayoutConfig{
			Page: &makereport.PageSettings{Size: "A4", Margin: "20mm"},
		},
	}

	pdfBytes, err := engine.RenderPDF(context.Background(), config, nil)
	require.NoError(t, err)

	r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	require.NoError(t, err)
	require.GreaterOrEqual(t, r.NumPage(), 1)

	lines := pdfLines(r.Page(1).Content())
	var topLineY float64
	found := false
	for _, l := range lines {
		if strings.Contains(l.S, "L1TALL") {
			topLineY = l.Y
			found = true
			break
		}
	}
	require.True(t, found, "header's first line must be present on the page")

	const a4HeightPt = 841.89
	require.LessOrEqual(t, topLineY, a4HeightPt,
		"header content taller than the page margin must stay on-page (top-anchored), not bleed above the physical page edge")
}

// TestRawModeTallFooterStaysOnPage guards a footer taller than the bottom
// margin: it must grow upward into the body, on the first page and on the pages
// that repeat it with a continuation notice, instead of losing its last lines
// below the page edge. A footer that fits must stay at the page edge.
func TestRawModeTallFooterStaysOnPage(t *testing.T) {
	skipWithoutPDFEngine(t)

	// lineY renders footer on two pages and returns the height of each line
	// that contains "FTR" above the bottom edge, per page, top to bottom.
	lineY := func(t *testing.T, footer string) [][]float64 {
		t.Helper()
		pdfBytes, err := makereport.New().RenderPDF(context.Background(), &makereport.ReportConfig{
			RawFooterHTML: `<div style="font-size:20pt; line-height:1.4;">` + footer +
				`{{#continuationNotice}}<span></span>{{/continuationNotice}}</div>`,
			RawHTML: `<p>one</p><div class="page-break"></div><p>two</p>`,
			Layout: makereport.LayoutConfig{
				Page: &makereport.PageSettings{Size: "A4", Margin: "20mm"},
			},
		}, nil)
		require.NoError(t, err)
		r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
		require.NoError(t, err)
		require.Equal(t, 2, r.NumPage())

		pages := make([][]float64, r.NumPage())
		for i := range pages {
			for _, l := range pdfLines(r.Page(i + 1).Content()) {
				if strings.Contains(l.S, "FTR") {
					pages[i] = append(pages[i], l.Y)
				}
			}
			slices.SortFunc(pages[i], func(a, b float64) int { return cmp.Compare(b, a) })
		}
		return pages
	}

	short := lineY(t, "FTR1")
	tall := lineY(t, "FTR1<br>FTR2<br>FTR3<br>FTR4<br>FTR5")
	for i := range tall {
		require.Len(t, short[i], 1, "page %d", i+1)
		require.Len(t, tall[i], 5, "page %d", i+1)
		require.Positive(t, tall[i][4], "page %d: the last line must stay above the page edge", i+1)
		require.InDelta(t, short[i][0], tall[i][4], 1,
			"page %d: the last line must sit where a one-line footer sits", i+1)
	}
}

// pageTokenConfig is a 3-page raw report with a page token in both the header
// and the footer.
func pageTokenConfig() *makereport.ReportConfig {
	return &makereport.ReportConfig{
		RawHeaderHTML: `<div>TOTAL[{{#totalPages}}]</div>`,
		RawFooterHTML: `<div>NUM[{{#page}}]</div>`,
		RawHTML: `<p>one</p><div class="page-break"></div><p>two</p>` +
			`<div class="page-break"></div><p>three</p>`,
		Layout: makereport.LayoutConfig{
			Page: &makereport.PageSettings{Size: "A4", Margin: "20mm"},
		},
	}
}

// TestRawModePageTokensDoNotShareIDs guards header, footer and body tokens
// against overwriting each other: none may depend on a per-section element ID.
func TestRawModePageTokensDoNotShareIDs(t *testing.T) {
	config := pageTokenConfig()
	config.RawHTML = `<p>{{#page}}/{{#totalPages}}</p>`

	html, err := makereport.New().RenderHTML(context.Background(), config, nil)
	require.NoError(t, err)

	require.NotContains(t, html, "pn-raw-1")
	require.Equal(t, 2, strings.Count(html, `class="page-number pn-raw-page"`))
	require.Equal(t, 2, strings.Count(html, `class="page-number pn-raw-total"`))
	require.Contains(t, html, `.pn-raw-page::after { content: counter(page); }`)
	require.Contains(t, html, `.pn-raw-total::after { content: counter(pages); }`)
}

func TestRawModePDFPageTokensInHeaderAndFooter(t *testing.T) {
	skipWithoutPDFEngine(t)

	pdfBytes, err := makereport.New().RenderPDF(context.Background(), pageTokenConfig(), nil)
	require.NoError(t, err)

	pages := extractPDFPageTexts(t, pdfBytes)
	require.Len(t, pages, 3)
	for i, text := range pages {
		require.Contains(t, text, "TOTAL[3]", "page %d", i+1)
		require.Contains(t, text, fmt.Sprintf("NUM[%d]", i+1), "page %d", i+1)
	}
}
