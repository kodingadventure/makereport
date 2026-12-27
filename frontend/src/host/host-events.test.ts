import { describe, expect, it } from "vitest";
import { createHostEvents } from "./host-events";

describe("createHostEvents", () => {
  it("requestClose returns false when nobody calls preventDefault", () => {
    const el = document.createElement("div");
    expect(createHostEvents(el).requestClose()).toBe(false);
  });

  it("requestClose returns true when the host calls preventDefault", () => {
    const el = document.createElement("div");
    el.addEventListener("makereport:close", (e) => e.preventDefault());
    expect(createHostEvents(el).requestClose()).toBe(true);
  });

  it("downloadPdf returns false without a handler and true with preventDefault", () => {
    const blob = new Blob(["x"]);
    const el = document.createElement("div");
    expect(createHostEvents(el).downloadPdf(blob, "a.pdf")).toBe(false);
    el.addEventListener("makereport:download-pdf", (e) => e.preventDefault());
    expect(createHostEvents(el).downloadPdf(blob, "a.pdf")).toBe(true);
  });

  it("downloadPdf passes blob and filename in the event detail", () => {
    const blob = new Blob(["x"]);
    const el = document.createElement("div");
    let received: Event | null = null;
    el.addEventListener("makereport:download-pdf", (e) => {
      received = e;
    });
    createHostEvents(el).downloadPdf(blob, "a.pdf");
    const detail = (received as unknown as CustomEvent<{ blob: Blob; filename: string }>).detail;
    expect(detail.blob).toBe(blob);
    expect(detail.filename).toBe("a.pdf");
  });

  it("dispatches bubbling, composed, cancelable events", () => {
    const el = document.createElement("div");
    const seen: Event[] = [];
    el.addEventListener("makereport:close", (e) => seen.push(e));
    el.addEventListener("makereport:download-pdf", (e) => seen.push(e));
    const events = createHostEvents(el);
    events.requestClose();
    events.downloadPdf(new Blob(), "a.pdf");
    expect(seen).toHaveLength(2);
    for (const e of seen) {
      expect(e.bubbles).toBe(true);
      expect(e.composed).toBe(true);
      expect(e.cancelable).toBe(true);
    }
  });

  it("dirtyChange dispatches a bubbling, composed, non-cancelable event with the flag", () => {
    const el = document.createElement("div");
    let received: Event | null = null;
    el.addEventListener("makereport:dirty-change", (e) => {
      received = e;
    });
    createHostEvents(el).dirtyChange(true);
    const event = received as unknown as CustomEvent<{ dirty: boolean }>;
    expect(event.bubbles).toBe(true);
    expect(event.composed).toBe(true);
    expect(event.cancelable).toBe(false);
    expect(event.detail).toEqual({ dirty: true });
  });
});
