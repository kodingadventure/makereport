# Start here

This guide shows how to put the goweasy report designer into your own Go server and get a PDF out of it.

goweasy is a Go library. You mount it on your server as an `http.Handler`, and it serves a report designer in the browser. You register data sources (Go functions that return rows), people design templates in Handlebars HTML, and goweasy renders them to HTML or to PDF with [Fagus](https://github.com/nforst/fagus).

It is for you if you write Go and want reports, invoices or receipts inside an app you already run. You do not need to know goweasy, Handlebars or Fagus first.

goweasy is pre-1.0: minor releases may contain breaking changes. Pin the version you use.

## Read these first (about 15 minutes)

| Page                                 | Answers                                                               |
| ------------------------------------ | --------------------------------------------------------------------- |
| Start here (this page)               | What this guide covers and where to go next.                          |
| [Quick start](./quick-start.md)      | How to run the designer on your machine and make a first PDF.         |
| [Designer tour](./designer-tour.md)  | What each screen of the designer is for.                              |

## Open when you need it

| Page                                                | Answers                                                                |
| --------------------------------------------------- | ---------------------------------------------------------------------- |
| [Templates & Handlebars](./templates.md)            | How data reaches a template, and how to write a table.                 |
| [Template reference](./templates-reference.md)      | What a template can use, and how goweasy turns it into a page.         |
| [Fonts & images](./fonts-and-images.md)             | How to add your own fonts and logos.                                   |
| [PDF engine setup](./pdf-engine.md)                 | How to install Fagus and point goweasy at it.                          |
| [Mounting on your server](./mounting.md)            | How to serve goweasy from the Go server you already run.               |
| [Security](./security.md)                           | What to do before anyone else can open the designer.                   |
| [Embedding in React](./embedding.md)                | How to put the designer inside your own React app.                     |
| [Embed reference](./embed-reference.md)             | Every prop, event, styling part and label rule of the embedded designer. |
| [REST API](./rest-api.md)                           | Which HTTP routes goweasy serves, and how they report errors.          |
| [Go API](./go-api.md)                               | How to use goweasy from Go code and replace its parts.                 |
| [FAQ](./faq.md)                                     | Short answers to common problems.                                      |

## Found a problem?

Report it as described in [Contributing](https://github.com/kodingadventure/goweasy/blob/main/CONTRIBUTING.md). For a security issue, follow [Security policy](https://github.com/kodingadventure/goweasy/blob/main/SECURITY.md) instead of opening a public issue.

Next: [Quick start](./quick-start.md)
