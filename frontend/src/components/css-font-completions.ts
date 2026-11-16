import { CompletionContext, CompletionResult } from "@codemirror/autocomplete";
import { Font } from "../types";

const FONT_FAMILY_CONTEXT = /font-family\s*:\s*[^;]*$/i;

export function fontFamilyCompletions(fonts: Font[]) {
  return (context: CompletionContext): CompletionResult | null => {
    const line = context.state.doc.lineAt(context.pos);
    const textBefore = line.text.slice(0, context.pos - line.from);
    if (!FONT_FAMILY_CONTEXT.test(textBefore)) return null;

    // Includes "{" and "}" so typing "font-family: '{{" (using "{{" as the
    // same insert-a-value trigger gesture used elsewhere in the designer)
    // replaces the whole typed prefix with the literal quoted family name,
    // instead of inserting after it.
    const word = context.matchBefore(/[\w'"{}-]*/);
    const from = word ? word.from : context.pos;

    return {
      from,
      options: fonts.map((font) => ({
        label: font.family,
        apply: `'${font.family}'`,
        type: "value",
      })),
      validFor: /^[\w'"{}-]*$/,
      // `from` deliberately spans back over the opening quote/`{{` so `apply`
      // can replace it wholesale, but that means CodeMirror's default fuzzy
      // filter would try to match e.g. `'` or `'{{` against a label like
      // "Inter" and always fail, silently discarding the whole result.
      // `filter: false` skips that scoring and always shows the full list.
      filter: false,
    };
  };
}
