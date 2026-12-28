// Page width and height are stored as CSS lengths such as "210mm". These
// helpers convert them and the margin together, so the page uses one unit.

import type { PageSettings } from "../types";
import {
  MarginUnit,
  convertLength,
  convertMarginShorthand,
  parseMarginShorthand,
  readLength,
  roundToUnit,
} from "./margin-utils";

const LENGTH_RE = /^\s*(\d*\.?\d+)([a-z]+)\s*$/i;

// Portrait width and height of the named sizes.
const NAMED_SIZES: Record<string, [number, number, MarginUnit]> = {
  A3: [297, 420, "mm"],
  A4: [210, 297, "mm"],
  A5: [148, 210, "mm"],
  Letter: [8.5, 11, "in"],
  Legal: [8.5, 14, "in"],
};

export function pageUnit(page: PageSettings): MarginUnit {
  return parseMarginShorthand(page.margin).unit;
}

// The stored length in `unit`, or "" when it is not a positive size with a unit.
export function dimensionIn(value: string | undefined, unit: MarginUnit): number | "" {
  const match = LENGTH_RE.exec(value ?? "");
  const length = match && readLength(parseFloat(match[1]), match[2]);
  if (!length || length.num <= 0) return "";
  return convertLength(length.num, length.unit, unit);
}

export function formatDimension(value: number | "", unit: MarginUnit): string {
  return value === "" ? "" : `${roundToUnit(value, unit)}${unit}`;
}

// Rewrites the margin and, for a custom size, the valid width and height.
export function changePageUnit(page: PageSettings, unit: MarginUnit): PageSettings {
  const convert = (value?: string) => {
    const next = dimensionIn(value, unit);
    return next === "" ? value : formatDimension(next, unit);
  };
  const next = { ...page, margin: convertMarginShorthand(page.margin, unit) };
  if (page.size !== "Custom") return next;
  return { ...next, width: convert(page.width), height: convert(page.height) };
}

export interface PageSheet {
  size: string;
  // Absent for a custom size, which is as wide and as high as it says.
  orientation?: "portrait" | "landscape";
  // CSS lengths.
  width: string;
  height: string;
}

// The sheet the PDF prints on. Follows the page size rules of internal/renderer:
// an unknown size is A4, and so is a custom size with an invalid side.
export function pageSheet(page: PageSettings): PageSheet {
  const custom = page.size === "Custom";
  const { width = "", height = "" } = page;
  if (custom && dimensionIn(width, "mm") !== "" && dimensionIn(height, "mm") !== "") {
    return { size: "Custom", width, height };
  }
  const size = NAMED_SIZES[page.size ?? ""] ? page.size! : "A4";
  const [shortSide, longSide, unit] = NAMED_SIZES[size];
  const sides = [`${shortSide}${unit}`, `${longSide}${unit}`];
  // The fallback for a custom size is upright, whatever orientation is stored.
  const landscape = !custom && page.orientation?.toLowerCase() === "landscape";
  if (landscape) sides.reverse();
  const orientation = landscape ? "landscape" : "portrait";
  return { size, orientation, width: sides[0], height: sides[1] };
}

// A custom size starts from the size picked before it, as it is oriented.
export function changePageSize(page: PageSettings, size: string): PageSettings {
  if (size !== "Custom") return { ...page, size };
  const [shortSide, longSide, from] = NAMED_SIZES[page.size ?? ""] ?? NAMED_SIZES.A4;
  const unit = pageUnit(page);
  const [width, height] = [shortSide, longSide].map((n) =>
    formatDimension(convertLength(n, from, unit), unit),
  );
  const landscape = page.orientation === "landscape";
  return {
    ...page,
    size,
    width: landscape ? height : width,
    height: landscape ? width : height,
  };
}
