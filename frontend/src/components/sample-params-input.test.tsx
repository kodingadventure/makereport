import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useSampleParams } from "../hooks/use-sample-params";
import { LabelsProvider } from "../i18n/labels";
import type { DeclaredParams } from "../types";
import SampleParamsInput from "./sample-params-input";

globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};
Element.prototype.scrollIntoView ??= () => {};

function Harness({
  initial,
  declared,
  onCommit,
  fetchError,
}: {
  fetchError?: string;
  initial: Record<string, unknown>;
  declared?: DeclaredParams;
  onCommit: (params: Record<string, unknown>) => void;
}) {
  const draft = useSampleParams(onCommit, declared);
  return (
    <>
      <button onClick={() => draft.reset(initial, "orders")}>load</button>
      <SampleParamsInput draft={draft} fetchError={fetchError} />
    </>
  );
}

function renderInput(
  initial: Record<string, unknown> = {},
  declared?: DeclaredParams,
  fetchError?: string,
) {
  const onCommit = vi.fn();
  render(
    <MantineProvider>
      <Harness initial={initial} declared={declared} onCommit={onCommit} fetchError={fetchError} />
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

  it("shows why the data could not be read in both forms", () => {
    renderInput({ id: 7 }, undefined, "no such invoice");
    expect(screen.getByText("no such invoice")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    expect(screen.getByText("no such invoice")).toBeInTheDocument();
  });

  it("says in both forms that a parameter is not a template field", () => {
    renderInput();
    const note = "You can't use a parameter as {{name}} in the template.";
    expect(screen.getByText(/^Only used in the designer\./)).toHaveTextContent(note);
    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    expect(screen.getByText(/^Only used in the designer\./)).toHaveTextContent(note);
  });

  it("says when a parameter is worth adding if none is declared, only in Rows", () => {
    renderInput();
    expect(screen.getByText(/^If you know a parameter this data source reads/)).toBeInTheDocument();
    expect(screen.queryByText("Known parameters")).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    expect(screen.queryByText(/^If you know/)).not.toBeInTheDocument();
  });

  it("disables Rows for values only JSON can hold", () => {
    renderInput({ ids: [1, 2] });
    expect(screen.getByRole("radio", { name: "Rows" })).toBeDisabled();
    expect(screen.getByRole("radio", { name: "JSON" })).toBeChecked();
    expect(screen.getByText("These values can only be edited as JSON.")).toBeInTheDocument();
  });
});

describe("SampleParamsInput with declared parameters", () => {
  const DECLARED: DeclaredParams = {
    orders: [
      { name: "id", type: "number" },
      { name: "paid", type: "boolean" },
    ],
  };

  it("keeps the declared parameters apart from the ones added by hand", () => {
    renderInput({ foo: "test" }, DECLARED, "no such invoice");
    const order = [
      screen.getByText("Known parameters"),
      screen.getByText("id"),
      screen.getByText("no such invoice"),
      screen.getByText(/^If you know another parameter, add it here\./),
      screen.getByDisplayValue("foo"),
      screen.getByRole("button", { name: "Add parameter" }),
    ];
    for (const [index, element] of order.slice(1).entries()) {
      expect(order[index].compareDocumentPosition(element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
    }
  });

  it("shows a fixed row with only its value to fill in", () => {
    const onCommit = renderInput({}, DECLARED);
    expect(screen.getByText("id")).toBeInTheDocument();
    expect(screen.getByText("Number")).toBeInTheDocument();
    expect(screen.queryByRole("textbox", { name: "Name" })).not.toBeInTheDocument();
    expect(screen.queryByRole("combobox", { name: "Type" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Remove parameter/ })).not.toBeInTheDocument();

    fireEvent.change(field("id"), { target: { value: "7" } });
    fireEvent.blur(field("id"));
    expect(onCommit).toHaveBeenLastCalledWith({ id: 7 });
    fireEvent.change(field("id"), { target: { value: "" } });
    fireEvent.blur(field("id"));
    expect(onCommit).toHaveBeenLastCalledWith({});
  });

  it("starts Yes/No without a choice and can clear it again", () => {
    const onCommit = renderInput({}, DECLARED);
    const paid = () => screen.getByRole("combobox", { name: "paid" });
    expect(paid()).toHaveValue("");
    choose("paid", "No");
    expect(onCommit).toHaveBeenLastCalledWith({ paid: false });
    // Mantine's clear button has no accessible name.
    const boxes = paid().closest(".mantine-Paper-root")!;
    fireEvent.click(boxes.querySelector("button")!);
    expect(paid()).toHaveValue("");
    expect(onCommit).toHaveBeenLastCalledWith({});
  });

  it("says a name is used when another row takes a fixed one", () => {
    renderInput({}, DECLARED);
    fireEvent.click(screen.getByRole("button", { name: "Add parameter" }));
    fireEvent.change(field("Name"), { target: { value: "id" } });
    fireEvent.blur(field("Name"));
    expect(screen.getByText("This name is already used.")).toBeInTheDocument();
  });

  it("brings the fixed rows back after JSON", () => {
    renderInput({ id: 7, who: "x" }, DECLARED);
    fireEvent.click(screen.getByRole("radio", { name: "JSON" }));
    expect(JSON.parse((field("JSON") as HTMLTextAreaElement).value)).toEqual({ id: 7, who: "x" });
    expect(field("JSON")).toHaveAttribute("placeholder", '{"id": 7}');
    fireEvent.click(screen.getByRole("radio", { name: "Rows" }));
    expect(field("id")).toHaveValue("7");
    expect(screen.getByRole("combobox", { name: "paid" })).toHaveValue("");
    expect(field("Name")).toHaveValue("who");
  });
});

describe("SampleParamsInput in Indonesian", () => {
  it("keeps the Handlebars braces around the example", () => {
    render(
      <MantineProvider>
        <LabelsProvider locale="id">
          <Harness initial={{}} onCommit={vi.fn()} />
        </LabelsProvider>
      </MantineProvider>,
    );
    expect(screen.getByText(/^Hanya dipakai di designer\./)).toHaveTextContent(
      "tidak bisa dipakai sebagai {{nama}} di template.",
    );
  });
});
