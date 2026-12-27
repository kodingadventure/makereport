package tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/goweasy"
)

// TestPDFEngine_Default renders through the built-in engine, taken from
// GOWEASY_PDF_ENGINE or PATH.
func TestPDFEngine_Default(t *testing.T) {
	skipWithoutPDFEngine(t)

	gw := goweasy.New()
	pdfBytes, err := gw.RenderPDF(context.Background(), &goweasy.ReportConfig{RawHTML: "<p>engine</p>"}, nil)

	require.NoError(t, err)
	assert.Equal(t, "%PDF", string(pdfBytes[:4]))
}
