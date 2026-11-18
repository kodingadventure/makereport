import { render } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { GoWeasyDesigner } from "./goweasy-designer";

describe("GoWeasyDesigner structural memo", () => {
  it("applies theme once for structurally equal objects and again when it changes", () => {
    const { container, rerender } = render(<GoWeasyDesigner theme={{ primaryColor: "teal" }} />);
    const el = container.querySelector("goweasy-designer") as HTMLElement;
    const setter = vi.fn();
    Object.defineProperty(el, "theme", { configurable: true, set: setter });

    rerender(<GoWeasyDesigner theme={{ primaryColor: "teal" }} />);
    expect(setter).not.toHaveBeenCalled();

    rerender(<GoWeasyDesigner theme={{ primaryColor: "red" }} />);
    expect(setter).toHaveBeenCalledTimes(1);
  });
});
