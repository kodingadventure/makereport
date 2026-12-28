// CSS margin shorthand parsing/serialization for the 4-sided page-margin editor.
// The underlying PageSettings.Margin field stays a single CSS-shorthand string;
// these helpers convert it to/from per-side numeric values for the UI.

export type MarginUnit = "mm" | "cm" | "in" | "px";

export const MARGIN_UNITS: MarginUnit[] = ["mm", "cm", "in", "px"];

export interface MarginSides {
  top: number;
  right: number;
  bottom: number;
  left: number;
  unit: MarginUnit;
}

// The margin in effect when none is stored. Must match the fallback in
// internal/renderer/css.go's pageCSS.
export const DEFAULT_PAGE_MARGIN = "20mm 15mm";

// Enough decimals that converting to another unit and back shows the same number.
const UNIT_DECIMALS: Record<MarginUnit, number> = { mm: 2, cm: 3, in: 4, px: 2 };

const PX_PER_UNIT: Record<MarginUnit, number> = {
  mm: 96 / 25.4,
  cm: 96 / 2.54,
  in: 96,
  px: 1,
};

// CSS units that are read but not offered in the Unit select; shown as mm.
const PX_PER_OTHER_UNIT: Record<string, number> = { pt: 96 / 72, pc: 16, q: 96 / 101.6 };

export function roundToUnit(n: number, unit: MarginUnit): number {
  const scale = 10 ** UNIT_DECIMALS[unit];
  return Math.round(n * scale) / scale;
}

export function convertLength(n: number, from: MarginUnit, to: MarginUnit): number {
  if (from === to) return n;
  return roundToUnit((n * PX_PER_UNIT[from]) / PX_PER_UNIT[to], to);
}

// Reads a number with a CSS unit, whatever its case. pt, pc and Q come back in
// mm; any other unit is returned as null.
export function readLength(num: number, unit: string): { num: number; unit: MarginUnit } | null {
  const lower = unit.toLowerCase();
  if (MARGIN_UNITS.includes(lower as MarginUnit)) return { num, unit: lower as MarginUnit };
  const px = PX_PER_OTHER_UNIT[lower];
  if (!px) return null;
  return { num: roundToUnit((num * px) / PX_PER_UNIT.mm, "mm"), unit: "mm" };
}

const ZERO_MARGIN: MarginSides = { top: 0, right: 0, bottom: 0, left: 0, unit: "mm" };

const TOKEN_RE = /^(-?\d*\.?\d+)([a-z]*)$/i;

export function parseMarginShorthand(value?: string): MarginSides {
  if (!value || !value.trim()) return { ...ZERO_MARGIN };

  const tokens = value.trim().split(/\s+/);
  if (tokens.length < 1 || tokens.length > 4) return { ...ZERO_MARGIN };

  const parsedTokens = tokens.map((t) => {
    const m = TOKEN_RE.exec(t);
    if (!m) return null;
    return { num: parseFloat(m[1]), unit: m[2] };
  });
  if (parsedTokens.some((t) => t === null)) return { ...ZERO_MARGIN };

  // Sides in different units ("1in 10mm") are shown in the first one.
  const found = parsedTokens.find((t) => t!.unit)?.unit ?? "";
  const unit: MarginUnit = readLength(0, found)?.unit ?? "mm";

  const nums = parsedTokens.map((t) => {
    const length = readLength(t!.num, t!.unit || found);
    return length ? convertLength(length.num, length.unit, unit) : t!.num;
  });
  let top: number, right: number, bottom: number, left: number;
  switch (nums.length) {
    case 1:
      top = right = bottom = left = nums[0];
      break;
    case 2:
      top = bottom = nums[0];
      right = left = nums[1];
      break;
    case 3:
      top = nums[0];
      right = left = nums[1];
      bottom = nums[2];
      break;
    default:
      [top, right, bottom, left] = nums;
      break;
  }

  return { top, right, bottom, left, unit };
}

export function serializeMargin(sides: MarginSides): string {
  const { top, right, bottom, left, unit } = sides;
  const fmt = (n: number) => `${roundToUnit(n, unit)}${unit}`;

  if (top === right && right === bottom && bottom === left) return fmt(top);
  if (top === bottom && right === left) return `${fmt(top)} ${fmt(right)}`;
  if (right === left) return `${fmt(top)} ${fmt(right)} ${fmt(bottom)}`;
  return `${fmt(top)} ${fmt(right)} ${fmt(bottom)} ${fmt(left)}`;
}

export function convertMarginUnit(sides: MarginSides, unit: MarginUnit): MarginSides {
  if (sides.unit === unit) return sides;
  const convert = (n: number) => convertLength(n, sides.unit, unit);
  return {
    top: convert(sides.top),
    right: convert(sides.right),
    bottom: convert(sides.bottom),
    left: convert(sides.left),
    unit,
  };
}

// The stored margin string rewritten in another unit. An empty margin stands
// for the default one, so switching units does not turn it into zero.
export function convertMarginShorthand(value: string | undefined, unit: MarginUnit): string {
  const sides = parseMarginShorthand(value?.trim() ? value : DEFAULT_PAGE_MARGIN);
  return serializeMargin(convertMarginUnit(sides, unit));
}

export function isUniform(sides: MarginSides): boolean {
  return sides.top === sides.right && sides.right === sides.bottom && sides.bottom === sides.left;
}

// Header/footer override that puts the content where it sits without one:
// the page margin's left and right, and no top or bottom padding.
export function defaultHeaderFooterMargin(pageMargin: string): string {
  return serializeMargin({ ...parseMarginShorthand(pageMargin), top: 0, bottom: 0 });
}

// Share of the page's top/bottom margin strip that header/footer vertical
// padding may consume before we warn. The strip's height is fixed (it cannot
// grow to fit content), so padding that eats most of it leaves little room.
const VERTICAL_OVERFLOW_RATIO = 0.65;

// Advisory heuristic: true when a header/footer override's top + bottom padding
// takes up most of the page margin strip it lives in (the page's top margin
// for a header, bottom margin for a footer). Cannot know the rendered content
// height, so this only catches the common mistake of padding close to or
// beyond the strip.
export function shouldWarnAboutVerticalOverflow(
  margin: string | undefined,
  pageMargin: string,
  edge: "top" | "bottom",
): boolean {
  if (!margin || !margin.trim()) return false;

  const page = parseMarginShorthand(pageMargin);
  const override = convertMarginUnit(parseMarginShorthand(margin), page.unit);

  const padding = override.top + override.bottom;
  if (padding <= 0) return false;

  return padding > page[edge] * VERTICAL_OVERFLOW_RATIO;
}

// Re-expresses `margin` in the unit `reference` is written in, so two margins
// can be compared number to number. Returns `margin` unchanged when
// `reference` is empty.
export function expressMarginInUnitOf(margin: string, reference?: string): string {
  if (!reference || !reference.trim()) return margin;
  const { unit } = parseMarginShorthand(reference);
  return serializeMargin(convertMarginUnit(parseMarginShorthand(margin), unit));
}
