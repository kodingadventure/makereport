# net/http core with a Fiber adapter

The makereport core is built on `net/http`. `engine.Handler()` returns an `http.Handler`, and the Fiber support moved to a sub-package, `github.com/kodingadventure/makereport/fiberadapter`, in the same Go module. `engine.RegisterRoutes(app)` is gone from the root package; Fiber users call `fiberadapter.RegisterRoutes(app, engine)`.

The root package used Fiber types in 111 places, so every consumer of the library carried Fiber, even those who serve with `net/http`, chi, Gin or Echo. Fiber-only support limited adoption, and a public API is hard to change after the first release. The change had to land before v0.2.0.

`Handler()` reads the full request path and matches `<base>/api/*` and the designer UI itself. Hosts mount it at the base path and must not wrap it in `http.StripPrefix`. The request body limit lives in the core: 4 MiB by default, changed with `SetMaxBodySize`, answered with `413` and a JSON error. `net/http` has no limit of its own, and the upload and render routes must not accept huge bodies. On Fiber, raising the limit also needs `fiber.Config.BodyLimit`.

## Considered Options

- **An `http.Handler` adapter on top of a Fiber core**: rejected. Users of `net/http` would still carry Fiber in their `go.mod`.
- **`app.Use` on the Fiber side**: rejected. It would swallow `POST` requests that belong to the host app.
- **A separate Go module for the adapter**: rejected. It needs its own `fiberadapter/vX` tags, and a `go list -deps` guard in the tests already proves the root package does not import Fiber.

## Consequences

`RegisterRoutes` is removed from the root package, so existing Fiber users change one line. Routing differs from Fiber's defaults: no trailing slash and no upper-case paths under `/api`, path parameters arrive decoded, and a render stops when the client disconnects. Fiber stays in the root `go.mod` because the adapter lives in the same module; the Go module graph pruning keeps it out of the build of `net/http` users. The test guard keeps the root package free of Fiber imports.
