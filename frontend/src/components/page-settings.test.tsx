import { useState } from "react";
import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen } from "@testing-library/react";
import { beforeAll, describe, expect, it, vi } from "vitest";
import type { PageSettings as PageSettingsModel } from "../types";
import MarginInput from "./margin-input";
import PageSettings from "./page-settings";

beforeAll(() => {
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
  Element.prototype.scrollIntoView ??= () => {};
});

function renderPage(initial: PageSettingsModel) {
  const onChange = vi.fn();
  function Host() {
    const [page, setPage] = useState(initial);
    return (
      <PageSettings
        page={page}
        onChange={(next) => {
          onChange(next);
          setPage(next);
        }}
      />
    );
  }
  render(
    <MantineProvider env="test">
      <Host />
    </MantineProvider>,
  );
  return onChange;
}

const field = (name: string) => screen.getByRole<HTMLInputElement>("textbox", { name });

function pick(label: string, option: string) {
  fireEvent.click(screen.getByRole("combobox", { name: label }));
  fireEvent.click(screen.getByRole("option", { name: option }));
}

function type(name: string, value: string) {
  fireEvent.focus(field(name));
  fireEvent.change(field(name), { target: { value } });
}

const custom = { size: "Custom", margin: "14mm 12mm", width: "210mm", height: "297mm" };

describe("PageSettings", () => {
  it("does not change an old report when it is only opened and clicked through", () => {
    const onChange = renderPage({
      size: "Custom",
      margin: "14mm 12mm",
      width: "8.5in",
      height: "100",
    });
    expect(field("Width").value).toBe("215.9 mm");
    expect(field("Height").value).toBe("");
    for (const name of ["Width", "Height", "Top"]) {
      fireEvent.focus(field(name));
      fireEvent.blur(field(name));
    }
    expect(onChange).not.toHaveBeenCalled();
  });

  it("hides Orientation for a custom size and shows each unit as a suffix", () => {
    renderPage(custom);
    expect(screen.queryByRole("combobox", { name: "Orientation" })).not.toBeInTheDocument();
    expect(field("Width").value).toBe("210 mm");
    expect(field("Top").value).toBe("14 mm");
    expect(screen.getAllByRole("combobox", { name: "Unit" })).toHaveLength(1);
  });

  it("converts margins and size in one change", () => {
    const onChange = renderPage(custom);
    pick("Unit", "cm");
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(onChange).toHaveBeenLastCalledWith({
      size: "Custom",
      margin: "1.4cm 1.2cm",
      width: "21cm",
      height: "29.7cm",
    });
    expect(field("Width").value).toBe("21 cm");
    expect(field("Top").value).toBe("1.4 cm");
  });

  it("shows the same numbers after switching the unit and back", () => {
    const onChange = renderPage(custom);
    pick("Unit", "in");
    pick("Unit", "mm");
    expect(onChange).toHaveBeenLastCalledWith(custom);
    expect(field("Width").value).toBe("210 mm");
  });

  it("starts a custom size from the size before it", () => {
    const onChange = renderPage({ size: "A4", orientation: "landscape", margin: "20mm 15mm" });
    pick("Page Size", "Custom");
    expect(onChange).toHaveBeenLastCalledWith({
      size: "Custom",
      orientation: "landscape",
      margin: "20mm 15mm",
      width: "297mm",
      height: "210mm",
    });
    pick("Page Size", "Custom");
    expect(onChange).toHaveBeenCalledTimes(1);
  });

  it("rewrites only the edited side, in the page unit", () => {
    const onChange = renderPage({ ...custom, width: "8.5in", height: "11in" });
    type("Width", "100.");
    expect(field("Width").value).toBe("100. mm");
    type("Width", "100.5");
    expect(onChange).toHaveBeenLastCalledWith({ ...custom, width: "100.5mm", height: "11in" });
  });

  it("explains an unusable size and stores a cleared one as empty", () => {
    const onChange = renderPage({ ...custom, width: "0mm" });
    const error = "Enter a size. Until then the PDF is A4.";
    expect(screen.getAllByText(error)).toHaveLength(1);
    type("Height", "");
    expect(onChange).toHaveBeenLastCalledWith({ ...custom, width: "0mm", height: "" });
    expect(screen.getAllByText(error)).toHaveLength(2);
  });

  it.each([
    ["unlocked equal sides", "10mm", true],
    ["locked sides", "10mm", false],
    ["no stored margin", "", false],
  ])("keeps the lock when the unit changes: %s", (_name, margin, unlock) => {
    renderPage({ size: "A4", margin });
    const lock = screen.getByRole("button", { name: "Toggle uniform margin" });
    if (unlock) fireEvent.click(lock);
    const before = lock.innerHTML;
    pick("Unit", "cm");
    expect(lock.innerHTML).toBe(before);
  });

  it("follows the unit back to where an edit left the margin", () => {
    renderPage({ size: "A4", margin: "10mm" });
    type("Top", "20");
    fireEvent.blur(field("Top"));
    pick("Unit", "cm");
    pick("Unit", "mm");
    expect(field("Top").value).toBe("20 mm");
  });
});

describe("MarginInput on its own", () => {
  it("keeps its Unit select and converts with it", () => {
    const onChange = vi.fn();
    render(
      <MantineProvider env="test">
        <MarginInput value="0mm 20mm" onChange={onChange} />
      </MantineProvider>,
    );
    expect(field("Right").value).toBe("20 mm");
    pick("Unit", "cm");
    expect(onChange).toHaveBeenLastCalledWith("0cm 2cm");
  });
});
