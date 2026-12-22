# goweasy

`goweasy` (`github.com/kodingadventure/goweasy`) is an embeddable Go library that
gives an application a report designer and a rendering engine in one package:
a React designer UI (served from `go:embed`, no separate frontend deploy), a
pluggable data-source layer with automatic schema inference, a Handlebars
template engine, and PDF generation via WeasyPrint — all mounted onto your
own server as a standard `http.Handler`. Fiber v3 is supported through the
`fiberadapter` sub-package.

![The goweasy designer editing an invoice: report settings on the left, the HTML template with Handlebars tags in the middle and the available fields on the right.](./docs/guide/assets/editor-html.png)

## What you get

- A report designer in the browser, compiled into your binary with `go:embed`.
- Data sources written in Go. goweasy infers their schema, so you do not declare fields.
- Handlebars HTML templates, with built-in helpers and your own.
- A live preview, and PDF output through WeasyPrint.
- One `http.Handler` for `net/http`, chi, Gin and Echo, and `fiberadapter` for Fiber v3.
- A React component: a small wrapper around the designer that you copy into your app.

## Requirements

- Go 1.26+
- A PDF engine, for PDF generation: Python >= 3.10 with `weasyprint` >= 70.0
  installed, or the `weasyprint` command >= 70.0. goweasy runs `python3`
  unless the `GOWEASY_PDF_ENGINE` environment variable or `SetPDFEngine`
  names another path. See [PDF engine setup](./docs/guide/pdf-engine.md).
- Your `go.sum` lists the hashes of Fiber v3 and its dependencies, because
  `fiberadapter` lives in the same module. The code is not compiled into your
  binary unless you import `fiberadapter`.
- A Go HTTP server to mount `gw.Handler()` on: `net/http`, chi, Gin, Echo, or
  [Fiber v3](https://github.com/gofiber/fiber) through `fiberadapter`
- For the designer: Chrome or Edge 111+, Firefox 114+, or Safari 16.4+

## Quick example

```sh
go get github.com/kodingadventure/goweasy
```

With `net/http`:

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

The [quick start](./docs/guide/quick-start.md) goes from an empty Go project to a
first PDF.

> goweasy is pre-1.0: minor releases may contain breaking changes.

## Security

**goweasy does not authenticate requests.** Anyone who can reach its routes can
read, change and delete templates and assets, and see the rows your data sources
return. Wrap the handler in your own auth middleware:

```go
gw := goweasy.New()
gw.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", requireAdmin(gw.Handler())) // your middleware
```

Treat a template as code from its author. URLs outside goweasy's own assets and
fonts are blocked by default. Before you expose goweasy, read
[Security](./docs/guide/security.md). To report a vulnerability, see
[SECURITY.md](SECURITY.md).

## Guide

New here? Read the first three pages in order.

| Page                                                       | Answers                                                                    |
| ---------------------------------------------------------- | -------------------------------------------------------------------------- |
| [Start here](./docs/guide/README.md)                       | What the guide covers and where to go next.                                |
| [Quick start](./docs/guide/quick-start.md)                 | How to run the designer in a new Go project and make a first PDF.          |
| [Designer tour](./docs/guide/designer-tour.md)             | What each screen of the designer is for.                                   |
| [Templates & Handlebars](./docs/guide/templates.md)        | How data reaches a template, and how to write a table.                     |
| [Template reference](./docs/guide/templates-reference.md)  | Data shape, helpers, header and footer margins, page breaks, built-in CSS. |
| [Fonts & images](./docs/guide/fonts-and-images.md)         | How to add your own fonts and logos.                                       |
| [PDF engine setup](./docs/guide/pdf-engine.md)             | How to install WeasyPrint and point goweasy at it.                         |
| [Mounting on your server](./docs/guide/mounting.md)        | How to serve goweasy from `net/http`, Fiber, chi, Gin or Echo.             |
| [Embedding in React](./docs/guide/embedding.md)            | How to put the designer inside your own React app.                         |
| [Embed reference](./docs/guide/embed-reference.md)         | Every prop, event, styling part and label rule of the embedded designer.   |
| [REST API](./docs/guide/rest-api.md)                       | The HTTP routes and how they report errors.                                |
| [Go API](./docs/guide/go-api.md)                           | How to use goweasy from Go code and replace its parts.                     |
| [Security](./docs/guide/security.md)                       | What to do before anyone else can open the designer.                       |
| [FAQ](./docs/guide/faq.md)                                 | Short answers to common problems.                                          |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

goweasy is released under the [MIT License](LICENSE).

The fonts in `example/fonts/` and `testdata/fonts/` are not part of that license.
Lato, Montserrat, and Roboto are under the SIL Open Font License 1.1; each font's
folder holds its `OFL.txt`.
