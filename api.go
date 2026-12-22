package goweasy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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
func (gw *Goweasy) Handler() http.Handler {
	mux := http.NewServeMux()
	gw.registerAPI(mux)
	gw.registerAPINotFound(mux)
	gw.serveUI(mux)

	limit := gw.maxBodySize
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body == nil {
			r.Body = http.NoBody
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		mux.ServeHTTP(w, r)
	})
}

// registerAPI adds the REST routes under basePath + "/api".
func (gw *Goweasy) registerAPI(mux *http.ServeMux) {
	api := gw.basePath + "/api"

	// Template CRUD (optional — rendering never requires stored templates)
	mux.HandleFunc("POST "+api+"/templates", gw.createTemplateHandler)
	mux.HandleFunc("GET "+api+"/templates", gw.listTemplatesHandler)
	mux.HandleFunc("GET "+api+"/templates/by-slug/{slug}", gw.getTemplateBySlugHandler)
	// The empty slug is answered 400 by the handler instead of falling through to the UI shell.
	mux.HandleFunc("GET "+api+"/templates/by-slug/{$}", gw.getTemplateBySlugHandler)
	mux.HandleFunc("GET "+api+"/templates/{id}", gw.getTemplateHandler)
	mux.HandleFunc("PUT "+api+"/templates/{id}", gw.updateTemplateHandler)
	mux.HandleFunc("DELETE "+api+"/templates/{id}", gw.deleteTemplateHandler)

	// Data sources
	mux.HandleFunc("GET "+api+"/data-sources", gw.listDataSourcesHandler)
	mux.HandleFunc("POST "+api+"/data-sources/{type}/test-fetch", gw.testDataSourceHandler)

	// Assets & fonts
	mux.HandleFunc("POST "+api+"/assets", gw.uploadAssetHandler)
	mux.HandleFunc("GET "+api+"/assets", gw.listAssetsHandler)
	mux.HandleFunc("GET "+api+"/assets/{id}/content", gw.assetContentHandler)
	mux.HandleFunc("DELETE "+api+"/assets/{id}", gw.deleteAssetHandler)
	mux.HandleFunc("GET "+api+"/fonts", gw.listFontsHandler)
	mux.HandleFunc("POST "+api+"/fonts/rescan", gw.rescanFontsHandler)
	mux.HandleFunc("GET "+api+"/images", gw.listImagesHandler)
	mux.HandleFunc("POST "+api+"/images/rescan", gw.rescanImagesHandler)

	// Rendering — config + data are provided inline in the request body
	mux.HandleFunc("POST "+api+"/render/preview", gw.renderPreviewHandler)
	mux.HandleFunc("POST "+api+"/render/pdf", gw.renderPDFHandler)
	mux.HandleFunc("POST "+api+"/render/preview-by-slug/{slug}", gw.renderPreviewBySlugHandler)
	mux.HandleFunc("POST "+api+"/render/pdf-by-slug/{slug}", gw.renderPDFBySlugHandler)
	mux.HandleFunc("POST "+api+"/render/validate-expression", gw.validateExpressionHandler)
}

