import type { PlaywrightTestConfig } from "@playwright/test";
import path from "node:path";

type WebServer = Exclude<NonNullable<PlaywrightTestConfig["webServer"]>, unknown[]>;

export const apiPort = 18080; // not 8080/5174: a running dev server must not collide
export const uiPort = 15174;
const e2eDir = path.resolve(import.meta.dirname, "..");
const exampleDir = path.resolve(e2eDir, "..");
export const dataDir = path.join(e2eDir, ".data");

if (!dataDir.startsWith(e2eDir + path.sep)) throw new Error("data dir escaped example/e2e");

// Go API plus the embedded designer, served on apiPort.
export const apiServer: WebServer = {
  // Fresh database every run: wipe, migrate + seed companies/invoices, then serve.
  command: `rm -rf "${dataDir}" && ./bin/seed && ./bin/example`,
  cwd: exampleDir, // cmd/seed reads db/migrations relative to the cwd
  env: { ...(process.env as Record<string, string>), PORT: String(apiPort), EXAMPLE_DATA_DIR: dataDir },
  url: `http://127.0.0.1:${apiPort}/api/health`,
  reuseExistingServer: false, // never attach to a developer's own server
  timeout: 60_000,
};

// Built example frontend, served by vite preview on uiPort and proxied to the API.
export const uiServer: WebServer = {
  command: `npm run preview -- --host 127.0.0.1 --port ${uiPort} --strictPort`,
  cwd: path.join(exampleDir, "frontend"),
  env: { ...(process.env as Record<string, string>), API_PROXY_TARGET: `http://127.0.0.1:${apiPort}` },
  url: `http://127.0.0.1:${uiPort}/`,
  reuseExistingServer: false,
  timeout: 60_000,
};
