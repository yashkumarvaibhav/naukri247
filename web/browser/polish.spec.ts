import { expect, onlyLoopback, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { PROFILE, saveProfile } from "./profile-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Polish evidence uses the connected fixtures");

const ORIGIN = "http://127.0.0.1:4173";

async function capture(page: Page, info: TestInfo, label: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  const overflow = await page.evaluate(() => Array.from(document.querySelectorAll<HTMLElement>(
    "html, body, .browse, .results, .filters-rail, .filters fieldset, .job-panel, .job-panel-scroll, .profile-panel, .profile-app, .hero-c, .proof, .show-c, .how, .feat, .peach, .roles, .faq, .end",
  )).filter((el) => el.clientWidth > 0 && el.scrollWidth > el.clientWidth).map((el) => el.className || el.tagName));
  expect(overflow, label).toEqual([]);
  const path = info.outputPath(`polish-${label}-${page.viewportSize()!.width}.png`);
  await page.screenshot({ path, animations: "disabled" });
  await info.attach(label, { path, contentType: "image/png" });
}

async function checkFilters(page: Page): Promise<void> {
  const rail = page.locator(".filters-rail");
  expect((await rail.boundingBox())!.width).toBe(216);
  for (const label of ["Software & IT", "Electronics (ECE)"]) {
    const radio = rail.getByRole("radio", { name: label, exact: true });
    await expect(radio).toBeVisible();
    expect(await radio.evaluate((el) => {
      const text = document.createRange();
      text.selectNode(el.parentElement!.lastChild!);
      return text.getClientRects().length;
    }), label).toBe(1);
  }
}

test("Jobs with a panel, saved Profile and home fit in both themes", async ({ page, request }, info) => {
  info.setTimeout(120_000);
  const home = await page.context().browser()!.newContext({ baseURL: ORIGIN, viewport: page.viewportSize()! });
  try {
    await onlyLoopback(home);
    const landing = await home.newPage();
    await home.addCookies([{ name: "naukri247_intro", value: "1", url: ORIGIN }]);
    await isolatedSession(page, request, "polish-" + info.project.name);
    await saveProfile(page, PROFILE);

    for (const width of info.project.name === "mobile-360" ? [360] : [1280, 1440, 1920]) {
      await page.setViewportSize({ width, height: 900 });
      await landing.setViewportSize({ width, height: 900 });
      for (const theme of ["dark", "light"]) {
        const cookie = { name: "naukri247_theme", value: theme, url: ORIGIN };
        await page.context().addCookies([cookie]);
        await home.addCookies([cookie]);

        await page.goto("/jobs");
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        if (width >= 1280) await checkFilters(page);
        await page.locator('.cards > a[href^="/jobs/9001?"]').click();
        await expect(page.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
        await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
        if (width >= 1280) await checkFilters(page);
        await expect(page.locator(".job-facts")).toContainText("From the description");
        const pay = page.locator(".job-facts .fact-pay-range dd");
        await expect(pay).toHaveText("₹24,00,000–₹36,00,000 a year, CTC");
        await page.evaluate(() => document.fonts.ready);
        const lines = await pay.evaluate((el) => el.getBoundingClientRect().height / parseFloat(getComputedStyle(el).lineHeight));
        expect(lines, `Pay at ${width}px in ${theme}`).toBeCloseTo(2, 1);
        await expect(page.locator(".cards .card .meta").first()).toHaveCSS("font-family", /^"DM Sans"/);
        await expect(page.locator("[data-native-share] > span")).toHaveCSS("font-family", /^"DM Sans"/);
        await page.mouse.move(0, 0);
        await capture(page, info, "jobs-panel-" + theme);

        await page.goto("/profile");
        await expect(page.locator("#profile-identity-name")).toHaveText(PROFILE.basics.name);
        await expect(page.locator("#profile-save-state")).toHaveText("Saved ✓");
        await expect(page.locator(".profile-identity .kicker")).toHaveCount(0);
        await capture(page, info, "profile-" + theme);

        if (width === 1440) {
          await page.goto("/jobs");
          await page.locator("#open-profile").click();
          const profile = page.locator("#profile-panel");
          await expect(profile.locator("#profile-saved-state")).toHaveText("Saved ✓");
          for (const label of ["Location", "Email", "College"]) {
            const fact = profile.locator(".profile-intro-grid dt").filter({ hasText: new RegExp(`^${label}$`) });
            await expect(fact).toHaveCSS("text-transform", "none");
          }
          await page.mouse.move(0, 0);
          await capture(page, info, "profile-panel-" + theme);
        }

        await landing.goto("/");
        await expect(landing.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(landing.locator("main .kicker")).toHaveCount(0);
        const hero = landing.locator("#hero h1");
        expect(await hero.evaluate((el) => parseFloat(getComputedStyle(el).fontSize))).toBeLessThanOrEqual(72);
        await expect(landing.locator("#hero .lede")).toHaveCSS("font-size", width < 600 ? "17px" : "18px");
        await expect(landing.locator("#features .bx p").first()).toHaveCSS("font-size", "17px");
        await expect(landing.locator("#how-title")).toBeVisible();
        for (const selector of ["#hero", "#product"]) {
          const section = landing.locator(selector);
          await expect(section).toHaveCSS("overflow-x", /hidden|clip/);
          expect(await section.evaluate(el => {
            const box = el.getBoundingClientRect();
            return box.left >= 0 && box.right <= innerWidth;
          })).toBe(true);
        }
        await capture(landing, info, "home-" + theme);
      }
    }
  } finally {
    await home.close();
  }
});

test("hover and press leave Jobs geometry in place and respect reduced motion", async ({ page, request }, info) => {
  test.skip(info.project.name !== "desktop-1280", "One desktop interaction capture");
  await page.setViewportSize({ width: 1440, height: 900 });
  await isolatedSession(page, request, "polish-interaction");
  await page.goto("/jobs");
  await page.evaluate(() => document.fonts.ready);
  const card = page.locator(".cards > a.card").first();
  const geometry = () => card.evaluate((el: HTMLElement) => [el.offsetLeft, el.offsetTop, el.offsetWidth, el.offsetHeight]);
  const before = await geometry();
  const style = await card.evaluate((el) => {
    const computed = getComputedStyle(el);
    return { supported: CSS.supports("corner-shape: squircle"), corner: computed.getPropertyValue("corner-shape"), radius: computed.borderRadius };
  });
  expect(style.radius).toBe(style.supported ? "24px" : "14px");
  if (style.supported) expect(["squircle", "superellipse(2)"]).toContain(style.corner);

  await page.keyboard.press("Tab");
  await card.focus();
  await expect(card).toHaveCSS("outline-width", "2px");
  await expect(card).toHaveCSS("outline-style", "solid");
  await card.evaluate((el: HTMLElement) => el.blur());
  await card.hover();
  await expect(card).toHaveCSS("transition-duration", /0\.17s/);
  await expect(card).toHaveCSS("translate", "0px -1px");
  expect(await geometry()).toEqual(before);
  await capture(page, info, "hover-dark");

  await page.mouse.down();
  await expect(card).toHaveCSS("translate", "0px 1px");
  await page.mouse.move(0, 0);
  await page.mouse.up();

  await page.emulateMedia({ reducedMotion: "reduce" });
  await card.hover();
  await expect(card).toHaveCSS("transition-duration", "0s");
  await expect(card).toHaveCSS("translate", "none");
  expect(await geometry()).toEqual(before);
});
