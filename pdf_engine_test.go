package makereport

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
	path := fakePDFEngine(t, `echo "fagus 1.5.1"`)
	info, err := CheckPDFEngine(context.Background(), path)
	if err != nil {
		t.Fatalf("want nil error, got %v", err)
	}
	if !info.Ready() || info.Kind != PDFEngineKindFagus || info.Version != "1.5.1" {
		t.Errorf("unexpected info: %+v", info)
	}
}

func TestCheckPDFEngine_NotReady(t *testing.T) {
	path := fakePDFEngine(t, `echo "fagus 1.4.1"`)
	info, err := CheckPDFEngine(context.Background(), path)
	var ee *PDFEngineError
	if !errors.As(err, &ee) {
		t.Fatalf("want *PDFEngineError, got %T %v", err, err)
	}
	if ee.Code != PDFEngineTooOld || ee.Version != "1.4.1" {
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
	engine := New()
	path := fakePDFEngine(t, `echo "fagus 1.5.1"`)
	cfg := &ReportConfig{RawHTML: "<p>x</p>"}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(4)
		go func() {
			defer wg.Done()
			engine.SetPDFEngine(path)
		}()
		go func() {
			defer wg.Done()
			engine.SetPDFFetchLimits(PDFFetchLimits{})
		}()
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				engine.SetPDFGenerator(bytesPDFGenerator{})
			} else {
				engine.SetPDFGenerator(nil)
			}
		}()
		go func() {
			defer wg.Done()
			// The built-in generator may fail with a fake engine; only
			// the absence of a race matters here.
			_, _ = engine.RenderPDF(context.Background(), cfg, nil)
		}()
	}
	wg.Wait()
}

func TestSetPDFGenerator_NilRestoresBuiltin(t *testing.T) {
	engine := New()
	engine.SetPDFGenerator(bytesPDFGenerator{})
	engine.SetPDFGenerator(nil)
	if engine.pdfGenerator != PDFGenerator(engine.builtinPDF) {
		t.Errorf("nil should restore the built-in generator, got %T", engine.pdfGenerator)
	}
}
