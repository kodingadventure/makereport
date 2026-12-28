---
name: check-style
description: Reference for Go and TS coding conventions. Read before creating or modifying code.
---

## Go Conventions

- **Split by concern.** A file doing two unrelated things (e.g., models + HTTP handlers, or config + DB logic) should be split. One file = one responsibility.
- **File names.** Match the exported type or primary function. `report.go` for `type Report`, `render.go` for `func Render`. Join several words with underscores: `font_scan.go`, `local_asset_storage.go`. Tests add `_test`: `font_scan_test.go`.
- **Folder names.** Short, singular, lowercase — matches the package name. `datasource`, `internal/renderer`, `internal/handlebars`. Avoid generic names like `utils/` or `helpers/`. If something feels hard to name, the module boundary is probably wrong.
- **Package size heuristic.** If a package has 8+ files or you keep scrolling past the same file looking for different things, it's time to split.

## TypeScript Conventions

- **Split by concern.** A file handling two unrelated things (e.g., components + API calls, or types + utilities) should be split. One file = one responsibility.
- **File names.** Kebab-case. Match the primary export: `report-list.tsx` for `<ReportList>`, `use-reports.ts` for `useReports()`. Group related hooks in the same file unless they're large.
- **Folder names.** Short, lowercase, kebab-case. Reflects the routing or feature area: `components/report-builder/`, `hooks/`, `api/`. Avoid `utils/` or `helpers/` — name by what's inside, not its role.
- **Component size heuristic.** If a component is 200+ lines, extract sub-components. If a file mixes concerns (data fetching + rendering), split into a hook + component.
