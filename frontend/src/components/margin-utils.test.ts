import { describe, expect, it } from "vitest";
import {
  convertMarginUnit,
  defaultHeaderFooterMargin,
  expressMarginInUnitOf,
  isUniform,
  parseMarginShorthand,
  serializeMargin,
  shouldWarnAboutVerticalOverflow,
} from "./margin-utils";

describe("parseMarginShorthand", () => {
  it("parses a single value as uniform on all sides", () => {
    expect(parseMarginShorthand("20mm")).toEqual({
      top: 20,
      right: 20,
      bottom: 20,
      left: 20,
      unit: "mm",
    });
  });

  it("parses two values as vertical/horizontal", () => {
    expect(parseMarginShorthand("20mm 15mm")).toEqual({
      top: 20,
      right: 15,
      bottom: 20,
      left: 15,
      unit: "mm",
    });
  });

  it("parses three values as top/horizontal/bottom", () => {
    expect(parseMarginShorthand("10mm 15mm 20mm")).toEqual({
      top: 10,
      right: 15,
      bottom: 20,
      left: 15,
      unit: "mm",
    });
  });

  it("parses four values as top/right/bottom/left", () => {
    expect(parseMarginShorthand("10mm 15mm 20mm 25mm")).toEqual({
      top: 10,
      right: 15,
      bottom: 20,
      left: 25,
      unit: "mm",
    });
  });

  it("reads mixed units in the first one", () => {
    expect(parseMarginShorthand("1in 12.7mm")).toEqual({
      top: 1,
      right: 0.5,
      bottom: 1,
      left: 0.5,
      unit: "in",
    });
  });

  it("defaults to mm when no unit is present", () => {
    expect(parseMarginShorthand("0")).toEqual({ top: 0, right: 0, bottom: 0, left: 0, unit: "mm" });
  });

  it("falls back to zero uniform margin for empty input", () => {
    expect(parseMarginShorthand("")).toEqual({ top: 0, right: 0, bottom: 0, left: 0, unit: "mm" });
    expect(parseMarginShorthand(undefined)).toEqual({
      top: 0,
      right: 0,
      bottom: 0,
      left: 0,
      unit: "mm",
    });
  });

  it("falls back to zero uniform margin for unparseable input", () => {
    expect(parseMarginShorthand("not a margin")).toEqual({
      top: 0,
      right: 0,
      bottom: 0,
      left: 0,
      unit: "mm",
    });
    expect(parseMarginShorthand("1mm 2mm 3mm 4mm 5mm")).toEqual({
      top: 0,
      right: 0,
      bottom: 0,
      left: 0,
      unit: "mm",
    });
  });
});

describe("serializeMargin", () => {
  it("collapses to one value when all sides are equal", () => {
    expect(serializeMargin({ top: 20, right: 20, bottom: 20, left: 20, unit: "mm" })).toBe("20mm");
  });

  it("collapses to two values when vertical and horizontal pairs match", () => {
    expect(serializeMargin({ top: 20, right: 15, bottom: 20, left: 15, unit: "mm" })).toBe(
      "20mm 15mm",
    );
  });

  it("collapses to three values when only left/right match", () => {
    expect(serializeMargin({ top: 10, right: 15, bottom: 20, left: 15, unit: "mm" })).toBe(
      "10mm 15mm 20mm",
    );
  });

  it("uses four values when no sides match", () => {
    expect(serializeMargin({ top: 10, right: 15, bottom: 20, left: 25, unit: "mm" })).toBe(
      "10mm 15mm 20mm 25mm",
    );
  });

  it("round-trips through parseMarginShorthand", () => {
    const original = "10mm 15mm 20mm 25mm";
    expect(serializeMargin(parseMarginShorthand(original))).toBe(original);
  });
});

describe("convertMarginUnit", () => {
  it("returns the same sides when the unit is unchanged", () => {
    const sides = { top: 20, right: 15, bottom: 20, left: 15, unit: "mm" as const };
    expect(convertMarginUnit(sides, "mm")).toEqual(sides);
  });

  it("converts mm to in using 96px/in and 96/25.4 px/mm", () => {
    const sides = { top: 25.4, right: 25.4, bottom: 25.4, left: 25.4, unit: "mm" as const };
    expect(convertMarginUnit(sides, "in")).toEqual({
      top: 1,
      right: 1,
      bottom: 1,
      left: 1,
      unit: "in",
    });
  });

  it("converts in to px", () => {
    const sides = { top: 1, right: 1, bottom: 1, left: 1, unit: "in" as const };
    expect(convertMarginUnit(sides, "px")).toEqual({
      top: 96,
      right: 96,
      bottom: 96,
      left: 96,
      unit: "px",
    });
  });
});

