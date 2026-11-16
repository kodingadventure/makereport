import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useRender } from "./use-reports";
import { api } from "../api/client";
import { emptyConfig } from "../types";
import type { PreviewResponse } from "../types";

vi.mock("../api/client", () => ({
  api: { renderPreview: vi.fn() },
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
