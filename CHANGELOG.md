# Changelog

What changed for users of goweasy, newest version first. The full list of merged pull requests is on the [releases page](https://github.com/kodingadventure/goweasy/releases).

## Unreleased

First public release of goweasy, an embeddable report designer and rendering library for Go.

The notes below are for code that used goweasy before this release (the 0.1.x versions, or a build of `main`). They cover the change of PDF engine.

### Breaking changes

- [Fagus](https://github.com/nforst/fagus) replaces WeasyPrint as the built-in PDF engine. Python and WeasyPrint are no longer used, and `PYTHON_PATH` is no longer read.
- Content outside the page's printable area is cut off in the PDF. For example, an element with `width: 100%` and a left margin loses its right edge.
- For builds of `main`: the engine constants, `PDFEngineInfo` version fields, error codes and designer label keys for Python and WeasyPrint are removed or renamed. See the table below.

### Migration

- Install Fagus 1.5 or newer. See [PDF engine setup](https://github.com/kodingadventure/goweasy/blob/main/docs/guide/pdf-engine.md).
- Unset `GOWEASY_PDF_ENGINE` if it points to Python or WeasyPrint, or set it to the `fagus` program. The same goes for `SetPDFEngine`.
- For builds of `main`, replace the old names:

| Before | After |
| --- | --- |
| `PDFEngineKindPython`, `PDFEngineKindWeasyPrint` | `PDFEngineKindFagus` |
| `PDFEnginePythonTooOld`, `PDFEngineWeasyPrintTooOld`, `PDFEngineFagusTooOld` | `PDFEngineTooOld` |
| `PDFEngineWeasyPrintMissing` | removed; a missing program is `PDFEngineNotFound` |
| `PDFEngineInfo.PythonVersion`, `.WeasyPrintVersion`, `.FagusVersion` | `PDFEngineInfo.Version` |
| `pdf-engine-python-too-old`, `pdf-engine-weasyprint-too-old`, `pdf-engine-fagus-too-old` | `pdf-engine-too-old` (`version`, `minimum`) |
| `pdf-engine-weasyprint-missing` | removed |

- If your app holds a copy of the embed contract, run `goweasy-sync embed-types` again to get the new label keys (`error.pdf-engine-too-old`), and update your own `labels`.
