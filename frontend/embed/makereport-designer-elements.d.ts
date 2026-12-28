import type {
  CSSProperties,
  DetailedHTMLProps,
  HTMLAttributes,
  MouseEventHandler,
  ReactNode,
} from "react";
import type {
  ButtonProps,
  MantineColorScheme,
  MantineThemeOverride,
  TextProps,
} from "@mantine/core";
import type { MakeReportLabels } from "./makereport-designer-labels";

declare module "react" {
  namespace JSX {
    interface IntrinsicElements {
      "makereport-designer": DetailedHTMLProps<HTMLAttributes<HTMLElement>, HTMLElement> & {
        "template-id"?: string;
        "base-path"?: string;
      };
    }
  }
}

/**
 * Canonical contract for the `<makereport-designer>` Custom Element — the
 * payload shape of its `makereport:save` CustomEvent's `detail`. Deliberately
 * decoupled from makereport's internal Template type so this file has no
 * dependency on frontend/src (it's copy-pasted standalone into consumer
 * repos).
 */
export interface MakeReportSavedTemplate {
  id: string;
  name: string;
  slug: string;
  [key: string]: unknown;
}

/**
 * Payload of the `makereport:download-pdf` CustomEvent's `detail`, and the
 * arguments of the `onDownloadPdf` prop: the rendered PDF and the filename
 * the widget would have used for its built-in download.
 */
export interface MakeReportPdfDownload {
  blob: Blob;
  filename: string;
}

/** Payload of the `makereport:dirty-change` CustomEvent's `detail`. */
export interface MakeReportDirtyChange {
  dirty: boolean;
}

/** Payload of the `makereport:template-change` CustomEvent's `detail`. */
export interface MakeReportTemplateChange {
  templateId: string | null;
}

/**
 * Canonical contract for the `<MakeReportDesigner/>` React wrapper
 * (`makereport-designer.tsx`). Don't edit the copied files: `makereport-sync`
 * overwrites them. If you need extra props, extend this interface in a
 * wrapper component of your own, in a separate file:
 *
 * ```ts
 * interface MyDesignerProps extends MakeReportDesignerProps {
 *   readOnlyNotice?: string;
 * }
 * ```
 *
 * and handle the new fields there, passing the rest to `MakeReportDesigner`.
 */
