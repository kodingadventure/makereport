package makereport

import (
	"time"

	"github.com/google/uuid"

	"github.com/kodingadventure/makereport/internal/renderer"
)

// ReportConfig is the central template object. Layout holds the page and
// font settings; the raw fields hold the Handlebars HTML and CSS.
type ReportConfig struct {
	// RawHTML is the Handlebars template for the report body.
	RawHTML string `json:"rawHTML,omitempty"`
	// RawCSS is extra CSS appended after the generated page, font and layout CSS.
	RawCSS string `json:"rawCSS,omitempty"`
	// RawHeaderHTML is the Handlebars template repeated in each page header.
	RawHeaderHTML string `json:"rawHeaderHTML,omitempty"`
	// RawFooterHTML is the Handlebars template repeated in each page footer.
	RawFooterHTML string `json:"rawFooterHTML,omitempty"`
	// Layout holds the page geometry and document font.
	Layout LayoutConfig `json:"layout"`
	// SampleParams are data source parameters the designer uses to read fields,
	// preview and download a PDF. The server only stores them: no render reads
	// them, so sample data cannot end up in a report an application prints.
	SampleParams map[string]interface{} `json:"sampleParams,omitempty"`
}

// LayoutConfig holds global page and font settings. The renderer receives a
// copy of it through a private conversion, so rendering never changes the
// caller's value.
type LayoutConfig struct {
	// Page is the printed page geometry. Nil means A4 with a "20mm 15mm" margin.
	Page *PageSettings `json:"page,omitempty"`
	// Font is the document-wide body font. Nil means Arial,
	// Helvetica, sans-serif at 11pt.
	Font *DocumentFontSettings `json:"font,omitempty"`
	// HeaderMargin is an optional CSS margin-shorthand string (e.g. "0 15mm")
	// for the header. Left and right are distances from the physical page
	// edge, so the page margin's own values line up with the body. Top and
	// bottom are padding inside the page margin strip, whose height is fixed:
	// "0" is flush against the page edge. Empty means the default position,
	// which "0 <right> 0 <left>" of the page margin reproduces.
	HeaderMargin string `json:"headerMargin,omitempty"`
	// FooterMargin is the same as HeaderMargin, for the footer.
	FooterMargin string `json:"footerMargin,omitempty"`
	// DisableBuiltInStyles turns off the built-in CSS groups for this
	// template so it can style everything itself. The zero value keeps them
	// on. When true, these groups are not emitted: .section, .field, .row and
	// .column (with their align, justify and gap modifiers), table, th and td
	// styles, and the misc rules (hr, p, span, .empty-state).
	// These stay: the @page rules, base and document font CSS, registered
	// font faces, the .header and .footer running elements (with the
	// continuation notice), the .page-number element, and the .page-break,
	// .page-break-before and .avoid-break helpers.
	DisableBuiltInStyles bool `json:"disableBuiltInStyles,omitempty"`
}

// PageSettings controls the printed page geometry.
type PageSettings struct {
	// Size is one of A3, A4, A5, Letter, Legal or Custom.
	Size string `json:"size,omitempty"`
	// Orientation is portrait or landscape.
	Orientation string `json:"orientation,omitempty"`
	// Margin is a CSS margin shorthand, e.g. "20mm 15mm".
	Margin string `json:"margin,omitempty"`
	// Width is the page width as a CSS length; only used when Size is Custom.
	Width string `json:"width,omitempty"`
	// Height is the page height as a CSS length; only used when Size is Custom.
	Height string `json:"height,omitempty"`
}

// DocumentFontSettings is the document-wide font configuration.
type DocumentFontSettings struct {
	// FontID is a CSS font-family value, such as the family name of a
	// registered font.
	FontID string `json:"fontId,omitempty"`
	// FontSize is a CSS font-size, e.g. "11pt".
	FontSize string `json:"fontSize,omitempty"`
	// FontWeight is a CSS font-weight, e.g. "bold" or "400".
	FontWeight string `json:"fontWeight,omitempty"`
	// FontStyle is a CSS font-style, e.g. "italic".
	FontStyle string `json:"fontStyle,omitempty"`
	// TextDecoration is a CSS text-decoration, e.g. "underline".
	TextDecoration string `json:"textDecoration,omitempty"`
	// Color is a CSS color for the body text, e.g. "#333".
	Color string `json:"color,omitempty"`
}

// toRenderer returns a copy of l for the internal renderer. Page and Font are
// copied rather than shared because the renderer normalises Page in place.
func (l LayoutConfig) toRenderer() renderer.LayoutConfig {
	out := renderer.LayoutConfig{
		HeaderMargin: l.HeaderMargin,
		FooterMargin: l.FooterMargin,

		DisableBuiltInStyles: l.DisableBuiltInStyles,
	}
	if l.Page != nil {
		out.Page = &renderer.PageSettings{
			Size:        l.Page.Size,
			Orientation: l.Page.Orientation,
			Margin:      l.Page.Margin,
			Width:       l.Page.Width,
			Height:      l.Page.Height,
		}
	}
	if l.Font != nil {
		out.Font = &renderer.DocumentFontSettings{
			FontID:         l.Font.FontID,
			FontSize:       l.Font.FontSize,
			FontWeight:     l.Font.FontWeight,
			FontStyle:      l.Font.FontStyle,
			TextDecoration: l.Font.TextDecoration,
			Color:          l.Font.Color,
		}
	}
	return out
}

