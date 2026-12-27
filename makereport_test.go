package makereport

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderHTML_RawWithFullCSS(t *testing.T) {
	engine := New()

	html, err := engine.RenderHTML(context.Background(), &ReportConfig{
		RawHTML: "<p>Hello {{name}}</p>",
		RawCSS:  ".custom { color: red; }",
		Layout: LayoutConfig{
			Page: &PageSettings{
				Size:        "A4",
				Orientation: "portrait",
				Margin:      "20mm",
			},
		},
	}, map[string]interface{}{
		"name": "World",
	})
	if err != nil {
		t.Fatalf("RenderHTML failed: %v", err)
	}

	// The output should contain the full CSS pipeline output, not just minimal @page
	sections := []string{
		"@page",
		"--page-width",
		"box-sizing",
		".section",
		".field",
		".row",
		"table",
		".page-number",
	}

	for _, s := range sections {
		if !strings.Contains(html, s) {
			t.Errorf("raw mode HTML should contain CSS for %q", s)
		}
	}

	// RawCSS should still be appended
	if !strings.Contains(html, ".custom { color: red; }") {
		t.Error("raw mode HTML should contain RawCSS")
	}

	// Template should be rendered
	if !strings.Contains(html, "Hello World") {
		t.Error("raw mode HTML should contain rendered template output")
	}

	// Document wrapper should be present
	if !strings.Contains(html, "<!DOCTYPE html>") {
		t.Error("raw mode HTML should have doctype")
	}
	if !strings.Contains(html, "<meta charset=\"utf-8\">") {
		t.Error("raw mode HTML should have meta charset")
	}
}

func TestRenderHTML_RawWithFontSettings(t *testing.T) {
	engine := New()

	html, err := engine.RenderHTML(context.Background(), &ReportConfig{
		RawHTML: "<p>Test</p>",
		Layout: LayoutConfig{
			Font: &DocumentFontSettings{
				FontID:   "Georgia",
				FontSize: "13pt",
				Color:    "#444",
			},
		},
	}, nil)
	if err != nil {
		t.Fatalf("RenderHTML failed: %v", err)
	}

	// Font settings from Layout should be applied to body
	if !strings.Contains(html, "font-family: Georgia") {
		t.Error("raw mode HTML should apply Layout.Font font-family")
	}
	if !strings.Contains(html, "font-size: 13pt") {
		t.Error("raw mode HTML should apply Layout.Font font-size")
	}
	if !strings.Contains(html, "color: #444") {
		t.Error("raw mode HTML should apply Layout.Font color")
	}
}

func TestRenderHTML_RawMinimalConfig(t *testing.T) {
	engine := New()

	html, err := engine.RenderHTML(context.Background(), &ReportConfig{
		RawHTML: "Hello",
	}, nil)
	if err != nil {
		t.Fatalf("RenderHTML failed: %v", err)
	}

	// Even with minimal config, full CSS should be present
	if !strings.Contains(html, "@page") {
		t.Error("raw mode HTML should contain @page CSS even with minimal config")
	}
	if !strings.Contains(html, "--page-width") {
		t.Error("raw mode HTML should contain CSS variables even with minimal config")
	}
}

func TestRenderHTML_RawError(t *testing.T) {
	engine := New()

	// Invalid template syntax should produce an error
	_, err := engine.RenderHTML(context.Background(), &ReportConfig{
		RawHTML: "{{#invalid",
	}, nil)
	if err == nil {
		t.Error("RenderHTML should return error for invalid raw template")
	}
}

func TestRenderHTML_RawWithArrayData(t *testing.T) {
	engine := New()

	// Array data should be wrapped in {rows: ...}
	html, err := engine.RenderHTML(context.Background(), &ReportConfig{
		RawHTML: "{{#each rows}}{{name}}{{/each}}",
	}, []interface{}{
		map[string]interface{}{"name": "Alice"},
		map[string]interface{}{"name": "Bob"},
	})
	if err != nil {
		t.Fatalf("RenderHTML failed: %v", err)
	}

	if !strings.Contains(html, "AliceBob") {
		t.Error("raw mode should handle array data via {rows} wrapper")
	}
}

