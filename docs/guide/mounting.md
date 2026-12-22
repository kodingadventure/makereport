# Mounting on your server

This page answers one question: how do you serve goweasy from the Go server you already run?

`gw.Handler()` returns an `http.Handler` that serves the API at `<base>/api/*`
and the designer UI everywhere else under `<base>`. The root package depends on
`net/http` only; `fiberadapter` carries the Fiber dependency, so `net/http`
users do not pull Fiber into their build.

`Handler()` reads the full request path, so mount it at the base path and do
not wrap it in `http.StripPrefix`. Call `SetBasePath` and `SetMaxBodySize`
before `Handler()`.

## net/http

```go
gw := goweasy.New()
gw.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", gw.Handler())

srv := &http.Server{Addr: ":3000", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
log.Fatal(srv.ListenAndServe())
```

Set `ReadHeaderTimeout`, but do not set a short `WriteTimeout`: a PDF render
can take a while. With the pattern `/designer/`, the host mux answers
`GET /designer` with a 307 redirect to `/designer/`.

## Fiber v3

```go
gw := goweasy.New()
gw.SetBasePath("/designer")

app := fiber.New()
fiberadapter.RegisterRoutes(app, gw)
```

Register any auth middleware on `app` before calling
`fiberadapter.RegisterRoutes`.

## chi, Gin, Echo

Any router that can mount an `http.Handler` works. These snippets are checked
with `httptest` (chi v5.5.0, Gin v1.12.0, Echo v4.16.3 and v5.4.4):

```go
h := gw.Handler() // with gw.SetBasePath("/designer")

// chi
r := chi.NewRouter()
r.Mount("/designer", h)

// Gin
r := gin.New()
r.Any("/designer/*any", gin.WrapH(h))

// Echo (the same call works with github.com/labstack/echo/v4)
e := echo.New()
e.Any("/designer/*", echo.WrapHandler(h))
```

## As middleware in front of another handler

`Handler()` matches the full request path, so you can put it in front of
another handler and send everything else on. `GET /goweasy` and `GET /goweasy/`
(with `gw.SetBasePath("/goweasy")`) are both answered directly, without a
redirect. This is the pattern for the Wails asset server, which takes one
`http.Handler`:

```go
// withGoweasy sends the goweasy base path to designer and everything else to next.
func withGoweasy(designer, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/goweasy" || strings.HasPrefix(r.URL.Path, "/goweasy/") {
			designer.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

gw := goweasy.New()
gw.SetBasePath("/goweasy")
handler := withGoweasy(gw.Handler(), appHandler) // pass handler to the asset server
```

## Request body limit

The core rejects request bodies above 4 MiB with `413` and the JSON body
`{"error":"request body too large","code":"request-too-large"}`. Change the limit with
`gw.SetMaxBodySize(n)` (bytes). On Fiber, raise `fiber.Config.BodyLimit` as
well: Fiber enforces its own limit first and answers a plain-text
`Request Entity Too Large`.

## Mounting under a non-root path

By default `Handler()` serves the API at `/api/*` and the designer SPA
as a catch-all on everything else — fine when GoWeasy owns the whole
server. If your app also serves its own routes on the same server (e.g.
GoWeasy embedded as an admin/reporting section alongside a main
application), call `SetBasePath` first to scope both under a prefix instead
of the root, so the SPA catch-all doesn't swallow your own routes:

```go
gw := goweasy.New()
gw.SetBasePath("/designer") // must be called before Handler

mux := http.NewServeMux()
mux.Handle("/designer/", gw.Handler())  // API at /designer/api/*, SPA at /designer/*
mux.HandleFunc("/", myHomeHandler)      // untouched — not intercepted by the SPA
mux.HandleFunc("/invoices", myInvoices) // untouched
```

With Fiber, `fiberadapter.RegisterRoutes(app, gw)` does the same on a
`*fiber.App`.

This is a runtime choice, not a build-time one — the embedded frontend
(`frontend/build`) is always built with a root asset base and shared
by every consumer of this library, so a published `goweasy` binary isn't
tied to any one app's mount path. `serveUI` (`embed.go`)
serves the single embedded `widget.js` (the Custom Element bundle),
prefixed with a `window.__GOWEASY_BASE_PATH__="{basePath}";` assignment at
serve time, plus a Go-generated HTML shell for the full-page fallback case.
The frontend's API client (`frontend/src/api/client.ts`) reads that same
global to derive its request prefix. No env var, no separate frontend build
per mount path.

## Routing rules

- `/api` routes match exactly: no trailing slash, lower-case only.
- Unknown `/api/...` paths answer `404` with
  `{"error":"route not found","code":"route-not-found"}`, for any method; a
  known path with the wrong method answers `405`.
- Path parameters are decoded.
- `r.Context()` is cancelled when the client disconnects, so a PDF render stops
  with it.
- The upload endpoint reads `id` from the form body only.
