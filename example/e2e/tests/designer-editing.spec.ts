import type { Locator, Page } from "@playwright/test";
import { expect, test } from "../support/fixtures";

const TEMPLATE = "Conditional CSS Formatting";
const ASSETS_API = "/designer/api/assets";
// A 1x1 transparent PNG.
const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==",
  "base64",
);

// The server writes uploads into example/assets, which no run wipes.
let uploadedId: string | null = null;

test.afterEach(async ({ request }) => {
  if (!uploadedId) return;
  const response = await request.delete(`${ASSETS_API}/${uploadedId}`);
  // 404: the test failed before the upload went through.
  expect([204, 404]).toContain(response.status());
  uploadedId = null;
});

async function openTemplate(page: Page) {
  await page.goto("/templates/designer");
  await page
    .getByRole("row", { name: new RegExp(TEMPLATE) })
    .getByTitle("Edit")
    .click();
  await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
}

const openTab = (page: Page, name: string) => page.getByRole("tab", { name }).click();

// The first editor of the tab: the template HTML, or the header.
const firstEditor = (page: Page, tab: string) => page.getByRole("tabpanel", { name: tab }).getByRole("textbox").first();

async function typeOnNewLine(page: Page, editor: Locator, text: string) {
  await editor.click();
  await page.keyboard.press("ControlOrMeta+End");
  await page.keyboard.press("Enter");
  await page.keyboard.type(text);
}

// CodeMirror lays out its gutter from measurements, which an editor built in a
// hidden tab has to take again once the tab is shown.
async function expectGutterAligned(editor: Locator) {
  const number = editor.locator(".cm-lineNumbers .cm-gutterElement").filter({ hasText: /^1$/ });
  const line = editor.locator(".cm-line").first();
  await expect(number).toBeVisible();
  await expect
    .poll(async () => Math.abs(((await number.boundingBox())?.y ?? -100) - ((await line.boundingBox())?.y ?? 100)))
    .toBeLessThan(2);
}

test("designer: undo history survives a tab switch", async ({ page }) => {
  await openTemplate(page);
  const editor = firstEditor(page, "HTML Template");
  await expect(editor).toContainText("{{");
  const before = await editor.innerText();

  await editor.click();
  await page.keyboard.press("ControlOrMeta+End");
  await page.keyboard.insertText("UNDO-MARKER");
  await expect(editor).toContainText("UNDO-MARKER");

  await openTab(page, "Assets");
  await openTab(page, "HTML Template");
  await editor.click();
  await page.keyboard.press("ControlOrMeta+z");

  await expect(editor).not.toContainText("UNDO-MARKER");
  await expect(editor).toHaveText(before, { useInnerText: true });

  await openTab(page, "Header & Footer");
  const editors = page.getByRole("tabpanel", { name: "Header & Footer" }).locator(".cm-editor");
  await expect(editors).toHaveCount(2);
  await expectGutterAligned(editors.nth(0));
  await expectGutterAligned(editors.nth(1));
});

test("designer: an uploaded image stays listed and is suggested right away", async ({ page }) => {
  const assetId = `e2e-image-${Date.now().toString(36)}`;
  const assets = page.getByRole("tabpanel", { name: "Assets" });
  const card = assets.getByText(assetId, { exact: true }).last();

  await openTemplate(page);

  await test.step("upload an image", async () => {
    await openTab(page, "Assets");
    const chooser = page.waitForEvent("filechooser");
    await assets.getByRole("button", { name: "Upload image" }).click();
    await (await chooser).setFiles({ name: `${assetId}.png`, mimeType: "image/png", buffer: PNG });
    await expect(assets.getByRole("textbox", { name: "Asset ID" })).toHaveValue(assetId);
    uploadedId = assetId;
    await assets.getByRole("button", { name: "Upload", exact: true }).click();
    await expect(card).toBeVisible();
  });

  await test.step("the image is still listed after a tab switch", async () => {
    await openTab(page, "HTML Template");
    await openTab(page, "Assets");
    await expect(card).toBeVisible();
  });

  // Every image the server lists, and nothing else: no data fields.
  const listed = await page.request.get(`${ASSETS_API}?limit=100`);
  const imageIds = ((await listed.json()) as { data: { id: string }[] }).data.map((a) => a.id).sort();

  for (const tab of ["HTML Template", "Header & Footer"]) {
    await test.step(`{{asset suggests it on the ${tab} tab`, async () => {
      await openTab(page, tab);
      const panel = page.getByRole("tabpanel", { name: tab });
      const editor = firstEditor(page, tab);
      await typeOnNewLine(page, editor, "{{asset ");

      const popup = panel.locator(".cm-tooltip-autocomplete");
      await expect(popup.getByRole("option").filter({ hasText: assetId })).toBeVisible();
      await expect
        .poll(async () => (await popup.locator(".cm-completionLabel").allTextContents()).sort())
        .toEqual(imageIds);

      await popup.getByRole("option").filter({ hasText: assetId }).click();
      await expect(editor).toContainText(`{{asset "${assetId}"}}`);
    });
  }
});
