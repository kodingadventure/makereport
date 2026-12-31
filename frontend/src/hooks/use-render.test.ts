import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useRender } from "./use-reports";
import { api } from "../api/client";
import { emptyConfig } from "../types";
import type { PreviewResponse } from "../types";
import { contentKey } from "../utils/editor-snapshot";

vi.mock("../api/client", () => ({
  api: { renderPreview: vi.fn(), renderPDF: vi.fn() },
  previewRequest: (config: unknown, dataSource: unknown) => ({ config, dataSource }),
}));

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

// Reproduces: edit the template, switch to the Preview tab (or press
// Refresh) twice in quick succession — once before the edit settles and
// once after. Both calls share the same useRender() instance with no
// cancellation, so whichever HTTP response lands last wins, even if it's
// the stale one.
describe("useRender.preview — overlapping requests", () => {
  it("does not let a slower, earlier request clobber a faster, later one", async () => {
    const first = deferred<PreviewResponse>();
    const second = deferred<PreviewResponse>();
    const renderPreview = vi.mocked(api.renderPreview);
    renderPreview.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);

    const { result } = renderHook(() => useRender());

    let p1!: Promise<unknown>;
    act(() => {
      p1 = result.current.preview(emptyConfig(), null).catch(() => {});
    });

    let p2!: Promise<unknown>;
    act(() => {
      p2 = result.current.preview(emptyConfig(), null).catch(() => {});
    });

    await act(async () => {
      second.resolve({ html: "<p>NEW</p>", unresolvedFields: [] });
      await p2;
    });
    expect(result.current.previewHtml).toBe("<p>NEW</p>");

    await act(async () => {
      first.resolve({ html: "", unresolvedFields: [] });
      await p1;
    });

    expect(result.current.previewHtml).toBe("<p>NEW</p>");
  });
});

describe("useRender.preview — a failed render", () => {
  const rendered = { html: "<p>OLD</p>", unresolvedFields: ["a"], blockedUrls: ["b"] };

  it("drops the previous preview until one succeeds again", async () => {
    const renderPreview = vi.mocked(api.renderPreview);
    renderPreview
      .mockResolvedValueOnce(rendered)
      .mockRejectedValueOnce(new Error("boom"))
      .mockResolvedValueOnce(rendered);
    const { result } = renderHook(() => useRender());
    const preview = () =>
      act(async () => {
        await result.current.preview(emptyConfig(), null).catch(() => {});
      });

    await preview();
    await preview();
    expect(result.current.previewHtml).toBeNull();
    expect(result.current.unresolvedFields).toEqual([]);
    expect(result.current.blockedUrls).toEqual([]);
    expect(result.current.previewFailed).toBe(true);

    await preview();
    expect(result.current.previewHtml).toBe("<p>OLD</p>");
    expect(result.current.previewFailed).toBe(false);
  });

  it("says which data source and params the failed preview used", async () => {
    vi.mocked(api.renderPreview).mockRejectedValueOnce(new Error("boom"));
    const { result } = renderHook(() => useRender());
    const source = { type: "a", staticParams: { id: 7 } };

    await act(async () => {
      await result.current.preview(emptyConfig(), source).catch(() => {});
    });

    expect(result.current.previewError).toEqual({
      message: "boom",
      sourceKey: contentKey(source),
    });
    expect(result.current.pdfError).toBeNull();
    act(() => result.current.clearError());
    expect(result.current.previewError).toBeNull();
  });

  it("keeps the preview when a PDF download fails", async () => {
    vi.mocked(api.renderPreview).mockResolvedValueOnce(rendered);
    vi.mocked(api.renderPDF).mockRejectedValueOnce(new Error("boom"));
    const { result } = renderHook(() => useRender());

    await act(async () => {
      await result.current.preview(emptyConfig(), null);
    });
    await act(async () => {
      await result.current.downloadPDF(emptyConfig(), null, "r.pdf").catch(() => {});
    });

    expect(result.current.pdfError).not.toBeNull();
    expect(result.current.previewError).toBeNull();
    expect(result.current.previewHtml).toBe("<p>OLD</p>");
    expect(result.current.previewFailed).toBe(false);
  });
});
