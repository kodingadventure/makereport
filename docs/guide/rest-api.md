# REST API

This page answers one question: which HTTP routes does `Handler()` serve, and how do they report errors?

Mounted under `/api` by `Handler()` (`api.go`), alongside the
embedded designer UI as a SPA fallback on all other paths (or under a prefix —
see [Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path)):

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

## Errors

Failures are answered with the matching HTTP status and a JSON body
`{"error": "<message>", "code": "<code>", "params": {...}}`. `error` is always an
English message; `code` is a stable identifier the designer translates (see
[Translating the designer](./embedding.md#translating-the-designer));
`params` holds the values that go into the text and is left out when empty. The message depends on where the error came from:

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
