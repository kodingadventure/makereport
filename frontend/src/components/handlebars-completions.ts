import {
  autocompletion,
  type Completion,
  type CompletionContext,
  type CompletionSection,
  type CompletionSource,
} from "@codemirror/autocomplete";
import { htmlCompletionSource } from "@codemirror/lang-html";
import type { Asset, SchemaNode } from "../types";
import { assetCompletionSource, assetCompletionsForContext } from "./handlebars-asset-completions";
import {
  getEachArgCompletions,
  getHelperArgCompletions,
  getSchemaCompletions,
  resolveContext,
  typedPathOf,
} from "./handlebars-field-completions";
import { closingBracesAfter, outsideMustache } from "./handlebars-mustache";
import {
  BLOCK_SNIPPETS,
  CLOSING_KEYWORDS,
  HELPER_SNIPPETS,
  OPEN_KEYWORDS,
} from "./handlebars-snippets";

export { assetCompletionSource } from "./handlebars-asset-completions";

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
// schema-aware array fields, scoped to any enclosing {{#each}} block. In a tag
// that already has its "}}" only the argument is replaced; elsewhere a pick
// adds the rest of the block.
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

    const closing = closingBracesAfter(context);
    const options = getEachArgCompletions(schemaMap, contextPath, outputPrefix, closing !== null);

    return {
      from: argFrom,
      to: closing?.from,
      options: narrowOptions(options, typed),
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
    // Every option below brings its own "}}", so it replaces the one in place.
    const to = closingBracesAfter(context)?.to;

    if (prefix.includes("/")) {
      return {
        from: match.from,
        to,
        options: narrowOptions(CLOSING_KEYWORDS, typed),
        filter: false,
      };
    }
    if (prefix.includes("#")) {
      return {
        from: match.from,
        to,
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
      to,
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
        outsideMustache(htmlCompletionSource),
        assetCompletionSource(assets),
        eachArgSource(schemaMap),
        helperArgSource(schemaMap),
        handlebarsFieldSource(schemaMap, assets),
      ],
    }),
  ];
}
