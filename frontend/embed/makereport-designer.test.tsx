import { render } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { MakeReportDesigner } from "./makereport-designer";

describe("MakeReportDesigner structural memo", () => {
  it("applies theme once for structurally equal objects and again when it changes", () => {
    const { container, rerender } = render(<MakeReportDesigner theme={{ primaryColor: "teal" }} />);
    const el = container.querySelector("makereport-designer") as HTMLElement;
    const setter = vi.fn();
    Object.defineProperty(el, "theme", { configurable: true, set: setter });

    rerender(<MakeReportDesigner theme={{ primaryColor: "teal" }} />);
    expect(setter).not.toHaveBeenCalled();

    rerender(<MakeReportDesigner theme={{ primaryColor: "red" }} />);
    expect(setter).toHaveBeenCalledTimes(1);
  });
});
