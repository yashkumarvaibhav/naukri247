import { expectPalette } from "./palette.ts";
import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

// D-072: rendered contrast for both themes. Phone and desktop are the Playwright projects.

async function shot(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1), name).toBe(true);
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: false });
  await info.attach(name, { path, contentType: "image/png" });
}

async function useTheme(page: Page, theme: "dark" | "light"): Promise<void> {
  if (await page.locator("html").getAttribute("data-theme") !== theme) {
    const toggle = page.locator('form[action="/theme"] button[name="theme"]:visible').first();
    if (await toggle.count() === 0) {
      const menuBtn = page.locator("#menuB");
      if (await menuBtn.isVisible()) await menuBtn.click();
    }
    const stored = page.waitForResponse((response) => new URL(response.url()).pathname === "/theme" && response.request().method() === "POST");
    await page.locator('form[action="/theme"] button[name="theme"]:visible').first().click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    expect((await stored).status()).toBe(204);
  }
  await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
}

test("signed-out home and sign-in keep both palettes readable", async ({ page, context }, info) => {
  info.setTimeout(90_000);
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  for (const theme of ["dark", "light"] as const) {
    await useTheme(page, theme);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expectPalette(page, `home ${theme}`);
    await shot(page, info, `theme-home-${theme}`);
  }
  await page.goto("/signin");
  await expect(page.locator("#account-panel")).toHaveAttribute("aria-busy", "false");
  await expect(page.getByRole("heading", { level: 2 })).toBeVisible();
  for (const theme of ["dark", "light"] as const) {
    await useTheme(page, theme);
    await expect(page.locator("#account-panel")).toHaveAttribute("aria-busy", "false");
    await expectPalette(page, `sign-in ${theme}`);
    await shot(page, info, `theme-signin-${theme}`);
  }
});

test("signed-in jobs, panel and profile keep both palettes readable", async ({ page, context, request }, info) => {
  test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Live jobs need the isolated API");
  info.setTimeout(120_000);
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "palette-jobs-" + info.project.name);
  for (const theme of ["dark", "light"] as const) {
    await page.goto("/jobs");
    await expect(page.locator(".cards > .card").first()).toBeVisible();
    await useTheme(page, theme);
    await expect(page.locator(".cards > .card").first()).toBeVisible();
    await expectPalette(page, `jobs ${theme}`);
    await shot(page, info, `theme-jobs-${theme}`);
    await page.locator(".cards > .card").first().click();
    await expect(page.locator("#job-panel")).toBeVisible();
    await expectPalette(page, `panel ${theme}`);
    await shot(page, info, `theme-panel-${theme}`);
    await page.goto("/profile");
    await expect(page.getByRole("heading", { name: "Browse Fixture", exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Edit profile", exact: true })).toBeVisible();
    await expectPalette(page, `profile ${theme}`);
    await shot(page, info, `theme-profile-${theme}`);
  }
});

test("saved jobs list and panel keep both palettes readable", async ({ page, context, request }, info) => {
  test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN !== "1", "Runs only while the jobs read is switched off");
  info.setTimeout(120_000);
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "palette-saved-" + info.project.name);
  for (const theme of ["dark", "light"] as const) {
    await page.goto("/jobs");
    await expect(page.locator(".notice")).toBeVisible();
    await useTheme(page, theme);
    await expect(page.locator(".cards > .card").first()).toBeVisible();
    await expectPalette(page, `saved jobs ${theme}`);
    await shot(page, info, `theme-saved-jobs-${theme}`);
    await page.goto("/jobs/9001");
    await expect(page.locator("#job-panel")).toBeVisible();
    await expectPalette(page, `saved panel ${theme}`);
    await shot(page, info, `theme-saved-panel-${theme}`);
  }
});
