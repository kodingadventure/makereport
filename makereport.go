// Package makereport is an embeddable report designer and rendering library.
// It provides raw Handlebars template rendering, pluggable data sources/storage,
// and a Fagus PDF pipeline — all behind a single http.Handler with
// an embedded React designer UI.
package makereport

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

	"github.com/kodingadventure/makereport/internal/handlebars"
	"github.com/kodingadventure/makereport/internal/pdf"
	"github.com/kodingadventure/makereport/internal/renderer"
)

// Engine is the entry point of the library. Create it with New, wire in your storage, data
// sources and helpers, then either serve the HTTP API (Handler) or
// render programmatically (RenderHTML / RenderPDF).
type Engine struct {
	storage            Storage
	dataSourceRegistry *DataSourceRegistry
	builtinPDF         *pdf.Generator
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

// New creates an Engine with defaults: in-memory storage, Fagus PDF
// generation, and the built-in Handlebars helper set.
func New() *Engine {
	builtin := pdf.NewGenerator()
	return &Engine{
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
func (e *Engine) SetAllowSlugClientData(allow bool) {
	e.allowSlugClientData = allow
}

// SetAllowedHosts lists the hosts a template may load remote images,
// stylesheets and fonts from (PDF and preview). Empty means none.
// Entries: "cdn.example.com", "cdn.example.com:8443", "*.example.com".
func (e *Engine) SetAllowedHosts(hosts ...string) error {
	normalized, err := pdf.NormalizeHosts(hosts)
	if err != nil {
		return err
	}
	e.allowedHosts = normalized
	return nil
}

// SetStorage sets a custom storage implementation.
func (e *Engine) SetStorage(s Storage) {
	e.storage = s
}

// SetPDFGenerator sets a custom PDF generator. A nil g restores the built-in
// generator. It is safe to call while renders run: a render already
// started keeps the generator it began with.
func (e *Engine) SetPDFGenerator(g PDFGenerator) {
	e.pdfMu.Lock()
	defer e.pdfMu.Unlock()
	if g == nil {
		e.pdfGenerator = e.builtinPDF
		return
	}
	e.pdfGenerator = g
}

// SetPDFEngine sets the path of the engine the built-in generator runs: the
// fagus program. An empty path selects the default (MAKEREPORT_PDF_ENGINE, then
// fagus on PATH).
//
// It is safe to call while renders run; a render already started keeps the old
// path. It does not check the path: use CheckPDFEngine for that. It affects
// only the built-in generator, not one set with SetPDFGenerator.
func (e *Engine) SetPDFEngine(path string) {
	e.builtinPDF.SetEnginePath(path)
}

// SetPDFFetchLimits sets how much the built-in generator fetches for images,
// stylesheets and fonts. Per source it bounds time and size; per render it
// bounds the total size; it also bounds the depth of @import chains. A zero
// field selects the default (10s, 10 MiB, 50 MiB, depth 5). A source that
// goes over a limit is skipped and the PDF is still produced.
//
// It is safe to call at any time and affects only the built-in generator, not
// one set with SetPDFGenerator.
func (e *Engine) SetPDFFetchLimits(l PDFFetchLimits) {
	e.builtinPDF.SetFetchLimits(l)
}

// RegisterDataSource registers a named data source.
func (e *Engine) RegisterDataSource(name string, source DataSource) {
	e.dataSourceRegistry.Register(name, source)
}

// RegisterHelpers adds custom Handlebars helpers, available to every template.
// A registration replaces a built-in helper of the same name, except asset, the
// page tokens {{#page}} and {{#totalPages}} and, in headers and footers,
// continuationNotice.
func (e *Engine) RegisterHelpers(helpers map[string]interface{}) {
	for name, helper := range helpers {
		e.helpers[name] = helper
	}
}

// SetAssetStorage sets a custom asset storage implementation. If the given
// storage has a SetPublicBaseURL method, it receives the engine's base URL right
// away, which replaces one you set on the storage yourself.
func (e *Engine) SetAssetStorage(s AssetStorage) {
	e.assetStorage = s
	e.propagateBaseURL()
}

// SetFontStorage sets a custom font storage implementation.
func (e *Engine) SetFontStorage(s FontStorage) {
	e.fontStorage = s
}

// SetBaseURL sets the externally-reachable base URL for the mounted routes.
// If the active AssetStorage implements SetPublicBaseURL(string) — as the
// built-in LocalAssetStorage does — it's forwarded so the storage can build
// HTTP preview URLs for Assets.
func (e *Engine) SetBaseURL(url string) {
	e.baseURL = url
	e.propagateBaseURL()
}

// SetBasePath sets the URL path prefix under which Handler serves the
// API and the designer SPA (e.g. "/designer"), letting a consumer serve
// makereport alongside its own routes without the SPA
// catch-all swallowing unrelated paths. Must be called before Handler.
// path must start with "/" (a leading slash is added if missing); a trailing
// slash is trimmed. Leave unset (or "") to mount at the root.
func (e *Engine) SetBasePath(path string) {
	path = strings.TrimSuffix(path, "/")
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	e.basePath = path
}

// BasePath returns the path prefix set by SetBasePath, normalized; "" when
// makereport is mounted at the root.
func (e *Engine) BasePath() string {
	return e.basePath
}

// SetMaxBodySize sets the largest request body, in bytes, that Handler
// accepts; a bigger body is answered with 413. n <= 0 restores the default
// of 4 MiB. Must be called before Handler.
func (e *Engine) SetMaxBodySize(n int64) {
	if n <= 0 {
		n = defaultMaxBodySize
	}
	e.maxBodySize = n
}

// publicBaseURLSetter is the optional interface an AssetStorage implements to
// receive the externally-reachable base URL (see SetBaseURL).
type publicBaseURLSetter interface {
	SetPublicBaseURL(url string)
}

func (e *Engine) propagateBaseURL() {
	if s, ok := e.assetStorage.(publicBaseURLSetter); ok {
		s.SetPublicBaseURL(e.baseURL)
	}
}

// RenderHTML renders a ReportConfig with the given data into a complete HTML
// document (used for browser preview).
func (e *Engine) RenderHTML(ctx context.Context, config *ReportConfig, data interface{}) (string, error) {
	return e.render(ctx, config, data, false)
}

// RenderPDF renders a ReportConfig with the given data into PDF bytes.
func (e *Engine) RenderPDF(ctx context.Context, config *ReportConfig, data interface{}) ([]byte, error) {
	urls := &urlCollector{}
	html, err := e.renderTracked(ctx, config, data, true, urls)
	if err != nil {
		return nil, err
	}
	e.pdfMu.RLock()
	gen := e.pdfGenerator
	e.pdfMu.RUnlock()
	if g, ok := gen.(PolicyAwarePDFGenerator); ok {
		policy := FetchPolicy{AllowedHosts: e.allowedHosts, AllowedURLs: urls.list()}
		return g.GenerateWithPolicy(ctx, []byte(html), policy)
	}
	return gen.Generate(ctx, []byte(html))
}

// ValidateExpression checks that a Handlebars expression parses.
func (e *Engine) ValidateExpression(_ context.Context, expression string) error {
	if strings.TrimSpace(expression) == "" {
		return PublicError(errors.New("expression is empty"))
	}
	if _, err := handlebars.Parse(expression); err != nil {
		return PublicError(err)
	}
	return nil
}

// render is the shared render pipeline: normalise data, then render raw.
func (e *Engine) render(ctx context.Context, config *ReportConfig, data interface{}, forPDF bool) (string, error) {
	return e.renderTracked(ctx, config, data, forPDF, nil)
}

// renderTracked is render plus a collector that records every URL makereport
// itself emits into the document (assets, font faces). The PDF fetch policy
// allows exactly those URLs. urls may be nil.
func (e *Engine) renderTracked(
	ctx context.Context, config *ReportConfig, data interface{}, forPDF bool, urls *urlCollector,
) (string, error) {
	if config == nil {
		return "", errors.New("makereport: config is nil")
	}

	normalized, err := normalizeData(data)
	if err != nil {
		return "", fmt.Errorf("makereport: normalize data: %w", err)
	}

	return e.renderRaw(ctx, config, normalized, forPDF, urls)
}

// renderRaw renders the RawHTML Handlebars template and wraps it in a full
// document with RawCSS and @page settings from the layout. ctx and forPDF
// are threaded through to the asset resolver (ADR 0001) and font-face
// resolution (ADR 0002) so the same template yields file:// references for
// the PDF pass and HTTP/data: references for the browser preview pass.
func (e *Engine) renderRaw(
	ctx context.Context, config *ReportConfig, data interface{}, forPDF bool, urls *urlCollector,
) (string, error) {
	tplCtx := wrapTemplateContext(data)

	standIns := newAssetStandIns()
	resolve := e.assetResolver(ctx, forPDF, urls)
	if forPDF {
		resolveURL := resolve
		resolve = func(id string) string { return standIns.hide(resolveURL(id)) }
	}
	passHelpers := mergeHelpers(e.helpers, handlebars.AssetHelpers(resolve))

	headerHTML, headerCSS, err := e.renderRawHeaderFooter(
		ctx, config.RawHeaderHTML, tplCtx, "header", passHelpers, forPDF)
	if err != nil {
		return "", newTemplateError(fmt.Errorf("makereport: render raw header: %w", err))
	}

	footerHTML, footerCSS, err := e.renderRawHeaderFooter(
		ctx, config.RawFooterHTML, tplCtx, "footer", passHelpers, forPDF)
	if err != nil {
		return "", newTemplateError(fmt.Errorf("makereport: render raw footer: %w", err))
	}

	body, err := e.renderRawTemplateWithHelpers(ctx, config.RawHTML, tplCtx, passHelpers)
	if err != nil {
		return "", newTemplateError(fmt.Errorf("makereport: render raw template: %w", err))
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

	faces := e.resolveFontFaces(ctx, forPDF, urls)
	css := renderer.BuildFullCSS(config.Layout.toRenderer(), faces) + headerCSS + footerCSS + config.RawCSS
	return renderer.WrapHTMLDocument(standIns.restore(sb.String()), css), nil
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
func (e *Engine) assetResolver(ctx context.Context, forPDF bool, urls *urlCollector) func(string) string {
	return func(id string) string {
		if e.assetStorage == nil {
			return ""
		}
		url, err := e.assetStorage.ResolveURL(ctx, id, forPDF)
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
func (e *Engine) resolveFontFaces(ctx context.Context, forPDF bool, urls *urlCollector) []renderer.FontFaceRule {
	if e.fontStorage == nil || e.assetStorage == nil {
		return nil
	}

	fonts, err := e.fontStorage.ListFonts(ctx)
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
			url, err := e.assetStorage.ResolveURL(ctx, *face.assetID, forPDF)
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
// helper, a second sibling div for the notice. It also returns the CSS that
// div needs.
//
// A preview shows one long page, so its second div holds just the notice. In
// a PDF the notice belongs on every page but the first, and a page margin box
// can refer to one running element only. There the second div repeats the
// header/footer together with the notice, and renderer.ContinuationCSS puts it
// on page 2 onward.
//
// Templates without the helper leave the capture empty and render a single
// div.
func (e *Engine) renderRawHeaderFooter(
	ctx context.Context, tplStr string, tplCtx interface{}, class string,
	baseHelpers map[string]interface{}, forPDF bool,
) (html, css string, err error) {
	if strings.TrimSpace(tplStr) == "" {
		return "", "", nil
	}

	var notice strings.Builder
	helpers := captureContinuationNoticeHelpers(baseHelpers, &notice)
	mainContent, err := e.renderRawTemplateWithHelpers(ctx, tplStr, tplCtx, helpers)
	if err != nil {
		return "", "", err
	}

	html = fmt.Sprintf(`<div class="%s">%s</div>`, class, mainContent)
	if notice.Len() == 0 {
		return html, "", nil
	}

	noticeDiv := fmt.Sprintf(`<div class="continuation-notice-%s">%s</div>`, class, notice.String())
	if !forPDF {
		return html + noticeDiv, "", nil
	}
	next := fmt.Sprintf(`<div class="%s %s">%s%s</div>`,
		class, renderer.ContinuationClass(class), mainContent, noticeDiv)
	return html + next, renderer.ContinuationCSS(class), nil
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
func (e *Engine) renderRawTemplateWithHelpers(
	ctx context.Context, tplStr string, tplCtx interface{}, helpers map[string]interface{},
) (string, error) {
	if strings.TrimSpace(tplStr) == "" {
		return "", nil
	}
	tplStr = pageTokens.Replace(tplStr)
	tpl, err := handlebars.Parse(tplStr)
	if err != nil {
		return "", err
	}
	tpl.RegisterHelpers(helpers)
	out, err := handlebars.Exec(tpl, tplCtx)
	var pe *handlebars.PanicError
	if errors.As(err, &pe) {
		// The caller gets a general message, so a bug in a host's own helper
		// can only be found here.
		e.logger.WarnContext(ctx, "makereport: template render panicked", "panic", pe.Value, "stack", string(pe.Stack))
	}
	return out, err
}

// pageTokens swaps raw mode's page tokens for the spans that the CSS counters
// of renderer.BuildFullCSS fill in.
var pageTokens = strings.NewReplacer(
	"{{#page}}", `<span class="page-number pn-raw-page"></span>`,
	"{{#totalPages}}", `<span class="page-number pn-raw-total"></span>`,
)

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
