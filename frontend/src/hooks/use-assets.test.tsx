import { act, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import type { Asset } from "../types";
import { useAssets, useEditorAssets } from "./use-assets";

const asset = (id: string): Asset => ({ id, name: id, mimeType: "image/png", size: 1 });
const assetRange = (from: number, count: number) =>
  Array.from({ length: count }, (_, i) => asset(`a-${from + i}`));
const page = (data: Asset[] | null) => ({ data, skip: 0, limit: 100 });
const ids = (assets: Asset[]) => assets.map((a) => a.id);

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function fakeApi() {
  const api = {
    listAssets: vi.fn().mockResolvedValue(page([])),
    uploadAsset: vi.fn(),
    deleteAsset: vi.fn().mockResolvedValue(undefined),
  };
  const wrapper = ({ children }: { children: ReactNode }) => (
    <ApiContext.Provider value={api as unknown as MakeReportAPI}>{children}</ApiContext.Provider>
  );
  return { api, wrapper };
}

function renderAssets() {
  const { api, wrapper } = fakeApi();
  const { result } = renderHook(() => useAssets(), { wrapper });
  const list = () => act(() => result.current.listAssets().catch(() => {}));
  return { api, result, list };
}

describe("useAssets.listAssets", () => {
  it("loads every page", async () => {
    const { api, result, list } = renderAssets();
    api.listAssets.mockImplementation(async (skip: number, limit: number) =>
      page(assetRange(0, 250).slice(skip, skip + limit)),
    );

    await list();

    expect(api.listAssets.mock.calls).toEqual([
      [0, 100],
      [100, 100],
      [200, 100],
    ]);
    expect(result.current.assets).toHaveLength(250);
  });

  it("stops when the storage ignores skip", async () => {
    const { api, result, list } = renderAssets();
    api.listAssets.mockResolvedValue(page(assetRange(0, 100)));

    await list();

    expect(api.listAssets).toHaveBeenCalledTimes(2);
    expect(result.current.assets).toHaveLength(100);
  });

  it("reads a null page as no assets", async () => {
    const { api, result, list } = renderAssets();
    api.listAssets.mockResolvedValue(page(null));

    await list();

    expect(result.current.assets).toEqual([]);
    expect(result.current.error).toBeNull();
  });

  it("keeps the same array when nothing changed", async () => {
    const { api, result, list } = renderAssets();
    api.listAssets.mockImplementation(async () => page([asset("logo")]));
    await list();
    const first = result.current.assets;

    await list();
    expect(result.current.assets).toBe(first);

    api.listAssets.mockResolvedValue(page([{ ...asset("logo"), size: 2 }]));
    await list();
    expect(result.current.assets).not.toBe(first);
  });

  it("ignores an older request that answers after a newer one", async () => {
    const { api, result } = renderAssets();
    const first = deferred<ReturnType<typeof page>>();
    const second = deferred<ReturnType<typeof page>>();
    api.listAssets.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);

    let requests!: Promise<unknown>[];
    act(() => {
      requests = [result.current.listAssets(), result.current.listAssets()];
    });
    await act(async () => {
      second.resolve(page([asset("new")]));
      await requests[1];
    });
    await act(async () => {
      first.reject(new Error("too late"));
      await requests[0];
    });

    expect(ids(result.current.assets)).toEqual(["new"]);
    expect(result.current.error).toBeNull();
    expect(result.current.loading).toBe(false);
  });
});

describe("useAssets.uploadAsset", () => {
  it("adds the upload at the end, where the server lists it", async () => {
    const { api, result, list } = renderAssets();
    api.listAssets.mockResolvedValue(page([asset("a"), asset("b")]));
    await list();
    api.uploadAsset.mockResolvedValue(asset("new"));

    await act(async () => {
      await result.current.uploadAsset("new", new File([], "new.png"));
    });

    expect(ids(result.current.assets)).toEqual(["a", "b", "new"]);
  });
});

describe("useAssets changes during a list request", () => {
  async function startSlowList(before: Asset[]) {
    const rendered = renderAssets();
    const { api, result, list } = rendered;
    api.listAssets.mockResolvedValue(page(before));
    await list();

    const stale = deferred<ReturnType<typeof page>>();
    api.listAssets.mockReturnValueOnce(stale.promise);
    let request!: Promise<unknown>;
    act(() => {
      request = result.current.listAssets();
    });
    const answerStale = () =>
      act(async () => {
        stale.resolve(page(before));
        await request;
      });
    return { ...rendered, answerStale };
  }

  it("reloads after an upload instead of taking the stale list", async () => {
    const { api, result, answerStale } = await startSlowList([asset("old")]);
    api.uploadAsset.mockResolvedValue(asset("new"));
    api.listAssets.mockResolvedValue(page([asset("old"), asset("new")]));

    await act(async () => {
      await result.current.uploadAsset("new", new File([], "new.png"));
    });
    await answerStale();

    expect(ids(result.current.assets)).toEqual(["old", "new"]);
    expect(result.current.loading).toBe(false);
  });

  it("lists an upload once when a list that already holds it answers first", async () => {
    const { api, result, list } = renderAssets();
    const upload = deferred<Asset>();
    api.uploadAsset.mockReturnValue(upload.promise);
    api.listAssets.mockResolvedValue(page([asset("new")]));

    let request!: Promise<unknown>;
    act(() => {
      request = result.current.uploadAsset("new", new File([], "new.png"));
    });
    await list();
    await act(async () => {
      upload.resolve(asset("new"));
      await request;
    });

    expect(ids(result.current.assets)).toEqual(["new"]);
  });

  it("reloads after a delete instead of taking the stale list", async () => {
    const { api, result, answerStale } = await startSlowList([asset("keep"), asset("gone")]);
    api.listAssets.mockResolvedValue(page([asset("keep")]));

    await act(async () => {
      await result.current.deleteAsset("gone");
    });
    await answerStale();

    expect(ids(result.current.assets)).toEqual(["keep"]);
  });

  it("keeps the upload error through the reload, until the next list request", async () => {
    const { api, result, list, answerStale } = await startSlowList([asset("old")]);
    api.uploadAsset.mockRejectedValue(new Error("taken"));

    await act(async () => {
      await result.current.uploadAsset("old", new File([], "old.png")).catch(() => {});
    });
    await answerStale();
    expect(result.current.error).not.toBeNull();

    await list();
    expect(result.current.error).toBeNull();
  });
});

describe("useEditorAssets", () => {
  it("reloads each time a tab that shows the list is opened", async () => {
    const { api, wrapper } = fakeApi();
    const tabs = ["code", "assets"];
    const { rerender } = renderHook((tab: string) => useEditorAssets(tab, tabs), {
      wrapper,
      initialProps: "code",
    });
    const open = async (tab: string) => {
      await act(async () => rerender(tab));
      return api.listAssets.mock.calls.length;
    };

    expect(await open("code")).toBe(1);
    expect(await open("assets")).toBe(2);
    expect(await open("fonts")).toBe(2);
    expect(await open("code")).toBe(3);
  });
});
