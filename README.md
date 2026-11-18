# goweasy

`goweasy` (`github.com/kodingadventure/goweasy`) is an embeddable Go library that
gives an application a report designer and a rendering engine in one package:
a React designer UI (served from `go:embed`, no separate frontend deploy), a
pluggable data-source layer with automatic schema inference, a Handlebars
template engine, and PDF generation via WeasyPrint — all mounted onto your
own server as a standard `http.Handler`. Fiber v3 is supported through the
`fiberadapter` sub-package.

```go
gw := goweasy.New()
gw.RegisterDataSource("orders", &OrdersDataSource{})

log.Fatal(http.ListenAndServe(":3000", gw.Handler()))
```

With Fiber v3:

```go
gw := goweasy.New()
gw.RegisterDataSource("orders", &OrdersDataSource{})

app := fiber.New()
fiberadapter.RegisterRoutes(app, gw) // github.com/kodingadventure/goweasy/fiberadapter
app.Listen(":3000")
```

See [Mounting on your server](#mounting-on-your-server) for `net/http`, Fiber,
chi, Gin, and Echo.

> goweasy is pre-1.0: minor releases may contain breaking changes.

New here? Follow the [guide](./docs/guide/README.md): a quick start in an empty Go project, a tour of the designer, and an FAQ.

## Mounting on your server

`gw.Handler()` returns an `http.Handler` that serves the API at `<base>/api/*`
and the designer UI everywhere else under `<base>`. The root package depends on
`net/http` only; `fiberadapter` carries the Fiber dependency, so `net/http`
users do not pull Fiber into their build.

`Handler()` reads the full request path, so mount it at the base path and do
not wrap it in `http.StripPrefix`. Call `SetBasePath` and `SetMaxBodySize`
before `Handler()`.

### net/http

```go
gw := goweasy.New()
gw.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", gw.Handler())

srv := &http.Server{Addr: ":3000", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
log.Fatal(srv.ListenAndServe())
```

Set `ReadHeaderTimeout`, but do not set a short `WriteTimeout`: a PDF render
can take a while. With the pattern `/designer/`, the host mux answers
`GET /designer` with a 307 redirect to `/designer/`.

### Fiber v3

```go
gw := goweasy.New()
gw.SetBasePath("/designer")

app := fiber.New()
fiberadapter.RegisterRoutes(app, gw)
```

`fiberadapter.RegisterRoutes(app, gw)` replaces the old `gw.RegisterRoutes(app)`.
Register any auth middleware on `app` before calling it.

### chi, Gin, Echo

Any router that can mount an `http.Handler` works. These snippets are checked
with `httptest` (chi v5.5.0, Gin v1.12.0, Echo v4.16.3 and v5.4.4):

```go
h := gw.Handler() // with gw.SetBasePath("/designer")

// chi
r := chi.NewRouter()
r.Mount("/designer", h)

// Gin
r := gin.New()
r.Any("/designer/*any", gin.WrapH(h))

// Echo (the same call works with github.com/labstack/echo/v4)
e := echo.New()
e.Any("/designer/*", echo.WrapHandler(h))
```

### As middleware in front of another handler

`Handler()` matches the full request path, so you can put it in front of
another handler and send everything else on. `GET /goweasy` and `GET /goweasy/`
(with `gw.SetBasePath("/goweasy")`) are both answered directly, without a
redirect. This is the pattern for the Wails asset server, which takes one
`http.Handler`:

```go
// withGoweasy sends the goweasy base path to designer and everything else to next.
func withGoweasy(designer, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/goweasy" || strings.HasPrefix(r.URL.Path, "/goweasy/") {
			designer.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

gw := goweasy.New()
gw.SetBasePath("/goweasy")
handler := withGoweasy(gw.Handler(), appHandler) // pass handler to the asset server
```

### Request body limit

The core rejects request bodies above 4 MiB with `413` and the JSON body
`{"error":"request body too large","code":"request-too-large"}`. Change the limit with
`gw.SetMaxBodySize(n)` (bytes). On Fiber, raise `fiber.Config.BodyLimit` as
well: Fiber enforces its own limit first and answers a plain-text
`Request Entity Too Large`.

### Behavior differences from the Fiber-only versions

- The `/api` routes no longer accept a trailing slash or upper-case paths.
  Fiber was lenient about both; `net/http`'s `ServeMux` is not. The frontend
  does not use either form.
- Unknown `/api/...` paths answer `404` with `{"error":"route not found","code":"route-not-found"}`
  instead of the designer HTML shell, for any method. A known path with the
  wrong method still answers `405`.
- The template `Storage` has a strict error contract (see
  [ADR 0019](docs/adr/0019-storage-error-contract.md)). `Get`, `GetBySlug`,
  `Update` and `Delete` wrap `goweasy.ErrNotFound` for an unknown id or slug,
  and the API answers `404`. `Create` and `Update` wrap `goweasy.ErrSlugInUse`
  when a non-empty slug belongs to another template, and the API answers
  `409`. Any other error is a failure and answers `500`; it is logged, not
  shown. The API sets `CreatedAt` and `UpdatedAt`; a `Storage` stores them as
  given. A `Storage` that returns a plain error for an unknown id now produces
  `500` instead of `404`.
- `DELETE /api/assets/{id}` answers `404` for an unknown id when the
  `AssetStorage` returns an error wrapping `goweasy.ErrNotFound`
  (`LocalAssetStorage` does); other errors stay `500`.
- Path parameters are decoded (`r.PathValue`). Fiber handed them over raw.
- `r.Context()` is cancelled when the client disconnects, so a PDF render stops
  with it.
- The upload endpoint reads `id` from the form body only.

## Raw mode (Handlebars HTML)

A report template (`ReportConfig`) is rendered using raw Handlebars (`{{ }}`)
HTML templates, evaluated against the data with the
[raymond](https://github.com/aymerick/raymond) engine. This gives you full
control over markup and layout.

## Raw mode, end to end

A raw template is four strings on `ReportConfig`:

| Field           | JSON key        | Purpose                                   |
| ---------------- | ---------------- | ------------------------------------------ |
| `RawHTML`         | `rawHTML`         | The document body — Handlebars + HTML     |
| `RawCSS`           | `rawCSS`           | Extra CSS, appended after the built-in CSS |
| `RawHeaderHTML`    | `rawHeaderHTML`    | Optional repeating header (per printed page) |
| `RawFooterHTML`    | `rawFooterHTML`    | Optional repeating footer (per printed page) |

At render time (`Goweasy.renderRaw`, `goweasy.go`):

1. Each of header/body/footer is parsed and executed independently as a
   raymond template, with the built-in helper set (plus anything registered
   via `RegisterHelpers`) bound to it.
2. The three fragments are concatenated: header wrapped in
   `<div class="header">`, then the body, then footer wrapped in
   `<div class="footer">`.
3. CSS is assembled as `renderer.BuildFullCSS(layout) + RawCSS` — the shared
   pipeline (`@page` rules, base styles, document font, header/footer
   positioning, pagination) that provides the foundation, so `RawCSS` only
   needs to add report-specific styling on top.
4. `renderer.WrapHTMLDocument(body, css)` wraps everything into one
   `<!DOCTYPE html>` document string.

That document string **is** the artifact everything downstream consumes —
returned as-is for preview, or piped through WeasyPrint for PDF.

## Data flow: data source → template → Preview / PDF

This follows one user session end to end — connecting a data source,
authoring a raw template, then previewing and exporting it — across the
three actors involved: you (in the browser), the embedded designer frontend,
and the Go backend (plus the data source and WeasyPrint it calls out to).

```mermaid
sequenceDiagram
    actor User
    participant FE as Frontend
    participant BE as Backend
    participant DS as DataSource
    participant WP as WeasyPrint

    note over User,DS: 1. Connect a data source and discover its schema
    User->>FE: Select data source "orders"
    FE->>BE: POST /api/data-sources/orders/test-fetch
    BE->>DS: Fetch sample rows
    DS-->>BE: sample rows
    BE->>BE: InferSchema builds a SchemaNode tree
    BE-->>FE: sampleData and schemaTree
    FE-->>User: Available Fields panel and Handlebars autocomplete are now live

    note over User,FE: 2. Author the raw template in CodeMirror
    User->>FE: Start typing a Handlebars tag in RawHTML
    FE-->>User: Suggest fields, block snippets and helpers from schemaTree
    User->>FE: Pick the uppercase helper
    FE-->>User: Inserts the uppercase snippet, reopens picker on its argument
    User->>FE: Pick a field to fill that argument

    note over User,WP: 3. Preview
    User->>FE: Open the Preview tab
    FE->>BE: POST /api/render/preview with config and dataSource
    BE->>DS: Fetch rows
    DS-->>BE: rows
    BE->>BE: renderRaw executes header, body, footer,<br/>then builds CSS and wraps the document
    BE-->>FE: rendered HTML string
    FE-->>User: sandboxed iframe renders the HTML

    note over User,WP: 4. Generate PDF
    User->>FE: Click Generate PDF
    FE->>BE: POST /api/render/pdf with config and dataSource
    BE->>DS: Fetch rows
    DS-->>BE: rows
    BE->>BE: renders the same HTML document string as step 3
    BE->>WP: inline allowed images, stylesheets and fonts as data: URIs, run the PDF engine
    WP-->>BE: PDF bytes
    BE-->>FE: application/pdf response
    FE-->>User: browser downloads report.pdf
```

Key points that diagram is making:

- **Schema discovery and rendering both start from the same `DataSource`** —
  there's no separate "field declaration" step. `InferSchema` walks the
  `Fetch` result and derives types (`string`/`number`/`boolean`/`object`/`array`)
  automatically. Array-shaped `Fetch` results are wrapped in a synthetic
  `rows` node (`rows.[0].id`, `rows.[0].customer.name`, ...) matching how
  templates actually see the data (`{{#each rows}}`); object-shaped results
  produce a flat schema rooted at the template's top level, with no `rows`
  wrapping.
- **The designer calls `Fetch` without your parameters.** The data source test
  sends `{limit: 5}`; the Preview sends the template's `staticParams`. A data
  source that needs a parameter (for example `invoiceId`) should return sample
  data when the parameter is empty, so the designer has something to show.
- **Preview and PDF are the same render up to the last step.** Both call
  `Goweasy.render()`, which normalizes the data and dispatches to
  `renderRaw`. Preview returns the HTML string directly; PDF hands that same
  string to the `PDFGenerator`.
- **The frontend never renders Handlebars itself.** `RawHTML` is opaque
  Go-side; the designer's "Preview" tab is just a sandboxed `<iframe
  srcDoc={html}>` of whatever the server rendered — no `dangerouslySetInnerHTML`,
  no client-side template engine.

## Handlebars authoring reference

### Data shape

`DataSource.Fetch` returns `(interface{}, error)` — the shape of the value
you return determines how the template sees the data:

- Return `[]map[string]interface{}` for row-like data (orders, employees,
  invoice lines, ...). It's exposed to the template as `rows`, so iterate
  with `{{#each rows}}`.
- Return `map[string]interface{}` for a single conceptual object (a company
  profile, an invoice header, settings, ...). It's exposed at the template
  root directly — no wrapping, no `{{#each}}` needed, fields are accessed by
  name straight away (e.g. `{{companyName}}`).
- Any other shape (`nil`, a scalar, a slice of non-maps, ...) is rejected
  with a descriptive error naming the offending Go type — implement one of
  the two shapes above.
- Inside `{{#each rows}}`, use `{{this}}` for the current item's raw value,
  `{{@index}}` / `{{@first}}` / `{{@last}}` for loop position, and any field
  name for that row's fields.

```handlebars
<table>
  <tbody>
    {{#each rows}}
      <tr>
        <td>{{id}}</td>
        <td>{{customer.name}}</td>
        <td>{{formatNumber amount decimals=2}}</td>
      </tr>
    {{/each}}
  </tbody>
</table>
```

### Built-in helpers (`internal/handlebars/helpers.go`)

raymond helpers have fixed arity, so multi-value math composes through
subexpressions (`{{concat (concat firstName " ") lastName}}`), and aggregate
helpers take the array positionally and the target field via a hash arg
(`{{sum items field="amount"}}`).

| Category   | Helpers                                              |
| ---------- | ----------------------------------------------------- |
| String     | `uppercase`, `lowercase`, `trim`, `concat`, `substr`, `split` |
| Number     | `add`, `subtract`, `multiply`, `divide`, `round`, `formatNumber value decimals=2 locale="id"` |
| Date       | `formatDate value "DD/MM/YYYY"`, `parseDate`         |
| Aggregate  | `sum items field="amount"`, `avg`, `min`, `max`, `count` |
| Comparison | `eq`, `gt`, `gte`, `lt`, `lte` — usable inline or in `{{#if (eq a b)}}` |

Register your own on top of (or overriding) these with
`Goweasy.RegisterHelpers(map[string]interface{}{...})` — they're available in
raw templates the same way.

### Designer editor support

`RawHTML`/`RawCSS` are edited in a CodeMirror-based editor
(`frontend/src/components/template-editor.tsx`) with Handlebars-aware
autocomplete built on the schema tree from `test-fetch`
(`frontend/src/components/handlebars-completions.ts` +
`handlebars-field-completions.ts`):

- Typing `{{` offers schema fields (with nested object/array drill-down),
  block snippets, helpers, **and** any assets you've registered
  (`frontend/src/components/handlebars-asset-completions.ts`) — picking an
  asset inserts a ready-to-render `<img src="{{asset "id"}}">` in one step
  (or the bare `{{asset "id"}}` expression if you're already inside an HTML
  attribute value).
- Selecting `each`/`if`/`unless`/`with` expands into a full block with a tab
  stop for its argument and body.
- Selecting a helper (e.g. `uppercase`) expands into a full mustache with a
  tab stop per argument (`{{uppercase str}}`), and immediately reopens the
  completion dropdown on that first argument so you can pick a schema field
  instead of typing the path by hand.
- Since fields and assets share the same bare-`{{` dropdown, a field and an
  asset with the same name (e.g. a `logo` field and a `logo` asset) both
  show up — CodeMirror groups them under separate **Fields** / **Assets** /
  **Helpers** / **Blocks** / **Keywords** section headers
  (`CompletionSection`, ranked in that order) so the two never look like a
  single ambiguous entry.

### Header/footer margin

By default, `RawHeaderHTML`/`RawFooterHTML` content aligns with the page's
content edges — the same left/right position as `RawHTML`'s body content, no
extra configuration needed. This comes from how the header/footer are laid
out (see `internal/renderer/css.go`'s `headerFooterCSS`/`headerMarginCSS`):
WeasyPrint renders them into the page's `@top-left`/`@bottom-left` margin
boxes, which are themselves already inset by the page margin, so their
containing width naturally matches the body content's width.

Set `LayoutConfig.HeaderMargin` / `LayoutConfig.FooterMargin` (CSS
margin-shorthand strings, e.g. `"0 0"` or `"10mm 20mm"`) to override this.
**These values are absolute distances from the physical page edge**, not
extra spacing added on top of the default alignment:

| `HeaderMargin`/`FooterMargin` | Effect |
| ------------------------------ | ------------------------------------------- |
| unset (empty string)           | Aligns with the body content edge (default) |
| `"0 0"`                        | Flush against the page edge — no margin at all, e.g. for an edge-to-edge banner |
| equal to the page margin (e.g. `"20mm"` when `Page.Margin` is `"20mm"`) | Reproduces the default alignment |
| greater than the page margin   | Pushes further in than the default           |

```go
config := &goweasy.ReportConfig{
	RawHeaderHTML: `<div class="banner">{{title}}</div>`,
	Layout: goweasy.LayoutConfig{
		Page:         &goweasy.PageSettings{Size: "A4", Margin: "20mm"},
		HeaderMargin: "0 0", // banner bleeds edge-to-edge, ignoring the page margin
	},
}
```

Top/bottom values in the shorthand are plain padding within the header/
footer's margin-box strip (no page-edge inset to cancel out there), so they
behave as you'd expect from ordinary CSS padding.

**Vertical space is capped by the page margin — there's no separate
"header/footer height" setting.** WeasyPrint renders header/footer content
into the page's `@top-left`/`@bottom-left` margin box, and that box's height
is *always* exactly `Page.Margin`'s top/bottom value — there's no way to
grow it to fit taller content. If your header/footer content (a multi-line
header, a large logo, a bigger font) needs more vertical room than the
configured margin provides, **increase `Page.Margin`'s top/bottom value** —
that's the only way to give it more space. Header content is anchored to
the top of that box and footer content to the bottom (`vertical-align` in
`internal/renderer/css.go`'s `pageCSS`), so if content does end up taller
than the margin allows, the overflow is one-directional and visible — it
collides with the body content rather than silently disappearing off the
physical page.

### Page break controls

Raw mode has no dedicated page-break config — it's plain Handlebars plus CSS
utility classes already shipped in the shared pagination CSS
(`internal/renderer/css.go`):

| Class              | CSS                              | Use for                          |
| ------------------ | --------------------------------- | --------------------------------- |
| `.page-break-before` | `page-break-before: always;`    | Force a break before an element   |
| `.page-break`         | `page-break-after: always;`     | Force a break after an element    |
| `.avoid-break`        | `page-break-inside: avoid;`     | Keep an element from splitting    |

**Force a page break before a section-equivalent wrapper:**

```handlebars
<div class="page-break-before">
  <h2>{{sectionTitle}}</h2>
  ...
</div>
```

**Force a page break between repeated items (skip before the first item):**

```handlebars
{{#each rows}}
  {{#unless @first}}<div class="page-break-before"></div>{{/unless}}
  <div class="item">{{name}}</div>
{{/each}}
```

**Keep the first repeated item from splitting across a page boundary:**

```handlebars
{{#each rows}}
  <div class="item {{#if @first}}avoid-break{{/if}}">{{name}}</div>
{{/each}}
```

See the "Continuation Notice Demo" template
(`example/showcase/seeds_basics.go`) for these classes applied to a real multi-page
invoice-lines render.

### Built-in styles

goweasy adds its own CSS to every rendered document (see
[ADR 0020](docs/adr/0020-built-in-styles-opt-out.md)). It styles these
elements and classes: `table`, `th`, `td`, `.row`, `.column`, `.section`,
`.section-label`, `.field` (with `.field-label`, `.field-value` and
`.field.stacked`), `hr`, `p` and `span`. A table therefore gets borders and
bold, centred headers without any CSS from you.

`.header` and `.footer` are the running elements of the page header and
footer: goweasy places them in the page margin boxes. Do not use them as
ordinary class names in the body.

To style everything yourself, set `layout.disableBuiltInStyles` to `true`
(`LayoutConfig.DisableBuiltInStyles` in Go), or turn off the "Built-in styles"
switch in the designer's page settings. That drops the groups listed above.
These stay: the `@page` rules, base and document font CSS, registered font
faces, the `.header`, `.footer` and `.continuation-notice-*` running elements,
the `.page-number` element, and the `.page-break`, `.page-break-before` and
`.avoid-break` helpers.

## Fonts

goweasy auto-discovers font files from a directory you configure at startup.
No upload step — just drop `.ttf`/`.otf`/`.woff`/`.woff2` files into a
folder organized by family and goweasy registers them automatically.

### Setup

```go
assets, err := goweasy.NewLocalAssetStorage("./assets")
if err != nil {
    log.Fatalf("asset storage: %v", err)
}
gw.SetAssetStorage(assets)
gw.SetFontStorage(assets)

// Point to your fonts directory and scan once at startup.
assets.SetFontDirectory("./fonts")
if err := assets.RescanFonts(context.Background()); err != nil {
    log.Printf("font scan failed: %v", err)
}
```

Fonts are read only from a folder on disk. If you ship fonts inside your
binary (for example with `embed.FS`), write them to a folder when the program
starts and pass that folder to `assets.SetFontDirectory`.

The directory structure should be flat — one folder per family, font files
inside:

```
fonts/
  Lato/
    Lato-Regular.ttf
    Lato-Bold.ttf
    Lato-Italic.ttf
    Lato-BoldItalic.ttf
  Roboto/
    Roboto-Regular.ttf
    Roboto-Bold.ttf
```

`RescanFonts` reads each file's SFNT metadata to detect family, weight, and
style, then groups them into the 4-slot model (Regular, Bold, Italic,
BoldItalic). Variable fonts are supported — a variable font file fills the
Regular or Italic slot and carries a `font-weight` range for interpolation.

### Using fonts in templates

Reference any registered family name in `RawCSS`:

```css
body {
  font-family: 'Lato', sans-serif;
}
h1 {
  font-family: 'Roboto', sans-serif;
  font-weight: 700;
}
```

Font-family autocomplete is available in the designer's CSS editor — type
`font-family:` and registered families appear in the dropdown.

### Rescanning at runtime

Call `POST /api/fonts/rescan` (no body) to re-scan the configured directory
after adding or removing font files. The designer's Fonts panel has a
Refresh button wired to this endpoint.

### Programmatic rescan

```go
if err := assets.RescanFonts(ctx); err != nil {
    log.Printf("rescan failed: %v", err)
}
```

Each rescan does a full clear and rebuild — fonts removed from the directory
are de-registered, new ones are picked up.

## Images

goweasy can also discover image files from a directory, deriving
human-readable asset IDs from filenames. Use this for logos, icons, and
other static images referenced in templates via `{{asset "..."}}`.

### Setup

Create `assets` with `goweasy.NewLocalAssetStorage` as shown in
[Fonts](#fonts) (it returns an error), then:

```go
assets.SetImageDirectory("./images")
if err := assets.RescanImages(context.Background()); err != nil {
    log.Printf("image scan failed: %v", err)
}
```

The directory is flat — all image files go in one folder:

```
images/
  logo.svg
  farmer-1.jpg
  icon-cart.png
```

### ID derivation

Filenames are normalized into valid asset IDs:

| Filename          | Asset ID      |
| ----------------- | ------------- |
| `logo.svg`        | `logo`        |
| `farmer-1.jpg`    | `farmer-1`    |
| `My Photo.jpeg`   | `my-photo`    |
| `icon_cart.png`   | `icon-cart`   |

Two files normalizing to the same ID (e.g. `Logo.png` vs `logo.PNG`)
cause a scan error — rename or remove the duplicate.

### Using images in templates

```handlebars
<img src="{{asset "logo"}}" alt="Logo">
<img src="{{asset "farmer-1"}}" alt="Farmer">
```

### Rescanning at runtime

Call `POST /api/images/rescan` (no body) to re-scan after adding or
removing files. Each rescan does a full clear and rebuild.

### Uploading images via the designer

The designer's Assets panel has an Upload button for one-off images.
Uploaded files are stored in the `baseDir` you pass to
`NewLocalAssetStorage` — the asset ID becomes the filename. Each upload also
gets a small metadata file next to it (`company-logo.meta.json`: original
name, MIME type, size, dimensions, creation time):

```
./assets/
  company-logo            ← uploaded bytes
  company-logo.meta.json  ← its metadata
```

The Assets panel is rebuilt from `baseDir` when the app
restarts, so uploaded images survive a restart. Don't delete the
`*.meta.json` files by hand: without one, the asset still shows up but is
named after its ID and its original filename is lost. Files already in
`baseDir` without a metadata file are picked up the same way. If a scanned
image derives the same ID as an uploaded asset, the uploaded asset wins.

This is separate from the filesystem scan. Both flows coexist:
- **Filesystem scan** — bulk images from a configured directory, IDs derived
  from filenames, no copy made (source directory is the single source of
  truth).
- **HTTP upload** — one-off images from the designer UI, stored in
  `baseDir` with a human-chosen ID.

## Remote images and fonts

By default a template may only load `data:` URIs and goweasy's own assets
and fonts. Any other URL is blocked in both the PDF and the preview. The
preview shows a warning listing the blocked URLs.

To allow remote hosts, call `SetAllowedHosts` before rendering:

```go
gw := goweasy.New()
if err := gw.SetAllowedHosts("cdn.example.com", "*.amazonaws.com"); err != nil {
    log.Fatalf("invalid allowed hosts: %v", err)
}
```

This lets a template reference images from data, for example
`<img src="{{item.photoUrl}}">`, when the host of `photoUrl` is on the list.

Entry forms:

- `host`, such as `cdn.example.com`
- `host:port`, such as `cdn.example.com:8443`
- `*.domain`, which matches subdomains of `domain` (not `domain` itself)

An empty list (or no call) blocks all remote hosts. A malformed entry makes
`SetAllowedHosts` return an error.

Notes:

- Google Fonts needs two hosts: `fonts.googleapis.com` and
  `fonts.gstatic.com`.
- Redirects are not followed. Register the host of the final URL.
- Security: allow only hosts you control or trust. Do not allow a host that
  has an open redirect, or one where users can supply the URL.
- A custom `PDFGenerator` that does not implement `PolicyAwarePDFGenerator`
  must apply its own fetch filtering.
- The built-in PDF generator requires WeasyPrint 70.0 or newer (see
  [Requirements](#requirements)).
- In a PDF, goweasy itself fetches each allowed URL and embeds it as a `data:`
  URI; WeasyPrint is not allowed to fetch anything. Defaults: 10 seconds and
  10 MiB per source, 50 MiB per render, and `@import` chains up to 5 levels
  deep. A source over a limit is skipped and the PDF is still produced. Change
  the limits with `gw.SetPDFFetchLimits(goweasy.PDFFetchLimits{...})`; a zero
  field keeps its default.
- Only fonts whose family the template uses are embedded in the PDF.
- `srcset` is not loaded in a PDF (WeasyPrint uses `src`).
- See [ADR 0018](docs/adr/0018-fetch-policy-enforced-in-go.md).

## Security

**goweasy does not authenticate requests.** Without protection, anyone who can
reach the routes can read, change, and delete templates, upload and delete
assets, run every registered data source and see the rows it returns, and start
PDF renders. Wrap the handler in your own auth middleware:

```go
gw := goweasy.New()
gw.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", requireAdmin(gw.Handler())) // your middleware
```

With Fiber, register the middleware before `fiberadapter.RegisterRoutes`:

```go
app := fiber.New()
app.Use("/designer", requireAdmin) // your middleware; runs before the routes below

gw := goweasy.New()
gw.SetBasePath("/designer")
fiberadapter.RegisterRoutes(app, gw)
```

This covers both the API and the designer page. To send a token from the
browser, see [Forwarding your app's auth to the widget](#forwarding-your-apps-auth-to-the-widget).

Before exposing goweasy, check these:

- **Treat a template as code from its author.** Give template access only to
  people you trust with the data your data sources return. A template can show
  any field of those rows, and the render endpoints accept an inline template,
  so anyone who can call them can do the same.
- **Limit what data sources return.** `test-fetch` and the render endpoints pass
  caller-supplied params to `Fetch`. Check them in your `DataSource`, and don't
  rely on the designer UI to restrict them.
- **Remote URLs are blocked by default.** Keep it that way unless you need them;
  see [Remote images and fonts](#remote-images-and-fonts) for the rules on
  allowing a host.
- **Official documents:** call `SetAllowSlugClientData(false)` so callers can't
  supply their own data to the by-slug endpoints; see [REST API](#rest-api).
- **Add rate limits and a timeout.** Each PDF render starts a WeasyPrint process, and
  goweasy sets no rate limit or render timeout of its own. Put limits on
  `/api/render/*` in your middleware.
- **Serve `RenderHTML` output with care.** The preview endpoint adds a CSP and the
  designer shows it in a sandboxed iframe. `RenderHTML` adds neither, so scripts
  in a template would run on your origin if you serve its output directly.
- **Error messages:** errors from your own code stay hidden from API callers
  unless you wrap them with `PublicError`, so only wrap messages that are safe to
  show; see [Errors](#errors).
- **Keep WeasyPrint updated.** Versions before 70.0 are missing a security fix to
  the URL fetcher that the fetch policy relies on.

To report a vulnerability, see [SECURITY.md](SECURITY.md).

## Extension points

| Interface     | Default                          | Purpose                                             |
| ------------- | --------------------------------- | ---------------------------------------------------- |
| `Storage`     | `MemoryStorage` (in-process map)  | Persist templates — `Create`/`Get`/`GetBySlug`/`Update`/`Delete`/`List`. Wrap `ErrNotFound` (404) and `ErrSlugInUse` (409); the API sets `CreatedAt`/`UpdatedAt`; see [ADR 0019](docs/adr/0019-storage-error-contract.md) |
| `DataSource`  | none (you register your own)      | `Fetch(params)` returns rows or a single object + `TestConnection()`; schema is auto-inferred, no manual field declarations |
| `AssetStorage` | none (built-in: `NewLocalAssetStorage(dir)`) | Store uploaded images and resolve them for `{{asset}}` — `Create`/`Get`/`List`/`Delete`/`ResolveURL`; must leave font faces out of `List` |
| `FontStorage` | none (`LocalAssetStorage` implements it too) | Font records for `@font-face` — `CreateFont`/`GetFont`/`ListFonts`/`DeleteFont` |
| `PDFGenerator`| `WeasyPrintGenerator`             | `Generate(ctx, html) ([]byte, error)`; default runs a [PDF engine](#pdf-engine) (`GOWEASY_PDF_ENGINE`, else `python3`; set one with `SetPDFEngine`); implements `PolicyAwarePDFGenerator` |

Swap any of them with `gw.SetStorage(...)`, `gw.RegisterDataSource(name, ...)`,
`gw.SetAssetStorage(...)`, `gw.SetFontStorage(...)`, `gw.SetPDFGenerator(...)`.

Two more hooks control error reporting (see [Errors](#errors)):
`gw.SetLogger(*slog.Logger)` receives the details of errors withheld from API
callers (default `slog.Default()`), and `goweasy.PublicError(err)` marks an
error from your own code as safe to show.

## REST API

Mounted under `/api` by `Handler()` (`api.go`), alongside the
embedded designer UI as a SPA fallback on all other paths (or under a prefix —
see [Mounting under a non-root path](#mounting-under-a-non-root-path)):

| Method | Path                                    | Purpose                                            |
| ------ | ---------------------------------------- | --------------------------------------------------- |
| POST   | `/api/templates`                         | Create a stored template                            |
| GET    | `/api/templates`                         | List templates (paginated: `skip`, `limit`)         |
| GET    | `/api/templates/:id`                     | Get a template                                      |
| PUT    | `/api/templates/:id`                     | Update a template                                   |
| DELETE | `/api/templates/:id`                     | Delete a template                                   |
| GET    | `/api/data-sources`                      | List registered data source names                   |
| POST   | `/api/data-sources/:type/test-fetch`     | Fetch sample rows + infer schema (field picker/autocomplete source) |
| POST   | `/api/assets`                            | Upload an image asset (multipart, field "file")     |
| GET    | `/api/assets`                            | List all assets (paginated: `skip`, `limit`)        |
| GET    | `/api/assets/:id/content`                | Serve asset file content                            |
| DELETE | `/api/assets/:id`                        | Delete an asset                                     |
| GET    | `/api/fonts`                             | List registered font families (for CSS autocomplete) |
| POST   | `/api/fonts/rescan`                      | Re-scan the configured font directory               |
| GET    | `/api/images`                            | List discovered image assets                        |
| POST   | `/api/images/rescan`                     | Re-scan the configured image directory              |
| POST   | `/api/render/preview`                    | Render `{config, data \| dataSource}` → `{html}`     |
| POST   | `/api/render/pdf`                        | Render → PDF bytes (`application/pdf` download)      |
| POST   | `/api/render/preview-by-slug/:slug`      | Render a stored template; optional body `{data, staticParams}` → `{html}` |
| POST   | `/api/render/pdf-by-slug/:slug`          | Same, → PDF bytes                                    |
| POST   | `/api/render/validate-expression`        | Parse-check a standalone Handlebars expression        |

Rendering never requires a stored template — `config` and `data` (or a
`dataSource` reference) are provided inline in the request body, so you can
render ad hoc without going through the CRUD endpoints at all. Programmatic
callers (no HTTP) use `Goweasy.RenderHTML` / `Goweasy.RenderPDF` directly.

The by-slug endpoints render a stored template. Anyone who can call them can
supply their own `data` or `staticParams` in the body. When the output is an
official document (invoice, receipt) that must only contain what the stored
template's data source returns, call `SetAllowSlugClientData(false)`: such
requests then get `403`, and an empty body renders from the template's stored
`staticParams`. Put authentication in front of these routes either way.

### Errors

Failures are answered with the matching HTTP status and a JSON body
`{"error": "<message>", "code": "<code>", "params": {...}}`. `error` is always an
English message; `code` is a stable identifier the designer translates (see
"Translating the designer"); `params` holds the values that go into the text and
is left out when empty. The message depends on where the error came from:

- Errors goweasy raises itself are sent as-is: invalid input (`invalid request
  body`, `slug is required`, an unknown data source or slug), and template
  errors from Handlebars parsing or rendering, so the designer can show a typo
  to the template author.
- Every other error (your `Storage`, `AssetStorage`, `FontStorage`,
  `DataSource`, the PDF generator, file I/O) can carry file paths or database
  details, so the caller only gets `internal error` (5xx) or the HTTP status
  text such as `Bad Request` (4xx). The original error is logged with
  `log/slog`; route it with `gw.SetLogger(slog.New(...))`.

Codes goweasy raises itself (the list only grows; a code is never renamed):

| Code | Status | Params |
| --- | --- | --- |
| `invalid-body` | 400 | |
| `request-too-large` | 413 | |
| `route-not-found` | 404 | |
| `name-required` | 400 | |
| `slug-required` | 400 | |
| `slug-in-use` | 409 | `slug` |
| `slug-client-data-forbidden` | 403 | |
| `template-not-found` | 404 | |
| `data-source-not-found` | 400, 404 | `type` |
| `data-source-connection-failed` | 500 | `detail` when the cause is a `PublicError` |
| `data-source-fetch-failed` | 500 | `detail` when the cause is a `PublicError` |
| `template-error` | 400 | `detail` |
| `asset-id-required` | 400 | |
| `asset-id-invalid` | 400 | |
| `asset-id-exists` | 409 | |
| `file-required` | 400 | |
| `file-type-unsupported` | 400 | `type` |
| `asset-not-found` | 404 | |
| `asset-storage-missing` | 503 | |
| `font-storage-missing` | 503 | |
| `content-not-supported` | 501 | |
| `font-rescan-unsupported` | 501 | |
| `image-rescan-unsupported` | 501 | |
| `internal-error` | 5xx | |
| `request-failed` | 4xx | `status` |

An error you wrap with `goweasy.PublicError` carries no `code`, so the designer
shows its message as-is. `request-failed` is also shown as the server's own `error`
text (for example `Bad Request`).

To let a message from your own code reach the designer, wrap it with
`goweasy.PublicError`:

```go
func (s *CRM) Fetch(ctx context.Context, params map[string]interface{}) (interface{}, error) {
    row, err := s.find(ctx, params["customer"])
    if errors.Is(err, errNotFound) {
        return nil, goweasy.PublicError(fmt.Errorf("customer %v not found", params["customer"]))
    }
    return row, err // anything else stays hidden and is logged
}
```

The message sent is the text of the `PublicError` itself; an error that wraps
it does not add its own text. `test-fetch` prefixes it with `Connection failed:`
or `Fetch failed:`; without `PublicError` it answers just `Connection failed`
or `Fetch failed`.

## Mounting under a non-root path

By default `Handler()` serves the API at `/api/*` and the designer SPA
as a catch-all on everything else — fine when GoWeasy owns the whole
server. If your app also serves its own routes on the same server (e.g.
GoWeasy embedded as an admin/reporting section alongside a main
application), call `SetBasePath` first to scope both under a prefix instead
of the root, so the SPA catch-all doesn't swallow your own routes:

```go
gw := goweasy.New()
gw.SetBasePath("/designer") // must be called before Handler

mux := http.NewServeMux()
mux.Handle("/designer/", gw.Handler())  // API at /designer/api/*, SPA at /designer/*
mux.HandleFunc("/", myHomeHandler)      // untouched — not intercepted by the SPA
mux.HandleFunc("/invoices", myInvoices) // untouched
```

With Fiber, `fiberadapter.RegisterRoutes(app, gw)` does the same on a
`*fiber.App`.

This is a runtime choice, not a build-time one — the embedded frontend
(`frontend/build`) is always built with a root asset base and shared
by every consumer of this library, so a published `goweasy` binary isn't
tied to any one app's mount path. `serveUI` (`embed.go`)
serves the single embedded `widget.js` (the Custom Element bundle),
prefixed with a `window.__GOWEASY_BASE_PATH__="{basePath}";` assignment at
serve time, plus a Go-generated HTML shell for the full-page fallback case.
The frontend's API client (`frontend/src/api/client.ts`) reads that same
global to derive its request prefix. No env var, no separate frontend build
per mount path.

## Embedding the designer as a React component

What goweasy actually ships for this is the `<goweasy-designer>` Custom
Element, served as `widget.js` (see above) — that's the only build
artifact. `<GoWeasyDesigner/>` is **not** part of the goweasy package;
there's no npm install for it. It's a small reference React wrapper
around `<goweasy-designer>` that you copy into your own project and then
own — see step 2. This split exists because a Custom Element is
framework-agnostic (works from plain JS, Vue, Angular, ...), while a nice
React call-site (`<GoWeasyDesigner templateId={...} onSave={...} />`)
needs a thin per-framework adapter on top of it.

If your app is itself a React SPA with its own router and nav chrome (the
common case — an admin panel, a back office), don't point users at the
full-page `{basePath}` mount from the previous section. Instead render
`<goweasy-designer>` (via your copy of the wrapper) as a route inside your
own app: your nav bar, header, and sidebar stay on screen around it, and
it's just another page as far as your router is concerned. Being a plain
Custom Element, not an iframe, it also shares your page's viewport/scroll
instead of being boxed into a fixed-size frame.

### 1. Load `widget.js` once, in your HTML shell

```html
<!-- index.html -->
<script src="/designer/widget.js" defer></script>
```

`/designer` here must be the exact `basePath` you passed to
`gw.SetBasePath(...)` on the Go side (or `/widget.js` at the root if you
didn't call `SetBasePath` at all). This is a plain `<script>` tag, not a
module import — it registers `<goweasy-designer>` as a global Custom
Element the same way any other web-component library would. Add it once;
every `<GoWeasyDesigner/>` you render anywhere in the app reuses the same
registration. No dynamic `document.createElement("script")`, no
ready-state polling.

### 2. Copy the React wrapper into your project — goweasy doesn't ship it

`<GoWeasyDesigner/>` is a small reference component that lives in this
repo purely as a copy-paste starting point (`example/frontend/src/embed/` has
a live example — its files are byte-identical to the ones below,
copied as-is). Copy all three files into your own source tree (e.g.
`src/embed/`):

| File | Purpose |
| --- | --- |
| [`frontend/embed/goweasy-designer.tsx`](frontend/embed/goweasy-designer.tsx) | The React wrapper's implementation (the `GoWeasyDesigner` function). Freely modify your copy — add local state, wrap it in your own error boundary, whatever your app needs. |
| [`frontend/embed/goweasy-designer-elements.d.ts`](frontend/embed/goweasy-designer-elements.d.ts) | The canonical, framework-level **contract**: the JSX typing for `<goweasy-designer>`, the `GoWeasySavedTemplate` event-payload shape, and the `GoWeasyDesignerProps` prop shape. Treat this file as fixed — if you need extra props, `extend` the interface in your own types rather than editing it (see below), so your copy stays traceable back to the contract goweasy publishes. |
| [`frontend/embed/goweasy-designer-labels.ts`](frontend/embed/goweasy-designer-labels.ts) | The `GoWeasyLabels` type and `goweasyLabelsEn`, the English dictionary to start a translation from (see [Translating the designer](#translating-the-designer)). Treat it as fixed, like the `.d.ts`. |

All three files have zero imports from goweasy's `frontend/src/`, so they
compile standalone in any React 19 + TypeScript project — nothing else to
install for them to work.

Since your app already depends on `github.com/kodingadventure/goweasy` in
`go.mod`, you don't have to copy these by hand — `cmd/goweasy-sync` embeds
all three files (`go:embed`, via `frontend/embed`) and writes them out for you,
version-matched to whatever goweasy release your `go.sum` already pins:

```bash
go run github.com/kodingadventure/goweasy/cmd/goweasy-sync embed-types --out frontend/src/embed
```

Add `--check` to verify without writing — it exits non-zero if the local
copy is missing or differs from the embedded source, e.g. as a CI step
after bumping the goweasy version:

```bash
go run github.com/kodingadventure/goweasy/cmd/goweasy-sync embed-types --out frontend/src/embed --check
```

Wire it into your project's task runner once, e.g. a moon.yml task (this
repo's own `example/moon.yml` does exactly this — see `sync-designer-types`):

```yaml
tasks:
  sync-designer-types:
    command: "go run github.com/kodingadventure/goweasy/cmd/goweasy-sync embed-types --out frontend/src/embed"
```

`goweasy-sync` overwrites the destination files outright, so re-run it
(rather than hand-editing) after any goweasy upgrade. Local customizations
to your copy — the whole point of "copy, don't install" — are wiped by a
re-sync just like any other overwrite; keep custom logic in a separate
file that imports from your `goweasy-designer.tsx` copy instead of editing
it in place.

`embed-types` marks each file that did not exist in the destination before with `(new)` (for
example `wrote frontend/src/embed/goweasy-designer-labels.ts (new)`) and ends with
`embed-types: <n> new file(s); add them to version control`. Commit those files too: a goweasy
upgrade can add contract files.

### 3. Wire it into a route

This is the actual pattern used by `example/frontend` — a "Templates" list
page with an "Open in Designer" button per row, and a `/templates/designer/:templateId?`
route that mounts the designer:

```tsx
// src/pages/designer-page.tsx
import { useParams } from "react-router-dom";
import { GoWeasyDesigner } from "../embed/goweasy-designer";

export function DesignerPage() {
  const { templateId } = useParams(); // undefined -> designer opens on its own template list
  return <GoWeasyDesigner templateId={templateId} style={{ height: "calc(100vh - 140px)" }} />;
}
```

```tsx
// wherever you list templates
<Button component={Link} to={`/templates/designer/${template.id}`}>
  Open in Designer
</Button>
```

Since `<GoWeasyDesigner/>` renders inside your own layout, give it an
explicit height (as above) — it doesn't know about your header/footer
chrome and won't size itself around them automatically.

### Props

```tsx
<GoWeasyDesigner templateId={templateId} onSave={onSave} onClose={onClose} />
```

Every prop, event, styling part and label rule is listed in the
[Embed reference](docs/guide/embed-reference.md).

`GoWeasySavedTemplate`, also in `goweasy-designer-elements.d.ts`, is the
payload shape of the `goweasy:save` event the Custom Element dispatches —
deliberately decoupled from goweasy's internal `Template` type so the
contract has no dependency on it:

```ts
interface GoWeasySavedTemplate {
  id: string;
  name: string;
  slug: string;
  [key: string]: unknown;
}
```

The Custom Element's events and the `preventDefault()` contract are in the
[Embed reference](docs/guide/embed-reference.md#events).

Need a prop `<GoWeasyDesigner/>` doesn't have? Extend the contract instead
of editing it, and handle the new field in your copy of the
`GoWeasyDesigner` function body:

```ts
interface MyDesignerProps extends GoWeasyDesignerProps {
  theme?: "light" | "dark";
}
```

### Forwarding your app's auth to the widget

The widget's own `{basePath}/api/*` calls (template CRUD, render preview/PDF, data-source
test-fetch) go through its own internal `axios` instance — they do **not** automatically carry
any auth your host app already attaches to its own requests (a `fetch`/`axios` interceptor you
set up for your own API calls has no effect on the widget's). If your backend requires an
`Authorization` header (rather than relying on a same-origin session cookie, which the browser
attaches automatically with no wiring needed), pass `getAuthHeaders`:

```tsx
<GoWeasyDesigner
  templateId={templateId}
  getAuthHeaders={() => ({ Authorization: `Bearer ${getMyAppToken()}` })}
/>
```

It's called fresh before every request, so a token your app rotates mid-session (a refresh
flow) is picked up on the next call without remounting the widget.

Each `<GoWeasyDesigner/>` has its own provider, so several designers on one page can
authenticate independently. To point them at different backends, give each its own
`basePath` (the exact value passed to `gw.SetBasePath(...)` on that backend); without it, the
widget uses the base path of the page's `widget.js`.

```tsx
<GoWeasyDesigner basePath="/billing-designer" getAuthHeaders={billingAuth} />
<GoWeasyDesigner basePath="/hr-designer" getAuthHeaders={hrAuth} />
```

### Theming the widget

The widget mounts its own separate React root (`ReactDOM.createRoot` inside the Custom
Element), so it's never nested inside your app's own `MantineProvider` — nothing flows in via
context inheritance. If you want the widget to match your app's Mantine theme, pass it
explicitly through the `theme` prop:

```tsx
<GoWeasyDesigner templateId={templateId} theme={{ primaryColor: "grape" }} />
```

The wrapper compares `theme`, `styles`, `classNames` and `labels` by content, so an object
literal built on every render does not re-apply them; the widget updates only when a value
changes. The wrapper's imports have no file extensions, so your `tsconfig` does not need
`allowImportingTsExtensions`.

Whatever you pass is merged into the widget's own theme, with one exception: the widget always
wins on `theme.components.Portal`, regardless of what you set there — that's what keeps
Modal/Select/Tooltip dropdowns rendering inside the widget's scoped portal container (see
"Styling and Mantine portals" below) instead of wherever your app's own Portal target points.

Light/dark mode works the same way — the widget's `MantineProvider` doesn't know your app is in
dark mode just because your page around it is, and it never reads or writes your app's own
`mantine-color-scheme-value` (it keeps its own, separately namespaced, local-storage key so the
two never collide). Pass `colorScheme` explicitly to keep it in sync:

```tsx
import { useMantineColorScheme } from "@mantine/core";

function DesignerPage() {
  const { colorScheme } = useMantineColorScheme();
  return <GoWeasyDesigner templateId={templateId} colorScheme={colorScheme} />;
}
```

Omit it and the widget stays in light mode regardless of your app's own scheme. The widget's CSS
variables and `data-mantine-color-scheme` attribute are also scoped to its own DOM subtree (and
its portal container), not written to `document.documentElement`/`:root` — so mounting it never
overrides colors elsewhere on your page, even if your app's own top-level `MantineProvider` also
manages the `<html>` element.

The code editors use the theme's monospace font (`theme.fontFamilyMonospace`) at the theme's `sm` font size (`theme.fontSizes.sm`), not the browser's default monospace at 16px.

### Translating the designer

The designer's UI text is English by default. Pass `locale="id"` for the built-in Indonesian dictionary:

```tsx
<GoWeasyDesigner templateId={templateId} locale="id" />
```

For another language, write a full dictionary and pass it with its locale tag. Start from `goweasyLabelsEn`
(the English template, exported from `goweasy-designer-labels.ts` and re-exported by `goweasy-designer.tsx`) and
type the result as `GoWeasyLabels`, so a missing key fails to compile:

```tsx
import { goweasyLabelsEn, type GoWeasyLabels } from "./goweasy-designer";

const hi: GoWeasyLabels = { ...goweasyLabelsEn, "header.back": "वापस" /* ...the other keys */ };

<GoWeasyDesigner templateId={templateId} locale="hi" labels={hi} />;
```

To follow a language picker in your own Settings page, drive `locale` from your state. The designer re-renders
in place, so the open template and unsaved edits stay:

```tsx
const { language } = useSettings(); // "en" | "id" | ...
return <GoWeasyDesigner templateId={templateId} locale={language} />;
```

- Label keys are `<area>.<name>` (for example `header.back`); server error texts use `error.<code>`. Text with
  a variable uses a `{name}` placeholder.
- Keep `labels` stable: a module constant or `useMemo`, not an object literal built on every render.
- `goweasy-designer-labels.ts` is part of the contract `goweasy-sync embed-types` copies into your app, so
  re-run it after upgrading.
- The key set is additive (see [ADR 0017](docs/adr/0017-ui-language-labels-and-error-codes.md)). A key added in
  a later release falls back to English until you translate it.
- Template content, the Preview and the PDF are not translated; they are whatever the template author wrote.
- The CodeMirror search panel (`Ctrl+F`) and the autocomplete section names stay English.

### Customizing the header

The header's title, icon, and "New Report" button, and the editor's "Back", "Download PDF" and "Save Report" buttons, are each independently overridable. When `title={null}`, `icon={null}` and `newReportButton={false}` are all given, the header row is not rendered at all. `title`,
`newReportButton`, `backButton`, `downloadPdfButton` and `saveButton` accept either a shorthand (a plain string, or nothing) or the full Mantine
`TextProps`/`ButtonProps` shape for size, color, weight, or any other styling:

```tsx
<GoWeasyDesigner
  templateId={templateId}
  title="My Reports"
  icon={<IconClipboardText size={28} />}
  newReportButton={{ children: "Add Report", size: "xs", color: "grape" }}
/>
```

```tsx
// Full control over the title too — any TextProps, not just the text
<GoWeasyDesigner
  templateId={templateId}
  title={{ children: "My Reports", fw: 900, c: "grape" }}
/>
```

Keep the button props (`newReportButton`, `backButton`, `downloadPdfButton`, `saveButton`)
stable: a module constant or `useMemo`, so the wrapper does not re-apply them on every render.

`newReportButton`'s object form falls back to `children: "New Report"`, the default
`leftSection` icon, and `onClick` opening the create wizard, for any of those you omit —
override `onClick` yourself if you need different behavior. Pass `title={null}` or `icon={null}`
to hide either one entirely (omit them instead of passing `null` to keep the defaults). Pass
`newReportButton={false}` to hide the button entirely. `backButton`, `downloadPdfButton` and `saveButton`
work the same way:

```tsx
<GoWeasyDesigner templateId={templateId} backButton={false} downloadPdfButton={false} />
```

**Caveat on custom `icon` components:** the widget bundles its own React copy. A plain element
(an inline SVG, an `<img>`, a stateless icon component with no hooks — like the Tabler icons
shown above) is always safe. A custom icon *component* that itself calls hooks can throw
"Invalid hook call" if it resolves against a React copy different from the widget's bundled one
— prefer static elements.

### Styling internal parts

`styles` and `classNames` let you reach into eight named seams of the widget's internal
layout:

```tsx
<GoWeasyDesigner
  templateId={templateId}
  styles={{ root: { backgroundColor: "#fafafa" } }}
  classNames={{ header: "my-app-header" }}
/>
```

| Part | Layout node |
| --- | --- |
| `root` | The widget's outer container. |
| `header` | The header bar (title, icon, "New Report" button). |
| `editorArea` | The content area below the header (template list / editor / create wizard). |
| `sidePanelLeft` | The Report Details panel. |
| `sidePanelRight` | The Available Fields panel. |
| `tabs` | The tabs in the middle of the editor. |
| `codeEditor` | Each HTML/CSS code editor. |
| `previewPanel` | The content of the Preview tab. |

The part list is copy-pasted into consumer repos along with the rest of the contract, so a
future release may add parts (additive, non-breaking) but won't rename or remove existing ones
(see [ADR 0016](docs/adr/0016-named-styling-seams.md)).

- The side panels carry a `data-collapsed` attribute (`"true"` or `"false"`). When collapsed,
  the rail width and its gap to the tabs come from `--goweasy-panel-rail-width` (default
  `40px`) and `--goweasy-panel-rail-gap` (default the theme's `md` spacing). Set them through
  `styles` on that panel or on `root`; `width` in `styles` applies only while the panel is open.
  The `GoWeasyDesignerCssVars` type lists these variables.
- `editorArea` carries a default padding of the theme's `md` spacing; padding from
  `styles.editorArea` or `classNames.editorArea` replaces it.
- `header` has no target when the header collapses (see "Customizing the header").

```tsx
<GoWeasyDesigner
  styles={{
    root: { "--goweasy-panel-rail-width": "32px", "--goweasy-panel-rail-gap": "8px" },
  }}
/>
```

Mantine components inside the widget (Accordion, Tabs, Button, Text, Tooltip, ...) can be styled
through the `theme` prop, for example
`theme={{ components: { Tabs: { styles: { ... }, defaultProps: { ... } } } }}`. CodeMirror is not
a Mantine component: use the `codeEditor` seam, plus `theme.fontFamilyMonospace` and
`theme.fontSizes.sm`.

### Styling and Mantine portals

The widget ships its own Mantine v9 styles scoped under a
`[data-goweasy-designer]` attribute selector, so it won't leak into or
clash with your host app's CSS even if your app also uses Mantine at a
different version. This scoping also covers Mantine components that
portal to `document.body` (`Modal`, `Select`/`Combobox` dropdowns,
`Tooltip`, ...) — the widget redirects its own Mantine `Portal` target to
a container it controls, so those still render styled correctly instead
of picking up whatever (or no) styles are active at `document.body`. You
don't need to do anything for this to work; it's mentioned here only so a
misstyled dropdown is recognized as a bug report, not expected behavior.

### How it works

The full-page `{basePath}` mount (documented in the previous section) is a
thin HTML shell around the exact same `<goweasy-designer>` Custom Element
that `<GoWeasyDesigner/>` renders — there is one implementation of the
Designer UI, consumed two ways: inline in your own React tree via
`<GoWeasyDesigner/>`, or full-bleed when navigating directly to
`{basePath}`. Pick per-consumer: embed if you have your own SPA shell,
full-page-mount if you don't.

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
with several data sources (see "Running the example app" below).

### PDF engine

The built-in PDF generator runs a PDF engine: the path of a Python
interpreter that has WeasyPrint (`<path> -m weasyprint`), or of the
`weasyprint` command. goweasy tells which one it is. The default path is the
`GOWEASY_PDF_ENGINE` environment variable, else `python3`. To install one, see
[PDF engine setup](docs/guide/pdf-engine.md).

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
  It runs the candidates, so it can take a few seconds. It does not look for a
  Windows `weasyprint.exe`: point `SetPDFEngine` at yours.
- `PDFEngineError.Code` is one of `PDFEngineNotFound`, `PDFEngineUnrecognized`,
  `PDFEnginePythonTooOld`, `PDFEngineWeasyPrintMissing`,
  `PDFEngineWeasyPrintTooOld` or `PDFEngineFailed`. The list may grow, so keep
  a fallback message. `PDFEngineError.Path` and `Err` can hold server details:
  show them to operators, not to end users.
- `PDFEngineKindPython` and `PDFEngineKindWeasyPrint` are the values of `Kind`.
- `IsTemplateError(err)` tells a broken template (its message is written for
  the template author) from an engine or other failure.
- Over HTTP, an engine error answers `503` with `code` set to
  `pdf-engine-<code>` (for example `pdf-engine-python-too-old`) and, where
  relevant, the params `version` and `minimum`. The path never appears in the
  body. A broken template answers `400`.

## Running the example app

`example/` is a separate Go module (`github.com/kodingadventure/goweasy/example`)
with a realistic invoicing app built on goweasy: seeded templates and data
sources in `example/showcase/`, and a React front end in `example/frontend/`.
Tool versions (Node, Go, golangci-lint) are pinned in `.moon/toolchains.yml`
and installed by [moon](https://moonrepo.dev); run everything through
`moon run`:

```sh
moon run root:install      # Go and frontend dependencies
moon run example:dev       # the example app (Vite on :5174, Go API on :8080)
moon run example:seed      # sample companies, invoices, and payments (the app starts empty)
moon run root:dev          # the designer dev server (:5173) against the example backend
```

PDF output needs WeasyPrint (`moon run root:install-weasyprint`). The example
runs `python3` unless `GOWEASY_PDF_ENGINE` names another engine (see
`example/.env.example`).

## Project layout

```
*.go (repo root)     Public package goweasy — Goweasy struct, domain model
                     types (defined here), Storage/DataSource/PDFGenerator interfaces,
                     the net/http Handler, go:embed frontend serving, schema
                     inference.
fiberadapter/        Fiber v3 adapter (fiberadapter.RegisterRoutes).
datasource/          Generic DataSource adapter (datasource.New).
testdata/            Fixtures shared by the tests.
internal/renderer/   Shared CSS and document-wrapper pipeline (BuildFullCSS,
                     WrapHTMLDocument) for raw-mode rendering.
internal/handlebars/ Built-in raymond helpers for raw-mode templates.
internal/pdf/        WeasyPrint PDF generator: engine detection, and the Go
                     resource inliner that enforces the Fetch Policy.
frontend/            React 19 + Mantine + Vite designer UI. The built bundle
                     frontend/build/widget.js is committed and embedded at
                     compile time. frontend/embed/ holds the
                     <GoWeasyDesigner/> copy-paste contract, go:embedded for
                     cmd/goweasy-sync.
cmd/goweasy-sync/    CLI consumer apps `go run` to sync the embed contract
                     into their own source tree (see "Embedding the
                     designer as a React component" above).
example/             Separate Go module: the example app (showcase/ holds the
                     seeded templates and data sources, frontend/ the React
                     app). example_test.go at the root holds the godoc examples.
tests/               Renderer unit + integration tests (PDF tests skip when
                     WeasyPrint isn't installed; CI makes that a failure).
                     requirements.txt pins the WeasyPrint version CI uses.
scripts/             Maintenance scripts.
docs/                ADRs and agent docs.
```

## Requirements

- Go 1.26+
- A PDF engine, for PDF generation: Python >= 3.10 with `weasyprint` >= 70.0
  installed, or the `weasyprint` command >= 70.0. goweasy runs `python3`
  unless the `GOWEASY_PDF_ENGINE` environment variable or `SetPDFEngine`
  names another path. See [PDF engine setup](docs/guide/pdf-engine.md).
  `PYTHON_PATH` is no longer read.
- Your `go.sum` lists the hashes of Fiber v3 and its dependencies, because
  `fiberadapter` lives in the same module. The code is not compiled into your
  binary unless you import `fiberadapter`.
- A Go HTTP server to mount `gw.Handler()` on: `net/http`, chi, Gin, Echo, or
  [Fiber v3](https://github.com/gofiber/fiber) through `fiberadapter`
- For the designer: Chrome or Edge 111+, Firefox 114+, or Safari 16.4+

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

goweasy is released under the [MIT License](LICENSE).

The fonts in `example/fonts/` and `testdata/fonts/` are not part of that license.
Lato, Montserrat, and Roboto are under the SIL Open Font License 1.1; each font's
folder holds its `OFL.txt`.
