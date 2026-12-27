# AssetStorage.List excludes Font Face assets

Manual testing found font files showing up in the Assets panel, and — after the filesystem font scan (ADR 0003) landed — also as insertable `<img>` entries in the HTML editor's `{{` autocomplete. Both symptoms trace to one cause: `RescanFonts` stores each font face as a plain `Asset` (via the same `Create`-adjacent path `AssetStorage` uses for images, so `ResolveURL`/`@font-face` CSS generation can address it by ID), and `LocalAssetStorage.List` returned every `Asset` it held with no distinction between "a human uploaded/browses this" and "a Font's internal face file."

We decided `List` filters out any Asset ID recorded in `scannedFontFaceAssetIDs` — the same bookkeeping `RescanFonts` already keeps to know what to clear & rebuild on the next scan (ADR 0003). `Get` and `ResolveURL` are untouched: `resolveFontFaces` (`makereport.go`) reaches font faces by ID directly, never through `List`, so `@font-face` CSS generation and PDF/preview rendering are unaffected.

This is now part of the `AssetStorage` interface contract (documented on `List` in `assets.go`): any custom `AssetStorage` implementation must exclude Font Face assets from `List`, the same way `LocalAssetStorage` does.

## Considered Options

- **MIME-type filtering** (`image/*` vs `font/*`) — rejected. Font files frequently sniff as `application/octet-stream` (`isAcceptedMimeType` already special-cases this), which is indistinguishable from other binary uploads; type-prefix filtering would misclassify or require adding a discriminator field to `Asset` anyway.
- **A separate `FontFileStorage`/duplicate storage path** — rejected for the same reason ADR 0003 rejected a separate `FilesystemFontStorage` type: the face file still needs to go through `AssetStorage.Create`/`ResolveURL` for path-based resolution and `@font-face` URL generation, so splitting storage would just add cross-object wiring with no benefit.
- **ID-based exclusion via existing scan bookkeeping** (chosen) — no schema change, reuses tracking `RescanFonts` already maintains, and is exact (no MIME ambiguity).

## Consequences

`AssetStorage.List` is no longer "every Asset this storage holds" — it's "every Asset a template author should see or reference by hand." A custom `AssetStorage` that registers its own Font Faces (bypassing `LocalAssetStorage`) must apply the same exclusion itself, or its font files will leak into the Assets panel and HTML autocomplete exactly as this bug did.
