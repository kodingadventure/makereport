# Asset resolution: file:// for PDF, HTTP for preview, data: URI as fallback

makereport renders the same raw HTML/CSS for two different consumers: a browser preview (sandboxed `srcDoc` iframe) and a WeasyPrint subprocess that reads a temp HTML file written to `os.TempDir()`. Neither can resolve a relative asset path against a shared origin, and `PDFGenerator.Generate()` takes only raw HTML bytes — no base URL.

We decided `AssetStorage` resolves an Asset reference through a `forPDF bool` flag: a local `file://` path for the PDF pass (the built-in generator runs as a subprocess on the same machine as the built-in disk-backed storage, so this is free — no network, no encoding), and an HTTP(S) URL for the browser preview pass (the iframe fetches it directly). A `data:` URI is available as a fallback for `AssetStorage` implementations with no reachable file path or HTTP endpoint (e.g. remote object storage with no local mount, or no HTTP server mounted at all).

We rejected always inlining `data:` URIs — it works everywhere but bloats HTML substantially when the same image repeats across many table rows or when embedding larger font files, with no reuse across renders.

**Consequences**: custom `AssetStorage` implementations (e.g. S3-backed) must handle both `forPDF` branches themselves — the built-in default only covers local-disk storage colocated with the WeasyPrint subprocess.

> Refined by [ADR 0006](./0006-url-fetch-policy.md): `file://` is only fetched for URLs the same render emitted.

> Since [ADR 0018](./0018-fetch-policy-enforced-in-go.md) the PDF pass inlines the files as `data:` URIs before the engine runs, and [ADR 0021](./0021-fagus-is-the-built-in-pdf-engine.md) replaced WeasyPrint with Fagus. The `forPDF` flag still stands. In the preview, `data:` is now the default, and HTTP is used only for uploaded files when a base URL is set.
