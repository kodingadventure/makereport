import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import DesignerHeader from "./designer-header";

function renderHeader(props: Partial<React.ComponentProps<typeof DesignerHeader>> = {}) {
  const onBack = vi.fn();
  const utils = render(
    <MantineProvider>
      <DesignerHeader
        title="T"
        saving={false}
        rendering={false}
        dirty={false}
        hasSaved={false}
        onBack={onBack}
        onGeneratePDF={vi.fn()}
        onSave={vi.fn()}
        {...props}
      />
    </MantineProvider>,
  );
  return { onBack, ...utils };
}

describe("DesignerHeader", () => {
  it("has no Preview button", () => {
    renderHeader();
    expect(screen.queryByRole("button", { name: "Preview" })).not.toBeInTheDocument();
  });

  it("shows Back and Download PDF by default and Back calls onBack", () => {
    const { onBack } = renderHeader();
    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(onBack).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "Download PDF" })).toBeInTheDocument();
  });

  it("hides the buttons when set to false", () => {
    renderHeader({ backButton: false, downloadPdfButton: false });
    expect(screen.queryByRole("button", { name: "Back" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Download PDF" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Save Report" })).toBeInTheDocument();
  });

  it("hides Save Report when saveButton is false", () => {
    renderHeader({ saveButton: false });
    expect(screen.queryByRole("button", { name: "Save Report" })).not.toBeInTheDocument();
  });

  it("lets saveButton override the label and onClick", () => {
    const onSave = vi.fn();
    const onClick = vi.fn();
    renderHeader({ onSave, saveButton: { children: "Simpan", onClick } });
    expect(screen.queryByRole("button", { name: "Save Report" })).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    expect(onClick).toHaveBeenCalledTimes(1);
    expect(onSave).not.toHaveBeenCalled();
  });

  it("lets ButtonProps override the labels", () => {
    renderHeader({
      backButton: { children: "Close" },
      downloadPdfButton: { children: "Export" },
    });
    expect(screen.getByRole("button", { name: "Close" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Back" })).not.toBeInTheDocument();
  });

  it("shows an empty save state before the first save", () => {
    renderHeader();
    expect(screen.getByRole("status")).toBeEmptyDOMElement();
  });

  it("says when there are unsaved changes, saved before or not", () => {
    renderHeader({ dirty: true, hasSaved: true });
    expect(screen.getByRole("status")).toHaveTextContent("Unsaved changes");
  });

  it("says Saved once a save has happened and nothing changed since", () => {
    renderHeader({ hasSaved: true });
    expect(screen.getByRole("status")).toHaveTextContent("Saved");
  });

  it("has no save state when the host hides or replaces Save", () => {
    const { unmount } = renderHeader({ dirty: true, saveButton: false });
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
    unmount();
    renderHeader({ dirty: true, saveButton: { onClick: vi.fn() } });
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
  });

  it("keeps the save state when the host only restyles Save", () => {
    renderHeader({ dirty: true, saveButton: { children: "Simpan" } });
    expect(screen.getByRole("status")).toHaveTextContent("Unsaved changes");
  });
});
