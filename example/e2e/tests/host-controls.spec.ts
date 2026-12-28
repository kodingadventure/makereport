import { expect, test } from "../support/fixtures";
import { pdfEngineAvailable } from "../support/pdf";

const TEMPLATE = "Conditional CSS Formatting";

test("host controls: onClose navigates the host, download-pdf event is handed to the host", async ({ page }) => {
  const openEditor = async () => {
    const list = await page.request.get("/designer/api/templates");
    const { data } = (await list.json()) as { data: { id: string; name: string }[] };
    const id = data.find((t) => t.name === TEMPLATE)!.id;
    await page.goto("/templates");
    await page.locator(`a[href="/templates/designer/${id}"]`).click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
  };

  await test.step("Back hands navigation to the host", async () => {
    await openEditor();
    await page.getByRole("button", { name: "Back" }).click();
    await expect(page).toHaveURL(/\/templates$/);
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toHaveCount(0);
  });

  await test.step("unsaved changes: Back asks before discarding", async () => {
    await openEditor();
    await page.evaluate(() => {
      const w = window as unknown as { __dirty: boolean[] };
      w.__dirty = [];
      document.querySelector("makereport-designer")?.addEventListener("makereport:dirty-change", (event) => {
        w.__dirty.push((event as CustomEvent<{ dirty: boolean }>).detail.dirty);
      });
    });
    const dirtyLog = () => page.evaluate(() => (window as unknown as { __dirty: boolean[] }).__dirty);
    const reportName = page.getByLabel("Report Name");
    await reportName.fill(`${TEMPLATE} x`);
    await expect.poll(dirtyLog).toEqual([true]);
    await reportName.fill(TEMPLATE);
    await expect.poll(dirtyLog).toEqual([true, false]);
    await reportName.fill(`${TEMPLATE} x`);
    await expect.poll(dirtyLog).toEqual([true, false, true]);

    await page.getByRole("button", { name: "Back" }).click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByText("Discard unsaved changes?")).toBeVisible();
    await dialog.getByRole("button", { name: "Keep Editing" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();

    await page.getByRole("button", { name: "Back" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Discard Changes" }).click();
    await expect(page).toHaveURL(/\/templates$/);
    await expect.poll(async () => (await dirtyLog()).at(-1)).toBe(false);
  });

  await test.step("delete asks in a modal", async () => {
    const name = `E2E Delete ${Date.now()}`;
    await page.goto("/templates/designer");
    await page.getByRole("button", { name: "Add Report" }).click();
    await page.getByLabel("Report Name").fill(name);
    await page.getByRole("button", { name: "Create — Open Designer" }).click();
    await expect(page.getByText(`Raw Template — ${name}`)).toBeVisible();

    await page.goto("/templates/designer");
    const row = page.getByRole("row", { name: new RegExp(name) });
    await row.getByTitle("Delete").click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByText(`Delete "${name}"?`)).toBeVisible();
    await dialog.getByRole("button", { name: "Cancel" }).click();
    await expect(row).toBeVisible();

    await row.getByTitle("Delete").click();
    await page.getByRole("dialog").getByRole("button", { name: "Delete" }).click();
    await expect(row).toHaveCount(0);
  });

  await test.step("inner seams take host classes", async () => {
    await page.goto("/templates/designer");
    await page.evaluate(() => {
      const el = document.querySelector("makereport-designer") as (HTMLElement & { classNames?: unknown }) | null;
      if (el) {
        el.classNames = {
          sidePanelLeft: "e2e-left",
          sidePanelRight: "e2e-right",
          tabs: "e2e-tabs",
          codeEditor: "e2e-code",
          previewPanel: "e2e-preview",
        };
      }
    });
    await page
      .getByRole("row", { name: new RegExp(TEMPLATE) })
      .getByTitle("Edit")
      .click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
    await expect(page.locator(".e2e-left").first()).toBeVisible();
    await expect(page.locator(".e2e-right").first()).toBeVisible();
    await expect(page.locator(".e2e-tabs").first()).toBeVisible();
    expect(await page.locator(".e2e-code").count()).toBeGreaterThanOrEqual(1);
    await page.getByRole("tab", { name: "Preview" }).click();
    await expect(page.locator(".e2e-preview").first()).toBeVisible();
  });

  await test.step("defaultPanelsCollapsed starts the editor with panels collapsed", async () => {
    await page.goto("/templates/designer");
    await page.evaluate(() => {
      const el = document.querySelector("makereport-designer") as
        (HTMLElement & { defaultPanelsCollapsed?: unknown }) | null;
      if (el) el.defaultPanelsCollapsed = true;
    });
    await page
      .getByRole("row", { name: new RegExp(TEMPLATE) })
      .getByTitle("Edit")
      .click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
    await expect(page.getByRole("button", { name: "Show Report Details" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Show Available Fields" })).toBeVisible();
    await expect(page.getByText("Report Settings")).toHaveCount(0);
  });

  await test.step("host spacing reaches editorArea and collapsed rails", async () => {
    await page.goto("/templates/designer");
    await page.evaluate(() => {
      const el = document.querySelector("makereport-designer") as
        (HTMLElement & { defaultPanelsCollapsed?: unknown; styles?: unknown }) | null;
      if (!el) return;
      el.defaultPanelsCollapsed = true;
      el.styles = {
        editorArea: { padding: "32px 24px" },
        root: { "--makereport-panel-rail-width": "28px", "--makereport-panel-rail-gap": "4px" },
      };
    });
    await page
      .getByRole("row", { name: new RegExp(TEMPLATE) })
      .getByTitle("Edit")
      .click();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
    const area = await page.evaluate(() => {
      const cs = getComputedStyle(document.querySelector(".editor-area") as Element);
      return { top: cs.paddingTop, left: cs.paddingLeft };
    });
    expect(area).toEqual({ top: "32px", left: "24px" });
    const rail = await page.evaluate(() => {
      const el = document.querySelector('[data-collapsed="true"]') as HTMLElement;
      return { width: el.getBoundingClientRect().width, gap: getComputedStyle(el).marginRight };
    });
    expect(rail).toEqual({ width: 28, gap: "4px" });
    await page.evaluate(() => {
      const el = document.querySelector("makereport-designer") as
        (HTMLElement & { defaultPanelsCollapsed?: unknown; styles?: unknown }) | null;
      if (!el) return;
      el.styles = null;
      el.defaultPanelsCollapsed = false;
    });
  });

  await test.step("locale switches UI language in place", async () => {
    await openEditor();
    const setProps = (props: { locale?: string | null; labels?: Record<string, string> | null }) =>
      page.evaluate((p) => {
        const el = document.querySelector("makereport-designer") as
          (HTMLElement & { locale?: unknown; labels?: unknown }) | null;
        if (!el) return;
        if ("locale" in p) el.locale = p.locale;
        if ("labels" in p) el.labels = p.labels;
      }, props);
    await setProps({ locale: "id" });
    await expect(page.getByRole("button", { name: "Kembali" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Unduh PDF" })).toBeVisible();
    await setProps({ labels: { "header.back": "Tutup" } });
    await expect(page.getByRole("button", { name: "Tutup" })).toBeVisible();
    await setProps({ locale: null, labels: null });
    await expect(page.getByRole("button", { name: "Back" })).toBeVisible();
    await expect(page.getByText(`Raw Template — ${TEMPLATE}`)).toBeVisible();
  });

  await test.step("Download PDF is handed to the host when the event is cancelled", async () => {
    if (!pdfEngineAvailable()) {
      expect(process.env.MAKEREPORT_REQUIRE_PDF_ENGINE, "PDF engine is required but missing").not.toBe("1");
      test.info().annotations.push({ type: "skip-step", description: "PDF engine not available; PDF step skipped" });
      return;
    }
    await openEditor();
    let downloaded = false;
    page.on("download", () => {
      downloaded = true;
    });
    await page.evaluate(() => {
      const el = document.querySelector("makereport-designer");
      el?.addEventListener("makereport:download-pdf", (event) => {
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

test("host controls: the route follows the open template, so a reload keeps it", async ({ page }) => {
  const title = page.getByText(`Raw Template — ${TEMPLATE}`);
  const row = page.getByRole("row", { name: new RegExp(TEMPLATE) });
  const assets = page.getByRole("tab", { name: "Assets" });

  await page.goto("/templates/designer");
  await row.getByTitle("Edit").click();
  await expect(page).toHaveURL(/\/templates\/designer\/[0-9a-f-]+$/);

  // A remount, caused by the route handing the ID back, would reset the tab.
  await assets.click();
  await expect(assets).toHaveAttribute("aria-selected", "true");

  await page.reload();
  await expect(title).toBeVisible();

  // The route drops its ID here. A remount would show the list, not the wizard.
  await page.getByRole("button", { name: "Add Report" }).click();
  await expect(page).toHaveURL(/\/templates\/designer$/);
  await expect(page.getByText("Create New Report")).toBeVisible();

  await page.goto("/templates/designer");
  await row.getByTitle("Edit").click();
  await page.getByRole("button", { name: "Back" }).click();
  await expect(row).toBeVisible();
  await expect(page).toHaveURL(/\/templates\/designer$/);
});

test("designer: the list actions stay on one line in a narrow window", async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 800 });
  await page.goto("/templates/designer");
  const row = page.getByRole("row", { name: new RegExp(TEMPLATE) });
  const edit = await row.getByTitle("Edit").boundingBox();
  const remove = await row.getByTitle("Delete").boundingBox();
  expect(remove!.y).toBe(edit!.y);
});
