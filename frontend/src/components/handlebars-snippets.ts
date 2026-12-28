import { snippetCompletion, startCompletion, type Completion } from "@codemirror/autocomplete";
import type { EditorView } from "@codemirror/view";

// makereport built-in helpers (internal/handlebars/helpers.go). Shown for raw
// template expressions.
const HELPERS: { label: string; detail: string }[] = [
  ["uppercase", "uppercase str"],
  ["lowercase", "lowercase str"],
  ["trim", "trim str"],
  ["concat", "concat a b"],
  ["substr", "substr str start length"],
  ["split", "split str sep index"],
  ["add", "add a b"],
  ["subtract", "subtract a b"],
  ["multiply", "multiply a b"],
  ["divide", "divide a b"],
  ["round", "round value decimals"],
  ["formatNumber", `formatNumber value decimals=2 locale="id"`],
  ["formatDate", `formatDate value "DD/MM/YYYY"`],
  ["parseDate", "parseDate value"],
  ["sum", `sum items field="amount"`],
  ["avg", `avg items field="amount"`],
  ["min", `min items field="amount"`],
  ["max", `max items field="amount"`],
  ["count", "count items"],
  ["eq", "eq a b"],
  ["gt", "gt a b"],
  ["gte", "gte a b"],
  ["lt", "lt a b"],
  ["lte", "lte a b"],
].map(([label, detail]) => ({ label, detail }));

// parseHelperArgs splits a detail signature (e.g. `formatNumber value
// decimals=2 locale="id"`) into arg tokens, dropping the helper name.
// Quoted tokens stay intact so `locale="id"` is one placeholder, not two.
function parseHelperArgs(detail: string): string[] {
  const rest = detail.slice(detail.indexOf(" ") + 1);
  return rest === detail ? [] : (rest.match(/"[^"]*"|\S+/g) ?? []);
}

// reopeningPicker makes a snippet show the suggestions again once inserted, for
// its first, selected placeholder.
function reopeningPicker(snippet: Completion): Completion {
  const { apply } = snippet;
  if (typeof apply !== "function") return snippet;
  return {
    ...snippet,
    apply: (view: EditorView, completion: Completion, from: number, to: number) => {
      apply(view, completion, from, to);
      startCompletion(view);
    },
  };
}

// Expands each helper into a full `{{helper arg ...}}` mustache with a tab
// stop per arg, mirroring BLOCK_SNIPPETS's "each"/"if" expansion — otherwise
// selecting a helper from the dropdown would insert only its bare name. The
// first arg is left selected by the snippet, so we immediately reopen the
// completion picker there (helperArgSource below) to offer schema fields
// instead of making the user type the field path by hand.
export const HELPER_SNIPPETS: Completion[] = HELPERS.map((h) => {
  const args = parseHelperArgs(h.detail);
  const body = args.map((a) => `\${${a}}`).join(" ");
  const template = body ? `{{${h.label} ${body}}}` : `{{${h.label}}}`;
  const snippet = snippetCompletion(template, {
    label: h.label,
    type: "function",
    detail: h.detail,
  });
  return args.length === 0 ? snippet : reopeningPicker(snippet);
});

export const BLOCK_SNIPPETS: Completion[] = [
  reopeningPicker(
    snippetCompletion("{{#each ${items}}}\n  ${}\n{{/each}}", {
      label: "each",
      type: "keyword",
      detail: "block",
      info: "Iterate over array",
    }),
  ),
  snippetCompletion("{{#if ${condition}}}\n  ${}\n{{/if}}", {
    label: "if",
    type: "keyword",
    detail: "Conditional block",
  }),
  snippetCompletion("{{#unless ${condition}}}\n  ${}\n{{/unless}}", {
    label: "unless",
    type: "keyword",
    detail: "Negative conditional",
  }),
  snippetCompletion("{{#with ${context}}}\n  ${}\n{{/with}}", {
    label: "with",
    type: "keyword",
    detail: "Change context",
  }),
  snippetCompletion("{{#page}}", {
    label: "page",
    type: "keyword",
    detail: "Current page number (CSS counter)",
  }),
  snippetCompletion("{{#totalPages}}", {
    label: "totalPages",
    type: "keyword",
    detail: "Total page count (CSS counter)",
  }),
  snippetCompletion("{{#continuationNotice}}\n  ${}\n{{/continuationNotice}}", {
    label: "continuationNotice",
    type: "keyword",
    detail: "block",
    info: "Header/footer content shown from page 2 onward, suppressed on page 1",
  }),
];

const KEYWORDS: Completion[] = [
  { label: "else", type: "keyword", detail: "Inverse block", apply: "{{else}}" },
  { label: "/each", type: "keyword", detail: "Close each", apply: "{{/each}}" },
  { label: "/if", type: "keyword", detail: "Close if", apply: "{{/if}}" },
  { label: "/unless", type: "keyword", detail: "Close unless", apply: "{{/unless}}" },
  { label: "/with", type: "keyword", detail: "Close with", apply: "{{/with}}" },
  {
    label: "/continuationNotice",
    type: "keyword",
    detail: "Close continuationNotice",
    apply: "{{/continuationNotice}}",
  },
  { label: "this", type: "keyword", detail: "Current item", apply: "{{this}}" },
  { label: "@index", type: "keyword", detail: "Loop index (0-based)", apply: "{{@index}}" },
  { label: "@key", type: "keyword", detail: "Loop key", apply: "{{@key}}" },
  { label: "@first", type: "keyword", detail: "First item?", apply: "{{@first}}" },
  { label: "@last", type: "keyword", detail: "Last item?", apply: "{{@last}}" },
];

export const CLOSING_KEYWORDS = KEYWORDS.filter((k) => k.label.startsWith("/"));
export const OPEN_KEYWORDS = KEYWORDS.filter((k) => !k.label.startsWith("/"));
