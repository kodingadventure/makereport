import { CompletionContext, type CompletionSource } from "@codemirror/autocomplete";
import { EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { afterEach, describe, expect, it } from "vitest";
import type { SchemaNode } from "../types";
import { eachArgSource, handlebarsFieldSource } from "./handlebars-completions";
import { outsideMustache } from "./handlebars-mustache";
import { buildSchemaMap } from "./schema-utils";

const schema: SchemaNode[] = [
  {
    path: "rows",
    type: "array",
    children: [{ path: "rows.[0].id", type: "number" }],
  },
  { path: "company", type: "string" },
];
const schemaMap = buildSchemaMap(schema);

let view: EditorView | undefined;
afterEach(() => view?.destroy());

// pick chooses the option `label` with the cursor at `^`, or with the text
// between two `^` selected, and returns the document.
function pick(source: CompletionSource, marked: string, label: string): string {
  const [before, ...rest] = marked.split("^");
  const selected = rest.length > 1 ? rest[0] : "";
  const state = EditorState.create({
    doc: before + rest.join(""),
    selection: { anchor: before.length, head: before.length + selected.length },
  });
  view = new EditorView({ state });
  const result = source(new CompletionContext(state, before.length, true));
  if (!result || result instanceof Promise) throw new Error("expected completions");
  const option = result.options.find((o) => o.label === label);
  if (!option) throw new Error(`no option ${label}`);

  const to = result.to ?? before.length;
  if (typeof option.apply === "function") option.apply(view, option, result.from, to);
  else view.dispatch({ changes: { from: result.from, to, insert: option.apply ?? label } });
  return view.state.doc.toString();
}

describe("picking a field in a tag that is already closed", () => {
  it.each([
    ["{{#each ^}}\n  x\n{{/each}}", "{{#each rows}}\n  x\n{{/each}}"],
    ["{{#each ^items^}}\n  x\n{{/each}}", "{{#each rows}}\n  x\n{{/each}}"],
    ["{{#each ro^ws}}\n  x\n{{/each}}", "{{#each rows}}\n  x\n{{/each}}"],
    ["{{#each ^ }}\n  x\n{{/each}}", "{{#each rows}}\n  x\n{{/each}}"],
  ])("replaces only the each argument in %j", (doc, want) => {
    expect(pick(eachArgSource(schemaMap), doc, "rows")).toBe(want);
  });

  it("still completes the block of an open each tag", () => {
    expect(pick(eachArgSource(schemaMap), "{{#each ^", "rows")).toBe(
      "{{#each rows}}\n  \n{{/each}}",
    );
  });

  it.each([
    ["<p>{{^}}</p>", "<p>{{company}}</p>"],
    ["<p>{{com^pany}}</p>", "<p>{{company}}</p>"],
    ["<p>{{^</p><p>{{id}}</p>", "<p>{{company}}</p><p>{{id}}</p>"],
  ])("adds no second pair of braces in %j", (doc, want) => {
    expect(pick(handlebarsFieldSource(schemaMap), doc, "company")).toBe(want);
  });
});

describe("outsideMustache", () => {
  const html: CompletionSource = (context) => ({
    from: context.pos,
    options: [{ label: "table" }],
  });
  const offered = (doc: string) =>
    outsideMustache(html)(new CompletionContext(EditorState.create({ doc }), doc.length, true));

  it("silences HTML tags inside an open tag only", () => {
    expect(offered("{{#each ")).toBeNull();
    expect(offered("{{")).toBeNull();
    expect(offered("{{#each rows}}<")).not.toBeNull();
    expect(offered("<td>")).not.toBeNull();
  });
});
