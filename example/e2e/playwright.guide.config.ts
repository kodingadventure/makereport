import { defineConfig, devices } from "@playwright/test";
import { apiPort, apiServer } from "./support/servers";

// Takes the user-guide screenshots from the plain designer served by the Go API.
export default defineConfig({
  testDir: "./guide",
  fullyParallel: false,
  workers: 1, // one server, one database
  retries: 0,
  timeout: 60_000, // the first WeasyPrint render is slow
  expect: { timeout: 10_000 },
  reporter: [["list"]],
  use: {
    baseURL: `http://127.0.0.1:${apiPort}`,
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 2,
    colorScheme: "light",
    locale: "en-US",
  },
  projects: [
    {
      name: "chromium",
      use: {
        ...devices["Desktop Chrome"],
        viewport: { width: 1280, height: 800 },
        deviceScaleFactor: 2,
      },
    },
  ],
  webServer: [apiServer],
});
