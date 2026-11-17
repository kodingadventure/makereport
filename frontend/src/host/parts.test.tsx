import { renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it } from "vitest";
import { PartsContext, usePart, type PartsValue } from "./parts";

function wrapperFor(value: PartsValue) {
  return ({ children }: { children: ReactNode }) => (
    <PartsContext.Provider value={value}>{children}</PartsContext.Provider>
  );
}

describe("usePart", () => {
  it("returns only the base outside a provider", () => {
    const { result } = renderHook(() =>
      usePart("header", { className: "header-area", style: { color: "red" } }),
    );
    expect(result.current).toEqual({ className: "header-area", style: { color: "red" } });
  });

  it("returns undefined className and style when nothing is set", () => {
    const { result } = renderHook(() => usePart("tabs"));
    expect(result.current).toEqual({ className: undefined, style: undefined });
  });

  it("joins classes and lets host style win over base style", () => {
    const { result } = renderHook(
      () => usePart("header", { className: "header-area", style: { color: "red", margin: 1 } }),
      {
        wrapper: wrapperFor({
          classNames: { header: "mine" },
          styles: { header: { color: "blue" } },
        }),
      },
    );
    expect(result.current.className).toBe("header-area mine");
    expect(result.current.style).toEqual({ color: "blue", margin: 1 });
  });

  it("ignores other parts and null maps", () => {
    const { result } = renderHook(() => usePart("tabs"), {
      wrapper: wrapperFor({ classNames: { header: "mine" }, styles: null }),
    });
    expect(result.current).toEqual({ className: undefined, style: undefined });
  });
});
