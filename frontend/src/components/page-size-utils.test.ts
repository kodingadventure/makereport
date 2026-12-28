import { describe, expect, it } from "vitest";
import type { MarginUnit } from "./margin-utils";
import { changePageSize, changePageUnit, dimensionIn } from "./page-size-utils";

describe("dimensionIn", () => {
  it("converts every readable unit, whatever its case", () => {
    expect(dimensionIn("8.5in", "mm")).toBe(215.9);
    expect(dimensionIn("21CM", "mm")).toBe(210);
    expect(dimensionIn("96px", "in")).toBe(1);
    expect(dimensionIn("72pt", "in")).toBe(1);
    expect(dimensionIn("6pc", "in")).toBe(1);
    expect(dimensionIn("40Q", "mm")).toBe(10);
  });

  it("rejects empty, zero, negative, unitless and unknown values", () => {
    for (const value of [undefined, "", "0mm", "-5mm", "100", "10em", "wide"]) {
      expect(dimensionIn(value, "mm")).toBe("");
    }
  });
});

describe("changePageUnit", () => {
  const page = { size: "Custom", margin: "14mm 12mm", width: "210mm", height: "297mm" };

  it("converts the margin and a custom size together", () => {
    expect(changePageUnit(page, "cm")).toEqual({
      size: "Custom",
      margin: "1.4cm 1.2cm",
      width: "21cm",
      height: "29.7cm",
    });
  });

  it.each<MarginUnit>(["cm", "in", "px"])("comes back from %s without drift", (unit) => {
    expect(changePageUnit(changePageUnit(page, unit), "mm")).toEqual(page);
  });

  it("leaves an invalid width, and the size of a named page, as they are", () => {
    expect(changePageUnit({ ...page, width: "100" }, "cm").width).toBe("100");
    expect(changePageUnit({ ...page, size: "A4" }, "cm").width).toBe("210mm");
  });

  it("converts the default margin when none is stored", () => {
    expect(changePageUnit({ size: "A4" }, "cm").margin).toBe("2cm 1.5cm");
  });
});

describe("changePageSize", () => {
  it.each([
    ["A3", "297mm", "420mm"],
    ["A4", "210mm", "297mm"],
    ["A5", "148mm", "210mm"],
    ["Letter", "215.9mm", "279.4mm"],
    ["Legal", "215.9mm", "355.6mm"],
  ])("starts a custom size from %s", (size, width, height) => {
    expect(changePageSize({ size }, "Custom")).toMatchObject({ width, height });
  });

  it("uses the page unit and swaps the sides of a landscape page", () => {
    const page = { size: "Letter", orientation: "landscape", margin: "1in" };
    expect(changePageSize(page, "Custom")).toEqual({
      ...page,
      size: "Custom",
      width: "11in",
      height: "8.5in",
    });
  });

  it("only changes the size for a named one", () => {
    const page = { size: "Custom", orientation: "landscape", width: "10cm" };
    expect(changePageSize(page, "A5")).toEqual({ ...page, size: "A5" });
  });
});
