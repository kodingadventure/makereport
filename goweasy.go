// Package goweasy is an embeddable report designer and rendering library.
// It provides raw Handlebars template rendering, pluggable data sources/storage,
// and a WeasyPrint PDF pipeline — all behind a single Fiber-mountable API with
// an embedded React designer UI.
package goweasy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/aymerick/raymond"

	"github.com/kodingadventure/goweasy/internal/handlebars"
	"github.com/kodingadventure/goweasy/internal/pdf"
	"github.com/kodingadventure/goweasy/internal/renderer"
)

// Goweasy is the main engine. Create it with New, wire in your storage, data
// sources and helpers, then either serve the HTTP API (Handler) or
// render programmatically (RenderHTML / RenderPDF).
type Goweasy struct {
	storage            Storage
	dataSourceRegistry *DataSourceRegistry
	builtinPDF         *pdf.WeasyPrintGenerator
	pdfMu              sync.RWMutex // guards pdfGenerator
	pdfGenerator       PDFGenerator
	helpers            map[string]interface{}
	assetStorage       AssetStorage
	fontStorage        FontStorage
	baseURL            string
	basePath           string
	allowedHosts       []string
	logger             *slog.Logger
	maxBodySize        int64

	allowSlugClientData bool
}

// defaultMaxBodySize is the request body limit applied by Handler unless
// SetMaxBodySize changes it.
const defaultMaxBodySize = 4 << 20

// New creates a Goweasy with defaults: in-memory storage, WeasyPrint PDF
// generation, and the built-in Handlebars helper set.
func New() *Goweasy {
	builtin := pdf.NewWeasyPrintGenerator()
	return &Goweasy{
		storage:            NewMemoryStorage(),
		dataSourceRegistry: NewDataSourceRegistry(),
		builtinPDF:         builtin,
		pdfGenerator:       builtin,
		helpers:            handlebars.Builtin(),
		logger:             slog.Default(),
		maxBodySize:        defaultMaxBodySize,

		allowSlugClientData: true,
	}
}

// SetAllowSlugClientData controls whether the by-slug render endpoints accept
// "data" and "staticParams" from the request body. Default true. Set false
// when by-slug output is an official document (invoice, receipt) that must
// only contain what the stored template's data source returns.
func (gw *Goweasy) SetAllowSlugClientData(allow bool) {
	gw.allowSlugClientData = allow
}

// SetAllowedHosts lists the hosts a template may load remote images,
// stylesheets and fonts from (PDF and preview). Empty means none.
// Entries: "cdn.example.com", "cdn.example.com:8443", "*.example.com".
func (gw *Goweasy) SetAllowedHosts(hosts ...string) error {
	normalized, err := pdf.NormalizeHosts(hosts)
	if err != nil {
		return err
	}
	gw.allowedHosts = normalized
	return nil
}

// SetStorage sets a custom storage implementation.
func (gw *Goweasy) SetStorage(s Storage) {
	gw.storage = s
}

// SetPDFGenerator sets a custom PDF generator. A nil g restores the built-in
// WeasyPrint generator. It is safe to call while renders run: a render already
// started keeps the generator it began with.
func (gw *Goweasy) SetPDFGenerator(g PDFGenerator) {
	gw.pdfMu.Lock()
	defer gw.pdfMu.Unlock()
	if g == nil {
		gw.pdfGenerator = gw.builtinPDF
		return
	}
	gw.pdfGenerator = g
}

// SetPDFEngine sets the path of the engine the built-in generator runs: a
// Python interpreter that has WeasyPrint, or the weasyprint command. An empty
// path selects the default (GOWEASY_PDF_ENGINE, then python3).
//
// It is safe to call while renders run; a render already started keeps the old
// path. It does not check the path: use CheckPDFEngine for that. It affects
// only the built-in generator, not one set with SetPDFGenerator.
func (gw *Goweasy) SetPDFEngine(path string) {
	gw.builtinPDF.SetEnginePath(path)
}

