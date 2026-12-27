# Public package at the module root

The project was called goweasy when this was written; see [ADR 0022](./0022-rename-to-makereport.md).

The public API lived in `pkg/goweasy`, so consumers imported `github.com/kodingadventure/goweasy/pkg/goweasy`. We moved it to the module root: the import path is now `github.com/kodingadventure/goweasy`, and the data source helpers are `github.com/kodingadventure/goweasy/datasource`. The `pkg/` folder is gone.

An import path cannot change after the first release without breaking every consumer, so this had to happen before the module was published. The root path is also what users expect from a library named after its module.

The built designer bundle moved with it. `go:embed` can only read files below the package folder, so `widget.js` now lives in `frontend/build/` and the root package embeds `frontend/build`. The file stays committed: `go get` must work without Node. `frontend/dist/` was not used for it, because that is the output of the dev harness (`vite.config.ts`) and is ignored by git.

## Considered Options

- **Keep `pkg/goweasy`**: rejected. It would freeze a long import path into every consumer at release.
- **Keep the bundle in `pkg/goweasy/frontend` and move only the Go files**: rejected. The embed directive must sit in the package that owns the files, and a build output folder inside the Go package is easy to break with an ignore rule.
- **Build the bundle on `go generate`**: rejected. Consumers of `go get` would need Node to build the module.

## Consequences

The module root holds about 30 Go files next to the config files, which makes the top level noisier. The repository tracks `frontend/build/widget.js` as a build artifact, so a frontend change is not complete until the bundle is rebuilt with `moon run frontend:build-widget` and committed. `moon run root:clean` no longer removes the bundle, because `go build` fails without it.
