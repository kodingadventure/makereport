import { within } from "@testing-library/react";
import { act } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { MantineColorScheme, MantineProviderProps, MantineThemeOverride } from "@mantine/core";

const themeCapture = vi.hoisted(() => ({
  theme: null as MantineThemeOverride | null,
  defaultColorScheme: null as MantineColorScheme | null,
  forceColorScheme: undefined as "light" | "dark" | undefined,
  cssVariablesSelector: null as string | undefined | null,
  rootElement: null as Element | null,
}));

vi.mock("@mantine/core", async () => {
  const actual = await vi.importActual<typeof import("@mantine/core")>("@mantine/core");
  return {
    ...actual,
    MantineProvider: (props: MantineProviderProps) => {
      themeCapture.theme = props.theme ?? null;
      themeCapture.defaultColorScheme = props.defaultColorScheme ?? null;
      themeCapture.forceColorScheme = props.forceColorScheme;
      themeCapture.cssVariablesSelector = props.cssVariablesSelector;
      themeCapture.rootElement = props.getRootElement?.() ?? null;
      return <actual.MantineProvider {...props} />;
    },
  };
});

import "./widget-entry";

type ThemedElement = HTMLElement & {
  theme?: MantineThemeOverride | null;
  colorScheme?: MantineColorScheme | null;
  labels?: Record<string, string> | null;
  locale?: string | null;
  newReportButton?: unknown;
};

describe("MakeReportDesignerElement theme passthrough", () => {
  let el: ThemedElement;

  beforeEach(() => {
    el = document.createElement("makereport-designer") as ThemedElement;
    act(() => {
      document.body.appendChild(el);
    });
  });

  afterEach(() => {
    act(() => {
      el.remove();
    });
  });

  it("propagates the consumer's theme to the internal MantineProvider", () => {
    act(() => {
      el.theme = { primaryColor: "pink" };
    });

    expect(themeCapture.theme?.primaryColor).toBe("pink");
  });

  it("always uses the widget's own scoped Portal target, even if the consumer theme sets one", () => {
    const consumerPortalTarget = document.createElement("div");

    act(() => {
      el.theme = {
        primaryColor: "pink",
        components: { Portal: { defaultProps: { target: consumerPortalTarget } } },
      };
    });

    const portalTarget = themeCapture.theme?.components?.Portal?.defaultProps?.target as
      HTMLElement | undefined;
    expect(portalTarget).not.toBe(consumerPortalTarget);
    expect(portalTarget?.getAttribute("data-makereport-designer")).toBe("");
  });

  it("nests the Portal target inside another scope element so scheme-keyed rules match", () => {
    const portalTarget = themeCapture.theme?.components?.Portal?.defaultProps?.target as
      HTMLElement | undefined;
    const outer = portalTarget?.parentElement;
    expect(outer?.getAttribute("data-makereport-designer")).toBe("");
    expect(portalTarget?.getAttribute("data-mantine-color-scheme")).toBeTruthy();
  });

  it("nests the color scheme element inside a scope element so scheme-keyed rules match", () => {
    const root = themeCapture.rootElement;
    expect(root?.getAttribute("data-mantine-color-scheme")).toBe("light");
    expect(root?.getAttribute("data-makereport-designer")).toBe("");
    expect(root?.parentElement?.getAttribute("data-makereport-designer")).toBe("");
  });

  it("defaults to light and never scopes to document.documentElement or :root", () => {
    act(() => {
      el.theme = { primaryColor: "pink" };
    });

    expect(themeCapture.defaultColorScheme).toBe("light");
    expect(themeCapture.forceColorScheme).toBeUndefined();
    expect(themeCapture.rootElement).not.toBe(document.documentElement);
    expect(themeCapture.rootElement?.getAttribute("data-makereport-designer")).toBe("");
    expect(themeCapture.cssVariablesSelector).toBe("[data-makereport-designer]");
  });

  it("forces the requested light/dark scheme, scoped to the widget's own root element", () => {
    act(() => {
      el.colorScheme = "dark";
    });

    expect(themeCapture.forceColorScheme).toBe("dark");
    expect(themeCapture.rootElement?.getAttribute("data-makereport-designer")).toBe("");
    expect(themeCapture.rootElement).not.toBe(document.documentElement);
  });

  it("does not force a scheme for 'auto', letting the system preference apply", () => {
    act(() => {
      el.colorScheme = "auto";
    });

    expect(themeCapture.forceColorScheme).toBeUndefined();
    expect(themeCapture.defaultColorScheme).toBe("auto");
  });
});

describe("MakeReportDesignerElement labels", () => {
  let el: ThemedElement;

  const newReportButton = () => within(el).getByRole("button", { name: /New Report|Baru|Tutup/ });

  beforeEach(() => {
    el = document.createElement("makereport-designer") as ThemedElement;
    act(() => {
      document.body.appendChild(el);
    });
  });

  afterEach(() => {
    act(() => {
      el.remove();
    });
  });

  it("renders English by default and sets lang on the mount element", () => {
    expect(newReportButton()).toHaveTextContent("New Report");
    expect(el.querySelector("[data-makereport-designer]")?.getAttribute("lang")).toBe("en");
  });

  it("swaps labels after mount without remounting", () => {
    const before = newReportButton();
    act(() => {
      el.labels = { "app.newReport": "Baru" };
    });
    const after = newReportButton();
    expect(after).toBe(before);
    expect(after).toHaveTextContent("Baru");
  });

  it("sets lang from locale without remounting", () => {
    const before = newReportButton();
    act(() => {
      el.locale = "id";
    });
    expect(el.querySelector("[data-makereport-designer]")?.getAttribute("lang")).toBe("id");
    expect(newReportButton()).toBe(before);
  });

  it("lets a host button prop win over labels", () => {
    act(() => {
      el.labels = { "app.newReport": "Baru" };
      el.newReportButton = { children: "Tutup" };
    });
    expect(newReportButton()).toHaveTextContent("Tutup");
  });
});
