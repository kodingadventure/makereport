import { describe, expect, it } from "vitest";
import { flattenSchemaToFields, pdfErrorMessage } from "./use-reports";
import type { SchemaNode } from "../types";

// Axios' isAxiosError() duck-types on `isAxiosError === true` — a plain
// object with a Blob-shaped response.data reproduces exactly what
// api.renderPDF's `responseType: "blob"` error path looks like, without
// needing the real AxiosError constructor plumbing.
function fakeBlobError(status: number, blob: Blob) {
  return { isAxiosError: true, response: { status, data: blob } };
}

describe("flattenSchemaToFields", () => {
  it("flattens flat schema without row wrapper", () => {
    const schema: SchemaNode[] = [
      { path: "id", type: "number" },
      { path: "name", type: "string" },
    ];
    const fields = flattenSchemaToFields(schema);
    expect(fields).toEqual([
      { name: "id", type: "float", label: "id" },
      { name: "name", type: "string", label: "name" },
    ]);
  });

  it("strips rows.[0]. prefix from array-wrapped schema", () => {
    const schema: SchemaNode[] = [
      {
        path: "rows",
        type: "array",
        children: [
          { path: "rows.[0].id", type: "number" },
          { path: "rows.[0].name", type: "string" },
        ],
      },
    ];
    const fields = flattenSchemaToFields(schema);
    expect(fields).toEqual([
      { name: "id", type: "float", label: "id" },
      { name: "name", type: "string", label: "name" },
    ]);
  });

  it("handles nested objects and arrays in row wrapper", () => {
    const schema: SchemaNode[] = [
      {
        path: "rows",
        type: "array",
        children: [
          {
            path: "rows.[0].customer",
            type: "object",
            children: [
              { path: "rows.[0].customer.name", type: "string" },
              { path: "rows.[0].customer.age", type: "number" },
            ],
          },
          {
            path: "rows.[0].items",
            type: "array",
            children: [{ path: "rows.[0].items.[0].sku", type: "string" }],
          },
        ],
      },
    ];
    const fields = flattenSchemaToFields(schema);
    expect(fields).toEqual([
      { name: "customer.name", type: "string", label: "customer.name" },
      { name: "customer.age", type: "float", label: "customer.age" },
      { name: "items.[0].sku", type: "string", label: "items.[0].sku" },
    ]);
  });

  it("maps null type to string and boolean stays boolean", () => {
    const schema: SchemaNode[] = [
      { path: "active", type: "boolean" },
      { path: "notes", type: "null" },
    ];
    const fields = flattenSchemaToFields(schema);
    expect(fields).toEqual([
      { name: "active", type: "boolean", label: "active" },
      { name: "notes", type: "string", label: "notes" },
    ]);
  });

  it("returns empty array for empty schema", () => {
    expect(flattenSchemaToFields([])).toEqual([]);
  });
});

describe("pdfErrorMessage", () => {
  it("extracts the server's error from a blob-shaped JSON error response", async () => {
    const blob = new Blob([JSON.stringify({ error: "weasyprint: command not found" })], {
      type: "application/json",
    });
    const message = await pdfErrorMessage(fakeBlobError(500, blob), "Failed to generate PDF");
    expect(message).toBe("weasyprint: command not found");
  });

  it("falls back to the generic message when the blob isn't JSON", async () => {
    const blob = new Blob(["<html>not json</html>"], { type: "text/html" });
    const message = await pdfErrorMessage(fakeBlobError(500, blob), "Failed to generate PDF");
    expect(message).toBe("Failed to generate PDF");
  });

  it("falls back to the generic message for a non-axios error", async () => {
    const message = await pdfErrorMessage(new Error("network down"), "Failed to generate PDF");
    expect(message).toBe("network down");
  });

  it("falls back to the fallback string for an unrecognized error shape", async () => {
    const message = await pdfErrorMessage("boom", "Failed to generate PDF");
    expect(message).toBe("Failed to generate PDF");
  });
});
