# Security
<!-- {% raw %} -->

This page answers one question: what should you do before other people can open the designer?

**makereport does not authenticate requests.** Without protection, anyone who can reach its routes can read, change and delete templates, upload and delete assets, run every registered data source and see the rows it returns, and start PDF renders. Put your login in front of it first, then check the sections below.

## Put your login in front of it

Wrap the handler in your own auth middleware. This protects both the API and the designer page.

```go
engine := makereport.New()
engine.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", requireAdmin(engine.Handler())) // your middleware
```

With Fiber, register the middleware before `fiberadapter.RegisterRoutes`:

```go
app := fiber.New()
app.Use("/designer", requireAdmin) // your middleware; runs before the routes below

engine := makereport.New()
engine.SetBasePath("/designer")
fiberadapter.RegisterRoutes(app, engine)
```

To send a token from the browser, see [Forwarding your app's auth to the widget](./embedding.md#forwarding-your-apps-auth-to-the-widget).

## Templates and data

**Treat a template as code from its author.** Give template access only to people you trust with the data your data sources return. A template can show any field of those rows, and the render endpoints accept an inline template, so anyone who can call them can do the same.

**Limit what data sources return.** `test-fetch` and the render endpoints pass caller-supplied params to `Fetch`. Check them in your `DataSource`, and don't rely on the designer UI to restrict them.

## Outside URLs are blocked

By default a template may only load `data:` URIs and makereport's own assets and fonts. Any other URL is blocked in both the PDF and the preview. The preview shows a warning listing the blocked URLs:

![The Preview tab with two yellow warnings, one for a misspelled field and one for a blocked image URL, above a rendered invoice with a broken logo.](./assets/preview-warnings.png)

Keep it that way unless you need them.

### Remote images and fonts

To allow remote hosts, call `SetAllowedHosts` before rendering:

```go
engine := makereport.New()
if err := engine.SetAllowedHosts("cdn.example.com"); err != nil {
	log.Fatalf("invalid allowed hosts: %v", err)
}
```

This lets a template reference images from data, for example `<img src="{{item.photoUrl}}">`, when the host of `photoUrl` is on the list.

Entry forms:

- `host`, such as `cdn.example.com`
- `host:port`, such as `cdn.example.com:8443`
- `*.domain`, which matches subdomains of `domain` (not `domain` itself)

Be careful with a wildcard on a domain that many customers share. `*.amazonaws.com`, for example, allows a bucket that anyone has created, not only yours. Name your own host instead.

An empty list (or no call) blocks all remote hosts. A malformed entry makes `SetAllowedHosts` return an error.

Notes:

- Google Fonts needs two hosts: `fonts.googleapis.com` and `fonts.gstatic.com`.
- Redirects are not followed. Register the host of the final URL.
- Security: allow only hosts you control or trust. Do not allow a host that has an open redirect, or one where users can supply the URL.
- A custom `PDFGenerator` that does not implement `PolicyAwarePDFGenerator` must apply its own fetch filtering.
- In a PDF, makereport itself fetches each allowed URL and embeds it as a `data:` URI; Fagus gets no base directory and cannot ask makereport for a file or a URL. Defaults: 10 seconds and 10 MiB per source, 50 MiB per render, and `@import` chains up to 5 levels deep. A source over a limit is skipped and the PDF is still produced. Change the limits with `engine.SetPDFFetchLimits(makereport.PDFFetchLimits{...})`; a zero field keeps its default.
- Only fonts whose family the template uses are embedded in the PDF.
- A PDF uses the `src` of an image, not `srcset`: makereport renames the `srcset` attribute of `<img>` and `<source>` in the PDF document. An image with `srcset` and no `src` does not print.
- See [ADR 0018](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0018-fetch-policy-enforced-in-go.md) and [ADR 0021](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0021-fagus-is-the-built-in-pdf-engine.md).

## Official documents

Anyone who can call the by-slug routes can send their own data. For an invoice or receipt, that is not what you want. Turn it off:

```go
engine.SetAllowSlugClientData(false)
```

Callers that send data then get `403`, and an empty request renders from the report's stored data source. See [REST API](./rest-api.md).

## Limit PDF renders

Each PDF render starts one Fagus process, which ends with the render. Fagus limits the memory of a document to 2048 MiB and sets no time limit; makereport changes neither. makereport also sets no rate limit and no timeout of its own, so add both to your middleware for `/api/render/*`. Cancelling the request context stops the Fagus process.

## RenderHTML output

Serve `RenderHTML` output with care. The preview endpoint adds a CSP and the designer shows it in a sandboxed iframe. `RenderHTML` adds neither, so scripts in a template would run on your origin if you serve its output directly.

## Error messages

Errors from your own code are hidden from API callers, who only see `internal error`. The details are logged. To show a message to the designer, wrap it with `makereport.PublicError`, and only for messages that are safe to show. See [Errors](./rest-api.md#errors).

## Keep Fagus updated

The built-in PDF generator requires Fagus 1.5 or newer (see [Requirements](https://github.com/kodingadventure/makereport/blob/main/README.md#requirements)). Fagus is a young project that releases often, so follow its [releases](https://github.com/nforst/fagus/releases). If you installed it yourself, update it on each machine. If your application [carries it](./pdf-engine.md#carry-fagus-in-your-application), also update `fagusbin` and ship your application again.

## Report a vulnerability

To report a vulnerability, follow [Security policy](https://github.com/kodingadventure/makereport/blob/main/SECURITY.md).

Next: [FAQ](./faq.md)

<!-- {% endraw %} -->
