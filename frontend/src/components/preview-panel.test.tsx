import { MantineProvider } from "@mantine/core";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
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