// registerAPINotFound answers every request under basePath + "/api/" that
// matches no API route with a JSON 404, so it never falls through to the UI
// shell. A known path with the wrong method keeps the 405 (and Allow header)
// ServeMux gives it.
func (gw *Goweasy) registerAPINotFound(mux *http.ServeMux) {
	routes := http.NewServeMux()
	gw.registerAPI(routes)

	// One pattern per method: a method-less "/api/" would conflict with the
	// UI shell's "GET /" in ServeMux.
	notFound := func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := routes.Handler(r); pattern == "" && !pathHasRoute(routes, r) {
			gw.codeJSON(w, http.StatusNotFound, "route-not-found", "route not found")
			return
		}
		// Reached for a known path with the wrong method (or a method-less
		// match); let the route table answer, 405 included.
		routes.ServeHTTP(w, r)
	}
	for _, m := range apiMethods {
		mux.HandleFunc(m+" "+gw.basePath+"/api/", notFound)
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
func (gw *Goweasy) createTemplateHandler(w http.ResponseWriter, r *http.Request) {
	req := &CreateTemplateRequest{}
	if !gw.bindJSON(w, r, req) {
		return
	}
	if req.Name == "" {
		gw.codeJSON(w, http.StatusBadRequest, "name-required", "name is required")
		return
	}
	if req.DataSource.Type != "" && !gw.dataSourceRegistry.Exists(req.DataSource.Type) {
		gw.codeJSON(w, http.StatusBadRequest, "data-source-not-found",
			fmt.Sprintf("data source not found: %s", req.DataSource.Type), "type", req.DataSource.Type)
		return
	}
	if req.Slug != "" {
		taken, err := gw.slugTaken(r.Context(), req.Slug, "")
		if err != nil {
			gw.errorJSON(w, r, http.StatusInternalServerError, err)
			return
		}
		if taken {
			gw.slugInUseJSON(w, req.Slug)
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

	if err := gw.storage.Create(r.Context(), template); err != nil {
		if errors.Is(err, ErrSlugInUse) {
			gw.slugInUseJSON(w, template.Slug)
			return
		}
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	gw.writeJSON(w, http.StatusCreated, template)
}

// listTemplatesHandler handles GET /api/templates
func (gw *Goweasy) listTemplatesHandler(w http.ResponseWriter, r *http.Request) {
	skip := queryInt(r, "skip", 0)
	limit := queryInt(r, "limit", 50)
	if limit > 100 {
		limit = 100
	}

	templates, err := gw.storage.List(r.Context(), skip, limit)
	if err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	gw.writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  templates,
		"skip":  skip,
		"limit": limit,
	})
}

// getTemplateHandler handles GET /api/templates/{id}
func (gw *Goweasy) getTemplateHandler(w http.ResponseWriter, r *http.Request) {
	template, err := gw.storage.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		gw.storageLookupError(w, r, err)
		return
	}
	gw.writeJSON(w, http.StatusOK, template)
}

// getTemplateBySlugHandler handles GET /api/templates/by-slug/{slug}
func (gw *Goweasy) getTemplateBySlugHandler(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		gw.codeJSON(w, http.StatusBadRequest, "slug-required", "slug is required")
		return
	}
	template, err := gw.storage.GetBySlug(r.Context(), slug)
	if err != nil {
		gw.storageLookupError(w, r, err)
		return
	}
	gw.writeJSON(w, http.StatusOK, template)
}

// storageLookupError answers a failed Storage lookup: 404 when err wraps
// ErrNotFound, otherwise 500 (the error is logged, not shown).
func (gw *Goweasy) storageLookupError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		gw.codeJSON(w, http.StatusNotFound, "template-not-found", "Template not found")
		return
	}
	gw.errorJSON(w, r, http.StatusInternalServerError, err)
}

// slugInUseJSON answers 409 slug-in-use.
func (gw *Goweasy) slugInUseJSON(w http.ResponseWriter, slug string) {
	gw.codeJSON(w, http.StatusConflict, "slug-in-use",
		fmt.Sprintf("slug already in use: %s", slug), "slug", slug)
}

// slugTaken reports whether slug is already used by a template other than
// excludeID. slug must be non-empty; callers check that before calling. An
// unknown slug is (false, nil); any other storage error is returned, so a
// failing store is never mistaken for a free slug. This check is a fast path;
// the storage's ErrSlugInUse is what settles a race.
func (gw *Goweasy) slugTaken(ctx context.Context, slug, excludeID string) (bool, error) {
	existing, err := gw.storage.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return existing.ID != excludeID, nil
}

