# Embedding the designer as a React component
<!-- {% raw %} -->

This page answers one question: how do you put the designer inside your own React app?

What makereport actually ships for this is the `<makereport-designer>` Custom
Element, served as `widget.js` (see
[Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path)) — that's the only build
artifact. `<MakeReportDesigner/>` is **not** part of the makereport package;
there's no npm install for it. It's a small reference React wrapper
around `<makereport-designer>` that you copy into your own project — see step 2.
This split exists because a Custom Element is
framework-agnostic (works from plain JS, Vue, Angular, ...), while a nice
React call-site (`<MakeReportDesigner templateId={...} onSave={...} />`)
needs a thin per-framework adapter on top of it.

If your app is itself a React SPA with its own router and nav chrome (the
common case — an admin panel, a back office), don't point users at the
full-page `{basePath}` mount from
[Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path). Instead render
`<makereport-designer>` (via your copy of the wrapper) as a route inside your
own app: your nav bar, header, and sidebar stay on screen around it, and
it's just another page as far as your router is concerned. Being a plain
Custom Element, not an iframe, it also shares your page's viewport/scroll
instead of being boxed into a fixed-size frame.

## 1. Load `widget.js` once, in your HTML shell

```html
<!-- index.html -->
<script src="/designer/widget.js" defer></script>
```

