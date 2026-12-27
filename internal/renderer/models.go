package renderer

import "strings"

// LayoutConfig holds global page and font settings. The root goweasy package
// owns the public type and passes the renderer a copy of it.
type LayoutConfig struct {
	Page *PageSettings         `json:"page,omitempty"`
	Font *DocumentFontSettings `json:"font,omitempty"`
	// HeaderMargin/FooterMargin are optional CSS margin-shorthand strings
	// (e.g. "0 15mm") for the header/footer. Left and right are distances
	// from the physical page edge, so the page margin's own values line up
	// with the body. Top and bottom are padding inside the page margin strip,
	// whose height is fixed: "0" is flush against the page edge. Empty means
	// the default position, which "0 <right> 0 <left>" of the page margin
	// reproduces.
	HeaderMargin string `json:"headerMargin,omitempty"`
	FooterMargin string `json:"footerMargin,omitempty"`
	// DisableBuiltInStyles drops the section, field, row/column, table and
	// misc (hr) CSS groups from BuildFullCSS.
	DisableBuiltInStyles bool `json:"disableBuiltInStyles,omitempty"`
}

// PageSettings controls the printed page geometry.
type PageSettings struct {
	Size        string `json:"size,omitempty"`        // A3|A4|A5|Letter|Legal|Custom
	Orientation string `json:"orientation,omitempty"` // portrait|landscape
	Margin      string `json:"margin,omitempty"`      // CSS shorthand, e.g. "20mm 15mm"
	Width       string `json:"width,omitempty"`
	Height      string `json:"height,omitempty"`
}

// Unwrap normalises page settings: named sizes are resolved to pixel
// dimensions; "Custom" keeps the user-provided Width/Height.
func (c *LayoutConfig) Unwrap() {
	if c.Page == nil {
		return
	}
	if strings.EqualFold(c.Page.Size, "Custom") {
		return
	}
	c.Page = NewPageSettings(c.Page.Size, c.Page.Orientation, c.Page.Margin)
}

// NewPageSettings resolves a named page size + orientation into pixel dimensions.
func NewPageSettings(size, orientation, margin string) *PageSettings {
	width, height := pageSizePixels(size)
	if strings.EqualFold(orientation, "landscape") {
		width, height = height, width
	}
	return &PageSettings{
		Size:        size,
		Orientation: orientation,
		Margin:      margin,
		Width:       width,
		Height:      height,
	}
}

// In WeasyPrint, the default resolution for converting CSS pixels to physical units is 96 DPI (dots per inch).
// This follows the standard CSS specification where:
//
//	1 inch	= 96 pixels
//	1 mm	≈ 3.78 pixels
func pageSizePixels(size string) (string, string) {
	switch size {
	case "A3":
		return "1122.52px", "1587.4px"
	case "A4":
		return "793.7px", "1122.52px"
	case "A5":
		return "559.06px", "793.7px"
	case "Letter":
		return "816px", "1056px"
	case "Legal":
		return "816px", "1344px"
	default:
		// fallback is A4
		return "793.7px", "1122.52px"
	}
}

// DocumentFontSettings is the renderer's copy of the document font configuration.
type DocumentFontSettings struct {
	FontID         string `json:"fontId,omitempty"`
	FontSize       string `json:"fontSize,omitempty"`
	FontWeight     string `json:"fontWeight,omitempty"`
	FontStyle      string `json:"fontStyle,omitempty"`
	TextDecoration string `json:"textDecoration,omitempty"`
	Color          string `json:"color,omitempty"`
}
