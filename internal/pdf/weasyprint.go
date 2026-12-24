// Package pdf provides the built-in PDF generator.
package pdf

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
)

// WeasyPrintGenerator generates PDFs by running an engine: a Python
// interpreter (`<path> -m weasyprint`), the weasyprint command or the fagus
// program. Go inlines the URLs the Fetch Policy allows as data: URIs and the
// engine loads nothing but those.
type WeasyPrintGenerator struct {
	mu     sync.RWMutex
	path   string                // empty = DefaultEnginePath
	cache  map[string]EngineInfo // resolved path -> probe result
	limits FetchLimits
}

// NewWeasyPrintGenerator creates a generator that uses the default engine
// (GOWEASY_PDF_ENGINE, else python3). The environment is read at render time.
func NewWeasyPrintGenerator() *WeasyPrintGenerator {
	return &WeasyPrintGenerator{cache: map[string]EngineInfo{}}
}

// SetEnginePath sets the engine path; empty selects the default. It drops
// every cached probe result and is safe to call during renders.
func (w *WeasyPrintGenerator) SetEnginePath(path string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.path = path
	w.cache = map[string]EngineInfo{}
}

// EnginePath returns the configured path; empty means the default.
func (w *WeasyPrintGenerator) EnginePath() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.path
}

// SetFetchLimits sets the resource fetch limits. A render uses the limits in
// force when it starts.
func (w *WeasyPrintGenerator) SetFetchLimits(l FetchLimits) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.limits = l
}

// engine returns the cached probe result for the resolved path or probes it.
func (w *WeasyPrintGenerator) engine(ctx context.Context, path string) EngineInfo {
	w.mu.RLock()
	info, ok := w.cache[path]
	w.mu.RUnlock()
	if ok {
		return info
	}
	info = Probe(ctx, path)
	if ctx.Err() != nil || !info.Ready() {
		// A cancelled probe says nothing about the engine, and an engine that
		// is not ready may be installed or upgraded before the next render.
		return info
	}
	w.mu.Lock()
	w.cache[path] = info
	w.mu.Unlock()
	return info
}

func (w *WeasyPrintGenerator) forget(path string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.cache, path)
}

// Generate renders the given HTML document to PDF bytes under an empty
// FetchPolicy: every URL except data: is blocked.
func (w *WeasyPrintGenerator) Generate(ctx context.Context, htmlContent []byte) ([]byte, error) {
	return w.GenerateWithPolicy(ctx, htmlContent, FetchPolicy{})
}

// GenerateWithPolicy renders the given HTML document to PDF bytes, inlining
// only the URLs the policy allows. Blocked URLs are skipped; the render still
// succeeds. An engine that is not ready yields an *EngineError and nothing is
// run.
func (w *WeasyPrintGenerator) GenerateWithPolicy(
	ctx context.Context, htmlContent []byte, p FetchPolicy,
) ([]byte, error) {
	w.mu.RLock()
	path := w.path
	limits := w.limits
	w.mu.RUnlock()
	if path == "" {
		path = DefaultEnginePath()
	}

	info := w.engine(ctx, path)
	if !info.Ready() {
		return nil, info.Problem
	}

	doc, err := InlineResources(ctx, htmlContent, p, InlineOptions{FetchLimits: limits})
	if err != nil {
		return nil, err
	}

	var pdfData []byte
	if info.Kind == KindFagus {
		pdfData, err = renderFagus(ctx, path, doc)
	} else {
		pdfData, err = renderWeasyPrint(ctx, info, doc)
	}
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		w.forget(path) // probe again on the next render
		return nil, &EngineError{Code: CodeFailed, Path: path, Err: err}
	}
	return pdfData, nil
}

// renderWeasyPrint runs WeasyPrint on one document.
func renderWeasyPrint(ctx context.Context, info EngineInfo, doc []byte) ([]byte, error) {
	out, err := os.CreateTemp(os.TempDir(), "goweasy-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp PDF: %w", err)
	}
	outPath := out.Name()
	_ = out.Close()
	defer func() { _ = os.Remove(outPath) }()

	args := []string{"--allowed-protocols", "data", "-p", "-e", "utf-8", "-q", "-", outPath}
	if info.Kind == KindPython {
		args = append([]string{"-m", "weasyprint"}, args...)
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, info.Path, args...)
	cmd.Stdin = bytes.NewReader(doc)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, stderr.String())
	}

	pdfData, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read PDF: %w", err)
	}
	return pdfData, nil
}
