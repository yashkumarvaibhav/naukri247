import { mkdir, rename } from "node:fs/promises";
import { dirname, join } from "node:path";
import { expect, onlyLoopback, test } from "./ci-test.ts";

const gallery = process.env.NAUKRI247_LANDING_V2_GALLERY === "1";
const origin = "http://127.0.0.1:4173";
const GALLERY_DIR = join(process.cwd(), "test-results/landing-v2-gallery");

async function saveShot(page: import("@playwright/test").Page, relPath: string, fullPage = false): Promise<void> {
  const out = join(GALLERY_DIR, relPath);
  await mkdir(dirname(out), { recursive: true });
  await page.evaluate(() => document.fonts.ready);
  await page.screenshot({ path: out, fullPage, animations: "disabled" });
}

test.skip(!gallery, "Gallery capture runs in the landing-v2-gallery job.");

test("landing full pages at 390, 820, 1366 and 1920 in dark and light", async ({ browser }, info) => {
  test.skip(info.project.name !== "desktop-1280", "Single orchestrating project");
  test.setTimeout(180_000);
  const sizes: readonly [string, number, number][] = [
    ["390x844", 390, 844],
    ["820x1180", 820, 1180],
    ["1366x768", 1366, 768],
    ["1920x1080", 1920, 1080],
  ];
  for (const theme of ["dark", "light"] as const) {
    for (const [label, width, height] of sizes) {
      const mobile = width <= 880;
      const context = await browser.newContext({
        baseURL: origin,
        viewport: { width, height },
        isMobile: mobile,
        hasTouch: mobile,
      });
      await onlyLoopback(context);
      await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
      try {
        const page = await context.newPage();
        await page.goto("/");
        await page.evaluate(() => document.fonts.ready);
        await page.waitForTimeout(350);
        // Trigger all scroll reveals so full-page captures show every section clearly.
        await page.evaluate(() => {
          document.querySelectorAll("[data-rv]").forEach((el) => el.classList.add("in"));
          const win = document.getElementById("win");
          if (win) {
            win.classList.add("in");
            win.style.transform = "none";
          }
        });
        await page.waitForTimeout(150);
        await saveShot(page, `landing/full-${label}-${theme}.png`, true);
      } finally {
        await context.close();
      }
    }
  }
});

test("landing section shots, JS-off, reduced-motion, and how-it-works phases", async ({ browser }, info) => {
  test.skip(info.project.name !== "desktop-1280", "Single orchestrating project");
  test.setTimeout(180_000);

  // Desktop section shots at 1366x768 (dark + light hero/band check, plus all sections in dark)
  for (const theme of ["dark", "light"] as const) {
    const context = await browser.newContext({ baseURL: origin, viewport: { width: 1366, height: 768 } });
    await onlyLoopback(context);
    await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
    try {
      const page = await context.newPage();
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await page.waitForTimeout(350);
      await saveShot(page, `landing/sec-hero-${theme}.png`);
      await page.locator("#stage").scrollIntoViewIfNeeded();
      await page.waitForTimeout(150);
      await saveShot(page, `landing/sec-ring-${theme}.png`);
      if (theme === "dark") {
        await page.locator("#product").scrollIntoViewIfNeeded();
        await page.waitForTimeout(300);
        await saveShot(page, `landing/sec-product-${theme}.png`);

        for (const [idx, name] of [[0, "collect"], [1, "merge"], [2, "match"], [3, "apply"]] as const) {
          await page.locator(`#steps li[data-step="${idx}"] .step-btn`).click();
          await expect(page.locator("#hstage")).toHaveAttribute("data-how-phase", name);
          await page.waitForTimeout(350);
          await saveShot(page, `landing/sec-how-desktop-${name}.png`);
        }

        await page.locator("#features").scrollIntoViewIfNeeded();
        await page.waitForTimeout(300);
        await saveShot(page, `landing/sec-features-${theme}.png`);
      }
      await page.locator(".peach").scrollIntoViewIfNeeded();
      await page.waitForTimeout(300);
      await saveShot(page, `landing/sec-orange-band-${theme}.png`);

      if (theme === "dark") {
        await page.locator("#roles").scrollIntoViewIfNeeded();
        await page.waitForTimeout(300);
        await saveShot(page, `landing/sec-roles-${theme}.png`);

        await page.locator("#faq").scrollIntoViewIfNeeded();
        await page.locator("#faq details").nth(1).locator("summary").click();
        await page.waitForTimeout(350);
        await saveShot(page, `landing/sec-faq-open-${theme}.png`);

        await page.locator("#ft").scrollIntoViewIfNeeded();
        await page.waitForTimeout(200);
        await saveShot(page, `landing/sec-footer-${theme}.png`);
      }
    } finally {
      await context.close();
    }
  }

  // Phone how-it-works phases at 390x844
  {
    const context = await browser.newContext({ baseURL: origin, viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
    await onlyLoopback(context);
    await context.addCookies([{ name: "naukri247_theme", value: "dark", url: origin }]);
    try {
      const page = await context.newPage();
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await page.locator("#how").scrollIntoViewIfNeeded();
      for (const [idx, name] of [[0, "collect"], [1, "merge"], [2, "match"], [3, "apply"]] as const) {
        await page.locator(`#steps li[data-step="${idx}"] .step-btn`).click();
        await expect(page.locator("#hstage")).toHaveAttribute("data-how-phase", name);
        await page.waitForTimeout(200);
        await saveShot(page, `landing/sec-how-phone-${name}.png`);
      }
    } finally {
      await context.close();
    }
  }

  // Hero with JS off and with reduced motion
  for (const [label, width, height] of [["390x844", 390, 844], ["1366x768", 1366, 768]] as const) {
    const jsOff = await browser.newContext({ baseURL: origin, viewport: { width, height }, javaScriptEnabled: false });
    await onlyLoopback(jsOff);
    try {
      const page = await jsOff.newPage();
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await saveShot(page, `landing/hero-jsoff-${label}.png`);
    } finally {
      await jsOff.close();
    }

    const rm = await browser.newContext({ baseURL: origin, viewport: { width, height }, reducedMotion: "reduce" });
    await onlyLoopback(rm);
    try {
      const page = await rm.newPage();
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await saveShot(page, `landing/hero-reduced-${label}.png`);
    } finally {
      await rm.close();
    }
  }
});

test("landing scroll recordings at 1440 and 390", async ({ browser }, info) => {
  test.skip(info.project.name !== "desktop-1280", "Single orchestrating project");
  test.setTimeout(120_000);
  await mkdir(join(GALLERY_DIR, "recordings"), { recursive: true });
  for (const [label, width, height, mobile] of [["1440", 1440, 900, false], ["390", 390, 844, true]] as const) {
    const context = await browser.newContext({
      baseURL: origin,
      viewport: { width, height },
      isMobile: mobile,
      hasTouch: mobile,
      recordVideo: { dir: info.outputDir, size: { width, height } },
    });
    await onlyLoopback(context);
    const page = await context.newPage();
    const video = page.video()!;
    try {
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await page.waitForTimeout(600);
      const maxY = await page.evaluate(() => document.documentElement.scrollHeight - innerHeight);
      const steps = 16;
      for (let i = 1; i <= steps; i++) {
        await page.evaluate((y) => window.scrollTo({ top: y, behavior: "smooth" }), Math.round((maxY * i) / steps));
        await page.waitForTimeout(320);
      }
      await page.waitForTimeout(500);
    } finally {
      await context.close();
    }
    await rename(await video.path(), join(GALLERY_DIR, "recordings", `landing-scroll-${label}.webm`));
  }
});
