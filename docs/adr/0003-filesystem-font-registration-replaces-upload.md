# Fonts are registered by scanning a configured directory, not by HTTP upload

makereport is a library, not a service (`CLAUDE.md`) — yet the only way to get a Font into `FontStorage` was `POST /api/fonts` / `POST /api/fonts/detect`, which requires the browser-based designer UI to be the thing doing the registering. A host app that ships its own fonts as part of a Docker image or repo checkout had no way to do that without scripting HTTP calls against a live server. Manual testing of #06 also showed the upload UI itself was confusing (users unsure what to upload for a multi-file Google Fonts family).

We decided `LocalAssetStorage` gains `SetFontDirectory(dir string)` + `RescanFonts(ctx) error`: the host app points it at a directory once in Go code, and `RescanFonts` walks the directory, reuses the upload flow's `ParseFontMetadata`/`groupByFamily`/`assignSlots` to detect families and slot faces, and registers each face as an `Asset` (via `AssetStorage.Create`, same path the old `storeFontFace` used) and each family as a `Font`. `RescanFonts` is also reachable via `POST /api/fonts/rescan` for the Fonts panel's Refresh button, but the directory itself is only ever set in Go — never accepted as a request parameter, to avoid a directory-traversal vector.

Every `RescanFonts` call clears and rebuilds all Font/Asset records the previous scan created, then re-registers everything currently in the directory — the folder is the sole source of truth, so an in-memory record with no matching file on disk should not linger.

This is now the *only* way Fonts get registered: `POST /api/fonts`, `POST /api/fonts/detect`, `DELETE /api/fonts/:id`, and the `RegisterFontRequest`/`DetectedFont` types are removed. `GET /api/fonts` stays — still needed for CSS `font-family` autocomplete and the Fonts panel's read-only list.

## Considered Options

- **A separate `FilesystemFontStorage` type** instead of methods on `LocalAssetStorage` — rejected because the scan still needs to call `AssetStorage.Create` for each face, and `LocalAssetStorage` already conflates Asset+Font persistence; a separate type would just add cross-object wiring with no benefit.
- **Live `fsnotify` watching** instead of startup scan + manual rescan — rejected to avoid a new dependency and cross-platform file-event edge cases. Startup scan plus an explicit rescan trigger covers the realistic workflow (host restarts, or someone clicks Refresh after dropping in new files).
- **Incremental/additive-only rescan** (never remove stale entries) — rejected because it leaves `Font`/`Asset` records pointing at deleted files, which fail at `ResolveURL` time instead of simply not existing.

## Consequences

A host app that wants true multi-tenant self-serve font upload from a browser (e.g. a SaaS letting each customer supply their own branding font at runtime, with no filesystem access to the server) has no built-in path anymore — it would need to implement its own `FontStorage`, or write files into the configured directory itself. Concurrent renders during a `RescanFonts` call may see a brief window where Font/Asset records are being replaced — an accepted small race, not worth locking out renders for.
