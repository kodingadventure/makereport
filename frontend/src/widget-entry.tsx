import React, { type CSSProperties, type MouseEventHandler, type ReactNode } from "react";
import ReactDOM from "react-dom/client";
import {
  localStorageColorSchemeManager,
  type ButtonProps,
  type MantineColorScheme,
  type MantineThemeOverride,
  type TextProps,
} from "@mantine/core";
import App from "./app.tsx";
import "@mantine/core/styles.css";
import "./app.css";
import type { Template } from "./types";
import { MakeReportAPI, apiBaseURLFor, type AuthHeaderProvider } from "./api/client";
import { ApiContext } from "./api/api-context";
import { DesignerMantineProvider } from "./host/designer-mantine-provider";
import { PortalColorSchemeSync } from "./host/portal-color-scheme-sync";
import { HostEventsContext, createHostEvents } from "./host/host-events";
import type { Part } from "./host/parts";
import { LabelsProvider } from "./i18n/labels";
import type { MakeReportLabels } from "../embed/makereport-designer-labels";

const TAG_NAME = "makereport-designer";
const SCOPE_ATTR = "data-makereport-designer";
// Tells the designers on one page apart. SCOPE_ATTR scopes the static CSS that
// they share; this one scopes the Mantine variables that come from each theme.
const INSTANCE_ATTR = "data-makereport-instance";
let instanceCount = 0;
// Isolated from the host app's own `mantine-color-scheme-value` key — this
// widget's scheme is meant to be driven entirely by the `colorScheme`
// property (see below), not restored from a stale prior preference.
const colorSchemeManager = localStorageColorSchemeManager({ key: `${TAG_NAME}-color-scheme` });

type PanelsCollapsed = boolean | { left?: boolean; right?: boolean };
type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

