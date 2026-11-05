import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./browser",
  outputDir: "./test-results",
  workers: 1,
  retries: 0,
  timeout: 30_000,
  reporter: [["line"], ["html", { open: "never" }]],
  use: { baseURL: "http://127.0.0.1:4173", browserName: "chromium", storageState: process.env.NAUKRI247_OUTAGE_STORAGE },
  projects: [
    { name: "mobile-360", use: { viewport: { width: 360, height: 900 } } },
    { name: "desktop-1280", use: { viewport: { width: 1280, height: 900 } } },
  ],
  webServer: {
    command: process.env.NAUKRI247_WORKER_BUILD === "production" ? "npm run preview:ci" : "npm run dev:ci",
    url: "http://127.0.0.1:4173/jobs",
    reuseExistingServer: false,
    timeout: 60_000,
  },
});
