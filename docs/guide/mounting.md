# Mounting on your server

`engine.Handler()` returns an `http.Handler` that serves the API at `<base>/api/*`
and the designer UI everywhere else under `<base>`. The root package needs no web
framework; `fiberadapter` carries the Fiber dependency, so `net/http` users do
not pull Fiber into their build.

`Handler()` reads the full request path, so mount it at the base path and do
not wrap it in `http.StripPrefix`. Call `SetBasePath` and `SetMaxBodySize`
before `Handler()`.

## net/http

```go
engine := makereport.New()
engine.SetBasePath("/designer")

mux := http.NewServeMux()
mux.Handle("/designer/", engine.Handler())

srv := &http.Server{Addr: ":3000", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
log.Fatal(srv.ListenAndServe())
```

Set `ReadHeaderTimeout`, but do not set a short `WriteTimeout`: a PDF render
can take a while. With the pattern `/designer/`, the host mux answers
`GET /designer` with a 307 redirect to `/designer/`.

## Fiber v3

```go
engine := makereport.New()
engine.SetBasePath("/designer")

app := fiber.New()
fiberadapter.RegisterRoutes(app, engine) // github.com/kodingadventure/makereport/fiberadapter
log.Fatal(app.Listen(":3000"))
```

Register any auth middleware on `app` before calling
`fiberadapter.RegisterRoutes`.

After `go mod tidy`, your `go.sum` lists the hashes of Fiber v3 and its
dependencies even when you do not import `fiberadapter`, because it lives in the same module.

## chi, Gin, Echo

Any router that can mount an `http.Handler` works. These snippets are checked
with `httptest` (chi v5.5.0, Gin v1.12.0, Echo v4.16.3 and v5.4.4):

```go
h := engine.Handler() // with engine.SetBasePath("/designer")

// chi
r := chi.NewRouter()
r.Mount("/designer", h)

// Gin
r := gin.New()
r.Any("/designer/*any", gin.WrapH(h))

// Echo (the same call works with github.com/labstack/echo/v4)
e := echo.New()
e.Any("/designer", echo.WrapHandler(h)) // without it, only /designer/ works
e.Any("/designer/*", echo.WrapHandler(h))
```

Inside a route group, for example to put the designer behind the group's login, give
`SetBasePath` the full path as the browser sees it, and `Mount` the path within the group:

```go
engine.SetBasePath("/admin/designer")

r.Route("/admin", func(r chi.Router) {
	r.Use(requireAdmin) // your middleware
	r.Mount("/designer", engine.Handler())
})
```

## As middleware in front of another handler

`Handler()` matches the full request path, so you can put it in front of
another handler and send everything else on. `GET /makereport` and `GET /makereport/`
(with `engine.SetBasePath("/makereport")`) are both answered directly, without a
redirect. This is the pattern for the Wails asset server, which takes one
`http.Handler`:

```go
// withDesigner sends the makereport base path to designer and everything else to next.
func withDesigner(designer, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/makereport" || strings.HasPrefix(r.URL.Path, "/makereport/") {
			designer.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

engine := makereport.New()
engine.SetBasePath("/makereport")
handler := withDesigner(engine.Handler(), appHandler) // pass handler to the asset server
```

## Request body limit

The core rejects request bodies above 4 MiB with `413` and the JSON body
`{"error":"request body too large","code":"request-too-large"}`. Change the limit with
`engine.SetMaxBodySize(n)` (bytes). On Fiber, raise `fiber.Config.BodyLimit` as
well: Fiber enforces its own limit first and answers a plain-text
`Request Entity Too Large`.

## Mounting under a non-root path

By default `Handler()` serves the API at `/api/*` and the designer on every other
path. If your app serves its own routes on the same server, call `SetBasePath` first
to put both under a prefix, so the designer does not take your routes:

```go
engine := makereport.New()
engine.SetBasePath("/designer") // must be called before Handler

mux := http.NewServeMux()
mux.Handle("/designer/", engine.Handler())  // API at /designer/api/*, SPA at /designer/*
mux.HandleFunc("/", myHomeHandler)      // your own routes
mux.HandleFunc("/invoices", myInvoices)
```

With Fiber, `fiberadapter.RegisterRoutes(app, engine)` does the same on a
`*fiber.App`.

The base path is chosen at runtime: the embedded designer picks it up when it is
served, so you do not rebuild the frontend for a different mount path.

## Routing rules

- `/api` routes match exactly: no trailing slash, lower-case only.
- Unknown `/api/...` paths answer `404` with
  `{"error":"route not found","code":"route-not-found"}`, for any method; a
  known path with the wrong method answers `405`.
- Path parameters are decoded.
- On `net/http`, `r.Context()` is cancelled when the client disconnects, so a PDF
  render stops with it. Through `fiberadapter` it is not, so the render runs to
  its end.
- The upload endpoint reads `id` from the form body only.
