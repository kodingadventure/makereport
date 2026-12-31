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

describe("PreviewPanel notices", () => {
  const FAILED = "The preview failed. Fix the problem in the error message, then click Refresh.";
  const EMPTY_TEMPLATE = "The template is still empty. Write it on the HTML Template tab.";
  const NOT_RENDERED = "Click Refresh to render the preview";
  const PAGE_HINT = "The preview is one long page. The PDF has the real page numbers.";
  const frame = () => screen.queryByTitle("Report preview");

  it.each([
    [FAILED, { previewHtml: null, failed: true, emptyTemplate: true }],
    [EMPTY_TEMPLATE, { previewHtml: null, emptyTemplate: true }],
    [EMPTY_TEMPLATE, { previewHtml: "<p></p>", emptyTemplate: true, hasPageNumbers: true }],
    [NOT_RENDERED, { previewHtml: null, hasPageNumbers: true }],
  ])("shows only %j, with Refresh", (message, props) => {
    renderPanel({ ...props, onRefresh: vi.fn() });
    expect(screen.getByText(message)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Refresh" })).toBeInTheDocument();
    expect(frame()).not.toBeInTheDocument();
    expect(screen.queryByText(PAGE_HINT)).not.toBeInTheDocument();
  });

  it("keeps the frame for a template that renders to nothing", () => {
    renderPanel({ previewHtml: "<html></html>" });
    expect(frame()).toBeInTheDocument();
    expect(screen.queryByText(PAGE_HINT)).not.toBeInTheDocument();
  });

  it("explains page numbers above the frame", () => {
    renderPanel({ previewHtml: "<p>x</p>", hasPageNumbers: true });
    expect(screen.getByText(PAGE_HINT)).toBeInTheDocument();
    expect(frame()).toBeInTheDocument();
  });
});

describe("PreviewPanel failed preview", () => {
  const FAILED = "The preview failed. Fix the problem in the error message, then click Refresh.";
  const DATA_FAILED = "The data could not be read. Check Data Settings on the left.";

  it.each([
    ["the template", {}, FAILED],
    ["the data", { dataFailed: true }, DATA_FAILED],
    ["the data, while it is read again", { dataFailed: true, dataPending: true }, DATA_FAILED],
  ])("blames %s", (_name, props, message) => {
    renderPanel({ previewHtml: null, failed: true, ...props });
    expect(screen.getByText(message)).toBeInTheDocument();
  });

  it("blames nothing while the data is first read", () => {
    renderPanel({ previewHtml: null, failed: true, dataPending: true });
    expect(screen.queryByText(FAILED)).not.toBeInTheDocument();
    expect(screen.queryByText(DATA_FAILED)).not.toBeInTheDocument();
  });
});
