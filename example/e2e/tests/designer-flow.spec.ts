import { expect, test } from "../support/fixtures";
import { expectPdfDownload, pdfEngineAvailable } from "../support/pdf";

const TEMPLATE = "Conditional CSS Formatting";
const BLOCKED_URL = "https://blocked.example.invalid/logo.png";
const HTML_V1 = `<h1>E2E report v1</h1>{{#each rows}}<p>{{this.nope}}</p>{{/each}}<img src="${BLOCKED_URL}" alt="blocked logo">`;
const HTML_V2 = "<h1>E2E report v2</h1>";

const BLOCKED_TITLE = "Some images, fonts or stylesheets were blocked";
const UNRESOLVED_TITLE = "Some fields resolved to nothing";

test("designer: edit, preview, blocked URL warning, PDF", async ({ page }) => {
  const htmlPanel = page.getByRole("tabpanel", { name: "HTML Template" });
  const preview = page.frameLocator('iframe[title="Report preview"]');
  // The hidden editors stay in the DOM with the same text as the warnings.
  const previewPanel = page.getByRole("tabpanel", { name: "Preview" });

  // insertText is one input event: avoids CodeMirror auto-close and autocomplete popups.
  const replaceHtml = async (html: string) => {
    await htmlPanel.getByRole("textbox").first().click();
    await page.keyboard.press("ControlOrMeta+A");
    await page.keyboard.insertText(html);
  };

  await test.step("open the designer and list seeded templates", async () => {
    await page.goto("/templates/designer");
    await expect(page.getByRole("row", { name: new RegExp(TEMPLATE) })).toBeVisible();
  });

  await test.step("edit the template HTML", async () => {
    await page
      .getByRole("row", { name: new RegExp(TEMPLATE) })
      .getByTitle("Edit")
      .click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
    await expect(page.getByRole("button", { name: "Preview", exact: true })).toHaveCount(0);
    await replaceHtml(HTML_V1);
  });

  await test.step("preview shows blocked URL and unresolved field warnings", async () => {
    await page.getByRole("tab", { name: "Preview" }).click();
    await expect(page.getByRole("tab", { name: "Preview", selected: true })).toBeVisible();
    await expect(page.getByText(BLOCKED_TITLE)).toBeVisible();
    await expect(previewPanel.getByText(BLOCKED_URL)).toBeVisible();
    await expect(page.getByText(UNRESOLVED_TITLE)).toBeVisible();
    await expect(previewPanel.getByText(/nope/)).toBeVisible();
    await expect(preview.getByRole("heading", { name: "E2E report v1" })).toBeVisible();
  });

  await test.step("download a real PDF despite the blocked URL", async () => {
    if (!pdfEngineAvailable()) {
      expect(process.env.MAKEREPORT_REQUIRE_PDF_ENGINE, "PDF engine is required but missing").not.toBe("1");
      test.info().annotations.push({ type: "skip-step", description: "PDF engine not available; PDF step skipped" });
      return;
    }
    const [download] = await Promise.all([
      page.waitForEvent("download"),
      page.getByRole("button", { name: "Download PDF" }).click(),
    ]);
    const size = await expectPdfDownload(download, `${TEMPLATE}.pdf`);
    test.info().annotations.push({ type: "pdf-bytes", description: String(size) });
    console.log(`PDF bytes: ${size}`);
  });

  await test.step("second preview (a): edit then Preview tab", async () => {
    await page.getByRole("tab", { name: "HTML Template" }).click();
    await replaceHtml(HTML_V2);
    await page.getByRole("tab", { name: "Preview" }).click();
    await expect(preview.getByRole("heading", { name: "E2E report v2" })).toBeVisible();
    await expect(preview.locator("body")).not.toBeEmpty();
    await expect(page.getByText(BLOCKED_TITLE)).toBeHidden();
    await expect(page.getByText(UNRESOLVED_TITLE)).toBeHidden();
  });

  await test.step("second preview (b): Refresh on the Preview tab", async () => {
    await page.getByRole("button", { name: "Refresh" }).click();
    await expect(preview.getByRole("heading", { name: "E2E report v2" })).toBeVisible();
  });

  await test.step("second preview (c): switch tabs away and back", async () => {
    await page.getByRole("tab", { name: "HTML Template" }).click();
    await page.getByRole("tab", { name: "Preview" }).click();
    await expect(preview.getByRole("heading", { name: "E2E report v2" })).toBeVisible();
  });

  await test.step("turning off built-in styles drops them from the preview", async () => {
    // The iframe reloads on refresh; a read that races the reload counts as "no CSS yet".
    const previewCss = async () => {
      try {
        return (await preview.locator("style").allTextContents()).join("\n");
      } catch {
        return "";
      }
    };
    const builtInStyles = page.getByRole("switch", { name: /^Built-in styles/ });
    const builtInTableBorder = "border: 1pt solid #333";
    const refresh = async () => {
      await page.getByRole("tab", { name: "HTML Template" }).click();
      await page.getByRole("tab", { name: "Preview" }).click();
    };

    await expect.poll(previewCss).toContain(builtInTableBorder);
    await builtInStyles.click();
    await refresh();
    await expect.poll(previewCss).not.toContain(builtInTableBorder);
    await expect.poll(previewCss).toContain("position: running(page-header)");

    await builtInStyles.click();
    await refresh();
    await expect.poll(previewCss).toContain(builtInTableBorder);
  });

  await test.step("save the report", async () => {
    const [response] = await Promise.all([
      page.waitForResponse((r) => r.request().method() === "PUT" && r.url().includes("/designer/api/templates/")),
      page.getByRole("button", { name: "Save Report" }).click(),
    ]);
    expect(response.status()).toBe(200);
    await expect(page.getByRole("alert").filter({ hasText: "Error" })).toHaveCount(0);
  });
});
