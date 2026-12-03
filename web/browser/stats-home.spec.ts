import { expect, test } from "./ci-test.ts";

// D-069: the landing-page totals come from GET /api/stats (live), never from hand-written numbers.
// Live mode: the isolated API with the 24 seeded visible jobs (api JobSeed.java) and no qualifying
// catalog pass, so no age is shown. Jobs-down mode: the stats read
// fails too, so the page shows the packaged snapshot's numbers, dated. No API at all: the same snapshot numbers.
const live = process.env.NAUKRI247_ACCOUNT_CI === "1" && process.env.NAUKRI247_JOBS_DOWN !== "1";

test("home shows live totals and omits the age until a crawl qualifies", async ({ page, context }) => {
  test.skip(!live, "Needs the isolated API with seeded jobs");
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  const stats = page.locator(".stats");
  await expect(stats).toContainText("24 open jobs");
  await expect(stats.locator("div").nth(1)).toContainText(/^\d+ companies$/);
  await expect(stats.locator("[data-stats-updated]")).toHaveCount(0);
  await expect(stats).not.toContainText(/Updated|just now/);
  await expect(stats).not.toContainText("snapshot");
  await expect(page.locator("main")).not.toContainText("Sr Software Engineer");
  await expect(page.locator("main")).not.toContainText("PayPal");
  // The browser can't read the stats route: the Worker calls it internally.
  expect((await page.request.get("/api/stats")).status()).toBe(404);
});

test("home totals fall back to the dated packaged snapshot when stats are unavailable", async ({ page, context }) => {
  test.skip(live, "Only without a working stats API");
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  const stats = page.locator(".stats");
  await expect(stats).toContainText(/\d[\d,]* jobs in the saved list from \d{4}-\d{2}-\d{2}/);
  await expect(stats).not.toContainText("snapshot");
  await expect(page.locator("main")).not.toContainText("Failed");
});
