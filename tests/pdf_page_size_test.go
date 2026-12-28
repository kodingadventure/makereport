package tests

import (
	"bytes"
	"context"
	"testing"

	"github.com/ledongthuc/pdf"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
)

// TestRawModePDFPageSize reads the page size from the PDF itself. The CSS can
// look right and still be ignored: Fagus drops a `size` that uses var() without
// a warning, and every page then comes out as A4.
func TestRawModePDFPageSize(t *testing.T) {
	skipWithoutPDFEngine(t)

	const a4Width, a4Height = 595.28, 841.89
	custom := func(width, height string) makereport.PageSettings {
		return makereport.PageSettings{Size: "Custom", Width: width, Height: height}
	}
	tests := []struct {
		name          string
		page          makereport.PageSettings
		width, height float64 // points
	}{
		{"A3", makereport.PageSettings{Size: "A3"}, 841.89, 1190.55},
		{"A4", makereport.PageSettings{Size: "A4"}, a4Width, a4Height},
		{"A5", makereport.PageSettings{Size: "A5"}, 419.53, 595.28},
		{"A5 landscape", makereport.PageSettings{Size: "A5", Orientation: "landscape"}, 595.28, 419.53},
		{"Letter", makereport.PageSettings{Size: "Letter"}, 612, 792},
		{"Legal", makereport.PageSettings{Size: "Legal"}, 612, 1008},
		{"custom cm", custom("15cm", "20cm"), 425.2, 566.93},
		{"custom wider than tall", custom("8in", "4in"), 576, 288},
		{"custom px", custom("400px", "600px"), 300, 450},
		{"custom without a width", custom("", "200mm"), a4Width, a4Height},
		{"custom without a height", custom("150mm", " "), a4Width, a4Height},
		{"custom without units", custom("100", "200"), a4Width, a4Height},
		{"custom zero", custom("0mm", "200mm"), a4Width, a4Height},
		{"custom negative", custom("-10mm", "200mm"), a4Width, a4Height},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &makereport.ReportConfig{
				RawHTML: `<p>Page</p>`,
				Layout:  makereport.LayoutConfig{Page: &tt.page},
			}
			pdfBytes, err := makereport.New().RenderPDF(context.Background(), config, nil)
			require.NoError(t, err)

			width, height := pdfPageSize(t, pdfBytes)
			// Fagus rounds a page to whole CSS pixels (0.75pt).
			require.InDelta(t, tt.width, width, 1, "width")
			require.InDelta(t, tt.height, height, 1, "height")
		})
	}
}

// pdfPageSize returns the width and height of the first page in points.
func pdfPageSize(t *testing.T, pdfBytes []byte) (width, height float64) {
	t.Helper()
	r, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	require.NoError(t, err)

	node := r.Page(1).V
	for node.Key("MediaBox").IsNull() && !node.Key("Parent").IsNull() {
		node = node.Key("Parent")
	}
	box := node.Key("MediaBox")
	require.Equal(t, 4, box.Len(), "MediaBox")
	return box.Index(2).Float64() - box.Index(0).Float64(), box.Index(3).Float64() - box.Index(1).Float64()
}
