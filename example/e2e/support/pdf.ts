import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { expect, type Download } from "@playwright/test";

// About half the smallest PDF observed (4825 bytes); a JSON error body saved as `.pdf` is far smaller.
const MIN_PDF_BYTES = 2400;

// A real PDF is proven by header, size and trailer, not by the download event
// alone: the server answering a JSON error also triggers a `.pdf` download.
export async function expectPdfDownload(download: Download, filename: string): Promise<number> {
  expect(download.suggestedFilename()).toBe(filename);
  const path = await download.path();
  const buf = readFileSync(path);
  expect(buf.subarray(0, 5).toString("latin1")).toBe("%PDF-");
  expect(buf.length).toBeGreaterThan(MIN_PDF_BYTES);
  expect(buf.subarray(Math.max(0, buf.length - 1024)).toString("latin1")).toContain("%%EOF");
  return buf.length;
}

export function weasyprintAvailable(): boolean {
  try {
    execFileSync(process.env.PYTHON_PATH ?? "python3", ["-m", "weasyprint", "--version"], { stdio: "ignore" });
    return true;
  } catch {
    return false;
  }
}
