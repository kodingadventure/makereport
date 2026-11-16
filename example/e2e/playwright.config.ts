import { defineConfig, devices } from "@playwright/test";
import path from "node:path";

const apiPort = 18080; // not 8080/5174: a running dev server must not collide
const uiPort = 15174;
const e2eDir = import.meta.dirname;
const exampleDir = path.resolve(e2eDir, "..");
const dataDir = path.join(e2eDir, ".data");
// Inside moon's CI step `CI` is unset (env -u CI), so detect GitHub directly.
const inCI = Boolean(process.env.GITHUB_ACTIONS);

if (!dataDir.startsWith(e2eDir + path.sep)) throw new Error("data dir escaped example/e2e");

export default defineConfig({
  testDir: "./tests",
  fullyParallel: false,
  workers: 1, // specs share one server and one database
  forbidOnly: inCI,
  retries: inCI ? 1 : 0,
  timeout: 60_000, // the first WeasyPrint render is slow
  expect: { timeout: 10_000 },
  reporter: inCI ? [["list"], ["html", { open: "never" }]] : [["list"]],
  use: { baseURL: `http://127.0.0.1:${uiPort}`, trace: "retain-on-failure" },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: [
    {
      // Fresh database every run: wipe, migrate + seed companies/invoices, then serve.
      command: `rm -rf "${dataDir}" && ./bin/seed && ./bin/example`,
      cwd: exampleDir, // cmd/seed reads db/migrations relative to the cwd
      env: { ...(process.env as Record<string, string>), PORT: String(apiPort), EXAMPLE_DATA_DIR: dataDir },
      url: `http://127.0.0.1:${apiPort}/api/health`,
      reuseExistingServer: false, // never attach to a developer's own server
      timeout: 60_000,
    },
    {
      command: `npm run preview -- --host 127.0.0.1 --port ${uiPort} --strictPort`,
      cwd: path.join(exampleDir, "frontend"),
      env: { ...(process.env as Record<string, string>), API_PROXY_TARGET: `http://127.0.0.1:${apiPort}` },
      url: `http://127.0.0.1:${uiPort}/`,
      reuseExistingServer: false,
      timeout: 60_000,
    },
  ],
});