// SetPDFFetchLimits sets how much the built-in generator fetches for images,
// stylesheets and fonts. Per source it bounds time and size; per render it
// bounds the total size; it also bounds the depth of @import chains. A zero
// field selects the default (10s, 10 MiB, 50 MiB, depth 5). A source that
// goes over a limit is skipped and the PDF is still produced.
//
// It is safe to call at any time and affects only the built-in generator, not
// one set with SetPDFGenerator.
func (gw *Goweasy) SetPDFFetchLimits(l PDFFetchLimits) {
	gw.builtinPDF.SetFetchLimits(l)
}

// RegisterDataSource registers a named data source.
func (gw *Goweasy) RegisterDataSource(name string, source DataSource) {
	gw.dataSourceRegistry.Register(name, source)
}

// RegisterHelpers adds custom Handlebars helpers, available to computed field
// expressions and raw mode templates. Later registrations override built-ins
// with the same name.
func (gw *Goweasy) RegisterHelpers(helpers map[string]interface{}) {
	for name, helper := range helpers {
		gw.helpers[name] = helper
	}
}

// SetAssetStorage sets a custom asset storage implementation. If the given
// storage exposes SetPublicBaseURL and a base URL was already set, it's
// forwarded immediately.
func (gw *Goweasy) SetAssetStorage(s AssetStorage) {
	gw.assetStorage = s
	gw.propagateBaseURL()
}

// SetFontStorage sets a custom font storage implementation.
func (gw *Goweasy) SetFontStorage(s FontStorage) {
	gw.fontStorage = s
}

// SetBaseURL sets the externally-reachable base URL for the mounted routes.
// If the active AssetStorage implements SetPublicBaseURL(string) — as the
// built-in LocalAssetStorage does — it's forwarded so the storage can build
// HTTP preview URLs for Assets (business rule 3).
func (gw *Goweasy) SetBaseURL(url string) {
	gw.baseURL = url
	gw.propagateBaseURL()
}

// SetBasePath sets the URL path prefix under which Handler serves the
// API and the designer SPA (e.g. "/designer"), letting a consumer serve
// GoWeasy alongside its own routes without the SPA
// catch-all swallowing unrelated paths. Must be called before Handler.
// path must start with "/" (a leading slash is added if missing); a trailing
// slash is trimmed. Leave unset (or "") to mount at the root, matching
// pre-existing behavior.
func (gw *Goweasy) SetBasePath(path string) {
	path = strings.TrimSuffix(path, "/")
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	gw.basePath = path
}

// BasePath returns the path prefix set by SetBasePath, normalized; "" when
// goweasy is mounted at the root.
func (gw *Goweasy) BasePath() string {
	return gw.basePath
}

// SetMaxBodySize sets the largest request body, in bytes, that Handler
// accepts; a bigger body is answered with 413. n <= 0 restores the default
// of 4 MiB. Must be called before Handler.
func (gw *Goweasy) SetMaxBodySize(n int64) {
	if n <= 0 {
		n = defaultMaxBodySize
	}
	gw.maxBodySize = n
}

// publicBaseURLSetter is the optional interface an AssetStorage implements to
// receive the externally-reachable base URL (see SetBaseURL).
type publicBaseURLSetter interface {
	SetPublicBaseURL(url string)
}

func (gw *Goweasy) propagateBaseURL() {
	if s, ok := gw.assetStorage.(publicBaseURLSetter); ok {
		s.SetPublicBaseURL(gw.baseURL)
	}
}

// RenderHTML renders a ReportConfig with the given data into a complete HTML
// document (used for browser preview).
func (gw *Goweasy) RenderHTML(ctx context.Context, config *ReportConfig, data interface{}) (string, error) {
	return gw.render(ctx, config, data, false)
}

