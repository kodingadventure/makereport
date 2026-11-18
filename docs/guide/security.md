# Security

This page answers one question: what should you do before other people can open the designer?

goweasy does not log anyone in. Without protection, anyone who can reach its routes can read, change and delete templates, upload images, run your data sources and see their rows, and start PDF renders. Work through these steps in order.

## 1. Put your login in front of it

Wrap the handler in your own auth middleware. This protects both the API and the designer page.

```go
gw := goweasy.New()
gw.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", requireAdmin(gw.Handler())) // your middleware
```

With Fiber, register the middleware before `fiberadapter.RegisterRoutes`:

```go
app := fiber.New()
app.Use("/designer", requireAdmin) // your middleware; runs before the routes below

gw := goweasy.New()
gw.SetBasePath("/designer")
fiberadapter.RegisterRoutes(app, gw)
```

Give designer access only to people you trust with the data your data sources return. A template can show any field of those rows.

## Outside URLs are blocked

By default a template may load only `data:` URIs and goweasy's own images and fonts. Any other URL is blocked, in the preview and in the PDF. The preview tells you which ones:

![The Preview tab with two yellow warnings, one for a misspelled field and one for a blocked image URL, above a rendered invoice with a broken logo.](./assets/preview-warnings.png)

To allow a host, list it at startup:

```go
if err := gw.SetAllowedHosts("cdn.example.com", "*.amazonaws.com"); err != nil {
	log.Fatalf("invalid allowed hosts: %v", err)
}
```

An entry is `host`, `host:port` or `*.domain`. A `*.domain` entry matches subdomains, not the domain itself. Redirects are not followed, so list the host of the final URL. Allow only hosts you control or trust, and never one that has an open redirect. The full rules are in [Remote images and fonts](../../README.md#remote-images-and-fonts).

## Official documents

Anyone who can call the by-slug routes can send their own data. For an invoice or receipt, that is not what you want. Turn it off:

```go
gw.SetAllowSlugClientData(false)
```

Callers that send data then get `403`, and an empty request renders from the report's stored data source. See [REST API](../../README.md#rest-api).

## Limit PDF renders

Each PDF render starts a WeasyPrint process. goweasy sets no rate limit and no timeout of its own, so add both to your middleware for `/api/render/*`.

## Error messages

Errors from your own code are hidden from API callers, who only see `internal error`. The details are logged. To show a message to the designer, wrap it with `goweasy.PublicError`, and only for messages that are safe to show. See [Errors](../../README.md#errors).

## The full list

The complete checklist is in [Security](../../README.md#security). To report a vulnerability, follow [Security policy](../../SECURITY.md).

Next: [FAQ](./faq.md)
