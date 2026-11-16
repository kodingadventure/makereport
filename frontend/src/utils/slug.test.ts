import { describe, expect, it } from "vitest";
import { slugify } from "./slug";

describe("slugify", () => {
  it("lowercases and hyphenates spaces", () => {
    expect(slugify("Invoice Default")).toBe("invoice-default");
  });

  it("strips non-alphanumeric characters", () => {
    expect(slugify("Invoice — Formal!")).toBe("invoice-formal");
  });

  it("collapses repeated separators", () => {
    expect(slugify("  Invoice   List  ")).toBe("invoice-list");
  });

  it("returns empty string for empty input", () => {
    expect(slugify("")).toBe("");
  });
});