// RenderPDF renders a ReportConfig with the given data into PDF bytes.
func (gw *Goweasy) RenderPDF(ctx context.Context, config *ReportConfig, data interface{}) ([]byte, error) {
	urls := &urlCollector{}
	html, err := gw.renderTracked(ctx, config, data, true, urls)
	if err != nil {
		return nil, err
	}
	gw.pdfMu.RLock()
	gen := gw.pdfGenerator
	gw.pdfMu.RUnlock()
	if g, ok := gen.(PolicyAwarePDFGenerator); ok {
		policy := FetchPolicy{AllowedHosts: gw.allowedHosts, AllowedURLs: urls.list()}
		return g.GenerateWithPolicy(ctx, []byte(html), policy)
	}
	return gen.Generate(ctx, []byte(html))
}

// ValidateExpression checks that a Handlebars expression parses.
func (gw *Goweasy) ValidateExpression(_ context.Context, expression string) error {
	if strings.TrimSpace(expression) == "" {
		return PublicError(errors.New("expression is empty"))
	}
	if _, err := raymond.Parse(expression); err != nil {
		return PublicError(err)
	}
	return nil
}

// render is the shared render pipeline: normalise data, then render raw.
func (gw *Goweasy) render(ctx context.Context, config *ReportConfig, data interface{}, forPDF bool) (string, error) {
	return gw.renderTracked(ctx, config, data, forPDF, nil)
}

// renderTracked is render plus a collector that records every URL goweasy
// itself emits into the document (assets, font faces). The PDF fetch policy
// allows exactly those URLs. urls may be nil.
func (gw *Goweasy) renderTracked(
	ctx context.Context, config *ReportConfig, data interface{}, forPDF bool, urls *urlCollector,
) (string, error) {
	if config == nil {
		return "", errors.New("goweasy: config is nil")
	}

	normalized, err := normalizeData(data)
	if err != nil {
		return "", fmt.Errorf("goweasy: normalize data: %w", err)
	}

	return gw.renderRaw(ctx, config, normalized, forPDF, urls)
}

// renderRaw renders the RawHTML Handlebars template and wraps it in a full
// document with RawCSS and @page settings from the layout. ctx and forPDF
// are threaded through to the asset resolver (ADR 0001) and font-face
// resolution (ADR 0002) so the same template yields file:// references for
// the PDF pass and HTTP/data: references for the browser preview pass.
func (gw *Goweasy) renderRaw(
	ctx context.Context, config *ReportConfig, data interface{}, forPDF bool, urls *urlCollector,
) (string, error) {
	tplCtx := wrapTemplateContext(data)

	passHelpers := mergeHelpers(gw.helpers, handlebars.AssetHelpers(gw.assetResolver(ctx, forPDF, urls)))

	headerHTML, err := gw.renderRawHeaderFooter(config.RawHeaderHTML, tplCtx, "header", passHelpers)
	if err != nil {
		return "", newTemplateError(fmt.Errorf("goweasy: render raw header: %w", err))
	}

	footerHTML, err := gw.renderRawHeaderFooter(config.RawFooterHTML, tplCtx, "footer", passHelpers)
	if err != nil {
		return "", newTemplateError(fmt.Errorf("goweasy: render raw footer: %w", err))
	}

	body, err := gw.renderRawTemplateWithHelpers(config.RawHTML, tplCtx, passHelpers)
	if err != nil {
		return "", newTemplateError(fmt.Errorf("goweasy: render raw template: %w", err))
	}

	// Header/footer must appear before the (possibly multi-page) body in
	// the DOM, not after: they are position:running() elements, invisible
	// in normal flow, but a running element's value only becomes
	// available on the page where it's first encountered in document
	// order — placed after body, .footer's assignment would only be
	// reached on the document's last page, leaving every earlier page's
	// footer blank.
	var sb strings.Builder
	sb.WriteString(headerHTML)
	sb.WriteString(footerHTML)
	sb.WriteString(body)

	faces := gw.resolveFontFaces(ctx, forPDF, urls)
	css := renderer.BuildFullCSS(config.Layout.toRenderer(), faces) + config.RawCSS
	return renderer.WrapHTMLDocument(sb.String(), css), nil
}

