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
  const view = renderHook(({ type }) => useSchemaMap(type, discover), {
    initialProps: { type: "a" as string | null },
  });
  return { requests, ...view };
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
    expect(result.current.schemaMap).toEqual({});
  });

  it("shows nothing that belongs to another data source", async () => {
    const { result, requests, rerender } = setup();
    await act(async () => requests.a.reject(new Error("boom")));

    rerender({ type: "b" });
    expect(result.current).toEqual({ schemaMap: {}, error: null });

    await act(async () => requests.b.resolve(tree("total")));
    rerender({ type: null });
    expect(result.current).toEqual({ schemaMap: {}, error: null });
  });

  it("ignores a result that arrives after the data source changed", async () => {
    const { result, requests, rerender } = setup();
    rerender({ type: "b" });
    await act(async () => requests.b.resolve(tree("total")));
    await act(async () => requests.a.resolve(tree("name")));
    expect(Object.keys(result.current.schemaMap)).toEqual(["total"]);
  });
});