describe("isUniform", () => {
  it("returns true when all sides are equal", () => {
    expect(isUniform({ top: 5, right: 5, bottom: 5, left: 5, unit: "mm" })).toBe(true);
  });

  it("returns false when any side differs", () => {
    expect(isUniform({ top: 5, right: 5, bottom: 5, left: 4, unit: "mm" })).toBe(false);
  });
});

describe("defaultHeaderFooterMargin", () => {
  it("drops the vertical sides of a uniform margin", () => {
    expect(defaultHeaderFooterMargin("20mm")).toBe("0mm 20mm");
  });

  it("keeps left and right of a four-value margin", () => {
    expect(defaultHeaderFooterMargin("10mm 15mm 20mm 25mm")).toBe("0mm 15mm 0mm 25mm");
  });

  it("does not trigger the vertical overflow warning", () => {
    for (const pageMargin of ["20mm 15mm", "10mm 15mm 20mm 25mm"]) {
      const margin = defaultHeaderFooterMargin(pageMargin);
      expect(shouldWarnAboutVerticalOverflow(margin, pageMargin, "top")).toBe(false);
      expect(shouldWarnAboutVerticalOverflow(margin, pageMargin, "bottom")).toBe(false);
    }
  });
});

describe("shouldWarnAboutVerticalOverflow", () => {
  it("does not warn without an override", () => {
    expect(shouldWarnAboutVerticalOverflow(undefined, "20mm 15mm", "top")).toBe(false);
    expect(shouldWarnAboutVerticalOverflow("", "20mm 15mm", "top")).toBe(false);
  });

  it("does not warn for zero or small vertical padding", () => {
    expect(shouldWarnAboutVerticalOverflow("0 10mm", "20mm 15mm", "top")).toBe(false);
    expect(shouldWarnAboutVerticalOverflow("5mm 10mm", "20mm 15mm", "top")).toBe(false);
  });

  it("warns when top + bottom padding consumes most of the strip", () => {
    expect(shouldWarnAboutVerticalOverflow("7mm 10mm", "20mm 15mm", "top")).toBe(true);
    expect(shouldWarnAboutVerticalOverflow("10mm", "20mm 15mm", "top")).toBe(true);
  });

  it("warns when padding exceeds the strip", () => {
    expect(shouldWarnAboutVerticalOverflow("30mm", "20mm 15mm", "bottom")).toBe(true);
  });

  it("compares a header against the top margin and a footer against the bottom", () => {
    expect(shouldWarnAboutVerticalOverflow("7mm", "10mm 15mm 30mm", "top")).toBe(true);
    expect(shouldWarnAboutVerticalOverflow("7mm", "10mm 15mm 30mm", "bottom")).toBe(false);
  });

  it("converts units before comparing", () => {
    expect(shouldWarnAboutVerticalOverflow("0.5cm 1cm", "20mm", "top")).toBe(false);
    expect(shouldWarnAboutVerticalOverflow("1cm 1cm", "20mm", "top")).toBe(true);
  });
});

describe("expressMarginInUnitOf", () => {
  it("converts to the unit of the reference margin", () => {
    expect(expressMarginInUnitOf("20mm 15mm", "1cm")).toBe("2cm 1.5cm");
  });

  it("keeps the margin when units already match", () => {
    expect(expressMarginInUnitOf("20mm 15mm", "5mm")).toBe("20mm 15mm");
  });

  it("keeps the margin when there is no reference", () => {
    expect(expressMarginInUnitOf("20mm 15mm", undefined)).toBe("20mm 15mm");
    expect(expressMarginInUnitOf("20mm 15mm", "")).toBe("20mm 15mm");
  });
});

describe("parseMarginShorthand units", () => {
  it("reads units whatever their case", () => {
    expect(parseMarginShorthand("1IN 1in")).toMatchObject({ top: 1, unit: "in" });
  });

  it("reads pt, pc and Q as mm", () => {
    expect(parseMarginShorthand("72pt")).toMatchObject({ top: 25.4, unit: "mm" });
    expect(parseMarginShorthand("6pc")).toMatchObject({ top: 25.4, unit: "mm" });
    expect(parseMarginShorthand("40Q")).toMatchObject({ top: 10, unit: "mm" });
  });
});
