import { MantineProvider } from "@mantine/core";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import PreviewPaper from "./preview-paper";

function renderPaper(props: Omit<React.ComponentProps<typeof PreviewPaper>, "children">) {
  const { container } = render(
    <MantineProvider>
      <PreviewPaper {...props}>
        <iframe title="preview" />
      </PreviewPaper>
    </MantineProvider>,
  );
  return container.querySelector<HTMLElement>(".preview-sheet");
}

function expectSheet(sheet: HTMLElement | null, width: string, height: string) {
  expect(sheet?.style.width).toBe(width);
  expect(sheet?.style.height).toBe(height);
}

describe("PreviewPaper sheet size", () => {
  it("is an upright A4 page with the default margin when nothing is set", () => {
    const sheet = renderPaper({});
    expectSheet(sheet, "210mm", "297mm");
    expect(sheet?.style.padding).toBe("20mm 15mm");
    expect(screen.getByText("A4 · 210 × 297 mm · Portrait")).toBeInTheDocument();
  });

  it("takes a named size, written in the chosen unit", () => {
    const sheet = renderPaper({ page: { size: "A5", margin: "1cm" } });
    expectSheet(sheet, "148mm", "210mm");
    expect(screen.getByText("A5 · 14.8 × 21 cm · Portrait")).toBeInTheDocument();
  });

  it("swaps the sides for landscape", () => {
    const sheet = renderPaper({ page: { size: "Letter", orientation: "landscape" } });
    expectSheet(sheet, "11in", "8.5in");
    expect(screen.getByText("Letter · 279.4 × 215.9 mm · Landscape")).toBeInTheDocument();
  });

  it("takes a custom size as it is, without an orientation", () => {
    const sheet = renderPaper({
      page: { size: "Custom", orientation: "landscape", width: "100mm", height: "15cm" },
    });
    expectSheet(sheet, "100mm", "15cm");
    expect(screen.getByText("Custom · 100 × 150 mm")).toBeInTheDocument();
  });

  it.each([
    { width: "", height: "150mm" },
    { width: "100mm", height: "0mm" },
    { width: "wide", height: "150mm" },
  ])("falls back to an upright A4 for the custom size $width by $height", (sides) => {
    const sheet = renderPaper({ page: { size: "Custom", orientation: "landscape", ...sides } });
    expectSheet(sheet, "210mm", "297mm");
    expect(screen.getByText("A4 · 210 × 297 mm · Portrait")).toBeInTheDocument();
  });
});

describe("PreviewPaper margin", () => {
  it("pads each side of the sheet by the page margin", () => {
    const sheet = renderPaper({ page: { margin: "10mm 20mm 30mm 40mm" } });
    expect(sheet?.style.paddingTop).toBe("10mm");
    expect(sheet?.style.paddingRight).toBe("20mm");
    expect(sheet?.style.paddingBottom).toBe("30mm");
    expect(sheet?.style.paddingLeft).toBe("40mm");
  });
});

describe("PreviewPaper with @page in the template CSS", () => {
  it("shows the plain preview without a size line", () => {
    const sheet = renderPaper({ css: "@page { size: A5; }" });
    expect(sheet).toBeNull();
    expect(screen.getByTitle("preview")).toBeInTheDocument();
    expect(screen.queryByText(/210/)).not.toBeInTheDocument();
  });

  it("ignores an @page rule inside a comment", () => {
    expect(renderPaper({ css: "/* @page { size: A5; } */ td { color: red; }" })).not.toBeNull();
  });
});
