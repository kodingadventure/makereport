import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useSampleParams } from "../hooks/use-sample-params";
import SampleParamsInput from "./sample-params-input";

globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};
Element.prototype.scrollIntoView ??= () => {};

function Harness({
  initial,
  onCommit,
}: {
  initial: Record<string, unknown>;
  onCommit: (params: Record<string, unknown>) => void;
}) {
  const draft = useSampleParams(onCommit);
  return (
    <>
      <button onClick={() => draft.reset(initial)}>load</button>
      <SampleParamsInput draft={draft} />
    </>
  );
}

function renderInput(initial: Record<string, unknown> = {}) {
  const onCommit = vi.fn();
  render(
    <MantineProvider>
      <Harness initial={initial} onCommit={onCommit} />
    </MantineProvider>,
  );
  fireEvent.click(screen.getByRole("button", { name: "load" }));
  return onCommit;
}

const field = (name: string) => screen.getByRole("textbox", { name });

function choose(combobox: string, option: string) {
  fireEvent.click(screen.getByRole("combobox", { name: combobox }));
  fireEvent.click(screen.getByRole("option", { name: option, hidden: true }));
}

describe("SampleParamsInput", () => {
  it("adds a parameter and passes it on when the field is left", () => {
    const onCommit = renderInput();
    fireEvent.click(screen.getByRole("button", { name: "Add parameter" }));
    fireEvent.change(field("Name"), { target: { value: "id" } });
    fireEvent.change(field("Value"), { target: { value: "7" } });
    fireEvent.blur(field("Value"));
    expect(onCommit).toHaveBeenLastCalledWith({ id: "7" });

    choose("Type", "Number");
    expect(onCommit).toHaveBeenLastCalledWith({ id: 7 });

    choose("Type", "Yes/No");
    choose("Value", "No");
    expect(onCommit).toHaveBeenLastCalledWith({ id: false });

    fireEvent.click(screen.getByRole("button", { name: "Remove parameter id" }));
    expect(onCommit).toHaveBeenLastCalledWith({});
  });

  it("shows each message at its field", () => {
    renderInput({ id: 7 });
    fireEvent.change(field("Value"), { target: { value: "x" } });
    fireEvent.blur(field("Value"));
    expect(
      screen.getByText("Enter a number. For a very long number, use Text."),
    ).toBeInTheDocument();
  });

  it("switches between rows and JSON with the same values", () => {
    renderInput({ id: 7 });
    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    expect(JSON.parse((field("JSON") as HTMLTextAreaElement).value)).toEqual({ id: 7 });
    fireEvent.click(screen.getByRole("radio", { name: "Rows" }));
    expect(field("Value")).toHaveValue("7");
  });

  it("stays on wrong JSON and says what it expects", () => {
    const onCommit = renderInput();
    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    fireEvent.change(field("JSON"), { target: { value: "7" } });
    fireEvent.click(screen.getByRole("radio", { name: "Rows" }));
    expect(screen.getByRole("radio", { name: "JSON" })).toBeChecked();
    expect(screen.getByText('Enter a JSON object, such as {"id": 7}.')).toBeInTheDocument();
    expect(onCommit).not.toHaveBeenCalled();
  });

  it("disables Rows for values only JSON can hold", () => {
    renderInput({ ids: [1, 2] });
    expect(screen.getByRole("radio", { name: "Rows" })).toBeDisabled();
    expect(screen.getByRole("radio", { name: "JSON" })).toBeChecked();
    expect(screen.getByText("These values can only be edited as JSON.")).toBeInTheDocument();
  });
});
