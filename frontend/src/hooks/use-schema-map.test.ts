import { act, renderHook, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { SchemaNode } from "../types";
import { useSchemaMap } from "./use-schema-map";

function deferred() {
  let resolve!: (tree: SchemaNode[]) => void;
  let reject!: (cause: unknown) => void;
  const promise = new Promise<SchemaNode[]>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function setup() {
  const requests: Record<string, ReturnType<typeof deferred>> = {};
  const discover = vi.fn((type: string) => (requests[type] = deferred()).promise);
  const initialProps: { type: string | null; params?: Record<string, unknown> } = { type: "a" };
  const view = renderHook(
    ({ type, params = {} }: typeof initialProps) => useSchemaMap(type, params, discover),
    { initialProps },
  );
  return { requests, discover, ...view };
}

const tree = (path: string): SchemaNode[] => [{ path, type: "string" }];

describe("useSchemaMap", () => {
  it("returns the schema of the selected data source", async () => {
    const { result, requests } = setup();
    await act(async () => requests.a.resolve(tree("name")));
    expect(Object.keys(result.current.schemaMap)).toEqual(["name"]);
    expect(result.current.error).toBeNull();
  });

  it("reports the server's error", async () => {
    const { result, requests } = setup();
    await act(async () => requests.a.reject({ response: { data: { error: "no table" } } }));
    await waitFor(() =>
      expect(result.current.error).toBe("Could not read the fields of this data source: no table"),
    );
    expect(result.current.errorDetail).toBe("no table");
    expect(result.current.schemaMap).toEqual({});
  });

  it("is pending until the read for the current params answers", async () => {
    const { result, requests, rerender } = setup();
    expect(result.current.pending).toBe(true);
    await act(async () => requests.a.reject(new Error("boom")));
    expect(result.current.pending).toBe(false);

    rerender({ type: "a", params: { id: 7 } });
    expect(result.current.pending).toBe(true);
    expect(result.current.errorDetail).toBe("boom");
    await act(async () => requests.a.resolve(tree("name")));
    expect(result.current).toMatchObject({ pending: false, error: null });

    rerender({ type: null });
    expect(result.current.pending).toBe(false);
  });

  it("reads the same params again on reload", async () => {
    const { result, requests, discover } = setup();
    await act(async () => requests.a.reject(new Error("boom")));

    act(() => result.current.reload());
    expect(discover).toHaveBeenCalledTimes(2);
    expect(result.current).toMatchObject({ pending: true, errorDetail: "boom" });

    await act(async () => requests.a.resolve(tree("name")));
    expect(result.current).toMatchObject({ pending: false, error: null });
    expect(Object.keys(result.current.schemaMap)).toEqual(["name"]);
  });

  it("shows nothing that belongs to another data source", async () => {
    const { result, requests, rerender } = setup();
    await act(async () => requests.a.reject(new Error("boom")));

    rerender({ type: "b" });
    expect(result.current).toMatchObject({ schemaMap: {}, error: null, errorDetail: null });

    await act(async () => requests.b.resolve(tree("total")));
    rerender({ type: null });
    expect(result.current).toMatchObject({ schemaMap: {}, error: null, errorDetail: null });
  });

  it("ignores a result that arrives after the data source changed", async () => {
    const { result, requests, rerender } = setup();
    rerender({ type: "b" });
    await act(async () => requests.b.resolve(tree("total")));
    await act(async () => requests.a.resolve(tree("name")));
    expect(Object.keys(result.current.schemaMap)).toEqual(["total"]);
  });

  it("reads again when the params change, keeping the old fields meanwhile", async () => {
    const { result, requests, rerender, discover } = setup();
    await act(async () => requests.a.resolve(tree("name")));

    rerender({ type: "a", params: { id: 7 } });
    expect(discover).toHaveBeenLastCalledWith("a", { id: 7 });
    expect(Object.keys(result.current.schemaMap)).toEqual(["name"]);

    await act(async () => requests.a.resolve(tree("total")));
    expect(Object.keys(result.current.schemaMap)).toEqual(["total"]);
  });

  it("does not read again when only the params object is new", () => {
    const { rerender, discover } = setup();
    rerender({ type: "a", params: { id: 7, page: 1 } });
    rerender({ type: "a", params: { page: 1, id: 7 } });
    expect(discover).toHaveBeenCalledTimes(2);
  });

  it("ignores a result for params that have since changed", async () => {
    const { result, requests, rerender } = setup();
    const first = requests.a;
    rerender({ type: "a", params: { id: 7 } });
    await act(async () => requests.a.resolve(tree("total")));
    await act(async () => first.resolve(tree("name")));
    expect(Object.keys(result.current.schemaMap)).toEqual(["total"]);
  });
});
