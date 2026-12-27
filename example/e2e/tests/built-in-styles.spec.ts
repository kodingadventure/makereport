import path from "node:path";
import { expect, test } from "../support/fixtures";
import { expectPdfDownload, pdfEngineAvailable } from "../support/pdf";

const TEMPLATE = "Continuation Notice Demo"; // table + running header + {{#page}} footer
const TABLE_BORDER = "border: 1pt solid #333";
const RUNNING_HEADER = "position: running(page-header)";
// Built-in `th` rule. Computed style cannot tell it apart: the browser's own th is already bold and centred.
const BUILT_IN_TH = /th\s*\{\s*font-weight: bold;\s*text-align: center;/;
const SHOTS_DIR = process.env.MAKEREPORT_CHECKPOINT_SHOTS; // opt-in: visual evidence outside the repo

test("built-in styles off: table, page number, save, reopen and PDF", async ({ page }) => {
  const preview = page.frameLocator('iframe[title="Report preview"]');
  const builtInStyles = page.getByRole("switch", { name: /^Built-in styles/ });

  // The iframe reloads on refresh; a read that races the reload counts as "no CSS yet".
  const previewCss = async () => {
    try {
      return (await preview.locator("style").allTextContents()).join("\n");
    } catch {
      return "";
    }
  };
  const showPreview = async () => {
    await page.getByRole("tab", { name: "HTML Template" }).click();
    await page.getByRole("tab", { name: "Preview" }).click();
    await expect(preview.locator("table").first()).toBeVisible();
  };
  const tdBorderWidth = () =>
    preview
      .locator("td")
      .first()
      .evaluate((el) => getComputedStyle(el).borderTopWidth);
  const shot = async (name: string) => {
    if (SHOTS_DIR) await page.screenshot({ path: path.join(SHOTS_DIR, `${name}.png`), fullPage: true });
  };
  const openTemplate = async () => {
    await page.goto("/templates/designer");
    await page
      .getByRole("row", { name: new RegExp(TEMPLATE) })
      .getByTitle("Edit")
      .click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
  };
  const save = async () => {
    const [response] = await Promise.all([
      page.waitForResponse((r) => r.request().method() === "PUT" && r.url().includes("/designer/api/templates/")),
      page.getByRole("button", { name: "Save Report" }).click(),
    ]);
    expect(response.status()).toBe(200);
    await expect(page.getByRole("alert").filter({ hasText: "Error" })).toHaveCount(0);
    return response;
  };
  // The stored flag, read from the API the designer itself talks to.
  const storedFlag = async () => {
    const list = await page.request.get("/designer/api/templates");
    expect(list.ok()).toBeTruthy();
    const body = await list.json();
    const items: Array<{ id: string; name: string }> = Array.isArray(body) ? body : (body.data ?? body.templates ?? []);
    const summary = items.find((t) => t.name === TEMPLATE);
    expect(summary, `template ${TEMPLATE} in the list`).toBeTruthy();
    const detail = await page.request.get(`/designer/api/templates/${summary!.id}`);
    expect(detail.ok()).toBeTruthy();
    return await detail.text();
  };

  await test.step("1. switch off: no table lines, no bold centred th; header and page numbers stay", async () => {
    await openTemplate();
    await page.getByRole("tab", { name: "Preview" }).click();
    await expect(preview.locator("table").first()).toBeVisible();

    // Baseline: on.
    await expect.poll(previewCss).toContain(TABLE_BORDER);
    await expect.poll(previewCss).toMatch(BUILT_IN_TH);
    expect(await tdBorderWidth()).not.toBe("0px");
    await shot("1-on");

    await builtInStyles.click();
    await showPreview();
    await expect.poll(previewCss).not.toContain(TABLE_BORDER);
    await expect.poll(previewCss).not.toMatch(BUILT_IN_TH);
    expect(await tdBorderWidth()).toBe("0px");
    await expect.poll(previewCss).toContain(RUNNING_HEADER);
    await expect.poll(previewCss).toContain("counter(page)");
    await expect(preview.locator(".page-number").first()).toBeAttached();
    await shot("1-off");
  });

  await test.step("2. save while off, reopen: switch still off and the API holds the flag", async () => {
    await save();
    expect(await storedFlag()).toContain('"disableBuiltInStyles":true');

    await openTemplate();
    await expect(builtInStyles).not.toBeChecked();
    await page.getByRole("tab", { name: "Preview" }).click();
    await expect(preview.locator("table").first()).toBeVisible();
    await expect.poll(previewCss).not.toContain(TABLE_BORDER);
  });

  await test.step("3. PDF while off", async () => {
    if (!pdfEngineAvailable()) {
      expect(process.env.MAKEREPORT_REQUIRE_PDF_ENGINE, "PDF engine is required but missing").not.toBe("1");
      test.info().annotations.push({ type: "skip-step", description: "PDF engine not available; PDF step skipped" });
      return;
    }
    const [download] = await Promise.all([
      page.waitForEvent("download"),
      page.getByRole("button", { name: "Download PDF" }).click(),
    ]);
    await expectPdfDownload(download, `${TEMPLATE}.pdf`);
  });

  await test.step("4. switch on again and save: lines are back, seed is not left off", async () => {
    await builtInStyles.click();
    await showPreview();
    await expect.poll(previewCss).toContain(TABLE_BORDER);
    await expect.poll(previewCss).toMatch(BUILT_IN_TH);
    await save();
    expect(await storedFlag()).not.toContain('"disableBuiltInStyles":true');
    await shot("4-on-again");
  });
});
