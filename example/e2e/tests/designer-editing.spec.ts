import type { APIRequestContext, Locator, Page } from "@playwright/test";
import { expect, test } from "../support/fixtures";
import { apiPort } from "../support/servers";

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

async function uploadImage(request: APIRequestContext) {
  const id = `e2e-image-${Date.now().toString(36)}`;
  const file = { name: `${id}.png`, mimeType: "image/png", buffer: PNG };
  const response = await request.post(ASSETS_API, { multipart: { id, file } });
  expect(response.status()).toBe(201);
  uploadedId = id;
  return id;
}

async function insertImage(page: Page, id: string) {
  await openTab(page, "Assets");
  await page
    .getByRole("tabpanel", { name: "Assets" })
    .locator(".mantine-Card-root")
    .filter({ has: page.getByText(id, { exact: true }) })
    .last()
    .getByRole("button", { name: "Insert" })
    .click();
}

// Replaces the editor's content and leaves the cursor where `^` is.
async function writeWithCursor(page: Page, editor: Locator, marked: string) {
  const at = marked.indexOf("^");
  await editor.click();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.insertText(marked.slice(0, at) + marked.slice(at + 1));
  await page.keyboard.press("ControlOrMeta+Home");
  for (let i = 0; i < at; i++) await page.keyboard.press("ArrowRight");
}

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

  await test.step("the thumbnail has room inside its card", async () => {
    const frame = assets.locator(".mantine-Card-root").filter({ hasText: assetId }).last();
    const frameBox = await frame.boundingBox();
    const imageBox = await frame.getByAltText(`${assetId}.png`).boundingBox();
    expect(imageBox!.y - frameBox!.y).toBeGreaterThanOrEqual(12);
  });

  await test.step("Insert and delete share one line", async () => {
    await page.setViewportSize({ width: 1280, height: 800 });
    const frame = assets.locator(".mantine-Card-root").filter({ hasText: assetId }).last();
    const insert = await frame.getByRole("button", { name: "Insert" }).boundingBox();
    const remove = await frame.getByRole("button", { name: `Delete ${assetId}.png` }).boundingBox();
    expect(remove!.y).toBeLessThan(insert!.y + insert!.height);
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

test("designer: Insert appends to a template nobody has clicked in, and Undo takes it back", async ({ page }) => {
  const id = await uploadImage(page.request);
  await openTemplate(page);
  const editor = firstEditor(page, "HTML Template");
  await expect(editor).toContainText("{{");
  const before = await editor.innerText();

  await insertImage(page, id);

  await expect(page.getByRole("tab", { name: "HTML Template" })).toHaveAttribute("aria-selected", "true");
  await expect(editor).toBeFocused();
  const added = editor.locator(".cm-line").last();
  await expect(added).toHaveText(`<img src="{{asset "${id}"}}">`);
  await expect(added).toBeInViewport();

  await page.keyboard.press("ControlOrMeta+z");
  await expect(editor).toHaveText(before, { useInnerText: true });
});

test("designer: Insert goes where the cursor last was", async ({ page }) => {
  const id = await uploadImage(page.request);
  const img = `<img src="{{asset "${id}"}}">`;
  await openTemplate(page);
  const html = firstEditor(page, "HTML Template");
  await expect(html).toContainText("{{");

  await test.step("in the middle of the HTML", async () => {
    await writeWithCursor(page, html, "<p>first</p><p>sec^ond</p>");
    await insertImage(page, id);
    await expect(html).toBeFocused();
    await expect(html).toHaveText(`<p>first</p><p>sec${img}ond</p>`);
  });

  await test.step("after the tag the cursor is inside of", async () => {
    await writeWithCursor(page, html, '<p class="x^">text</p>');
    await insertImage(page, id);
    await expect(html).toHaveText(`<p class="x">${img}text</p>`);
  });

  await test.step("where the cursor is after Format", async () => {
    await writeWithCursor(page, html, "<div><p>first</p><p>sec^ond</p></div>");
    await page.getByRole("tabpanel", { name: "HTML Template" }).getByRole("button", { name: "Format" }).first().click();
    await expect(html.locator(".cm-line").filter({ hasText: "second" })).toHaveText("<p>second</p>");
    await insertImage(page, id);
    await expect(html.locator(".cm-line").filter({ hasText: id })).toHaveText(`<p>sec${img}ond</p>`);
  });

  await test.step("in the footer", async () => {
    const template = await html.innerText();
    await openTab(page, "Header & Footer");
    const editors = page.getByRole("tabpanel", { name: "Header & Footer" }).locator(".cm-content");
    const header = editors.nth(0);
    const footer = editors.nth(1);
    await writeWithCursor(page, footer, "<div>foot^er</div>");
    await insertImage(page, id);

    await expect(page.getByRole("tab", { name: "Header & Footer" })).toHaveAttribute("aria-selected", "true");
    await expect(footer).toBeFocused();
    await expect(footer).toHaveText(`<div>foot${img}er</div>`);
    await expect(header).not.toContainText(id);
    await page.keyboard.press("ControlOrMeta+z");
    await expect(footer).toHaveText("<div>footer</div>");

    await openTab(page, "HTML Template");
    await expect(html).toHaveText(template, { useInnerText: true });
  });
});

test("designer: Format warns about a misplaced block until the template is edited", async ({ page }) => {
  await openTemplate(page);
  const editor = firstEditor(page, "HTML Template");
  const panel = page.getByRole("tabpanel", { name: "HTML Template" });
  const format = panel.getByRole("button", { name: "Format" }).first();
  const warning = panel.getByText("{{/each}} may be in the wrong place");
  await clearEditor(page, editor);
  await page.keyboard.insertText("<table>{{#each rows}}<tr><td>x</td>{{/each}}</tr></table>");

  await format.click();
  await expect(warning).toBeVisible();

  await editor.click();
  await page.keyboard.press("ControlOrMeta+End");
  await page.keyboard.insertText("<p>edited</p>");
  await expect(warning).toHaveCount(0);

  await clearEditor(page, editor);
  await page.keyboard.insertText("<table>{{#each rows}}<tr><td>formatted</td></tr>{{/each}}</table>");
  await format.click();
  await expect(editor.locator(".cm-line").nth(1)).toBeVisible();
  await expect(warning).toHaveCount(0);
});

test("designer: typing closing tags by hand adds no extra ones", async ({ page }) => {
  await openTemplate(page);
  const editor = firstEditor(page, "HTML Template");
  await editor.click();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.press("Backspace");
  await page.keyboard.type("<tr><td>{{id}}</td></tr>");
  await expect(editor).toHaveText("<tr><td>{{id}}</td></tr>");
});

test("designer: a suggested each block takes its list from the data and stays one block", async ({ page }) => {
  await openTemplate(page);
  const editor = firstEditor(page, "HTML Template");
  const option = (name: string) =>
    page.getByRole("tabpanel", { name: "HTML Template" }).getByRole("option").filter({ hasText: name });
  await clearEditor(page, editor);

  await page.keyboard.type("{{#ea");
  await option("each").click();
  await option("rows").click();
  await expect(editor).toHaveText(/^\{\{#each rows\}\}\s*\{\{\/each\}\}$/);

  await test.step("picking the list again replaces only its name", async () => {
    await page.keyboard.press("ControlOrMeta+Home");
    for (let i = 0; i < "{{#each rows".length; i++) await page.keyboard.press("ArrowRight");
    for (let i = 0; i < "rows".length; i++) await page.keyboard.press("Backspace");
    await page.keyboard.press("Control+Space");
    await expect(option("rows")).toBeVisible();
    await expect(option("table")).toHaveCount(0);
    await option("rows").click();
    await expect(editor).toHaveText(/^\{\{#each rows\}\}\s*\{\{\/each\}\}$/);
  });
});

test("designer: picking the selected page size or orientation again keeps it", async ({ page }) => {
  await openTemplate(page);
  for (const [label, value] of [
    ["Page Size", "Letter"],
    ["Orientation", "Landscape"],
  ]) {
    const select = page.getByRole("combobox", { name: label });
    for (let i = 0; i < 2; i++) {
      await select.click();
      await page.getByRole("option", { name: value }).click();
    }
    await expect(select).toHaveValue(value);
  }
});

test("designer page: the browser asks before a reload drops unsaved changes", async ({ page }) => {
  await page.goto(`http://127.0.0.1:${apiPort}/designer/`);
  await page
    .getByRole("row", { name: new RegExp(TEMPLATE) })
    .getByTitle("Edit")
    .click();
  const editor = firstEditor(page, "HTML Template");
  await expect(editor).toContainText("{{");
  await editor.click();
  await page.keyboard.insertText("UNSAVED");
  await expect(page.getByText("Unsaved changes")).toBeVisible();

  const dialog = page.waitForEvent("dialog");
  const reload = page.reload();
  const asked = await dialog;
  expect(asked.type()).toBe("beforeunload");
  await asked.accept();
  await reload;
});

async function clearEditor(page: Page, editor: Locator) {
  await editor.click();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.press("Backspace");
}

test("designer: the preview explains a failed render, an empty template and page numbers", async ({ page }) => {
  await openTemplate(page);
  const html = firstEditor(page, "HTML Template");
  await expect(html).toContainText("{{");
  const panel = page.getByRole("tabpanel", { name: "Preview" });
  const frame = panel.locator("iframe.preview-frame");
  const failed = panel.getByText("The preview failed.");
  const hint = panel.getByText("The preview is one long page.");

  await openTab(page, "Preview");
  await expect(frame).toBeVisible();

  await test.step("a template that no longer parses takes the old preview away", async () => {
    await openTab(page, "HTML Template");
    await clearEditor(page, html);
    await page.keyboard.insertText("{{#each rows}}<p>row</p>");
    await openTab(page, "Preview");
    await expect(failed).toBeVisible();
    await expect(frame).toHaveCount(0);
  });

  await test.step("Refresh brings it back once fixed", async () => {
    await openTab(page, "HTML Template");
    await html.click();
    await page.keyboard.press("ControlOrMeta+End");
    await page.keyboard.insertText("{{/each}}");
    await openTab(page, "Preview");
    await expect(frame).toBeVisible();
    // Refresh selects this tab again once it has rendered, so let it finish
    // before moving on.
    const refreshed = page.waitForResponse((response) => response.url().includes("/render/preview"));
    await panel.getByRole("button", { name: "Refresh" }).click();
    await refreshed;
    await expect(panel.getByRole("button", { name: "Refresh" })).not.toHaveAttribute("data-loading");
    await expect(frame).toBeVisible();
    await expect(failed).toHaveCount(0);
    await expect(hint).toHaveCount(0);
  });

  const editors = page.getByRole("tabpanel", { name: "Header & Footer" }).locator(".cm-content");

  await test.step("an empty template says so", async () => {
    await openTab(page, "HTML Template");
    await clearEditor(page, html);
    await openTab(page, "Header & Footer");
    await clearEditor(page, editors.nth(0));
    await clearEditor(page, editors.nth(1));
    await openTab(page, "Preview");
    await expect(panel.getByText("The template is still empty.")).toBeVisible();
    await expect(frame).toHaveCount(0);
  });

  await test.step("page numbers come with a note", async () => {
    await openTab(page, "Header & Footer");
    await editors.nth(1).click();
    await page.keyboard.insertText("<div>Page {{#page}} of {{#totalPages}}</div>");
    await openTab(page, "Preview");
    await expect(frame).toBeVisible();
    await expect(hint).toBeVisible();
  });
});

test("designer: the preview sheet follows the page size", async ({ page }) => {
  await openTemplate(page);
  await openTab(page, "Preview");
  const panel = page.getByRole("tabpanel", { name: "Preview" });
  const sheet = panel.locator(".preview-sheet");
  await expect(panel.getByText("A4 · 210 × 297 mm · Portrait")).toBeVisible();
  const a4 = await sheet.boundingBox();

  await page.getByRole("combobox", { name: "Page Size" }).click();
  await page.getByRole("option", { name: "A5" }).click();

  await expect(panel.getByText("A5 · 148 × 210 mm · Portrait")).toBeVisible();
  const a5 = await sheet.boundingBox();
  expect(a5?.width).toBeLessThan(a4?.width ?? 0);
});

test("designer: a custom page size shares one unit with the margins", async ({ page }) => {
  await openTemplate(page);
  const pick = async (label: string, value: string) => {
    await page.getByRole("combobox", { name: label }).click();
    await page.getByRole("option", { name: value, exact: true }).click();
  };
  const width = page.getByRole("textbox", { name: "Width" });
  const height = page.getByRole("textbox", { name: "Height" });
  await expect(page.getByRole("combobox", { name: "Page Size" })).toHaveValue("A4");

  await pick("Page Size", "Custom");
  await expect(width).toHaveValue("210 mm");
  await expect(height).toHaveValue("297 mm");
  await expect(page.getByRole("combobox", { name: "Orientation" })).toHaveCount(0);

  await pick("Unit", "cm");
  await expect(width).toHaveValue("21 cm");
  await expect(height).toHaveValue("29.7 cm");

  await width.fill("10");
  await openTab(page, "Preview");
  const frame = page.getByRole("tabpanel", { name: "Preview" }).locator("iframe.preview-frame");
  await expect(frame).toHaveAttribute("srcdoc", /--page-width: 10cm;/);
});
