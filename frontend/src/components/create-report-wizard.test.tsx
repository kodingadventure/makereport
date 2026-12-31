import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import CreateReportWizard from "./create-report-wizard";

globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};
Element.prototype.scrollIntoView ??= () => {};

async function chooseDataSource(testDataSource: MakeReportAPI["testDataSource"]) {
  const api = {
    listDataSources: vi.fn().mockResolvedValue({ names: ["orders"], params: {} }),
    testDataSource,
  } as unknown as MakeReportAPI;
  render(
    <MantineProvider>
      <ApiContext.Provider value={api}>
        <CreateReportWizard onBack={() => {}} onCreated={() => {}} />
      </ApiContext.Provider>
    </MantineProvider>,
  );
  fireEvent.click(screen.getByRole("combobox", { name: "Data Source" }));
  fireEvent.click(await screen.findByRole("option", { name: "orders", hidden: true }));
}

describe("CreateReportWizard data source", () => {
  it("shows list fields under {{#each rows}}", async () => {
    await chooseDataSource(
      vi.fn().mockResolvedValue({
        success: true,
        schemaTree: [
          { path: "rows", type: "array", children: [{ path: "rows.[0].sku", type: "string" }] },
        ],
      }),
    );
    expect(await screen.findByText("Available Fields:")).toBeInTheDocument();
    expect(screen.getByText("{{#each rows}}...{{/each}}")).toBeInTheDocument();
    expect(screen.getByText("{{sku}}")).toBeInTheDocument();
    expect(screen.queryByText(/enter them under Sample parameters/)).not.toBeInTheDocument();
  });

  it("says why the fields are missing", async () => {
    await chooseDataSource(vi.fn().mockRejectedValue(new Error("boom")));
    expect(
      await screen.findByText("Could not read the fields of this data source: boom"),
    ).toBeInTheDocument();
    expect(screen.queryByText("Available Fields:")).not.toBeInTheDocument();
    expect(screen.getByText(/enter them under Sample parameters/)).toBeInTheDocument();
  });
});
