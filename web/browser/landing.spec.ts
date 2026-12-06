import { expect, onlyLoopback, test } from "./ci-test.ts";
import type { Page } from "@playwright/test";

const origin = "http://127.0.0.1:4173";

async function expectStory(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { name: "Tech jobs in India." })).toBeVisible();
  await expect(page.locator(".home-hero .lede")).toContainText(/employer career sites.*jobs matched to your profile.*apply on the employer’s site/);
  const flow = page.getByRole("region", { name: "How it works" });
  await expect(flow.getByRole("heading", { level: 3 })).toHaveText(["Collect", "Merge duplicates", "Match"]);
  await expect(flow.getByRole("listitem")).toHaveCount(3);
  for (const paragraph of await flow.locator("li p").all()) await expect(paragraph).toBeVisible();
  await expect(page.locator("main")).not.toContainText(/digest|every career page|every tech job/i);
}

test("home explains the product and the entry paths in the first viewport", async ({ page }, info) => {
  if (info.project.name === "mobile-360") await page.setViewportSize({ width: 360, height: 640 });
  await page.goto("/");
  await expectStory(page);
  const coverage = page.getByRole("navigation", { name: "Primary" }).getByRole("link", { name: "Coverage" });
  const signUp = page.getByRole("main").getByRole("link", { name: "Sign up" });
  const signIn = page.getByRole("main").getByRole("link", { name: "Sign in" });
  for (const control of [coverage, signUp, signIn, page.locator(".home-hero .lede")]) {
    await expect(control).toBeInViewport({ ratio: 1 });
  }
  await page.keyboard.press("Tab");
  await expect(page.getByRole("link", { name: "Skip to content" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("main")).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(signUp).toBeFocused();
  const connected = process.env.NAUKRI247_ACCOUNT_CI === "1";
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: connected ? "Choose your username" : "Sign-in is taking a break", exact: true })).toBeVisible();
  await expect(page).toHaveURL(connected ? /\/signup\/username\?next=%2Fjobs$/ : /\/signup$/);
  await page.goto("/");
  await signIn.click();
  await expect(page.getByRole("heading", { name: connected ? "Sign in" : "Sign-in is taking a break", exact: true })).toBeVisible();
  await expect(page).toHaveURL(connected ? /\/signin\?next=%2Fjobs$/ : /\/signin$/);
  await page.goto("/");
  await coverage.click();
  await expect(page).toHaveURL(/\/coverage$/);
});

for (const theme of ["dark", "light"] as const) {
  for (const motion of ["no-preference", "reduce"] as const) {
    test(`home at ${theme} with motion ${motion}`, async ({ page, context }, info) => {
      await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
      await page.emulateMedia({ reducedMotion: motion });
      const external: string[] = [];
      page.on("request", (request) => {
        if (new URL(request.url()).origin !== origin) external.push(request.url());
      });
      await page.goto("/");
      await expectStory(page);
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await page.evaluate(() => document.fonts.ready);
      expect(await page.evaluate(() => ({
        headline: document.fonts.check('500 44px "Bricolage Grotesque"'),
        body: document.fonts.check('400 18px "DM Sans"'),
        overflow: Array.from(document.querySelectorAll<HTMLElement>("html, body, .landing, .landing-flow, .landing-step"))
          .filter((el) => el.scrollWidth > el.clientWidth).map((el) => el.className || el.tagName),
      }))).toEqual({ headline: true, body: true, overflow: [] });
      const signals = page.locator(".landing-signal");
      if (motion === "reduce" || info.project.name === "mobile-360") {
        await expect(signals.first()).toHaveCSS("animation-name", "none");
        await expect(page.locator(".landing-flow.is-animated")).toHaveCount(0);
      } else {
        await expect(signals.first()).toHaveCSS("animation-name", "landing-signal");
      }
      expect(external).toEqual([]);
      await page.screenshot({
        path: info.outputPath(`landing-${theme}-${motion === "reduce" ? "reduced" : "standard"}-${info.project.name}.png`),
        fullPage: true,
        animations: "disabled",
      });
    });
  }
}

test("home is static and keeps native navigation and theme with JavaScript disabled", async ({ browser }, info) => {
  const mobile = info.project.name === "mobile-360";
  const context = await browser.newContext({
    baseURL: origin, javaScriptEnabled: false, reducedMotion: "no-preference",
    viewport: { width: mobile ? 360 : 1280, height: 900 }, hasTouch: mobile, isMobile: mobile,
  });
  try {
    await onlyLoopback(context);
    const page = await context.newPage();
    await page.goto("/");
    await expectStory(page);
    await expect(page.locator(".landing-signal").first()).toHaveCSS("animation-name", "none");
    const light = page.getByRole("button", { name: "Light theme" });
    if (mobile) await light.tap();
    else await light.click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    const signUp = page.getByRole("main").getByRole("link", { name: "Sign up" });
    if (mobile) await signUp.tap();
    else await signUp.click();
    await expect(page).toHaveURL(/\/signup$/);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  } finally {
    await context.close();
  }
});