// urlCollector records the URLs one render emits. A nil collector discards.
type urlCollector struct {
	seen []string
}

func (c *urlCollector) add(url string) {
	if c == nil || url == "" {
		return
	}
	c.seen = append(c.seen, url)
}

func (c *urlCollector) list() []string {
	if c == nil {
		return nil
	}
	return c.seen
}

// assetResolver builds the {{asset "id"}} resolver closure for one render
// pass, closing over ctx + forPDF + the active AssetStorage. Returns "" on a
// nil AssetStorage or an unknown/error ID (business rule 7) rather than
// failing the whole render.
func (gw *Goweasy) assetResolver(ctx context.Context, forPDF bool, urls *urlCollector) func(string) string {
	return func(id string) string {
		if gw.assetStorage == nil {
			return ""
		}
		url, err := gw.assetStorage.ResolveURL(ctx, id, forPDF)
		if err != nil {
			return ""
		}
		urls.add(url)
		return url
	}
}

// resolveFontFaces resolves every registered Font's present faces (business
// rule 5) into renderer.FontFaceRule values for this render pass. ADR 0002:
// all registered fonts are emitted on every render, regardless of whether
// the template references the family. Returns nil when no FontStorage or
// AssetStorage is wired; a face whose ResolveURL errors is skipped.
func (gw *Goweasy) resolveFontFaces(ctx context.Context, forPDF bool, urls *urlCollector) []renderer.FontFaceRule {
	if gw.fontStorage == nil || gw.assetStorage == nil {
		return nil
	}

	fonts, err := gw.fontStorage.ListFonts(ctx)
	if err != nil {
		return nil
	}

	var rules []renderer.FontFaceRule
	for _, font := range fonts {
		regularWeight := "normal"
		if font.RegularWeightRange != nil {
			regularWeight = *font.RegularWeightRange
		}
		italicWeight := "normal"
		if font.ItalicWeightRange != nil {
			italicWeight = *font.ItalicWeightRange
		}

		for _, face := range []struct {
			assetID *string
			weight  string
			style   string
		}{
			{font.Regular, regularWeight, "normal"},
			{font.Bold, "bold", "normal"},
			{font.Italic, italicWeight, "italic"},
			{font.BoldItalic, "bold", "italic"},
		} {
			if face.assetID == nil {
				continue
			}
			url, err := gw.assetStorage.ResolveURL(ctx, *face.assetID, forPDF)
			if err != nil {
				continue
			}
			urls.add(url)
			rules = append(rules, renderer.FontFaceRule{
				Family: font.Family,
				Weight: face.weight,
				Style:  face.style,
				URL:    url,
			})
		}
	}
	return rules
}

