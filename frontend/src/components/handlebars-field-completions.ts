import { snippetCompletion, type Completion } from "@codemirror/autocomplete";
import type { SchemaNode } from "../types";
import { itemPrefixFor, resolveAbsolutePath } from "./schema-utils";

// getEachScopeStack scans the document up to `pos` for {{#each ...}} /
// {{/each}} pairs and returns the stack of (possibly dotted) each-arguments
// enclosing the cursor, outermost first. An each block that hasn't been
// closed with "}}" yet (i.e. still being typed) is naturally excluded, since
// it can't match the closing-brace regex.
export function getEachScopeStack(doc: string, pos: number): string[] {
  const stack: string[] = [];
  const re = /\{\{#each\s+([\w.-]+)\}\}|\{\{\/each\}\}/g;
  let match: RegExpExecArray | null;
  while ((match = re.exec(doc)) !== null) {
    if (match.index >= pos) break;
    if (match[1] !== undefined) {
      stack.push(match[1]);
    } else {
      stack.pop();
    }
  }
  return stack;
}

// schemaChildren returns the direct children of `contextPath` (root is "").
// Shared with schema-field-list.tsx so the "Available Fields" panel walks
// the same tree shape as the editor's completions.
export function schemaChildren(
  schemaMap: Record<string, SchemaNode>,
  contextPath: string,
): SchemaNode[] {
  if (contextPath === "") {
    return Object.values(schemaMap).filter((n) => !n.path.includes("."));
  }
  return schemaMap[contextPath]?.children ?? [];
}

// relativeLabel returns a child's name relative to its contextPath (e.g.
// "name" for "rows.[0].name" under contextPath "rows").
export function relativeLabel(
  childPath: string,
  contextPath: string,
  schemaMap: Record<string, SchemaNode>,
): string {
  if (contextPath === "") return childPath;
  const node = schemaMap[contextPath];
  const prefix = node ? itemPrefixFor(node) : `${contextPath}.`;
  return childPath.startsWith(prefix) ? childPath.slice(prefix.length) : childPath;
}

function typeDetail(type: string): string {
  return `(${type})`;
}

// getSchemaCompletions returns data-aware field completions for the plain
// "{{" expression context. `contextPath` is the resolved schema path whose
// direct children should be offered (root is ""); `outputPrefix` is the
// dotted text the user has already typed after "{{" (e.g. "customer.") that
// must be echoed back in the applied text. Object fields offer to keep
// drilling in; array fields expand straight into an {{#each}} snippet;
// primitives insert a closed mustache.
export function getSchemaCompletions(
  schemaMap: Record<string, SchemaNode>,
  contextPath: string,
  outputPrefix = "",
): Completion[] {
  return schemaChildren(schemaMap, contextPath).map((child) => {
    const label = relativeLabel(child.path, contextPath, schemaMap);
    const detail = typeDetail(child.type);
    if (child.type === "array") {
      return snippetCompletion(`{{#each ${outputPrefix}${label}}}\n  \${}\n{{/each}}`, {
        label,
        type: "property",
        detail,
        info: "Iterate over array",
      });
    }
    if (child.type === "object") {
      return {
        label,
        type: "property",
        detail,
        apply: `{{${outputPrefix}${label}.`,
      };
    }
    return {
      label,
      type: "property",
      detail,
      apply: `{{${outputPrefix}${label}}}`,
    };
  });
}

// getEachArgCompletions returns completions for the argument position of
// "{{#each ". Only array fields make sense as an iteration target, so
// objects and primitives are filtered out. To reach an array nested inside
// an object, the user types the object's path manually (e.g.
// "{{#each customer.") — the next completion pass then offers that object's
// array children. `argOnly` inserts just the path, for a tag that already has
// its "}}".
export function getEachArgCompletions(
  schemaMap: Record<string, SchemaNode>,
  contextPath: string,
  outputPrefix = "",
  argOnly = false,
): Completion[] {
  return schemaChildren(schemaMap, contextPath)
    .filter((child) => child.type === "array")
    .map((child) => {
      const label = relativeLabel(child.path, contextPath, schemaMap);
      const path = `${outputPrefix}${label}`;
      const option = {
        label,
        type: "property",
        detail: typeDetail(child.type),
        info: "Iterate over array",
      };
      if (argOnly) return { ...option, apply: path };
      return snippetCompletion(`${path}}}\n  \${}\n{{/each}}`, option);
    });
}

// getHelperArgCompletions returns field completions for a helper-call
// argument position (e.g. the "str" in "{{uppercase str}}"). Unlike
// getSchemaCompletions, applied text is bare — no "{{"/"}}" wrapping and no
// each-snippet expansion for arrays — since the cursor already sits inside
// an open mustache and the field is just one argument among possibly more.
export function getHelperArgCompletions(
  schemaMap: Record<string, SchemaNode>,
  contextPath: string,
  outputPrefix = "",
): Completion[] {
  return schemaChildren(schemaMap, contextPath).map((child) => {
    const label = relativeLabel(child.path, contextPath, schemaMap);
    const detail = typeDetail(child.type);
    const apply = child.type === "object" ? `${outputPrefix}${label}.` : `${outputPrefix}${label}`;
    return { label, type: "property", detail, apply };
  });
}

// typedPathOf returns the already-completed dotted segments of the text
// typed after "{{" (or after "{{#each "), dropping the trailing partial word
// still being typed, e.g. "customer.na" -> "customer" and "customer." ->
// "customer".
export function typedPathOf(body: string): string {
  const segments = body.split(".");
  segments.pop();
  return segments.join(".");
}

// resolveContext combines the enclosing {{#each}} scope stack (read from the
// document up to `matchFrom`) with the dotted path typed so far into the
// resolved schema path (for lookup) and the output prefix (for the text to
// echo back in applied completions). Shared by eachArgSource, helperArgSource
// and handlebarsFieldSource, which differ only in where they read
// `typedPath` from and how they use the result. `this` is the current scope
// itself, so it is dropped from the lookup path; the output prefix keeps it.
export function resolveContext(
  schemaMap: Record<string, SchemaNode>,
  doc: string,
  matchFrom: number,
  typedPath: string,
): { contextPath: string; outputPrefix: string } {
  const eachStack = getEachScopeStack(doc, matchFrom);
  const segments = [...eachStack, typedPath]
    .flatMap((s) => s.split("."))
    .filter((s) => s !== "" && s !== "this");
  return {
    contextPath: resolveAbsolutePath(schemaMap, segments),
    outputPrefix: typedPath ? `${typedPath}.` : "",
  };
}
