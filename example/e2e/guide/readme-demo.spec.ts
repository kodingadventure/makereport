import { writeFileSync } from "node:fs";
import path from "node:path";
import { DemoRecorder } from "../support/demo-recorder";
import { expect, test } from "../support/fixtures";
import { encodeGif } from "../support/gif";

const GIF_PATH = path.resolve(import.meta.dirname, "../../../docs/guide/assets/designer-demo.gif");
const TEMPLATE = "Invoice demo";

// A short invoice with an empty table body, so the whole edit fits on screen.
const HTML = `<h1>{{company.name}}</h1>
<p>Invoice {{invoiceNo}} for {{customer.name}}</p>

<table>
  <tr><th>Description</th><th class="num">Price</th></tr>
  
</table>`;
const EMPTY_LINE = 6; // the blank line inside <table>

const CSS = `body { font-family: 'Lato', sans-serif; color: #1e293b; }
h1 { color: #0f172a; margin-bottom: 4pt; }
table { width: 100%; border-collapse: collapse; margin-top: 16pt; }
th { background: #0f172a; color: #fff; text-align: left; padding: 7pt 9pt; }
td { padding: 7pt 9pt; border-bottom: 1px solid #cbd5e1; }
.num { text-align: right; }`;

// GitHub shows the README about this wide, so the text stays readable.
test.use({ viewport: { width: 1100, height: 680 }, deviceScaleFactor: 1 });

test("README demo: write a table with autocomplete, then preview it", async ({ page, request }) => {
  test.setTimeout(180_000);
  const created = await request.post("/designer/api/templates", {
    data: {
      name: TEMPLATE,
      dataSource: { type: "invoice", staticParams: {} },
      config: {
        rawHTML: HTML,
        rawCSS: CSS,
        layout: { page: { size: "A5", orientation: "portrait", margin: "10mm" } },
      },
    },
  });
  expect(created.ok()).toBe(true);
  const { id } = await created.json();

  await page.goto("/designer/");
  await page
    .getByRole("row", { name: new RegExp(TEMPLATE) })
    .getByTitle("Edit")
    .click();
  await page.getByRole("button", { name: /Report Details/i }).click(); // more room for the editor
  const panel = page.getByRole("tabpanel", { name: "HTML Template" });
  const line = panel.locator(".cm-line").nth(EMPTY_LINE - 1);
  await expect(line).toBeVisible();
  await page.evaluate(() => document.fonts.ready);

  const popup = page.locator(".cm-tooltip-autocomplete");
  const offers = (label: string) => expect(popup.getByRole("option", { name: label }).first()).toBeVisible();

  const demo = new DemoRecorder(page);
  await demo.start(700, 450);
  await demo.shot(800);
  await demo.moveTo(line);
  await line.click();
  await page.keyboard.press("End");

  await demo.caption("Fields come from your Go code");
  await demo.type("{{#each ");
  await offers("items");
  await demo.shot(1200);
  await demo.press("Enter", 900);

  await demo.caption("Autocomplete knows you are inside items");
  await demo.insert("<tr>\n      <td>", 400);
  await demo.type("{{");
  await offers("description");
  await demo.shot(1500);
  await demo.type("des");
  await demo.press("Enter", 700);

  await demo.caption("Helpers format the values");
  await demo.insert('</td>\n      <td class="num">', 400);
  await demo.type("{{formatN");
  await offers("formatNumber");
  await demo.shot(900);
  await demo.press("Enter", 500);
  await offers("unitPrice");
  await demo.shot(900);
  await demo.type("unit");
  await demo.press("Enter", 700);
  await page.keyboard.press("End"); // keeps the helper's default arguments
  await demo.insert("</td>\n    </tr>", 900);

  await demo.caption("Preview, then download the PDF");
  const preview = page.getByRole("tab", { name: "Preview", exact: true });
  await demo.moveTo(preview);
  await preview.click();
  const rows = page.frameLocator('iframe[title="Report preview"]').locator("tr");
  await expect.poll(() => rows.count()).toBeGreaterThan(1);
  await demo.shot(2000);
  await demo.moveTo(page.getByRole("button", { name: "Download PDF" }));
  await demo.shot(2500);

  writeFileSync(GIF_PATH, encodeGif(demo.frames));
  expect((await request.delete(`/designer/api/templates/${id}`)).ok()).toBe(true);
});
