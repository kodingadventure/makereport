package tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
)

// TestPDFEngine_Default renders through the built-in engine, taken from
// MAKEREPORT_PDF_ENGINE or PATH.
func TestPDFEngine_Default(t *testing.T) {
	skipWithoutPDFEngine(t)

	engine := makereport.New()
	pdfBytes, err := engine.RenderPDF(context.Background(), &makereport.ReportConfig{RawHTML: "<p>engine</p>"}, nil)

	require.NoError(t, err)
	assert.Equal(t, "%PDF", string(pdfBytes[:4]))
}
