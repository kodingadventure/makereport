import { parseAst } from "vite";
import { describe, expect, it } from "vitest";
import { makeReportLabelsEn } from "../../embed/makereport-designer-labels";
import { dictionaries } from "./dictionaries";

const placeholders = (text: string) =>
  [...text.matchAll(/(?<!\{)\{([A-Za-z][A-Za-z0-9]*)\}(?!\})/g)].map((m) => m[1]).sort();

describe("label dictionaries", () => {
  const en = makeReportLabelsEn as Record<string, string>;

  it("uses flat two-segment keys", () => {
    for (const key of Object.keys(en)) {
      expect(key, `bad label key ${key}`).toMatch(/^[a-z]+\.[a-zA-Z0-9-]+$/);
    }
  });

  it("id translates every English key with the same {placeholders}", () => {
    const id = dictionaries.id as Record<string, string>;
    expect(Object.keys(id).sort()).toEqual(Object.keys(en).sort());
    for (const [key, value] of Object.entries(en)) {
      expect(placeholders(id[key]), `placeholders differ for ${key}`).toEqual(placeholders(value));
    }
  });

  it("id keeps literal Handlebars {{...}} verbatim", () => {
    const id = dictionaries.id as Record<string, string>;
    for (const [key, value] of Object.entries(en)) {
      const literals = value.match(/\{\{[^}]*\}\}/g) ?? [];
      for (const literal of literals) {
        expect(id[key], `${key} must keep ${literal}`).toContain(literal);
      }
    }
  });
});

// Source files that are scanned for hardcoded UI text.
const sources = import.meta.glob("../**/*.tsx", {
  query: "?raw",
  import: "default",
  eager: true,
}) as Record<string, string>;

/**
 * Text that is allowed to stay literal, each with a reason.
 * `text` is compared after trimming and whitespace collapsing.
 */
const allowlist: { file: string; text: string; reason: string }[] = [
  {
    file: "css-editor-help-modal.tsx",
    text: "tex",
    reason: "partial CSS property typed as an example",
  },
  { file: "css-editor-help-modal.tsx", text: "font-family:", reason: "CSS declaration" },
  {
    file: "css-editor-help-modal.tsx",
    text: "page-break-before",
    reason: "CSS utility class name",
  },
  { file: "css-editor-help-modal.tsx", text: "page-break", reason: "CSS utility class name" },
  { file: "css-editor-help-modal.tsx", text: "avoid-break", reason: "CSS utility class name" },
  { file: "template-editor-help-modal.tsx", text: "rows", reason: "Handlebars data name" },
  {
    file: "template-editor-help-modal.tsx",
    text: "Fields",
    reason: "literal dropdown section name in handlebars-completions.ts",
  },
  {
    file: "template-editor-help-modal.tsx",
    text: "Assets",
    reason: "literal dropdown section name in handlebars-completions.ts",
  },
  {
    file: "template-editor-help-modal.tsx",
    text: "page-break-before",
    reason: "CSS utility class name",
  },
  { file: "template-editor-help-modal.tsx", text: "page-break", reason: "CSS utility class name" },
  { file: "template-editor-help-modal.tsx", text: "avoid-break", reason: "CSS utility class name" },
  { file: "template-editor-help-modal.tsx", text: "templates-reference.md", reason: "file name" },
];

const TEXT_ATTRS = new Set(["label", "placeholder", "title", "aria-label", "description"]);

const norm = (s: string) =>
  s
    .replace(/&[a-zA-Z#0-9]+;/g, " ")
    .replace(/\s+/g, " ")
    .trim();
// Only text with letters counts; pure punctuation/symbols ("—", "/", "·") is fine.
const hasLetters = (s: string) => /\p{L}/u.test(s);

type AstNode = { type: string; [key: string]: unknown };

/** Parses the file (ESTree) and collects JSX text nodes and literal text-attribute values. */
function findHardcoded(file: string, src: string): string[] {
  const found: string[] = [];
  const visit = (node: unknown) => {
    if (Array.isArray(node)) {
      node.forEach(visit);
      return;
    }
    if (node === null || typeof node !== "object") return;
    const n = node as AstNode;
    if (n.type === "JSXText") {
      found.push(norm(String(n.value)));
    } else if (n.type === "JSXAttribute") {
      const name = (n.name as { name?: unknown }).name;
      const value = n.value as { type?: string; value?: unknown } | null;
      if (typeof name === "string" && TEXT_ATTRS.has(name) && value?.type === "Literal") {
        found.push(norm(String(value.value)));
      }
    }
    for (const child of Object.values(n)) visit(child);
  };
  visit(parseAst(src, { lang: "tsx" }, file));
  return found
    .filter(hasLetters)
    .filter((t) => !allowlist.some((a) => file.endsWith(a.file) && a.text === t));
}

describe("hardcoded UI text guard", () => {
  const files = Object.entries(sources).filter(
    ([path]) => !/\.test\.tsx$/.test(path) && !path.includes("/test/"),
  );

  it("scans source files", () => {
    expect(files.length).toBeGreaterThan(5);
  });

  it("finds no hardcoded UI text; use t(...) from useLabels instead", () => {
    const problems = files.flatMap(([file, src]) =>
      findHardcoded(file, src).map((t) => `${file}: "${t}"`),
    );
    expect(problems, "hardcoded UI text found; move it to the label dictionaries").toEqual([]);
  });
});
