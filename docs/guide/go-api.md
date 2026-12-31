# Go API
<!-- {% raw %} -->

## Programmatic usage

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/kodingadventure/makereport"
)

type OrdersDataSource struct{}

func (o *OrdersDataSource) Fetch(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	return []map[string]interface{}{
		{"id": "ORD-001", "customer": "Jane Smith", "amount": 1500.00},
	}, nil
}

func (o *OrdersDataSource) TestConnection(ctx context.Context) error { return nil }

func main() {
	engine := makereport.New()
	engine.RegisterDataSource("orders", &OrdersDataSource{})

	// Set up fonts from a local directory.
	assets, err := makereport.NewLocalAssetStorage("./assets")
	if err != nil {
		log.Fatalf("asset storage: %v", err)
	}
	engine.SetAssetStorage(assets)
	engine.SetFontStorage(assets)
	assets.SetFontDirectory("./fonts")
	if err := assets.RescanFonts(context.Background()); err != nil {
		log.Printf("font scan failed: %v", err)
	}

	// Serves /api/* + the embedded designer UI.
	srv := &http.Server{Addr: ":3000", Handler: engine.Handler(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
```

Or render without HTTP:

```go
config := &makereport.ReportConfig{
	RawHTML: `<h1>Hello {{name}}</h1>`,
}
html, err := engine.RenderHTML(ctx, config, map[string]any{"name": "World"})
pdfBytes, err := engine.RenderPDF(ctx, config, map[string]any{"name": "World"})
```

The data can also be a struct or a slice; `json` tags name the fields, and a slice
reaches the template as `rows`. To print what a data source returns, fetch it
first. With `orders` from [Data sources from a function](#data-sources-from-a-function):

```go
data, err := orders.Fetch(ctx, map[string]any{"customer": "Jane Smith"})
if err != nil {
	return err
}
pdfBytes, err := engine.RenderPDF(ctx, config, data)
```

[`example_test.go`](https://github.com/kodingadventure/makereport/blob/main/example_test.go)
has more: serving with `net/http` and Fiber, a `Storage` that keeps templates in
files, and checking the PDF engine. `example/` is a fuller app with several data
sources (see
[Running the example app](https://github.com/kodingadventure/makereport/blob/main/CONTRIBUTING.md#running-the-example-app)).

## Data sources from a function

The `datasource` package turns a Go function into a `DataSource`:

```go
orders := datasource.New(
	func(ctx context.Context, params map[string]interface{}) ([]Order, error) {
		return loadOrders(ctx, params)
	},
	datasource.WithTestConnection(func(ctx context.Context) error {
		return db.PingContext(ctx)
	}),
)
engine.RegisterDataSource("orders", orders)
```

The function may return one struct, which reaches the template as a single
object, or a slice, which reaches it as `rows`. The result goes through
`encoding/json`, so `json` tags name the fields. A `nil` slice means no rows.
A `nil` pointer or map is an error. Without `WithTestConnection` the connection
test always succeeds.

The designer shows only a general message when the function fails. To show your own,
such as `invoice not found`, return `makereport.PublicError(err)`; for an ID that does
not exist, that is the message the designer shows under the sample parameters.

Name every parameter the function reads with `datasource.WithParams`. The designer
shows a row for each one named, under [Sample parameters](./designer-tour.md#sample-parameters);
a parameter left out has no row:

```go
orders := datasource.New(
	func(ctx context.Context, params map[string]interface{}) ([]Order, error) {
		return loadOrders(ctx, params)
	},
	datasource.WithParams(
		makereport.DataSourceParam{Name: "customerId", Type: makereport.ParamNumber},
	),
)
```

`Type` is `makereport.ParamText` when empty, `ParamNumber` or `ParamBoolean`.
The declaration is only information: makereport does not check, reject or fill
any parameter against it, and renders do not add one. A `DataSource` of your own
can say the same by implementing the optional `makereport.ParamDescriber`
interface, with `Params() []makereport.DataSourceParam`.

## PDF engine

The built-in PDF generator runs a PDF engine: the Fagus program, given as a
command name or a path. The default is the `MAKEREPORT_PDF_ENGINE` environment
variable, else `fagus` on `PATH`. To install it or carry it in your application,
see [PDF engine setup](./pdf-engine.md).

```go
engine.SetPDFEngine("/usr/local/bin/fagus") // "" restores the default

info, err := makereport.CheckPDFEngine(ctx, "/usr/local/bin/fagus")
if err != nil {
	var ee *makereport.PDFEngineError
	if errors.As(err, &ee) {
		log.Printf("engine unusable: %s", ee.Code)
	}
} else {
	log.Printf("%s %s", info.Kind, info.Version)
}

for _, e := range makereport.FindPDFEngines(ctx) { // ready engines first
	log.Printf("%s ready=%v", e.Path, e.Problem == nil)
}
```

- `SetPDFEngine(path)` sets the path. It does not check it, and it affects
  only the built-in generator, not one set with `SetPDFGenerator`.
- `CheckPDFEngine(ctx, path)` probes a path (an empty path probes the default)
  and returns a `PDFEngineInfo` (`Path`, `Kind`, `Version`, `Problem`). Its
  error is a `*PDFEngineError`, non-nil exactly when `Problem` is.
- `FindPDFEngines(ctx)` probes `PATH` and common install locations and lists
  the engines it finds, ready ones first, then by highest version. A file that
  the system does not allow to run is left out. It runs the
  candidates, so it can take a few seconds. On Windows it looks on `PATH` only:
  elsewhere, point `SetPDFEngine` at your `fagus.exe`.
- `PDFEngineError.Code` is one of `PDFEngineNotFound`, `PDFEngineNotExecutable`,
  `PDFEngineUnrecognized`, `PDFEngineTooOld` or `PDFEngineFailed`. The list may
  grow, so keep a fallback message. `PDFEngineError.Path` and `Err` can hold
  server details: show them to operators, not to end users.
- `PDFEngineKindFagus` is the value of `Kind`. The list may grow.
- `IsTemplateError(err)` tells a broken template (its message is written for
  the template author) from a PDF engine or other failure. An error that one of
  your own helpers panics with counts as a broken template too, so keep secrets
  out of it. A helper that panics with anything else (a runtime error, a string)
  gives a general message, and the details are logged.
- For how the HTTP API reports an engine error or a broken template, see
  [Errors](./rest-api.md#errors).

## Extension points

| Interface     | Default                          | Purpose                                             |
| ------------- | --------------------------------- | ---------------------------------------------------- |
| `Storage`     | `MemoryStorage` (in-process map)  | Persist templates; see [Storage](#storage) |
| `DataSource`  | none (you register your own)      | `Fetch(params)` returns rows or a single object + `TestConnection()`; schema is auto-inferred, no manual field declarations |
| `AssetStorage` | none (built-in: `NewLocalAssetStorage(dir)`) | Store uploaded images and resolve them for `{{asset}}`: `Create`/`Get`/`List`/`Delete`/`ResolveURL`; must leave font faces out of `List` |
| `FontStorage` | none (`LocalAssetStorage` implements it too) | Font records for `@font-face`: `CreateFont`/`GetFont`/`ListFonts`/`DeleteFont` |
| `PDFGenerator`| built-in (runs Fagus)             | `Generate(ctx, html) ([]byte, error)`; default runs a [PDF engine](#pdf-engine) (`MAKEREPORT_PDF_ENGINE`, else `fagus`; set one with `SetPDFEngine`); implements `PolicyAwarePDFGenerator` |

Swap any of them with `engine.SetStorage(...)`, `engine.RegisterDataSource(name, ...)`,
`engine.SetAssetStorage(...)`, `engine.SetFontStorage(...)`, `engine.SetPDFGenerator(...)`.

Two more hooks control error reporting (see [Errors](./rest-api.md#errors)):
`engine.SetLogger(*slog.Logger)` receives the details of errors withheld from API
callers (default `slog.Default()`), and `makereport.PublicError(err)` marks an
error from your own code as safe to show.

## Storage

```go
type Storage interface {
	Create(ctx context.Context, template *Template) error
	Get(ctx context.Context, id string) (*Template, error)
	GetBySlug(ctx context.Context, slug string) (*Template, error)
	Update(ctx context.Context, template *Template) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, skip, limit int) ([]*Template, error)
}
```

### Start with a template

To ship a report with your app, put it in the storage at startup. It then appears in
the designer's report list:

```go
t := makereport.NewTemplate("Invoice", "invoice") // report name, data source name
t.Slug = "invoice"
t.Config.RawHTML = `<h1>Invoice {{number}}</h1>`

templates := makereport.NewMemoryStorage()
if err := templates.Create(ctx, t); err != nil {
	log.Fatal(err)
}
engine.SetStorage(templates)
```

With a storage that survives a restart, create the template only when `GetBySlug`
returns `ErrNotFound`. To print the report with the changes people made in the
designer, render the stored template: pass `&t.Config` of the one `GetBySlug`
returns to `RenderPDF`.

## Storage error contract

- In a template `Storage`, `Get`, `GetBySlug`, `Update` and `Delete` wrap `makereport.ErrNotFound` for an unknown id or slug,
  and the API answers `404`. `Create` and `Update` wrap `makereport.ErrSlugInUse`
  when a non-empty slug belongs to another template, and the API answers
  `409`. Any other error is a failure and answers `500`; it is logged, not
  shown. The API sets `CreatedAt` and `UpdatedAt`; a `Storage` stores them as
  given. A `Storage` that returns a plain error for an unknown id produces
  `500`. See
  [ADR 0019](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0019-storage-error-contract.md).
- `DELETE /api/assets/{id}` answers `404` for an unknown id when the
  `AssetStorage` returns an error wrapping `makereport.ErrNotFound`
  (`LocalAssetStorage` does); other errors stay `500`.

## Your own AssetStorage

An asset ID is chosen by the person who uploads the file. `Create` must reject
an ID that fails `makereport.ValidAssetID` (lowercase letters and numbers in
segments joined by single hyphens) by returning `makereport.ErrInvalidAssetID`,
and an ID that is taken by returning `makereport.ErrAssetIDExists`. The API
answers `400` and `409`, and sends the error's text to the caller, including any
text you wrap around it.

makereport uses these optional methods when your storage has them:

| Method | What it enables |
| --- | --- |
| `ReadContent(ctx context.Context, id string) (io.ReadCloser, *Asset, error)` | `GET /api/assets/{id}/content`, which the thumbnails on the `Assets` tab load. Without it that route answers `501`. |
| `RescanImages(ctx context.Context) error` | `POST /api/images/rescan`; `501` without it. |
| `RescanFonts(ctx context.Context) error` | `Refresh` on the `Fonts` tab; `501` without it. |
| `SetPublicBaseURL(url string)` | Receives the value of `SetBaseURL`. |

## Base URL

`SetBaseURL` is optional. Without it, the preview embeds images as `data:` URIs.
With it, the preview loads uploaded images from
`<base URL>/api/assets/{id}/content`:

```go
engine.SetBasePath("/designer")
engine.SetBaseURL("https://host/designer")
```

The URL must include the base path, or those image URLs answer `404`. Leave out
the trailing slash.

<!-- {% endraw %} -->
