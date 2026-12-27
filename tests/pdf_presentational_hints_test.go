package tests

import (
	"bytes"
	"testing"

	"github.com/ledongthuc/pdf"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
)

// firstTextX returns the x position of the first text run on page 1.
func firstTextX(t *testing.T, pdfBytes []byte) float64 {
	t.Helper()
	r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	require.NoError(t, err)
	texts := r.Page(1).Content().Text
	require.NotEmpty(t, texts)
	return texts[0].X
}

// TestPDFPresentationalHintsApplied guards parity with the browser preview:
// HTML presentation attributes (here align, which also covers width/height on
// <img>) must take effect in the PDF instead of being ignored.
func TestPDFPresentationalHintsApplied(t *testing.T) {
	skipWithoutPDFEngine(t)
	engine := makereport.New()

	left := firstTextX(t, renderPDFRaw(t, engine, `<p>Hello</p>`, ""))
	right := firstTextX(t, renderPDFRaw(t, engine, `<p align="right">Hello</p>`, ""))

	require.Greater(t, right, left+200, "align=\"right\" must move the text to the right")
}