export interface MakeReportDesignerProps {
  /** Opens directly in the editor for this template, skipping the list.
   * Read at mount and whenever it changes. A change remounts the widget's
   * internal state, unless it is the template the widget already shows. */
  templateId?: string | null;
  /** Fires after a template is successfully created or updated. */
  onSave?: (template: MakeReportSavedTemplate) => void;
  /** Fires when the user clicks the editor's Back button. When given, the
   * widget does NOT navigate to its internal template list — the host owns
   * navigation. Omit to keep the built-in list. */
  onClose?: () => void;
  /** When given, the widget skips its built-in `<a download>` and hands the
   * rendered PDF to the host (e.g. a native save dialog in a desktop
   * webview, where `<a download>` silently does nothing). */
  onDownloadPdf?: (blob: Blob, filename: string) => void;
  /**
   * Fires when the editor's unsaved state changes: `true` once its content
   * differs from what was last loaded or saved, `false` after a save, after
   * undoing back to that content, or when the editor closes. Use it to guard
   * your own navigation or window close (e.g. `beforeunload` or a desktop
   * runtime's close hook). Back already asks before discarding.
   */
  onDirtyChange?: (dirty: boolean) => void;
  /**
   * Fires when the user opens a template inside the widget (from its list or
   * the New Report wizard), with its ID, and with `null` when they go back to
   * the list or start a new report. Mirror it into your route and pass it back
   * as `templateId`, so a reload or a shared link opens the same template.
   */
  onTemplateChange?: (templateId: string | null) => void;
  /**
   * Called fresh on every request the widget's internal API client makes;
   * its return value is merged into that request's headers. Use this to
   * attach your host app's auth token (e.g. `{ Authorization: "Bearer " +
   * token }`) so the widget's own `{basePath}/api/*` calls authenticate
   * the same way the rest of your app does. Omit if your backend already
   * authenticates the widget's requests some other way (e.g. a same-origin
   * session cookie) — the widget sends no extra headers by default.
   *
   * Scoped to this one `<MakeReportDesigner/>` instance, so several designers
   * on one page can authenticate independently.
   */
  getAuthHeaders?: () => Record<string, string> | undefined | null;
  /**
   * Mount path of the makereport backend this designer talks to — the exact
   * value passed to `SetBasePath(...)` on the Go side. Omit to use the page's
   * default (the `basePath` the `widget.js` script was served from). Set it
   * per instance to point several designers on one page at different
   * backends; changing it remounts the widget.
   */
  basePath?: string;
  /**
   * Mantine theme override applied to the widget's internal `MantineProvider`.
   * NOT inherited from the host app's own `MantineProvider` — the widget
   * mounts its own separate React root, so nothing flows in via context.
   * Pass your app's theme explicitly here if you want the widget to match.
   *
   * The widget always wins on `theme.components.Portal` regardless of what
   * you pass — that's what keeps the widget's CSS attribute-scoping
   * mechanism working, so any `Portal` override here is ignored.
   */
  theme?: MantineThemeOverride;
  /**
   * Light/dark mode for the widget's internal `MantineProvider`. NOT
   * inherited from the host app's own color scheme — the widget mounts its
   * own separate React root, so nothing flows in via context. Pass your
   * host app's current scheme explicitly (e.g. from
   * `useMantineColorScheme().colorScheme`) if you want the widget to match
   * it; omit for the widget's own default (`"light"`).
   */
  colorScheme?: MantineColorScheme;
  /**
   * UI language, as a BCP 47 tag ("en", "id", "id-ID", "hi", ...). Built-in
   * dictionaries: "en" (default) and "id". Any other tag also formats dates
   * for that locale; supply its text through `labels`. Changing it re-renders
   * in place — editor state is kept.
   */
  locale?: string;
  /**
   * Overrides individual UI texts on top of `locale`'s dictionary; keys missing
   * here fall back to it, then to English. For a full translation, type your
   * dictionary as `MakeReportLabels` (start from `makeReportLabelsEn`) so a missing
   * key fails to compile. A button's own `children` (e.g. `backButton`, `saveButton`) wins
   * over both. Keep the object stable (a constant or `useMemo`).
   */
  labels?: Partial<MakeReportLabels>;
  /**
   * Header title. Omit for the default "MakeReport Designer"; pass `null` or
   * `""` to hide the title text entirely (the icon, if shown, stays); pass
   * a string to just change the text; pass Mantine `TextProps` (e.g. `{
   * children: "My Reports", fw: 900, c: "grape" }`) for full control over
   * content and styling — `children` falls back to "MakeReport Designer" if
   * omitted from the object form.
   */
  title?: string | null | (TextProps & { children?: ReactNode });
  /**
   * Header icon, replacing the default file-text icon. Pass `null` to hide
   * it entirely.
   *
   * Caveat: the widget renders with its own bundled React copy, so a plain
   * element (an inline SVG, an `<img>`, a stateless icon component with no
   * hooks) is always safe, but a custom icon *component* that calls hooks
   * can throw "Invalid hook call" if it resolves against a different React
   * copy than your host app's. Prefer static elements.
   */
  icon?: ReactNode | null;
  /**
   * Controls the header's "New Report" button. Omit to show it with the
   * default label; pass `false` to hide it entirely; pass Mantine
   * `ButtonProps` (e.g. `{ children: "Add Report", size: "xs", color:
   * "grape" }`) for a custom label and/or full styling control —
   * `children` falls back to "New Report", `leftSection` to the default
   * plus icon, and `onClick` to opening the create wizard, whenever the
   * object omits them.
   *
   * Keep the object referentially stable (module constant or `useMemo`) so the
   * React wrapper does not re-apply it on every render.
   */
  newReportButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
  /**
   * Controls the editor's "Back" button. Omit to show it with the default
   * label; pass `false` to hide it entirely; pass Mantine `ButtonProps`
   * (e.g. `{ children: "Close", size: "xs" }`) for a custom label and/or
   * styling — `children` falls back to "Back" whenever the object omits it.
   * `onClick` overrides the built-in behavior, including `makereport:close`.
   *
   * Keep the object referentially stable (module constant or `useMemo`) so the
   * React wrapper does not re-apply it on every render.
   */
  backButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
  /**
   * Controls the editor's "Download PDF" button. Omit to show it with the
   * default label; pass `false` to hide it entirely; pass Mantine
   * `ButtonProps` for a custom label and/or styling — `children` falls back
   * to "Download PDF" whenever the object omits it. `onClick` overrides the
   * built-in behavior, including `makereport:download-pdf`.
   *
   * Keep the object referentially stable (module constant or `useMemo`) so the
   * React wrapper does not re-apply it on every render.
   */
  downloadPdfButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
  /**
   * Controls the editor's "Save Report" button. Omit to show it with the
   * default label; pass `false` to hide it entirely; pass Mantine
   * `ButtonProps` for a custom label and/or styling — `children` falls back
   * to "Save Report" whenever the object omits it. `onClick` overrides the
   * built-in save.
   *
   * Keep the object referentially stable (module constant or `useMemo`) so the
   * React wrapper does not re-apply it on every render.
   */
  saveButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
  /**
   * Starts the editor with the side panels collapsed: `true` for both,
   * or `{ left?, right? }` per side. Read each time the editor opens;
   * the user can still toggle the panels.
   */
  defaultPanelsCollapsed?: boolean | { left?: boolean; right?: boolean };
  /**
   * Applies inline styles to specific parts of the widget's internal
   * layout, keyed by part name. The part list (see `MakeReportDesignerPart`) is
   * copy-pasted into consumer repos: adding a part later is
   * additive/non-breaking, renaming or removing one is not.
   */
  styles?: MakeReportDesignerStyles;
  /**
   * Applies extra CSS classes to specific parts of the widget's internal
   * layout, keyed by part name. See `styles` for the part-name contract.
   */
  classNames?: MakeReportDesignerClassNames;
  className?: string;
  style?: CSSProperties;
}

