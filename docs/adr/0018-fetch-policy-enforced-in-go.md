# Go enforces the Fetch Policy; every PDF Engine runs one pipeline

> Engine superseded by [ADR 0021](./0021-fagus-is-the-built-in-pdf-engine.md): Fagus replaces WeasyPrint. Go is still the only fetcher. Fagus now runs without a base directory and without permission to ask for resources, `srcset` on `<img>` and `<source>` is renamed so that `src` is used, and there are no temporary files.

Hosts such as desktop apps need to run WeasyPrint without Python (the standalone `weasyprint` command, including the Windows executable). The WeasyPrint CLI cannot take a custom `url_fetcher`, so the embedded Python guard from [ADR 0006](./0006-url-fetch-policy.md) could only serve Python engines.

We decided that Go is the only fetcher. Before WeasyPrint runs, Go scans the HTML and CSS (recursing into the stylesheets it fetches) for addresses, fetches the ones `FetchPolicy.Allows` permits (per-resource timeout and size limits, a per-render budget, no redirects), and replaces each with a `data:` URI. WeasyPrint then runs with `--allowed-protocols data`, so any address the scanner missed is blocked, not leaked. Python engines (`<python> -m weasyprint`) and the `weasyprint` command go through this same pipeline; `render.py` and the Python mirror of `Allows` are gone. The rules of ADR 0006 (what may be loaded) are unchanged; only who enforces them changed.

Only the `@font-face` sources whose family some `font-family`/`font` declaration in the document uses are inlined: inlining all fonts of a typical Font Directory made renders about 2.8× slower. Unused faces keep their URL, which WeasyPrint then refuses.

## Considered Options

- **Keep `render.py` for Python, add a second path for the command**: rejected — two enforcement points to keep identical.
- **`--allowed-protocols file`**: rejected — it opens every local file again (`<link rel="attachment" href="file:///etc/…">`).

## Consequences

The scanner is best-effort; a reference it does not recognize simply does not appear in the PDF. `srcset` is not inlined (WeasyPrint uses `src`). The PDF is written to a temporary file, not stdout, to avoid text-mode stdout on Windows.
