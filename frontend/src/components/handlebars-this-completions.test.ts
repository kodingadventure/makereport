import { describe, expect, it } from "vitest";
import { buildSchemaMap } from "./schema-utils";
import {
  getEachArgCompletions,
  getSchemaCompletions,
  resolveContext,
} from "./handlebars-field-completions";
import type { SchemaNode } from "../types";

const sampleSchema: SchemaNode[] = [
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

const nestedSchema: SchemaNode[] = [
  {
    path: "rows",
    type: "array",
    children: [
      { path: "rows.[0].category", type: "string" },
      {
        path: "rows.[0].reviews",
        type: "array",
        children: [
          { path: "rows.[0].reviews.[0].rating", type: "number" },
          { path: "rows.[0].reviews.[0].comment", type: "string" },
          { path: "rows.[0].reviews.[0].reviewerName", type: "string" },
          {
            path: "rows.[0].reviews.[0].tags",
            type: "array",
            children: [{ path: "rows.[0].reviews.[0].tags.[0].label", type: "string" }],
          },
        ],
      },
    ],
  },
];

describe("resolveContext with `this`", () => {
  const schemaMap = buildSchemaMap(nestedSchema);
  const applied = (doc: string, typedPath: string, schema = schemaMap) => {
    const { contextPath, outputPrefix } = resolveContext(schema, doc, doc.length, typedPath);
    return getSchemaCompletions(schema, contextPath, outputPrefix);
  };

  it("offers the row fields after {{this. and keeps `this` in the applied text", () => {
    const options = applied("{{#each rows}}{{this.", "this");
    expect(options.map((o) => o.label).sort()).toEqual(["category", "reviews"]);
    expect(options.find((o) => o.label === "category")?.apply).toBe("{{this.category}}");
  });

  it("offers a nested object's fields after {{this.customer.", () => {
    const schema = buildSchemaMap([
      {
        path: "rows",
        type: "array",
        children: [
          {
            path: "rows.[0].customer",
            type: "object",
            children: [{ path: "rows.[0].customer.name", type: "string" }],
          },
        ],
      },
    ]);
    const options = applied("{{#each rows}}{{this.customer.", "this.customer", schema);
    expect(options.map((o) => o.apply)).toEqual(["{{this.customer.name}}"]);
  });

  it("offers only arrays after {{#each this.", () => {
    const doc = "{{#each rows}}{{#each this.";
    const { contextPath, outputPrefix } = resolveContext(
      schemaMap,
      doc,
      doc.lastIndexOf("{{"),
      "this",
    );
    const options = getEachArgCompletions(schemaMap, contextPath, outputPrefix);
    expect(options.map((o) => o.label)).toEqual(["reviews"]);
  });

  it("resolves a {{#each this.items}} scope nested in another each", () => {
    const options = applied("{{#each rows}}{{#each this.reviews}}{{", "");
    expect(options.map((o) => o.label).sort()).toEqual([
      "comment",
      "rating",
      "reviewerName",
      "tags",
    ]);
  });

  it("offers the top-level fields after {{this. outside any each", () => {
    const options = applied("{{this.", "this", buildSchemaMap(sampleSchema));
    expect(options.map((o) => o.label).sort()).toEqual(["company", "customer", "orders"]);
  });
});
