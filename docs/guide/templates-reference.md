# Template reference
<!-- {% raw %} -->

## How a template renders

A report template (`ReportConfig`) is HTML with Handlebars (`{{ }}`) tags. The
[raymond](https://github.com/aymerick/raymond) engine runs it against the data.

A raw template is four strings on `ReportConfig`:

| Field           | JSON key        | Purpose                                   |
| ---------------- | ---------------- | ------------------------------------------ |
| `RawHTML`         | `rawHTML`         | The document body: Handlebars and HTML     |
| `RawCSS`           | `rawCSS`           | Extra CSS, appended after the built-in CSS. Plain CSS: Handlebars tags in it are not filled in |
| `RawHeaderHTML`    | `rawHeaderHTML`    | Optional repeating header (per printed page) |
| `RawFooterHTML`    | `rawFooterHTML`    | Optional repeating footer (per printed page) |

`ReportConfig` also has `SampleParams` (`config.sampleParams`): example data
source parameters for the designer. It is not part of the template text, and no
render reads it.

At render time:

1. Each of header/body/footer is parsed and executed independently as a
   raymond template, with the built-in helper set (plus anything registered
   via `RegisterHelpers`) bound to it.
2. The three fragments are concatenated: header wrapped in
   `<div class="header">`, then footer wrapped in `<div class="footer">`, then
   the body. The footer comes before the body because a page footer only shows
   from the page where it first appears in the document: after a long body, it
   would show on the last page only.
3. The CSS is the built-in CSS (`@page` rules, base styles, document font,
   header/footer positioning, pagination) followed by `RawCSS`, so `RawCSS`
   only needs to add report-specific styling on top.
4. Everything is wrapped into one `<!DOCTYPE html>` document.

The preview and the PDF are both made from this document; see
[Data flow](#data-flow) for how the two differ.

## Data flow

1. **Connect a data source.** In the browser you select a data source such as
   `orders`, which calls `POST /api/data-sources/{type}/test-fetch`. Go fetches
   sample rows from the data source, makereport infers a schema tree from them,
   and the returned `schemaTree` fills the Available Fields panel and the
   Handlebars autocomplete.
2. **Author the template.** In the browser's CodeMirror editor, typing a
   Handlebars tag in `RawHTML` suggests fields, block snippets and helpers from
   `schemaTree`; see [Designer editor support](#designer-editor-support).
3. **Preview.** Opening the Preview tab calls `POST /api/render/preview` with
   the config and data source. Go fetches the rows from the data source,
   executes header, body and footer, builds the CSS and wraps the document; the
   browser renders the returned HTML string in a sandboxed iframe.
4. **Generate PDF.** Clicking Download PDF calls `POST /api/render/pdf` with the
   config and data source, and Go fetches the rows and renders the document as
   in step 3. Go inlines the allowed images, stylesheets and fonts as `data:`
   URIs and runs the PDF engine (Fagus), and the browser saves the
   `application/pdf` response as a `.pdf` file named after the report
   (`report.pdf` when it has no name).

Key points:

- **You do not declare fields.** The field list and the report both come from the
  same `DataSource`. makereport walks the `Fetch` result and derives types (`string`/`number`/`boolean`/`object`/`array`,
  or `null` for a value that is null) automatically. For a list it reads the first
  row only, so fields that this row lacks are not offered. Array-shaped `Fetch` results are wrapped in a synthetic
  `rows` node (`rows.[0].id`, `rows.[0].customer.name`, ...) matching how
  templates actually see the data (`{{#each rows}}`); object-shaped results
  produce a flat schema rooted at the template's top level, with no `rows`
  wrapping.
- **The designer calls `Fetch` with the template's parameters and the sample
  parameters.** Reading the fields in the editor sends `limit: 5`, then the
  data source's `staticParams`, then `sampleParams`; a later value wins. The
  Preview and Download PDF in the designer send the same without `limit`. The
  by-slug routes and renders from Go do not use `sampleParams`. The new report
  form has no box for sample parameters and sends only `limit: 5`, so a data
  source that needs a parameter (for example `invoiceId`) should still return
  sample data when the parameter is empty. See
  [Sample parameters](./designer-tour.md#sample-parameters).
- **Preview and PDF use the same render, but their asset URLs differ.** For a
  PDF, `{{asset}}` and the registered fonts are `file://` paths, which makereport
  inlines before Fagus runs. In the preview (and in `RenderHTML`) they are
  `data:` URIs, or `<base URL>/api/assets/{id}/content` for an uploaded image
  when [`SetBaseURL`](./go-api.md#base-url) is set. The preview response also
  adds a `Content-Security-Policy` tag to the document.
- **In a PDF render, a helper cannot read a `file://` path from `{{asset}}`.**
  A helper that takes `(asset "id")` as its argument gets a random stand-in,
  which makereport swaps for the path after the template has run. This keeps
  the server's folders out of the PDF. Write the result into the page as it is.
- **The preview does not place the header and footer.** It is not
  split into pages, so it shows the header and then the footer above the body.
- **The frontend never renders Handlebars.** Only Go does.

## Data shape

`DataSource.Fetch` returns `(interface{}, error)`. The shape of the value decides
how the template sees the data:

- Return `[]map[string]interface{}` for row-like data (orders, employees,
  invoice lines, ...). It's exposed to the template as `rows`, so iterate
  with `{{#each rows}}`.
- Return `map[string]interface{}` for a single conceptual object (a company
  profile, an invoice header, settings, ...). It's exposed at the template
  root, so you use its fields by name without `{{#each}}` (e.g.
  `{{companyName}}`).
- Any other shape (`nil`, a scalar, a slice of non-maps, ...) is rejected
  with an error.
- With [`datasource.New`](./go-api.md#data-sources-from-a-function) you return
  structs, and makereport converts them to these shapes.
- A field that a row lacks falls back to the field of the same name outside the
  list; see [A table](./templates.md#a-table).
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

## Built-in helpers

raymond helpers have fixed arity, so multi-value math composes through
subexpressions (`{{concat (concat firstName " ") lastName}}`), and aggregate
helpers take the array positionally and the target field via a hash arg
(`{{sum items field="amount"}}`).

| Category   | Helpers                                              |
| ---------- | ----------------------------------------------------- |
| String     | `uppercase`, `lowercase`, `trim`, `concat`, `substr`, `split` |
| Number     | `add`, `subtract`, `multiply`, `divide`, `round`, `formatNumber value decimals=2` (options below) |
| Date       | `formatDate value "DD/MM/YYYY"`, `parseDate`         |
| Aggregate  | `sum items field="amount"`, `avg`, `min`, `max`, `count` |
| Comparison | `eq`, `gt`, `gte`, `lt`, `lte`, usable inline or in `{{#if (eq a b)}}`; see [Show or hide content](./templates.md#show-or-hide-content) |

`formatNumber` takes three options: `decimals` (default `0`),
`thousandSeparator` (default `true`; `thousandSeparator=false` prints `1234567.50`
instead of `1,234,567.50`) and `locale` (`"id"`, for example, swaps the
separators: `1.234.567,50`).

`round value` rounds to a whole number. `split value ","` gives a list to loop over:
`{{#each (split tags ",")}}{{this}}{{/each}}`. `substr value 0 3` takes three
characters from the start.

`formatDate` takes a pattern made of `YYYY`, `YY`, `MMMM` (March), `MMM` (Mar), `MM`,
`DD`, `dddd` (Thursday), `ddd` (Thu), `HH` (24 hours), `hh` (12 hours), `mm`, `ss`, `A`
(PM) and `a` (pm). There is no `D` or `M` without a leading zero. An `a` or `A` in
ordinary text is replaced too, so write words such as `at` outside the helper. The
value must look like `2026-03-05`, `2026-03-05T14:07:09`, an RFC 3339 time,
`05/03/2026` (day first) or `12/31/2026`. Any other value is printed unchanged.

### Page tokens

| Token | What it does |
| --- | --- |
| `{{#page}}` | Prints the current page number. No closing tag. |
| `{{#totalPages}}` | Prints the number of pages. No closing tag. |
| `{{#continuationNotice}}…{{/continuationNotice}}` | In the header or footer, shows its content from page 2 onward, on its own line below the rest of the header or footer. In the body and in the preview it is always shown. |

Page numbers are filled in by the PDF engine, so only the PDF has them right. The designer's preview is one long page, so it shows 1 of 1.

Register your own helpers, or override these, with
`Engine.RegisterHelpers(map[string]interface{}{...})`. You cannot replace `asset`, the page
tokens `{{#page}}` and `{{#totalPages}}`, or, in headers and footers,
`continuationNotice`.

## Designer editor support

`RawHTML`/`RawCSS` are edited in a CodeMirror-based editor with
Handlebars-aware autocomplete built on the schema tree from `test-fetch`:

- Typing `{{` offers schema fields (with nested object/array drill-down),
  block snippets, helpers and your registered assets. Picking an
  asset inserts a ready-to-render `<img src="{{asset "id"}}">` in one step
  (or the bare `{{asset "id"}}` expression if you're already inside an HTML
  attribute value).
- After `{{asset `, only your images are offered. Picking one inserts its ID in
  quotes and closes the tag.
- Suggestions narrow as you type, by the text after the last dot
  (`{{customer.na` matches on `na`). While the word can still become `asset`,
  every image stays listed.
- `this.` stands for the current scope. Inside an `{{#each}}` block,
  `{{this.` offers the fields of the row; outside one, the top-level fields.
- Selecting `each`/`if`/`unless`/`with` expands into a full block with a tab
  stop for its argument and body. `each` then offers the lists of your data
  for the argument.
- In a tag that already has its `}}`, a suggestion replaces the word at the
  cursor and adds no second block or `}}`.
- Selecting a helper (e.g. `uppercase`) expands into a full mustache with a
  tab stop per argument (`{{uppercase str}}`), and immediately reopens the
  completion dropdown on that first argument so you can pick a schema field
  instead of typing the path by hand.
- Since fields and assets share the same bare-`{{` dropdown, a field and an
  asset with the same name (e.g. a `logo` field and a `logo` asset) both
  show up, under the section headers **Fields**, **Assets**, **Helpers**, **Blocks**
  and **Keywords**, in that order.

## Header/footer margin

By default, `RawHeaderHTML`/`RawFooterHTML` content aligns with the page's
content edges: the same left/right position as the body. Fagus renders them into the page's `@top-left`/`@bottom-left` margin
boxes. These are already inset by the page margin, so their width matches the
body's.

Set `LayoutConfig.HeaderMargin` / `LayoutConfig.FooterMargin` (CSS
margin-shorthand strings, e.g. `"0 0"` or `"10mm 20mm"`) to override this.
**Left and right are absolute distances from the physical page edge**, not
extra spacing added on top of the default alignment. **Top and bottom are space
inside the page margin**, whose height is fixed: `0` is flush against the top
edge (header) or bottom edge (footer) of the paper.

| `HeaderMargin`/`FooterMargin` | Effect |
| ------------------------------ | ------------------------------------------- |
| unset (empty string)           | Aligns with the body content edge (default) |
| `"0 15mm"` when `Page.Margin` is `"20mm 15mm"` | Same position as the default |
| `"0 0"`                        | Flush against the page edge, e.g. for an edge-to-edge banner |
| `"8mm 15mm 0 15mm"` (header)   | 8mm below the top edge of the paper, aligned with the body |
| left/right greater than the page margin | Pushes further in than the default |

The default position is flush against the top and bottom edges of the paper,
and many printers cannot print the outermost few millimetres. Add top padding
to a header, or bottom padding to a footer, to keep it clear of that area.

```go
config := &makereport.ReportConfig{
	RawHeaderHTML: `<div class="banner">{{title}}</div>`,
	Layout: makereport.LayoutConfig{
		Page:         &makereport.PageSettings{Size: "A4", Margin: "20mm"},
		HeaderMargin: "0 0", // banner bleeds edge-to-edge, ignoring the page margin
	},
}
```

Top and bottom values are padding inside the margin box, so they take room
away from the header or footer content.

**The page margin sets the height of the header and footer.** The margin box is
exactly as high as the top or bottom value of `Page.Margin`, and it does not grow
with its content. If a header needs more room, for example for a large logo,
increase the top value of `Page.Margin`; for a footer, the bottom value. Header
content is anchored to the top of that box and
footer content to the bottom. Content taller than the margin runs into the
body: a header grows down and a footer grows up. No line is lost, but it
overlaps the body text.

## Content outside the page

The PDF cuts off whatever reaches outside the page's printable area. An element
with `width: 100%` and a left margin is wider than the page by that margin, so
its right edge is lost: use `width: calc(100% - <margin>)` instead.

## Page break controls

There is no page-break setting. Put one of these CSS classes on an element:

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

**Keep each table row from splitting across a page boundary:**

```handlebars
<table>
  <tbody>
    {{#each rows}}
      <tr class="avoid-break">
        <td>{{id}}</td>
        <td>{{customer}}</td>
      </tr>
    {{/each}}
  </tbody>
</table>
```

The built-in styles already do this for table rows, so you need the class when
they are off, or on any other element. To apply it to the first item only, use
`class="{{#if @first}}avoid-break{{/if}}"`.

**Keep a total with the rows above it.** Make the total the last row of the table
and forbid a break before it, so it never stands alone on a new page:

```handlebars
<tr style="page-break-before: avoid">
  <td>Total</td>
  <td>{{formatNumber (sum rows field="amount") decimals=2}}</td>
</tr>
```

An empty element with a margin after a full page can add a blank page. Put optional
text and its element inside the same `{{#if}}`.

See the "Continuation Notice Demo" template
(`example/showcase/seeds_basics.go`) for `page-break-before` and `avoid-break` applied to a real
multi-page invoice-lines render.

## Built-in styles

makereport adds its own CSS to every rendered document (see
[ADR 0020](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0020-built-in-styles-opt-out.md)). It styles these
elements and classes: `table`, `th`, `td`, `.row`, `.column`, `.section`,
`.section-label`, `.field` (with `.field-label`, `.field-value` and
`.field.stacked`), `.empty-state`, `hr`, `p` and `span`. A table therefore gets borders and
bold, centred headers without any CSS from you.

`.header` and `.footer` are the running elements of the page header and
footer: makereport places them in the page margin boxes. Do not use them as
ordinary class names in the body.

To style everything yourself, set `layout.disableBuiltInStyles` to `true`
(`LayoutConfig.DisableBuiltInStyles` in Go), or turn off the "Built-in styles"
switch in the designer's page settings. That drops the groups listed above.
These stay: the `@page` rules, base and document font CSS, registered font
faces, the `.header`, `.footer`, `.page-header-next` and `.page-footer-next`
running elements (the last two hold a continuation notice, wrapped in
`.continuation-notice-*`), the `.page-number` element, and the `.page-break`,
`.page-break-before` and `.avoid-break` helpers.

<!-- {% endraw %} -->
