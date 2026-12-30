# Templates & Handlebars
<!-- {% raw %} -->

A template is HTML with [Handlebars](https://handlebarsjs.com/) tags in it. makereport runs it against the data your data source returns and gets back an HTML page, which it shows in the preview or hands to Fagus for a PDF.

## What the template sees

The shape of what your data source returns decides how you reach it.

- A list of rows (a slice of structs or maps) shows up as `rows`. Loop over it with `{{#each rows}}`.
- A single object (one struct or map) shows up at the top level. Use its fields directly, such as `{{companyName}}`.

[`datasource.New`](./go-api.md#data-sources-from-a-function) accepts structs; a `DataSource` you write yourself returns maps. Anything else is rejected with an error. See [Data shape](./templates-reference.md#data-shape) for details, including the loop variables `{{@index}}`, `{{@first}}` and `{{@last}}`.

## A table

```handlebars
<table>
  <thead>
    <tr><th>Order</th><th>Customer</th><th>Amount</th></tr>
  </thead>
  <tbody>
    {{#each rows}}
      <tr>
        <td>{{id}}</td>
        <td>{{customer}}</td>
        <td>{{formatNumber amount decimals=2}}</td>
      </tr>
    {{/each}}
  </tbody>
</table>
```

makereport adds built-in styles, so this table has borders and bold, centred header cells without any CSS from you. The text sits close to the borders; for more room, add `th, td { padding: 1.5mm 2mm; }` to the report's CSS. To style tables yourself, turn off the `Built-in styles` switch in the designer's page settings. The same switch is `layout.disableBuiltInStyles` in the saved template. Do not use `.header` or `.footer` as ordinary class names: makereport uses them for the page header and footer, and `.row` is styled by the built-in styles. See [Built-in styles](./templates-reference.md#built-in-styles).

Inside `{{#each rows}}` a bare name is a field of the current row. Nested fields use a dot, such as `{{customer.name}}`.

If a row lacks a field, the template prints the field of the same name from the object around the list, even when you write `{{this.notes}}`. In the invoice below, an item without `notes` would print the notes of the invoice. So return the field with an empty value instead of leaving it out: `null` is fine, but `omitempty` in a Go `json` tag leaves it out. To read a field of the object around the list on purpose, put `../` before it: `{{../number}}`.

## An invoice

An invoice is usually a single object that holds a list. Say the data source returns this:

```json
{
  "number": "INV-001",
  "date": "2026-03-05",
  "customer": { "name": "Jane Smith" },
  "items": [
    { "name": "Design", "amount": 1500 },
    { "name": "Hosting", "amount": 250.5 }
  ],
  "notes": "Pay within 14 days."
}
```

The fields of the object are at the top level, and the list is looped over by its own name:

```handlebars
<h1>Invoice {{number}}</h1>
<p>Bill to: {{customer.name}}</p>
<p>Date: {{formatDate date "DD MMMM YYYY"}}</p>
<table>
  <thead>
    <tr><th>Item</th><th>Amount</th></tr>
  </thead>
  <tbody>
    {{#each items}}
      <tr>
        <td>{{name}}</td>
        <td>USD {{formatNumber amount decimals=2}}</td>
      </tr>
    {{/each}}
  </tbody>
</table>
<p>Total: USD {{formatNumber (sum items field="amount") decimals=2}}</p>
{{#if notes}}
  <p>Notes: {{notes}}</p>
{{/if}}
```

With the data above, the date prints as `05 March 2026` (month names are in English) and the total as `USD 1,750.50`. There is no currency helper: write the currency as text next to `formatNumber`. `{{#if notes}}` leaves the paragraph out when there are no notes; the next section has more on conditions.

For page numbers, put this in the footer template:

```handlebars
<div style="text-align: center; padding-bottom: 8mm">Page {{#page}} of {{#totalPages}}</div>
```

Without the padding, the footer sits right at the edge of the paper, where many printers cannot print.

## Show or hide content

A template can print different content depending on the data. Put a condition around any part of it: a paragraph, a table row, a whole section, or a CSS class. Conditions also work in the header and footer templates.

`{{#if}}` prints its content when the value is filled in, and `{{else}}` covers the other case. An empty text, `0`, `false`, an empty list and a missing field all count as not filled in. `{{#unless}}` is the opposite of `{{#if}}`.

```handlebars
{{#if notes}}
  <p>Notes: {{notes}}</p>
{{else}}
  <p>No notes.</p>
{{/if}}
```

To compare values, use `eq` (equal), `gt` (greater than), `gte` (greater than or equal), `lt` (less than) or `lte` (less than or equal) in parentheses. Chain several cases with `{{else if}}`:

```handlebars
{{#if (eq status "Completed")}}
  <p>Thank you for your payment.</p>
{{else if (eq status "Pending")}}
  <p>Please pay within 14 days.</p>
{{else}}
  <p>Status: {{status}}</p>
{{/if}}
```

`eq` compares text exactly, so `"completed"` does not match `Completed`. The other four compare numbers only.

Inside a loop, the condition is checked for each row. This gives large orders their own CSS class, and prints one row when the list is empty:

```handlebars
{{#each rows}}
  <tr class="{{#if (gt amount 2000)}}large{{/if}}">
    <td>{{customer}}</td>
    <td>{{formatNumber amount decimals=2}}</td>
  </tr>
{{else}}
  <tr><td colspan="2">No orders.</td></tr>
{{/each}}
```

There is no `and` or `or` helper. For "and", put one `{{#if}}` inside another. For anything longer, compute a true or false field in your data source, or [register your own helper](./templates-reference.md#built-in-helpers).

## Helpers

Helpers change a value before it is printed. Some common ones:

- `{{uppercase customer}}` upper-cases text.
- `{{formatNumber amount decimals=2}}` formats a number.
- `{{formatDate date "DD/MM/YYYY"}}` formats a date.
- `{{sum rows field="amount"}}` adds up one field across a list.

This is also how you compute a value: put the expression in the template. For all helpers, and how to add your own, see [Template reference](./templates-reference.md).

## Headers, footers and page breaks

Every page can carry a header and a footer. Set them on the `Header & Footer` tab; see the [Designer tour](./designer-tour.md#header--footer). For how their margins work, see [Header/footer margin](./templates-reference.md#headerfooter-margin).

To control where pages break, add one of the shipped CSS classes to an element: `page-break-before`, `page-break` or `avoid-break`. See [Page break controls](./templates-reference.md#page-break-controls).

## Print a saved report from code

Every saved report has a slug (see the [Designer tour](./designer-tour.md#new-report)). Your code can render it by slug, without knowing its internal ID. With the base path from the [Quick start](./quick-start.md), the request looks like this:

```sh
curl -X POST -o report.pdf \
  -H 'Content-Type: application/json' -d '{}' \
  http://localhost:3000/designer/api/render/pdf-by-slug/monthly-orders
```

The request body is optional JSON; an empty body or `{}` renders the report from its saved data source. To pass parameters to the data source, send them as `staticParams`, such as `{"staticParams": {"invoiceId": "INV-002"}}`; keys outside `staticParams` and `data` are ignored. By default a caller may also send its own data in the request body. The by-slug routes and the option that turns this off are described in [REST API](./rest-api.md) and [Security](./security.md#official-documents). Programs that render without HTTP can call `RenderHTML` and `RenderPDF` on the `Engine` value; see [Programmatic usage](./go-api.md#programmatic-usage).

Next: [Fonts & images](./fonts-and-images.md)

<!-- {% endraw %} -->
