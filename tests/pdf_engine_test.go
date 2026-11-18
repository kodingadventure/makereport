package tests

import (
	"context"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/goweasy"
)

// TestPDFEngine_PythonAndWeasyPrintCommand renders through both kinds of
// engine: the weasyprint command and the python3 interpreter.
func TestPDFEngine_PythonAndWeasyPrintCommand(t *testing.T) {
	skipWithoutWeasyPrint(t)
	cmd, err := exec.LookPath("weasyprint")
	if err != nil {
		t.Skip("weasyprint command not on PATH")
	}

	engines := map[string]string{"weasyprint command": cmd, "python3": "python3"}
	for name, engine := range engines {
		t.Run(name, func(t *testing.T) {
			t.Setenv("GOWEASY_PDF_ENGINE", engine)

			gw := goweasy.New()
			pdfBytes, err := gw.RenderPDF(context.Background(), &goweasy.ReportConfig{RawHTML: "<p>engine</p>"}, nil)

			require.NoError(t, err)
			assert.Equal(t, "%PDF", string(pdfBytes[:4]))
		})
	}
}
