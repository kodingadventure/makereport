package makereport

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Handler returns an http.Handler that serves the REST API and the embedded
// designer UI. It reads the base path and the body size limit when called, so
// call SetBasePath and SetMaxBodySize first.
//
// The handler matches the full request path, base path included: mount it
// without http.StripPrefix. A base path containing "{" or "}" makes the
// underlying http.ServeMux panic.
func (e *Engine) Handler() http.Handler {
	mux := http.NewServeMux()
	e.registerAPI(mux)
	e.registerAPINotFound(mux)
	e.serveUI(mux)

	limit := e.maxBodySize
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body == nil {
			r.Body = http.NoBody
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		mux.ServeHTTP(w, r)
	})
}

// registerAPI adds the REST routes under basePath + "/api".
func (e *Engine) registerAPI(mux *http.ServeMux) {
	api := e.basePath + "/api"

	// Template CRUD (optional — rendering never requires stored templates)
	mux.HandleFunc("POST "+api+"/templates", e.createTemplateHandler)
	mux.HandleFunc("GET "+api+"/templates", e.listTemplatesHandler)
	mux.HandleFunc("GET "+api+"/templates/by-slug/{slug}", e.getTemplateBySlugHandler)
	// The empty slug is answered 400 by the handler instead of falling through to the UI shell.
	mux.HandleFunc("GET "+api+"/templates/by-slug/{$}", e.getTemplateBySlugHandler)
	mux.HandleFunc("GET "+api+"/templates/{id}", e.getTemplateHandler)
	mux.HandleFunc("PUT "+api+"/templates/{id}", e.updateTemplateHandler)
	mux.HandleFunc("DELETE "+api+"/templates/{id}", e.deleteTemplateHandler)

	// Data sources
	mux.HandleFunc("GET "+api+"/data-sources", e.listDataSourcesHandler)
	mux.HandleFunc("POST "+api+"/data-sources/{type}/test-fetch", e.testDataSourceHandler)

	// Assets & fonts
	mux.HandleFunc("POST "+api+"/assets", e.uploadAssetHandler)
	mux.HandleFunc("GET "+api+"/assets", e.listAssetsHandler)
	mux.HandleFunc("GET "+api+"/assets/{id}/content", e.assetContentHandler)
	mux.HandleFunc("DELETE "+api+"/assets/{id}", e.deleteAssetHandler)
	mux.HandleFunc("GET "+api+"/fonts", e.listFontsHandler)
	mux.HandleFunc("POST "+api+"/fonts/rescan", e.rescanFontsHandler)
	mux.HandleFunc("GET "+api+"/images", e.listImagesHandler)
	mux.HandleFunc("POST "+api+"/images/rescan", e.rescanImagesHandler)

	// Rendering — config + data are provided inline in the request body
	mux.HandleFunc("POST "+api+"/render/preview", e.renderPreviewHandler)
	mux.HandleFunc("POST "+api+"/render/pdf", e.renderPDFHandler)
	mux.HandleFunc("POST "+api+"/render/preview-by-slug/{slug}", e.renderPreviewBySlugHandler)
	mux.HandleFunc("POST "+api+"/render/pdf-by-slug/{slug}", e.renderPDFBySlugHandler)
	mux.HandleFunc("POST "+api+"/render/validate-expression", e.validateExpressionHandler)
}

// registerAPINotFound answers every request under basePath + "/api/" that
// matches no API route with a JSON 404, so it never falls through to the UI
// shell. A known path with the wrong method keeps the 405 (and Allow header)
// ServeMux gives it.
func (e *Engine) registerAPINotFound(mux *http.ServeMux) {
	routes := http.NewServeMux()
	e.registerAPI(routes)

	// One pattern per method: a method-less "/api/" would conflict with the
	// UI shell's "GET /" in ServeMux.
	notFound := func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := routes.Handler(r); pattern == "" && !pathHasRoute(routes, r) {
			e.codeJSON(w, http.StatusNotFound, "route-not-found", "route not found")
			return
		}
		// Reached for a known path with the wrong method (or a method-less
		// match); let the route table answer, 405 included.
		routes.ServeHTTP(w, r)
	}
	for _, m := range apiMethods {
		mux.HandleFunc(m+" "+e.basePath+"/api/", notFound)
	}
}

