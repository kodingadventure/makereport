import { describe, expect, it } from "vitest";
import {
  addRow,
  jsonFromParams,
  paramsFromJson,
  paramsFromRows,
  rowErrors,
  rowsFromParams,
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
