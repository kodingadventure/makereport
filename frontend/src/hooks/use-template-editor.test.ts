import { act, renderHook, waitFor } from "@testing-library/react";
import { createElement, type ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import { mergeTemplateConfig, useTemplateEditor } from "./use-template-editor";
import { emptyConfig } from "../types";
import type { DataSourceConfig, LayoutConfig, Template } from "../types";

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

async function renderTemplateEditor(dataSource: DataSourceConfig) {
  const template = { ...templateWithLayout({}), dataSource };
  const updateTemplate = vi.fn().mockResolvedValue(template);
  const renderPreview = vi.fn().mockResolvedValue({ html: "" });
  const api = {
    getTemplate: vi.fn().mockResolvedValue(template),
    updateTemplate,
    renderPreview,
  } as unknown as MakeReportAPI;
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(ApiContext.Provider, { value: api }, children);
  const { result } = renderHook(() => useTemplateEditor({ templateId: "t1", defaultTab: "code" }), {
    wrapper,
  });
  await waitFor(() => expect(result.current.loading).toBe(false));

  const save = () => act(() => result.current.handleSave());
  const select = (type: string | null) => act(() => result.current.setDataSourceType(type));
  const savedSource = () => updateTemplate.mock.lastCall?.[1].dataSource;
  return { result, renderPreview, save, select, savedSource };
}

const STORED: DataSourceConfig = { type: "a", staticParams: { id: 7 } };

describe("useTemplateEditor data source params", () => {
  it("sends the stored params back when saving an unchanged template", async () => {
    const { save, savedSource } = await renderTemplateEditor(STORED);
    await save();
    expect(savedSource()).toEqual(STORED);
  });

  it("starts another source with no params and remembers what it saved", async () => {
    const { select, save, savedSource } = await renderTemplateEditor(STORED);
    select("b");
    await save();
    expect(savedSource()).toEqual({ type: "b", staticParams: {} });

    select("a");
    await save();
    expect(savedSource()).toEqual({ type: "a", staticParams: {} });
  });

  it("brings the params back on A to B to A before a save", async () => {
    const { result, select, save, savedSource } = await renderTemplateEditor(STORED);
    select("b");
    select("a");
    expect(result.current.dirty).toBe(false);
    await save();
    expect(savedSource()).toEqual(STORED);
  });

  it("previews with the stored params", async () => {
    const { result, renderPreview } = await renderTemplateEditor(STORED);
    await act(() => result.current.handlePreview());
    expect(renderPreview.mock.lastCall?.[0].dataSource).toEqual(STORED);
  });
});

describe("useTemplateEditor load failure", () => {
  it("shows the server's message, not the Axios one", async () => {
    const failure = Object.assign(new Error("Request failed with status code 404"), {
      isAxiosError: true,
      response: { status: 404, data: { error: "template not found" } },
    });
    const api = {
      getTemplate: vi.fn().mockRejectedValue(failure),
    } as unknown as MakeReportAPI;
    const wrapper = ({ children }: { children: ReactNode }) =>
      createElement(ApiContext.Provider, { value: api }, children);
    const { result } = renderHook(
      () => useTemplateEditor({ templateId: "gone", defaultTab: "code" }),
      { wrapper },
    );

    await waitFor(() => expect(result.current.error).toBe("template not found"));
  });
});
