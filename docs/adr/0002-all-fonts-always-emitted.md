# All registered fonts are always emitted as @font-face; no per-template list

Structured mode (and its per-node `ReportTree` that could be walked to find exactly which fonts a template used) was removed — makereport is raw-mode only. A template's `RawCSS`/`RawHTML` may reference any font-family name in hand-written CSS (e.g. `.commic-1 { font-family: 'Brand Sans', sans-serif; }`), and makereport has no reliable way to know which family names are actually referenced inside a free-form string.

We decided the renderer emits an `@font-face` rule for every Font registered in `AssetStorage` on every render, rather than requiring an explicit per-template active-font list. The designer's CSS editor autocompletes family names from the same registry, so anything the editor suggests is guaranteed to already be available at render time — there is no "selected in the picker but not actually wired up" failure mode.

We accepted the CSS-size cost of this because of [ADR 0001](./0001-asset-resolution-strategy.md): resolution produces a path/URL reference, not inlined bytes, so an unused `@font-face` costs a few bytes of CSS text, and both browsers and WeasyPrint load font files lazily (only when a rule actually matches rendered content).

**Consequences**: if a project accumulates hundreds of custom fonts, every render pays a CSS-generation cost proportional to total registered fonts, not fonts actually used. Revisit with an explicit per-template list or a usage scan if this becomes measurable.

> The decision still holds; the cost argument does not. The preview now carries every registered font as a `data:` URI, and the PDF pass inlines the fonts a template uses ([ADR 0018](./0018-fetch-policy-enforced-in-go.md)). [ADR 0021](./0021-fagus-is-the-built-in-pdf-engine.md) replaced WeasyPrint with Fagus.