/**
 * The named seams inside the widget's internal layout that `styles` and
 * `classNames` can target:
 *
 * - `root`: the widget's outer container.
 * - `header`: the top header bar.
 * - `editorArea`: the editor area below the header.
 * - `sidePanelLeft`: the left side panel (Report Details). When collapsed, its
 *   width and gap come from `MakeReportDesignerCssVars`; `width` in `styles`
 *   applies only while open.
 * - `sidePanelRight`: the right side panel (Available Fields). Same collapsed
 *   rule as `sidePanelLeft`.
 * - `tabs`: the editor's tab strip.
 * - `codeEditor`: the code editor.
 * - `previewPanel`: the preview panel.
 *
 * The list is additive: seams may be added later but are never renamed or
 * removed.
 */
export type MakeReportDesignerPart =
  | "root"
  | "header"
  | "editorArea"
  | "sidePanelLeft"
  | "sidePanelRight"
  | "tabs"
  | "codeEditor"
  | "previewPanel";

/**
 * CSS variables the widget reads. Set them in `styles` on the part they
 * affect, or on `root` to reach every part below it.
 *
 * - `--makereport-panel-rail-width`: width of a collapsed side panel's rail
 *   (default `40px`).
 * - `--makereport-panel-rail-gap`: space between a collapsed side panel's rail
 *   and the editor tabs (default the theme's `md` spacing).
 *
 * The list is additive, like `MakeReportDesignerPart`.
 */
export interface MakeReportDesignerCssVars {
  "--makereport-panel-rail-width"?: string;
  "--makereport-panel-rail-gap"?: string;
}

export type MakeReportDesignerStyles = Partial<
  Record<MakeReportDesignerPart, CSSProperties & MakeReportDesignerCssVars>
>;

export type MakeReportDesignerClassNames = Partial<Record<MakeReportDesignerPart, string>>;
