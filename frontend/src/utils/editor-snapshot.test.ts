import { describe, expect, it } from "vitest";
import { emptyConfig } from "../types";
import { snapshotKey, type EditorSnapshot } from "./editor-snapshot";

function snapshot(overrides: Partial<EditorSnapshot> = {}): EditorSnapshot {
  return {
    name: "Invoice",
    description: "",
    slug: "invoice",
    dataSourceType: null,
    config: emptyConfig(),
    ...overrides,
  };
}

describe("snapshotKey", () => {
  it("ignores key order", () => {
    const a = snapshot();
    const b: EditorSnapshot = {
      config: {
        layout: { page: { margin: "20mm 15mm", orientation: "portrait", size: "A4" } },
        rawFooterHTML: "",
        rawHeaderHTML: "",
        rawCSS: "",
        rawHTML: "",
      },
      dataSourceType: null,
      slug: "invoice",
      description: "",
      name: "Invoice",
    };
    expect(snapshotKey(a)).toBe(snapshotKey(b));
  });

  it("treats an undefined field like a missing one", () => {
    const withUndefined = snapshot();
    withUndefined.config = {
      ...withUndefined.config,
      layout: { ...withUndefined.config.layout, font: undefined },
    };
    expect(snapshotKey(withUndefined)).toBe(snapshotKey(snapshot()));
  });

  it("differs when one character of rawHTML differs", () => {
    const a = snapshot({ config: { ...emptyConfig(), rawHTML: "<p>a</p>" } });
    const b = snapshot({ config: { ...emptyConfig(), rawHTML: "<p>b</p>" } });
    expect(snapshotKey(a)).not.toBe(snapshotKey(b));
  });

  it("differs when the data source changes", () => {
    expect(snapshotKey(snapshot({ dataSourceType: "x" }))).not.toBe(snapshotKey(snapshot()));
  });
});
