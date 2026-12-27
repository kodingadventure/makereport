import {
  snippetCompletion,
  type Completion,
  type CompletionContext,
  type CompletionSource,
} from "@codemirror/autocomplete";
import type { Asset } from "../types";

// assetTagCompletions offers one entry per asset at a bare "{{" typed in the
// HTML body (alongside schema fields like "rows"), each inserting a
// complete, ready-to-render <img> tag in one step — no second completion
// round-trip needed, since an asset reference is a self-contained leaf,
// unlike "{{#each}}" which needs a body. Mirrors the exact
// `<img src="{{asset "id"}}">` shape the Assets panel's own "Insert" button
// produces (assets-panel.tsx), so both paths stay consistent.
export function assetTagCompletions(assets: Asset[]): Completion[] {
  return assets.map((asset) =>
    snippetCompletion(`<img src="{{asset "${asset.id}"}}">`, {
      label: asset.id,
      type: "constant",
      detail: asset.name,
      info: "Insert an <img> referencing this asset",
    }),
  );
}

// assetExpressionCompletions offers one entry per asset that inserts a bare
// {{asset "id"}} expression — no wrapping <img> tag. Used instead of
// assetTagCompletions when the "{{" already sits inside an HTML attribute
// value (e.g. `<img src="{{` or `alt="{{`), where a full second <img> tag
// would nest inside the attribute and break the markup.
export function assetExpressionCompletions(assets: Asset[]): Completion[] {
  return assets.map((asset) => ({
    label: asset.id,
    type: "constant",
    detail: asset.name,
    apply: `{{asset "${asset.id}"}}`,
  }));
}

// insideAttributeValue reports whether `pos` sits right after an unclosed
// HTML attribute-value quote (e.g. `src="` or `alt='`) with no intervening
// tag boundary — a lightweight heuristic, not a full HTML parser, but
// sufficient since it only needs to hold at the moment a bare "{{" is typed
// (before any of its own content, so no inner quotes can confuse it yet).
export function insideAttributeValue(doc: string, pos: number): boolean {
  return /=["'][^"'<>]*$/.test(doc.slice(0, pos));
}

// assetCompletionsForContext picks assetTagCompletions or
// assetExpressionCompletions depending on where the "{{" sits — see
// insideAttributeValue and assetExpressionCompletions for why.
export function assetCompletionsForContext(
  doc: string,
  matchFrom: number,
  assets: Asset[],
): Completion[] {
  return insideAttributeValue(doc, matchFrom)
    ? assetExpressionCompletions(assets)
    : assetTagCompletions(assets);
}

const ASSET_KEYWORD = /^\{\{asset\s+(["']?)/;

// assetCompletionSource completes the id argument of an in-progress
// "{{asset " call with the available asset list, quoted or not. It covers
// editing an id the user typed by hand (assetTagCompletions covers the
// fresh-insert case). matchBefore's char class excludes a closing quote, so it
// stops offering once a quoted id is complete.
export function assetCompletionSource(assets: Asset[]): CompletionSource {
  return (context: CompletionContext) => {
    const match = context.matchBefore(/\{\{asset\s+["']?[\w-]*/);
    if (!match) return null;

    const matchText = context.state.sliceDoc(match.from, context.pos);
    const keywordMatch = ASSET_KEYWORD.exec(matchText);
    if (!keywordMatch) return null;
    const quote = keywordMatch[1];
    const argFrom = match.from + keywordMatch[0].length;

    // The closing quote + mustache may already sit right after the cursor
    // (e.g. inside an existing {{asset "..."}} the user is editing) —
    // insert no closer then, or picking an option would double up
    // the closer into `..."}}"}}`.
    const closer = `${quote}}}`;
    const alreadyClosed =
      context.state.sliceDoc(context.pos, context.pos + closer.length) === closer;

    // Without a typed quote, the option has to insert the opening one too.
    const insert = (id: string) => {
      const quoted = quote ? id : `"${id}"`;
      if (alreadyClosed) return quoted;
      return quote ? `${quoted}${closer}` : `${quoted}}}`;
    };

    return {
      from: argFrom,
      options: assets.map((asset) => ({
        label: asset.id,
        detail: asset.name,
        type: "constant",
        apply: insert(asset.id),
      })),
    };
  };
}