// updateTemplateHandler handles PUT /api/templates/{id}
func (gw *Goweasy) updateTemplateHandler(w http.ResponseWriter, r *http.Request) {
	req := &UpdateTemplateRequest{}
	if !gw.bindJSON(w, r, req) {
		return
	}

	template, err := gw.storage.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		gw.storageLookupError(w, r, err)
		return
	}

	if req.Name != "" {
		template.Name = req.Name
	}
	if req.Description != "" {
		template.Description = req.Description
	}
	if req.Slug != nil {
		if *req.Slug != "" {
			taken, err := gw.slugTaken(r.Context(), *req.Slug, template.ID)
			if err != nil {
				gw.errorJSON(w, r, http.StatusInternalServerError, err)
				return
			}
			if taken {
				gw.slugInUseJSON(w, *req.Slug)
				return
			}
		}
		template.Slug = *req.Slug
	}
	if req.DataSource != nil {
		if req.DataSource.Type != "" && !gw.dataSourceRegistry.Exists(req.DataSource.Type) {
			gw.codeJSON(w, http.StatusBadRequest, "data-source-not-found",
				fmt.Sprintf("data source not found: %s", req.DataSource.Type), "type", req.DataSource.Type)
			return
		}
		template.DataSource = *req.DataSource
	}
	if req.Config != nil {
		template.Config = *req.Config
	}
	template.UpdatedAt = time.Now()

	if err := gw.storage.Update(r.Context(), template); err != nil {
		if errors.Is(err, ErrSlugInUse) {
			gw.slugInUseJSON(w, template.Slug)
			return
		}
		gw.storageLookupError(w, r, err)
		return
	}

	gw.writeJSON(w, http.StatusOK, template)
}

