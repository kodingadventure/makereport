import { expect, test } from "../support/fixtures";
import { expectPdfDownload, pdfEngineAvailable } from "../support/pdf";

const INVOICE = "INV-2025-001";

test("invoice: print dialog previews and downloads PDF", async ({ page }) => {
  await page.goto("/invoices");
  await page.getByRole("row", { name: new RegExp(INVOICE) }).click();
  await expect(page.getByText(INVOICE).first()).toBeVisible();
  await page.getByRole("button", { name: "Print" }).click();

  const dialog = page.getByRole("dialog", { name: `Print ${INVOICE}` });
  await expect(dialog).toBeVisible();
  await expect(dialog.locator('iframe[title="Invoice preview"]')).toBeVisible();
  await expect(page.frameLocator('iframe[title="Invoice preview"]').getByText(INVOICE).first()).toBeVisible();
  await expect(page.getByText("Failed to render preview")).toHaveCount(0);

  if (!pdfEngineAvailable()) {
    expect(process.env.MAKEREPORT_REQUIRE_PDF_ENGINE, "PDF engine is required but missing").not.toBe("1");
    test.info().annotations.push({ type: "skip-step", description: "PDF engine not available; PDF step skipped" });
    return;
  }
  const [download] = await Promise.all([
    page.waitForEvent("download"),
    dialog.getByRole("button", { name: "Download PDF" }).click(),
  ]);
  await expectPdfDownload(download, `${INVOICE}.pdf`);
});
