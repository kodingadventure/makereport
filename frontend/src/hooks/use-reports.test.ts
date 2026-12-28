import { createElement, type ReactNode } from "react";
import { renderHook, act } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { apiErrorMessageAsync } from "../utils/api-errors";
import { useRender } from "./use-reports";
import { api } from "../api/client";
import { HostEventsContext } from "../host/host-events";
import { emptyConfig } from "../types";

vi.mock("../api/client", () => ({
  api: { renderPDF: vi.fn() },
  previewRequest: (config: unknown, dataSource: unknown) => ({ config, dataSource }),
}));

// Axios' isAxiosError() duck-types on `isAxiosError === true` — a plain
// object with a Blob-shaped response.data reproduces exactly what
// api.renderPDF's `responseType: "blob"` error path looks like, without
// needing the real AxiosError constructor plumbing.
function fakeBlobError(status: number, blob: Blob) {
  return { isAxiosError: true, response: { status, data: blob } };
}

describe("apiErrorMessageAsync (PDF)", () => {
  const t = (key: string) => (key === "errors.generatePdf" ? "Failed to generate PDF" : key);
  it("extracts the server's error from a blob-shaped JSON error response", async () => {
    const blob = new Blob([JSON.stringify({ error: "fagus: command not found" })], {
      type: "application/json",
    });
    const message = await apiErrorMessageAsync(fakeBlobError(500, blob), t, "errors.generatePdf");
    expect(message).toBe("fagus: command not found");
  });

  it("falls back to the generic message when the blob isn't JSON", async () => {
    const blob = new Blob(["<html>not json</html>"], { type: "text/html" });
    const message = await apiErrorMessageAsync(fakeBlobError(500, blob), t, "errors.generatePdf");
    expect(message).toBe("Failed to generate PDF");
  });

  it("falls back to the generic message for a non-axios error", async () => {
    const message = await apiErrorMessageAsync(new Error("network down"), t, "errors.generatePdf");
    expect(message).toBe("network down");
  });

  it("falls back to the fallback string for an unrecognized error shape", async () => {
    const message = await apiErrorMessageAsync("boom", t, "errors.generatePdf");
    expect(message).toBe("Failed to generate PDF");
  });
});

describe("useRender.downloadPDF host takeover", () => {
  afterEach(() => vi.restoreAllMocks());

  async function run(
    downloadPdf: (blob: Blob, filename: string) => boolean,
    withProvider: boolean,
  ) {
    const blob = new Blob(["pdf"]);
    vi.mocked(api.renderPDF).mockResolvedValue(blob);
    const createObjectURL = vi.fn(() => "blob:x");
    URL.createObjectURL = createObjectURL;
    URL.revokeObjectURL = vi.fn();
    const wrapper = withProvider
      ? ({ children }: { children: ReactNode }) =>
          createElement(
            HostEventsContext.Provider,
            {
              value: {
                requestClose: () => false,
                downloadPdf,
                dirtyChange: () => {},
                templateChange: () => {},
              },
            },
            children,
          )
      : undefined;
    const { result } = renderHook(() => useRender(), { wrapper });
    await act(async () => {
      await result.current.downloadPDF(emptyConfig(), null, "a.pdf");
    });
    return { blob, createObjectURL };
  }

  it("skips the built-in download when the host handles it", async () => {
    const downloadPdf = vi.fn(() => true);
    const { blob, createObjectURL } = await run(downloadPdf, true);
    expect(downloadPdf).toHaveBeenCalledWith(blob, "a.pdf");
    expect(createObjectURL).not.toHaveBeenCalled();
  });

  it("uses the built-in download with the default context", async () => {
    const { createObjectURL } = await run(() => true, false);
    expect(createObjectURL).toHaveBeenCalledTimes(1);
  });
});
