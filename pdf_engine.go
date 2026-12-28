package makereport

import (
	"context"

	"github.com/kodingadventure/makereport/internal/pdf"
)

// PDFEngineKind tells how a PDF engine path is run. The list of kinds may
// grow, so a host should handle unknown values.
type PDFEngineKind = pdf.EngineKind

// PDFEngineKindFagus is the fagus program, run as `<path> worker ...`.
const PDFEngineKindFagus = pdf.KindFagus

// PDFEngineCode names why a PDF engine cannot render. The list of codes may
// grow, so a host should prepare a fallback message for unknown values.
type PDFEngineCode = pdf.EngineCode

// The reasons a PDF engine can be unusable.
const (
	// PDFEngineNotFound means there is nothing to run at the path, or running
	// it failed for a reason other than a permission.
	PDFEngineNotFound = pdf.CodeNotFound
	// PDFEngineNotExecutable means the path exists but the system refuses to
	// run it.
	PDFEngineNotExecutable = pdf.CodeNotExecutable
	// PDFEngineUnrecognized means the path ran but is not Fagus.
	PDFEngineUnrecognized = pdf.CodeUnrecognized
	// PDFEngineTooOld means the engine is older than the supported minimum,
	// Fagus 1.5.
	PDFEngineTooOld = pdf.CodeTooOld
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
// PDF. Zero fields select the defaults. See Engine.SetPDFFetchLimits.
type PDFFetchLimits = pdf.FetchLimits

// CheckPDFEngine probes the PDF engine at path, which a host may not have
// saved yet. An empty path means the built-in engine: the MAKEREPORT_PDF_ENGINE
// environment variable, then fagus on PATH. The error is non-nil exactly when
// info.Problem is non-nil, and is always a *PDFEngineError.
func CheckPDFEngine(ctx context.Context, path string) (PDFEngineInfo, error) {
	info := pdf.Probe(ctx, path)
	if info.Problem != nil {
		return info, info.Problem
	}
	return info, nil
}

// FindPDFEngines looks for PDF engines on PATH and in common install
// locations, probing each one. It lists ready engines first and then by highest
// version, so a host can offer the list or pick the first ready entry. A
// program that runs but cannot be used, such as one that is too old, keeps its
// Problem. A file the system does not allow to run is left out, and
// MAKEREPORT_PDF_ENGINE is not read. Probing runs the candidates, so it can take a few seconds.
func FindPDFEngines(ctx context.Context) []PDFEngineInfo {
	return pdf.FindEngines(ctx)
}
