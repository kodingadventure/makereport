# REST API
<!-- {% raw %} -->

`Handler()` serves these routes under `/api` and the designer on every other path.
With a [base path](./mounting.md#mounting-under-a-non-root-path) such as
`/designer`, they are under `/designer/api`:

| Method | Path                                    | Purpose                                            |
| ------ | ---------------------------------------- | --------------------------------------------------- |
| POST   | `/api/templates`                         | Create a stored template                            |
| GET    | `/api/templates`                         | List templates (paginated: `skip`, `limit`)         |
| GET    | `/api/templates/:id`                     | Get a template                                      |
| GET    | `/api/templates/by-slug/:slug`           | Get a template by its slug                          |
| PUT    | `/api/templates/:id`                     | Update a template                                   |
| DELETE | `/api/templates/:id`                     | Delete a template                                   |
| GET    | `/api/data-sources`                      | List registered data source names                   |
| POST   | `/api/data-sources/:type/test-fetch`     | Fetch sample rows + infer schema (field picker/autocomplete source) |
| POST   | `/api/assets`                            | Upload an image asset (multipart, fields `id` and `file`) |
| GET    | `/api/assets`                            | List all assets (paginated: `skip`, `limit`)        |
| GET    | `/api/assets/:id/content`                | Serve asset file content                            |
| DELETE | `/api/assets/:id`                        | Delete an asset                                     |
| GET    | `/api/fonts`                             | List registered font families (for CSS autocomplete) |
| POST   | `/api/fonts/rescan`                      | Re-scan the configured font directory               |
| GET    | `/api/images`                            | Same list as `GET /api/assets`, uploads included (paginated) |
| POST   | `/api/images/rescan`                     | Re-scan the configured image directory              |
| POST   | `/api/render/preview`                    | Render `{config, data \| dataSource}` → `{html}`     |
| POST   | `/api/render/pdf`                        | Render → PDF bytes (`application/pdf` download)      |
| POST   | `/api/render/preview-by-slug/:slug`      | Render a stored template; optional body `{data, staticParams}` → `{html}` |
| POST   | `/api/render/pdf-by-slug/:slug`          | Same, → PDF bytes                                    |
| POST   | `/api/render/validate-expression`        | Parse-check a standalone Handlebars expression        |

You can render without storing a template first: send `config` and `data` (or a
`dataSource` reference) in the request body. Go code can skip HTTP and call
`Engine.RenderHTML` or `Engine.RenderPDF`.

The by-slug endpoints render a stored template. Anyone who can call them can
supply their own `data` or `staticParams` in the body. If an official
document (invoice, receipt) must only contain what the stored template's data
source returns, call `SetAllowSlugClientData(false)`: such
requests then get `403`, and an empty body renders from the template's stored
`staticParams`. This protects the by-slug routes only: `/api/render/pdf` and the
template routes accept any content, so do not let the same callers reach those.
Put authentication in front of all of them either way.

## Requests and responses

Every JSON answer, errors included, carries `Cache-Control: no-store`.

A successful request answers `200`, except these: creating a template and
uploading an asset answer `201`, and deleting a template or an asset and the two
rescan routes answer `204` with no body.

The paginated lists take `skip` (default `0`; a negative value becomes `0`) and
`limit` (default `50`; a value below `1` becomes `50` and a value above `100`
becomes `100`). They answer `{"data": [...], "skip": 0, "limit": 50}` with the
values used. `data` is `[]` when there is nothing to list, or `null` if your own
storage returns a nil slice.

`GET /api/data-sources` answers `{"data": [...], "params": {...}}`. `params`
maps the name of each data source that declares its parameters to a list of
`{"name": "...", "type": "text"}` objects, where `type` is `text`, `number` or
`boolean`. Data sources without declared parameters are left out, and `params`
is `{}` when none declares any. It only tells the designer which parameters to
show: the server does not check or fill parameters against it. See
[Data sources from a function](./go-api.md#data-sources-from-a-function).

### Test a data source

`POST /api/data-sources/:type/test-fetch` needs a JSON body. `params` goes to
`Fetch`:

```json
{ "params": { "limit": 5 } }
```

The answer has the rows and the fields that makereport found in them:

```json
{
  "success": true,
  "sampleData": [{ "amount": 1500, "id": "ORD-001" }],
  "schemaTree": [
    {
      "path": "rows",
      "type": "array",
      "children": [
        { "path": "rows.[0].amount", "type": "number" },
        { "path": "rows.[0].id", "type": "string" }
      ]
    }
  ]
}
```

### Create a template

`name` is required; the other fields are optional.

```json
{
  "name": "Monthly orders",
  "slug": "monthly-orders",
  "dataSource": { "type": "orders", "staticParams": {} },
  "config": {
    "rawHTML": "<h1>Orders</h1>{{#each rows}}<p>{{customer}}</p>{{/each}}",
    "layout": { "page": { "size": "A4", "orientation": "portrait", "margin": "20mm" } }
  }
}
```

The answer is `201` with the stored template:

```json
{
  "id": "11b060cb-04a5-44a8-9576-c422398ba61e",
  "name": "Monthly orders",
  "description": "",
  "slug": "monthly-orders",
  "dataSource": { "type": "orders", "staticParams": {} },
  "config": {
    "rawHTML": "<h1>Orders</h1>{{#each rows}}<p>{{customer}}</p>{{/each}}",
    "layout": { "page": { "size": "A4", "orientation": "portrait", "margin": "20mm" } }
  },
  "createdAt": "2026-12-22T20:03:08.844243+07:00",
  "updatedAt": "2026-12-22T20:03:08.844243+07:00"
}
```

### Update a template

`PUT /api/templates/:id` changes what you send and keeps what you omit:

- `description` and `slug`: an empty string clears the value.
- `name`: an empty string keeps the stored name.
- `dataSource` and `config`: each replaces the stored object as a whole, so send
  `staticParams` again when you send `dataSource`. The same goes for
  `config.sampleParams`, the designer's
  [sample parameters](./designer-tour.md#sample-parameters): send it again with
  `config`. No render reads it.

The answer is the updated template.

### Render a preview

Send `config` with either inline `data`, or `dataSource` with its `type` and
`staticParams`:

```json
{
  "config": {
    "rawHTML": "<p>{{customer.name}} {{customer.nmae}}</p><img src=\"https://cdn.example.com/logo.png\">"
  },
  "data": { "customer": { "name": "Jane Smith" } }
}
```

The answer holds the whole HTML document (shortened here) and the two
[preview warnings](./designer-tour.md#preview). `unresolvedFields` and
`blockedUrls` are left out when empty.

```json
{
  "html": "<!DOCTYPE html><html>...</html>",
  "unresolvedFields": ["customer.nmae"],
  "blockedUrls": ["https://cdn.example.com/logo.png"]
}
```

### Upload an image

The form needs both the asset `id` and the `file`:

```sh
curl -F id=company-logo -F file=@logo.png \
  http://localhost:3000/designer/api/assets
```

```json
{ "id": "company-logo", "name": "logo.png", "mimeType": "image/png", "size": 70, "width": 1, "height": 1 }
```

makereport detects the type from the content. PNG, JPEG, GIF, WebP and BMP files
work. An SVG file is refused with `file-type-unsupported`: put it in the
[image folder](./fonts-and-images.md#images-from-a-folder) instead. Font files and
binary files of an unknown type are accepted too, but they are of no use here.

### Validate an expression

Send `{"expression": "{{formatNumber amount decimals=2}}"}`. The answer is
`200` whether the expression parses or not: `{"valid": true}`, or
`{"valid": false, "error": "..."}`. Only a body that is not valid JSON, one whose
`expression` is not a string, or one over the
[size limit](./mounting.md#request-body-limit) gets an error status.

## Errors

Failures are answered with the matching HTTP status and a JSON body
`{"error": "<message>", "code": "<code>", "params": {...}}`. The exception is a known
path with the wrong method, which gets a plain-text `405`. `error` is a message,
in English unless it is your own `PublicError`; `code` is a stable identifier the designer translates (see
[Labels](./embed-reference.md#labels));
`params` holds the values that go into the text and is left out when empty. The message depends on where the error came from:

- Errors makereport raises itself are sent as-is: invalid input (`Invalid request
  body`, which the by-slug routes spell `invalid request body`; `slug is
  required`; an unknown data source or slug), and template
  errors from Handlebars parsing or rendering, so the designer can show a typo
  to the template author. An error that one of your own helpers panics with is a
  template error too, and its text is sent. For any other panic, such as a
  runtime error, a general message is sent and the details are logged.
- An `AssetStorage` error that wraps `ErrInvalidAssetID` or `ErrAssetIDExists` is
  sent with all the text around it.
- A PDF engine that cannot render answers `503` with the message
  `PDF engine unavailable: <reason>` and a `pdf-engine-*` code. The engine path
  and its output are logged, never sent.
- Every other error (your `Storage`, `AssetStorage`, `FontStorage`,
  `DataSource`, the PDF generator, file I/O) can carry file paths or database
  details, so the caller only gets `internal error` (5xx) or the HTTP status
  text such as `Bad Request` (4xx). The original error is logged with
  `log/slog`; route it with `engine.SetLogger(slog.New(...))`.

Exceptions: a rescan without a configured folder answers
`500` with `internal error`; the log has the reason. A `Fetch` result of the wrong
shape sends its message without a `code`.

Codes makereport raises itself (the list only grows; a code is never renamed):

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
| `pdf-engine-not-found` | 503 | |
| `pdf-engine-not-executable` | 503 | |
| `pdf-engine-unrecognized` | 503 | |
| `pdf-engine-too-old` | 503 | `version`, `minimum` |
| `pdf-engine-failed` | 503 | |
| `internal-error` | 5xx | |
| `request-failed` | 4xx | `status` |

The two `data-source-*-failed` codes come from `test-fetch` only. When `Fetch`
fails in a render route, the answer is `400`: a `PublicError` sends its message
with no code, and any other error gives `request-failed` with `Bad Request`.

Outside `test-fetch`, an error you wrap with `makereport.PublicError` carries no
`code`, so the designer shows its message as-is. `test-fetch` still sends its
own code, with your message in `detail`. `request-failed` is also shown as the server's own `error`
text (for example `Bad Request`).

To let a message from your own code reach the designer, wrap it with
`makereport.PublicError`:

```go
func (s *CRM) Fetch(ctx context.Context, params map[string]interface{}) (interface{}, error) {
    row, err := s.find(ctx, params["customer"])
    if errors.Is(err, errNotFound) {
        return nil, makereport.PublicError(fmt.Errorf("customer %v not found", params["customer"]))
    }
    return row, err // anything else stays hidden and is logged
}
```

The message sent is the text of the `PublicError` itself; an error that wraps
it does not add its own text. `test-fetch` prefixes it with `Connection failed:`
or `Fetch failed:`; without `PublicError` it answers just `Connection failed`
or `Fetch failed`.

<!-- {% endraw %} -->
