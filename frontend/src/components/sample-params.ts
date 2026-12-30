// The sample parameters draft: rows or JSON text, and the params they stand for.

export type SampleParams = Record<string, unknown>;

export type ParamType = "text" | "number" | "boolean";

export interface ParamRow {
  id: number;
  name: string;
  type: ParamType;
  // As typed; "true" or "false" for a boolean.
  value: string;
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

const isBlank = (row: ParamRow) => !row.name.trim() && row.value === "";

export function rowErrors(rows: ParamRow[]): RowErrors {
  const errors: RowErrors = {};
  const seen = new Set<string>();
  for (const row of rows.filter((item) => !isBlank(item))) {
    const name = row.name.trim();
    const error: RowError = {};
    if (!name) error.name = "required";
    else if (seen.has(name)) error.name = "duplicate";
    seen.add(name);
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

export function addRow(rows: ParamRow[]): ParamRow[] {
  const id = Math.max(0, ...rows.map((row) => row.id)) + 1;
  return [...rows, { id, name: "", type: "text", value: "" }];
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
