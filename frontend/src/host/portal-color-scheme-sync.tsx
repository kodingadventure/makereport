import { useEffect } from "react";
import { useComputedColorScheme } from "@mantine/core";

/**
 * The widget's Mantine Portal target (`#portalEl`, see ADR 0009) lives
 * outside `#schemeEl`'s subtree — appended straight to `document.body` — so
 * it never inherits the `data-mantine-color-scheme` attribute `MantineProvider`
 * writes onto `#schemeEl` via `getRootElement`. Without this, portal content
 * (Modal/Select dropdown/Tooltip/Menu) would resolve its dark/light CSS
 * variables against whatever scheme happened to be there before (or none),
 * independently of the rest of the widget. Mirrors the resolved scheme onto
 * the portal element every time it changes.
 */
export function PortalColorSchemeSync({ portalEl }: { portalEl: HTMLElement | null }) {
  const computedColorScheme = useComputedColorScheme("light", { getInitialValueInEffect: false });
  useEffect(() => {
    portalEl?.setAttribute("data-mantine-color-scheme", computedColorScheme);
  }, [computedColorScheme, portalEl]);
  return null;
}
