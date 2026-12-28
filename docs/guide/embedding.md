# Embedding the designer as a React component
<!-- {% raw %} -->

This page answers one question: how do you put the designer inside your own React app?

makereport ships the designer as a Custom Element, `<makereport-designer>`, in one
file: `widget.js` (see
[Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path)).
A Custom Element works from plain JavaScript, Vue, Angular and other frameworks. For
React there is also `<MakeReportDesigner/>`, a small wrapper around that element.
The wrapper is not an npm package: you copy it into your own project in step 2. For
other frameworks, see [Without React](./embed-reference.md#without-react).

Use this page when your app is a React app with its own router and navigation,
such as an admin panel. You render the designer as one of your own routes, so your
nav bar, header and sidebar stay on screen around it. If you have no such app,
the full page at `{basePath}` from
[Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path) is
simpler.

The designer is part of your page, not an iframe. With an explicit height it
scrolls inside itself; without one it grows and your page scrolls.

## 1. Load `widget.js` once, in your HTML shell

```html
<!-- index.html -->
<script src="/designer/widget.js" defer></script>
```

`/designer` here must be the exact `basePath` you passed to
`engine.SetBasePath(...)` on the Go side (or `/widget.js` at the root if you
didn't call `SetBasePath`). It is a plain `<script>` tag, not a module import, and
it registers `<makereport-designer>` for the whole page. Add it once; every
`<MakeReportDesigner/>` in the app uses the same registration.

## 2. Copy the React wrapper into your project

The wrapper is written for React 19. Copy these three files into your own source
tree, for example `src/embed/`. The
example app has the same files, unchanged, in `example/frontend/src/embed/`.

| File | Purpose |
| --- | --- |
| [`frontend/embed/makereport-designer.tsx`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer.tsx) | The React wrapper's implementation (the `MakeReportDesigner` function). To add behaviour, such as local state or an error boundary, wrap it in a component of your own. |
| [`frontend/embed/makereport-designer-elements.d.ts`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer-elements.d.ts) | The canonical, framework-level **contract**: the JSX typing for `<makereport-designer>`, the `MakeReportSavedTemplate` event-payload shape, and the `MakeReportDesignerProps` prop shape. If you need extra props, `extend` the interface in your own wrapper (see below). |
| [`frontend/embed/makereport-designer-labels.ts`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer-labels.ts) | The `MakeReportLabels` type and `makeReportLabelsEn`, the English dictionary to start a translation from (see [Translating the designer](#translating-the-designer)). |

The three files import nothing from makereport's `frontend/src/`. They import
types from `react` and `@mantine/core`, so a project that does not use Mantine
needs `@mantine/core` as a dev dependency to compile them. Nothing from it ends
up in your bundle.

You don't have to copy them by hand. Your app already has
`github.com/kodingadventure/makereport` in its `go.mod`, so `makereport-sync` can
write the files that belong to that version:

```bash
go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out frontend/src/embed
```

Add `--check` to compare without writing. It exits non-zero if a local file is
missing or different, so you can run it in CI:

```bash
go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out frontend/src/embed --check
```

You can put the command in your task runner. This is the task from
`example/moon.yml`:

```yaml
tasks:
  sync-designer-types:
    command: "go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out frontend/src/embed"
```

**Do not edit the three copied files.** `makereport-sync` overwrites them, so put
your own code in a separate file that wraps `MakeReportDesigner`, and re-run the
command after every makereport upgrade.

`embed-types` marks each file that did not exist in the destination before with `(new)` (for
example `wrote frontend/src/embed/makereport-designer-labels.ts (new)`) and ends with
`embed-types: <n> new file(s); add them to version control`. Commit those files too: a makereport
upgrade can add contract files.

## 3. Wire it into a route

`example/frontend` does it like this: a "Templates" page with an "Open in Designer"
button per row, and a `/templates/designer/:templateId?` route that shows the
designer:

```tsx
// src/pages/designer-page.tsx
import { useParams } from "react-router-dom";
import { MakeReportDesigner } from "../embed/makereport-designer";

export function DesignerPage() {
  const { templateId } = useParams(); // undefined -> designer opens on its own template list
  return <MakeReportDesigner templateId={templateId} style={{ height: "calc(100vh - 140px)" }} />;
}
```

```tsx
// wherever you list templates
<Button component={Link} to={`/templates/designer/${template.id}`}>
  Open in Designer
</Button>
```

### Keeping the open template in your URL

A user can also open a template from the designer's own list. Mirror that into
your route with `onTemplateChange`, so a reload or a shared link opens the same
template. Passing the ID back as `templateId` does not remount the designer.

```tsx
export function DesignerPage() {
  const { templateId } = useParams();
  const navigate = useNavigate();
  return (
    <MakeReportDesigner
      templateId={templateId}
      onTemplateChange={(id) =>
        navigate(id ? `/templates/designer/${id}` : "/templates/designer", { replace: true })
      }
      style={{ height: "calc(100vh - 140px)" }}
    />
  );
}
```

Give the designer an explicit height, as above. It does not know how tall your own
header and footer are.

## Props

```tsx
<MakeReportDesigner templateId={templateId} onSave={onSave} onClose={onClose} />
```

Every prop, event, styling part and label rule is listed in the
[Embed reference](./embed-reference.md).

`onSave` receives a `MakeReportSavedTemplate`, from
`makereport-designer-elements.d.ts`:

```ts
interface MakeReportSavedTemplate {
  id: string;
  name: string;
  slug: string;
  [key: string]: unknown;
}
```

The Custom Element's events and the `preventDefault()` contract are in the
[Embed reference](./embed-reference.md#events).

For a prop that `<MakeReportDesigner/>` does not have, write your own component
around it and handle the prop there:

```tsx
// src/components/my-designer.tsx
import { MakeReportDesigner, type MakeReportDesignerProps } from "../embed/makereport-designer";

interface MyDesignerProps extends MakeReportDesignerProps {
  readOnlyNotice?: string;
}

export function MyDesigner({ readOnlyNotice, ...props }: MyDesignerProps) {
  return (
    <>
      {readOnlyNotice && <p>{readOnlyNotice}</p>}
      <MakeReportDesigner {...props} />
    </>
  );
}
```

## Forwarding your app's auth to the widget

The widget calls `{basePath}/api/*` with its own `axios` instance. An interceptor that
adds auth to your app's requests has no effect on it. A same-origin session cookie works
without any setup, because the browser sends it. If your backend needs an `Authorization`
header instead, pass `getAuthHeaders`:

```tsx
<MakeReportDesigner
  templateId={templateId}
  getAuthHeaders={() => ({ Authorization: `Bearer ${getMyAppToken()}` })}
/>
```

It is called before every request, so a refreshed token is used from the next request on,
without remounting the widget.

Images are the exception, because the browser loads them itself, without these headers:

- The thumbnails on the `Assets` tab stay blank if your backend asks for a header on
  `GET {basePath}/api/assets/{id}/content`. A session cookie does work there.
- With [`SetBaseURL`](./go-api.md#base-url), the `Preview` tab loads uploaded images from
  the same route, without these headers and usually without the session cookie too, because
  the preview is a sandboxed iframe. If that route needs a login, do not call `SetBaseURL`:
  the preview then carries the images itself.

Each `<MakeReportDesigner/>` has its own provider, so several designers on one page can
authenticate independently. To point them at different backends, give each its own
`basePath` (the exact value passed to `engine.SetBasePath(...)` on that backend); without it, the
widget uses the base path of the page's `widget.js`.

```tsx
function TwoDesigners() {
  return (
    <>
      <MakeReportDesigner basePath="/billing-designer" getAuthHeaders={billingAuth} />
      <MakeReportDesigner basePath="/hr-designer" getAuthHeaders={hrAuth} />
    </>
  );
}
```

## Theming the widget

The widget has its own React root, outside your app's `MantineProvider`, so it does not
inherit your theme. To match it, pass the theme yourself:

```tsx
<MakeReportDesigner templateId={templateId} theme={{ primaryColor: "grape" }} />
```

The wrapper compares `theme`, `styles`, `classNames` and `labels` by content, so an object
literal built on every render does not re-apply them; the widget updates only when a value
changes. The wrapper's imports have no file extensions, so your `tsconfig` does not need
`allowImportingTsExtensions`.

Your theme is merged into the widget's own, except for `theme.components.Portal`: the widget
always sets that itself, so that modals and dropdowns stay inside its own container (see
[Styling and Mantine portals](#styling-and-mantine-portals)).

The widget does not follow your app's light or dark mode by itself either, and it keeps its
own setting under its own local-storage key. Pass `colorScheme` to keep the two in step:

```tsx
import { useMantineColorScheme } from "@mantine/core";

function DesignerPage() {
  const { colorScheme } = useMantineColorScheme();
  return <MakeReportDesigner templateId={templateId} colorScheme={colorScheme} />;
}
```

Without it, the widget stays in light mode. Its CSS variables and its
`data-mantine-color-scheme` attribute are set on its own elements and not on `<html>`, so it
does not change the colors of your page.

The code editors use the theme's monospace font (`theme.fontFamilyMonospace`) at the theme's `sm` font size (`theme.fontSizes.sm`), not the browser's default monospace at 16px.

## Translating the designer

The designer's UI text is English by default. Pass `locale="id"` for the built-in Indonesian dictionary:

```tsx
<MakeReportDesigner templateId={templateId} locale="id" />
```

For another language, pass your own texts with its locale tag. `makeReportLabelsEn` (the English dictionary,
exported from `makereport-designer-labels.ts` and re-exported by `makereport-designer.tsx`) lists every key.

For a full translation, type the dictionary as `MakeReportLabels` and write every key yourself, so a missing key
fails to compile. Do not spread `makeReportLabelsEn` into it: the spread fills the gaps and hides a missing key.

```tsx
import { MakeReportDesigner, type MakeReportLabels } from "./makereport-designer";

const hi: MakeReportLabels = {
  "header.back": "वापस",
  // ...one entry for every other key of makeReportLabelsEn
};

export function HindiDesigner() {
  return <MakeReportDesigner locale="hi" labels={hi} />;
}
```

For a partial translation, pass only the keys you have to `labels`; the rest stays in English:

```tsx
import { MakeReportDesigner, type MakeReportLabels } from "./makereport-designer";

const hiPartial: Partial<MakeReportLabels> = { "header.back": "वापस" };

export function PartlyHindiDesigner() {
  return <MakeReportDesigner locale="hi" labels={hiPartial} />;
}
```

To follow a language picker in your own Settings page, drive `locale` from your state. The designer re-renders
in place, so the open template and unsaved edits stay:

```tsx
function LocalizedDesigner({ templateId }: { templateId?: string }) {
  const { language } = useSettings(); // "en" | "id" | ...
  return <MakeReportDesigner templateId={templateId} locale={language} />;
}
```

- Label keys are `<area>.<name>` (for example `header.back`); server error texts use `error.<code>`. Text with
  a variable uses a `{name}` placeholder.
- `makereport-designer-labels.ts` is part of the contract `makereport-sync embed-types` copies into your app, so
  re-run it after upgrading.
- The key set is additive (see [ADR 0017](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0017-ui-language-labels-and-error-codes.md)). With a partial dictionary, a key
  added in a later release shows in English; a full `MakeReportLabels` dictionary fails to compile until you add it.
- Template content, the Preview and the PDF are not translated; they are whatever the template author wrote.
- The search panel of the code editors (`Ctrl+F`, or `Cmd+F` on macOS) and the section names and descriptions in
  autocomplete stay English.

## Customizing the header

The header's title, icon, and "New Report" button, and the editor's "Back", "Download PDF" and "Save Report" buttons, are each independently overridable. When `title={null}`, `icon={null}` and `newReportButton={false}` are all given, the header row is not rendered at all. `title`,
`newReportButton`, `backButton`, `downloadPdfButton` and `saveButton` accept either a shorthand (a plain string, or nothing) or the full Mantine
`TextProps`/`ButtonProps` shape for size, color, weight, or any other styling:

```tsx
<MakeReportDesigner
  templateId={templateId}
  title="My Reports"
  icon={<IconClipboardText size={28} />}
  newReportButton={{ children: "Add Report", size: "xs", color: "grape" }}
/>
```

```tsx
// The title takes any TextProps, not only the text
<MakeReportDesigner
  templateId={templateId}
  title={{ children: "My Reports", fw: 900, c: "grape" }}
/>
```

Keep the button props (`newReportButton`, `backButton`, `downloadPdfButton`, `saveButton`)
stable: a module constant or `useMemo`, so the wrapper does not re-apply them on every render.

`newReportButton`'s object form falls back to `children: "New Report"`, the default
`leftSection` icon, and `onClick` opening the create wizard, for any of those you omit. Pass `title={null}` or `icon={null}`
to hide either one entirely (omit them instead of passing `null` to keep the defaults). Pass
`newReportButton={false}` to hide the button entirely. `backButton`, `downloadPdfButton` and `saveButton`
work the same way:

```tsx
<MakeReportDesigner templateId={templateId} backButton={false} downloadPdfButton={false} />
```

**Custom `icon` components:** the widget bundles its own copy of React. An inline SVG, an
`<img>` or an icon component without hooks, like the Tabler icon above, is safe. A component
that calls hooks can throw "Invalid hook call", because its hooks belong to your copy of React.

## Styling internal parts

`styles` and `classNames` style eight named parts of the widget:

```tsx
<MakeReportDesigner
  templateId={templateId}
  styles={{ root: { backgroundColor: "#fafafa" } }}
  classNames={{ header: "my-app-header" }}
/>
```

| Part | Layout node |
| --- | --- |
| `root` | The widget's outer container. |
| `header` | The header bar (title, icon, "New Report" button). |
| `editorArea` | The content area below the header (template list / editor / create wizard). |
| `sidePanelLeft` | The Report Details panel. |
| `sidePanelRight` | The Available Fields panel. |
| `tabs` | The tabs in the middle of the editor, panels included. |
| `codeEditor` | Each HTML/CSS code editor. |
| `previewPanel` | The content of the Preview tab. |

A later release may add parts, but it won't rename or remove one
(see [ADR 0016](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0016-named-styling-seams.md)).

- The side panels carry a `data-collapsed` attribute (`"true"` or `"false"`). When collapsed,
  the rail width and its gap to the tabs come from `--makereport-panel-rail-width` (default
  `40px`) and `--makereport-panel-rail-gap` (default the theme's `md` spacing). Set them through
  `styles` on that panel or on `root`; `width` in `styles` applies only while the panel is open.
  The `MakeReportDesignerCssVars` type lists these variables.
- `editorArea` carries a default padding of the theme's `md` spacing; padding from
  `styles.editorArea` or `classNames.editorArea` replaces it.
- `header` has no target when the header collapses (see "Customizing the header").

```tsx
<MakeReportDesigner
  styles={{
    root: { "--makereport-panel-rail-width": "32px", "--makereport-panel-rail-gap": "8px" },
  }}
/>
```

Mantine components inside the widget (Accordion, Tabs, Button, Text, Tooltip, ...) can be styled
through the `theme` prop, for example
`theme={{ components: { Tabs: { styles: { ... }, defaultProps: { ... } } } }}`. CodeMirror is not
a Mantine component: use the `codeEditor` part, plus `theme.fontFamilyMonospace` and
`theme.fontSizes.sm`.

## Styling and Mantine portals

The widget ships its own Mantine v9 styles scoped under a
`[data-makereport-designer]` attribute selector, so its component styles do not
reach your app, even if your app also uses Mantine at a different version. The
other direction is open: there is no Shadow DOM, so global element rules of your
app, such as `button { ... }` or `table { ... }`, also apply inside the widget.
One group of Mantine classes is not scoped: `visibleFrom` and `hiddenFrom`. If
your app uses them with its own breakpoints, check those elements on the page
that holds the designer.

The scoping also covers what Mantine renders at the end of `document.body`, such as modals,
dropdowns and tooltips: the widget sends them to a container of its own. You don't need to
do anything for this. If a dropdown looks unstyled, that is a bug; please report it.

## How it works

The full page at `{basePath}` (see
[Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path)) is a small
HTML page around the same `<makereport-designer>` element that `<MakeReportDesigner/>`
renders, so both show the same designer.

<!-- {% endraw %} -->
