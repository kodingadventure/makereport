import { MantineProvider } from "@mantine/core";
import { render, renderHook, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useSampleParams } from "../hooks/use-sample-params";
import DataSettings from "./data-settings";

globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

const HINT = "If this data source needs parameters, enter them under Sample parameters below.";
const MESSAGE = "Could not read the fields of this data source: boom";
const WITH_VALUES = "The data could not be read with these values. Check them. boom";

function renderSettings(error: string | null, hasSampleParams = false) {
  const { result } = renderHook(() => useSampleParams(vi.fn()));
  render(
    <MantineProvider>
      <DataSettings
        selectedDataSource="orders"
        onDataSourceChange={vi.fn()}
        sources={["orders"]}
        error={error}
        errorDetail={error && "boom"}
        hasSampleParams={hasSampleParams}
        sampleParams={result.current}
      />
    </MantineProvider>,
  );
}

const source = () => screen.getByRole("combobox", { name: "Data Source" });

describe("DataSettings", () => {
  it("blames the data source when no sample parameters were sent", () => {
    renderSettings(MESSAGE);
    expect(source()).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByText(MESSAGE)).toBeInTheDocument();
    expect(screen.getByText(HINT)).toBeInTheDocument();
    expect(screen.queryByText(WITH_VALUES)).not.toBeInTheDocument();
  });

  it("points at the sample parameters, above Add parameter, when some were sent", () => {
    renderSettings(MESSAGE, true);
    expect(source()).not.toHaveAttribute("aria-invalid", "true");
    expect(screen.queryByText(MESSAGE)).not.toBeInTheDocument();
    expect(screen.queryByText(HINT)).not.toBeInTheDocument();
    const error = screen.getByText(WITH_VALUES);
    const add = screen.getByRole("button", { name: "Add parameter" });
    expect(error.compareDocumentPosition(add)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
  });

  it("shows no error and no hint when the fields were read", () => {
    renderSettings(null, true);
    expect(screen.queryByText(HINT)).not.toBeInTheDocument();
    expect(screen.queryByText(WITH_VALUES)).not.toBeInTheDocument();
  });
});
