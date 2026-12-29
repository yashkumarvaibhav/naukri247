import type { Page, TestInfo } from "@playwright/test";
import { confirmationFixture } from "./confirmation-fixture.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, test } from "./ci-test.ts";

const ORIGIN = "http://127.0.0.1:4173";
const themes = ["dark", "light"] as const;

async function fits(page: Page): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(page.viewportSize()!.width);
}

async function capture(page: Page, info: TestInfo, name: string, fullPage = false): Promise<void> {
  const path = info.outputPath(`last-checked-${name}-${page.viewportSize()!.width}.png`);
  await fits(page);
  await page.screenshot({ path, fullPage, animations: "disabled" });
  await info.attach(name, { path, contentType: "image/png" });
}

test("crawler policy is public, linked, and readable in both themes", async ({ page }, info) => {
  const width = info.project.name === "mobile-360" ? 360 : 1440;
  await page.setViewportSize({ width, height: 900 });
  await page.context().addCookies([{ name: "naukri247_intro", value: "1", url: ORIGIN }]);
  await page.goto("/");
  await page.locator("footer").getByRole("link", { name: "Crawler policy" }).click();
  await expect(page).toHaveURL("/bot");
  await expect(page.getByRole("heading", { level: 1, name: "Crawler policy" })).toBeVisible();
  await expect(page.locator("main")).toContainText("naukri247-bot/<version> (+https://naukri247.tech/bot)");
  await expect(page.locator("main")).toContainText("public job listings on company career sites and their hiring systems");
  await expect(page.locator("pre")).toHaveText("User-agent: naukri247-bot\nDisallow: /", { useInnerText: true });
  await expect(page.locator("main")).toContainText("at most one request per second per host");
  await expect(page.locator("main")).toContainText("05:30, 13:30 and 21:30 IST");
  await expect(page.locator("main")).toContainText("If a site answers one of our requests with a bot challenge, we send it no more requests for the rest of that crawl.");
  await expect(page.locator("main")).toContainText("We do not solve challenges, imitate a web browser or switch IP addresses.");
  await expect(page.getByRole("heading", { level: 2, name: "How requests are sent" })).toBeVisible();
  await expect(page.locator("main")).toContainText("Some sites, including Workday career sites, are read with the standard curl program instead. Every request carries the same naukri247-bot user agent");
  await expect(page.locator("main")).toContainText("When Web Bot Auth is enabled, we sign every crawler request");
  await expect(page.locator("main")).toContainText('"https://naukri247.tech"');
  await expect(page.getByRole("link", { name: "https://naukri247.tech/.well-known/http-message-signatures-directory" })).toHaveAttribute(
    "href", "https://naukri247.tech/.well-known/http-message-signatures-directory",
  );
  await expect(page.locator("main")).not.toContainText("when it challenges the crawler");
  await expect(page.locator("main")).not.toContainText(/site terms/i);
  await expect(page.locator("main").getByRole("link", { name: "privacy@naukri247.tech" })).toHaveAttribute("href", "mailto:privacy@naukri247.tech");
  for (const theme of themes) {
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    await capture(page, info, `bot-${theme}`, true);
    if (width === 1440) {
      await page.setViewportSize({ width: 1920, height: 900 });
      await fits(page);
      await page.setViewportSize({ width, height: 900 });
    }
    if (theme === "dark") await page.getByRole("button", { name: "Light theme" }).click();
  }
});

test("confirmed jobs at two and four IST days display correctly; eight days is hidden", async ({ page, request }, info) => {
  test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Needs the connected jobs API");
  const width = info.project.name === "mobile-360" ? 360 : 1440;
  await page.setViewportSize({ width, height: 900 });
  const { ages } = confirmationFixture();
  // The Worker renders these documents outside page.clock. Sample each response
  // separately, before screenshots or hydration can cross another calendar day.
  async function readCisco(path: string) {
    const response = await page.goto(path, { waitUntil: "commit" });
    const committed = Date.now();
    const sent = response?.headers().date;
    const read = sent ? Date.parse(sent) : committed;
    expect(response?.status()).toBe(200);
    const [, age] = ages(read);
    return `Last checked ${age} days ago`;
  }
  const gone = "This job isn't open any more, or the link is out of date.";
  const unsigned = await page.goto("/jobs/9027");
  expect(unsigned?.status()).toBe(404);
  await expect(page.getByText(gone, { exact: true })).toBeVisible();
  await expect(page.locator("main")).not.toContainText("Unchecked Fixture");
  const preview = await page.goto("/jobs/9002");
  expect(preview?.status()).toBe(200);
  await expect(page.locator("main")).toContainText("Platform Engineer");
  await expect(page.getByText(/Last checked/)).toHaveCount(0);

  await isolatedSession(page, request, `last-checked-${width}`);
  await page.goto("/jobs?q=PayPal");
  const fresh = page.locator(".cards .card").filter({ hasText: "Sr Software Engineer" });
  await expect(fresh).toBeVisible();
  await expect(fresh.getByText(/Last checked/)).toHaveCount(0);
  await page.goto("/jobs/9001?layout=job");
  await expect(page.getByRole("heading", { name: "Sr Software Engineer", exact: true })).toBeVisible();
  await expect(page.getByText(/Last checked/)).toHaveCount(0);

  await page.goto("/jobs?q=Unchecked+Fixture");
  await expect(page.getByText("No jobs match all of these filters right now.", { exact: false })).toBeVisible();
  await expect(page.locator(".cards .card")).toHaveCount(0);
  const hidden = await page.goto("/jobs/9027?layout=job");
  expect(hidden?.status()).toBe(404);
  await expect(page.getByText(gone, { exact: true })).toBeVisible();

  for (const theme of themes) {
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
    const cardLabel = await readCisco("/jobs?q=Cisco");
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    if (width === 360 && await page.locator("#filters-toggle").isChecked()) {
      await page.locator(".filters-toggle-label").click();
    }
    const note = page.locator(".cards .card").filter({ hasText: "Platform Engineer" }).locator(".meta.last-checked");
    await expect(note).toHaveText(cardLabel);
    await expect(note).toBeInViewport();
    await capture(page, info, `card-${theme}`);
    const detailLabel = await readCisco("/jobs/9002?layout=job");
    await expect(page.getByRole("heading", { name: "Platform Engineer", exact: true })).toBeVisible();
    await expect(page.locator(".job-panel-head .meta.last-checked")).toHaveText(detailLabel);
    await expect(page.locator(".job-panel-head .meta.last-checked")).toBeInViewport();
    await capture(page, info, `detail-${theme}`);
  }
});
