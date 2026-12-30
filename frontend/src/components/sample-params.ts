// The sample parameters draft: rows or JSON text, and the params they stand for.
import type { DataSourceParam, ParamType } from "../types";

export type { ParamType };

export type SampleParams = Record<string, unknown>;

export interface ParamRow {
  id: number;
  name: string;
  type: ParamType;
  // As typed; "true" or "false" for a boolean.
  value: string;
  // The data source declares it: the name and type are not editable, and an
  // empty value means the parameter is not sent.
  fixed?: boolean;
}

export interface RowError {
  name?: "required" | "duplicate";
  value?: "number";
}

export type RowErrors = Record<number, RowError>;

// A number the designer can send as typed: finite, and not an integer too long
// to keep every digit.
function isExactNumber(value: number): boolean {
  return Number.isFinite(value) && (!Number.isInteger(value) || Number.isSafeInteger(value));
}

function parseNumber(text: string): number | null {
  const value = Number(text);
  return text.trim() && isExactNumber(value) ? value : null;
}

const isBlank = (row: ParamRow) => row.value === "" && (row.fixed || !row.name.trim());

export function rowErrors(rows: ParamRow[]): RowErrors {
  const errors: RowErrors = {};
  // A fixed row holds its name even while it is empty.
  const seen = new Set(rows.filter((row) => row.fixed).map((row) => row.name));
  for (const row of rows.filter((item) => !isBlank(item))) {
    const name = row.name.trim();
    const error: RowError = {};
    if (!row.fixed) {
      if (!name) error.name = "required";
      else if (seen.has(name)) error.name = "duplicate";
      seen.add(name);
    }
    if (row.type === "number" && parseNumber(row.value) === null) error.value = "number";
    if (error.name || error.value) errors[row.id] = error;
  }
  return errors;
}

function rowValue(row: ParamRow): unknown {
  if (row.type === "number") return parseNumber(row.value);
  if (row.type === "boolean") return row.value === "true";
  return row.value;
}

// The params the rows stand for, or null while a row is wrong.
export function paramsFromRows(rows: ParamRow[]): SampleParams | null {
  if (Object.keys(rowErrors(rows)).length > 0) return null;
  const filled = rows.filter((row) => !isBlank(row));
  return Object.fromEntries(filled.map((row) => [row.name.trim(), rowValue(row)]));
}

function rowType(value: unknown): ParamType | null {
  if (typeof value === "string") return "text";
  if (typeof value === "boolean") return "boolean";
  return typeof value === "number" && isExactNumber(value) ? "number" : null;
}

// The rows that show the params, or null when a value can only be written as JSON.
export function rowsFromParams(params: SampleParams): ParamRow[] | null {
  const rows: ParamRow[] = [];
  for (const [name, value] of Object.entries(params)) {
    const type = rowType(value);
    if (!type) return null;
    rows.push({ id: rows.length + 1, name, type, value: String(value) });
  }
  return rows;
}

const nextId = (rows: ParamRow[]) => Math.max(0, ...rows.map((row) => row.id)) + 1;

export function addRow(rows: ParamRow[]): ParamRow[] {
  return [...rows, { id: nextId(rows), name: "", type: "text", value: "" }];
}

// One declaration per name, without blank names; a type the designer does not
// know is edited as text.
function usable(declared: readonly DataSourceParam[]): DataSourceParam[] {
  const byName = new Map<string, DataSourceParam>();
  for (const { name, type } of declared) {
    const key = name.trim();
    if (!key || byName.has(key)) continue;
    const known = type === "number" || type === "boolean" ? type : "text";
    byName.set(key, { name: key, type: known });
  }
  return [...byName.values()];
}

// Puts the fixed rows first, in the declared order, adding an empty one for each
// declared name no row holds. A name another row holds gets none.
export function withMissingRows(
  rows: ParamRow[],
  declared: readonly DataSourceParam[],
): ParamRow[] {
  let id = nextId(rows);
  const fixed = usable(declared).flatMap(({ name, type }) => {
    const own = rows.find((row) => row.fixed && row.name === name);
    if (own) return [own];
    if (rows.some((row) => row.name.trim() === name)) return [];
    return [{ id: id++, name, type, value: "", fixed: true }];
  });
  return [...fixed, ...rows.filter((row) => !row.fixed)];
}

// Takes a data source's declarations: a row with a declared name, the declared
// type and a value becomes the fixed row. Every other filled row stays as it is,
// so nothing typed or stored is changed or lost.
export function withDeclared(rows: ParamRow[], declared: readonly DataSourceParam[]): ParamRow[] {
  const next = rows
    .filter((row) => !row.fixed || row.value !== "")
    .map((row) => ({ ...row, fixed: false }));
  for (const { name, type } of usable(declared)) {
    const match = next.find(
      (row) => row.name.trim() === name && row.type === type && row.value !== "",
    );
    if (match) Object.assign(match, { name, fixed: true });
  }
  return withMissingRows(next, declared);
}

// Changes a row's type, keeping the typed value where the new type can show it.
export function withType(row: ParamRow, type: ParamType): ParamRow {
  if (type === row.type) return row;
  if (type === "boolean") return { ...row, type, value: row.value === "false" ? "false" : "true" };
  return { ...row, type, value: row.type === "boolean" ? "" : row.value };
}

// The params the JSON text stands for: none when it is blank, null when it is
// not a JSON object.
export function paramsFromJson(text: string): SampleParams | null {
  if (!text.trim()) return {};
  try {
    const value: unknown = JSON.parse(text);
    const isObject = typeof value === "object" && value !== null && !Array.isArray(value);
    return isObject ? (value as SampleParams) : null;
  } catch {
    return null;
  }
}

export function jsonFromParams(params: SampleParams): string {
  return Object.keys(params).length > 0 ? JSON.stringify(params, null, 2) : "";
}
