import { expect, type Locator, type Page } from "@playwright/test";
import type { Frame } from "./gif";

const CURSOR_ID = "demo-cursor";
const CAPTION_ID = "demo-caption";
const SETTLE_MS = 200; // lets the autocomplete popup open and the editor repaint
const MOVE_STEPS = 8;
const MAX_ARROW_PRESSES = 20;

// Drives the page like a person and keeps one screenshot per visible step.
// Frame delays are set here, so the GIF's pace does not depend on the machine.
// Screenshots have no mouse pointer, so it draws one, plus a caption.
export class DemoRecorder {
  readonly frames: Frame[] = [];
  private mouse = { x: 0, y: 0 };

  constructor(private readonly page: Page) {}

  async start(x: number, y: number) {
    this.mouse = { x, y };
    await this.page.evaluate(
      ([cursorId, captionId]) => {
        const cursor = document.createElement("div");
        cursor.id = cursorId;
        cursor.innerHTML =
          '<svg width="20" height="28" viewBox="0 0 20 28"><path d="M2 2v20l5-5 3.5 8 4-1.7L11 15.5h7z" ' +
          'fill="#111" stroke="#fff" stroke-width="1.5"/></svg>';
        cursor.style.cssText = "position:fixed;z-index:2147483647;pointer-events:none";
        const caption = document.createElement("div");
        caption.id = captionId;
        caption.style.cssText =
          "position:fixed;left:50%;bottom:18px;transform:translateX(-50%);z-index:2147483646;" +
          "pointer-events:none;white-space:nowrap;padding:10px 20px;border-radius:8px;" +
          "background:#0f172a;color:#fff;font:600 17px system-ui,sans-serif;display:none";
        document.body.append(cursor, caption);
      },
      [CURSOR_ID, CAPTION_ID],
    );
    await this.drawCursor(x, y);
  }

  async caption(text: string) {
    await this.page.evaluate(
      ([id, value]) => {
        const el = document.getElementById(id)!;
        el.textContent = value;
        el.style.display = value ? "block" : "none";
      },
      [CAPTION_ID, text],
    );
  }

  async shot(delay: number) {
    await this.page.waitForTimeout(SETTLE_MS);
    // "disabled" stops the blinking caret, so it is in every frame.
    this.frames.push({ png: await this.page.screenshot({ animations: "disabled", caret: "initial" }), delay });
  }

  async type(text: string, delay = 90) {
    for (const key of text) {
      await this.page.keyboard.type(key);
      await this.shot(delay);
    }
  }

  // Text that appears at once, without autocomplete or auto-closing.
  async insert(text: string, delay: number) {
    await this.page.keyboard.insertText(text);
    await this.shot(delay);
  }

  async press(key: string, delay: number) {
    await this.page.keyboard.press(key);
    await this.shot(delay);
  }

  // Chooses an autocomplete option: arrow down to it, then Enter.
  async pick(label: string, delay: number) {
    const selected = this.page.locator(".cm-tooltip-autocomplete [aria-selected] .cm-completionLabel");
    await this.shot(900); // time to read the list
    for (let i = 0; i < MAX_ARROW_PRESSES && (await selected.textContent()) !== label; i++) {
      await this.press("ArrowDown", 350);
    }
    await expect(selected).toHaveText(label);
    await this.shot(500);
    await this.press("Enter", delay);
  }

  async moveTo(target: Locator) {
    const box = (await target.boundingBox())!;
    const to = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
    const from = this.mouse;
    for (let step = 1; step <= MOVE_STEPS; step++) {
      const t = step / MOVE_STEPS;
      const eased = t * t * (3 - 2 * t);
      const x = from.x + (to.x - from.x) * eased;
      const y = from.y + (to.y - from.y) * eased;
      await this.page.mouse.move(x, y);
      await this.drawCursor(x, y);
      await this.shot(40);
    }
    this.mouse = to;
  }

  private async drawCursor(x: number, y: number) {
    await this.page.evaluate(
      ([id, left, top]) => {
        const el = document.getElementById(id as string)!;
        el.style.left = `${left}px`;
        el.style.top = `${top}px`;
      },
      [CURSOR_ID, x, y] as const,
    );
  }
}
