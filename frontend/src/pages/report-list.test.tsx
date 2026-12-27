import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import { emptyConfig, type Template } from "../types";
import ReportList from "./report-list";

const reports = (from: number, to: number): Template[] =>
  Array.from({ length: to - from }, (_, i) => ({
    id: `t${from + i}`,
    name: `Report ${from + i}`,
    description: "",
    slug: "",
    dataSource: { type: "", staticParams: {} },
    config: emptyConfig(),
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "",
  }));

const page = (data: Template[]) => ({ data, skip: 0, limit: 50 });

function renderList(listTemplates: ReturnType<typeof vi.fn>) {
  const api = { listTemplates } as unknown as MakeReportAPI;
  render(
    <MantineProvider>
      <ApiContext.Provider value={api}>
        <ReportList onSelect={() => {}} onCreate={() => {}} />
      </ApiContext.Provider>
    </MantineProvider>,
  );
}

const showMore = () => screen.queryByRole("button", { name: "Show more" });
const rowCount = () => screen.getAllByRole("row").length - 1; // minus the header

describe("ReportList paging", () => {
  it("has no Show more button when the first page is not full", async () => {
    renderList(vi.fn().mockResolvedValue(page(reports(0, 49))));
    await screen.findByText("Report 0");
    expect(showMore()).not.toBeInTheDocument();
  });

  it("appends the next page without duplicate rows", async () => {
    const list = vi
      .fn()
      .mockResolvedValueOnce(page(reports(0, 50)))
      .mockResolvedValueOnce(page(reports(49, 52)));
    renderList(list);
    await screen.findByText("Report 0");

    fireEvent.click(showMore()!);
    expect(screen.getByText("Report 0")).toBeInTheDocument(); // table stays while loading
    await screen.findByText("Report 51");

    expect(list).toHaveBeenLastCalledWith(50, 50);
    expect(rowCount()).toBe(52);
    expect(showMore()).not.toBeInTheDocument();
  });

  it("hides the button after an empty page", async () => {
    renderList(
      vi
        .fn()
        .mockResolvedValueOnce(page(reports(0, 50)))
        .mockResolvedValueOnce(page([])),
    );
    await screen.findByText("Report 0");
    fireEvent.click(showMore()!);
    await waitFor(() => expect(showMore()).not.toBeInTheDocument());
    expect(rowCount()).toBe(50);
  });

  it("keeps the rows and allows a retry when loading more fails", async () => {
    renderList(
      vi
        .fn()
        .mockResolvedValueOnce(page(reports(0, 50)))
        .mockRejectedValueOnce(new Error("boom"))
        .mockResolvedValueOnce(page(reports(50, 51))),
    );
    await screen.findByText("Report 0");

    fireEvent.click(showMore()!);
    expect(await screen.findByRole("alert")).toHaveTextContent("boom");
    expect(rowCount()).toBe(50);

    fireEvent.click(showMore()!);
    await screen.findByText("Report 50");
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});
