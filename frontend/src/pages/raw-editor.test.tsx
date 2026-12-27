import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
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

function renderEditor() {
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
    listDataSources: vi.fn().mockResolvedValue([]),
    listAssets: vi.fn().mockResolvedValue({ data: [], skip: 0, limit: 100 }),
    listFonts: vi.fn().mockResolvedValue([]),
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
