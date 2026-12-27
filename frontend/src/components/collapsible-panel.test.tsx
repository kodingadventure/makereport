import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen } from "@testing-library/react";
import { useState, type CSSProperties } from "react";
import { describe, expect, it } from "vitest";
import { PartsContext } from "../host/parts";
import CollapsiblePanel from "./collapsible-panel";

function Harness() {
  const [collapsed, setCollapsed] = useState(false);
  return (
    <CollapsiblePanel
      title="Report Details"
      side="left"
      collapsed={collapsed}
      onToggle={() => setCollapsed((v) => !v)}
    >
      <p>content</p>
    </CollapsiblePanel>
  );
}

describe("CollapsiblePanel seams", () => {
  it("applies the host class and width when open, and keeps the strip at 40px when collapsed", () => {
    const { container } = render(
      <MantineProvider>
        <PartsContext.Provider
          value={{
            classNames: { sidePanelLeft: "host-left" },
            styles: { sidePanelLeft: { width: 200 } },
          }}
        >
          <Harness />
        </PartsContext.Provider>
      </MantineProvider>,
    );

    const open = container.querySelector(".host-left") as HTMLElement;
    expect(open).toHaveAttribute("data-collapsed", "false");
    expect(open.style.width).toBe("200px");

    fireEvent.click(screen.getByRole("button", { name: "Hide Report Details" }));

    const closed = container.querySelector(".host-left") as HTMLElement;
    expect(closed).toHaveAttribute("data-collapsed", "true");
    expect(closed.style.width).toBe("var(--makereport-panel-rail-width, 40px)");
  });

  it("keeps the rail width a var() and carries host CSS variables when collapsed", () => {
    const { container } = render(
      <MantineProvider>
        <PartsContext.Provider
          value={{
            styles: {
              sidePanelLeft: {
                width: 360,
                "--makereport-panel-rail-width": "24px",
              } as CSSProperties,
            },
          }}
        >
          <Harness />
        </PartsContext.Provider>
      </MantineProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Hide Report Details" }));
    const closed = container.querySelector("[data-collapsed='true']") as HTMLElement;
    expect(closed.style.width).toBe("var(--makereport-panel-rail-width, 40px)");
    expect(closed.style.getPropertyValue("--makereport-panel-rail-width")).toBe("24px");
  });
});