// deleteTemplateHandler handles DELETE /api/templates/{id}
func (gw *Goweasy) deleteTemplateHandler(w http.ResponseWriter, r *http.Request) {
	if err := gw.storage.Delete(r.Context(), r.PathValue("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			gw.codeJSON(w, http.StatusNotFound, "template-not-found", "Template not found")
			return
		}
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	writeNoContent(w)
}

// listDataSourcesHandler handles GET /api/data-sources
func (gw *Goweasy) listDataSourcesHandler(w http.ResponseWriter, r *http.Request) {
	gw.writeJSON(w, http.StatusOK, map[string]interface{}{"data": gw.dataSourceRegistry.Names()})
}

// testDataSourceHandler handles POST /api/data-sources/{type}/test-fetch
func (gw *Goweasy) testDataSourceHandler(w http.ResponseWriter, r *http.Request) {
	sourceType := r.PathValue("type")
	req := &TestDataSourceRequest{}
	if !gw.bindJSON(w, r, req) {
		return
	}

	source := gw.dataSourceRegistry.Get(sourceType)
	if source == nil {
		gw.codeJSON(w, http.StatusNotFound, "data-source-not-found",
			fmt.Sprintf("Data source not found: %s", sourceType), "type", sourceType)
		return
	}

	if err := source.TestConnection(r.Context()); err != nil {
		gw.stageError(w, r, http.StatusInternalServerError, "Connection failed", err)
		return
	}

	raw, err := source.Fetch(r.Context(), req.Params)
	if err != nil {
		gw.stageError(w, r, http.StatusInternalServerError, "Fetch failed", err)
		return
	}
	data, err := normalizeFetchResult(raw)
	if err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	schemaTree := InferSchema(data)

	gw.writeJSON(w, http.StatusOK, &TestDataSourceResponse{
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
func (gw *Goweasy) resolveRenderData(ctx context.Context, req *RenderRequest) (interface{}, error) {
	if req.Data != nil {
		return req.Data, nil
	}
	if req.DataSource == nil || req.DataSource.Type == "" {
		return nil, nil
	}
	source := gw.dataSourceRegistry.Get(req.DataSource.Type)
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
func (gw *Goweasy) renderPreviewHandler(w http.ResponseWriter, r *http.Request) {
	req := &RenderRequest{}
	if !gw.bindJSON(w, r, req) {
		return
	}

	data, err := gw.resolveRenderData(r.Context(), req)
	if err != nil {
		gw.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	resp, err := gw.buildPreviewResponse(r.Context(), &req.Config, data)
	if err != nil {
		gw.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	gw.writeJSON(w, http.StatusOK, resp)
}

// buildPreviewResponse renders config+data to HTML and, alongside it, walks
// the template for unresolved field paths (business rule: preview render
// warns on likely typo'd/renamed data source fields — see
// Goweasy.FindUnresolvedFields). Shared by both preview render entry points
// so they report unresolved fields consistently.
func (gw *Goweasy) buildPreviewResponse(
	ctx context.Context, config *ReportConfig, data interface{},
) (*PreviewResponse, error) {
	html, err := gw.RenderHTML(ctx, config, data)
	if err != nil {
		return nil, err
	}

	unresolved, err := gw.FindUnresolvedFields(ctx, config, data)
	if err != nil {
		return nil, err
	}

	csp := previewCSP(gw.baseURL, gw.allowedHosts)
	blocked := findBlockedURLs(html, previewPolicy(gw.baseURL, gw.allowedHosts))

	return &PreviewResponse{
		HTML:             injectPreviewCSP(html, csp),
		UnresolvedFields: unresolved,
		BlockedURLs:      blocked,
	}, nil
}

// renderPDFHandler handles POST /api/render/pdf
func (gw *Goweasy) renderPDFHandler(w http.ResponseWriter, r *http.Request) {
	req := &RenderRequest{}
	if !gw.bindJSON(w, r, req) {
		return
	}

	data, err := gw.resolveRenderData(r.Context(), req)
	if err != nil {
		gw.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	pdfData, err := gw.RenderPDF(r.Context(), &req.Config, data)
	if err != nil {
		gw.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	writeBytes(w, "application/pdf", pdfData)
}

// resolveBySlug looks up a template by slug and builds a RenderRequest from
// the stored template's config + data source combined with the client-provided
// parameters. Returns the request and template, or an error.
func (gw *Goweasy) resolveBySlug(r *http.Request) (*RenderRequest, *Template, error) {
	slug := r.PathValue("slug")
	if slug == "" {
		return nil, nil, errSlugRequired
	}

	template, err := gw.storage.GetBySlug(r.Context(), slug)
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

	if !gw.allowSlugClientData && (req.Data != nil || len(req.StaticParams) > 0) {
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
func (gw *Goweasy) renderPreviewBySlugHandler(w http.ResponseWriter, r *http.Request) {
	renderReq, _, err := gw.resolveBySlug(r)
	if err != nil {
		gw.errorJSON(w, r, slugErrorStatus(err), err)
		return
	}

	data, err := gw.resolveRenderData(r.Context(), renderReq)
	if err != nil {
		gw.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	resp, err := gw.buildPreviewResponse(r.Context(), &renderReq.Config, data)
	if err != nil {
		gw.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	gw.writeJSON(w, http.StatusOK, resp)
}

// renderPDFBySlugHandler handles POST /api/render/pdf-by-slug/{slug}
func (gw *Goweasy) renderPDFBySlugHandler(w http.ResponseWriter, r *http.Request) {
	renderReq, _, err := gw.resolveBySlug(r)
	if err != nil {
		gw.errorJSON(w, r, slugErrorStatus(err), err)
		return
	}

	data, err := gw.resolveRenderData(r.Context(), renderReq)
	if err != nil {
		gw.errorJSON(w, r, http.StatusBadRequest, err)
		return
	}

	pdfData, err := gw.RenderPDF(r.Context(), &renderReq.Config, data)
	if err != nil {
		gw.errorJSON(w, r, renderErrorStatus(err), err)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	writeBytes(w, "application/pdf", pdfData)
}

// validateExpressionHandler handles POST /api/render/validate-expression
func (gw *Goweasy) validateExpressionHandler(w http.ResponseWriter, r *http.Request) {
	req := &ValidateExpressionRequest{}
	if !gw.bindJSON(w, r, req) {
		return
	}

	if err := gw.ValidateExpression(r.Context(), req.Expression); err != nil {
		gw.writeJSON(w, http.StatusOK, &ValidateExpressionResponse{Valid: false, Error: err.Error()})
		return
	}
	gw.writeJSON(w, http.StatusOK, &ValidateExpressionResponse{Valid: true})
}
