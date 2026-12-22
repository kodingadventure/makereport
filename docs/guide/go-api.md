# Go API
<!-- {% raw %} -->

This page answers one question: how do you use goweasy from Go code and replace its parts?

## Programmatic usage

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/kodingadventure/goweasy"
)

type OrdersDataSource struct{}

func (o *OrdersDataSource) Fetch(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	return []map[string]interface{}{
		{"id": "ORD-001", "customer": "Jane Smith", "amount": 1500.00},
	}, nil
}

func (o *OrdersDataSource) TestConnection(ctx context.Context) error { return nil }

func main() {
	gw := goweasy.New()
	gw.RegisterDataSource("orders", &OrdersDataSource{})

	// Set up fonts from a local directory.
	assets, err := goweasy.NewLocalAssetStorage("./assets")
	if err != nil {
		log.Fatalf("asset storage: %v", err)
	}
	gw.SetAssetStorage(assets)
	gw.SetFontStorage(assets)
	assets.SetFontDirectory("./fonts")
	if err := assets.RescanFonts(context.Background()); err != nil {
		log.Printf("font scan failed: %v", err)
	}

	// Serves /api/* + the embedded designer UI.
	srv := &http.Server{Addr: ":3000", Handler: gw.Handler(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
```

Or render directly, with no HTTP layer at all:

```go
config := &goweasy.ReportConfig{
	RawHTML: `<h1>Hello {{name}}</h1>`,
}
html, err := gw.RenderHTML(ctx, config, map[string]any{"name": "World"})
pdfBytes, err := gw.RenderPDF(ctx, config, map[string]any{"name": "World"})
```

See `example_test.go` for runnable versions and `example/` for a fuller app
with several data sources (see
[Running the example app](https://github.com/kodingadventure/goweasy/blob/main/CONTRIBUTING.md#running-the-example-app)).

## Data sources from a function

The `datasource` package turns a Go function into a `DataSource`, so you do not
write the two methods yourself:

```go
orders := datasource.New(
	func(ctx context.Context, params map[string]interface{}) ([]Order, error) {
		return loadOrders(ctx, params)
	},
	datasource.WithTestConnection(func(ctx context.Context) error {
		return db.PingContext(ctx)
	}),
)
gw.RegisterDataSource("orders", orders)
```

The function may return one struct, which reaches the template as a single
object, or a slice, which reaches it as `rows`. The result goes through
`encoding/json`, so `json` tags name the fields. A `nil` slice is an error:
return an empty slice when there are no rows. Without `WithTestConnection` the
connection test always succeeds.

## PDF engine

The built-in PDF generator runs a PDF engine: the path of a Python
interpreter that has WeasyPrint (`<path> -m weasyprint`), or of the
`weasyprint` command. goweasy tells which one it is. The default path is the
`GOWEASY_PDF_ENGINE` environment variable, else `python3`. To install one, see
[PDF engine setup](./pdf-engine.md).

```go
gw.SetPDFEngine("/opt/homebrew/bin/weasyprint") // "" restores the default

info, err := goweasy.CheckPDFEngine(ctx, "/opt/homebrew/bin/weasyprint")
if err != nil {
	var ee *goweasy.PDFEngineError
	if errors.As(err, &ee) {
		log.Printf("engine unusable: %s", ee.Code)
	}
} else {
	log.Printf("%s, WeasyPrint %s", info.Kind, info.WeasyPrintVersion)
}

for _, e := range goweasy.FindPDFEngines(ctx) { // ready engines first
	log.Printf("%s ready=%v", e.Path, e.Problem == nil)
}
```

- `SetPDFEngine(path)` sets the path. It does not check it, and it affects
  only the built-in generator, not one set with `SetPDFGenerator`.
- `CheckPDFEngine(ctx, path)` probes a path (an empty path probes the default)
  and returns a `PDFEngineInfo` (`Path`, `Kind`, `PythonVersion`,
  `WeasyPrintVersion`, `Problem`). Its error is a `*PDFEngineError`, non-nil
  exactly when `Problem` is.
- `FindPDFEngines(ctx)` probes `PATH` and common install locations and lists
  every engine it finds, ready ones first, then by highest WeasyPrint version.
  It runs the candidates, so it can take a few seconds. It finds a Windows
  `weasyprint.exe` only when it is on `PATH`: otherwise point `SetPDFEngine` at
  yours.
- `PDFEngineError.Code` is one of `PDFEngineNotFound`, `PDFEngineUnrecognized`,
  `PDFEnginePythonTooOld`, `PDFEngineWeasyPrintMissing`,
  `PDFEngineWeasyPrintTooOld` or `PDFEngineFailed`. The list may grow, so keep
  a fallback message. `PDFEngineError.Path` and `Err` can hold server details:
  show them to operators, not to end users.
- `PDFEngineKindPython` and `PDFEngineKindWeasyPrint` are the values of `Kind`.
- `IsTemplateError(err)` tells a broken template (its message is written for
  the template author) from an engine or other failure.
- For how the HTTP API reports an engine error or a broken template, see
  [Errors](./rest-api.md#errors).

## Extension points

| Interface     | Default                          | Purpose                                             |
| ------------- | --------------------------------- | ---------------------------------------------------- |
| `Storage`     | `MemoryStorage` (in-process map)  | Persist templates; see [Storage](#storage) |
| `DataSource`  | none (you register your own)      | `Fetch(params)` returns rows or a single object + `TestConnection()`; schema is auto-inferred, no manual field declarations |
| `AssetStorage` | none (built-in: `NewLocalAssetStorage(dir)`) | Store uploaded images and resolve them for `{{asset}}` — `Create`/`Get`/`List`/`Delete`/`ResolveURL`; must leave font faces out of `List` |
| `FontStorage` | none (`LocalAssetStorage` implements it too) | Font records for `@font-face` — `CreateFont`/`GetFont`/`ListFonts`/`DeleteFont` |
| `PDFGenerator`| `WeasyPrintGenerator`             | `Generate(ctx, html) ([]byte, error)`; default runs a [PDF engine](#pdf-engine) (`GOWEASY_PDF_ENGINE`, else `python3`; set one with `SetPDFEngine`); implements `PolicyAwarePDFGenerator` |

Swap any of them with `gw.SetStorage(...)`, `gw.RegisterDataSource(name, ...)`,
`gw.SetAssetStorage(...)`, `gw.SetFontStorage(...)`, `gw.SetPDFGenerator(...)`.

Two more hooks control error reporting (see [Errors](./rest-api.md#errors)):
`gw.SetLogger(*slog.Logger)` receives the details of errors withheld from API
callers (default `slog.Default()`), and `goweasy.PublicError(err)` marks an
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

## Storage error contract

- The template `Storage` has a strict error contract (see
  [ADR 0019](https://github.com/kodingadventure/goweasy/blob/main/docs/adr/0019-storage-error-contract.md)). `Get`, `GetBySlug`,
  `Update` and `Delete` wrap `goweasy.ErrNotFound` for an unknown id or slug,
  and the API answers `404`. `Create` and `Update` wrap `goweasy.ErrSlugInUse`
  when a non-empty slug belongs to another template, and the API answers
  `409`. Any other error is a failure and answers `500`; it is logged, not
  shown. The API sets `CreatedAt` and `UpdatedAt`; a `Storage` stores them as
  given. A `Storage` that returns a plain error for an unknown id produces
  `500`.
- `DELETE /api/assets/{id}` answers `404` for an unknown id when the
  `AssetStorage` returns an error wrapping `goweasy.ErrNotFound`
  (`LocalAssetStorage` does); other errors stay `500`.

## Your own AssetStorage

An asset ID is chosen by the person who uploads the file. `Create` must reject
an ID that fails `goweasy.ValidAssetID` (lowercase letters and numbers in
segments joined by single hyphens) by returning `goweasy.ErrInvalidAssetID`,
and an ID that is taken by returning `goweasy.ErrAssetIDExists`. The API
answers `400` and `409`, and sends the error's text to the caller, including any
text you wrap around it.

## Base URL

`SetBaseURL` is optional. Without it, the preview embeds images as `data:` URIs.
With it, the preview loads uploaded images from
`<base URL>/api/assets/{id}/content`:

```go
gw.SetBasePath("/designer")
gw.SetBaseURL("https://host/designer")
```

The URL must include the base path, with no trailing slash. Without the base
path, those image URLs answer `404`.

<!-- {% endraw %} -->
