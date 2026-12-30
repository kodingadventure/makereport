import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import App from "../app";
import { emptyConfig, type Template } from "../types";
import RawEditor from "./raw-editor";

// jsdom lacks ResizeObserver, which Mantine's ScrollArea (the editor shell) needs.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

// Older template: no layout.page / font, which the loader fills in. An editor
// opened on it must still read as unchanged.
const TEMPLATE: Template = {
  id: "t1",
  name: "Invoice",
  description: "",
  slug: "invoice",
  dataSource: { type: "", staticParams: {} },
  config: { ...emptyConfig(), rawHTML: "<p>hi</p>", layout: {} },
  createdAt: "",
  updatedAt: "",
};

function renderEditor(overrides: Partial<MakeReportAPI> = {}) {
  const onBack = vi.fn();
  const updateTemplate = vi
    .fn()
    .mockImplementation(async (_id: string, data: { config: unknown }) => ({
      ...TEMPLATE,
      config: data.config,
    }));
  const fakeApi = {
    updateTemplate,
    getTemplate: vi.fn().mockResolvedValue(TEMPLATE),
    listDataSources: vi.fn().mockResolvedValue({ names: [], params: {} }),
    listAssets: vi.fn().mockResolvedValue({ data: [], skip: 0, limit: 100 }),
    listFonts: vi.fn().mockResolvedValue([]),
    ...overrides,
  } as unknown as MakeReportAPI;
  render(
    <MantineProvider>
      <ApiContext.Provider value={fakeApi}>
        <RawEditor templateId="t1" onBack={onBack} />
      </ApiContext.Provider>
    </MantineProvider>,
  );
  return { onBack, updateTemplate };
}

async function loaded() {
  return screen.findByDisplayValue("Invoice");
}

const DISCARD_TITLE = "Discard unsaved changes?";

