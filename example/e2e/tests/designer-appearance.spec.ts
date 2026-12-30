import type { Page } from "@playwright/test";
import { expect, test } from "../support/fixtures";

const TEMPLATE = "Conditional CSS Formatting";
const TRANSPARENT = "rgba(0, 0, 0, 0)";

type Designer = HTMLElement & { theme: unknown; colorScheme: string | null };

async function openEditor(page: Page) {
  await page.goto("/templates/designer");
  await page
    .getByRole("row", { name: new RegExp(TEMPLATE) })
    .getByTitle("Edit")
    .click();
  await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
}

const setScheme = (page: Page, scheme: string) =>
  page.evaluate((value) => {
    document.querySelector<Designer>("makereport-designer")!.colorScheme = value;
  }, scheme);

test("panel headings have a background in light and dark mode", async ({ page }) => {
  await openEditor(page);
  const heading = page.getByRole("button", { name: "Report Settings", exact: true });
  const background = () => heading.evaluate((el) => getComputedStyle(el).backgroundColor);

  const seen: string[] = [];
  for (const scheme of ["light", "dark"]) {
    await setScheme(page, scheme);
    await page.mouse.move(0, 0);
    await expect(page.locator(`makereport-designer [data-mantine-color-scheme="${scheme}"]`)).toBeAttached();
    const resting = await background();
    expect(resting).not.toBe(TRANSPARENT);
    await heading.hover();
    await expect.poll(background).not.toBe(resting);
    seen.push(resting, await background());
  }
  expect(new Set(seen).size).toBe(4);
});

test("colorScheme auto follows the system after another value", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await openEditor(page);
  const scheme = page.locator("makereport-designer [data-mantine-color-scheme]").first();
  await setScheme(page, "light");
  await expect(scheme).toHaveAttribute("data-mantine-color-scheme", "light");
  await setScheme(page, "auto");
  await expect(scheme).toHaveAttribute("data-mantine-color-scheme", "dark");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(scheme).toHaveAttribute("data-mantine-color-scheme", "light");
});

test("two designers on one page keep their own theme, portals included", async ({ page }) => {
  await page.goto("/templates/designer");
  await expect(page.locator("makereport-designer button").first()).toBeVisible();
  const colors = await page.evaluate(async () => {
    const first = document.querySelector<Designer>("makereport-designer")!;
    const second = document.createElement("makereport-designer") as Designer;
    first.theme = { primaryColor: "red" };
    second.theme = { primaryColor: "green" };
    document.body.appendChild(second);
    await new Promise((resolve) => setTimeout(resolve, 500));
    const primary = (el: Element) => getComputedStyle(el).getPropertyValue("--mantine-primary-color-filled").trim();
    const roots = [first, second].map((d) => d.querySelector("[data-mantine-color-scheme]")!);
    const portals = [...document.querySelectorAll("body > [data-makereport-designer] > [data-mantine-color-scheme]")];
    return { roots: roots.map(primary), portals: portals.map(primary) };
  });
  expect(colors.roots[0]).toBeTruthy();
  expect(colors.roots[0]).not.toBe(colors.roots[1]);
  expect(colors.portals).toEqual(colors.roots);
});
