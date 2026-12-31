---
name: makereport
description: makereport, the Go library (github.com/kodingadventure/makereport) that adds a report designer and PDF output to an app. Use to install or mount it in a Go server, connect data to it, write or fix a report template, embed its designer in React, store or secure its templates, or find out why a makereport PDF or preview is wrong.
---

# makereport

makereport serves a report designer from the user's Go server and renders Handlebars HTML templates to HTML or PDF. This skill is the route; the **guide** has the API. Read the guide page a task names before you write code for it.

makereport runs only inside a Go server. If the project has none, leave its files as they are, tell the user why makereport does not fit, and let them decide whether they want a separate Go service for reports.

## Find the guide

The guide ships inside the Go module, so it matches the installed version. From the user's Go module:

```sh
go get github.com/kodingadventure/makereport   # only if go.mod does not have it yet
go list -mod=readonly -m -f '{{.Dir}}' github.com/kodingadventure/makereport
```

The pages are in `docs/guide/` under the printed folder. Where this skill and the guide disagree, follow the guide: the skill may be older or newer than the module.

| Task                                                 | Page                                          |
| ---------------------------------------------------- | --------------------------------------------- |
| First install, a complete `main.go`                  | `quick-start.md`                              |
| Mount on net/http, chi, Gin, Echo, Fiber, Wails      | `mounting.md`                                 |
| Data source, storage, render from Go                 | `go-api.md`                                   |
| Write a template: tables, totals, conditions         | `templates.md`                                |
| Helpers, header and footer, page breaks, built-in CSS | `templates-reference.md`                     |
| Fonts, logos, uploaded images                        | `fonts-and-images.md`                         |
| Install Fagus, the PDF program                       | `pdf-engine.md`                               |
| Designer inside a React app                          | `embedding.md`, then `embed-reference.md`     |
| Login, allowed hosts, render limits                  | `security.md`                                 |
| HTTP routes and error codes                          | `rest-api.md`                                 |
| Something fails                                      | `faq.md`                                      |

## Install and mount

1. Look through the project for its router, its login middleware, the queries that hold data worth printing, and a React frontend. Ask the user only what the code cannot tell you, in one message. Without other instructions, use `/designer` as the base path.
2. Mount makereport on the router the app already uses, under the base path. Call `SetBasePath` before `Handler()`, and pass the handler the full request path, without `http.StripPrefix`. Run `go mod tidy` once the code imports makereport.
3. Put the app's own login middleware in front of it. makereport has no login: whoever reaches its routes can read every registered data source. If the app has no login, tell the user so.
4. Run `fagus --version`. PDFs need Fagus 1.5 or newer; the preview works without it. If it is missing, show the user the install steps for their system from `pdf-engine.md` and let them choose between installing it and carrying it with `fagusbin`.
5. Start the app and request the designer page: `200` for a logged-in user, and the app's usual refusal without a login. Stop the app again.
6. Close with a short report: the designer's address, and what is still missing of login, Fagus and storage. Saved templates are lost on restart until `SetStorage` gets a storage of their own. Then offer the next steps that fit this project, and let the user pick: connect a data source, write a first template, keep templates in the app's database, embed the designer in the React frontend, install Fagus.

Done when the app builds, both requests in step 5 answered as described, and the user has the report and the choice of next steps.

## Connect data

Wrap the app's existing query or service with `datasource.New` and register it with `RegisterDataSource`. `json` tags name the fields that templates see.

- A slice reaches the template as `rows`; a single struct reaches it at the top level. An invoice is one struct that holds its lines.
- Declare the parameters with `datasource.WithParams` (`makereport.DataSourceParam{Name: "invoiceId", Type: makereport.ParamText}`), so the editor shows a row for each one. The designer's editor sends the values entered under `Sample parameters`, but its new report form has none, so return sample data when a parameter such as `invoiceId` is empty. Code of the app that prints a real document must refuse an empty ID, or it prints the sample.
- Parameters come from the caller. Check them, and check that this user may see those rows.
- Return every field, `null` if need be, without `omitempty`. A field that a row lacks prints the field of the same name from the object around the list.

Done when the function returns data both with real parameters and with none.

## Write a template

Take the field names from the data source, and the helper names from `templates-reference.md`. **A misspelled field or helper prints nothing and raises no error**, so test that the rendered HTML contains the expected values.

- There is no `and` or `or` helper: nest `{{#if}}` blocks, or compute a boolean field in Go.
- There is no currency helper: write the currency as text next to `formatNumber`, and pass `decimals=2`, because it rounds to a whole number by default.
- Page numbers are `{{#page}}` and `{{#totalPages}}`, without a closing tag, in the header or footer template. Both sit right at the edge of the paper: give the header top padding and the footer bottom padding.
- The class names `header` and `footer` are reserved for the page header and footer.
- Tables already have borders and bold headers from the built-in styles, but hardly any cell padding.
- To print a saved report by slug, send the data source's parameters as `staticParams`; other keys are ignored.
- Handlebars tags in the CSS field are not filled in. Put data-dependent styles on elements in the HTML.
- Scripts do not run in the PDF. Draw charts as SVG.
- Images and fonts from other websites are blocked until `SetAllowedHosts` names their host.

Hand the template over in the way the user works: text to paste into the designer's `HTML Template` and `Header & Footer` tabs, a template stored at startup ("Start with a template" in `go-api.md`), or a call to the REST API. A `ReportConfig` that only Go code uses does not show up in the designer.

Done when `RenderHTML` with data from the data source's `Fetch` contains every expected value, and, if Fagus is installed, you have looked at every page of a short and a several-page PDF from `RenderPDF`: no cramped cells, no total alone on a page, no blank page at the end.

## Embed the designer in React

Let the sync command write the wrapper files, and put your own code in a component around `MakeReportDesigner`: the command overwrites its files on each run.

```sh
go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out <frontend source>/embed
```

- Load `<base path>/widget.js` once with a `<script>` tag in the HTML shell, using the same base path as in Go. A frontend dev server needs a proxy for that path to the Go server.
- Give the designer an explicit height.
- A session cookie works as it is. For an `Authorization` header, pass `getAuthHeaders`.

Done when the frontend type-checks and the designer's route shows the report list.

## Upgrade makereport

Read the versions in between in `CHANGELOG.md` at the root of the module folder, above all "Breaking changes" and "Migration". Then run the sync command again if the app embeds the designer, and update this skill with `npx skills update makereport`.
