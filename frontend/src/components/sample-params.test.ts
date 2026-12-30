import { describe, expect, it } from "vitest";
import {
  addRow,
  jsonFromParams,
  paramsFromJson,
  paramsFromRows,
  rowErrors,
  rowsFromParams,
  withDeclared,
  withMissingRows,
  withType,
  type ParamRow,
  type ParamType,
} from "./sample-params";

const row = (id: number, name: string, value: string, type: ParamType = "text"): ParamRow => ({
  id,
  name,
  type,
  value,
});

describe("paramsFromRows", () => {
  it("converts each type", () => {
    const rows = [
      row(1, "who", "7"),
      row(2, "id", " 7.5 ", "number"),
      row(3, "paid", "true", "boolean"),
      row(4, "void", "false", "boolean"),
    ];
    expect(paramsFromRows(rows)).toEqual({ who: "7", id: 7.5, paid: true, void: false });
  });

  it("ignores a row with no name and no value", () => {
    expect(paramsFromRows([row(1, "", ""), row(2, " ", "", "number")])).toEqual({});
  });

  it("keeps an empty text value and trims the name", () => {
    expect(paramsFromRows([row(1, " q ", "")])).toEqual({ q: "" });
  });

  it("keeps a name like __proto__ as a parameter", () => {
    const params = paramsFromRows([row(1, "__proto__", "x")]);
    expect(JSON.stringify(params)).toBe('{"__proto__":"x"}');
  });

  it("is null while a row is wrong", () => {
    expect(paramsFromRows([row(1, "", "x")])).toBeNull();
  });
});

describe("rowErrors", () => {
  it("asks for a name when there is a value", () => {
    expect(rowErrors([row(1, " ", "x")])).toEqual({ 1: { name: "required" } });
  });

  it("flags the second use of a name", () => {
    expect(rowErrors([row(1, "id", "1"), row(2, "id ", "2")])).toEqual({
      2: { name: "duplicate" },
    });
  });

  it.each(["", "  ", "seven", "Infinity", "NaN", "9007199254740993", "1e20"])(
    "rejects the number %j",
    (value) => {
      expect(rowErrors([row(1, "id", value, "number")])).toEqual({ 1: { value: "number" } });
    },
  );

  it.each(["0", "-3", "1.5", "9007199254740991"])("accepts the number %j", (value) => {
    expect(rowErrors([row(1, "id", value, "number")])).toEqual({});
  });
});

describe("rowsFromParams", () => {
  it("shows text, numbers and booleans as rows", () => {
    expect(rowsFromParams({ a: "x", b: 2, c: false })).toEqual([
      row(1, "a", "x"),
      row(2, "b", "2", "number"),
      row(3, "c", "false", "boolean"),
    ]);
  });

  it.each([[[1]], [{ x: 1 }], [null], [1e20]])("cannot show %j", (value) => {
    expect(rowsFromParams({ a: value })).toBeNull();
  });
});

describe("addRow and withType", () => {
  it("adds a blank text row with its own id", () => {
    expect(addRow([])).toEqual([row(1, "", "")]);
    expect(addRow([row(4, "a", "")])[1]).toEqual(row(5, "", ""));
  });

  it("keeps the typed value where the new type can show it", () => {
    expect(withType(row(1, "a", "7"), "number")).toEqual(row(1, "a", "7", "number"));
    expect(withType(row(1, "a", "7"), "boolean")).toEqual(row(1, "a", "true", "boolean"));
    expect(withType(row(1, "a", "false"), "boolean")).toEqual(row(1, "a", "false", "boolean"));
    expect(withType(row(1, "a", "true", "boolean"), "number")).toEqual(row(1, "a", "", "number"));
  });
});

const fixed = (id: number, name: string, value: string, type: ParamType = "text"): ParamRow => ({
  ...row(id, name, value, type),
  fixed: true,
});

describe("fixed rows", () => {
  it("are not sent and not wrong while empty, whatever their type", () => {
    const rows = [fixed(1, "who", ""), fixed(2, "id", "", "number"), fixed(3, "ok", "", "boolean")];
    expect(rowErrors(rows)).toEqual({});
    expect(paramsFromRows(rows)).toEqual({});
  });

  it("check a number that is filled in", () => {
    expect(rowErrors([fixed(1, "id", "seven", "number")])).toEqual({ 1: { value: "number" } });
  });

  it("make another row with the same name a duplicate, even while empty", () => {
    expect(rowErrors([row(2, "id", ""), fixed(1, "id", "", "number")])).toEqual({
      2: { name: "duplicate" },
    });
  });
});

describe("withDeclared", () => {
  const ID = { name: "id", type: "number" } as const;

  it("lists the declared parameters first, in their order", () => {
    const rows = [row(1, "extra", "x"), row(2, "id", "7", "number")];
    expect(withDeclared(rows, [{ name: "who", type: "text" }, ID])).toEqual([
      fixed(3, "who", ""),
      fixed(2, "id", "7", "number"),
      { ...row(1, "extra", "x"), fixed: false },
    ]);
  });

  it.each([
    ["of another type", row(1, "id", "7")],
    ["without a value", row(1, "id", "", "number")],
  ])("leaves a row %s as it is, with no fixed row", (_, plain) => {
    expect(withDeclared([plain], [ID])).toEqual([{ ...plain, fixed: false }]);
  });

  it("keeps an empty text value as a plain row, so it is still sent", () => {
    const rows = withDeclared([row(1, "q", "")], [{ name: "q", type: "text" }]);
    expect(rows).toEqual([{ ...row(1, "q", ""), fixed: false }]);
    expect(paramsFromRows(rows)).toEqual({ q: "" });
  });

  it("gives back a filled row when its declaration goes", () => {
    const rows = [fixed(1, "id", "7", "number"), fixed(2, "who", "")];
    expect(withDeclared(rows, [])).toEqual([{ ...row(1, "id", "7", "number"), fixed: false }]);
  });

  it("skips blank and repeated names and edits an unknown type as text", () => {
    const declared = [
      { name: " ", type: "text" },
      { name: "day", type: "date" },
      { name: "day", type: "number" },
    ] as unknown as Parameters<typeof withDeclared>[1];
    expect(withDeclared([], declared)).toEqual([fixed(1, "day", "")]);
  });

  it("brings a fixed row back once no row holds its name", () => {
    expect(withMissingRows([], [ID])).toEqual([fixed(1, "id", "", "number")]);
    expect(withMissingRows([row(1, "id", "a")], [ID])).toEqual([row(1, "id", "a")]);
  });
});

describe("paramsFromJson and jsonFromParams", () => {
  it("reads blank text as no parameters", () => {
    expect(paramsFromJson("  ")).toEqual({});
    expect(jsonFromParams({})).toBe("");
  });

  it("reads an object", () => {
    expect(paramsFromJson('{"id": 7}')).toEqual({ id: 7 });
    expect(paramsFromJson(jsonFromParams({ a: [1] }))).toEqual({ a: [1] });
  });

  it.each(["[]", "7", "null", '"x"', "{", "id=7"])("rejects %j", (text) => {
    expect(paramsFromJson(text)).toBeNull();
  });
});
