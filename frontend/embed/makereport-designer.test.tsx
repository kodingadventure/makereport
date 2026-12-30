import { render } from "@testing-library/react";
import { useLayoutEffect } from "react";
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

describe("MakeReportDesigner first render", () => {
  it("sets its properties in the layout phase, before the element renders itself", () => {
    const getAuthHeaders = () => ({ Authorization: "A" });
    let seen: Record<string, unknown> = {};
    // A parent's layout effect runs after its children's, and before any effect.
    function Host() {
      useLayoutEffect(() => {
        const el = document.querySelector("makereport-designer") as unknown as typeof seen;
        seen = { authHeaderProvider: el.authHeaderProvider, colorScheme: el.colorScheme };
      }, []);
      return <MakeReportDesigner getAuthHeaders={getAuthHeaders} colorScheme="dark" />;
    }

    render(<Host />);

    expect(seen).toEqual({ authHeaderProvider: getAuthHeaders, colorScheme: "dark" });
  });
});
