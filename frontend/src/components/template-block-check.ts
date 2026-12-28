// Finds a Handlebars block that does not fit the HTML around it. Prettier's
// "html" parser accepts such templates, and its "glimmer" parser also rejects
// valid ones. In doubt this reports nothing.

export interface MisplacedBlock {
  line: number;
  tag: string;
}

interface Block {
  name: string;
  openAt: number;
  closeAt: number;
}

type Token =
  | { at: number; kind: "open" | "else" | "close"; block: Block }
  | { at: number; kind: "start" | "end"; name: string };

// Escapes, raw blocks, the two comment forms, then every other mustache.
const MUSTACHE =
  /\\\{\{|\{\{\{\{[\s\S]*?\{\{\{\{\/[\s\S]*?\}\}\}\}|\{\{~?!--[\s\S]*?--~?\}\}|\{\{~?!(?!--)[\s\S]*?\}\}|\{\{(?:"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|(?!\}\})[^"'])*\}\}\}?/g;

// Comments and raw text elements are matched whole, so no tag is read inside.
const HTML =
  /<!--[\s\S]*?-->|<(script|style|textarea)\b[\s\S]*?<\/\1\s*>|<(\/?)([a-z][\w:-]*)(?=[\s/>])(?:"[^"]*"|'[^']*'|[^"'<>])*>/gi;

// The page number placeholders look like blocks, but are never closed.
const PLACEHOLDERS = new Set(["page", "totalPages"]);

function lineAt(source: string, at: number): number {
  return source.slice(0, at).split("\n").length;
}

// A mustache that opens, splits or closes a block; null for every other one.
function blockTag(text: string): { sign: string; name: string } | null {
  if (!text.startsWith("{{") || /^\{\{(\{|~?!)/.test(text)) return null;
  const inner = text.slice(2, -2).replace(/^~|~$/g, "").trim();
  if (inner === "^" || /^else\b/.test(inner)) return { sign: "else", name: "" };
  const match = /^([#^/])[>*]?\s*([^\s|]+)/.exec(inner);
  if (!match || PLACEHOLDERS.has(match[2])) return null;
  return { sign: match[1], name: match[2] };
}

// Returns the block tokens, or the first block that is not closed properly.
function readBlocks(source: string): Token[] | MisplacedBlock {
  const tokens: Token[] = [];
  const open: Block[] = [];
  const problem = (at: number, tag: string) => ({ line: lineAt(source, at), tag });
  for (const match of source.matchAll(MUSTACHE)) {
    const tag = blockTag(match[0]);
    if (!tag) continue;
    const at = match.index;
    const { sign, name } = tag;
    const current = open[open.length - 1];
    if (sign === "else") {
      if (current) tokens.push({ at, kind: "else", block: current });
    } else if (sign !== "/") {
      const block = { name, openAt: at, closeAt: at };
      open.push(block);
      tokens.push({ at, kind: "open", block });
    } else if (current?.name === name) {
      current.closeAt = at;
      open.pop();
      tokens.push({ at, kind: "close", block: current });
    } else {
      return problem(at, `{{/${name}}}`);
    }
  }
  const unclosed = open.pop();
  return unclosed ? problem(unclosed.openAt, `{{#${unclosed.name}}}`) : tokens;
}

// Returns only the tags that have a partner. A closing tag that is optional and
// left out, a void element or a stray tag says nothing about the blocks.
function readTags(source: string): Token[] {
  // Mustaches bring their own quotes and `>`, and may build a tag name.
  const masked = source.replace(MUSTACHE, (text) => "\0".repeat(text.length));
  const unmatched = new Map<string, Token[]>();
  const paired: Token[] = [];
  for (const match of masked.matchAll(HTML)) {
    const [text, , slash, rawName] = match;
    if (!rawName || text.endsWith("/>")) continue;
    const name = rawName.toLowerCase();
    const stack = unmatched.get(name) ?? [];
    unmatched.set(name, stack);
    if (!slash) {
      stack.push({ at: match.index, kind: "start", name });
      continue;
    }
    const start = stack.pop();
    if (start) paired.push(start, { at: match.index, kind: "end", name });
  }
  return paired;
}

// A tag whose partner is not in the same block. `half` is the conditional block
// that holds it.
interface Loose {
  name: string;
  half?: Block;
}

// What a stretch of template leaves unbalanced: closes first, then opens.
interface Effect {
  closes: Loose[];
  opens: Loose[];
}

const emptyEffect = (): Effect => ({ closes: [], opens: [] });

// Returns the block that separates this closing tag from its opening one.
function closeTag(effect: Effect, close: Loose): Block | undefined {
  const index = effect.opens.map((open) => open.name).lastIndexOf(close.name);
  if (index === -1) {
    effect.closes.push(close);
    return undefined;
  }
  const [open] = effect.opens.splice(index, 1);
  if (Boolean(open.half) === Boolean(close.half)) return undefined;
  return open.half ?? close.half;
}

// Closing tags and reopening the same ones, as a page break inside a table
// does, leaves the HTML around the block as it was.
function isNeutral({ closes, opens }: Effect): boolean {
  return (
    closes.length === opens.length &&
    closes.every((close, i) => close.name === opens[opens.length - 1 - i].name)
  );
}

const signature = ({ closes, opens }: Effect) =>
  JSON.stringify([closes.map((tag) => tag.name), opens.map((tag) => tag.name)]);

// Adds what a finished block leaves unbalanced to the effect around it. Returns
// the misplaced block, or "unsure" when the branches do not tell.
function closeBlock(outer: Effect, block: Block, branches: Effect[]): Block | "unsure" | undefined {
  if (branches.every(isNeutral)) return undefined;
  if (block.name === "each") {
    const loose = branches.flatMap((branch) => [...branch.closes, ...branch.opens]);
    return loose.some((tag) => tag.half) ? "unsure" : block;
  }
  const [first] = branches;
  if (branches.some((branch) => signature(branch) !== signature(first))) return "unsure";
  // With an `else` that does the same, the tags are there either way.
  const half = branches.length === 1 ? block : undefined;
  const mark = (tag: Loose) => ({ name: tag.name, half: tag.half ?? half });
  let misplaced: Block | undefined;
  for (const close of first.closes) misplaced ??= closeTag(outer, mark(close));
  outer.opens.push(...first.opens.map(mark));
  return misplaced;
}

function findCrossing(tokens: Token[]): Block | "unsure" | undefined {
  const root = [emptyEffect()];
  // One list of branch effects for each block around the current position.
  const frames: Effect[][] = [root];
  for (const token of tokens) {
    const branches = frames[frames.length - 1];
    const effect = branches[branches.length - 1];
    let found: Block | "unsure" | undefined;
    if (token.kind === "open") frames.push([emptyEffect()]);
    else if (token.kind === "else") branches.push(emptyEffect());
    else if (token.kind === "start") effect.opens.push({ name: token.name });
    else if (token.kind === "end") found = closeTag(effect, { name: token.name });
    else if ("block" in token) {
      frames.pop();
      const outer = frames[frames.length - 1];
      found = closeBlock(outer[outer.length - 1], token.block, branches);
    }
    if (found) return found;
  }
  return undefined;
}

export function findMisplacedBlock(template: string): MisplacedBlock | null {
  const blocks = readBlocks(template);
  if (!Array.isArray(blocks)) return blocks;
  const tokens = [...blocks, ...readTags(template)].sort((a, b) => a.at - b.at);
  const found = findCrossing(tokens);
  if (!found || found === "unsure") return null;
  return { line: lineAt(template, found.closeAt), tag: `{{/${found.name}}}` };
}
