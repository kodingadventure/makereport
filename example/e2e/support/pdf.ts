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
  // The engine kind is unknown here: it is either the weasyprint command or a Python interpreter.
  const engine = process.env.GOWEASY_PDF_ENGINE ?? "python3";
  const attempts = [["--version"], ["-m", "weasyprint", "--version"]];
  return attempts.some((args) => {
    try {
      const out = execFileSync(engine, args, { encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] });
      return out.includes("WeasyPrint version");
    } catch {
      return false;
    }
  });
}
