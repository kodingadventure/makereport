import { defineConfig, devices } from "@playwright/test";
import { apiServer, uiPort, uiServer } from "./support/servers";

// Inside moon's CI step `CI` is unset (env -u CI), so detect GitHub directly.
const inCI = Boolean(process.env.GITHUB_ACTIONS);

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
  webServer: [apiServer, uiServer],
});
