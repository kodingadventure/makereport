import type { CompletionContext, CompletionSource } from "@codemirror/autocomplete";

// closingBracesAfter returns where the "}}" of the tag around the cursor starts
// and ends, or null when the tag is still open. Only the rest of the word being
// completed may sit in between: past further arguments, the braces belong to
// more than that word. A selected placeholder counts as part of the word.
export function closingBracesAfter(
  context: CompletionContext,
): { from: number; to: number } | null {
  const { state, pos } = context;
  const end = Math.max(pos, state.selection.main.to);
  const rest = state.sliceDoc(end, state.doc.lineAt(end).to);
  const match = /^([\w.@/-]*\s*)\}\}/.exec(rest);
  if (!match) return null;
  const from = end + match[1].length;
  return { from, to: from + 2 };
}

// outsideMustache silences a source inside an open "{{", where HTML tags are
// never right.
export function outsideMustache(source: CompletionSource): CompletionSource {
  return (context) => (context.matchBefore(/\{\{[^{}]*/) ? null : source(context));
}
