import { mkdirSync } from "node:fs";
import path from "node:path";
import type { Page } from "@playwright/test";
import { expect, test } from "../support/fixtures";

const ASSETS_DIR = path.resolve(import.meta.dirname, "../../../docs/guide/assets");
const TEMPLATE = "Invoice with Letterhead";

async function shoot(page: Page, name: string) {
  await page.evaluate(() => document.fonts.ready);
  await page.screenshot({
    path: path.join(ASSETS_DIR, `${name}.png`),
    animations: "disabled",
    caret: "hide",
  });
}

test("guide screenshots: designer walkthrough", async ({ page }) => {
  mkdirSync(ASSETS_DIR, { recursive: true });

  const htmlPanel = page.getByRole("tabpanel", { name: "HTML Template" });
  const preview = page.frameLocator('iframe[title="Report preview"]');
  const tab = (name: string) => page.getByRole("tab", { name, exact: true });

  await test.step("report-list", async () => {
    await page.goto("/designer/");
    await expect(page.getByRole("row", { name: new RegExp(TEMPLATE) })).toBeVisible();
    await shoot(page, "report-list");
  });

  await test.step("create-report-wizard", async () => {
    await page.getByRole("button", { name: "New Report" }).click();
    await page.getByLabel("Report Name").fill("Monthly orders");
    await page.getByRole("combobox", { name: "Data Source" }).click();
    await page.getByRole("option", { name: "orders", exact: true }).click();
    await expect(page.getByLabel("Slug")).toHaveValue("monthly-orders");
    await expect(page.getByRole("combobox", { name: "Data Source" })).toHaveValue("orders");
    await page.getByRole("textbox", { name: "Report Name" }).blur();
    await shoot(page, "create-report-wizard");
    await page.getByRole("button", { name: "Back" }).click(); // nothing is saved
  });

  await test.step("editor-html", async () => {
    await expect(page.getByRole("row", { name: new RegExp(TEMPLATE) })).toBeVisible();
    await page
      .getByRole("row", { name: new RegExp(TEMPLATE) })
      .getByTitle("Edit")
      .click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
    await expect(htmlPanel.getByRole("textbox").first()).toBeVisible();
    await shoot(page, "editor-html");
  });

  await test.step("editor-header-footer", async () => {
    await tab("Header & Footer").click();
    await expect(tab("Header & Footer")).toHaveAttribute("aria-selected", "true");
    await shoot(page, "editor-header-footer");
  });

  await test.step("assets-panel", async () => {
    await tab("Assets").click();
    await expect(tab("Assets")).toHaveAttribute("aria-selected", "true");
    await expect(page.getByText("logo.svg").first()).toBeVisible();
    await shoot(page, "assets-panel");
  });

  await test.step("fonts-panel", async () => {
    await tab("Fonts").click();
    await expect(tab("Fonts")).toHaveAttribute("aria-selected", "true");
    await expect(page.getByText(/Lato/).first()).toBeVisible();
    await shoot(page, "fonts-panel");
  });

  await test.step("preview", async () => {
    await page.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(tab("Preview")).toHaveAttribute("aria-selected", "true");
    await expect(preview.locator("body")).not.toBeEmpty();
    await expect(preview.locator(".letterhead")).toBeVisible();
    await shoot(page, "preview");
  });

  await test.step("preview-warnings", async () => {
    await tab("HTML Template").click();
    const editor = htmlPanel.getByRole("textbox").first();
    await editor.click();
    await page.keyboard.press("ControlOrMeta+Home");
    // insertText is one input event: avoids CodeMirror auto-close and autocomplete popups.
    await page.keyboard.insertText('<img src="https://cdn.example.com/logo.png" alt="Logo"><p>{{this.cusotmer}}</p>\n');
    await page.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(tab("Preview")).toHaveAttribute("aria-selected", "true");
    await expect(page.getByText("Some images, fonts or stylesheets were blocked")).toBeVisible();
    await expect(page.getByText("Some fields resolved to nothing")).toBeVisible();
    await shoot(page, "preview-warnings"); // never saved: the edit stays in the browser
  });
});