// renderRawHeaderFooter renders a raw header/footer template into its
// wrapping div plus, when the template uses the {{#continuationNotice}}
// helper, a second sibling div carrying just the notice content.
//
// The two divs are independent CSS running elements (.header/.footer vs.
// .continuation-notice-header/-footer — see headerFooterCSS in
// internal/renderer/css.go), combined in the @page margin box's content
// list and then trimmed by @page :first to exclude the notice element.
// This is deliberately NOT a page-1/page-2+ dual-render of the whole
// header sharing one running-element name: WeasyPrint resolves multiple
// same-named running elements by page position, not by which one was
// written later in the source, so that approach cannot reliably hide the
// notice specifically on page 1 (verified empirically — it showed the
// notice on every page, including the first).
//
// Templates without the helper leave the capture empty and render exactly
// as they did before the helper existed (single div, unchanged output).
func (gw *Goweasy) renderRawHeaderFooter(
	tplStr string, ctx interface{}, class string, baseHelpers map[string]interface{},
) (string, error) {
	if strings.TrimSpace(tplStr) == "" {
		return "", nil
	}

	var notice strings.Builder
	helpers := captureContinuationNoticeHelpers(baseHelpers, &notice)
	mainContent, err := gw.renderRawTemplateWithHelpers(tplStr, ctx, helpers)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<div class="%s">`, class))
	sb.WriteString(mainContent)
	sb.WriteString(`</div>`)

	if notice.Len() > 0 {
		sb.WriteString(fmt.Sprintf(`<div class="continuation-notice-%s">`, class))
		sb.WriteString(notice.String())
		sb.WriteString(`</div>`)
	}

	return sb.String(), nil
}

// mergeHelpers returns a copy of base with extra's entries overlaid,
// letting a render pass compose the built-in/custom helper set with a
// pass-specific override (e.g. the {{asset}} helper) without mutating base.
func mergeHelpers(base, extra map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{}, len(base)+len(extra))
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range extra {
		merged[k] = v
	}
	return merged
}

// captureContinuationNoticeHelpers returns a copy of base with
// continuationNotice overridden to render its block content into notice
// (wrapped in the same .continuation-notice div structured mode uses) and
// return "" in its own place, removing it from the main render pass.
func captureContinuationNoticeHelpers(base map[string]interface{}, notice *strings.Builder) map[string]interface{} {
	merged := make(map[string]interface{}, len(base))
	for k, v := range base {
		merged[k] = v
	}
	merged["continuationNotice"] = func(options *raymond.Options) raymond.SafeString {
		notice.WriteString(`<div class="continuation-notice">`)
		notice.WriteString(options.Fn())
		notice.WriteString(`</div>`)
		return ""
	}
	return merged
}

// renderRawTemplateWithHelpers parses and executes a Handlebars template
// string with an explicit helper set, letting callers override individual
// helpers (e.g. continuationNotice) for a single render pass. Returns an
// empty string when the input is empty, allowing optional header/footer.
func (gw *Goweasy) renderRawTemplateWithHelpers(
	tplStr string, ctx interface{}, helpers map[string]interface{},
) (string, error) {
	if strings.TrimSpace(tplStr) == "" {
		return "", nil
	}
	tplStr = preprocessPageTokens(tplStr)
	tpl, err := raymond.Parse(tplStr)
	if err != nil {
		return "", err
	}
	tpl.RegisterHelpers(helpers)
	return tpl.Exec(ctx)
}

// preprocessPageTokens replaces {{#page}} and {{#totalPages}} tokens in raw
// mode templates with CSS counter spans before Handlebars parsing.
func preprocessPageTokens(tpl string) string {
	const pageToken = "{{#page}}"
	const totalToken = "{{#totalPages}}"
	if !strings.Contains(tpl, pageToken) && !strings.Contains(tpl, totalToken) {
		return tpl
	}
	var id int
	for strings.Contains(tpl, pageToken) {
		id++
		tpl = strings.Replace(tpl, pageToken, renderer.RawPageNumberSpan("page", id), 1)
	}
	for strings.Contains(tpl, totalToken) {
		id++
		tpl = strings.Replace(tpl, totalToken, renderer.RawPageNumberSpan("totalPages", id), 1)
	}
	return tpl
}

// normalizeData converts arbitrary input (structs, typed slices/maps — at
// any nesting depth) into the generic map[string]interface{} / []interface{}
// shape the renderer and Handlebars evaluation expect. The JSON round-trip
// also copies the input, so computed fields never mutate caller data.
func normalizeData(data interface{}) (interface{}, error) {
	if data == nil {
		return nil, nil
	}
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var out interface{}
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	return convertNumbers(out), nil
}

// convertNumbers walks decoded JSON and replaces every json.Number: int64 when
// it fits, float64 for fractions/exponents, and the original json.Number for
// integers beyond int64 so their digits are preserved exactly.
func convertNumbers(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		for k, e := range t {
			t[k] = convertNumbers(e)
		}
		return t
	case []interface{}:
		for i, e := range t {
			t[i] = convertNumbers(e)
		}
		return t
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i
		}
		if !strings.ContainsAny(t.String(), ".eE") {
			return t
		}
		if f, err := t.Float64(); err == nil {
			return f
		}
		return t
	}
	return v
}
