# Changelog

What changed for users of makereport, newest version first. From the second release on, the [releases page](https://github.com/kodingadventure/makereport/releases) also lists the merged pull requests.

## Unreleased

### Added

- The designer has a `Data Settings` section, which holds `Data Source` (it was in `Report Settings`) and a new `Sample parameters` box: values it sends to the data source when it reads fields, previews and downloads a PDF. They are saved as `ReportConfig.SampleParams` (`config.sampleParams`), and no render reads them. A `Storage` of your own that maps `config` field by field has to save the new field. See [Sample parameters](https://github.com/kodingadventure/makereport/blob/main/docs/guide/designer-tour.md#sample-parameters).
- A data source can name its parameters: `datasource.WithParams` or the optional `ParamDescriber` interface, with `DataSourceParam` and the `ParamText`, `ParamNumber` and `ParamBoolean` types. `GET /api/data-sources` answers the names in a new `params` field next to `data`. The designer shows each declared parameter as a row with its name and type fixed. The declaration is information only: makereport does not check or fill parameters against it.
- When the new report form cannot read a data source's fields, it says that you can still create the report. In the editor, a failed read with sample parameters set shows its message under `Sample parameters`, and `Data Source` is not red. Without them, `Data Source` is red with a hint that points to `Sample parameters`. The Preview tab then points to `Data Settings`, without a second message in the banner at the top.
- New label keys for hosts that translate the designer: `editor.dataSettings`, `editor.sampleParamsInvalid`, `preview.dataFailed`, `wizard.fieldsErrorHint`, `settings.fieldsErrorHint` and the `settings.sampleParams…` keys.
- Reading the fields in the editor now sends the template's `staticParams` to the data source, as the preview already did.

### Fixed

- A template that changes the value of `{{asset}}`, for example with `uppercase`, can no longer print where the server keeps its files into a PDF. In a PDF render, a helper of your own that takes `(asset "id")` as its argument now gets a stand-in instead of the `file://` address.
- An upload that fails halfway no longer leaves a partial file that `LocalAssetStorage` lists as an asset after a restart.
- When a `datasource.New` function returns a shape makereport cannot use, the designer shows the reason instead of a general message.
- When a template cannot be loaded, the designer shows the server's message instead of `Request failed with status code …`.
- A template that made the render panic, such as `{{continuationNotice z}}` without the `#`, now answers `400` with the code `template-error`, and `RenderHTML` and `RenderPDF` return an error. The details of the panic go to the log. `substr` accepts any length.
- The preview no longer warns about fields that do resolve: behind an array index (`{{rows.[0].customer}}`), inside `{{#with}}`, through a block parameter (`as |row|`), or taken from an outer context.
- `colorScheme="auto"` follows the system setting after a change from `"light"` or `"dark"` too.
- Several designers on one page each keep their own `theme`, in their dialogs and dropdowns too.
- The image picker on the `Assets` tab offers only the types that can be uploaded (PNG, JPEG, GIF and WebP), and the tab says where SVG files go. The text is the new label `assets.uploadTypes`.
- The headings of the designer's side panel sections, such as `Report Settings`, use dark colors in dark mode instead of the light ones.

## v0.2.0

First public release of makereport, an embeddable report designer and rendering library for Go.

The notes below are for code that used this library under its old name, goweasy (the 0.1.x versions, or a build of `main`). Entries that start with "From 0.1.x" were already in builds of `main`.

### Breaking changes

- The project is renamed from goweasy to makereport. The module path, the package, the main type, the environment variables, the error prefix and the sync command have new names, with no aliases for the old ones.
- [Fagus](https://github.com/nforst/fagus) replaces WeasyPrint as the built-in PDF engine. Python and WeasyPrint are no longer used, and `PYTHON_PATH` is no longer read.
- Content outside the page's printable area is cut off in the PDF. For example, an element with `width: 100%` and a left margin loses its right edge.
- For builds of `main`: the engine constants, `PDFEngineInfo` version fields, error codes and designer label keys for Python and WeasyPrint are removed or renamed. See the table below.
- `UpdateTemplateRequest.Description` is now `*string`.
- From 0.1.x: the minimum Go version is 1.26.
- From 0.1.x: `Goweasy.RegisterRoutes` is removed. The library is an `http.Handler` now, and Fiber support is in the `fiberadapter` package.
- From 0.1.x: `NewLocalAssetStorage` also returns an error.
- From 0.1.x: templates load images, stylesheets and fonts from other hosts only when you allow the host. `file://` URLs written in a template are blocked too.
- From 0.1.x: a `Storage` must wrap `ErrNotFound` for an unknown id or slug. Any other error is answered with 500; an error of `Get` or `GetBySlug` used to give 404.
- From 0.1.x: the API hides the text of errors that come from your code (data sources, storages, the PDF generator) and writes them to the log.
- From 0.1.x: request bodies are limited to 4 MiB by the library itself, also under Fiber.
- From 0.1.x: paths under `/api` no longer match with a trailing slash or in upper case. An unknown path there answers a JSON 404, not the designer page.
- From 0.1.x: a template that fails to parse or render is answered with 400, where it used to be 500.
- From 0.1.x: `Asset.Path` is no longer in the JSON of an asset, and `LayoutConfig.Unwrap` is removed.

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

- If your app holds a copy of the embed contract, run `makereport-sync embed-types`, then delete the old `goweasy-designer*` files (the command does not remove them) and update your imports. Also update your own `labels` for the new label keys `error.pdf-engine-too-old` and `error.pdf-engine-not-executable`.
- The designer forgets each user's saved light/dark choice once, because its storage key changed.
- From 0.1.x, also change this in your Go code:
  - With Fiber, replace `gw.RegisterRoutes(app)` with `fiberadapter.RegisterRoutes(app, engine)`. With another router, mount `engine.Handler()`. See [Mounting](https://github.com/kodingadventure/makereport/blob/main/docs/guide/mounting.md).
  - Handle the error of `makereport.NewLocalAssetStorage(dir)`.
  - List the hosts your templates load files from with `engine.SetAllowedHosts(...)`. See [Security](https://github.com/kodingadventure/makereport/blob/main/docs/guide/security.md).
  - In your own `Storage`, wrap `makereport.ErrNotFound` in `Get`, `GetBySlug`, `Update` and `Delete`. Wrap `makereport.ErrSlugInUse` in `Create` and `Update` when another template has the slug. In your own `AssetStorage`, wrap `ErrNotFound` in `Delete`.
  - Wrap an error with `makereport.PublicError` when the person using the designer should read its text.
  - For bodies above 4 MiB, call `engine.SetMaxBodySize`. With Fiber, raise `fiber.Config.BodyLimit` as well.
  - If your `AssetStorage` saves an `Asset` as JSON, save its `Path` separately.

### Added

- Coding agents can install makereport from one sentence: `Add makereport to this project by following https://raw.githubusercontent.com/kodingadventure/makereport/main/skills/makereport/SKILL.md`. That skill also covers connecting data, writing templates and embedding the designer; keep it with `npx skills add kodingadventure/makereport --skill makereport`. `docs/guide/llms.txt` lists the guide for other AI tools.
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
- `round` rounds to the nearest whole number. It used to round some values up twice, such as 2.2 to 3.
- `datasource.New` keeps integers above 2^53, such as 64-bit ids, exact. In the value `Fetch` returns, such an integer is a `json.Number`.
- `{{#totalPages}}` in a header and `{{#page}}` in a footer no longer overwrite each other's number.
- The list routes accept any `skip` and `limit`. A negative `skip` used to make the handler panic, and a `limit` below 1 returned every row; they now mean 0 and the default of 50.
- `datasource.New` treats a `nil` slice as no rows. It used to fail.
- A rejected template update no longer changes the template in `MemoryStorage`.
- `getAuthHeaders` applies to the first requests when the designer opens on a template. Run `makereport-sync embed-types` to get the fix.
- In the designer, text fields have a border again and a switch that is off is visible.
- The editor suggestions for `round` and `split` insert tags that render.
- The editor suggestion for `formatNumber` no longer adds `locale="id"`, so numbers come out in the English format unless you set a locale.
- `THIRD_PARTY_NOTICES.txt` includes the licenses of the code inside prettier, and of three packages that ship no license file.
- For builds of `main`: the PDF has the page size and orientation of the report. With Fagus, every page came out as A4 portrait.
- A custom page with only a width or only a height prints as A4.
- Designer saves keep the data source's `staticParams`.
- `New Report` asks before it discards unsaved changes, and the designer page that makereport serves itself asks before the browser tab closes or reloads.
- The HTML editor no longer adds closing tags on its own, which left a second one when you typed yours.
- Picking the page size or orientation that is already selected keeps it.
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
