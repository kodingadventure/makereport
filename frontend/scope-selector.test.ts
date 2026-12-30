import postcss from "postcss";
import prefixSelector from "postcss-prefix-selector";
import postcssPresetMantine from "postcss-preset-mantine";
import { describe, expect, it } from "vitest";
import { SCOPE_SELECTOR, scopeSelector } from "./scope-selector";

const S = SCOPE_SELECTOR;

// The same plugins, in the same order, as vite.widget.config.ts.
async function selectors(css: string): Promise<string[]> {
  const result = await postcss([
    postcssPresetMantine(),
    prefixSelector({ prefix: S, transform: scopeSelector }),
  ]).process(css, { from: "test.css" });
  const found: string[] = [];
  result.root.walkRules((rule) => {
    found.push(...rule.selectors.map((s) => s.replace(/["']/g, "")));
  });
  return found;
}

describe("scopeSelector", () => {
  it("scopes both halves of a light-dark() rule once, with the scheme inside the scope", async () => {
    expect(await selectors(".row:hover { background: light-dark(white, black); }")).toEqual([
      `${S} .row:hover`,
      `${S} [data-mantine-color-scheme=dark] .row:hover`,
    ]);
  });

  it("scopes every selector of a list", async () => {
    expect(await selectors(".a, .b .c { color: light-dark(white, black); }")).toEqual([
      `${S} .a`,
      `${S} .b .c`,
      `${S} [data-mantine-color-scheme=dark] .a`,
      `${S} [data-mantine-color-scheme=dark] .b .c`,
    ]);
  });

  it("turns page-level selectors into the scope itself", async () => {
    expect(await selectors(":root { --x: 1px; } html, body { margin: 0; }")).toEqual([S, S, S]);
  });
});
