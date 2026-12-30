# Embedding the designer as a React component
<!-- {% raw %} -->

makereport ships the designer as a Custom Element, `<makereport-designer>`, in one
file: `widget.js` (see
[Mounting under a non-root path](./mounting.md#mounting-under-a-non-root-path)).
A Custom Element works from plain JavaScript, Vue, Angular and other frameworks. For
React there is also `<MakeReportDesigner/>`, a small wrapper around that element.
The wrapper is not an npm package: you copy it into your own project in step 2. For
other frameworks, see [Without React](./embed-reference.md#without-react).

Use this page if your React app has its own router and navigation, such as an
admin panel. The designer becomes one of your routes, with your nav bar, header
and sidebar around it. If you have no such app, the full page at `{basePath}` from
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

If a frontend dev server such as Vite serves your app during development, let it
pass the base path on to your Go server. Both the script and the API are there:

```ts
// vite.config.ts
server: { proxy: { "/designer": "http://localhost:3000" } }, // your Go server
```

## 2. Copy the React wrapper into your project

The wrapper is written for React 19. Copy these three files into your own source
tree, for example `src/embed/`. The
example app has the same files, unchanged, in `example/frontend/src/embed/`.

| File | Purpose |
| --- | --- |
| [`frontend/embed/makereport-designer.tsx`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer.tsx) | The React wrapper itself (the `MakeReportDesigner` function). To add behaviour, such as local state or an error boundary, wrap it in a component of your own. |
| [`frontend/embed/makereport-designer-elements.d.ts`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer-elements.d.ts) | The **contract**: the JSX typing for `<makereport-designer>`, the `MakeReportSavedTemplate` event-payload shape, and the `MakeReportDesignerProps` prop shape. If you need extra props, `extend` the interface in your own wrapper. |
| [`frontend/embed/makereport-designer-labels.ts`](https://github.com/kodingadventure/makereport/blob/main/frontend/embed/makereport-designer-labels.ts) | The `MakeReportLabels` type and `makeReportLabelsEn`, the English dictionary to start a translation from (see [Translating the designer](#translating-the-designer)). |

The three files import nothing from makereport's `frontend/src/`. They import
types from `react` and `@mantine/core`, so a project that does not use Mantine
needs `@mantine/core` as a dev dependency to compile them. Nothing from it ends
up in your bundle. Their imports have no file extensions, so your `tsconfig`
does not need `allowImportingTsExtensions`.

Or let `makereport-sync` write them. It writes the files that belong to the
`github.com/kodingadventure/makereport` version in your `go.mod`:

```bash
go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out frontend/src/embed
```

Add `--check` to compare without writing: it exits non-zero if a local file is
missing or different, so you can run it in CI.

**Do not edit the three copied files.** `makereport-sync` overwrites them, so put
your own code in a separate file that wraps `MakeReportDesigner`, and re-run the
command after every makereport upgrade. It marks each file that is new to you
with `(new)`; commit those too.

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

Every prop and event is listed in the [Embed reference](./embed-reference.md#props).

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

Your theme is merged into the widget's own, except for `theme.components.Portal`: the widget
always sets that itself, so that modals and dropdowns stay inside its own container (see
[Styling and Mantine portals](#styling-and-mantine-portals)). Several designers on one page can
each have their own theme.

The widget does not follow your app's light or dark mode by itself either, and it keeps its
own setting under its own local-storage key. Pass `colorScheme` to keep the two in step:

```tsx
import { useMantineColorScheme } from "@mantine/core";

function DesignerPage() {
  const { colorScheme } = useMantineColorScheme();
  return <MakeReportDesigner templateId={templateId} colorScheme={colorScheme} />;
}
```

`"auto"` follows the system setting. Without `colorScheme`, the widget stays in light mode. Its CSS variables and its
`data-mantine-color-scheme` attribute are set on its own elements and not on `<html>`, so it
does not change the colors of your page.

Mantine components inside the widget (Accordion, Tabs, Button, Text, Tooltip, ...) can be styled
through `theme` too, for example
`theme={{ components: { Tabs: { styles: { ... }, defaultProps: { ... } } } }}`. The code editors
are CodeMirror, not Mantine: they take `theme.fontFamilyMonospace` and `theme.fontSizes.sm`, and
the `codeEditor` [styling part](#styling-internal-parts).

## Translating the designer

The designer's UI text is English by default. Pass `locale="id"` for the built-in Indonesian dictionary:

```tsx
<MakeReportDesigner templateId={templateId} locale="id" />
```

For another language, pass its locale tag and your own texts in `labels`. `makeReportLabelsEn`, exported by
`makereport-designer.tsx`, lists every key.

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

Typed as `MakeReportLabels`, a missing key fails to compile, so do not spread `makeReportLabelsEn` into it: that
hides the gap. For a partial translation, use `Partial<MakeReportLabels>`; the rest stays in English. You can
change `locale` while the designer is open. Key names and what is never translated are under
[Labels](./embed-reference.md#labels).

## Customizing the header

You can change or hide the header's title, icon and "New Report" button, and the editor's "Back",
"Download PDF" and "Save Report" buttons. See [Props](./embed-reference.md#props) for what each takes.

```tsx
<MakeReportDesigner
  templateId={templateId}
  title="My Reports"
  icon={<IconClipboardText size={28} />}
  newReportButton={{ children: "Add Report", size: "xs", color: "grape" }}
  downloadPdfButton={false}
/>
```

With `title={null}`, `icon={null}` and `newReportButton={false}` all set, the header row is not
rendered. In real code, keep button objects [stable](./embed-reference.md#stable-props).

**Custom `icon` components:** the widget bundles its own copy of React. An inline SVG, an
`<img>` or an icon component without hooks, like the Tabler icon above, is safe. A component
that calls hooks can throw "Invalid hook call", because its hooks belong to your copy of React.

## Styling internal parts

`styles` and `classNames` style named parts of the widget, listed under
[Styling parts](./embed-reference.md#styling-parts):

```tsx
<MakeReportDesigner
  templateId={templateId}
  styles={{ root: { backgroundColor: "#fafafa" } }}
  classNames={{ header: "my-app-header" }}
/>
```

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
dropdowns and tooltips: the widget sends them to a container of its own. If a dropdown
looks unstyled, that is a bug; please report it.

<!-- {% endraw %} -->
