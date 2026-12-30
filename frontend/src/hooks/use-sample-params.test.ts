import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useSampleParams } from "./use-sample-params";

function setup(initial?: Record<string, unknown>) {
  const onCommit = vi.fn();
  const { result } = renderHook(() => useSampleParams(onCommit));
  act(() => result.current.reset(initial));
  return { result, onCommit };
}

describe("useSampleParams", () => {
  it("passes a row on when its field is left, not while typing", () => {
    const { result, onCommit } = setup();
    act(() => result.current.addRow());
    act(() => result.current.setName(1, "id"));
    act(() => result.current.setValue(1, "7"));
    expect(onCommit).not.toHaveBeenCalled();
    act(() => result.current.commit());
    expect(onCommit).toHaveBeenLastCalledWith({ id: "7" });
  });

  it("passes a type change and a removal on at once", () => {
    const { result, onCommit } = setup({ id: "7", q: "x" });
    act(() => result.current.setType(1, "number"));
    expect(onCommit).toHaveBeenLastCalledWith({ id: 7, q: "x" });
    act(() => result.current.removeRow(2));
    expect(onCommit).toHaveBeenLastCalledWith({ id: 7 });
  });

  it("holds a wrong draft back and drops its message once fixed", () => {
    const { result, onCommit } = setup({ id: 7 });
    act(() => result.current.setValue(1, "x"));
    expect(result.current.errors).toEqual({});
    act(() => result.current.commit());
    expect(onCommit).not.toHaveBeenCalled();
    expect(result.current.valid).toBe(false);
    expect(result.current.errors[1]?.value).toBe("number");
    act(() => result.current.setValue(1, "8"));
    expect(result.current.errors[1]?.value).toBeUndefined();
    expect(result.current.valid).toBe(true);
  });

  it("keeps a half-typed row when another row is committed", () => {
    const { result, onCommit } = setup({ id: 7 });
    act(() => result.current.addRow());
    act(() => result.current.setName(2, "half"));
    act(() => result.current.addRow());
    act(() => result.current.commit());
    expect(onCommit).toHaveBeenLastCalledWith({ id: 7, half: "" });
    expect(result.current.rows.map((item) => item.name)).toEqual(["id", "half", ""]);
  });

  it("switches shape without committing, keeping the values", () => {
    const { result, onCommit } = setup({ id: 7 });
    act(() => result.current.setView("json"));
    expect(JSON.parse(result.current.json)).toEqual({ id: 7 });
    act(() => result.current.setView("rows"));
    expect(result.current.rows).toEqual([{ id: 1, name: "id", type: "number", value: "7" }]);
    expect(onCommit).not.toHaveBeenCalled();
  });

  it("refuses to switch away from a wrong draft and shows why", () => {
    const { result } = setup();
    act(() => result.current.setView("json"));
    act(() => result.current.setJson("[]"));
    act(() => result.current.setView("rows"));
    expect(result.current.view).toBe("json");
    expect(result.current.jsonInvalid).toBe(true);
  });

  it("opens values that rows cannot show as JSON", () => {
    const { result } = setup({ ids: [1] });
    expect(result.current.view).toBe("json");
    expect(result.current.rowsAvailable).toBe(false);
    act(() => result.current.setView("rows"));
    expect(result.current.view).toBe("json");
  });

  it("drops an unfinished draft on reset", () => {
    const { result } = setup();
    act(() => result.current.addRow());
    act(() => result.current.setValue(1, "orphan"));
    act(() => {
      result.current.check();
    });
    expect(result.current.errors[1]?.name).toBe("required");
    act(() => result.current.reset(undefined));
    expect(result.current.rows).toEqual([]);
    expect(result.current.valid).toBe(true);
  });
});
