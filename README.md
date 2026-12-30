<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/guide/assets/makereport-logo-dark.svg">
    <img src="./docs/guide/assets/makereport-logo-light.svg" alt="makereport" width="360">
  </picture>
</h1>

**makereport** is a Go library that adds a report designer and PDF output to your
application. People design reports in the browser as
[Handlebars](https://handlebarsjs.com/) templates (HTML with `{{field}}` tags),
your Go code supplies the data, and [Fagus](https://github.com/nforst/fagus), a
program that turns HTML and CSS into PDF without a browser, makes the file.

**AI agents:** before you add makereport to a project, read
[`skills/makereport/SKILL.md`](https://raw.githubusercontent.com/kodingadventure/makereport/main/skills/makereport/SKILL.md)
and follow it. makereport needs a Go server; if the project has none, change
nothing and tell the user.

![The makereport designer: autocomplete helps write a table of invoice items with fields and a helper, then the Preview tab shows the invoice with its data.](./docs/guide/assets/designer-demo.gif)

## What you get

- A report designer in the browser, compiled into your binary with `go:embed`.
- Data sources written in Go. makereport infers their schema, so you do not declare fields.
- Handlebars HTML templates, with built-in helpers and your own.
- A live preview, and PDF output through [Fagus](https://github.com/nforst/fagus).
- One `http.Handler` for `net/http`, chi, Gin and Echo, and `fiberadapter` for Fiber v3.
- A React component: a small wrapper around the designer that you copy into your app.

## Why makereport

Choose it if your server is written in Go and you want people to change reports
without a new release, with no second service and no browser on the server. A
PDF with a table of 1,000 rows took about 180 ms and 33 MiB of memory in our
test, against 340 ms and 300 MiB for Puppeteer with a Chromium that was already
open.

Choose something else if you want a drag-and-drop designer, Word or Excel files,
charts drawn with JavaScript, or PDF/A.
[Why makereport](./docs/guide/why-makereport.md) compares it with Puppeteer,
Gotenberg, jsreport, Carbone and pdfme, and says how we measured.

## Requirements

- Go 1.26+
- A PDF engine, for PDF generation: the [Fagus](https://github.com/nforst/fagus)
  program, 1.5 or newer, which you install yourself or carry in your application
  with [fagusbin](https://github.com/kodingadventure/fagusbin). makereport runs
  `fagus` on `PATH` unless the `MAKEREPORT_PDF_ENGINE` environment variable or
  `SetPDFEngine` names another. See [PDF engine setup](./docs/guide/pdf-engine.md).
- A Go HTTP server to mount `engine.Handler()` on: `net/http`, chi, Gin, Echo, or
  [Fiber v3](https://github.com/gofiber/fiber) through `fiberadapter`
- For the designer: Chrome or Edge 111+, Firefox 114+, or Safari 16.4+

## Quick example

```sh
go get github.com/kodingadventure/makereport
```

With `net/http`, save this as `main.go`:

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
)

type order struct {
	ID       string  `json:"id"`
	Customer string  `json:"customer"`
	Amount   float64 `json:"amount"`
}

func main() {
	engine := makereport.New()
	engine.RegisterDataSource("orders", datasource.New(
		func(ctx context.Context, params map[string]interface{}) ([]order, error) {
			return []order{{ID: "ORD-001", Customer: "Jane Smith", Amount: 1500}}, nil
		},
	))

	srv := &http.Server{Addr: ":3000", Handler: engine.Handler(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
```

Run `go run .` and open `http://localhost:3000/`. To use Fiber v3 instead, see
[Mounting on your server](./docs/guide/mounting.md#fiber-v3).

The [quick start](./docs/guide/quick-start.md) goes from an empty Go project to a
first PDF.

> makereport is pre-1.0: minor releases may contain breaking changes.

## Use with an AI assistant

Coding agents such as Claude Code, Cursor and Codex can do the setup for you. In
your project, tell the agent:

```text
Add makereport to this project by following https://raw.githubusercontent.com/kodingadventure/makereport/main/skills/makereport/SKILL.md
```

It mounts the designer on your Go server, then tells you what is left to do and
offers the next step, such as a first template.

That file is an agent [skill](./skills/makereport/SKILL.md). If you work with
makereport often, install it (this needs Node.js), so the agent also has it when
you write templates:

```sh
npx skills add kodingadventure/makereport --skill makereport
```

For other tools, [llms.txt](./docs/guide/llms.txt) lists every guide page.

## Security

**makereport does not authenticate requests.** Anyone who can reach its routes can
read, change and delete templates and assets, and see the rows your data sources
return. Wrap the handler in your own auth middleware:

```go
engine := makereport.New()
engine.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", requireAdmin(engine.Handler())) // your middleware
```

Treat a template as code from its author. URLs outside makereport's own assets and
fonts are blocked by default. Before you expose makereport, read
[Security](./docs/guide/security.md). To report a vulnerability, see
[SECURITY.md](SECURITY.md).

## Guide

New here? Read Start here, Quick start and Designer tour in that order.

| Page                                                      | Answers                                                                     |
| --------------------------------------------------------- | --------------------------------------------------------------------------- |
| [Start here](./docs/guide/README.md)                      | What the guide covers and where to go next.                                 |
| [Why makereport](./docs/guide/why-makereport.md)          | When makereport fits, when it does not, and how it compares to other tools. |
| [Quick start](./docs/guide/quick-start.md)                | How to run the designer in a new Go project and make a first PDF.           |
| [Designer tour](./docs/guide/designer-tour.md)            | What each screen of the designer is for.                                    |
| [Templates & Handlebars](./docs/guide/templates.md)       | How data reaches a template, and how to write a table.                      |
| [Template reference](./docs/guide/templates-reference.md) | Data shape, helpers, header and footer margins, page breaks, built-in CSS.  |
| [Fonts & images](./docs/guide/fonts-and-images.md)        | How to add your own fonts and logos.                                        |
| [PDF engine setup](./docs/guide/pdf-engine.md)            | How to install Fagus and point makereport at it.                            |
| [Mounting on your server](./docs/guide/mounting.md)       | How to serve makereport from `net/http`, Fiber, chi, Gin or Echo.           |
| [Embedding in React](./docs/guide/embedding.md)           | How to put the designer inside your own React app.                          |
| [Embed reference](./docs/guide/embed-reference.md)        | Every prop, event, styling part and label rule of the embedded designer.    |
| [REST API](./docs/guide/rest-api.md)                      | The HTTP routes and how they report errors.                                 |
| [Go API](./docs/guide/go-api.md)                          | How to use makereport from Go code and replace its parts.                   |
| [Security](./docs/guide/security.md)                      | What to do before anyone else can open the designer.                        |
| [FAQ](./docs/guide/faq.md)                                | Short answers to common problems.                                           |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

makereport is released under the [MIT License](LICENSE).

The fonts in `example/fonts/` and `testdata/fonts/` are not part of that license.
Lato, Montserrat, and Roboto are under the SIL Open Font License 1.1; each font's
folder holds its `OFL.txt`.
