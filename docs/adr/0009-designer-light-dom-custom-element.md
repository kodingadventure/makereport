# The designer ships as a Light DOM Custom Element

Hosts need the designer inside their own pages, keeping their navigation around it. We decided the designer ships as one `<makereport-designer>` Custom Element, compiled to a single self-contained `widget.js` served from `{basePath}/widget.js`. The full-page `{basePath}` mount is a thin HTML shell around the same element, so there is one implementation of the designer UI.

The element renders into the Light DOM, with its CSS scoped by a `[data-makereport-designer]` attribute selector rather than a Shadow Root. Mantine's `Modal`, `Popover` (and with it `Select`, `Combobox` and `Menu`), `Tooltip` and `Affix` render through `Portal`, which by default appends to `document.body`, outside any Shadow Root. A single `Portal` default in the widget's `MantineProvider` redirects every portal to a container the widget appends to `document.body` and marks with the same attribute, so no component that uses these primitives needs to know about it.

The React wrapper `<MakeReportDesigner/>` is reference code in `frontend/embed/` that consumers copy into their own project, not an npm package. It has no imports from `frontend/src/`; the copied files need only the types of `react` and `@mantine/core`. The Custom Element is the framework-agnostic part; the wrapper is a thin adapter on top of it. The consumer loads `widget.js` with one static `<script>` tag.

## Considered Options

- **iframe**: rejected. A full navigation or an iframe loses the host's navigation chrome, and an iframe is a poor experience for a tool integrated this closely.
- **Module Federation**: rejected. React is a plain dependency of the frontend, not a peer dependency, and there is no npm publishing infrastructure to make a federation remote consumable.
- **Shadow DOM**: rejected, because of the portals above.
- **npm package for the wrapper**: rejected. There is no npm publishing infrastructure, and a few small files are enough to copy.

## Consequences

Host page CSS can still reach into the designer, because Light DOM gives no isolation in that direction; the attribute scope only stops the designer's CSS from reaching the host. Only one `widget.js` defines the element on a page: the first to define `makereport-designer` wins for every element. Backends can still differ per element, because each element owns its API client, its `base-path` attribute and its auth provider. The theme differs per element too: the static CSS is shared through `[data-makereport-designer]`, but the Mantine variables that come from a theme are written to `[data-makereport-instance="n"]`, which each element and its portal container carry with their own number.
