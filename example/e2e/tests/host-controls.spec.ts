import { expect, test } from "../support/fixtures";
import { weasyprintAvailable } from "../support/pdf";

const TEMPLATE = "Conditional CSS Formatting";

test("host controls: onClose navigates the host, download-pdf event is handed to the host", async ({ page }) => {
  const openEditor = async () => {
    await page.goto("/templates/designer");
    await page
      .getByRole("row", { name: new RegExp(TEMPLATE) })
      .getByTitle("Edit")
      .click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
  };

  await test.step("Back hands navigation to the host", async () => {
    await openEditor();
    await page.getByRole("button", { name: "Back" }).click();
    await expect(page).toHaveURL(/\/templates$/);
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toHaveCount(0);
  });

  await test.step("Download PDF is handed to the host when the event is cancelled", async () => {
    if (!weasyprintAvailable()) {
      expect(process.env.GOWEASY_REQUIRE_WEASYPRINT, "WeasyPrint is required but missing").not.toBe("1");
      test.info().annotations.push({ type: "skip-step", description: "WeasyPrint not available; PDF step skipped" });
      return;
    }
    await openEditor();
    let downloaded = false;
    page.on("download", () => {
      downloaded = true;
    });
    await page.evaluate(() => {
      const el = document.querySelector("goweasy-designer");
      el?.addEventListener("goweasy:download-pdf", (event) => {
        event.preventDefault();
        const detail = (event as CustomEvent<{ blob: Blob; filename: string }>).detail;
        (window as unknown as { __pdf?: { filename: string; size: number } }).__pdf = {
          filename: detail.filename,
          size: detail.blob.size,
        };
      });
    });
    await page.getByRole("button", { name: "Download PDF" }).click();
    await page.waitForFunction(() => (window as unknown as { __pdf?: unknown }).__pdf !== undefined);
    const pdf = await page.evaluate(() => (window as unknown as { __pdf: { filename: string; size: number } }).__pdf);
    expect(pdf.filename).toBe(`${TEMPLATE}.pdf`);
    expect(pdf.size).toBeGreaterThan(0);
    expect(downloaded).toBe(false);
  });
});
