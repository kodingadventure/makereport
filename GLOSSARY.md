# makereport

Embeddable Go report designer + rendering library. Templates are Handlebars HTML/CSS ("raw mode") rendered to preview HTML and PDF (via Fagus).

## Language

**Asset**:
A user-uploaded or filesystem-discovered binary file (an image, typically) that a report template can reference directly at render time via an Asset Reference.
_Avoid_: File, attachment, upload, blob.

**AssetStorage**:
The pluggable interface a host application implements to persist, list, and resolve Assets — mirrors `Storage` and `DataSource`. The host app owns the actual bytes; makereport never assumes a specific backend (disk, S3, GCS, ...). A Font Face's underlying file is an Asset too (`Get`/`ResolveURL`), but it is excluded from `List` — it's addressed by ID from a Font record, never browsed or referenced directly, and must not appear in the Assets panel or `{{` autocomplete alongside real Assets. See [ADR 0004](./docs/adr/0004-asset-list-excludes-font-faces.md).
_Avoid_: File storage, blob store, asset repository.

**forPDF**:
The render-time flag distinguishing a PDF pass (Fagus runs as a local subprocess, no HTTP context) from a browser preview pass (rendered in a sandboxed iframe). `AssetStorage` resolution branches on this flag to produce a `file://` path, an HTTP(S) URL, or a `data:` URI.

**Asset Reference**:
The stable identifier embedded in template content that resolves to an actual `src`/`url()` at render time, instead of a path baked in once. In raw-mode HTML this is a Handlebars helper call, e.g. `{{asset "logo-id"}}`.

**Font**:
A custom typeface record grouping up to four Font Faces (regular/bold/italic/bold-italic) under one CSS family name. A Font is built from Assets — it is not itself an Asset.
_Avoid_: Custom font, typeface, font family (as a distinct term from Font).

**Font Face**:
One weight/style variant of a Font (e.g. "bold, normal"), pointing at a single Asset (the font file for that variant). A Font may have as few as one Face (regular only) — missing faces fall back to synthetic bold/italic.

**Font Directory**:
The filesystem path a host app configures (`LocalAssetStorage.SetFontDirectory`) that makereport scans to discover font files and register them as Fonts. This is the built-in way to add Fonts; a host can also call `FontStorage.CreateFont` in Go. There is no HTTP upload path. See [ADR 0003](./docs/adr/0003-filesystem-font-registration-replaces-upload.md).
_Avoid_: Font upload, font registration endpoint.

**Fetch Policy**:
The per-render rule set deciding which URLs a render may load: `data:` and the exact URLs makereport emitted in that render are always allowed, `http`/`https` only to an Allowed Host, everything else blocked. Enforced in the PDF pass by makereport itself before Fagus runs, and in the preview by a CSP. See [ADR 0006](./docs/adr/0006-url-fetch-policy.md) and [ADR 0018](./docs/adr/0018-fetch-policy-enforced-in-go.md).
_Avoid_: URL whitelist, sandbox rules.

**Engine**:
The main type of the library (`makereport.Engine`), created with `makereport.New()`; it holds the storage, data sources and settings, and serves the designer.
_Avoid_: PDF Engine (that is the `fagus` program), instance.

**PDF Engine**:
The `fagus` program a host points makereport at to produce PDFs, given as one command name or path. See [ADR 0021](./docs/adr/0021-fagus-is-the-built-in-pdf-engine.md).
_Avoid_: PDF renderer, Fagus path, Engine.

**Bundled PDF Engine**:
The `fagus` program an application carries through the `fagusbin` module. See [ADR 0023](./docs/adr/0023-fagus-bundle-is-a-separate-module.md).
_Avoid_: Embedded engine (the engine does not run inside the application), built-in engine.

**Allowed Host**:
One entry registered with `Engine.SetAllowedHosts` — `host`, `host:port`, or `*.domain` (subdomains only, not the apex) — that a template may fetch remote images, stylesheets and fonts from. Matched on the parsed hostname, case-insensitively.
_Avoid_: Whitelisted domain, trusted origin.

**Public Error**:
An error whose message the REST API may send to the browser as-is: makereport's own input and template errors, and any host error wrapped with `makereport.PublicError`. All other errors are logged (`Engine.SetLogger`) and answered with a generic message. See [ADR 0007](./docs/adr/0007-public-error-messages.md).
_Avoid_: Safe error, user-facing error.

**Label key**:
The stable `<area>.<name>` identifier (for example `header.back`) of one UI text in the designer's label dictionary, with `{name}` placeholders for variables. Hosts translate by supplying a dictionary keyed by Label keys (`locale` + `labels`); keys are only ever added. Server error texts use the keys `error.<code>`. See [ADR 0017](./docs/adr/0017-ui-language-labels-and-error-codes.md).
_Avoid_: Translation key, string id, message id.

**Error code**:
The stable kebab-case identifier (for example `slug-in-use`) the REST API sends in the `code` field of an error body, with `params` for the values in the text. The designer translates it through the Label key `error.<code>`; the server never translates. A Public Error a host wraps with `makereport.PublicError` carries no Error code. See [ADR 0017](./docs/adr/0017-ui-language-labels-and-error-codes.md).
_Avoid_: Error id, error key, status code (that is the HTTP status).

**Styling seam**:
A named part of the embedded designer (`root`, `header`, `editorArea`, `sidePanelLeft`, `sidePanelRight`, `tabs`, `codeEditor`, `previewPanel`) that a host can style through the `styles` / `classNames` props. The list is additive: seams are added, never renamed or removed, and the internal DOM behind them is not part of the contract. See [ADR 0016](./docs/adr/0016-named-styling-seams.md).
_Avoid_: Slot, data-part, selector hook.

**Built-in styles**:
The CSS makereport adds to every rendered document for tables, `.row`, `.column`, `.section`, `.field`, `.empty-state`, `hr`, `p` and `span`. On by default; a template can turn it off. The page rules, running header/footer elements, page numbers and page-break helpers are not part of it and always stay. See [ADR 0020](./docs/adr/0020-built-in-styles-opt-out.md).
_Avoid_: Default theme, base CSS (that is the always-on reset), reset.

**Sample Parameters**:
Example data source parameters kept with a Template for use in the designer only, apart from the data source's `staticParams`. See [ADR 0024](./docs/adr/0024-sample-parameters-are-designer-only.md).
_Avoid_: Test parameters, default parameters, static params.

**Template Slug**:
An optional, human-chosen, stable string identifier on a `Template` (distinct from its generated `ID`) that a consumer app hardcodes in source to always resolve the same template regardless of environment or reseeding. Empty string is a valid, non-unique value (multiple templates may have no slug); a non-empty slug must be unique across all templates in a given `Storage`. The API checks uniqueness before writing; a `Storage` with a unique slug index closes the race by answering `ErrSlugInUse`. See [ADR 0019](./docs/adr/0019-storage-error-contract.md).
_Avoid_: Template key, template code, template identifier (as a distinct term from slug).
