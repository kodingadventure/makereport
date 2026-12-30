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
    expect(themeCapture.cssVariablesSelector).toMatch(/^\[data-makereport-instance="\d+"\]$/);
    expect(themeCapture.rootElement?.matches(themeCapture.cssVariablesSelector!)).toBe(true);
  });

  it("forces the requested light/dark scheme, scoped to the widget's own root element", () => {
    act(() => {
      el.colorScheme = "dark";
    });

    expect(themeCapture.forceColorScheme).toBe("dark");
    expect(themeCapture.rootElement?.getAttribute("data-makereport-designer")).toBe("");
    expect(themeCapture.rootElement).not.toBe(document.documentElement);
  });

  it("keeps each designer's theme variables to its own elements, portal included", () => {
    const first = {
      selector: themeCapture.cssVariablesSelector!,
      root: themeCapture.rootElement!,
      portal: themeCapture.theme?.components?.Portal?.defaultProps?.target as HTMLElement,
    };
    const other = document.createElement("makereport-designer") as ThemedElement;
    act(() => {
      document.body.appendChild(other);
    });
    const otherSelector = themeCapture.cssVariablesSelector!;
    const otherPortal = themeCapture.theme?.components?.Portal?.defaultProps?.target as HTMLElement;

    expect(first.root.matches(first.selector)).toBe(true);
    expect(first.portal.matches(first.selector)).toBe(true);
    expect(first.root.matches(otherSelector)).toBe(false);
    expect(first.portal.matches(otherSelector)).toBe(false);
    expect(otherPortal.matches(otherSelector)).toBe(true);

    act(() => {
      other.remove();
    });
  });
});

describe("MakeReportDesignerElement colorScheme auto", () => {
  const originalMatchMedia = window.matchMedia;
  let systemIsDark: boolean;
  let listeners: Set<(event: MediaQueryListEvent) => void>;
  let el: ThemedElement;

  const shownScheme = () => themeCapture.rootElement?.getAttribute("data-mantine-color-scheme");
  const portalScheme = () =>
    (
      themeCapture.theme?.components?.Portal?.defaultProps?.target as HTMLElement | undefined
    )?.getAttribute("data-mantine-color-scheme");
  const setSystemDark = (dark: boolean) =>
    act(() => {
      systemIsDark = dark;
      for (const listener of listeners) listener({ matches: dark } as MediaQueryListEvent);
    });
  const mount = (colorScheme: MantineColorScheme) => {
    el = document.createElement("makereport-designer") as ThemedElement;
    el.colorScheme = colorScheme;
    act(() => {
      document.body.appendChild(el);
    });
  };

  beforeEach(() => {
    systemIsDark = true;
    listeners = new Set();
    window.matchMedia = ((query: string) => ({
      ...originalMatchMedia(query),
      get matches() {
        return query.includes("prefers-color-scheme: dark") && systemIsDark;
      },
      addEventListener: (_: string, fn: (event: MediaQueryListEvent) => void) => {
        if (query.includes("prefers-color-scheme: dark")) listeners.add(fn);
      },
      removeEventListener: (_: string, fn: (event: MediaQueryListEvent) => void) => {
        listeners.delete(fn);
      },
    })) as typeof window.matchMedia;
  });

  afterEach(() => {
    act(() => {
      el.remove();
    });
    window.matchMedia = originalMatchMedia;
  });

  it("follows the system as the first value, and when the system changes", () => {
    mount("auto");
    expect(shownScheme()).toBe("dark");
    expect(portalScheme()).toBe("dark");
    setSystemDark(false);
    expect(shownScheme()).toBe("light");
    expect(portalScheme()).toBe("light");
  });

  it.each(["light", "dark"] as const)("follows the system after a change from %s", (before) => {
    systemIsDark = before === "light";
    mount(before);
    expect(shownScheme()).toBe(before);
    act(() => {
      el.colorScheme = "auto";
    });
    expect(shownScheme()).toBe(before === "light" ? "dark" : "light");
    expect(portalScheme()).toBe(shownScheme());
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