var apiMethods = []string{
	http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
	http.MethodDelete, http.MethodOptions,
}

// pathHasRoute reports whether the route table has a route for r's path under
// some other method.
func pathHasRoute(routes *http.ServeMux, r *http.Request) bool {
	for _, m := range apiMethods {
		probe := r.Clone(r.Context())
		probe.Method = m
		if _, pattern := routes.Handler(probe); pattern != "" {
			return true
		}
	}
	return false
}

// createTemplateHandler handles POST /api/templates
func (e *Engine) createTemplateHandler(w http.ResponseWriter, r *http.Request) {
	req := &CreateTemplateRequest{}
	if !e.bindJSON(w, r, req) {
		return
	}
	if req.Name == "" {
		e.codeJSON(w, http.StatusBadRequest, "name-required", "name is required")
		return
	}
	if req.DataSource.Type != "" && !e.dataSourceRegistry.Exists(req.DataSource.Type) {
		e.codeJSON(w, http.StatusBadRequest, "data-source-not-found",
			fmt.Sprintf("data source not found: %s", req.DataSource.Type), "type", req.DataSource.Type)
		return
	}
	if req.Slug != "" {
		taken, err := e.slugTaken(r.Context(), req.Slug, "")
		if err != nil {
			e.errorJSON(w, r, http.StatusInternalServerError, err)
			return
		}
		if taken {
			e.slugInUseJSON(w, req.Slug)
			return
		}
	}

	now := time.Now()
	template := &Template{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Slug:        req.Slug,
		DataSource:  req.DataSource,
		Config:      req.Config,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := e.storage.Create(r.Context(), template); err != nil {
		if errors.Is(err, ErrSlugInUse) {
			e.slugInUseJSON(w, template.Slug)
			return
		}
		e.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	e.writeJSON(w, http.StatusCreated, template)
}

// listTemplatesHandler handles GET /api/templates
func (e *Engine) listTemplatesHandler(w http.ResponseWriter, r *http.Request) {
	skip, limit := pageParams(r)

	templates, err := e.storage.List(r.Context(), skip, limit)
	if err != nil {
		e.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	e.writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  templates,
		"skip":  skip,
		"limit": limit,
	})
}

// getTemplateHandler handles GET /api/templates/{id}
func (e *Engine) getTemplateHandler(w http.ResponseWriter, r *http.Request) {
	template, err := e.storage.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		e.storageLookupError(w, r, err)
		return
	}
	e.writeJSON(w, http.StatusOK, template)
}

// getTemplateBySlugHandler handles GET /api/templates/by-slug/{slug}
func (e *Engine) getTemplateBySlugHandler(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		e.codeJSON(w, http.StatusBadRequest, "slug-required", "slug is required")
		return
	}
	template, err := e.storage.GetBySlug(r.Context(), slug)
	if err != nil {
		e.storageLookupError(w, r, err)
		return
	}
	e.writeJSON(w, http.StatusOK, template)
}

// storageLookupError answers a failed Storage lookup: 404 when err wraps
// ErrNotFound, otherwise 500 (the error is logged, not shown).
func (e *Engine) storageLookupError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		e.codeJSON(w, http.StatusNotFound, "template-not-found", "Template not found")
		return
	}
	e.errorJSON(w, r, http.StatusInternalServerError, err)
}

// slugInUseJSON answers 409 slug-in-use.
func (e *Engine) slugInUseJSON(w http.ResponseWriter, slug string) {
	e.codeJSON(w, http.StatusConflict, "slug-in-use",
		fmt.Sprintf("slug already in use: %s", slug), "slug", slug)
}

// slugTaken reports whether slug is already used by a template other than
// excludeID. slug must be non-empty; callers check that before calling. An
// unknown slug is (false, nil); any other storage error is returned, so a
// failing store is never mistaken for a free slug. This check is a fast path;
// the storage's ErrSlugInUse is what settles a race.
func (e *Engine) slugTaken(ctx context.Context, slug, excludeID string) (bool, error) {
	existing, err := e.storage.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return existing.ID != excludeID, nil
}

