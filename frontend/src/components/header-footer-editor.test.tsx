import { MantineProvider } from "@mantine/core";
import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import HeaderFooterEditor from "./header-footer-editor";

const noop = () => {};

describe("HeaderFooterEditor footer example", () => {
  it("writes the page number tokens with #, the only form the server replaces", () => {
    const { container } = render(
      <MantineProvider>
        <HeaderFooterEditor
          headerHtml=""
          onHeaderHtmlChange={noop}
          footerHtml=""
          onFooterHtmlChange={noop}
          onHeaderMarginChange={noop}
          onFooterMarginChange={noop}
          assets={[]}
        />
      </MantineProvider>,
    );
    const text = container.textContent ?? "";
    expect(text).toContain("{{#page}}");
    expect(text).toContain("{{#totalPages}}");
    expect(text).not.toMatch(/\{\{\s*(page|totalPages)\s*\}\}/);
  });
});
