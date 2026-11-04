import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

async function tabTo(page: Page, selector: string): Promise<void> {
  const target = page.locator(selector);
  for (let index = 0; index < 24; index += 1) {
    await page.keyboard.press("Tab");
    if (await target.evaluate((element) => element === document.activeElement)) break;
  }
  await expect(target).toBeFocused();
}

async function capture(page: Page, testInfo: TestInfo, name: string, fullPage = true): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  const path = testInfo.outputPath(`${name}-${testInfo.project.name}.png`);
  await page.screenshot({ path, fullPage });
  await testInfo.attach(name, { path, contentType: "image/png" });
}

test("authenticated routes, keyboard filters and remembered theme", async ({ page, context, request }, testInfo) => {
  test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1", "Job data needs the real isolated API");
  await isolatedSession(page, request, "browse-" + testInfo.project.name);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toContainText("Every tech job in India");
  await capture(page, testInfo, "home", false);

  await page.goto("/jobs");
  await expect(page.locator(".cards > .card")).toHaveCount(14);
  await expect(page.locator('.nav a[href="/accounts"]')).toHaveText("Account");
  if (testInfo.project.name === "mobile-360") {
    await expect(page.locator(".filters-rail")).toBeHidden();
    await tabTo(page, "#filters-toggle");
    await page.keyboard.press("Space");
    await expect(page.locator(".filters-rail")).toBeVisible();
  }
  await capture(page, testInfo, "browse");
  await tabTo(page, "#q");
  await page.keyboard.type("paypal", { delay: 20 });
  await expect(page).toHaveURL(/q=paypal/);
  await expect(page.locator(".cards > .card")).toHaveCount(1);
  await expect(page.locator(".cards")).toContainText("PayPal");

  await page.goto("/jobs/soft-paypal");
  const apply = page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" });
  await expect(apply).toHaveAttribute("href", "https://example.com/jobs/paypal");
  await tabTo(page, '.detail a[target="_blank"]');
  await expect(apply).toBeFocused();
  await tabTo(page, 'button[name="theme"]');
  await page.keyboard.press("Enter");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await capture(page, testInfo, "detail-light");
  expect(errors).toEqual([]);
});

test("reduced motion makes the homepage static and skips the intro", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  await expect(page.locator(".intro")).toBeHidden();
  await expect(page.locator(".pair.is-static")).toHaveCount(3);
  const styles = await page.locator(".pair-card").evaluateAll((cards) => cards.map((card) => {
    const style = getComputedStyle(card);
    return { opacity: style.opacity, transform: style.transform, animation: style.animationName };
  }));
  expect(styles).toHaveLength(6);
  expect(styles.every((style) => style.opacity === "1" && style.transform === "none" && style.animation === "none")).toBe(true);
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).scrollBehavior)).toBe("auto");
  await expect(page.getByRole("button", { name: /Pause motion/ })).toHaveCount(0);
});
