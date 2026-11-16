import { describe, expect, it } from "vitest";
import { buildSchemaMap, resolveAbsolutePath } from "./schema-utils";
import {
  getEachArgCompletions,
  getEachScopeStack,
  getHelperArgCompletions,
  getSchemaCompletions,
} from "./handlebars-field-completions";
import type { SchemaNode } from "../types";

// A typical schema: a nested object, an array of objects, and a scalar.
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

// Mirrors the Go shape from InferSchema: a nested object-array's children are
// the item's own fields directly (no synthetic "[0]" wrapper node), same shape
// as the root "rows" array. Modeled on the "reviews" field of the
// dummyjson-products data source, with a third nesting level ("tags" inside
// each review) to prove the resolver generalizes rather than special-casing
// depth 2.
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

describe("buildSchemaMap", () => {
  it("flattens the tree into a path -> node index, including nested children", () => {
    const map = buildSchemaMap(sampleSchema);

    expect(Object.keys(map).sort()).toEqual(
      [
        "customer",
        "customer.name",
        "customer.email",
        "orders",
        "orders.[0].id",
        "orders.[0].total",
        "company",
      ].sort(),
    );
    expect(map["customer"].type).toBe("object");
    expect(map["orders"].type).toBe("array");
    expect(map["orders.[0].id"].type).toBe("number");
  });

  it("returns an empty map for an empty schema", () => {
    expect(buildSchemaMap([])).toEqual({});
  });
});

describe("resolveAbsolutePath", () => {
  const schemaMap = buildSchemaMap(sampleSchema);

  it("returns the root path for no segments", () => {
    expect(resolveAbsolutePath(schemaMap, [])).toBe("");
  });

  it("resolves a single top-level segment", () => {
    expect(resolveAbsolutePath(schemaMap, ["customer"])).toBe("customer");
  });

  it("resolves through an object field", () => {
    expect(resolveAbsolutePath(schemaMap, ["customer", "name"])).toBe("customer.name");
  });

  it("resolves through an array field using the [0] item convention", () => {
    expect(resolveAbsolutePath(schemaMap, ["orders", "id"])).toBe("orders.[0].id");
  });

  it("falls back to a dotted join for unknown segments", () => {
    expect(resolveAbsolutePath(schemaMap, ["unknown", "field"])).toBe("unknown.field");
  });

  it("ignores empty segments", () => {
    expect(resolveAbsolutePath(schemaMap, ["customer", "", "name"])).toBe("customer.name");
  });
});

describe("getEachScopeStack", () => {
  it("returns an empty stack outside any each block", () => {
    const doc = "plain text {{company}}";
    expect(getEachScopeStack(doc, doc.length)).toEqual([]);
  });

  it("returns the enclosing each argument inside an open block", () => {
    const doc = "{{#each orders}}\n  {{";
    expect(getEachScopeStack(doc, doc.length)).toEqual(["orders"]);
  });

  it("returns an empty stack after the block is closed", () => {
    const doc = "{{#each orders}}\n  {{id}}\n{{/each}}\n{{";
    expect(getEachScopeStack(doc, doc.length)).toEqual([]);
  });

  it("supports nested each blocks", () => {
    const doc = "{{#each orders}}\n  {{#each items}}\n    {{";
    expect(getEachScopeStack(doc, doc.length)).toEqual(["orders", "items"]);
  });

  it("pops only the innermost scope when a nested block closes", () => {
    const doc = "{{#each orders}}\n  {{#each items}}\n  {{/each}}\n  {{";
    expect(getEachScopeStack(doc, doc.length)).toEqual(["orders"]);
  });

  it("excludes an each block that has not been closed with }} yet", () => {
    const doc = "{{#each ord";
    expect(getEachScopeStack(doc, doc.length)).toEqual([]);
  });

  it("ignores blocks that start after the given position", () => {
    const doc = "before {{#each orders}}{{id}}{{/each}}";
    expect(getEachScopeStack(doc, 3)).toEqual([]);
  });
});

