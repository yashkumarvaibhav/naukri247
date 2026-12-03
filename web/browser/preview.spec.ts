import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

async function tabTo(page: Page, selector: string): Promise<void> {
  const target = page.locator(selector);
  for (let index = 0; index < 80; index += 1) {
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
  await expect(page).toHaveURL(/\/jobs$/);
  await capture(page, testInfo, "home", false);

  await page.goto("/jobs");
  await expect(page.locator(".cards > .card")).toHaveCount(20);
  await expect(page.locator(".account-menu summary")).toHaveText("Account");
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

  await page.goto("/jobs/9001");
  const apply = page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" });
  await expect(apply).toHaveAttribute("href", "https://example.com/jobs/paypal");
  await tabTo(page, '#job-panel a[aria-label="Apply on the company site (opens in a new tab)"]');
  await expect(apply).toBeFocused();
  if (testInfo.project.name === "mobile-360") {
    await page.keyboard.press("Escape");
    await expect(page.locator("#job-panel")).toHaveCount(0);
  }
  await tabTo(page, 'button[name="theme"]');
  await page.keyboard.press("Enter");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await capture(page, testInfo, "detail-light");
  expect(errors).toEqual([]);
});

test("the theme form still switches theme when script is off", async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false, baseURL: "http://127.0.0.1:4173" });
  const page = await context.newPage();
  await page.goto("/signin");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.getByRole("button", { name: "Light theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(page).toHaveURL(/\/signin$/);
  await context.close();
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

test("D-051 header fits and uses the theme text and orange accent", async ({ page }, info) => {
  await page.goto("/privacy");
  for (const theme of ["dark", "light"]) {
    if (await page.locator("html").getAttribute("data-theme") !== theme)
      await page.getByRole("button", { name: /theme/i }).click();
    await expect(page).toHaveTitle("Privacy notice — naukri24x7");
    await expect(page.locator(".wordmark")).toHaveText("naukri24x7");
    await expect(page.locator(".wordmark span")).toHaveText("24x7");
    expect(await page.locator(".wordmark").evaluate((element) => {
      const root = getComputedStyle(document.documentElement);
      const probe = document.createElement("span");
      element.appendChild(probe);
      probe.style.color = root.getPropertyValue("--text");
      const text = getComputedStyle(probe).color;
      probe.style.color = root.getPropertyValue("--accent");
      const accent = getComputedStyle(probe).color;
      probe.remove();
      const rect = element.getBoundingClientRect();
      return getComputedStyle(element).color === text
        && getComputedStyle(element.querySelector("span")!).color === accent
        && rect.left >= 0 && rect.right <= innerWidth;
    })).toBe(true);
    await capture(page, info, "header-privacy-" + theme);
  }
});