`/designer` here must be the exact `basePath` you passed to
`engine.SetBasePath(...)` on the Go side (or `/widget.js` at the root if you
didn't call `SetBasePath` at all). This is a plain `<script>` tag, not a
module import — it registers `<makereport-designer>` as a global Custom
Element the same way any other web-component library would. Add it once;
every `<MakeReportDesigner/>` you render anywhere in the app reuses the same
registration. No dynamic `document.createElement("script")`, no
ready-state polling.

## 2. Copy the React wrapper into your project — makereport doesn't ship it

`<MakeReportDesigner/>` is a small reference component that lives in this
repo purely as a copy-paste starting point (`example/frontend/src/embed/` has
a live example — its files are byte-identical to the ones below,
copied as-is). Copy all three files into your own source tree (e.g.
`src/embed/`):

| File | Purpose |
| --- | --- |
| [`frontend/embed/makereport-designer.tsx`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer.tsx) | The React wrapper's implementation (the `MakeReportDesigner` function). To add behaviour, such as local state or an error boundary, wrap it in a component of your own. |
| [`frontend/embed/makereport-designer-elements.d.ts`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer-elements.d.ts) | The canonical, framework-level **contract**: the JSX typing for `<makereport-designer>`, the `MakeReportSavedTemplate` event-payload shape, and the `MakeReportDesignerProps` prop shape. If you need extra props, `extend` the interface in your own wrapper (see below). |
| [`frontend/embed/makereport-designer-labels.ts`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer-labels.ts) | The `MakeReportLabels` type and `makeReportLabelsEn`, the English dictionary to start a translation from (see [Translating the designer](#translating-the-designer)). |

All three files have zero imports from makereport's `frontend/src/`, so they
compile standalone in any React 19 + TypeScript project — nothing else to
install for them to work.

Since your app already depends on `github.com/kodingadventure/makereport` in
`go.mod`, you don't have to copy these by hand — `cmd/makereport-sync` embeds
all three files (`go:embed`, via `frontend/embed`) and writes them out for you,
version-matched to whatever makereport release your `go.sum` already pins:

```bash
go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out frontend/src/embed
```

Add `--check` to verify without writing — it exits non-zero if the local
copy is missing or differs from the embedded source, e.g. as a CI step
after bumping the makereport version:

```bash
go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out frontend/src/embed --check
```

Wire it into your project's task runner once, e.g. a moon.yml task (this
repo's own `example/moon.yml` does exactly this — see `sync-designer-types`):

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

This is the actual pattern used by `example/frontend` — a "Templates" list
page with an "Open in Designer" button per row, and a `/templates/designer/:templateId?`
route that mounts the designer:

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

Since `<MakeReportDesigner/>` renders inside your own layout, give it an
explicit height (as above) — it doesn't know about your header/footer
chrome and won't size itself around them automatically.

## Props

```tsx
<MakeReportDesigner templateId={templateId} onSave={onSave} onClose={onClose} />
```

Every prop, event, styling part and label rule is listed in the
[Embed reference](./embed-reference.md).

`MakeReportSavedTemplate`, also in `makereport-designer-elements.d.ts`, is the
payload shape of the `makereport:save` event the Custom Element dispatches —
deliberately decoupled from makereport's internal `Template` type so the
contract has no dependency on it:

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

Need a prop `<MakeReportDesigner/>` doesn't have? Extend the contract in your own
wrapper component and handle the new prop there:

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

The widget's own `{basePath}/api/*` calls (template CRUD, render preview/PDF, data-source
test-fetch) go through its own internal `axios` instance — they do **not** automatically carry
any auth your host app already attaches to its own requests (a `fetch`/`axios` interceptor you
set up for your own API calls has no effect on the widget's). If your backend requires an
`Authorization` header (rather than relying on a same-origin session cookie, which the browser
attaches automatically with no wiring needed), pass `getAuthHeaders`:

```tsx
<MakeReportDesigner
  templateId={templateId}
  getAuthHeaders={() => ({ Authorization: `Bearer ${getMyAppToken()}` })}
/>
```

It's called fresh before every request, so a token your app rotates mid-session (a refresh
flow) is picked up on the next call without remounting the widget.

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

The widget mounts its own separate React root (`ReactDOM.createRoot` inside the Custom
Element), so it's never nested inside your app's own `MantineProvider` — nothing flows in via
context inheritance. If you want the widget to match your app's Mantine theme, pass it
explicitly through the `theme` prop:

```tsx
<MakeReportDesigner templateId={templateId} theme={{ primaryColor: "grape" }} />
```

The wrapper compares `theme`, `styles`, `classNames` and `labels` by content, so an object
literal built on every render does not re-apply them; the widget updates only when a value
changes. The wrapper's imports have no file extensions, so your `tsconfig` does not need
`allowImportingTsExtensions`.

Whatever you pass is merged into the widget's own theme, with one exception: the widget always
wins on `theme.components.Portal`, regardless of what you set there — that's what keeps
Modal/Select/Tooltip dropdowns rendering inside the widget's scoped portal container (see
"Styling and Mantine portals" below) instead of wherever your app's own Portal target points.

Light/dark mode works the same way — the widget's `MantineProvider` doesn't know your app is in
dark mode just because your page around it is, and it never reads or writes your app's own
`mantine-color-scheme-value` (it keeps its own, separately namespaced, local-storage key so the
two never collide). Pass `colorScheme` explicitly to keep it in sync:

```tsx
import { useMantineColorScheme } from "@mantine/core";

function DesignerPage() {
  const { colorScheme } = useMantineColorScheme();
  return <MakeReportDesigner templateId={templateId} colorScheme={colorScheme} />;
}
```

Omit it and the widget stays in light mode regardless of your app's own scheme. The widget's CSS
variables and `data-mantine-color-scheme` attribute are also scoped to its own DOM subtree (and
its portal container), not written to `document.documentElement`/`:root` — so mounting it never
overrides colors elsewhere on your page, even if your app's own top-level `MantineProvider` also
manages the `<html>` element.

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
- Keep `labels` stable: a module constant or `useMemo`, not an object literal built on every render.
- `makereport-designer-labels.ts` is part of the contract `makereport-sync embed-types` copies into your app, so
  re-run it after upgrading.
- The key set is additive (see [ADR 0017](https://github.com/kodingadventure/makereport/blob/main/docs/adr/0017-ui-language-labels-and-error-codes.md)). With a partial dictionary, a key
  added in a later release shows in English; a full `MakeReportLabels` dictionary fails to compile until you add it.
- Template content, the Preview and the PDF are not translated; they are whatever the template author wrote.
- The CodeMirror search panel (`Ctrl+F`) and the autocomplete section names stay English.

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
// Full control over the title too — any TextProps, not just the text
<MakeReportDesigner
  templateId={templateId}
  title={{ children: "My Reports", fw: 900, c: "grape" }}
/>
```

Keep the button props (`newReportButton`, `backButton`, `downloadPdfButton`, `saveButton`)
stable: a module constant or `useMemo`, so the wrapper does not re-apply them on every render.

`newReportButton`'s object form falls back to `children: "New Report"`, the default
`leftSection` icon, and `onClick` opening the create wizard, for any of those you omit —
override `onClick` yourself if you need different behavior. Pass `title={null}` or `icon={null}`
to hide either one entirely (omit them instead of passing `null` to keep the defaults). Pass
`newReportButton={false}` to hide the button entirely. `backButton`, `downloadPdfButton` and `saveButton`
work the same way:

```tsx
<MakeReportDesigner templateId={templateId} backButton={false} downloadPdfButton={false} />
```

**Caveat on custom `icon` components:** the widget bundles its own React copy. A plain element
(an inline SVG, an `<img>`, a stateless icon component with no hooks — like the Tabler icons
shown above) is always safe. A custom icon *component* that itself calls hooks can throw
"Invalid hook call" if it resolves against a React copy different from the widget's bundled one
— prefer static elements.

## Styling internal parts

`styles` and `classNames` let you reach into eight named seams of the widget's internal
layout:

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
| `tabs` | The tabs in the middle of the editor. |
| `codeEditor` | Each HTML/CSS code editor. |
| `previewPanel` | The content of the Preview tab. |

The part list is copy-pasted into consumer repos along with the rest of the contract, so a
future release may add parts (additive, non-breaking) but won't rename or remove existing ones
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
a Mantine component: use the `codeEditor` seam, plus `theme.fontFamilyMonospace` and
`theme.fontSizes.sm`.

## Styling and Mantine portals

The widget ships its own Mantine v9 styles scoped under a
`[data-makereport-designer]` attribute selector, so it won't leak into or
clash with your host app's CSS even if your app also uses Mantine at a
different version. This scoping also covers Mantine components that
portal to `document.body` (`Modal`, `Select`/`Combobox` dropdowns,
`Tooltip`, ...) — the widget redirects its own Mantine `Portal` target to
a container it controls, so those still render styled correctly instead
of picking up whatever (or no) styles are active at `document.body`. You
don't need to do anything for this to work; it's mentioned here only so a
misstyled dropdown is recognized as a bug report, not expected behavior.

## How it works

The full-page `{basePath}` mount (documented in
[Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path)) is a
thin HTML shell around the exact same `<makereport-designer>` Custom Element
that `<MakeReportDesigner/>` renders — there is one implementation of the
Designer UI, consumed two ways: inline in your own React tree via
`<MakeReportDesigner/>`, or full-bleed when navigating directly to
`{basePath}`. Pick per-consumer: embed if you have your own SPA shell,
full-page-mount if you don't.

<!-- {% endraw %} -->
