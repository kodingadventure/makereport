# Start here

This guide answers one question: how do you put the goweasy report designer into your own Go server and get a PDF out of it?

goweasy is a Go library. You mount it on your server as an `http.Handler`, and it serves a report designer in the browser. You register data sources (Go functions that return rows), people design templates in Handlebars HTML, and goweasy renders them to HTML or to PDF with WeasyPrint.

It is for you if you write Go and want reports, invoices or receipts inside an app you already run. You do not need to know goweasy, Handlebars or WeasyPrint first.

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
| [Fonts & images](./fonts-and-images.md)             | How to add your own fonts and logos.                                   |
| [PDF engine setup](./pdf-engine.md)                 | How to install WeasyPrint and point goweasy at it.                     |
| [Security](./security.md)                           | What to do before anyone else can open the designer.                   |
| [Embed reference](./embed-reference.md)             | Every prop, event, styling part and label rule of the embedded designer. |
| [FAQ](./faq.md)                                     | Short answers to common problems.                                      |

## Found a problem?

Report it as described in [Contributing](../../CONTRIBUTING.md). For a security issue, follow [Security policy](../../SECURITY.md) instead of opening a public issue.

Next: [Quick start](./quick-start.md)