// Field describes a single data field. It is now derived from SchemaNode via
// SchemaToFields; DataSource implementations no longer provide it directly.
type Field struct {
	Name  string `json:"name"`
	Type  string `json:"type"` // string, float or boolean
	Label string `json:"label"`
}

// DataSourceConfig selects a registered data source and its static parameters.
type DataSourceConfig struct {
	Type         string                 `json:"type"`
	StaticParams map[string]interface{} `json:"staticParams"`
}

// Template is a stored report template.
type Template struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Slug is an optional, human-chosen, stable identifier a consumer app can
	// hardcode to always resolve the same template regardless of environment
	// or reseeding, instead of depending on the generated ID. Empty
	// string is a valid value and does not participate in uniqueness
	// checking; a non-empty Slug must be unique across all templates in a
	// given Storage. The API checks this before it saves, and the Storage must
	// enforce it by returning ErrSlugInUse.
	Slug       string           `json:"slug"`
	DataSource DataSourceConfig `json:"dataSource"`
	Config     ReportConfig     `json:"config"`
	CreatedAt  time.Time        `json:"createdAt"`
	UpdatedAt  time.Time        `json:"updatedAt"`
}

// NewTemplate creates a template with defaults (A4 portrait).
func NewTemplate(name, dataSourceType string) *Template {
	now := time.Now()
	return &Template{
		ID:   uuid.New().String(),
		Name: name,
		DataSource: DataSourceConfig{
			Type:         dataSourceType,
			StaticParams: map[string]interface{}{},
		},
		Config: ReportConfig{
			Layout: LayoutConfig{
				Page: &PageSettings{
					Size:        "A4",
					Orientation: "portrait",
					Margin:      "20mm 15mm",
				},
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// CreateTemplateRequest is the request body for creating a template.
type CreateTemplateRequest struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Slug        string           `json:"slug"`
	DataSource  DataSourceConfig `json:"dataSource"`
	Config      ReportConfig     `json:"config"`
}

// UpdateTemplateRequest is the request body for updating a template.
// Description and Slug are pointers so that clearing one back to empty can be
// distinguished from omitting it entirely; Name uses empty-string-means-unset.
type UpdateTemplateRequest struct {
	Name        string            `json:"name"`
	Description *string           `json:"description"`
	Slug        *string           `json:"slug"`
	DataSource  *DataSourceConfig `json:"dataSource"`
	Config      *ReportConfig     `json:"config"`
}

// TestDataSourceRequest is the request body for testing a data source fetch.
type TestDataSourceRequest struct {
	Params map[string]interface{} `json:"params"`
}

// SchemaNode represents a single field in a data source's schema tree.
// Leaf types (string, number, boolean, null) have no children.
// Object types have nested children. The children of an array of objects are the
// fields of its first element ("parent.[0].field"); any other array
// has one child, its first element, at path "parent.[0]". An empty array has none.
type SchemaNode struct {
	Path     string       `json:"path"`
	Type     string       `json:"type"` // object | array | string | number | boolean | null
	Children []SchemaNode `json:"children,omitempty"`
}

// TestDataSourceResponse returns sample data and the inferred schema tree.
// SampleData is either []interface{} (row array) or map[string]interface{}
// (single object), matching the normalized shape of DataSource.Fetch output.
type TestDataSourceResponse struct {
	Success    bool         `json:"success"`
	SampleData interface{}  `json:"sampleData"`
	SchemaTree []SchemaNode `json:"schemaTree"`
	Error      string       `json:"error,omitempty"`
}

// RenderRequest is the request body for the render endpoints. Config and Data
// are provided inline; when Data is absent and DataSource is set, data is
// fetched from the registered source instead.
type RenderRequest struct {
	Config     ReportConfig      `json:"config"`
	Data       interface{}       `json:"data"`
	DataSource *DataSourceConfig `json:"dataSource,omitempty"`
}

// PreviewResponse returns rendered HTML. UnresolvedFields lists plain
// Handlebars field paths (see Engine.FindUnresolvedFields) that resolved to
// nothing against the render data — a best-effort, non-blocking signal for
// the designer preview, not an error.
type PreviewResponse struct {
	HTML             string   `json:"html"`
	UnresolvedFields []string `json:"unresolvedFields,omitempty"`
	BlockedURLs      []string `json:"blockedUrls,omitempty"`
	Error            string   `json:"error,omitempty"`
}

// RenderBySlugRequest is the request body for the by-slug render endpoints.
// The template is resolved server-side by slug; the client only provides the
// data parameters. StaticParams are forwarded to the template's registered
// data source; Data is an inline-data escape hatch that bypasses the data
// source entirely.
type RenderBySlugRequest struct {
	StaticParams map[string]interface{} `json:"staticParams"`
	Data         interface{}            `json:"data"`
}

// ValidateExpressionRequest is the request body for expression validation.
type ValidateExpressionRequest struct {
	Expression string `json:"expression"`
}

// ValidateExpressionResponse reports whether a Handlebars expression parses.
type ValidateExpressionResponse struct {
	Valid bool   `json:"valid"`
	Error string `json:"error,omitempty"`
}
