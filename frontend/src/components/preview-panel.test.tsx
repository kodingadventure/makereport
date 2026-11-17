import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { PartsContext } from "../host/parts";
import PreviewPanel from "./preview-panel";

function renderPanel(props: React.ComponentProps<typeof PreviewPanel>) {
  return render(
    <MantineProvider>
      <PreviewPanel {...props} />
    </MantineProvider>,
  );
}

const TITLE = "Some images, fonts or stylesheets were blocked";

describe("PreviewPanel blocked URLs warning", () => {
  it("shows the alert and URLs when blockedUrls is non-empty", () => {
    renderPanel({ previewHtml: "<p>x</p>", blockedUrls: ["https://evil.com/a.png"] });
    expect(screen.getByText(TITLE)).toBeInTheDocument();
    expect(screen.getByText("https://evil.com/a.png")).toBeInTheDocument();
  });

  it("hides the alert when blockedUrls is empty", () => {
    renderPanel({ previewHtml: "<p>x</p>", blockedUrls: [] });
    expect(screen.queryByText(TITLE)).not.toBeInTheDocument();
  });
});

describe("PreviewPanel Refresh button", () => {
  it("shows Refresh in the empty state and calls onRefresh", () => {
    const onRefresh = vi.fn();
    renderPanel({ previewHtml: null, onRefresh });
    expect(screen.getByText("Click Refresh to render the preview")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
    expect(onRefresh).toHaveBeenCalledTimes(1);
  });

  it("shows Refresh when a preview is rendered and calls onRefresh", () => {
    const onRefresh = vi.fn();
    renderPanel({ previewHtml: "<p>x</p>", onRefresh });
    fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
    expect(onRefresh).toHaveBeenCalledTimes(1);
  });

  it("hides Refresh without onRefresh", () => {
    renderPanel({ previewHtml: "<p>x</p>" });
    expect(screen.queryByRole("button", { name: "Refresh" })).not.toBeInTheDocument();
    renderPanel({ previewHtml: null });
    expect(screen.queryByRole("button", { name: "Refresh" })).not.toBeInTheDocument();
  });
});

describe("PreviewPanel previewPanel seam", () => {
  it.each([
    ["empty", null],
    ["filled", "<p>x</p>"],
  ])("applies the host class in the %s state", (_name, previewHtml) => {
    const { container } = render(
      <MantineProvider>
        <PartsContext.Provider value={{ classNames: { previewPanel: "host-preview" } }}>
          <PreviewPanel previewHtml={previewHtml} />
        </PartsContext.Provider>
      </MantineProvider>,
    );
    expect(container.querySelector(".host-preview")).not.toBeNull();
  });
});
