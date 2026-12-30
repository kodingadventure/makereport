# Generic adapter for connecting Store methods to DataSource

`example/showcase/datasources.go` (formerly `demo/datasources/*.go`) showed the cost of the current `DataSource` contract: every data source needed its own struct type, a `TestConnection` method that only ever returned `nil`, and hand-written `json.Marshal`/`Unmarshal` glue (`toMap`, `toSliceOfMaps`, `companyToMap`, `companyDetailToMap`) to turn a `Store` method's struct result into the `map[string]interface{}` / `[]map[string]interface{}` shape `DataSource.Fetch` requires. None of that boilerplate carries any decision specific to the app — it's the same shape every time a developer wires a Go function into makereport. The goal is to make makereport do that repetitive work so a host app's data-source code shrinks to "here is the function that fetches the data."

We added `datasource`, a new subpackage (not the root `makereport` package) exposing one generic constructor:

```go
func New[T any](
    fetchFn func(ctx context.Context, params map[string]interface{}) (T, error),
    opts ...Option,
) makereport.DataSource
```

`T` is inferred from `fetchFn` and can be a single struct (rendered as one object) or a slice (rendered as rows) — the adapter tells them apart at runtime via a JSON round-trip (`json.Marshal` then type-switch the decoded value), which is the same mechanism the earlier hand-written `toMap`/`toSliceOfMaps` already used by hand. This means a developer can pass a `Store` method through almost unchanged: `store.ListInvoices` wrapped in a closure that drops the `total` return value, or `store.GetCompany` passed directly where its signature already fits.

`TestConnection` defaults to a no-op — every existing `DataSource` in this repo (the example app, test mocks) already implements it as `return nil`, since a `Store`-backed source's connection is established at wiring time, not at test-fetch time. An optional `WithTestConnection(func(ctx context.Context) error) Option` lets a source that genuinely needs a pre-flight check (e.g. one backed by an external HTTP API) opt in without falling back to a fully manual `DataSource` implementation.

The adapter deliberately does **not** know anything about request parameters. `params map[string]interface{}` is passed straight through to `fetchFn`, unexamined. Earlier drafts of this design considered a `NewDetailDataSource` variant that would extract a conventional `"id"` param and apply a canned "fall back to the first row when id is absent" behavior for designer field-discovery/preview (the exact pattern duplicated in `InvoiceDetailDataSource` and `CompanyDetailDataSource`). That was rejected: which params a source needs, and what a source does when they're absent, is domain logic that belongs entirely to the consumer app. Baking a param convention into the library would make the architecture rigid for the one case (`id`-keyed lookups) while doing nothing for every other shape of data source.

`makereport.DataSource` itself is unchanged — `datasource.New` is just another way to produce a value that satisfies it. Existing manual implementations keep working; nothing is deprecated.

## Considered Options

- **Reflection-based `Adapt(fn any)`** that accepts arbitrary function signatures via `reflect` — rejected. Type errors would surface at runtime instead of compile time, the implementation inside makereport would be substantially more complex, and the ergonomic gain over explicit generics is small once `T` is inferred anyway.
- **Adapter helpers in the root `makereport` package** — rejected. It keeps the root package (`Engine`, the `Storage`/`DataSource`/`PDFGenerator` interfaces, HTTP routes) focused on the core types, and makes the generic constructor opt-in behind its own import rather than always part of the base API surface.
- **Built-in `"id"` param convention with automatic list-fallback for detail sources** — rejected. It would hard-code one param-shape assumption into the library and contradicts the goal of leaving param handling entirely to the consumer app; every source's fallback-for-preview behavior (if it wants one at all) stays a decision made in its own `fetchFn`.
- **Reflection-based struct→map conversion (bypassing `encoding/json`)** — rejected. `encoding/json` already correctly handles `json` tags, `omitempty`, embedded-struct field promotion, and custom `MarshalJSON`; reimplementing that via `reflect` would be strictly more code for a performance gain that doesn't matter at report-generation scale.

## Consequences

The example app's data sources (`example/showcase/datasources.go`, formerly `demo/datasources/*.go` and `playground/datasources.go`) and the root `example_test.go` examples are refactored to use `datasource.New`, replacing per-source structs and no-op `TestConnection` methods with small named functions that call it. The example app also gains an HTTP-backed example (`https://dummyjson.com/products`) demonstrating `WithTestConnection`, kept manual/demo-only rather than wired into the automated `go test` suite, so the test suite stays independent of network access. (That source now reads an embedded JSON file; `example_test.go` shows `WithTestConnection`.) Any future `DataSource` that needs behavior the adapter doesn't cover (a real `TestConnection` beyond a single func, or a `Fetch` that isn't a plain function) still implements `makereport.DataSource` directly — the interface remains the actual extension point.
