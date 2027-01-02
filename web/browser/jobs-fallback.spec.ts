import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { PROFILE, saveProfile } from "./profile-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

// WE-1 / D-068: CI revokes the API login's SELECT on jobs.published_jobs, so sign-in still works but
// the jobs read fails. The Worker then shows the runtime catalog exported from authored database fixtures, never an error page.
test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN !== "1", "Runs only while CI has the jobs read switched off");

async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  await expect(page.locator("footer .footer-note")).toContainText("naukri24x7 is not affiliated with the companies listed.");
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: false });
  await info.attach(name, { path, contentType: "image/png" });
}

const NOTICE = /^We can't reach our servers right now\. You're seeing the saved list, updated (?:\d+ (?:minutes?|hours?|days?) ago|just now)\.$/;

test("a failed jobs read after a valid session shows the saved list with updated X ago", async ({ page, context, request }, info) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "fallback-" + info.project.name);
  expect((await page.request.get("/api/auth/me")).status()).toBe(200);
  await saveProfile(page, { ...PROFILE, preferences: { ...PROFILE.preferences, roles: ["backend"] } });
  const profile = await (await page.request.get("/api/profile")).json();
  expect(profile.computed.complete).toBe(true);

  const list = await page.goto("/jobs");
  expect(list?.status()).toBe(200);
  await expect(page.locator(".notice")).toHaveText(NOTICE);
  await expect(page.locator(".lede")).toContainText("Explore the saved jobs.");
  await expect(page.locator(".cards > .card")).toHaveCount(20);
  await expect(page.locator(".cards .match-score")).toHaveCount(0);
  await expect(page.locator(".cards")).not.toContainText("Outage CI Initial Private Row");
  const cards = page.locator(".cards > .card");
  await expect(cards.nth(2).locator(".publication-date")).toHaveText("2026-11-04");
  await expect(cards.nth(3).locator(".publication-date")).toHaveText("2026-11-03");
  await page.goto("/jobs?page=2");
  await expect(cards).toHaveCount(4);
  await expect(cards.nth(2).locator(".publication-date")).toHaveText("2026-10");
  await expect(cards.nth(3).locator(".publication-date")).toHaveText("2025");
  await expect(page.locator(".cards")).not.toContainText("(approximate)");
  for (const [id, value] of [["9008", "2025"], ["9009", "2026-10"]] as const) {
    await page.goto("/jobs/" + id + "?layout=job");
    await expect(page.locator("#job-panel .publication-date")).toHaveText(value);
    await expect(page.locator("#job-panel .job-facts")).not.toContainText("(approximate)");
  }
  await page.goto("/jobs/9007?layout=job");
  await expect(page.locator("#job-panel [data-job-location]")).toHaveText("Remote, India");
  await page.goto("/jobs?q=Outage+CI+Current");
  await expect(page.locator(".cards")).toContainText("Outage CI Current Private Row");
  await expect(page.locator(".cards")).toContainText("Bengaluru Unicode Fixture");
  const normalized = await page.goto("/jobs/9023?layout=job");
  expect(normalized?.status()).toBe(200);
  await expect(page.getByRole("heading", { name: "Untitled role" })).toBeVisible();
  await expect(page.locator("#job-panel .company")).toHaveText("Company not stated");
  for (const theme of ["light", "dark"]) {
    await context.addCookies([{ name: "naukri247_theme", value: theme, url: "http://127.0.0.1:4173/" }]);
    for (const surface of ["page", "panel"]) {
      await page.goto("/jobs/9023" + (surface === "page" ? "?layout=job" : "?from=%2Fjobs%3Fpage%3D2"));
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await expect(page.locator("[data-job-page]")).toHaveCount(surface === "page" ? 1 : 0);
      const place = page.locator("#job-panel .meta[data-job-location]");
      await expect(place).toHaveText("Location not stated");
      await expect(place).toBeInViewport();
      await capture(page, info, "no-place-" + surface + "-" + theme);
    }
  }
  await page.goto("/jobs");
  await expect(page.locator(".chip.type")).toHaveCount(0);
  await capture(page, info, "fallback-01-list");

  await page.goto("/jobs?type=internship&q=engineer");
  await expect(page.getByText("The saved list doesn't have job types, so that filter is paused until live jobs are back.")).toBeVisible();
  await expect(page.locator(".notice")).toHaveText(NOTICE);
  await expect(page.locator(".cards > .card").first()).toBeVisible();
  await capture(page, info, "fallback-02-type-paused");

  await page.goto("/jobs?q=paypal");
  await page.getByRole("link", { name: /Sr Software Engineer/ }).click();
  await expect(page).toHaveURL(/\/jobs\/9001\?from=/);
  await expect(page.locator(".jobs-intro > .notice")).toHaveText(NOTICE);
  await expect(page.locator("#job-panel .notice")).toHaveText(NOTICE);
  if (info.project.name === "mobile-360") await expect(page.getByRole("separator", { name: "Resize job detail" })).toHaveCount(0);
  else await expect(page.getByRole("separator", { name: "Resize job detail" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Sr Software Engineer");
  await expect(page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" })).toHaveAttribute("href", "https://example.com/jobs/paypal");
  await capture(page, info, "fallback-03-job");

  const missing = await page.goto("/jobs/99999");
  expect(missing?.status()).toBe(503);
  await expect(page.getByRole("heading", { name: "Job unavailable right now" })).toBeVisible();
  await expect(page.getByText("We can't reach our servers right now, and this job isn't in the saved list. Try again in a moment.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Browse jobs" })).toBeVisible();
  await capture(page, info, "fallback-04-not-saved");
  await expect(page.getByText("This page didn't load")).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("a signed-out shared link does not fall back to the saved job when the preview read fails", async ({ page }, info) => {
  const response = await page.goto("/jobs/9001");
  expect(response?.status()).toBe(503);
  const html = await page.content();
  for (const forbidden of ["Sr Software Engineer", "PayPal", "Bengaluru", "example.com/jobs/paypal", "Apply on the company", "About the job", "Platform Engineer", "saved list"]) {
    expect(html.includes(forbidden), forbidden).toBe(false);
  }
  await expect(page.getByRole("heading", { name: "Job unavailable right now" })).toBeVisible();
  await expect(page.getByText("We can't reach our servers right now. Try again in a moment.")).toBeVisible();
  await expect(page.locator(".shared-preview, .detail, .cards .card")).toHaveCount(0);
  await expect(page.locator("footer .footer-note")).toContainText("naukri24x7 is not affiliated with the companies listed.");
  for (const path of ["/", "/coverage", "/api/jobs/outage/catalog", "/data/preview-snapshot.json"]) {
    const surface = await page.request.get(path);
    expect(await surface.text()).not.toContain("Outage CI Current Private Row");
    if (path.startsWith("/api/")) expect(surface.status()).toBe(404);
  }
  const list = await page.request.get("/jobs?q=paypal", { maxRedirects: 0 });
  expect(list.status()).toBe(303);
  expect(list.headers().location).toContain("/signin?");
  await capture(page, info, "fallback-05-signed-out");
});

test("Hide and Not interested persist in saved Browse and its side list while jobs are down", async ({ page, request }, info) => {
  await isolatedSession(page, request, "saved-actions-" + info.project.name);
  for (const [id, name, visibility] of [
    ["9001", "Hide", "hidden"], ["9002", "Not interested", "not_interested"],
  ] as const) {
    await page.goto("/jobs/" + id);
    const button = page.locator("#job-panel").getByRole("button", { name, exact: true });
    await expect(button).toHaveAttribute("aria-pressed", "false");
    const mutation = page.waitForResponse(response => response.url().endsWith("/api/tracker/jobs/" + id) &&
      response.request().method() === "PUT");
    await button.click();
    const saved = await mutation;
    expect(saved.status()).toBe(200);
    expect((await saved.json()).visibility).toBe(visibility);
  }
  const preferences = await page.request.get("/api/tracker/suppressed");
  expect(preferences.status()).toBe(200);
  expect((await preferences.json()).sort()).toEqual(["9001", "9002"]);
  for (const path of ["/jobs", "/jobs/9003"]) {
    await page.goto(path);
    const cards = page.locator(".cards");
    await expect(cards.getByText("Junior Tester", { exact: true })).toHaveCount(1);
    await expect(cards.locator('a[href^="/jobs/9001?"], a[href^="/jobs/9002?"]')).toHaveCount(0);
  }
});
