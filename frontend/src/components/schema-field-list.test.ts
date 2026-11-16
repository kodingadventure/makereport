import { describe, expect, it } from "vitest";
import { buildSchemaMap } from "./schema-utils";
import { describeSchemaFields } from "./schema-field-list";
import type { SchemaNode } from "../types";

// The real-world shape: a root array data source (e.g. a list of users)
// gets wrapped in a synthetic "rows" node by InferSchema.
const rowsSchema: SchemaNode[] = [
  {
    path: "rows",
    type: "array",
    children: [
      { path: "rows.[0].name", type: "string" },
      { path: "rows.[0].email", type: "string" },
      { path: "rows.[0].id", type: "number" },
    ],
  },
];

// A typical schema: a nested object, an array of objects, and a scalar.
const mixedSchema: SchemaNode[] = [
  {
    path: "customer",
    type: "object",
    children: [
      { path: "customer.name", type: "string" },
      { path: "customer.email", type: "string" },
    ],
  },
  {
    path: "orders",
    type: "array",
    children: [
      { path: "orders.[0].id", type: "number" },
      { path: "orders.[0].total", type: "number" },
    ],
  },
  { path: "company", type: "string" },
];

describe("describeSchemaFields", () => {
  it("returns nothing for an empty schema", () => {
    expect(describeSchemaFields({})).toEqual([]);
  });

  it("wraps row fields in an {{#each}} snippet instead of a bare mustache", () => {
    const entries = describeSchemaFields(buildSchemaMap(rowsSchema));

    const rows = entries.find((e) => e.path === "rows");
    expect(rows?.type).toBe("array");
    expect(rows?.snippet).toBe("{{#each rows}}...{{/each}}");
    expect(rows?.depth).toBe(0);

    const name = entries.find((e) => e.path === "name");
    expect(name?.snippet).toBe("{{name}}");
    expect(name?.depth).toBe(1);
    expect(entries.find((e) => e.path === "email")?.snippet).toBe("{{email}}");
    expect(entries.find((e) => e.path === "id")?.snippet).toBe("{{id}}");
  });

  it("keeps object fields flat with a dotted path and no {{#each}} needed", () => {
    const entries = describeSchemaFields(buildSchemaMap(mixedSchema));

    const customerName = entries.find((e) => e.path === "customer.name");
    expect(customerName?.snippet).toBe("{{customer.name}}");
    expect(customerName?.depth).toBe(0);
  });

  it("wraps nested array fields and resets the dotted prefix under them", () => {
    const entries = describeSchemaFields(buildSchemaMap(mixedSchema));

    const orders = entries.find((e) => e.path === "orders");
    expect(orders?.snippet).toBe("{{#each orders}}...{{/each}}");

    const total = entries.find((e) => e.path === "total");
    expect(total?.snippet).toBe("{{total}}");
    expect(total?.depth).toBe(1);
  });

  it("shows top-level primitives as plain mustaches", () => {
    const entries = describeSchemaFields(buildSchemaMap(mixedSchema));
    const company = entries.find((e) => e.path === "company");
    expect(company?.snippet).toBe("{{company}}");
    expect(company?.depth).toBe(0);
  });

  it("gives unique keys to same-named fields from different each-scopes", () => {
    // A top-level "rating" field and a "rating" field nested inside a
    // "reviews" array (dummyjson-products' real shape) both display as the
    // short path "rating" once their array resets the prefix — the React
    // list key must not collide even though the display path does.
    const schema: SchemaNode[] = [
      {
        path: "rows",
        type: "array",
        children: [
          { path: "rows.[0].rating", type: "number" },
          {
            path: "rows.[0].reviews",
            type: "array",
            children: [{ path: "rows.[0].reviews.[0].rating", type: "number" }],
          },
        ],
      },
    ];
    const entries = describeSchemaFields(buildSchemaMap(schema));
    const ratingEntries = entries.filter((e) => e.path === "rating");

    expect(ratingEntries).toHaveLength(2);
    const keys = ratingEntries.map((e) => e.key);
    expect(new Set(keys).size).toBe(2);
  });
});
