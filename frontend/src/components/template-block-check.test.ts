import { describe, expect, it } from "vitest";
import { findMisplacedBlock } from "./template-block-check";

const PAGE_BREAK =
  '{{#if this.pageBreak}}</tbody></table><div class="page-break"></div><table><tbody>{{/if}}';

describe("findMisplacedBlock reports", () => {
  it.each([
    [
      "a tag opened in a loop and closed outside",
      "{{#each rows}}<tr><td></td>{{/each}}</tr>",
      "{{/each}}",
    ],
    [
      "a tag closed in a loop and opened outside",
      "<tr>{{#each rows}}<td></td></tr>{{/each}}",
      "{{/each}}",
    ],
    [
      "a tag opened in a condition and closed outside",
      "{{#if a}}<tr><td></td>{{/if}}</tr>",
      "{{/if}}",
    ],
    ["a tag closed in a condition and opened outside", "<div>{{#if a}}</div>{{/if}}", "{{/if}}"],
    ["a block that is never closed", "<p>{{#if a}}x</p>", "{{#if}}"],
    ["a closer of another block", "{{#if a}}x{{/each}}", "{{/each}}"],
    ["a closer with no block", "x{{/if}}", "{{/if}}"],
  ])("%s", (_, template, tag) => {
    expect(findMisplacedBlock(template)).toEqual({ line: 1, tag });
  });

  it("gives the line of the block", () => {
    const template = "<table>\n  {{#each rows}}\n    <tr>\n  {{/each}}\n    </tr>\n</table>";
    expect(findMisplacedBlock(template)).toEqual({ line: 4, tag: "{{/each}}" });
  });
});

describe("findMisplacedBlock accepts", () => {
  it.each([
    ["balanced blocks", "<table>{{#each rows}}<tr><td>{{name}}</td></tr>{{/each}}</table>"],
    [
      "a page break that reopens the table",
      `<table><tbody>{{#each rows}}${PAGE_BREAK}<tr></tr>{{/each}}</tbody></table>`,
    ],
    ["the page number placeholders", "<div>Page {{#page}} of {{#totalPages}}</div>"],
    ["a block in an HTML comment's tags", "{{#each rows}}<!-- <tr> -->x{{/each}}<!-- </tr> -->"],
    ["a Handlebars comment", "{{!-- {{#each rows}} <tr> --}}{{! {{/if}}<td> }}"],
    ["void and self-closing tags", '{{#if a}}<br><img src="x"><hr/>{{/if}}'],
    ["optional closing tags left out", "<ul>{{#each rows}}<li>{{this}}{{/each}}</ul>"],
    [
      "an optional closing tag left out before a written one",
      "<ul>{{#each rows}}<li>a{{/each}}<li>b</li></ul>",
    ],
    [
      "a wrapper opened and closed by the same condition",
      '{{#if a}}<a href="x">{{/if}}text{{#if a}}</a>{{/if}}',
    ],
    [
      "a wrapper that differs between branches",
      "{{#if a}}<div class=a>{{else}}<div>{{/if}}x</div>",
    ],
    [
      "a table per group",
      "{{#each rows}}{{#if first}}<table>{{/if}}<tr></tr>{{#if last}}</table>{{/if}}{{/each}}",
    ],
    ["blocks inside a tag", '<tr {{#if a}}class="b"{{else}}title="{{t ">"}}"{{/if}}></tr>'],
    ["an inverted block and else chains", "{{^rows}}<p></p>{{else if a}}<p></p>{{^}}{{/rows}}"],
    ["tags in a style element", "<style>a::after { content: '</p>' }</style>{{#if a}}<p>{{/if}}"],
    ["an escaped mustache", "\\{{#each rows}}"],
  ])("%s", (_, template) => {
    expect(findMisplacedBlock(template)).toBeNull();
  });
});