// updateTemplateHandler handles PUT /api/templates/{id}
func (e *Engine) updateTemplateHandler(w http.ResponseWriter, r *http.Request) {
	req := &UpdateTemplateRequest{}
	if !e.bindJSON(w, r, req) {
		return
	}

	stored, err := e.storage.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		e.storageLookupError(w, r, err)
		return
	}
	// Edit a copy: an in-memory storage returns its own pointer, and a request
	// rejected below must not change the stored template.
	edited := *stored
	template := &edited

	if req.Name != "" {
		template.Name = req.Name
	}
	if req.Description != nil {
		template.Description = *req.Description
	}
	if req.Slug != nil {
		if *req.Slug != "" {
			taken, err := e.slugTaken(r.Context(), *req.Slug, template.ID)
			if err != nil {
				e.errorJSON(w, r, http.StatusInternalServerError, err)
				return
			}
			if taken {
				e.slugInUseJSON(w, *req.Slug)
				return
			}
		}
		template.Slug = *req.Slug
	}
	if req.DataSource != nil {
		if req.DataSource.Type != "" && !e.dataSourceRegistry.Exists(req.DataSource.Type) {
			e.codeJSON(w, http.StatusBadRequest, "data-source-not-found",
				fmt.Sprintf("data source not found: %s", req.DataSource.Type), "type", req.DataSource.Type)
			return
		}
		template.DataSource = *req.DataSource
	}
	if req.Config != nil {
		template.Config = *req.Config
	}
	template.UpdatedAt = time.Now()

	if err := e.storage.Update(r.Context(), template); err != nil {
		if errors.Is(err, ErrSlugInUse) {
			e.slugInUseJSON(w, template.Slug)
			return
		}
		e.storageLookupError(w, r, err)
		return
	}

	e.writeJSON(w, http.StatusOK, template)
}

