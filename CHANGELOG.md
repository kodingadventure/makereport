# Changelog

What changed for users of makereport, newest version first. The full list of merged pull requests is on the [releases page](https://github.com/kodingadventure/makereport/releases).

## Unreleased

First public release of makereport, an embeddable report designer and rendering library for Go.

The notes below are for code that used this library under its old name, goweasy (the 0.1.x versions, or a build of `main`). They cover the new name and the change of PDF engine.

### Breaking changes

- The project is renamed from goweasy to makereport. The module path, the package, the main type, the environment variables, the error prefix and the sync command have new names, with no aliases for the old ones.
- [Fagus](https://github.com/nforst/fagus) replaces WeasyPrint as the built-in PDF engine. Python and WeasyPrint are no longer used, and `PYTHON_PATH` is no longer read.
- Content outside the page's printable area is cut off in the PDF. For example, an element with `width: 100%` and a left margin loses its right edge.
- For builds of `main`: the engine constants, `PDFEngineInfo` version fields, error codes and designer label keys for Python and WeasyPrint are removed or renamed. See the table below.
- `UpdateTemplateRequest.Description` is now `*string`.

### Migration

- `UpdateTemplateRequest.Description` is now `*string`: an empty string clears the description, and omitting the field keeps it. Go code that sets the field passes a pointer.
- Replace the old names:

| Before | After |
| --- | --- |
| `github.com/budiadiono/goweasy/pkg/goweasy`, `github.com/kodingadventure/goweasy` | `github.com/kodingadventure/makereport` |
| `goweasy.Goweasy` | `makereport.Engine` |
| `goweasy.New()` | `makereport.New()` |
| `GOWEASY_PDF_ENGINE` | `MAKEREPORT_PDF_ENGINE` |
| `goweasy-sync` | `makereport-sync` |
| error prefix `goweasy: ` | error prefix `makereport: ` |
| `<goweasy-designer>` | `<makereport-designer>` |
| `<GoWeasyDesigner/>` and the `GoWeasy…` types | `<MakeReportDesigner/>`, `MakeReport…` |
| `goweasyLabelsEn` | `makeReportLabelsEn` |
| events `goweasy:…` | `makereport:…` |
| `--goweasy-panel-rail-width`, `--goweasy-panel-rail-gap` | `--makereport-panel-rail-width`, `--makereport-panel-rail-gap` |
| `goweasy-designer*.ts(x)` | `makereport-designer*.ts(x)` |

- Install Fagus 1.5 or newer, or carry it with [fagusbin](https://github.com/kodingadventure/fagusbin). See [PDF engine setup](https://github.com/kodingadventure/makereport/blob/main/docs/guide/pdf-engine.md).
- `GOWEASY_PDF_ENGINE` is no longer read. Set `MAKEREPORT_PDF_ENGINE` only if `fagus` is not on `PATH`. A path you pass to `SetPDFEngine` must be the `fagus` program.
- For builds of `main`, replace the old names:

| Before | After |
| --- | --- |
| `PDFEngineKindPython`, `PDFEngineKindWeasyPrint` | `PDFEngineKindFagus` |
| `PDFEnginePythonTooOld`, `PDFEngineWeasyPrintTooOld`, `PDFEngineFagusTooOld` | `PDFEngineTooOld` |
| `PDFEngineWeasyPrintMissing` | removed; a missing program is `PDFEngineNotFound` |
| `PDFEngineInfo.PythonVersion`, `.WeasyPrintVersion`, `.FagusVersion` | `PDFEngineInfo.Version` |
| `pdf-engine-python-too-old`, `pdf-engine-weasyprint-too-old`, `pdf-engine-fagus-too-old` | `pdf-engine-too-old` (`version`, `minimum`) |
| `pdf-engine-weasyprint-missing` | removed |

- If your app holds a copy of the embed contract, run `makereport-sync embed-types`, then delete the three old `goweasy-designer*` files (the command does not remove them) and update your imports. Also update your own `labels` for the new label keys `error.pdf-engine-too-old` and `error.pdf-engine-not-executable`.
- The designer forgets each user's saved light/dark choice once, because its storage key changed.

### Added

- The optional [fagusbin](https://github.com/kodingadventure/fagusbin) module carries the Fagus program in your application, so its users do not install it. See [Carry Fagus in your application](https://github.com/kodingadventure/makereport/blob/main/docs/guide/pdf-engine.md#carry-fagus-in-your-application).
- The error code `pdf-engine-not-executable` (`PDFEngineNotExecutable`) reports an engine the system does not allow to run, with the designer label key `error.pdf-engine-not-executable`.
- On Windows, makereport starts Fagus without opening a console window.
- `onTemplateChange` (event `makereport:template-change`) tells your app which template is open, so it can keep it in the URL and a reload opens it again. Run `makereport-sync embed-types` to get the prop.
- In the designer, `Show more` in the report list loads reports past the first 50.
- The `Preview` tab shows the report on a sheet of the chosen page size, with a dashed line at the page margins and the size above it. A report whose CSS has its own `@page` rule is previewed without the sheet.
- `Format` in the template, header and footer editors warns when a Handlebars block does not fit the HTML tags around it. New label key: `editor.formatBlockWarning`.
- The editor header shows `Unsaved changes` or `Saved`, and the `Assets` tab says how to use an image. New label keys: `header.unsaved`, `header.saved`, `list.showMore`, `assets.usageHint`, `errors.loadFields`.
- The `Preview` tab says when it failed, when the template is still empty, and that page numbers are real only in the PDF. A custom page size with no usable width or height says that the PDF is A4. New label keys: `preview.failed`, `preview.emptyTemplate`, `preview.pageNumberHint`, `settings.dimensionInvalid`.

### Changed

- JSON responses carry `Cache-Control: no-store`.
- `Insert` on the `Assets` tab adds the image where your cursor last was, in the template, header or footer.
- On the `Assets` tab, `Insert` stands out from the delete button, which is now an icon with a name for screen readers, and the hint about using images is a highlighted box. New label key: `assets.delete`.
- The message for a data source that cannot be fetched (label `error.data-source-fetch-failed`) says that the server log has the reason.
- In `Page Settings`, one `Unit` under `Page Size` applies to the margins and to a custom width and height, which are now number fields. A custom size starts from the previous one and has no `Orientation`. The labels `settings.widthPlaceholder` and `settings.heightPlaceholder` are no longer shown.

### Fixed

- A template or expression that nests blocks or subexpressions more than 200 levels deep is rejected with an error. A very deep one used to stop the whole host process.
- For builds of `main`: the PDF has the page size and orientation of the report. With Fagus, every page came out as A4 portrait.
- A custom page with only a width or only a height prints as A4.
- Designer saves keep the data source's `staticParams`.
- Switching tabs keeps each editor's undo history, and `Format` keeps the cursor.
- The `Assets` tab loads every image and keeps the list when you switch tabs.
- Image thumbnails on the `Assets` tab are no longer cut off at the top, and have room inside their card.
- The edit and delete buttons in the report list stay on one line in a narrow window.
- Suggestions narrow as you type, and `{{asset ` offers images.
- A data source whose fields cannot be read shows the reason.
- An emptied description is saved.
- Picking a field inside a tag that is already closed no longer adds a second block or a second `}}`. The `each` snippet offers the lists of your data, and HTML tags are not suggested inside `{{ }}`.
- `{{this.` suggests the fields of the current row.
- The message for a missing report name or HTML template goes away once you fill the field.
- A failed preview no longer leaves the previous page on screen.
- Page numbers in the preview show 1 of 1.
- Margins in mixed units, or in `pt`, `pc` or `Q`, are shown converted to one unit.
- A decimal can be typed in a margin field.
