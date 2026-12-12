import { execFileSync } from "node:child_process";
import { expect, test } from "./ci-test.ts";

// D-069: the landing-page totals come from GET /api/stats (live), never from hand-written numbers.
// Live mode: the isolated API with the 24 seeded visible jobs (api JobSeed.java) and no qualifying
// catalog pass, so no age is shown. Jobs-down mode: the stats read
// fails too, so the page shows the packaged snapshot's numbers, dated. No API at all: the same snapshot numbers.
const live = process.env.NAUKRI247_ACCOUNT_CI === "1" && process.env.NAUKRI247_JOBS_DOWN !== "1";

test("home shows live totals and the latest catalog activity", async ({ page, context }) => {
  test.skip(!live, "Needs the isolated API with seeded jobs");
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  const stats = page.locator(".stats");
  const status = page.locator("[data-catalog-status]");
  await expect(stats).toContainText("24 open tech jobs");
  await expect(stats.locator("div").nth(1)).toContainText(/^\d+ companies hiring$/);
  await expect(status).toContainText(/Last catalog activity/);
  await expect(status).not.toContainText("Live · scanning employers");
  await expect(status).not.toContainText("Updated ");
  await expect(status).not.toContainText("snapshot");
  await expect(page.locator("main")).not.toContainText("Sr Software Engineer");
  await expect(page.locator("main")).not.toContainText("PayPal");
  // The browser can't read the stats route: the Worker calls it internally.
  expect((await page.request.get("/api/stats")).status()).toBe(404);
});

test("an open homepage follows a lease and clears it without another fetch", async ({ page, context }) => {
  test.skip(!live, "Needs the isolated API with seeded jobs");
  await page.clock.install({ time: new Date("2026-12-07T08:00:00Z") });
  let hits = 0;
  await page.route("**/home/catalog", async (route) => {
    hits += 1;
    expect(route.request().headers().cookie ?? "").toBe("");
    const body = hits === 1
      ? { jobs: 25, companies: 6, internships: 1, fullTime: 24, activityAt: "2026-12-07T07:00:00Z", liveUntil: "2026-12-07T08:10:00Z", updatedAt: null, telemetry: "current", cached: false }
      : { jobs: 24, companies: 6, internships: 1, fullTime: 23, activityAt: "2026-12-07T08:01:00Z", liveUntil: null, updatedAt: null, telemetry: "current", cached: false };
    await route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
  });
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  const stats = page.locator(".stats");
  const status = page.locator("[data-catalog-status]");
  await expect(status).toContainText(/Last catalog activity/);
  await page.clock.fastForward(30_000);
  await expect(status).toContainText("Live · scanning employers");
  await expect(stats).toContainText("25 open tech jobs");
  expect(hits).toBe(1);
  await page.clock.fastForward(30_000);
  await expect(status).toContainText("Last catalog activity just now");
  await expect(status).not.toContainText("Live · scanning employers");
  expect(hits).toBe(2);
});

test("a lease timestamp ends the badge while the catalog response is still fresh", async ({ page, context }) => {
  test.skip(!live, "Needs the isolated API with seeded jobs");
  await page.clock.install({ time: new Date("2026-12-07T08:00:00Z") });
  let hits = 0;
  await page.route("**/home/catalog", async (route) => {
    hits += 1;
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        jobs: 24, companies: 6, internships: 1, fullTime: 23,
        activityAt: "2026-12-07T07:50:00Z", liveUntil: "2026-12-07T08:00:40Z",
        updatedAt: null, telemetry: "current", cached: false,
      }),
    });
  });
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  await page.clock.fastForward(30_000);
  await expect(page.locator("[data-catalog-status]")).toContainText("Live · scanning employers");
  expect(hits).toBe(1);
  await page.clock.fastForward(15_000);
  await expect(page.locator("[data-catalog-status]")).toContainText("Last catalog activity 10 minutes ago");
  await expect(page.locator("[data-catalog-status]")).not.toContainText("Live · scanning employers");
  expect(hits).toBe(1);
});

test("a hidden homepage does not poll, and a legacy payload does not say Live", async ({ page, context }) => {
  test.skip(!live, "Needs the isolated API with seeded jobs");
  await page.clock.install({ time: new Date("2026-12-07T08:00:00Z") });
  let hits = 0;
  let legacy = false;
  await page.route("**/home/catalog", async (route) => {
    hits += 1;
    const body = legacy
      ? { jobs: 24, companies: 6, internships: 1, fullTime: 23, updatedAt: "2026-12-07T06:00:00Z" }
      : { jobs: 24, companies: 6, internships: 1, fullTime: 23, activityAt: "2026-12-07T07:00:00Z", liveUntil: null, updatedAt: null, telemetry: "current", cached: false };
    await route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
  });
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  await page.evaluate(() => {
    let state = "hidden";
    Object.defineProperty(document, "visibilityState", { configurable: true, get: () => state });
    (window as unknown as { __setVis: (next: string) => void }).__setVis = (next: string) => {
      state = next;
      document.dispatchEvent(new Event("visibilitychange"));
    };
  });
  await page.clock.fastForward(90_000);
  expect(hits).toBe(0);
  await page.evaluate(() => (window as unknown as { __setVis: (next: string) => void }).__setVis("visible"));
  await expect.poll(() => hits).toBe(1);
  legacy = true;
  await page.clock.fastForward(30_000);
  await expect(page.locator("[data-catalog-status]")).toContainText("Updated 2 hours ago");
  await expect(page.locator("[data-catalog-status]")).not.toContainText("Live · scanning employers");
});

