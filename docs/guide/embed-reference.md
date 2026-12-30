# Embed reference
<!-- {% raw %} -->

Every prop, event, styling part and label rule of the embedded designer. For a first setup, read [Embedding the designer as a React component](./embedding.md) first.

The contract lives in `makereport-designer-elements.d.ts`, `makereport-designer-labels.ts` and `makereport-designer.tsx`. To get them into your app, see [Copy the React wrapper](./embedding.md#2-copy-the-react-wrapper-into-your-project).

## Props

`MakeReportDesignerProps` is the prop contract of the `<MakeReportDesigner/>` React wrapper:

| Prop | Type | Required | Description |
| --- | --- | --- | --- |
| `templateId` | `string \| null` | no | Opens directly in the editor for this template, skipping the list. Changing it remounts the widget's internal state, unless it is the template already open, so it's safe to drive straight off a route param. |
| `onSave` | `(template: MakeReportSavedTemplate) => void` | no | Fires after a template is created or updated. Use it to navigate back to your list or refresh it. |
| `onClose` | `() => void` | no | Fires when the user clicks the editor's Back button. When given, Back no longer opens the widget's own template list and your handler owns navigation; omit it to keep the built-in list. It does not fire for Back in the New Report form. |
| `onDownloadPdf` | `(blob: Blob, filename: string) => void` | no | Fires instead of the built-in `<a download>` when the user clicks Download PDF, with the rendered PDF and the filename the widget would have used. Use it where `<a download>` does nothing, such as a desktop webview. |
| `onDirtyChange` | `(dirty: boolean) => void` | no | Fires when the editor's unsaved state changes: `true` once its content differs from what was last loaded or saved, `false` after a save, after undoing back to that content, or when the editor closes. See [Unsaved changes](#unsaved-changes). |
| `onTemplateChange` | `(templateId: string \| null) => void` | no | Fires when the user opens a template inside the widget (from the list or the New Report form), with its ID, and with `null` when they go back to the list or start a new report. See [Keeping the open template in your URL](./embedding.md#keeping-the-open-template-in-your-url). |
| `getAuthHeaders` | `() => Record<string, string> \| undefined \| null` | no | Called before every request of the widget; what it returns is added to the request's headers. Use it to send your app's auth token. Omit if your backend already authenticates the widget's requests some other way (e.g. a same-origin session cookie). |
| `basePath` | `string` | no | Mount path of the makereport backend this designer talks to (the value passed to `SetBasePath`). Omit to use the base path `widget.js` was served from. Set per instance to point several designers on one page at different backends; changing it remounts the widget. |
| `theme` | `MantineThemeOverride` | no | Mantine theme for the widget. See [Theming the widget](./embedding.md#theming-the-widget). |
| `colorScheme` | `"light" \| "dark" \| "auto"` | no | Light/dark mode of the widget. See [Theming the widget](./embedding.md#theming-the-widget). |
| `locale` | `string` | no | UI language as a BCP 47 tag. Built-in dictionaries: `en` (default) and `id`. Any other tag formats dates for that locale and takes its text from `labels`. Can change at runtime without losing editor state. See [Translating the designer](./embedding.md#translating-the-designer). |
| `labels` | `Partial<MakeReportLabels>` | no | Overrides individual UI texts, per key. Precedence: a button's own `children` (`backButton`, `downloadPdfButton`, `newReportButton`, `saveButton`) > `labels` > the `locale` dictionary > English. See [Translating the designer](./embedding.md#translating-the-designer). |
| `title` | `string \| null \| TextProps` | no | Header title. Omit for the default "MakeReport Designer"; pass `null` or `""` to hide it; pass a string to just change the text; pass Mantine `TextProps` (e.g. `{ children, fw, c, ... }`) for full control over content and styling. |
| `icon` | `ReactNode \| null` | no | Header icon, replacing the default file-text icon. Pass `null` to hide it. See [Customizing the header](./embedding.md#customizing-the-header) for a caveat on custom icon components. |
| `newReportButton` | `false \| (ButtonProps & { onClick? })` | no | Controls the header's "New Report" button. Omit to show it with the default label; pass `false` to hide it; pass Mantine `ButtonProps` (e.g. `{ children, size, color, ... }`) for a custom label and/or full styling control. Any of `children`, `leftSection` and `onClick` you omit keeps its default. |
| `backButton` | `false \| (ButtonProps & { onClick? })` | no | Controls the editor's "Back" button. Omit to show it with the default label; pass `false` to hide it; pass Mantine `ButtonProps` (e.g. `{ children, size, ... }`) for a custom label and/or styling. An `onClick` overrides the built-in behavior, including the discard modal and `makereport:close`. |
| `downloadPdfButton` | `false \| (ButtonProps & { onClick? })` | no | Controls the editor's "Download PDF" button. Omit to show it with the default label; pass `false` to hide it; pass Mantine `ButtonProps` for a custom label and/or styling. An `onClick` overrides the built-in behavior, including `makereport:download-pdf`. |
| `saveButton` | `false \| (ButtonProps & { onClick? })` | no | Controls the editor's "Save Report" button. Omit to show it with the default label; pass `false` to hide it; pass Mantine `ButtonProps` for a custom label and/or styling. An `onClick` overrides the built-in save. |
| `defaultPanelsCollapsed` | `boolean \| { left?: boolean; right?: boolean }` | no | Starts the editor with the side panels collapsed: `true` for both, or `left` / `right` per side. Read each time the editor opens; the user can still open the panels. |
| `styles` | `Partial<Record<MakeReportDesignerPart, CSSProperties & MakeReportDesignerCssVars>>` | no | Inline styles applied to specific parts of the widget's internal layout. See [Styling parts](#styling-parts). |
| `classNames` | `Partial<Record<MakeReportDesignerPart, string>>` | no | Extra CSS classes applied to specific parts of the widget's internal layout. See [Styling parts](#styling-parts). |
| `className` | `string` | no | CSS class applied to the wrapper element. |
| `style` | `CSSProperties` | no | Inline styles applied to the wrapper element. Use it to give the designer a height. |

`onSave` receives a `MakeReportSavedTemplate`:

```ts
interface MakeReportSavedTemplate {
  id: string;
  name: string;
  slug: string;
  [key: string]: unknown;
}
```

## Events

The `<makereport-designer>` Custom Element dispatches these events. They bubble and are composed. Hosts that do not use the React wrapper listen for them directly.

| Event | Cancelable | `detail` |
| --- | --- | --- |
| `makereport:save` | no | `MakeReportSavedTemplate` |
| `makereport:close` | yes | none |
| `makereport:download-pdf` | yes | `MakeReportPdfDownload` (`{ blob: Blob; filename: string }`) |
| `makereport:dirty-change` | no | `MakeReportDirtyChange` (`{ dirty: boolean }`) |
| `makereport:template-change` | no | `MakeReportTemplateChange` (`{ templateId: string \| null }`) |

A non-React host calls `event.preventDefault()` in its `makereport:close` or `makereport:download-pdf` listener to take over. Without that, Back goes to the built-in template list and Download PDF uses `<a download>`. The React wrapper does this for you when `onClose` or `onDownloadPdf` is given. `<a download>` saves nothing in some desktop webviews (for example WKWebView), so a desktop host should use `onDownloadPdf` or `downloadPdfButton={false}`. See [ADR 0015](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0015-host-takeover-via-cancelable-events.md).

## Without React

Set these two as attributes of `<makereport-designer>`:

| Attribute | Same as the prop |
| --- | --- |
| `template-id` | `templateId` |
| `base-path` | `basePath` |

The rest are JavaScript properties of the element. Most have the name of the prop: `theme`, `colorScheme`, `locale`, `labels`, `icon`, `newReportButton`, `backButton`, `downloadPdfButton`, `saveButton`, `defaultPanelsCollapsed`, `styles` and `classNames`. Two differ: `getAuthHeaders` is `authHeaderProvider`, and `title` is `headerTitle`, because `title` is the browser's own tooltip property. The callback props are the [events](#events) above.

```js
const el = document.createElement("makereport-designer");
el.setAttribute("base-path", "/designer");
el.authHeaderProvider = () => ({ Authorization: `Bearer ${getMyAppToken()}` });
el.style.height = "80vh";
el.addEventListener("makereport:save", (e) => console.log(e.detail.id));
document.querySelector("#designer").append(el);
```

Run this after `widget.js` has loaded, and set the properties before you add the element to the page, so its first requests carry your headers.

## Unsaved changes

The editor counts as unsaved when its content differs from what was last loaded or saved. Opening a template without changing it is clean. Undoing back to the original content is clean again. The widget reports each change through `onDirtyChange` (or `makereport:dirty-change`). When the editor unmounts while unsaved, it reports a final `false`.

The editor header shows the state next to Save: `Unsaved changes`, or `Saved` once you have saved in the open editor and changed nothing since. It is not shown when the host sets `saveButton={false}` or `saveButton.onClick`, because the host then owns saving.

- Back asks for confirmation when the editor is unsaved. The modal is titled "Discard unsaved changes?" and offers `Discard Changes` and `Keep Editing`.
- A `templateId` that the host changes does not ask. The host chose to switch.
- A host with its own dialog passes `backButton={{ onClick }}` and tracks `onDirtyChange`. A host `onClick` replaces the built-in Back, so the discard modal does not appear.
- The built-in New Report button asks the same question. A host `newReportButton={{ onClick }}` replaces it, so the modal does not appear.
- What you type in the New Report wizard is not guarded.

The designer page that makereport serves itself also asks before the browser tab closes or reloads. In your own page, store the value in a ref and listen for `beforeunload`:

```tsx
const dirty = useRef(false);

useEffect(() => {
  const onBeforeUnload = (e: BeforeUnloadEvent) => {
    if (dirty.current) e.preventDefault();
  };
  window.addEventListener("beforeunload", onBeforeUnload);
  return () => window.removeEventListener("beforeunload", onBeforeUnload);
}, []);

<MakeReportDesigner templateId={templateId} onDirtyChange={(d) => (dirty.current = d)} />;
```

In a desktop app, use the window-close hook of your runtime with the same value.

## Confirmation dialogs

Deleting a template, deleting an asset and discarding changes use a modal inside the widget, not `window.confirm`. This works in desktop webviews that block native dialogs.

## Stable props

The React wrapper compares `theme`, `styles`, `classNames` and `labels` by content, so a new object with the same content does not re-apply them. Keep the button props (`newReportButton`, `backButton`, `downloadPdfButton`, `saveButton`) stable: a module constant or `useMemo`.

## Styling parts

`styles` and `classNames` target these parts:

| Part | Layout node |
| --- | --- |
| `root` | The widget's outer container. |
| `header` | The header bar (title, icon, "New Report" button). It has no target when the header is not rendered. |
| `editorArea` | The content area below the header (template list / editor / create wizard). |
| `sidePanelLeft` | The Report Details panel. |
| `sidePanelRight` | The Available Fields panel. |
| `tabs` | The tabs in the middle of the editor, panels included. |
| `codeEditor` | Each HTML/CSS code editor. |
| `previewPanel` | The content of the Preview tab. |

Parts may be added, never renamed or removed. See [ADR 0016](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0016-named-styling-seams.md).

- `editorArea` has a default padding of the theme's `md` spacing; padding from `styles.editorArea` or `classNames.editorArea` replaces it.
- The side panels carry a `data-collapsed` attribute (`"true"` or `"false"`). `width` in `styles` applies only while a panel is open.
- A collapsed panel's rail width and its gap to the tabs come from `--makereport-panel-rail-width` (default `40px`) and `--makereport-panel-rail-gap` (default the theme's `md` spacing). Set them in `styles` on that panel or on `root`. `MakeReportDesignerCssVars` types them.

```tsx
<MakeReportDesigner
  styles={{
    root: { "--makereport-panel-rail-width": "32px", "--makereport-panel-rail-gap": "8px" },
  }}
/>
```

## Labels

A text resolves in this order:

1. The `children` of its button (`backButton`, `downloadPdfButton`, `saveButton`, `newReportButton`).
2. `labels`.
3. The `locale` dictionary.
4. English.

The full key list is `makeReportLabelsEn` in `makereport-designer-labels.ts`. Keys are only added, never renamed. A `Partial<MakeReportLabels>` falls back to the next step above for the keys it lacks. If you type your dictionary as `MakeReportLabels` and write every key without spreading `makeReportLabelsEn`, a key added in a later release fails to compile until you translate it. This is intended. See [ADR 0017](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0017-ui-language-labels-and-error-codes.md) and [Translating the designer](./embedding.md#translating-the-designer).

- Keys are `<area>.<name>` (for example `header.back`); server error texts use `error.<code>`. Text with a variable uses a `{name}` placeholder.
- Template content, the Preview and the PDF are not translated; they are whatever the template author wrote.
- The search panel of the code editors (`Ctrl+F`, or `Cmd+F` on macOS) and the section names and descriptions in autocomplete stay English.

<!-- {% endraw %} -->
