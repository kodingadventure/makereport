package goweasy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

// fakePDFEngine writes an executable shell script and returns its path.
func fakePDFEngine(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake engines are shell scripts")
	}
	path := filepath.Join(t.TempDir(), "engine")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatalf("write fake engine: %v", err)
	}
	return path
}

func TestCheckPDFEngine_Ready(t *testing.T) {
	path := fakePDFEngine(t, `echo "WeasyPrint version 70.0"`)
	info, err := CheckPDFEngine(context.Background(), path)
	if err != nil {
		t.Fatalf("want nil error, got %v", err)
	}
	if !info.Ready() || info.Kind != PDFEngineKindWeasyPrint || info.WeasyPrintVersion != "70.0" {
		t.Errorf("unexpected info: %+v", info)
	}
}

func TestCheckPDFEngine_NotReady(t *testing.T) {
	path := fakePDFEngine(t, `echo "WeasyPrint version 65.0"`)
	info, err := CheckPDFEngine(context.Background(), path)
	var ee *PDFEngineError
	if !errors.As(err, &ee) {
		t.Fatalf("want *PDFEngineError, got %T %v", err, err)
	}
	if ee.Code != PDFEngineWeasyPrintTooOld || ee.Version != "65.0" {
		t.Errorf("unexpected error: %+v", ee)
	}
	if info.Problem != ee {
		t.Errorf("info.Problem should be the returned error")
	}
}

func TestCheckPDFEngine_NotFound(t *testing.T) {
	_, err := CheckPDFEngine(context.Background(), filepath.Join(t.TempDir(), "missing"))
	var ee *PDFEngineError
	if !errors.As(err, &ee) || ee.Code != PDFEngineNotFound {
		t.Fatalf("want not-found *PDFEngineError, got %v", err)
	}
}

// bytesPDFGenerator returns fixed bytes without running an engine.
type bytesPDFGenerator struct{}

func (bytesPDFGenerator) Generate(context.Context, []byte) ([]byte, error) {
	return []byte("%PDF"), nil
}

func TestSetPDFEngine_RacesWithRenderPDF(t *testing.T) {
	gw := New()
	path := fakePDFEngine(t, `echo "WeasyPrint version 70.0"`)
	cfg := &ReportConfig{RawHTML: "<p>x</p>"}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(4)
		go func() {
			defer wg.Done()
			gw.SetPDFEngine(path)
		}()
		go func() {
			defer wg.Done()
			gw.SetPDFFetchLimits(PDFFetchLimits{})
		}()
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				gw.SetPDFGenerator(bytesPDFGenerator{})
			} else {
				gw.SetPDFGenerator(nil)
			}
		}()
		go func() {
			defer wg.Done()
			// The built-in generator may fail with a fake engine; only
			// the absence of a race matters here.
			_, _ = gw.RenderPDF(context.Background(), cfg, nil)
		}()
	}
	wg.Wait()
}

func TestSetPDFGenerator_NilRestoresBuiltin(t *testing.T) {
	gw := New()
	gw.SetPDFGenerator(bytesPDFGenerator{})
	gw.SetPDFGenerator(nil)
	if gw.pdfGenerator != PDFGenerator(gw.builtinPDF) {
		t.Errorf("nil should restore the built-in generator, got %T", gw.pdfGenerator)
	}
}