test("a failed catalog refresh leaves the open homepage calm", async ({ page, context }) => {
  test.skip(!live, "Needs the isolated API with seeded jobs");
  await page.clock.install({ time: new Date("2026-12-07T08:00:00Z") });
  await page.route("**/home/catalog", (route) => route.abort());
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  await page.clock.fastForward(30_000);
  await expect(page.locator("h1")).toContainText("Tech jobs, straight");
  await expect(page.locator(".stats")).toContainText("open tech jobs");
  await expect(page.locator("body")).not.toContainText("This page didn't load");
});

test("home totals fall back to the dated packaged snapshot when stats are unavailable", async ({ page, context }) => {
  test.skip(live, "Only without a working stats API");
  await page.clock.install({ time: new Date("2026-12-07T08:00:00Z") });
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  const stats = page.locator(".stats");
  const status = page.locator("[data-catalog-status]");
  await expect(stats).toContainText(/\d[\d,]* jobs in the saved list from \d{4}-\d{2}-\d{2}/);
  await expect(stats).not.toContainText("snapshot");
  await expect(page.locator("[data-catalog-refresh]")).toHaveCount(1);
  await expect(status).not.toContainText("Live · scanning employers");
  await expect(page.locator("main")).not.toContainText("Failed");
  await page.route("**/home/catalog", (route) => route.fulfill({
    status: 200,
    contentType: "application/json",
    body: JSON.stringify({
      jobs: 40, companies: 9, internships: 1, fullTime: 39,
      activityAt: "2026-12-07T07:00:00Z", liveUntil: "2026-12-07T08:10:00Z",
      updatedAt: null, telemetry: "current", cached: false,
    }),
  }));
  await page.clock.fastForward(30_000);
  await expect(status).toContainText("Live · scanning employers");
  await expect(stats).toContainText("40 open tech jobs");
  await expect(stats).not.toContainText("saved list");
});

const storedLease = "44444444-4444-4444-8444-444444444444";

function crawlerSql(sql: string) {
  const url = process.env.CI_BROWSER_CRAWLER_URL;
  if (!url) throw new Error("CI_BROWSER_CRAWLER_URL is not set");
  execFileSync("psql", [url, "-X", "-q", "-v", "ON_ERROR_STOP=1", "-c", sql], { stdio: "pipe" });
}

test("a cold homepage recovers through the worker when a stored lease is live", async ({ page, context }) => {
  test.skip(process.env.NAUKRI247_COLD_CATALOG !== "1", "Runs in a fresh Worker with the browser database");
  test.setTimeout(90_000);
  let revoked = false;
  try {
    crawlerSql("REVOKE SELECT ON jobs.published_jobs, jobs.catalog_status, jobs.catalog_activity FROM naukri247_api");
    revoked = true;
    await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
    await page.goto("/");
    const stats = page.locator(".stats");
    const status = page.locator("[data-catalog-status]");
    await expect(stats).toContainText(/jobs in the saved list from \d{4}-\d{2}-\d{2}/);
    await expect(status).not.toContainText("Live · scanning employers");
    crawlerSql("GRANT SELECT ON jobs.published_jobs, jobs.catalog_status, jobs.catalog_activity TO naukri247_api");
    revoked = false;
    crawlerSql(`INSERT INTO jobs.catalog_leases (run_id, expires_at) VALUES ('${storedLease}', clock_timestamp() + interval '50 seconds')`);
    await expect(status).toContainText("Live · scanning employers", { timeout: 45_000 });
    await expect(stats).toContainText("open tech jobs");
    await expect(stats).not.toContainText("saved list");
    await expect(status).not.toContainText("Live · scanning employers", { timeout: 30_000 });
    await expect(status).toContainText(/Last catalog activity/);
  } finally {
    if (revoked) crawlerSql("GRANT SELECT ON jobs.published_jobs, jobs.catalog_status, jobs.catalog_activity TO naukri247_api");
    if (process.env.CI_BROWSER_CRAWLER_URL) crawlerSql(`DELETE FROM jobs.catalog_leases WHERE run_id = '${storedLease}'`);
  }
});
