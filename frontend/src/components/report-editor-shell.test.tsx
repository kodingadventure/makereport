import { MantineProvider } from "@mantine/core";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import ReportEditorShell from "./report-editor-shell";

type Collapsed = boolean | { left?: boolean; right?: boolean };

function shell(defaultPanelsCollapsed?: Collapsed, loading = false) {
  return (
    <MantineProvider>
      <ReportEditorShell
        defaultPanelsCollapsed={defaultPanelsCollapsed}
        loading={loading}
        error={null}
        onCloseError={() => {}}
        header={null}
        reportSettings={null}
        dataSettings={null}
        pageSettings={null}
        fieldsPanel={null}
        tabs={[]}
        activeTab={null}
        onTabChange={() => {}}
      />
    </MantineProvider>
  );
}

function renderShell(defaultPanelsCollapsed?: Collapsed) {
  return render(shell(defaultPanelsCollapsed));
}

const SHOW_LEFT = { name: "Show Report Details" };
const SHOW_RIGHT = { name: "Show Available Fields" };

describe("ReportEditorShell defaultPanelsCollapsed", () => {
  it("true collapses both panels", () => {
    renderShell(true);
    expect(screen.getByRole("button", SHOW_LEFT)).toBeInTheDocument();
    expect(screen.getByRole("button", SHOW_RIGHT)).toBeInTheDocument();
  });

  it("{ right: true } collapses only the right panel", () => {
    renderShell({ right: true });
    expect(screen.queryByRole("button", SHOW_LEFT)).not.toBeInTheDocument();
    expect(screen.getByRole("button", SHOW_RIGHT)).toBeInTheDocument();
  });

  it("without the prop both panels are open", () => {
    renderShell();
    expect(screen.queryByRole("button", SHOW_LEFT)).not.toBeInTheDocument();
    expect(screen.queryByRole("button", SHOW_RIGHT)).not.toBeInTheDocument();
  });

  it("reads the prop when loading finishes, not at first mount", () => {
    // The custom element renders before a React wrapper sets the property.
    const { rerender } = render(shell(undefined, true));
    rerender(shell(true, true));
    rerender(shell(true, false));
    expect(screen.getByRole("button", SHOW_LEFT)).toBeInTheDocument();
    expect(screen.getByRole("button", SHOW_RIGHT)).toBeInTheDocument();
  });
});