func TestSetAllowedHosts(t *testing.T) {
	engine := New()
	if err := engine.SetAllowedHosts(" CDN.Example.com ", "*.foo.com", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(engine.allowedHosts) != 2 ||
		engine.allowedHosts[0] != "cdn.example.com" || engine.allowedHosts[1] != "*.foo.com" {
		t.Errorf("unexpected hosts: %v", engine.allowedHosts)
	}

	if err := engine.SetAllowedHosts("https://evil.com"); err == nil {
		t.Error("expected error for URL entry")
	}
	if len(engine.allowedHosts) != 2 {
		t.Errorf("rejected call must not change hosts: %v", engine.allowedHosts)
	}
}

func renderNumbers(t *testing.T, tpl string, data map[string]interface{}) string {
	t.Helper()
	html, err := New().RenderHTML(context.Background(), &ReportConfig{RawHTML: tpl}, data)
	if err != nil {
		t.Fatalf("RenderHTML failed: %v", err)
	}
	return html
}

func TestRenderHTML_LargeIntegersExact(t *testing.T) {
	html := renderNumbers(t, "<p>A={{a}};B={{b}};C={{c}}</p>", map[string]interface{}{
		"a": int64(9007199254740993),
		"b": uint64(12345678901234567890),
		"c": json.Number("98765432109876543210"),
	})
	for _, want := range []string{"A=9007199254740993;", "B=12345678901234567890;", "C=98765432109876543210<"} {
		if !strings.Contains(html, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestRenderHTML_NumberTruthinessAndFractions(t *testing.T) {
	html := renderNumbers(t,
		"<p>{{#if zero}}Z{{else}}z{{/if}}|{{#if one}}O{{else}}o{{/if}}|{{frac}}</p>",
		map[string]interface{}{
			"zero": 0,
			"one":  1,
			"frac": 1.5,
		})
	if !strings.Contains(html, "z|O|1.5") {
		t.Errorf("unexpected output: %s", html)
	}
}

func TestRenderHTML_NumberHelpers(t *testing.T) {
	html := renderNumbers(t,
		`<p>{{add a b}}|{{add f 1}}|{{#if (gt a b)}}gt{{else}}le{{/if}}|`+
			`{{#if (eq a 2)}}eq{{else}}ne{{/if}}|{{formatNumber big}}|`+
			`{{sum rows field="n"}}</p>`,
		map[string]interface{}{
			"a": 2, "b": 3, "f": 1.5, "big": 1234567,
			"rows": []interface{}{
				map[string]interface{}{"n": 4},
				map[string]interface{}{"n": 2.5},
			},
		})
	for _, want := range []string{"5|2.5|le|eq|1,234,567|6.5"} {
		if !strings.Contains(html, want) {
			t.Errorf("output missing %q in %s", want, html)
		}
	}
}

func TestRenderHTML_LayoutPageFontAndMargins(t *testing.T) {
	engine := New()

	config := &ReportConfig{
		RawHTML: "<p>Test</p>",
		Layout: LayoutConfig{
			Page: &PageSettings{
				Size:        "A4",
				Orientation: "landscape",
				Margin:      "10mm",
			},
			Font: &DocumentFontSettings{
				FontID:   "Georgia",
				FontSize: "13pt",
				Color:    "#444",
			},
			HeaderMargin: "2mm 3mm",
			FooterMargin: "4mm 5mm",
		},
	}
	pageBefore := *config.Layout.Page
	fontBefore := *config.Layout.Font

	html, err := engine.RenderHTML(context.Background(), config, nil)
	if err != nil {
		t.Fatalf("RenderHTML failed: %v", err)
	}

	for _, want := range []string{
		"--page-width: 1122.52px",
		"--page-height: 793.7px",
		"margin: 10mm",
		"font-family: Georgia",
		"font-size: 13pt",
		"color: #444",
		"padding-top: 2mm; padding-bottom: 2mm; margin-left: calc(3mm - var(--page-margin-left));",
		"padding-top: 4mm; padding-bottom: 4mm; margin-left: calc(5mm - var(--page-margin-left));",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML should contain %q", want)
		}
	}

	// The caller's layout must not be touched by the renderer's in-place
	// page normalisation.
	if *config.Layout.Page != pageBefore {
		t.Errorf("Layout.Page changed by render: got %+v, want %+v", *config.Layout.Page, pageBefore)
	}
	if *config.Layout.Font != fontBefore {
		t.Errorf("Layout.Font changed by render: got %+v, want %+v", *config.Layout.Font, fontBefore)
	}
}

func TestRenderHTML_DisableBuiltInStyles(t *testing.T) {
	engine := New()

	render := func(disable bool) string {
		html, err := engine.RenderHTML(context.Background(), &ReportConfig{
			RawHTML: "<table><tr><td>x</td></tr></table>",
			Layout:  LayoutConfig{DisableBuiltInStyles: disable},
		}, nil)
		if err != nil {
			t.Fatalf("RenderHTML failed: %v", err)
		}
		return html
	}

	on := render(false)
	if !strings.Contains(on, "border: 1pt solid #333") {
		t.Error("built-in table styles should be on by default")
	}

	off := render(true)
	if strings.Contains(off, "border: 1pt solid #333") {
		t.Error("DisableBuiltInStyles should drop the built-in table styles")
	}
	if !strings.Contains(off, "position: running(page-header)") || !strings.Contains(off, "@page") {
		t.Error("DisableBuiltInStyles should keep @page and header/footer CSS")
	}
}

// TestContinuationNotice_PreviewShowsHeaderOnce guards the preview: the copy
// of the header that a PDF needs from page 2 onward must not reach it.
func TestContinuationNotice_PreviewShowsHeaderOnce(t *testing.T) {
	engine := New()
	config := &ReportConfig{RawHeaderHTML: `HDRTEXT{{#continuationNotice}}NOTICE{{/continuationNotice}}`}

	for forPDF, headers := range map[bool]int{false: 1, true: 2} {
		html, err := engine.render(context.Background(), config, nil, forPDF)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(html, "HDRTEXT"); got != headers {
			t.Errorf("forPDF=%v: want the header %d time(s), got %d", forPDF, headers, got)
		}
		if got := strings.Count(html, "NOTICE"); got != 1 {
			t.Errorf("forPDF=%v: want the notice once, got %d", forPDF, got)
		}
	}
}
