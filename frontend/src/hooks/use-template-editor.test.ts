import { act, renderHook, waitFor } from "@testing-library/react";
import { createElement, type ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import { mergeTemplateConfig, useTemplateEditor, withSampleParams } from "./use-template-editor";
import { emptyConfig } from "../types";
import type { DataSourceConfig, DeclaredParams, LayoutConfig, Template } from "../types";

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

async function renderTemplateEditor(
  dataSource: DataSourceConfig,
  sampleParams?: Record<string, unknown>,
  declaredParams?: DeclaredParams,
) {
  const base = templateWithLayout({});
  const template = { ...base, dataSource, config: { ...base.config, sampleParams } };
  const updateTemplate = vi.fn().mockResolvedValue(template);
  const renderPreview = vi.fn().mockResolvedValue({ html: "" });
  const renderPDF = vi.fn().mockRejectedValue(new Error("no PDF in jsdom"));
  const api = {
    getTemplate: vi.fn().mockResolvedValue(template),
    updateTemplate,
    renderPreview,
    renderPDF,
  } as unknown as MakeReportAPI;
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(ApiContext.Provider, { value: api }, children);
  const { result, rerender } = renderHook(
    (declared?: DeclaredParams) =>
      useTemplateEditor({ templateId: "t1", defaultTab: "code", declaredParams: declared }),
    { wrapper, initialProps: declaredParams },
  );
  await waitFor(() => expect(result.current.loading).toBe(false));

  const save = () => act(() => result.current.handleSave());
  const select = (type: string | null) => act(() => result.current.setDataSourceType(type));
  const savedSource = () => updateTemplate.mock.lastCall?.[1].dataSource;
  const savedConfig = () => updateTemplate.mock.lastCall?.[1].config;
  const setSampleParams = (params: Record<string, unknown>) =>
    act(() => result.current.setConfig((config) => withSampleParams(config, params)));
  return {
    result,
    rerender,
    renderPreview,
    renderPDF,
    save,
    select,
    savedSource,
    savedConfig,
    setSampleParams,
  };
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

describe("useTemplateEditor sample params", () => {
  const SAMPLE = { id: 9, who: "sample" };
  const MERGED = { type: "a", staticParams: { id: 9, who: "sample" } };

  it("previews, downloads and reads fields with the sample params over the stored ones", async () => {
    const { result, renderPreview, renderPDF } = await renderTemplateEditor(STORED, SAMPLE);
    expect(result.current.sourceParams).toEqual(MERGED.staticParams);
    await act(() => result.current.handlePreview());
    expect(renderPreview.mock.lastCall?.[0].dataSource).toEqual(MERGED);
    await act(() => result.current.handleGeneratePDF());
    expect(renderPDF.mock.lastCall?.[0].dataSource).toEqual(MERGED);
  });

  it("keeps them out of the saved data source", async () => {
    const { save, savedSource, savedConfig } = await renderTemplateEditor(STORED, SAMPLE);
    await save();
    expect(savedSource()).toEqual(STORED);
    expect(savedConfig().sampleParams).toEqual(SAMPLE);
  });

  it("clears them for another source and brings them back on A to B to A", async () => {
    const { result, select } = await renderTemplateEditor(STORED, SAMPLE);
    select("b");
    expect(result.current.config.sampleParams).toBeUndefined();
    expect(result.current.sourceParams).toEqual({});
    select("a");
    expect(result.current.config.sampleParams).toEqual(SAMPLE);
    expect(result.current.dirty).toBe(false);
  });

  it("brings back what was last saved", async () => {
    const { result, select, save, setSampleParams } = await renderTemplateEditor(STORED, SAMPLE);
    setSampleParams({ id: 11 });
    await save();
    select("b");
    select("a");
    expect(result.current.config.sampleParams).toEqual({ id: 11 });
    expect(result.current.dirty).toBe(false);
  });

  it.each([undefined, {}])("is not dirty with sample params %o", async (sampleParams) => {
    const { result, setSampleParams } = await renderTemplateEditor(STORED, sampleParams);
    expect(result.current.dirty).toBe(false);
    setSampleParams({});
    expect(result.current.dirty).toBe(false);
  });

  it("rebuilds the field draft on load and source change only", async () => {
    const { result, select } = await renderTemplateEditor(STORED, SAMPLE);
    const names = () => result.current.sampleParams.rows.map((row) => row.name);
    expect(names()).toEqual(["id", "who"]);
    act(() => result.current.sampleParams.addRow());
    act(() => result.current.sampleParams.setName(3, "half"));
    act(() => result.current.sampleParams.commit());
    act(() => result.current.sampleParams.addRow());
    expect(names()).toEqual(["id", "who", "half", ""]);
    expect(result.current.config.sampleParams).toEqual({ ...SAMPLE, half: "" });
    select("b");
    expect(names()).toEqual([]);
    select("a");
    expect(names()).toEqual(["id", "who"]);
  });

  it("counts a wrong draft as unsaved until it is removed", async () => {
    const { result } = await renderTemplateEditor(STORED);
    act(() => result.current.sampleParams.addRow());
    expect(result.current.dirty).toBe(false);
    act(() => result.current.sampleParams.setValue(1, "7"));
    act(() => result.current.sampleParams.commit());
    expect(result.current.dirty).toBe(true);
    act(() => result.current.sampleParams.removeRow(1));
    expect(result.current.dirty).toBe(false);
  });

  it("reloads an open Preview tab when they change", async () => {
    const { result, renderPreview, setSampleParams } = await renderTemplateEditor(STORED);
    setSampleParams({ id: 8 });
    expect(renderPreview).not.toHaveBeenCalled();

    await act(async () => result.current.handleTabChange("preview"));
    expect(renderPreview).toHaveBeenCalledTimes(1);

    setSampleParams({ id: 9 });
    expect(renderPreview).toHaveBeenCalledTimes(2);
    expect(renderPreview.mock.lastCall?.[0].dataSource.staticParams).toEqual({ id: 9 });

    setSampleParams({ id: 9 });
    expect(renderPreview).toHaveBeenCalledTimes(2);
  });
});

describe("useTemplateEditor declared params", () => {
  const DECLARED: DeclaredParams = { a: [{ name: "id", type: "number" }] };
  const SOURCE: DataSourceConfig = { type: "a", staticParams: {} };
  type Editor = Awaited<ReturnType<typeof renderTemplateEditor>>;
  const rows = ({ result }: Editor) =>
    result.current.sampleParams.rows.map(({ name, value, fixed }) => [name, value, !!fixed]);
  const type = ({ result }: Editor, id: number, value: string) => {
    act(() => result.current.sampleParams.setValue(id, value));
    act(() => result.current.sampleParams.commit());
  };

  it("does not count declarations that arrive late as a change", async () => {
    const editor = await renderTemplateEditor(SOURCE);
    editor.rerender(DECLARED);
    expect(rows(editor)).toEqual([["id", "", true]]);
    expect(editor.result.current.dirty).toBe(false);
    act(() => editor.result.current.sampleParams.commit());
    expect(editor.result.current.config.sampleParams).toBeUndefined();
    expect(editor.result.current.dirty).toBe(false);
  });

  it("drops a cleared value from the config, and the field when none is left", async () => {
    const editor = await renderTemplateEditor(SOURCE, { id: 7, who: "x" }, DECLARED);
    type(editor, 1, "");
    expect(editor.result.current.config.sampleParams).toEqual({ who: "x" });
    act(() => editor.result.current.sampleParams.removeRow(2));
    expect(editor.result.current.config.sampleParams).toBeUndefined();
    await editor.save();
    expect(editor.savedConfig().sampleParams).toBeUndefined();
  });

  it("follows the source to one without declarations and back", async () => {
    const editor = await renderTemplateEditor(SOURCE, { id: 7 }, DECLARED);
    editor.select("b");
    expect(rows(editor)).toEqual([]);
    editor.select("a");
    expect(rows(editor)).toEqual([["id", "7", true]]);
    expect(editor.result.current.dirty).toBe(false);
    editor.select(null);
    expect(rows(editor)).toEqual([]);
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
