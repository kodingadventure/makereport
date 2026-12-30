import { MantineProvider } from "@mantine/core";
import { render, renderHook, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useSampleParams } from "../hooks/use-sample-params";
import ReportSettings from "./report-settings";

globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

const HINT = "If this data source needs parameters, enter them under Sample parameters below.";

function renderSettings(dataSourceError: string | null) {
  const { result } = renderHook(() => useSampleParams(vi.fn()));
  render(
    <MantineProvider>
      <ReportSettings
        name=""
        onNameChange={vi.fn()}
        description=""
        onDescriptionChange={vi.fn()}
        slug=""
        onSlugChange={vi.fn()}
        selectedDataSource="orders"
        onDataSourceChange={vi.fn()}
        sources={["orders"]}
        dataSourceError={dataSourceError}
        sampleParams={result.current}
      />
    </MantineProvider>,
  );
}

describe("ReportSettings", () => {
  it("points at the sample parameters when the fields cannot be read", () => {
    renderSettings("Could not load fields: boom");
    expect(screen.getByText("Could not load fields: boom")).toBeInTheDocument();
    expect(screen.getByText(HINT)).toBeInTheDocument();
  });

  it("shows no hint without an error", () => {
    renderSettings(null);
    expect(screen.queryByText(HINT)).not.toBeInTheDocument();
  });
});
