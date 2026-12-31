import { MantineProvider } from "@mantine/core";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import { emptyConfig, type Template } from "../types";
import RawEditor from "./raw-editor";

// Where the editor says that the data source cannot be read.

// jsdom lacks ResizeObserver, which Mantine's ScrollArea (the editor shell) needs.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

const NO_VALUES = "Could not read the fields of this data source: no invoice";
const WITH_VALUES = "The data could not be read with these values. Check them. no invoice";
const NOTICE = "The data could not be read. Check Data Settings on the left.";

const failure = () => ({ response: { data: { error: "no invoice" } } });
const read = async () => ({ success: true, sampleData: {}, schemaTree: [] });
const fail = async () => {
  throw failure();
};
const ok = async () => ({ html: "<p>ok</p>", unresolvedFields: [] });
// A read of the fields that answers when `refuse` is called.
function heldRead() {
  const held = { refuse: () => {} };
  const testDataSource = vi.fn(
    () => new Promise<never>((_resolve, reject) => (held.refuse = () => reject(failure()))),
  );
  return { held, testDataSource };
}

async function renderEditor(overrides: Partial<MakeReportAPI>, sampleParams?: object) {
  const template: Template = {
    id: "t1",
    name: "Invoice",
    description: "",
    slug: "invoice",
    dataSource: { type: "orders", staticParams: {} },
    config: {
      ...emptyConfig(),
      rawHTML: "<p>hi</p>",
      sampleParams: sampleParams as Record<string, unknown> | undefined,
    },
    createdAt: "",
    updatedAt: "",
  };
  const fakeApi = {
    updateTemplate: vi.fn(),
    getTemplate: vi.fn().mockResolvedValue(template),
    listDataSources: vi.fn().mockResolvedValue({ names: ["orders"], params: {} }),
    listAssets: vi.fn().mockResolvedValue({ data: [], skip: 0, limit: 100 }),
    listFonts: vi.fn().mockResolvedValue([]),
    testDataSource: vi.fn(fail),
    renderPreview: vi.fn(fail),
    ...overrides,
  } as unknown as MakeReportAPI;
  render(
    <MantineProvider>
      <ApiContext.Provider value={fakeApi}>
        <RawEditor templateId="t1" onBack={vi.fn()} />
      </ApiContext.Provider>
    </MantineProvider>,
  );
  await screen.findByDisplayValue("Invoice");
  return fakeApi;
}

// Lets the answers of the fake API, which come at once, reach the screen.
// Polling the whole editor with findBy or waitFor is slow on a busy machine.
const settle = () => act(async () => {});

// By label or text, not by role, where it can be: role queries over the whole
// editor are slow enough to time a test out on a busy machine.
const openTab = (name: string) => fireEvent.click(screen.getByText(name, { selector: "span" }));
const press = (name: string) => fireEvent.click(screen.getByText(name).closest("button")!);
const banner = () => document.querySelector<HTMLElement>('[role="alert"]');
const section = () => screen.getByText("Data Settings").closest("button")!;
const value = () => screen.getByLabelText("Value", { selector: "input" });
const enter = (text: string) => {
  fireEvent.change(value(), { target: { value: text } });
  fireEvent.blur(value());
};

