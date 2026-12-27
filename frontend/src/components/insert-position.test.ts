import { describe, expect, it } from "vitest";
import { insertPosition } from "./insert-position";

// `^` marks the cursor. The result shows where the snippet would go.
function resolve(marked: string): string {
  const pos = marked.indexOf("^");
  const doc = marked.slice(0, pos) + marked.slice(pos + 1);
  const at = insertPosition(doc, pos);
  return `${doc.slice(0, at)}^${doc.slice(at)}`;
}

describe("insertPosition", () => {
  it.each([
    "^",
    "^<p>hi</p>",
    "<p>h^i</p>",
    "<p>^</p>",
    "<p>hi</p>^",
    "{{name}}^ text",
    "<p>a ^< b</p>",
    "a < b and ^c > d",
    "<!-- note -->^",
  ])("keeps a cursor in text: %s", (marked) => {
    expect(resolve(marked)).toBe(marked);
  });

  it.each([
    ["inside a tag name", "<di^v>x</div>", "<div>^x</div>"],
    ["inside a closing tag", "<p>x</^p>", "<p>x</p>^"],
    ["inside an attribute value", '<p class="a ^> b">x</p>', '<p class="a > b">^x</p>'],
    ["inside a mustache", "{{na^me}} x", "{{name}}^ x"],
    ["between the opening braces", "{^{name}} x", "{{name}}^ x"],
    ["inside a string holding braces", '{{d x "}}^"}} y', '{{d x "}}"}}^ y'],
    [
      "inside a mustache in an attribute",
      '<img src="{{asset "i^d"}}"> y',
      '<img src="{{asset "id"}}">^ y',
    ],
    [
      "after a mustache in an attribute",
      '<img src="{{asset "id"}}^"> y',
      '<img src="{{asset "id"}}">^ y',
    ],
    [
      "inside a block helper in a tag",
      '<p {{#if x}}class="a"^{{/if}}>y',
      '<p {{#if x}}class="a"{{/if}}>^y',
    ],
    ["inside a triple mustache", "{{{body}^}} x", "{{{body}}}^ x"],
    ["inside a comment mustache", "{{! it's ^here }} x", "{{! it's here }}^ x"],
    ["inside a block comment mustache", "{{!-- a }} ^b --}} x", "{{!-- a }} b --}}^ x"],
    ["inside an HTML comment", "<!-- <p> ^ --> x", "<!-- <p>  -->^ x"],
  ])("moves past the token %s", (_name, marked, expected) => {
    expect(resolve(marked)).toBe(expected);
  });

  it.each([
    "<p clas^s",
    '<p class="x^>y</p>',
    "{{na^me",
    "{{{body}^}",
    "{{!-- a }} ^b",
    "<!-- a ^b",
  ])("keeps a cursor in a token that is never closed: %s", (marked) => {
    expect(resolve(marked)).toBe(marked);
  });
});