describe("getSchemaCompletions", () => {
  const schemaMap = buildSchemaMap(sampleSchema);

  it("offers root-level fields with type annotations", () => {
    const options = getSchemaCompletions(schemaMap, "");
    const byLabel = Object.fromEntries(options.map((o) => [o.label, o]));

    expect(Object.keys(byLabel).sort()).toEqual(["company", "customer", "orders"]);
    expect(byLabel["company"].detail).toBe("(string)");
    expect(byLabel["company"].apply).toBe("{{company}}");
    expect(byLabel["customer"].detail).toBe("(object)");
    expect(byLabel["customer"].apply).toBe("{{customer.");
    expect(byLabel["orders"].detail).toBe("(array)");
  });

  it("expands an array field straight into an each snippet", () => {
    const options = getSchemaCompletions(schemaMap, "");
    const orders = options.find((o) => o.label === "orders");
    const applied = (orders as { apply?: unknown }).apply;
    expect(typeof applied).toBe("function");
  });

  it("offers only children of the current context inside an each scope", () => {
    const options = getSchemaCompletions(schemaMap, "orders");
    const labels = options.map((o) => o.label).sort();

    expect(labels).toEqual(["id", "total"]);
    const id = options.find((o) => o.label === "id");
    expect(id?.apply).toBe("{{id}}");
    expect(id?.detail).toBe("(number)");
  });

  it("offers children of an object continuation with the typed prefix echoed back", () => {
    const options = getSchemaCompletions(schemaMap, "customer", "customer.");
    const labels = options.map((o) => o.label).sort();

    expect(labels).toEqual(["email", "name"]);
    const name = options.find((o) => o.label === "name");
    expect(name?.apply).toBe("{{customer.name}}");
  });

  it("returns nothing for an unknown context path", () => {
    expect(getSchemaCompletions(schemaMap, "doesNotExist")).toEqual([]);
  });
});

describe("getEachArgCompletions", () => {
  const schemaMap = buildSchemaMap(sampleSchema);

  it("suggests only array-type fields at the root", () => {
    const options = getEachArgCompletions(schemaMap, "");
    expect(options.map((o) => o.label)).toEqual(["orders"]);
    expect(options[0].detail).toBe("(array)");
  });

  it("returns nothing when the scope has no array children", () => {
    expect(getEachArgCompletions(schemaMap, "customer")).toEqual([]);
  });
});

describe("getHelperArgCompletions", () => {
  const schemaMap = buildSchemaMap(sampleSchema);

  it("offers all root-level fields as bare (unwrapped) text", () => {
    const options = getHelperArgCompletions(schemaMap, "");
    const byLabel = Object.fromEntries(options.map((o) => [o.label, o]));

    expect(Object.keys(byLabel).sort()).toEqual(["company", "customer", "orders"]);
    expect(byLabel["company"].apply).toBe("company");
    expect(byLabel["orders"].apply).toBe("orders");
  });

  it("offers object children with the typed prefix echoed back, still bare", () => {
    const options = getHelperArgCompletions(schemaMap, "customer", "customer.");
    const name = options.find((o) => o.label === "name");
    expect(name?.apply).toBe("customer.name");
  });

  it("keeps drilling into an object with a trailing dot rather than closing it", () => {
    const options = getHelperArgCompletions(schemaMap, "");
    const customer = options.find((o) => o.label === "customer");
    expect(customer?.apply).toBe("customer.");
  });
});

// {{#each}} nested inside {{#each}} must resolve to the inner
// array's real item fields, not a synthetic wrapper node, at any depth.
describe("nested array-in-array resolution", () => {
  const schemaMap = buildSchemaMap(nestedSchema);

  it("resolves a two-segment each-scope stack to the nested array's own path", () => {
    expect(resolveAbsolutePath(schemaMap, ["rows", "reviews"])).toBe("rows.[0].reviews");
  });

  it("resolves a three-segment each-scope stack through two levels of nested arrays", () => {
    expect(resolveAbsolutePath(schemaMap, ["rows", "reviews", "tags"])).toBe(
      "rows.[0].reviews.[0].tags",
    );
  });

  it("getSchemaCompletions offers the nested array's real item fields inside {{#each reviews}}", () => {
    const contextPath = resolveAbsolutePath(schemaMap, ["rows", "reviews"]);
    const options = getSchemaCompletions(schemaMap, contextPath);
    const labels = options.map((o) => o.label).sort();

    expect(labels).toEqual(["comment", "rating", "reviewerName", "tags"]);
    expect(labels).not.toContain("[0]");
  });

  it("getEachArgCompletions offers the third-level array inside {{#each reviews}}", () => {
    const contextPath = resolveAbsolutePath(schemaMap, ["rows", "reviews"]);
    const options = getEachArgCompletions(schemaMap, contextPath);

    expect(options.map((o) => o.label)).toEqual(["tags"]);
  });

  it("getSchemaCompletions offers the third-level item fields inside {{#each reviews}}{{#each tags}}", () => {
    const contextPath = resolveAbsolutePath(schemaMap, ["rows", "reviews", "tags"]);
    const options = getSchemaCompletions(schemaMap, contextPath);

    expect(options.map((o) => o.label)).toEqual(["label"]);
  });
});
