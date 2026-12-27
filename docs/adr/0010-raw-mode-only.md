# Raw mode is the only template mode

makereport started as a port of a tree-based "structured" report builder, where a template was a tree of section, field and table nodes rendered by Go code, and later grew an independent "raw" editor for Handlebars HTML and CSS. The structured pipeline was never fully wired to a live UI and stood in the way of extending the raw editor. We decided raw mode is the only mode: a template is Handlebars HTML and CSS plus a typed layout (`ReportConfig`, `LayoutConfig`), and every render goes through one pipeline.

The mode concept is gone rather than defaulted: the `Mode` field, the node types and their frontend mirrors were deleted, not hardcoded to "raw". The data model stays explicitly typed; only the mode switch and the tree of nodes went away.

## Considered Options

- **Keep both modes**: rejected. The structured pipeline was dead weight that no live UI used.
- **Adopt the existing tree builder as the main designer** (about 105 files, with drag and drop, a table editor and a properties panel): planned, then cancelled when the product direction settled on raw mode.

## Consequences

Report authors write HTML and CSS; there is no drag-and-drop layout. Computed values are Handlebars expressions in the template, not a separate field type.
