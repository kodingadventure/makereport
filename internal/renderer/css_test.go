package renderer

import (
	"strings"
	"testing"
)

func TestBuildFullCSS_IncludesAllSections(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{}, nil)

	sections := []string{
		"@page",
		"--page-width",
		"box-sizing",
		"body",
		"font-family",
		"page-header",
		"page-footer",
		".section",
		".field",
		".row",
		".column",
		"table",
		"th, td",
		"page-break",
		"hr",
		"page-number",
	}

	for _, s := range sections {
		if !strings.Contains(css, s) {
			t.Errorf("BuildFullCSS should contain %q", s)
		}
	}
}

func TestBuildFullCSS_BuiltInStylesDefaultOn(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{}, nil)

	for _, want := range []string{"border: 1pt solid #333", ".row,"} {
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS should contain %q by default", want)
		}
	}
}

func TestBuildFullCSS_DisableBuiltInStyles(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{DisableBuiltInStyles: true}, nil)

	for _, gone := range []string{"border: 1pt solid #333", ".row,", ".section", ".field", "border-top: 1pt solid #999"} {
		if strings.Contains(css, gone) {
			t.Errorf("BuildFullCSS with DisableBuiltInStyles should not contain %q", gone)
		}
	}
	kept := []string{
		"position: running(page-header)", "position: running(page-footer)", "@page", ".page-break", ".page-number",
	}
	for _, want := range kept {
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS with DisableBuiltInStyles should still contain %q", want)
		}
	}
}

// The preview reads "Page 1 of 1". Outside print only: PDF counters are the engine's.
func TestBuildFullCSS_ResetsPageCountersOnScreen(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		css := BuildFullCSS(LayoutConfig{DisableBuiltInStyles: disabled}, nil)
		want := "@media screen {\n  html {\n    counter-reset: page 1 pages 1;\n  }\n}"
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS (DisableBuiltInStyles=%v) should contain %q", disabled, want)
		}
	}
}

// Without the free pixel, Fagus clips the right border of full-width tables.
func TestBuildFullCSS_KeepsRightBorderInsidePrintArea(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		css := BuildFullCSS(LayoutConfig{DisableBuiltInStyles: disabled}, nil)
		want := "@media print {\n  body {\n    padding-right: 1px;"
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS (DisableBuiltInStyles=%v) should contain %q", disabled, want)
		}
	}
}

func TestBuildFullCSS_RespectsFontSettings(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{
		Font: &DocumentFontSettings{
			FontID:         "Times New Roman",
			FontSize:       "14pt",
			FontWeight:     "bold",
			FontStyle:      "italic",
			TextDecoration: "underline",
			Color:          "#333",
		},
	}, nil)

	if !strings.Contains(css, "font-family: Times New Roman") {
		t.Error("BuildFullCSS should use FontID as font-family")
	}
	if !strings.Contains(css, "font-size: 14pt") {
		t.Error("BuildFullCSS should use FontSize")
	}
	if !strings.Contains(css, "font-weight: bold") {
		t.Error("BuildFullCSS should use FontWeight")
	}
	if !strings.Contains(css, "font-style: italic") {
		t.Error("BuildFullCSS should use FontStyle")
	}
	if !strings.Contains(css, "text-decoration: underline") {
		t.Error("BuildFullCSS should use TextDecoration")
	}
	if !strings.Contains(css, "color: #333") {
		t.Error("BuildFullCSS should use Color")
	}
}

func TestBuildFullCSS_DefaultFontSettings(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{}, nil)

	if !strings.Contains(css, "font-family: Arial, Helvetica, sans-serif") {
		t.Error("BuildFullCSS should default to Arial font-family")
	}
	if !strings.Contains(css, "font-size: 11pt") {
		t.Error("BuildFullCSS should default to 11pt font-size")
	}
}

func TestBuildFullCSS_RespectsPageSettings(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{
		Page: &PageSettings{
			Size:        "Letter",
			Orientation: "landscape",
			Margin:      "10mm",
			Width:       "1056px",
			Height:      "816px",
		},
	}, nil)

	if !strings.Contains(css, "--page-width: 1056px") {
		t.Error("BuildFullCSS should use Letter landscape --page-width")
	}
	if !strings.Contains(css, "--page-height: 816px") {
		t.Error("BuildFullCSS should use Letter landscape --page-height")
	}
	if !strings.Contains(css, "size: 1056px 816px;") {
		t.Error("BuildFullCSS should put the lengths themselves in @page size")
	}
	if !strings.Contains(css, "margin: 10mm") {
		t.Error("BuildFullCSS should use custom margin")
	}
}

func TestBuildFullCSS_EmptyLayoutDefaults(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{}, nil)

	if !strings.Contains(css, "--page-width: 793.7px") {
		t.Error("BuildFullCSS should default to A4 --page-width")
	}
	if !strings.Contains(css, "--page-height: 1122.52px") {
		t.Error("BuildFullCSS should default to A4 --page-height")
	}
}

func TestBuildFullCSS_PageMarginVars_Uniform(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{
		Page: &PageSettings{Margin: "10mm"},
	}, nil)

	for _, want := range []string{
		"--page-margin-top: 10mm",
		"--page-margin-right: 10mm",
		"--page-margin-bottom: 10mm",
		"--page-margin-left: 10mm",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS should contain %q", want)
		}
	}
}

func TestBuildFullCSS_PageMarginVars_Asymmetric(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{
		Page: &PageSettings{Margin: "20mm 15mm 10mm 5mm"},
	}, nil)

	for _, want := range []string{
		"--page-margin-top: 20mm",
		"--page-margin-right: 15mm",
		"--page-margin-bottom: 10mm",
		"--page-margin-left: 5mm",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS should contain %q", want)
		}
	}
}

