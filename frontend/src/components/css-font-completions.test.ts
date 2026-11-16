import {
  autocompletion,
  completionStatus,
  currentCompletions,
  CompletionContext,
  type Completion,
  type CompletionResult,
  type CompletionSource,
} from "@codemirror/autocomplete";
import { css, cssLanguage } from "@codemirror/lang-css";
import { EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { describe, expect, it } from "vitest";
import { fontFamilyCompletions } from "./css-font-completions";
import type { Font } from "../types";

const sampleFonts: Font[] = [
  { id: "1", family: "Inter", regular: "a" },
  { id: "2", family: "Lato", regular: "b" },
];

function complete(source: CompletionSource, doc: string): CompletionResult | null {
  const context = new CompletionContext(EditorState.create({ doc }), doc.length, false);
  const result = source(context);
  if (result instanceof Promise) throw new Error("expected a synchronous completion result");
  return result;
}

function applyCompletion(doc: string, completion: Completion, from: number, to: number): string {
  const view = new EditorView({ state: EditorState.create({ doc }) });
  if (typeof completion.apply === "function") completion.apply(view, completion, from, to);
  else view.dispatch({ changes: { from, to, insert: completion.apply ?? completion.label } });
  const text = view.state.doc.toString();
  view.destroy();
  return text;
}

describe("fontFamilyCompletions", () => {
  const source = fontFamilyCompletions(sampleFonts);

  it("returns null outside a font-family declaration", () => {
    expect(complete(source, "body { color: 're")).toBeNull();
  });

  it("triggers right after font-family: '", () => {
    const doc = "body { font-family: '";
    const result = complete(source, doc);
    expect(result).not.toBeNull();
    expect(result!.options.map((o) => o.label)).toEqual(["Inter", "Lato"]);
    // The opening quote itself is part of the match (it's in the character
    // class), so `from` lands on it, not after it — applying a completion
    // replaces the quote along with whatever was typed after it.
    expect(result!.from).toBe(doc.length - 1);
  });

  it("triggers on '{{' and replaces the whole typed prefix, not just inserts after it", () => {
    const doc = "body { font-family: '{{";
    const result = complete(source, doc);
    expect(result).not.toBeNull();

    const inter = result!.options.find((o) => o.label === "Inter")!;
    const replaced = applyCompletion(doc, inter, result!.from, doc.length);
    expect(replaced).toBe("body { font-family: 'Inter'");
  });

  it("selecting a font inserts the literal quoted family name", () => {
    const doc = "body { font-family: 'In";
    const result = complete(source, doc);
    const inter = result!.options.find((o) => o.label === "Inter")!;
    const replaced = applyCompletion(doc, inter, result!.from, doc.length);
    expect(replaced).toBe("body { font-family: 'Inter'");
  });
});

// These exercise the real CodeMirror autocomplete engine end-to-end (not
// just calling the CompletionSource function directly), because the engine's
// own fuzzy-match filtering runs *after* the source returns and can silently
// discard a perfectly valid result — which is exactly what happened here:
// `from` intentionally spans back over the opening quote so `apply` can
// replace it, but CodeMirror's default filter then tries to fuzzy-match that
// quote character against option labels like "Inter" and always fails,
// dropping the whole dropdown. `filter: false` on the CompletionResult is
// what keeps it working; a source-only test can't detect a regression here.
describe("fontFamilyCompletions live activation (real EditorView)", () => {
  function typeChar(view: EditorView, ch: string) {
    const pos = view.state.selection.main.head;
    view.dispatch({
      changes: { from: pos, insert: ch },
      selection: { anchor: pos + ch.length },
      userEvent: "input.type",
    });
  }

  function makeView(doc: string) {
    return new EditorView({
      state: EditorState.create({
        doc,
        extensions: [
          css(),
          cssLanguage.data.of({ autocomplete: fontFamilyCompletions(sampleFonts) }),
          autocompletion(),
        ],
        selection: { anchor: doc.length },
      }),
    });
  }

  it("activates on typing a single quote, no explicit invoke needed", async () => {
    const view = makeView("font-family: ");
    typeChar(view, "'");
    await new Promise((r) => setTimeout(r, 300));
    expect(completionStatus(view.state)).toBe("active");
    expect(currentCompletions(view.state).map((c) => c.label)).toEqual(["Inter", "Lato"]);
    view.destroy();
  });

  it("activates on typing '{{' after an existing quote", async () => {
    const view = makeView("font-family: '");
    typeChar(view, "{");
    typeChar(view, "{");
    await new Promise((r) => setTimeout(r, 300));
    expect(completionStatus(view.state)).toBe("active");
    view.destroy();
  });
});