describe("RawEditor when the data cannot be read", () => {
  // Reads the fields only with the id "ok".
  const onlyOk = () =>
    vi.fn(async (_type: string, params: Record<string, unknown>) =>
      params.id === "ok" ? read() : fail(),
    );

  it("moves from the data source to the sample parameters once some are set", async () => {
    await renderEditor({ testDataSource: onlyOk() });
    await settle();
    expect(screen.getByText(NO_VALUES)).toBeInTheDocument();

    fireEvent.click(screen.getByText("Add parameter"));
    fireEvent.change(screen.getByLabelText("Name", { selector: "input" }), {
      target: { value: "id" },
    });
    enter("7");
    await settle();
    expect(screen.getByText(WITH_VALUES)).toBeInTheDocument();
    expect(screen.queryByText(NO_VALUES)).not.toBeInTheDocument();
  });

  it("moves back to the data source once no sample parameter is left", async () => {
    await renderEditor({ testDataSource: onlyOk() }, { id: "7" });
    await settle();
    expect(screen.getByText(WITH_VALUES)).toBeInTheDocument();
    expect(screen.queryByText(NO_VALUES)).not.toBeInTheDocument();

    enter("ok");
    await settle();
    expect(screen.queryByText(WITH_VALUES)).not.toBeInTheDocument();

    fireEvent.click(screen.getByLabelText("Remove parameter id"));
    await settle();
    expect(screen.getByText(NO_VALUES)).toBeInTheDocument();
  });

  it("shows no banner for a preview that fails before the fields are read", async () => {
    const { held, testDataSource } = heldRead();
    const api = await renderEditor({ testDataSource });

    openTab("Preview");
    await settle();
    expect(api.renderPreview).toHaveBeenCalled();
    expect(banner()).not.toBeInTheDocument();
    expect(screen.queryByText(/^The preview failed/)).not.toBeInTheDocument();

    await act(async () => held.refuse());
    expect(screen.getByText(NOTICE)).toBeInTheDocument();
    expect(banner()).not.toBeInTheDocument();
  });

  it("drops the error of an old preview once the values are corrected on another tab", async () => {
    await renderEditor({ testDataSource: onlyOk() }, { id: "7" });
    openTab("Preview");
    await settle();
    expect(screen.getByText(NOTICE)).toBeInTheDocument();

    openTab("HTML Template");
    enter("ok");
    await settle();
    expect(screen.queryByText(WITH_VALUES)).not.toBeInTheDocument();
    expect(banner()).not.toBeInTheDocument();
  });

  it("answers Download PDF with a banner", async () => {
    await renderEditor({ renderPDF: vi.fn(fail) });
    await settle();
    expect(screen.getByText(NO_VALUES)).toBeInTheDocument();

    press("Download PDF");
    await settle();
    expect(banner()).toHaveTextContent("no invoice");
  });

  it("reads the fields again on Refresh once the data source is back", async () => {
    let down = true;
    await renderEditor({
      testDataSource: vi.fn(async () => (down ? fail() : read())),
      renderPreview: vi.fn(async () => (down ? fail() : ok())),
    });
    openTab("Preview");
    await settle();
    expect(screen.getByText(NOTICE)).toBeInTheDocument();

    down = false;
    fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
    await settle();
    expect(screen.queryByText(NO_VALUES)).not.toBeInTheDocument();
    expect(screen.getByTitle("Report preview")).toBeInTheDocument();
    expect(banner()).not.toBeInTheDocument();
  });
});

describe("RawEditor banner when the fields are read", () => {
  it("still shows one for a template that fails to render", async () => {
    await renderEditor({ testDataSource: vi.fn(read) });
    openTab("Preview");
    await settle();
    expect(banner()).toHaveTextContent("no invoice");
    expect(screen.getByText(/^The preview failed/)).toBeInTheDocument();
  });
});

describe("RawEditor Data Settings section", () => {
  const folded = () => expect(section()).toHaveAttribute("aria-expanded", "false");
  const unfolded = () => expect(section()).toHaveAttribute("aria-expanded", "true");

  it("unfolds for a new error and can then be folded again", async () => {
    const { held, testDataSource } = heldRead();
    await renderEditor({ testDataSource });
    fireEvent.click(section());
    folded();

    await act(async () => held.refuse());
    unfolded();

    fireEvent.click(section());
    folded();
  });

  it("unfolds each time wrong sample parameters hold Save", async () => {
    const api = await renderEditor({ testDataSource: vi.fn(read) }, { id: 7 });
    enter("x");

    for (let save = 0; save < 2; save++) {
      fireEvent.click(section());
      folded();
      await act(async () => press("Save Report"));
      unfolded();
    }
    expect(api.updateTemplate).not.toHaveBeenCalled();
  });
});