class MakeReportDesignerElement extends HTMLElement {
  static observedAttributes = ["template-id", "base-path"];
  readonly #instanceId = String(++instanceCount);
  #root: ReactDOM.Root | null = null;
  #mountEl: HTMLDivElement | null = null;
  #schemeEl: HTMLDivElement | null = null;
  #portalEl: HTMLDivElement | null = null;
  #portalTargetEl: HTMLDivElement | null = null;
  #authHeaderProvider: AuthHeaderProvider | null = null;
  // This instance's own API client — created on first render so it can read
  // the `base-path` attribute, and dropped when that attribute changes.
  #api: MakeReportAPI | null = null;
  #theme: MantineThemeOverride | null = null;
  #colorScheme: MantineColorScheme | null = null;
  #headerTitle: string | null | (TextProps & { children?: ReactNode }) | undefined;
  #icon: ReactNode | null | undefined;
  #newReportButton: HostButton | undefined;
  // The template the widget shows: from `template-id`, or from the user's own
  // navigation inside the widget.
  #currentTemplateId: string | null = null;
  // The template App was mounted with, and a counter that remounts App.
  #mountedTemplateId: string | null = null;
  #revision = 0;
  // Stable across renders: the context value must not change identity.
  #hostEvents = createHostEvents(this, (templateId) => {
    this.#currentTemplateId = templateId;
  });
  #backButton: HostButton | undefined;
  #downloadPdfButton: HostButton | undefined;
  #saveButton: HostButton | undefined;
  #defaultPanelsCollapsed: PanelsCollapsed | undefined;
  #styles: Partial<Record<Part, CSSProperties>> | null | undefined;
  #classNames: Partial<Record<Part, string>> | null | undefined;
  #locale: string | null = null;
  #labels: Partial<MakeReportLabels> | null = null;

  get authHeaderProvider(): AuthHeaderProvider | null {
    return this.#authHeaderProvider;
  }

  // Deliberately a property, not an HTML attribute — attributes are
  // string-only, and the provider must be a live function reference. Scoped
  // to this element's own API client, so several designers on one page can
  // authenticate independently.
  set authHeaderProvider(fn: AuthHeaderProvider | null) {
    this.#authHeaderProvider = fn;
    this.#api?.setAuthHeaderProvider(fn);
  }

  get theme(): MantineThemeOverride | null {
    return this.#theme;
  }

  // Deliberately a property, not an HTML attribute — a theme override is a
  // rich object, not a string. Triggers a re-render like
  // `attributeChangedCallback` does for `template-id`.
  set theme(value: MantineThemeOverride | null) {
    this.#theme = value;
    if (this.#root) this.#render();
  }

  get colorScheme(): MantineColorScheme | null {
    return this.#colorScheme;
  }

  // Deliberately a property, not an HTML attribute, for the same reason as
  // `theme`. Not inferred from the host page — the widget mounts its own
  // separate React root (see class doc comment), so it has no way to read
  // the host's `MantineProvider` state via context. Pass your host app's
  // current color scheme here (e.g. from `useMantineColorScheme()`) to keep
  // the widget in sync; omit for the widget's own default (`"light"`).
  set colorScheme(value: MantineColorScheme | null) {
    this.#colorScheme = value;
    if (this.#root) this.#render();
  }

  // Named `headerTitle`, not `title` — `title` is a native `HTMLElement`
  // property (tooltip text, typed `string`) that a `string | null |
  // undefined` accessor can't override without breaking the base type.
  get headerTitle(): string | null | (TextProps & { children?: ReactNode }) | undefined {
    return this.#headerTitle;
  }

  set headerTitle(value: string | null | (TextProps & { children?: ReactNode }) | undefined) {
    this.#headerTitle = value;
    if (this.#root) this.#render();
  }

  get icon(): ReactNode | null | undefined {
    return this.#icon;
  }

  set icon(value: ReactNode | null | undefined) {
    this.#icon = value;
    if (this.#root) this.#render();
  }

  get newReportButton(): HostButton | undefined {
    return this.#newReportButton;
  }

  set newReportButton(value: HostButton | undefined) {
    this.#newReportButton = value;
    if (this.#root) this.#render();
  }

  get backButton(): HostButton | undefined {
    return this.#backButton;
  }

  set backButton(value: HostButton | undefined) {
    this.#backButton = value;
    if (this.#root) this.#render();
  }

  get downloadPdfButton(): HostButton | undefined {
    return this.#downloadPdfButton;
  }

  set downloadPdfButton(value: HostButton | undefined) {
    this.#downloadPdfButton = value;
    if (this.#root) this.#render();
  }

  get saveButton(): HostButton | undefined {
    return this.#saveButton;
  }

  set saveButton(value: HostButton | undefined) {
    this.#saveButton = value;
    if (this.#root) this.#render();
  }

  get defaultPanelsCollapsed(): PanelsCollapsed | undefined {
    return this.#defaultPanelsCollapsed;
  }

  set defaultPanelsCollapsed(value: PanelsCollapsed | undefined) {
    this.#defaultPanelsCollapsed = value;
    if (this.#root) this.#render();
  }

  get styles(): Partial<Record<Part, CSSProperties>> | null | undefined {
    return this.#styles;
  }

  set styles(value: Partial<Record<Part, CSSProperties>> | null | undefined) {
    this.#styles = value;
    if (this.#root) this.#render();
  }

  get classNames(): Partial<Record<Part, string>> | null | undefined {
    return this.#classNames;
  }

  set classNames(value: Partial<Record<Part, string>> | null | undefined) {
    this.#classNames = value;
    if (this.#root) this.#render();
  }

  get locale(): string | null {
    return this.#locale;
  }

  set locale(value: string | null) {
    this.#locale = value;
    if (this.#root) this.#render();
  }

  get labels(): Partial<MakeReportLabels> | null {
    return this.#labels;
  }

  set labels(value: Partial<MakeReportLabels> | null) {
    this.#labels = value;
    if (this.#root) this.#render();
  }

  connectedCallback() {
    if (this.#root) return; // re-insertion after a disconnect; ignore

    // Custom elements default to `display: inline`, which ignores the
    // `height` a consumer sets via the `style` prop (see MakeReportDesigner's
    // `style` prop) — silently collapsing this element to its content size
    // instead of the box the consumer asked for. Default to block only when
    // the consumer hasn't already picked a display themselves.
    if (!this.style.display) this.style.display = "block";

    const mountEl = this.#createScopeElement();
    mountEl.style.height = "100%";
    this.appendChild(mountEl);
    this.#mountEl = mountEl;

    // The element that carries `data-mantine-color-scheme`. The postcss step
    // turns Mantine's `[data-mantine-color-scheme=…] .m_xxx` rules into
    // `[data-makereport-designer] :where([…]) .m_xxx`, so the scheme element
    // must be a *descendant* of a scope element: with both attributes on one
    // element the rules never match, and inputs lose their border. It is a
    // scope element too, because Mantine writes the scheme's variables to
    // `[data-makereport-instance=…][data-mantine-color-scheme=…]`.
    const schemeEl = this.#createScopeElement();
    schemeEl.style.height = "100%";
    mountEl.appendChild(schemeEl);
    this.#schemeEl = schemeEl;

    // Shared portal target for every Mantine Portal in this instance
    // (Modal/Popover/Select dropdown/Tooltip/Menu) — see
    // docs/adr/0009-designer-light-dom-custom-element.md.
    this.#portalEl = this.#createScopeElement();
    // The vite.widget.config.ts postcss step rewrites `html, body, #root`
    // rules (e.g. app.css's dev-mode `min-height: 100%` reset) onto
    // `[data-makereport-designer]` so they still reach this portal too (see
    // ADR 0009) — but that means any such reset also lands on this
    // element itself, giving it real box height in the *host* document's
    // normal flow even though it renders nothing but position:fixed/absolute
    // overlays. Pin it to a zero-footprint, out-of-flow box so no current or
    // future scoped reset can make it occupy layout space.
    this.#portalEl.style.position = "fixed";
    this.#portalEl.style.inset = "0";
    this.#portalEl.style.width = "0";
    this.#portalEl.style.height = "0";
    this.#portalEl.style.minHeight = "0";
    this.#portalEl.style.overflow = "visible";
    // The Portal target is an inner element (scope + scheme) nested in the
    // outer one (scope only), for the same reason as `schemeEl` above.
    this.#portalTargetEl = this.#createScopeElement();
    this.#portalEl.appendChild(this.#portalTargetEl);
    document.body.appendChild(this.#portalEl);

    this.#root = ReactDOM.createRoot(schemeEl);
    this.#render();
  }

  disconnectedCallback() {
    this.#root?.unmount();
    this.#root = null;
    this.#mountEl = null;
    this.#schemeEl = null;
    this.#portalEl?.remove();
    this.#portalEl = null;
    this.#portalTargetEl = null;
  }

  attributeChangedCallback(name: string) {
    if (name === "base-path") {
      this.#api = null;
      this.#openTemplate(this.getAttribute("template-id"));
    } else {
      const templateId = this.getAttribute("template-id");
      // A host that mirrors `makereport:template-change` into `template-id`
      // hands back what is already open: remounting would lose the editor.
      if (templateId !== this.#currentTemplateId) this.#openTemplate(templateId);
    }
    this.#render();
  }

  #createScopeElement(): HTMLDivElement {
    const el = document.createElement("div");
    el.setAttribute(SCOPE_ATTR, "");
    el.setAttribute(INSTANCE_ATTR, this.#instanceId);
    return el;
  }

  #openTemplate(templateId: string | null) {
    this.#currentTemplateId = templateId;
    this.#mountedTemplateId = templateId;
    this.#revision += 1;
  }

  // The API client for this instance. `base-path` (the exact path the Go
  // side passed to SetBasePath) overrides the page-wide default injected as
  // `window.__MAKEREPORT_BASE_PATH__`, so one page can host designers for
  // different backends.
  #getApi(): MakeReportAPI {
    if (!this.#api) {
      const basePath = this.getAttribute("base-path");
      this.#api = new MakeReportAPI(basePath === null ? undefined : apiBaseURLFor(basePath));
      this.#api.setAuthHeaderProvider(this.#authHeaderProvider);
    }
    return this.#api;
  }

  #handleSave = (template: Template) => {
    this.dispatchEvent(
      new CustomEvent("makereport:save", { detail: template, bubbles: true, composed: true }),
    );
  };

  #render() {
    if (!this.#root || !this.#portalTargetEl) return;
    const basePath = this.getAttribute("base-path");
    const api = this.#getApi();
    // The Portal override must always win over `this.#theme` regardless of
    // what the consumer's theme sets for `components.Portal` — it's what
    // makes the CSS attribute-scoping mechanism (SCOPE_ATTR) work.
    const theme: MantineThemeOverride = {
      ...this.#theme,
      components: {
        ...this.#theme?.components,
        Portal: { defaultProps: { target: this.#portalTargetEl } },
      },
    };
    // Not part of the App `key` below: switching language must not remount.
    const locale = this.#locale || "en";
    if (this.#mountEl) this.#mountEl.lang = locale;
    this.#portalTargetEl.lang = locale;
    // key forces a full App remount when the host changes template-id or
    // base-path post-mount (e.g. a consumer swaps which template a mounted widget points
    // at, or which backend).
    this.#root.render(
      <React.StrictMode>
        <DesignerMantineProvider
          theme={theme}
          // Scoped to this widget instance instead of the Mantine defaults
          // (`document.documentElement` / `:root`), which would otherwise
          // fight the host app's own top-level `MantineProvider` for the
          // same `<html>` attribute and leak this widget's CSS variables
          // onto the host page globally via a `:root { ... }` style block.
          getRootElement={() => this.#schemeEl ?? document.body}
          cssVariablesSelector={`[${INSTANCE_ATTR}="${this.#instanceId}"]`}
          colorSchemeManager={colorSchemeManager}
          colorScheme={this.#colorScheme}
        >
          <PortalColorSchemeSync portalEl={this.#portalTargetEl} />
          <ApiContext.Provider value={api}>
            <HostEventsContext.Provider value={this.#hostEvents}>
              <LabelsProvider locale={locale} labels={this.#labels}>
                <App
                  key={`${basePath ?? ""}|${this.#revision}`}
                  templateId={this.#mountedTemplateId}
                  onSave={this.#handleSave}
                  title={this.#headerTitle}
                  icon={this.#icon}
                  newReportButton={this.#newReportButton}
                  backButton={this.#backButton}
                  downloadPdfButton={this.#downloadPdfButton}
                  saveButton={this.#saveButton}
                  defaultPanelsCollapsed={this.#defaultPanelsCollapsed}
                  styles={this.#styles}
                  classNames={this.#classNames}
                />
              </LabelsProvider>
            </HostEventsContext.Provider>
          </ApiContext.Provider>
        </DesignerMantineProvider>
      </React.StrictMode>,
    );
  }
}

if (!customElements.get(TAG_NAME)) {
  customElements.define(TAG_NAME, MakeReportDesignerElement);
}
