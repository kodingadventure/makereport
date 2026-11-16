import { expect, test } from "../support/fixtures";

test("slug wizard: auto-derive, manual override, duplicate slug error", async ({ page }) => {
  const slug = page.getByLabel("Slug");
  const reportName = page.getByLabel("Report Name");
  const create = page.getByRole("button", { name: "Create — Open Designer" });

  await page.goto("/templates/designer");
  await page.getByRole("button", { name: "Add Report" }).click();

  await reportName.fill("E2E Slug Demo");
  await expect(slug).toHaveValue("e2e-slug-demo");

  await slug.fill("invoice-default");
  await reportName.fill("E2E Slug Demo 2");
  await expect(slug).toHaveValue("invoice-default");

  await create.click();
  await expect(page.getByText("slug already in use: invoice-default")).toBeVisible();
  await expect(create).toBeVisible();
  await expect(page.getByRole("alert").filter({ hasText: "Error" })).toHaveCount(0);

  await slug.fill("e2e-slug-demo");
  await create.click();
  await expect(page.getByText("Raw Template — E2E Slug Demo 2")).toBeVisible();
  await expect(page.getByLabel("Slug")).toHaveValue("e2e-slug-demo");
});
