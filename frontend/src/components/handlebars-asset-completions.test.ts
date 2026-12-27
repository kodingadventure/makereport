import {
  CompletionContext,
  type Completion,
  type CompletionResult,
} from "@codemirror/autocomplete";
import { EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { describe, expect, it } from "vitest";
import {
  assetCompletionSource,
  assetCompletionsForContext,
  assetExpressionCompletions,
  assetTagCompletions,
  insideAttributeValue,
} from "./handlebars-asset-completions";
import type { Asset } from "../types";

const assets: Asset[] = [
  { id: "logo", name: "Company Logo.png", mimeType: "image/png", size: 1024 },
  { id: "letterhead-2024", name: "Letterhead 2024.pdf", mimeType: "application/pdf", size: 2048 },
];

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

describe("assetCompletionSource (integration)", () => {
  // complete drives a completion source the way CodeMirror does, narrowing
  // away its async branch since our sources always resolve synchronously.
  function complete(doc: string): CompletionResult | null {
    const context = new CompletionContext(EditorState.create({ doc }), doc.length, false);
    const result = assetCompletionSource(assets)(context);
    if (result instanceof Promise) throw new Error("expected a synchronous completion result");
    return result;
  }

  it("suggests assets right after '{{asset \"'", () => {
    const doc = '{{asset "';
    const result = complete(doc);

    expect(result).not.toBeNull();
    expect(result!.options.map((o) => o.label)).toEqual(["logo", "letterhead-2024"]);
    expect(result!.from).toBe(doc.length);
  });

  it('suggests assets right after "{{asset \'" (single quote)', () => {
    const doc = "{{asset '";
    const result = complete(doc);

    expect(result).not.toBeNull();
    expect(result!.options.map((o) => o.label)).toEqual(["logo", "letterhead-2024"]);
  });

  it("closes the quote and mustache when an asset is selected", () => {
    const result = complete('{{asset "')!;
    const logo = result.options.find((o) => o.label === "logo")!;
    expect(logo.apply).toBe('logo"}}');
  });

  it("matches the opening quote style when applying", () => {
    const result = complete("{{asset '")!;
    const logo = result.options.find((o) => o.label === "logo")!;
    expect(logo.apply).toBe("logo'}}");
  });

  it("inserts only the bare id when the closing quote+mustache is already there (editing an existing id)", () => {
    const doc = '<img src="{{asset "';
    const suffix = '"}}">';
    const context = new CompletionContext(
      EditorState.create({ doc: doc + suffix }),
      doc.length,
      false,
    );
    const result = assetCompletionSource(assets)(context) as CompletionResult;
    const logo = result.options.find((o) => o.label === "logo")!;
    expect(logo.apply).toBe("logo");
  });

  it("suggests assets after '{{asset ' without a quote and inserts a quoted id", () => {
    const result = complete("{{asset ")!;

    expect(result.options.map((o) => o.label)).toEqual(["logo", "letterhead-2024"]);
    expect(result.from).toBe("{{asset ".length);
    expect(result.options[0].apply).toBe('"logo"}}');
  });

  it("starts the replaced range at the unquoted id typed so far", () => {
    expect(complete("{{asset lo")!.from).toBe("{{asset ".length);
  });

  it("completes an unquoted asset call inside an attribute value", () => {
    const doc = '<img src="{{asset ';
    const result = complete(doc)!;

    expect(applyCompletion(doc, result.options[0], result.from, doc.length)).toBe(
      '<img src="{{asset "logo"}}',
    );
  });

  it("inserts only the quoted id when '}}' already follows an unquoted cursor", () => {
    const doc = '<img src="{{asset ';
    const context = new CompletionContext(
      EditorState.create({ doc: doc + '}}">' }),
      doc.length,
      false,
    );
    const result = assetCompletionSource(assets)(context) as CompletionResult;
    expect(result.options[0].apply).toBe('"logo"');
  });

  it("returns null outside the asset-id position", () => {
    expect(complete("{{asset")).toBeNull();
    expect(complete('{{asset "logo"')).toBeNull();
    expect(complete("{{company")).toBeNull();
  });
});

describe("insideAttributeValue", () => {
  it("is true right after an opening attribute quote", () => {
    expect(insideAttributeValue('<img src="', 10)).toBe(true);
    expect(insideAttributeValue("<img alt='", 10)).toBe(true);
  });

  it("is false in the plain HTML body", () => {
    expect(insideAttributeValue("<p>", 3)).toBe(false);
    expect(insideAttributeValue("", 0)).toBe(false);
  });

  it("is false once the attribute value is closed", () => {
    expect(insideAttributeValue('<img src="x">', 13)).toBe(false);
  });
});

describe("assetCompletionsForContext", () => {
  it("inserts a complete <img> tag when not inside an attribute value", () => {
    const doc = "{{";
    const matchFrom = doc.indexOf("{{");
    const options = assetCompletionsForContext(doc, matchFrom, assets);
    expect(options.map((o) => o.label)).toEqual(assetTagCompletions(assets).map((o) => o.label));

    const logo = options.find((o) => o.label === "logo")!;
    expect(applyCompletion(doc, logo, matchFrom, doc.length)).toBe('<img src="{{asset "logo"}}">');
  });

  it('inserts a bare {{asset "id"}} when already inside an attribute value', () => {
    const doc = '<img src="{{';
    const matchFrom = doc.indexOf("{{");
    const options = assetCompletionsForContext(doc, matchFrom, assets);
    expect(options).toEqual(assetExpressionCompletions(assets));

    const logo = options.find((o) => o.label === "logo")!;
    expect(applyCompletion(doc, logo, matchFrom, doc.length)).toBe('<img src="{{asset "logo"}}');
  });

  it("returns no entries when the asset list is empty", () => {
    expect(assetCompletionsForContext("{{", 0, [])).toEqual([]);
  });
});