// deleteTemplateHandler handles DELETE /api/templates/{id}
func (e *Engine) deleteTemplateHandler(w http.ResponseWriter, r *http.Request) {
	if err := e.storage.Delete(r.Context(), r.PathValue("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			e.codeJSON(w, http.StatusNotFound, "template-not-found", "Template not found")
			return
		}
		e.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	writeNoContent(w)
}

// listDataSourcesHandler handles GET /api/data-sources
func (e *Engine) listDataSourcesHandler(w http.ResponseWriter, r *http.Request) {
	names := e.dataSourceRegistry.Names()
	e.writeJSON(w, http.StatusOK, map[string]interface{}{"data": names, "params": e.declaredParams(names)})
}

// declaredParams returns the parameters of the named data sources that declare
// any. The map is never nil, so it is always a JSON object.
func (e *Engine) declaredParams(names []string) map[string][]DataSourceParam {
	params := map[string][]DataSourceParam{}
	for _, name := range names {
		describer, ok := e.dataSourceRegistry.Get(name).(ParamDescriber)
		if !ok {
			continue
		}
		// A copy: the defaults must not be written into the data source's slice.
		declared := slices.Clone(describer.Params())
		for i := range declared {
			if declared[i].Type == "" {
				declared[i].Type = ParamText
			}
		}
		if len(declared) > 0 {
			params[name] = declared
		}
	}
	return params
}

// testDataSourceHandler handles POST /api/data-sources/{type}/test-fetch
func (e *Engine) testDataSourceHandler(w http.ResponseWriter, r *http.Request) {
	sourceType := r.PathValue("type")
	req := &TestDataSourceRequest{}
	if !e.bindJSON(w, r, req) {
		return
	}

	source := e.dataSourceRegistry.Get(sourceType)
	if source == nil {
		e.codeJSON(w, http.StatusNotFound, "data-source-not-found",
			fmt.Sprintf("Data source not found: %s", sourceType), "type", sourceType)
		return
	}

	if err := source.TestConnection(r.Context()); err != nil {
		e.stageError(w, r, http.StatusInternalServerError, "Connection failed", err)
		return
	}

	raw, err := source.Fetch(r.Context(), req.Params)
	if err != nil {
		e.stageError(w, r, http.StatusInternalServerError, "Fetch failed", err)
		return
	}
	data, err := normalizeFetchResult(raw)
	if err != nil {
		e.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	schemaTree := InferSchema(data)

	e.writeJSON(w, http.StatusOK, &TestDataSourceResponse{
		Success:    true,
		SampleData: data,
		SchemaTree: schemaTree,
	})
}

// normalizeFetchResult converts a DataSource.Fetch result into the shape
// expected by the render pipeline and schema inference: []map[string]interface{}
// becomes []interface{} (row array), map[string]interface{} passes through
// unchanged (single object). Any other shape is rejected with an error naming
// the offending Go type.
func normalizeFetchResult(data interface{}) (interface{}, error) {
	switch v := data.(type) {
	case []map[string]interface{}:
		generic := make([]interface{}, len(v))
		for i, row := range v {
			generic[i] = row
		}
		return generic, nil
	case map[string]interface{}:
		return v, nil
	default:
		return nil, PublicError(fmt.Errorf("unsupported data source fetch result type: %T", data))
	}
}

// resolveRenderData returns the data for a render request: inline data wins;
// otherwise data is fetched from the referenced registered data source.
func (e *Engine) resolveRenderData(ctx context.Context, req *RenderRequest) (interface{}, error) {
	if req.Data != nil {
		return req.Data, nil
	}
	if req.DataSource == nil || req.DataSource.Type == "" {
		return nil, nil
	}
	source := e.dataSourceRegistry.Get(req.DataSource.Type)
	if source == nil {
		return nil, PublicError(withCode("data-source-not-found",
			fmt.Errorf("data source not found: %s", req.DataSource.Type), "type", req.DataSource.Type))
	}
	raw, err := source.Fetch(ctx, req.DataSource.StaticParams)
	if err != nil {
		return nil, fmt.Errorf("fetch failed: %w", err)
	}
	return normalizeFetchResult(raw)
}

// renderPreviewHandler handles POST /api/render/preview
func (e *Engine) renderPreviewHandler(w http.ResponseWriter, r *http.Request) {
	req := &RenderRequest{}
	if !e.bindJSON(w, r, req) {
		return
	}

	data, err := e.resolveRenderData(r.Context(), req)
	if err != nil {
		e.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	resp, err := e.buildPreviewResponse(r.Context(), &req.Config, data)
	if err != nil {
		e.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	e.writeJSON(w, http.StatusOK, resp)
}

// buildPreviewResponse renders config+data to HTML and, alongside it, walks
// the template for unresolved field paths (business rule: preview render
// warns on likely typo'd/renamed data source fields — see
// Engine.FindUnresolvedFields). Shared by both preview render entry points
// so they report unresolved fields consistently.
func (e *Engine) buildPreviewResponse(
	ctx context.Context, config *ReportConfig, data interface{},
) (*PreviewResponse, error) {
	html, err := e.RenderHTML(ctx, config, data)
	if err != nil {
		return nil, err
	}

	unresolved, err := e.FindUnresolvedFields(ctx, config, data)
	if err != nil {
		return nil, err
	}

	csp := previewCSP(e.baseURL, e.allowedHosts)
	blocked := findBlockedURLs(html, previewPolicy(e.baseURL, e.allowedHosts))

	return &PreviewResponse{
		HTML:             injectPreviewCSP(html, csp),
		UnresolvedFields: unresolved,
		BlockedURLs:      blocked,
	}, nil
}

// renderPDFHandler handles POST /api/render/pdf
func (e *Engine) renderPDFHandler(w http.ResponseWriter, r *http.Request) {
	req := &RenderRequest{}
	if !e.bindJSON(w, r, req) {
		return
	}

	data, err := e.resolveRenderData(r.Context(), req)
	if err != nil {
		e.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	pdfData, err := e.RenderPDF(r.Context(), &req.Config, data)
	if err != nil {
		e.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	writeBytes(w, "application/pdf", pdfData)
}

// resolveBySlug looks up a template by slug and builds a RenderRequest from
// the stored template's config + data source combined with the client-provided
// parameters. Returns the request and template, or an error.
func (e *Engine) resolveBySlug(r *http.Request) (*RenderRequest, *Template, error) {
	slug := r.PathValue("slug")
	if slug == "" {
		return nil, nil, errSlugRequired
	}

	template, err := e.storage.GetBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil, PublicError(withCode("template-not-found", fmt.Errorf("%w: %s", errSlugNotFound, slug)))
		}
		return nil, nil, err
	}

	req := &RenderBySlugRequest{}
	if err := readOptionalJSON(r, req); err != nil {
		if errors.Is(err, errRequestTooLarge) {
			return nil, nil, err
		}
		return nil, nil, errInvalidBody
	}

	if !e.allowSlugClientData && (req.Data != nil || len(req.StaticParams) > 0) {
		return nil, nil, errSlugClientData
	}

	renderReq := &RenderRequest{
		Config: template.Config,
	}
	if req.Data != nil {
		renderReq.Data = req.Data
	} else {
		params := req.StaticParams
		if len(params) == 0 {
			params = template.DataSource.StaticParams
		}
		renderReq.DataSource = &DataSourceConfig{
			Type:         template.DataSource.Type,
			StaticParams: params,
		}
	}

	return renderReq, template, nil
}

// errSlugNotFound marks the public "template not found for slug" error that
// resolveBySlug builds for an unknown slug; slugErrorStatus answers 404 for it.
var errSlugNotFound = errors.New("template not found for slug")

// slugErrorStatus maps a resolveBySlug error to its HTTP status: malformed
// input is 400, an unknown slug 404, anything else (a failing Storage) 500.
func slugErrorStatus(err error) int {
	if errors.Is(err, errSlugRequired) || errors.Is(err, errInvalidBody) {
		return http.StatusBadRequest
	}
	if errors.Is(err, errSlugClientData) {
		return http.StatusForbidden
	}
	if errors.Is(err, errRequestTooLarge) {
		return http.StatusRequestEntityTooLarge
	}
	if errors.Is(err, errSlugNotFound) {
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// renderPreviewBySlugHandler handles POST /api/render/preview-by-slug/{slug}
func (e *Engine) renderPreviewBySlugHandler(w http.ResponseWriter, r *http.Request) {
	renderReq, _, err := e.resolveBySlug(r)
	if err != nil {
		e.errorJSON(w, r, slugErrorStatus(err), err)
		return
	}

	data, err := e.resolveRenderData(r.Context(), renderReq)
	if err != nil {
		e.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	resp, err := e.buildPreviewResponse(r.Context(), &renderReq.Config, data)
	if err != nil {
		e.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	e.writeJSON(w, http.StatusOK, resp)
}

// renderPDFBySlugHandler handles POST /api/render/pdf-by-slug/{slug}
func (e *Engine) renderPDFBySlugHandler(w http.ResponseWriter, r *http.Request) {
	renderReq, _, err := e.resolveBySlug(r)
	if err != nil {
		e.errorJSON(w, r, slugErrorStatus(err), err)
		return
	}

	data, err := e.resolveRenderData(r.Context(), renderReq)
	if err != nil {
		e.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	pdfData, err := e.RenderPDF(r.Context(), &renderReq.Config, data)
	if err != nil {
		e.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	writeBytes(w, "application/pdf", pdfData)
}

// validateExpressionHandler handles POST /api/render/validate-expression
func (e *Engine) validateExpressionHandler(w http.ResponseWriter, r *http.Request) {
	req := &ValidateExpressionRequest{}
	if !e.bindJSON(w, r, req) {
		return
	}

	if err := e.ValidateExpression(r.Context(), req.Expression); err != nil {
		e.writeJSON(w, http.StatusOK, &ValidateExpressionResponse{Valid: false, Error: err.Error()})
		return
	}
	e.writeJSON(w, http.StatusOK, &ValidateExpressionResponse{Valid: true})
}
