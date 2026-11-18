import { describe, expect, it } from "vitest";
import { mergeTemplateConfig } from "./use-template-editor";
import { emptyConfig } from "../types";
import type { LayoutConfig, Template } from "../types";

function templateWithLayout(layout: LayoutConfig): Template {
  return {
    id: "t1",
    name: "Invoice",
    description: "",
    slug: "",
    dataSource: { type: "", staticParams: {} },
    config: { ...emptyConfig(), layout },
    createdAt: "",
    updatedAt: "",
  };
}

// Reproduces: turn off Built-in styles (or set a header/footer margin), save,
// reopen the template. The reopened editor must show the saved values, or
// the next save silently drops them.
describe("mergeTemplateConfig", () => {
  it("keeps every saved layout field when a template is reopened", () => {
    const layout: LayoutConfig = {
      page: { size: "Letter", orientation: "landscape", margin: "10mm" },
      headerMargin: "0",
      footerMargin: "5mm 10mm",
      disableBuiltInStyles: true,
    };

    expect(mergeTemplateConfig(templateWithLayout(layout)).layout).toEqual(layout);
  });

  it("fills in the default page when a template was saved without one", () => {
    const merged = mergeTemplateConfig(templateWithLayout({ disableBuiltInStyles: true }));

    expect(merged.layout).toEqual({
      page: { size: "A4", orientation: "portrait", margin: "20mm 15mm" },
      disableBuiltInStyles: true,
    });
  });
});