// Without an override, header/footer must NOT add padding matching the page
// margin: the page margin box they render into is already inset by the page
// margin (see headerMarginCSS doc comment), so doing so would double the
// visual left/right inset.
func TestBuildFullCSS_HeaderFooterDefaultPadding(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{}, nil)

	if strings.Contains(css, "padding-left: var(--page-margin-left)") {
		t.Error("BuildFullCSS should not add page-margin padding to header/footer by default (doubles the inset)")
	}
}

// Overrides are absolute distances from the physical page edge, not extra
// padding stacked on the box's already-aligned default position — so
// left/right go through margin-left/margin-right calc() against the page
// margin vars (an override of "0" must cancel the box's inherent inset and
// reach the true page edge, which plain padding could never do since it
// can't go negative). Top/bottom have no such inherent inset and stay
// literal padding.
func TestBuildFullCSS_HeaderFooterMarginOverride(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{
		HeaderMargin: "0 0",
		FooterMargin: "5mm 10mm",
	}, nil)

	for _, want := range []string{
		"padding-top: 0; padding-bottom: 0; " +
			"margin-left: calc(0 - var(--page-margin-left)); margin-right: calc(0 - var(--page-margin-right));",
		"padding-top: 5mm; padding-bottom: 5mm; " +
			"margin-left: calc(10mm - var(--page-margin-left)); margin-right: calc(10mm - var(--page-margin-right));",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS should contain %q", want)
		}
	}
}

func TestSplitMarginShorthand(t *testing.T) {
	cases := []struct {
		in                       string
		top, right, bottom, left string
	}{
		{"10mm", "10mm", "10mm", "10mm", "10mm"},
		{"10mm 5mm", "10mm", "5mm", "10mm", "5mm"},
		{"10mm 5mm 8mm", "10mm", "5mm", "8mm", "5mm"},
		{"10mm 5mm 8mm 2mm", "10mm", "5mm", "8mm", "2mm"},
		{"", "0", "0", "0", "0"},
	}

	for _, c := range cases {
		top, right, bottom, left := splitMarginShorthand(c.in)
		if top != c.top || right != c.right || bottom != c.bottom || left != c.left {
			t.Errorf("splitMarginShorthand(%q) = (%q, %q, %q, %q), want (%q, %q, %q, %q)",
				c.in, top, right, bottom, left, c.top, c.right, c.bottom, c.left)
		}
	}
}

func TestBuildFullCSS_RawCSSAppended(t *testing.T) {
	// This test verifies the semantics: RawCSS is added AFTER BuildFullCSS
	// by the caller. BuildFullCSS itself does not include RawCSS.
	css := BuildFullCSS(LayoutConfig{}, nil)

	// BuildFullCSS itself should NOT contain any custom raw CSS
	if strings.Contains(css, "custom-raw-css-marker") {
		t.Error("BuildFullCSS should not contain RawCSS")
	}

	// Verify it returns valid CSS by checking proper closing
	if !strings.HasSuffix(strings.TrimSpace(css), "}") {
		t.Error("BuildFullCSS should end with a closing brace")
	}
}

func TestBuildFullCSS_EmitsFontFaceForEveryFace(t *testing.T) {
	// ADR 0002: every registered Font/face is emitted regardless of whether
	// the layout/template actually references the family.
	css := BuildFullCSS(LayoutConfig{}, []FontFaceRule{
		{Family: "Brand Sans", Weight: "normal", Style: "normal", URL: "file:///fonts/brand-regular.ttf"},
		{Family: "Brand Sans", Weight: "bold", Style: "normal", URL: "file:///fonts/brand-bold.ttf"},
		{Family: "Brand Sans", Weight: "normal", Style: "italic", URL: "file:///fonts/brand-italic.ttf"},
	})

	for _, want := range []string{
		"font-family: 'Brand Sans'",
		"font-weight: normal",
		"font-weight: bold",
		"font-style: italic",
		"src: url(file:///fonts/brand-regular.ttf)",
		"src: url(file:///fonts/brand-bold.ttf)",
		"src: url(file:///fonts/brand-italic.ttf)",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("BuildFullCSS should contain %q", want)
		}
	}

	if strings.Count(css, "@font-face") != 3 {
		t.Errorf("BuildFullCSS should emit one @font-face per rule, got %d", strings.Count(css, "@font-face"))
	}
}

// TestBuildFullCSS_OneRunningElementPerBox guards the form every PDF engine
// accepts: Fagus rejects two element() values in one content property.
func TestBuildFullCSS_OneRunningElementPerBox(t *testing.T) {
	css := BuildFullCSS(LayoutConfig{}, nil) + ContinuationCSS("header") + ContinuationCSS("footer")

	for _, line := range strings.Split(css, "\n") {
		if strings.Count(line, "element(") > 1 {
			t.Errorf("more than one running element in a margin box: %q", line)
		}
	}
}

func TestContinuationCSS(t *testing.T) {
	for side, box := range map[string]string{"header": "@top-left", "footer": "@bottom-left"} {
		css := ContinuationCSS(side)
		for _, want := range []string{
			box + " { content: element(page-" + side + "-next); }",
			box + " { content: element(page-" + side + "); }",
			"." + side + "." + ContinuationClass(side) + " {",
		} {
			if !strings.Contains(css, want) {
				t.Errorf("ContinuationCSS(%q) should contain %q, got:\n%s", side, want, css)
			}
		}
	}
}
