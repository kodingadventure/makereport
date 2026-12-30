# Hosts style the widget through named seams

Embedding hosts need to restyle parts of the designer beyond its outer container: the side panels, the editor tabs, the code editors and the preview. Mantine's `theme.components` reaches Mantine components, but not the layout nodes the widget builds around them, and not CodeMirror.

We decided that hosts style the widget's inner parts through named seams in the `styles` and `classNames` props. The seams are listed as the `MakeReportDesignerPart` union in `makereport-designer-elements.d.ts` (`root`, `header`, `editorArea`, `sidePanelLeft`, `sidePanelRight`, `tabs`, `codeEditor`, `previewPanel`), and `styles` and `classNames` are typed as `Partial<Record<MakeReportDesignerPart, …>>`. The list is additive: seams may be added, never renamed or removed. A collapsed side panel keeps a rail, so the user can reopen it: 40px wide unless the host sets `--makereport-panel-rail-width`.

## Considered Options

- **A generic `data-part` attribute on every node**: rejected. It would make the widget's internal DOM structure a public contract, so a refactor could break hosts. Named seams are typed and guarded by `embed-types --check`.

## Consequences

A new seam is a contract change in three copies: the source `.d.ts`, the example's copy and `docs/guide/embedding.md`. `theme.components` stays as the complement for Mantine components inside the widget.