describe("RawEditor Back guard", () => {
  it("hands Back straight to onBack when nothing changed", async () => {
    const { onBack } = renderEditor();
    await loaded();
    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(onBack).toHaveBeenCalledTimes(1);
    expect(screen.queryByText(DISCARD_TITLE)).not.toBeInTheDocument();
  });

  it("asks before leaving with unsaved changes", async () => {
    const { onBack } = renderEditor();
    const nameInput = await loaded();
    fireEvent.change(nameInput, { target: { value: "Invoice 2" } });

    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(await screen.findByText(DISCARD_TITLE)).toBeInTheDocument();
    expect(onBack).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Keep Editing" }));
    await waitFor(() => expect(screen.queryByText(DISCARD_TITLE)).not.toBeInTheDocument());
    expect(onBack).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    fireEvent.click(await screen.findByRole("button", { name: "Discard Changes" }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });

  it("is clean again once an edit is reverted", async () => {
    const { onBack } = renderEditor();
    const nameInput = await loaded();
    fireEvent.change(nameInput, { target: { value: "Invoice 2" } });
    fireEvent.change(nameInput, { target: { value: "Invoice" } });

    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(onBack).toHaveBeenCalledTimes(1);
    expect(screen.queryByText(DISCARD_TITLE)).not.toBeInTheDocument();
  });
});

describe("New Report while the editor is open", () => {
  it("asks before discarding unsaved changes", async () => {
    const fakeApi = {
      getTemplate: vi.fn().mockResolvedValue(TEMPLATE),
      listDataSources: vi.fn().mockResolvedValue({ names: [], params: {} }),
      listAssets: vi.fn().mockResolvedValue({ data: [], skip: 0, limit: 100 }),
      listFonts: vi.fn().mockResolvedValue([]),
    } as unknown as MakeReportAPI;
    render(
      <MantineProvider>
        <ApiContext.Provider value={fakeApi}>
          <App templateId="t1" />
        </ApiContext.Provider>
      </MantineProvider>,
    );
    fireEvent.change(await loaded(), { target: { value: "Invoice 2" } });

    fireEvent.click(screen.getByRole("button", { name: "New Report" }));
    fireEvent.click(await screen.findByRole("button", { name: "Keep Editing" }));
    expect(screen.getByDisplayValue("Invoice 2")).toBeInTheDocument();
    await waitFor(() => expect(screen.queryByText(DISCARD_TITLE)).not.toBeInTheDocument());

    fireEvent.click(screen.getByRole("button", { name: "New Report" }));
    fireEvent.click(await screen.findByRole("button", { name: "Discard Changes" }));
    expect(await screen.findByRole("button", { name: /^Create/ })).toBeInTheDocument();
    expect(screen.queryByDisplayValue("Invoice 2")).not.toBeInTheDocument();
  });
});

describe("RawEditor built-in styles switch", () => {
  it("turning the switch off saves layout.disableBuiltInStyles as true", async () => {
    const { updateTemplate } = renderEditor();
    await loaded();
    const toggle = screen.getByRole("switch", { name: /^Built-in styles/ });
    expect(toggle).toBeChecked();

    fireEvent.click(toggle);
    expect(toggle).not.toBeChecked();

    fireEvent.click(screen.getByRole("button", { name: "Save Report" }));
    await waitFor(() => expect(updateTemplate).toHaveBeenCalledTimes(1));
    const saved = updateTemplate.mock.calls[0][1] as {
      config: { layout: { disableBuiltInStyles?: boolean } };
    };
    expect(saved.config.layout.disableBuiltInStyles).toBe(true);
  });
});

describe("RawEditor save state", () => {
  it("goes from blank to unsaved to saved, and back to saved after a revert", async () => {
    const { updateTemplate } = renderEditor();
    const nameInput = await loaded();
    const status = screen.getByRole("status");
    expect(status).toBeEmptyDOMElement();

    fireEvent.change(nameInput, { target: { value: "Invoice 2" } });
    expect(status).toHaveTextContent("Unsaved changes");

    fireEvent.click(screen.getByRole("button", { name: "Save Report" }));
    await waitFor(() => expect(status).toHaveTextContent("Saved"));
    expect(updateTemplate).toHaveBeenCalledTimes(1);

    fireEvent.change(nameInput, { target: { value: "Invoice 3" } });
    expect(status).toHaveTextContent("Unsaved changes");
    fireEvent.change(nameInput, { target: { value: "Invoice 2" } });
    expect(status).toHaveTextContent("Saved");
  });
});

describe("RawEditor error alert", () => {
  it.each([
    ["Preview", () => screen.getByRole("tab", { name: "Preview" })],
    ["PDF", () => screen.getByRole("button", { name: "Download PDF" })],
  ])("closes a %s error", async (_name, trigger) => {
    const fail = vi.fn().mockRejectedValue(new Error("boom"));
    renderEditor({ renderPreview: fail, renderPDF: fail });
    await loaded();

    fireEvent.click(trigger());
    const alert = await screen.findByRole("alert");
    fireEvent.click(alert.querySelector("button")!);

    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});

describe("RawEditor required field messages", () => {
  const save = () => fireEvent.click(screen.getByRole("button", { name: "Save Report" }));

  it("drops the name message once a name is typed, until the next Save", async () => {
    const { updateTemplate } = renderEditor();
    const nameInput = await loaded();
    fireEvent.change(nameInput, { target: { value: " " } });
    save();
    expect(await screen.findByText("Report name is required")).toBeInTheDocument();

    // Another field does not clear it, and neither does a blank name.
    fireEvent.change(screen.getByRole("textbox", { name: /^Description/ }), {
      target: { value: "x" },
    });
    fireEvent.change(nameInput, { target: { value: "  " } });
    expect(screen.getByText("Report name is required")).toBeInTheDocument();

    fireEvent.change(nameInput, { target: { value: "A" } });
    expect(screen.queryByText("Report name is required")).not.toBeInTheDocument();
    fireEvent.change(nameInput, { target: { value: "" } });
    expect(screen.queryByText("Report name is required")).not.toBeInTheDocument();

    save();
    expect(await screen.findByText("Report name is required")).toBeInTheDocument();
    expect(updateTemplate).not.toHaveBeenCalled();
  });

  it("drops the HTML message once the template is written", async () => {
    const { updateTemplate } = renderEditor({
      getTemplate: vi.fn().mockResolvedValue({
        ...TEMPLATE,
        config: { ...TEMPLATE.config, rawHTML: "" },
      }),
      listAssets: vi.fn().mockResolvedValue({
        data: [{ id: "logo", filename: "logo.png", contentType: "image/png", size: 1 }],
        skip: 0,
        limit: 100,
      }),
      assetContentUrl: vi.fn().mockReturnValue("logo.png"),
    } as Partial<MakeReportAPI>);
    const nameInput = await loaded();
    save();
    expect(await screen.findByText("HTML template is required")).toBeInTheDocument();

    fireEvent.change(nameInput, { target: { value: "Invoice 2" } });
    expect(screen.getByText("HTML template is required")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("tab", { name: "Assets" }));
    fireEvent.click(await screen.findByRole("button", { name: "Insert" }));
    await waitFor(() =>
      expect(screen.queryByText("HTML template is required")).not.toBeInTheDocument(),
    );
    expect(updateTemplate).not.toHaveBeenCalled();
  });

  it("keeps a failed save message while the fields are edited", async () => {
    renderEditor({ updateTemplate: vi.fn().mockRejectedValue(new Error("boom")) });
    const nameInput = await loaded();
    save();
    const alert = await screen.findByRole("alert");
    const message = alert.textContent;

    fireEvent.change(nameInput, { target: { value: "Invoice 2" } });
    expect(screen.getByRole("alert")).toHaveTextContent(message!);
  });
});

describe("RawEditor sample parameters", () => {
  const WITH_SOURCE: Template = {
    ...TEMPLATE,
    dataSource: { type: "orders", staticParams: {} },
  };
  const renderWithSource = () =>
    renderEditor({
      getTemplate: vi.fn().mockResolvedValue(WITH_SOURCE),
      listDataSources: vi.fn().mockResolvedValue({ names: ["orders"], params: {} }),
      testDataSource: vi.fn().mockResolvedValue({ success: true, schemaTree: [] }),
    });
  // By label, not by role: role queries over the whole editor are slow enough to
  // time this test out on a busy machine.
  const value = () => screen.getByLabelText("Value", { selector: "input" });
  const panelButton = (name: string) => fireEvent.click(screen.getByLabelText(name));
  const click = (text: string) => fireEvent.click(screen.getByText(text));

  it("has no field without a data source", async () => {
    renderEditor();
    await loaded();
    expect(screen.queryByText("Sample parameters")).not.toBeInTheDocument();
  });

  it("keeps a wrong draft over a folded panel and holds Save until it is fixed", async () => {
    const { updateTemplate } = renderWithSource();
    await loaded();
    click("Add parameter");
    fireEvent.change(screen.getByLabelText("Name", { selector: "input" }), {
      target: { value: "id" },
    });
    fireEvent.click(screen.getByLabelText("Type", { selector: "input" }));
    click("Number");
    fireEvent.change(value(), { target: { value: "seven" } });
    fireEvent.blur(value());

    panelButton("Hide Report Details");
    expect(screen.queryByLabelText("Value")).not.toBeInTheDocument();
    panelButton("Show Report Details");
    expect(value()).toHaveValue("seven");

    click("Save Report");
    expect(
      await screen.findByText("Fix the sample parameters before you save."),
    ).toBeInTheDocument();
    expect(updateTemplate).not.toHaveBeenCalled();

    fireEvent.change(value(), { target: { value: "7" } });
    expect(
      screen.queryByText("Fix the sample parameters before you save."),
    ).not.toBeInTheDocument();
    fireEvent.blur(value());
    click("Save Report");
    await waitFor(() => expect(updateTemplate).toHaveBeenCalledTimes(1));
    expect(updateTemplate.mock.calls[0][1]).toMatchObject({
      config: { sampleParams: { id: 7 } },
    });
  });
});
