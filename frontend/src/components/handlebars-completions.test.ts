import {
  CompletionContext,
  type Completion,
  type CompletionResult,
  type CompletionSource,
} from "@codemirror/autocomplete";
import { EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { describe, expect, it } from "vitest";
import { buildSchemaMap } from "./schema-utils";
import { eachArgSource, handlebarsFieldSource, helperArgSource } from "./handlebars-completions";
import type { Asset, SchemaNode } from "../types";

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

// complete drives a completion source the way CodeMirror does, narrowing away
// its async branch since our sources always resolve synchronously.
function complete(source: CompletionSource, doc: string): CompletionResult | null {
  const context = new CompletionContext(EditorState.create({ doc }), doc.length, false);
  const result = source(context);
  if (result instanceof Promise) throw new Error("expected a synchronous completion result");
  return result;
}

// applyCompletion drives a completion's `apply` the way CodeMirror's picker
// does when the user selects it, and returns the resulting document text.
function applyCompletion(doc: string, completion: Completion, from: number, to: number): string {
  const view = new EditorView({ state: EditorState.create({ doc }) });
  if (typeof completion.apply === "function") completion.apply(view, completion, from, to);
  else view.dispatch({ changes: { from, to, insert: completion.apply ?? completion.label } });
  const text = view.state.doc.toString();
  view.destroy();
  return text;
}

describe("eachArgSource (integration)", () => {
  const schemaMap = buildSchemaMap(sampleSchema);

  it("suggests only array fields right after '{{#each '", () => {
    const doc = "{{#each ";
    const result = complete(eachArgSource(schemaMap), doc);

    expect(result).not.toBeNull();
    expect(result!.options.map((o) => o.label)).toEqual(["orders"]);
    expect(result!.from).toBe(doc.length);
  });

  it("narrows array fields by the typed word", () => {
    const source = eachArgSource(schemaMap);
    expect(complete(source, "{{#each ORD")!.options.map((o) => o.label)).toEqual(["orders"]);
    expect(complete(source, "{{#each zz")!.options).toEqual([]);
  });

  it("returns null outside the each-arg position", () => {
    const doc = "{{company";
    expect(complete(eachArgSource(schemaMap), doc)).toBeNull();
  });
});

describe("helperArgSource (integration)", () => {
  const schemaMap = buildSchemaMap(sampleSchema);

  it("suggests schema fields right after a helper name, e.g. '{{uppercase '", () => {
    const doc = "{{uppercase ";
    const result = complete(helperArgSource(schemaMap), doc);

    expect(result).not.toBeNull();
    expect(result!.options.map((o) => o.label)).toEqual(
      expect.arrayContaining(["company", "customer", "orders"]),
    );
    expect(result!.from).toBe(doc.length);
  });

  it("inserts a bare field path rather than a wrapped {{ }} mustache", () => {
    const doc = "{{uppercase ";
    const result = complete(helperArgSource(schemaMap), doc)!;
    expect(result.options.find((o) => o.label === "company")?.apply).toBe("company");
  });

  it("drills into nested object fields with the typed prefix echoed back", () => {
    const doc = "{{uppercase customer.";
    const result = complete(helperArgSource(schemaMap), doc)!;
    expect(result.options.map((o) => o.label).sort()).toEqual(["email", "name"]);
    expect(result.options.find((o) => o.label === "name")?.apply).toBe("customer.name");
  });

  it("fires as soon as the helper name is followed by a space, mid-argument", () => {
    const doc = "{{uppercase str";
    const result = complete(helperArgSource(schemaMap), doc);
    expect(result).not.toBeNull();
    expect(result!.from).toBe("{{uppercase ".length);
  });

  it("narrows fields by the text after the last dot, prefix matches first", () => {
    const source = helperArgSource(schemaMap);
    const labels = (doc: string) => complete(source, doc)!.options.map((o) => o.label);

    expect(labels("{{uppercase CUS")).toEqual(["customer"]);
    expect(labels("{{uppercase customer.ma")).toEqual(["email"]);
    expect(labels("{{uppercase o")).toEqual(["orders", "customer", "company"]);
  });

  it("leaves the asset helper to assetCompletionSource", () => {
    expect(complete(helperArgSource(schemaMap), "{{asset ")).toBeNull();
    expect(complete(helperArgSource(schemaMap), "{{asset lo")).toBeNull();
  });

  it("returns null before the helper name has a trailing space", () => {
    expect(complete(helperArgSource(schemaMap), "{{uppercase")).toBeNull();
  });

  it("does not fire inside an '{{#each ' block tag", () => {
    expect(complete(helperArgSource(schemaMap), "{{#each ")).toBeNull();
  });
});

describe("handlebarsFieldSource (integration)", () => {
  const schemaMap = buildSchemaMap(sampleSchema);

  it("suggests root fields with type annotations when typing '{{' at the root", () => {
    const doc = "{{";
    const result = complete(handlebarsFieldSource(schemaMap), doc);

    expect(result).not.toBeNull();
    const labels = result!.options.map((o) => o.label);
    expect(labels).toEqual(expect.arrayContaining(["company", "customer", "orders"]));
    expect(labels).toContain("uppercase");
    expect(labels).toContain("each");
    expect(labels).toContain("@index");
  });

  it("suggests id/total when typing '{{' inside an {{#each orders}} block", () => {
    const doc = "{{#each orders}}\n  {{";
    const result = complete(handlebarsFieldSource(schemaMap), doc);

    expect(result).not.toBeNull();
    const fieldLabels = result!.options
      .filter((o) => o.detail?.startsWith("("))
      .map((o) => o.label);
    expect(fieldLabels.sort()).toEqual(["id", "total"]);
  });

  it("suggests name/email when typing '{{customer.' at the root", () => {
    const doc = "{{customer.";
    const result = complete(handlebarsFieldSource(schemaMap), doc);

    expect(result).not.toBeNull();
    const fieldLabels = result!.options
      .filter((o) => o.detail?.startsWith("("))
      .map((o) => o.label);
    expect(fieldLabels.sort()).toEqual(["email", "name"]);
    expect(result!.options.find((o) => o.label === "name")?.apply).toBe("{{customer.name}}");
  });

  it("degrades to no field suggestions (just helpers/snippets/keywords) when schemaMap is empty", () => {
    const doc = "{{";
    const result = complete(handlebarsFieldSource({}), doc);

    expect(result).not.toBeNull();
    const labels = result!.options.map((o) => o.label);
    expect(labels).toEqual(expect.arrayContaining(["uppercase", "each", "@index"]));
    expect(labels.filter((l) => l === "company" || l === "customer" || l === "orders")).toEqual([]);
  });

  // Asset entry apply behavior (full <img> tag vs. bare expression inside an
  // attribute value) is covered directly against assetCompletionsForContext
  // in handlebars-asset-completions.test.ts; this just checks the wiring.
  it("offers one entry per asset, alongside fields/helpers, when typing '{{' at the root", () => {
    const assets: Asset[] = [
      { id: "logo", name: "Company Logo.png", mimeType: "image/png", size: 1024 },
    ];
    const doc = "{{";
    const result = complete(handlebarsFieldSource(schemaMap, assets), doc)!;
    expect(result.options.map((o) => o.label)).toContain("logo");
  });

  it("offers no asset entries before the asset list has loaded", () => {
    const doc = "{{";
    const result = complete(handlebarsFieldSource(schemaMap), doc)!;
    expect(result.options.map((o) => o.label)).not.toContain("logo");
  });

  it("distinguishes a field and an asset sharing the same name via section, not label", () => {
    const collidingSchema = [...sampleSchema, { path: "logo", type: "string" as const }];
    const collidingSchemaMap = buildSchemaMap(collidingSchema);
    const assets: Asset[] = [
      { id: "logo", name: "Company Logo.png", mimeType: "image/png", size: 1024 },
    ];
    const doc = "{{";
    const result = complete(handlebarsFieldSource(collidingSchemaMap, assets), doc)!;

    const logoEntries = result.options.filter((o) => o.label === "logo");
    expect(logoEntries).toHaveLength(2);
    const sections = logoEntries.map((o) => (o.section as { name: string } | undefined)?.name);
    expect(sections.sort()).toEqual(["Assets", "Fields"]);
  });

  it("offers only closing keywords after '{{/' with a schema present", () => {
    const doc = "{{/";
    const result = complete(handlebarsFieldSource(schemaMap), doc);

    expect(result!.options.map((o) => o.label)).toEqual([
      "/each",
      "/if",
      "/unless",
      "/with",
      "/continuationNotice",
    ]);
  });

  it("offers block snippets after '{{#' with a schema present", () => {
    const doc = "{{#";
    const result = complete(handlebarsFieldSource(schemaMap), doc);

    expect(result!.options.map((o) => o.label)).toEqual(
      expect.arrayContaining(["each", "if", "unless", "with", "page", "totalPages"]),
    );
  });

  it("expands helpers into a full mustache with their arguments as tab stops", () => {
    const doc = "{{";
    const result = complete(handlebarsFieldSource(schemaMap), doc)!;
    const uppercase = result.options.find((o) => o.label === "uppercase")!;
    const formatNumber = result.options.find((o) => o.label === "formatNumber")!;

    expect(uppercase.apply).toEqual(expect.any(Function));
    expect(applyCompletion(doc, uppercase, result.from, doc.length)).toBe("{{uppercase str}}");
    expect(applyCompletion(doc, formatNumber, result.from, doc.length)).toBe(
      `{{formatNumber value decimals=2 locale="id"}}`,
    );
  });

  it("leaves the arg placeholder positioned where helperArgSource picks up the field picker", () => {
    const doc = "{{";
    const result = complete(handlebarsFieldSource(schemaMap), doc)!;
    const uppercase = result.options.find((o) => o.label === "uppercase")!;
    const inserted = applyCompletion(doc, uppercase, result.from, doc.length);

    // "{{uppercase str}}" - the snippet leaves "str" selected, so re-running
    // helperArgSource with the cursor at the start of that selection (what
    // CodeMirror passes as the position) should offer schema fields to
    // replace it with.
    const argStart = inserted.indexOf("str}}");
    const argResult = complete(helperArgSource(schemaMap), inserted.slice(0, argStart));

    expect(argResult).not.toBeNull();
    expect(argResult!.options.map((o) => o.label)).toEqual(
      expect.arrayContaining(["company", "customer", "orders"]),
    );
  });
});

describe("handlebarsFieldSource narrowing while typing", () => {
  const schemaMap = buildSchemaMap(sampleSchema);
  const assets: Asset[] = [
    { id: "logo", name: "Company Logo.png", mimeType: "image/png", size: 1024 },
    { id: "stamp", name: "Stamp.png", mimeType: "image/png", size: 1024 },
  ];
  const source = handlebarsFieldSource(schemaMap, assets);
  const labels = (doc: string) => complete(source, doc)!.options.map((o) => o.label);

  it("keeps only matching entries, case-insensitively", () => {
    expect(labels("{{COMP")).toEqual(["company"]);
    expect(labels("{{customer.em")).toEqual(["email"]);
    expect(labels("{{lo")).toContain("logo");
    expect(labels("{{lo")).not.toContain("stamp");
  });

  it("ignores the sigils of closing keywords, blocks and data variables", () => {
    expect(labels("{{/ea")).toEqual(["/each"]);
    expect(labels("{{#unl")).toEqual(["unless"]);
    expect(labels("{{ind")).toEqual(["@index"]);
    expect(labels("{{@ind")).toEqual(["@index"]);
  });

  it.each(["{{a", "{{ass", "{{asset"])("keeps every image listed at '%s'", (doc) => {
    expect(labels(doc)).toEqual(expect.arrayContaining(["logo", "stamp"]));
  });

  it("shows everything when nothing is typed after a dot", () => {
    expect(labels("{{customer.")).toEqual(expect.arrayContaining(["name", "email", "logo"]));
  });
});
