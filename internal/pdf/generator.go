// Package pdf provides the built-in PDF generator.
package pdf

import (
	"context"
	"sync"
)

// Generator generates PDFs by running the fagus program. Go inlines the URLs
// the Fetch Policy allows as data: URIs and the engine loads nothing but those.
type Generator struct {
	mu     sync.RWMutex
	path   string                // empty = DefaultEnginePath
	cache  map[string]EngineInfo // resolved path -> probe result
	limits FetchLimits
}

// NewGenerator creates a generator that uses the default engine
// (MAKEREPORT_PDF_ENGINE, else fagus). The environment is read at render time.
func NewGenerator() *Generator {
	return &Generator{cache: map[string]EngineInfo{}}
}

// SetEnginePath sets the engine path; empty selects the default. It drops
// every cached probe result and is safe to call during renders.
func (g *Generator) SetEnginePath(path string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.path = path
	g.cache = map[string]EngineInfo{}
}

// EnginePath returns the configured path; empty means the default.
func (g *Generator) EnginePath() string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.path
}

// SetFetchLimits sets the resource fetch limits. A render uses the limits in
// force when it starts.
func (g *Generator) SetFetchLimits(l FetchLimits) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.limits = l
}

// engine returns the cached probe result for the resolved path or probes it.
func (g *Generator) engine(ctx context.Context, path string) EngineInfo {
	g.mu.RLock()
	info, ok := g.cache[path]
	g.mu.RUnlock()
	if ok {
		return info
	}
	info = Probe(ctx, path)
	if ctx.Err() != nil || !info.Ready() {
		// A cancelled probe says nothing about the engine, and an engine that
		// is not ready may be installed or upgraded before the next render.
		return info
	}
	g.mu.Lock()
	g.cache[path] = info
	g.mu.Unlock()
	return info
}

func (g *Generator) forget(path string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.cache, path)
}

// Generate renders the given HTML document to PDF bytes under an empty
// FetchPolicy: every URL except data: is blocked.
func (g *Generator) Generate(ctx context.Context, htmlContent []byte) ([]byte, error) {
	return g.GenerateWithPolicy(ctx, htmlContent, FetchPolicy{})
}

// GenerateWithPolicy renders the given HTML document to PDF bytes, inlining
// only the URLs the policy allows. Blocked URLs are skipped; the render still
// succeeds. An engine that is not ready yields an *EngineError and nothing is
// run.
func (g *Generator) GenerateWithPolicy(
	ctx context.Context, htmlContent []byte, p FetchPolicy,
) ([]byte, error) {
	g.mu.RLock()
	path := g.path
	limits := g.limits
	g.mu.RUnlock()
	if path == "" {
		path = DefaultEnginePath()
	}

	info := g.engine(ctx, path)
	if !info.Ready() {
		return nil, info.Problem
	}

	doc, err := InlineResources(ctx, htmlContent, p, InlineOptions{FetchLimits: limits})
	if err != nil {
		return nil, err
	}

	pdfData, err := renderFagus(ctx, path, doc)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		g.forget(path) // probe again on the next render
		return nil, &EngineError{Code: CodeFailed, Path: path, Err: err}
	}
	return pdfData, nil
}
