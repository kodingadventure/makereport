import {
  autocompletion,
  snippetCompletion,
  startCompletion,
  type Completion,
  type CompletionContext,
  type CompletionSection,
  type CompletionSource,
} from "@codemirror/autocomplete";
import { htmlCompletionSource } from "@codemirror/lang-html";
import type { EditorView } from "@codemirror/view";
import type { Asset, SchemaNode } from "../types";
import { assetCompletionSource, assetCompletionsForContext } from "./handlebars-asset-completions";
import {
  getEachArgCompletions,
  getHelperArgCompletions,
  getSchemaCompletions,
  resolveContext,
  typedPathOf,
} from "./handlebars-field-completions";

export { assetCompletionSource } from "./handlebars-asset-completions";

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

// Expands each helper into a full `{{helper arg ...}}` mustache with a tab
// stop per arg, mirroring BLOCK_SNIPPETS's "each"/"if" expansion — otherwise
// selecting a helper from the dropdown would insert only its bare name. The
// first arg is left selected by the snippet, so we immediately reopen the
// completion picker there (helperArgSource below) to offer schema fields
// instead of making the user type the field path by hand.
const HELPER_SNIPPETS: Completion[] = HELPERS.map((h) => {
  const args = parseHelperArgs(h.detail);
  const body = args.map((a) => `\${${a}}`).join(" ");
  const template = body ? `{{${h.label} ${body}}}` : `{{${h.label}}}`;
  const snippet = snippetCompletion(template, {
    label: h.label,
    type: "function",
    detail: h.detail,
  });
  const snippetApply = snippet.apply;
  if (args.length === 0 || typeof snippetApply !== "function") return snippet;
  return {
    ...snippet,
    apply: (view: EditorView, completion: Completion, from: number, to: number) => {
      snippetApply(view, completion, from, to);
      startCompletion(view);
    },
  };
});

