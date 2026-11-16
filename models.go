package goweasy

import (
	"time"

	"github.com/google/uuid"

	"github.com/kodingadventure/goweasy/internal/renderer"
)

// Domain types shared with the rendering engine. The canonical definitions
// live in internal/renderer (the renderer cannot import this package without
// creating a cycle); they are re-exported here as the public API surface.
type (
	// ReportConfig is the central template object.
	ReportConfig = renderer.ReportConfig
	// LayoutConfig holds page and font settings.
	LayoutConfig = renderer.LayoutConfig
	// PageSettings controls printed page size, orientation and margins.
	PageSettings = renderer.PageSettings
	// DocumentFontSettings is the document-wide font configuration.
	DocumentFontSettings = renderer.DocumentFontSettings
)

// Field describes a single data field. It is now derived from SchemaNode via
// SchemaToFields; DataSource implementations no longer provide it directly.
type Field struct {
	Name  string `json:"name"`
	Type  string `json:"type"` // string, integer, float, date, boolean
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
	// or reseeding, instead of depending on the storage-generated ID. Empty
	// string is a valid value and does not participate in uniqueness
	// checking; a non-empty Slug must be unique across all templates in a
	// given Storage, enforced centrally by the create/update handlers.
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
// Slug is a pointer so that clearing it back to empty can be distinguished
// from omitting it entirely; Name and Description use empty-string-means-unset.
type UpdateTemplateRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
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
// Object types have nested children; array types have one child representing
// the element shape at path "parent.[0]".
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
// Handlebars field paths (see Goweasy.FindUnresolvedFields) that resolved to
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
