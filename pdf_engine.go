package goweasy

import (
	"context"

	"github.com/kodingadventure/goweasy/internal/pdf"
)

// PDFEngineKind tells how a PDF engine path is run. The list of kinds may
// grow, so a host should handle unknown values.
type PDFEngineKind = pdf.EngineKind

// The kinds of PDF engine goweasy recognizes.
const (
	// PDFEngineKindPython is a Python interpreter, run as
	// `<path> -m weasyprint ...`.
	PDFEngineKindPython = pdf.KindPython
	// PDFEngineKindWeasyPrint is the weasyprint command itself, run as
	// `<path> ...`.
	PDFEngineKindWeasyPrint = pdf.KindWeasyPrint
	// PDFEngineKindFagus is the fagus program, run as `<path> worker ...`.
	PDFEngineKindFagus = pdf.KindFagus
)

// PDFEngineCode names why a PDF engine cannot render. The list of codes may
// grow, so a host should prepare a fallback message for unknown values.
type PDFEngineCode = pdf.EngineCode

// The reasons a PDF engine can be unusable.
const (
	// PDFEngineNotFound means the path cannot be run.
	PDFEngineNotFound = pdf.CodeNotFound
	// PDFEngineUnrecognized means the path ran but is not Python, WeasyPrint
	// or Fagus.
	PDFEngineUnrecognized = pdf.CodeUnrecognized
	// PDFEnginePythonTooOld means the interpreter is older than the supported
	// minimum (pdf.MinPythonVersion).
	PDFEnginePythonTooOld = pdf.CodePythonTooOld
	// PDFEngineWeasyPrintMissing means the interpreter has no WeasyPrint
	// module.
	PDFEngineWeasyPrintMissing = pdf.CodeWeasyPrintMissing
	// PDFEngineWeasyPrintTooOld means WeasyPrint is older than the supported
	// minimum (pdf.MinWeasyPrintVersion).
	PDFEngineWeasyPrintTooOld = pdf.CodeWeasyPrintTooOld
	// PDFEngineFagusTooOld means Fagus is older than the supported minimum
	// (pdf.MinFagusVersion).
	PDFEngineFagusTooOld = pdf.CodeFagusTooOld
	// PDFEngineFailed means the engine was ready but failed while rendering.
	PDFEngineFailed = pdf.CodeFailed
)

// PDFEngineError says why a PDF engine is unusable or failed to render. Its
// Code tells the cause; the list of codes may grow, so a host should prepare
// a fallback message. Path and Err can hold server details: show them to
// operators, never to end users.
type PDFEngineError = pdf.EngineError

// PDFEngineInfo is what CheckPDFEngine found at a path. Problem is nil when
// the engine is ready.
type PDFEngineInfo = pdf.EngineInfo

// PDFFetchLimits bounds the fetching of images, stylesheets and fonts for a
// PDF. Zero fields select the defaults. See Goweasy.SetPDFFetchLimits.
type PDFFetchLimits = pdf.FetchLimits

// CheckPDFEngine probes the PDF engine at path, which a host may not have
// saved yet. An empty path means the built-in engine: the GOWEASY_PDF_ENGINE
// environment variable, then python3. The error is non-nil exactly when
// info.Problem is non-nil, and is always a *PDFEngineError.
func CheckPDFEngine(ctx context.Context, path string) (PDFEngineInfo, error) {
	info := pdf.Probe(ctx, path)
	if info.Problem != nil {
		return info, info.Problem
	}
	return info, nil
}

// FindPDFEngines looks for PDF engines on PATH and in common install
// locations, probing each one. It lists every engine that exists, ready ones
// first and then by highest WeasyPrint version, so a host can offer the list
// or pick the first ready entry. Engines that exist but cannot render keep
// their Problem. Probing runs the candidates, so it can take a few seconds.
func FindPDFEngines(ctx context.Context) []PDFEngineInfo {
	return pdf.FindEngines(ctx)
}