const BLOCK_SNIPPETS: Completion[] = [
  snippetCompletion("{{#each ${items}}}\n  ${}\n{{/each}}", {
    label: "each",
    type: "keyword",
    detail: "block",
    info: "Iterate over array",
  }),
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

const CLOSING_KEYWORDS = KEYWORDS.filter((k) => k.label.startsWith("/"));
const OPEN_KEYWORDS = KEYWORDS.filter((k) => !k.label.startsWith("/"));

// Sections shown only where fields and assets are offered side by side (the
// bare "{{" list in handlebarsFieldSource) — same-named field/asset entries
// then land under different headers instead of two identical-looking rows.
// rank fixes the header order to match the original flat concatenation order.
const FIELDS_SECTION: CompletionSection = { name: "Fields", rank: 0 };
const ASSETS_SECTION: CompletionSection = { name: "Assets", rank: 1 };
const HELPERS_SECTION: CompletionSection = { name: "Helpers", rank: 2 };
const BLOCKS_SECTION: CompletionSection = { name: "Blocks", rank: 3 };
const KEYWORDS_SECTION: CompletionSection = { name: "Keywords", rank: 4 };

// bareWord lowercases a label or typed word and drops the block, closing and
// data-variable sigils, so "/ea" matches "/each" and "ind" matches "@index".
function bareWord(word: string): string {
  return word.replace(/^[#/@]+/, "").toLowerCase();
}

// narrowOptions filters options by the text typed after the last dot, listing
// prefix matches before substring matches. Every source here sets
// `filter: false` (their `from` or labels don't line up with the typed text),
// so CodeMirror does no narrowing of its own.
function narrowOptions(options: readonly Completion[], typed: string): Completion[] {
  const query = bareWord(typed.slice(typed.lastIndexOf(".") + 1));
  const starting = options.filter((o) => bareWord(o.label).startsWith(query));
  const containing = options.filter((o) => {
    const label = bareWord(o.label);
    return !label.startsWith(query) && label.includes(query);
  });
  return [...starting, ...containing];
}

const EACH_ARG_KEYWORD = /^\{\{#each\s+/;

// eachArgSource completes the argument of an in-progress "{{#each " tag with
// schema-aware array fields, scoped to any enclosing {{#each}} block.
export function eachArgSource(schemaMap: Record<string, SchemaNode>): CompletionSource {
  return (context: CompletionContext) => {
    const match = context.matchBefore(/\{\{#each\s+[\w.-]*/);
    if (!match) return null;

    const matchText = context.state.sliceDoc(match.from, context.pos);
    const keywordMatch = EACH_ARG_KEYWORD.exec(matchText);
    if (!keywordMatch) return null;
    const argFrom = match.from + keywordMatch[0].length;
    const typed = matchText.slice(keywordMatch[0].length);
    const typedPath = typedPathOf(typed);

    const doc = context.state.sliceDoc(0, context.pos);
    const { contextPath, outputPrefix } = resolveContext(schemaMap, doc, match.from, typedPath);

    return {
      from: argFrom,
      options: narrowOptions(getEachArgCompletions(schemaMap, contextPath, outputPrefix), typed),
      filter: false,
    };
  };
}

const HELPER_ARG_KEYWORD = /^\{\{([A-Za-z]\w*)\s+/;

// helperArgSource completes the first argument of an in-progress helper call
// (e.g. the "str" in "{{uppercase str}}") with schema-aware field paths,
// inserted as bare text since the cursor is already inside the mustache.
// Scoped to the first argument only — matchBefore's char class excludes
// whitespace, so a second argument (past another space) won't match here.
// "asset" takes an asset id, not a field path — assetCompletionSource owns it.
export function helperArgSource(schemaMap: Record<string, SchemaNode>): CompletionSource {
  return (context: CompletionContext) => {
    const match = context.matchBefore(/\{\{[A-Za-z]\w*\s+[\w.]*/);
    if (!match) return null;

    const matchText = context.state.sliceDoc(match.from, context.pos);
    const keywordMatch = HELPER_ARG_KEYWORD.exec(matchText);
    if (!keywordMatch || keywordMatch[1] === "asset") return null;
    const argFrom = match.from + keywordMatch[0].length;
    const typed = matchText.slice(keywordMatch[0].length);
    const typedPath = typedPathOf(typed);

    const doc = context.state.sliceDoc(0, context.pos);
    const { contextPath, outputPrefix } = resolveContext(schemaMap, doc, match.from, typedPath);

    return {
      from: argFrom,
      options: narrowOptions(getHelperArgCompletions(schemaMap, contextPath, outputPrefix), typed),
      filter: false,
    };
  };
}

// handlebarsFieldSource completes the plain "{{" expression context: closing
// keywords after "{{/", block snippets after "{{#", and otherwise
// schema-aware fields plus helpers/snippets/keywords/assets. With no
// schemaMap (or an empty one — e.g. no data source selected yet), field
// completions degrade gracefully to none since schemaChildren finds nothing
// to offer; same for `assets` before the asset list has loaded.
export function handlebarsFieldSource(
  schemaMap: Record<string, SchemaNode>,
  assets: Asset[] = [],
): CompletionSource {
  return (context: CompletionContext) => {
    const match = context.matchBefore(/\{\{[\w#/@.-]*/);
    if (!match) return null;

    const prefix = context.state.sliceDoc(match.from, context.pos);
    const typed = prefix.slice(2);

    if (prefix.includes("/")) {
      return {
        from: match.from,
        options: narrowOptions(CLOSING_KEYWORDS, typed),
        filter: false,
      };
    }
    if (prefix.includes("#")) {
      return {
        from: match.from,
        options: narrowOptions(BLOCK_SNIPPETS, typed),
        filter: false,
      };
    }

    const doc = context.state.sliceDoc(0, context.pos);
    const typedPath = typedPathOf(typed);
    const { contextPath, outputPrefix } = resolveContext(schemaMap, doc, match.from, typedPath);

    const fieldOptions = getSchemaCompletions(schemaMap, contextPath, outputPrefix);
    const assetOptions = assetCompletionsForContext(doc, match.from, assets);

    // The Assets tab tells users to type "{{asset", so every image stays listed
    // while the typed word is on its way there.
    const spellingAsset = "asset".startsWith(typed.toLowerCase());
    const narrow = (options: readonly Completion[], section: CompletionSection) =>
      narrowOptions(options, typed).map((o) => ({ ...o, section }));

    return {
      from: match.from,
      options: [
        ...narrow(fieldOptions, FIELDS_SECTION),
        ...(spellingAsset
          ? assetOptions.map((o) => ({ ...o, section: ASSETS_SECTION }))
          : narrow(assetOptions, ASSETS_SECTION)),
        ...narrow(HELPER_SNIPPETS, HELPERS_SECTION),
        ...narrow(BLOCK_SNIPPETS, BLOCKS_SECTION),
        ...narrow(OPEN_KEYWORDS, KEYWORDS_SECTION),
      ],
      filter: false,
    };
  };
}

// handlebarsCompletions returns the autocomplete extension for HTML templates:
// standard HTML completions plus Handlebars fields/helpers/snippets. Field
// suggestions are data-aware — filtered to the current {{#each}} scope and
// typed dotted path, annotated with their inferred type — once `schemaMap`
// is populated (data source connected, schema inferred). `assets` powers
// {{asset "..."}} completion; empty until the asset list has loaded.
export function handlebarsCompletions(
  schemaMap: Record<string, SchemaNode> = {},
  assets: Asset[] = [],
) {
  return [
    autocompletion({
      override: [
        htmlCompletionSource,
        assetCompletionSource(assets),
        eachArgSource(schemaMap),
        helperArgSource(schemaMap),
        handlebarsFieldSource(schemaMap, assets),
      ],
    }),
  ];
}
