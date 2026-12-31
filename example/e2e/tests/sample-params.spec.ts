import { expect, test } from "../support/fixtures";

const NAME = "E2E Sample Params";
const SLUG = "e2e-sample-params";

test("designer: sample parameters feed the preview but not a by-slug render", async ({ page }) => {
  const preview = page.frameLocator('iframe[title="Report preview"]');

  // The data source returns the first listed invoice when it gets no id.
  const listed = await page.request.get("/api/invoices?limit=2");
  expect(listed.ok()).toBeTruthy();
  const { items } = (await listed.json()) as { items: Array<{ id: number; number: string }> };
  const [first, other] = items;
  const heading = (number: string) => preview.getByRole("heading", { name: `Invoice ${number}` });

  const openPreview = async () => {
    await page.getByRole("tab", { name: "HTML Template" }).click();
    await page.getByRole("tab", { name: "Preview" }).click();
  };

  try {
    await test.step("create a report on invoice-detail", async () => {
      await page.goto("/templates/designer");
      await page.getByRole("button", { name: "Add Report" }).click();
      await page.getByLabel("Report Name").fill(NAME);
      await page.getByRole("combobox", { name: "Data Source" }).click();
      await page.getByRole("option", { name: "invoice-detail" }).click();
      await page.getByRole("button", { name: "Create — Open Designer" }).click();
      await expect(page.getByText(`Raw Template — ${NAME}`)).toBeVisible();

      const htmlPanel = page.getByRole("tabpanel", { name: "HTML Template" });
      await htmlPanel.getByRole("textbox").first().click();
      await page.keyboard.insertText("<h1>Invoice {{number}}</h1>");
    });

    await test.step("a Number id picks another invoice in the preview", async () => {
      await openPreview();
      await expect(heading(first.number)).toBeVisible();

      // The data source declares `id`, so its row is already there.
      const value = page.getByRole("textbox", { name: "id", exact: true });
      await value.fill(String(other.id));
      await value.blur();
      // The open Preview tab reloads on its own.
      await expect(heading(other.number)).toBeVisible();
    });

    await test.step("an id that does not exist is told under Data Settings only", async () => {
      const settings = page.getByRole("region", { name: /data settings/i });
      const message = settings.getByText("invoice 999999 not found");
      const value = page.getByRole("textbox", { name: "id", exact: true });

      await value.fill("999999");
      await value.blur();
      await expect(message).toBeVisible();
      await expect(preview.getByRole("heading")).toHaveCount(0);
      await expect(page.getByText("The data could not be read. Check Data Settings on the left.")).toBeVisible();
      await expect(page.getByRole("combobox", { name: "Data Source" })).not.toHaveAttribute("aria-invalid", "true");
      await expect(page.getByRole("alert")).toHaveCount(0);

      await value.fill(String(other.id));
      await value.blur();
      await expect(heading(other.number)).toBeVisible();
      await expect(message).toHaveCount(0);
      await expect(page.getByRole("alert")).toHaveCount(0);
    });

    await test.step("JSON shows the same value", async () => {
      await page.getByText("JSON", { exact: true }).click();
      const json = page.getByRole("textbox", { name: "JSON" });
      await expect.poll(async () => JSON.parse(await json.inputValue())).toEqual({ id: other.id });
    });

    await test.step("the value survives save and reload", async () => {
      const [response] = await Promise.all([
        page.waitForResponse((r) => r.request().method() === "PUT" && r.url().includes("/designer/api/templates/")),
        page.getByRole("button", { name: "Save Report" }).click(),
      ]);
      expect(response.status()).toBe(200);

      await page.reload();
      await page.goto("/templates/designer");
      await page
        .getByRole("row", { name: new RegExp(NAME) })
        .getByTitle("Edit")
        .click();
      await expect(page.getByRole("textbox", { name: "id", exact: true })).toHaveValue(String(other.id));
      await openPreview();
      await expect(heading(other.number)).toBeVisible();
    });

    await test.step("by slug without parameters prints the first invoice", async () => {
      const printed = await page.request.post(`/designer/api/render/preview-by-slug/${SLUG}`, { data: {} });
      expect(printed.ok()).toBeTruthy();
      const { html } = (await printed.json()) as { html: string };
      expect(html).toContain(`Invoice ${first.number}`);
      expect(html).not.toContain(other.number);
    });
  } finally {
    const list = await page.request.get("/designer/api/templates");
    const body = await list.json();
    const templates: Array<{ id: string; name: string }> = Array.isArray(body) ? body : body.data;
    for (const template of templates.filter((t) => t.name === NAME)) {
      await page.request.delete(`/designer/api/templates/${template.id}`);
    }
  }
});
