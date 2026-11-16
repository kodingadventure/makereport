// Package pdf provides the built-in WeasyPrint PDF generator.
package pdf

import (
	"bytes"
	"context"
	_ "embed" // render.py is embedded
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// renderScript is run as `python3 -c <script> input.html output.pdf` with the
// FetchPolicy as JSON on stdin. It renders through a url_fetcher that enforces
// the policy, which the plain `python3 -m weasyprint` CLI cannot do.
//
//go:embed render.py
var renderScript string

// WeasyPrintGenerator generates PDFs by invoking WeasyPrint through Python,
// with a URL fetch policy enforced inside the render process.
type WeasyPrintGenerator struct {
	pythonPath string
	tempDir    string
}

// NewWeasyPrintGenerator creates a generator using "python3" (or the
// PYTHON_PATH environment variable when set).
func NewWeasyPrintGenerator() *WeasyPrintGenerator {
	pythonPath := os.Getenv("PYTHON_PATH")
	if pythonPath == "" {
		pythonPath = "python3"
	}
	return &WeasyPrintGenerator{
		pythonPath: pythonPath,
		tempDir:    os.TempDir(),
	}
}

// WithPythonPath overrides the Python binary used to run WeasyPrint.
func (w *WeasyPrintGenerator) WithPythonPath(path string) *WeasyPrintGenerator {
	if path != "" {
		w.pythonPath = path
	}
	return w
}

// Generate renders the given HTML document to PDF bytes under an empty
// FetchPolicy: every URL except data: is blocked.
func (w *WeasyPrintGenerator) Generate(ctx context.Context, htmlContent []byte) ([]byte, error) {
	return w.GenerateWithPolicy(ctx, htmlContent, FetchPolicy{})
}

// GenerateWithPolicy renders the given HTML document to PDF bytes, fetching
// only the URLs the policy allows. Blocked URLs are skipped; the render still
// succeeds.
func (w *WeasyPrintGenerator) GenerateWithPolicy(
	ctx context.Context, htmlContent []byte, p FetchPolicy,
) ([]byte, error) {
	policyJSON, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("failed to encode fetch policy: %w", err)
	}

	tmpFile := filepath.Join(w.tempDir, uuid.New().String()+".html")
	if err := os.WriteFile(tmpFile, htmlContent, 0o600); err != nil {
		return nil, fmt.Errorf("failed to write temp HTML: %w", err)
	}
	defer func() { _ = os.Remove(tmpFile) }()

	pdfFile := strings.TrimSuffix(tmpFile, ".html") + ".pdf"
	defer func() { _ = os.Remove(pdfFile) }()

	cmd := exec.CommandContext(ctx, w.pythonPath, "-c", renderScript, tmpFile, pdfFile)
	cmd.Stdin = bytes.NewReader(policyJSON)
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("weasyprint error: %w, output: %s", err, string(output))
	}

	pdfData, err := os.ReadFile(pdfFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read PDF: %w", err)
	}

	return pdfData, nil
}
