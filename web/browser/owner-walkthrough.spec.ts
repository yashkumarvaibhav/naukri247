import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Walkthrough needs the connected seed and account API");

const HEIGHT = 900;
const DESKTOP_WIDTHS = [1280, 1440, 1920];

function widths(info: TestInfo): number[] {
  return info.project.name === "mobile-360" ? [360] : DESKTOP_WIDTHS;
}

async function capture(page: Page, info: TestInfo, name: string, width: number): Promise<void> {
  expect(page.viewportSize()).toEqual({ width, height: HEIGHT });
  await page.evaluate(() => document.fonts.ready);
  const path = info.outputPath(`walkthrough-${name}-${width}.png`);
  await page.screenshot({ path });
  await info.attach(name + "-" + width, { path, contentType: "image/png" });
}

async function noSidewaysScroll(page: Page, surface: string): Promise<void> {
  const overflow = await page.evaluate(() => Array.from(document.querySelectorAll<HTMLElement>(
    "html, body, #content, .jobs-shell, .browse, .job-panel, .job-panel-scroll, .profile-panel, .profile-app, .profile-main, .profile-rail, .profile-preview, .profile-sections",
  )).filter((el) => el.clientWidth > 0 && el.scrollWidth > el.clientWidth)
    .map((el) => ({ element: el.id || el.className || el.tagName, scrollWidth: el.scrollWidth, clientWidth: el.clientWidth })));
  expect(overflow, `${surface} at ${page.viewportSize()?.width}px`).toEqual([]);
}

function paypalCard(page: Page) {
  return page.locator('.cards > a[href^="/jobs/9001?"]');
}

async function openLongJob(page: Page): Promise<void> {
  await paypalCard(page).click();
  await expect(page.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
  await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
}

async function jobPosition(page: Page) {
  return page.evaluate(() => {
    const panel = document.getElementById("job-panel")!;
    const scroll = panel.querySelector(".job-panel-scroll")!;
    return {
      documentY: window.scrollY,
      panelTop: panel.getBoundingClientRect().top,
      scrollTop: scroll.scrollTop,
      headerTop: panel.querySelector(".job-panel-head")!.getBoundingClientRect().top,
      footerTop: document.querySelector("footer")!.getBoundingClientRect().top,
    };
  });
}

async function checkHeadEdge(page: Page): Promise<void> {
  const edge = await page.locator(".job-panel-head").evaluate((head) => {
    const company = head.querySelector(".company")!.getBoundingClientRect();
    const scroller = head.nextElementSibling!.getBoundingClientRect();
    const box = head.getBoundingClientRect();
    const style = getComputedStyle(head);
    return { padding: box.bottom - company.bottom, seam: scroller.top - box.bottom, border: style.borderBottomWidth };
  });
  expect(edge.padding).toBeGreaterThanOrEqual(12);
  expect(Math.abs(edge.seam)).toBeLessThanOrEqual(1);
  expect(edge.border).toBe("1px");
}

test("aligned detail stays pinned at the footer and contains its own scroll", async ({ page, request }, info) => {
  test.skip(info.project.name === "mobile-360", "Desktop has a simultaneous list and job detail");
  info.setTimeout(120_000);
  await isolatedSession(page, request, "owner-scroll");
  for (const width of widths(info)) {
    await page.setViewportSize({ width, height: HEIGHT });
    await page.context().addCookies([{ name: "naukri247_theme", value: "dark", url: "http://127.0.0.1:4173/" }]);
    await page.goto("/jobs");
    await openLongJob(page);
    const first = await jobPosition(page);
    const contentTop = await page.locator(".jobs-shell").evaluate((el) => el.getBoundingClientRect().top);
    expect(Math.abs(first.panelTop - contentTop)).toBeLessThanOrEqual(1);
    await capture(page, info, "01-aligned", width);

    await page.evaluate(() => {
      const bottom = document.scrollingElement!.scrollHeight - window.innerHeight;
      window.scrollTo({ top: Math.max(0, bottom - 230), behavior: "instant" });
    });
    const before = await jobPosition(page);
    const results = (await page.locator(".results").boundingBox())!;
    await page.mouse.move(results.x + Math.min(70, results.width / 2), 500);
    await page.mouse.wheel(0, 700);
    await expect.poll(() => page.evaluate(() => document.scrollingElement!.scrollHeight - window.innerHeight - window.scrollY)).toBeLessThanOrEqual(1);
    const after = await jobPosition(page);
    expect(after.footerTop).toBeLessThan(HEIGHT - 20);
    expect(after.documentY).toBeGreaterThan(before.documentY + 10);
    expect(Math.abs(after.panelTop - first.panelTop)).toBeLessThanOrEqual(1);
    expect(after.scrollTop).toBe(before.scrollTop);
    await capture(page, info, "05-list-at-footer", width);

    const pane = (await page.locator(".job-panel-scroll").boundingBox())!;
    await page.mouse.move(pane.x + pane.width / 2, pane.y + Math.min(200, pane.height / 2));
    await page.mouse.wheel(0, 640);
    await expect.poll(async () => (await jobPosition(page)).scrollTop).toBeGreaterThan(after.scrollTop + 300);
    const scrolled = await jobPosition(page);
    expect(scrolled.documentY).toBe(after.documentY);
    expect(scrolled.panelTop).toBe(after.panelTop);
    expect(scrolled.headerTop).toBe(after.headerTop);
    await checkHeadEdge(page);
    await capture(page, info, "05-scrolled-head-dark", width);
    await page.getByRole("button", { name: "Light theme" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    expect(await jobPosition(page)).toEqual(scrolled);
    await checkHeadEdge(page);
    await capture(page, info, "05-scrolled-head-light", width);
    // The next viewport sets a dark cookie. Let the current preference finish persisting first.
    await expect.poll(async () =>
      (await page.context().cookies("http://127.0.0.1:4173")).find(cookie => cookie.name === "naukri247_theme")?.value,
    ).toBe("light");
  }
});

test("closing collapsed results and opening the full job tab", async ({ page, request }, info) => {
  test.skip(info.project.name === "mobile-360", "Desktop has the collapse control");
  info.setTimeout(180_000);
  await isolatedSession(page, request, "owner-close");
  const signedOut = await request.get("/jobs/9001?layout=job");
  const preview = await signedOut.text();
  expect(preview).toContain("Sr Software Engineer");
  expect(preview).toContain("PayPal");
  for (const privateText of ["id=\"job-panel\"", "<dt>Experience", "<dt>Pay", "Bengaluru", "₹"]) {
    expect(preview).not.toContain(privateText);
  }

  for (const width of widths(info)) {
    await page.setViewportSize({ width, height: HEIGHT });
    await page.context().addCookies([{ name: "naukri247_theme", value: "dark", url: "http://127.0.0.1:4173/" }]);
    await page.goto("/jobs?field=software_it");
    const listUrl = page.url();
    for (const action of ["close", "escape", "back"] as const) {
      await openLongJob(page);
      await page.getByRole("button", { name: "Hide results" }).click();
      await expect(page.locator("#job-results")).toBeHidden();
      await noSidewaysScroll(page, "Collapsed job");
      if (action === "close") {
        await capture(page, info, "02-collapsed", width);
        await page.getByRole("link", { name: "Back to results" }).click();
      } else if (action === "escape") {
        await page.keyboard.press("Escape");
      } else {
        await page.goBack({ waitUntil: "commit" });
      }
      await expect(page).toHaveURL(listUrl);
      await expect(page.locator("#job-panel")).toHaveCount(0);
      await expect(page.locator(".jobs-shell")).toHaveAttribute("data-results-collapsed", "");
      await expect(page.getByRole("heading", { name: "Browse jobs" })).toBeVisible();
      await page.getByRole("button", { name: "Show results" }).click();
      await expect(paypalCard(page)).toBeVisible();
      if (action === "close") await capture(page, info, "02-results-restored", width);
    }

    await openLongJob(page);
    const [tab] = await Promise.all([
      page.waitForEvent("popup"),
      page.getByRole("link", { name: "Open job in new tab" }).click(),
    ]);
    try {
      await tab.setViewportSize({ width, height: HEIGHT });
      await expect(tab).toHaveURL(/\/jobs\/9001\?layout=job/);
      await expect(tab.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
      await expect(tab.locator(".cards, .job-split")).toHaveCount(0);
      const geometry = await tab.locator("#job-panel").evaluate((panel) => {
        const panelBox = panel.getBoundingClientRect();
        const column = panel.querySelector(".job-panel-scroll")!.getBoundingClientRect();
        return { fullWidth: panelBox.width, centre: column.left + column.width / 2, readingWidth: column.width, viewport: document.documentElement.clientWidth };
      });
      expect(Math.abs(geometry.fullWidth - geometry.viewport)).toBeLessThanOrEqual(1);
      expect(Math.abs(geometry.centre - geometry.viewport / 2)).toBeLessThanOrEqual(1);
      expect(geometry.readingWidth).toBeGreaterThan(520);
      expect(geometry.readingWidth).toBeLessThan(800);
      await noSidewaysScroll(tab, "Standalone job");
      await capture(tab, info, "03-standalone-dark", width);
      const themeSaved = tab.waitForResponse((response) => new URL(response.url()).pathname === "/theme");
      await tab.getByRole("button", { name: "Light theme" }).click();
      await themeSaved;
      await expect(tab.locator("html")).toHaveAttribute("data-theme", "light");
      await capture(tab, info, "03-standalone-light", width);
    } finally {
      await tab.close();
    }
  }
});

test("profile resize and horizontal fit across jobs and profile surfaces", async ({ page, request }, info) => {
  info.setTimeout(120_000);
  await isolatedSession(page, request, "owner-fit-" + info.project.name);
  for (const width of widths(info)) {
    await page.setViewportSize({ width, height: HEIGHT });
    await page.goto("/jobs");
    await noSidewaysScroll(page, "Jobs");
    await openLongJob(page);
    await noSidewaysScroll(page, "Job open");
    await page.getByRole("button", { name: "Share", exact: true }).click();
    await noSidewaysScroll(page, "Job open with share menu");
    await page.keyboard.press("Escape");

    if (width === 360) {
      await page.setViewportSize({ width: 1280, height: HEIGHT });
      await page.getByRole("button", { name: "Hide results" }).click();
      await page.setViewportSize({ width, height: HEIGHT });
    } else {
      await page.getByRole("button", { name: "Hide results" }).click();
    }
    await expect(page.locator(".jobs-shell")).toHaveAttribute("data-results-collapsed", "");
    await noSidewaysScroll(page, "Collapsed job");
    await page.keyboard.press("Escape");
    await expect(page.locator("#job-panel")).toHaveCount(0);
    await page.getByRole("button", { name: "Show results" }).click();

    await page.locator("#open-profile").click();
    const profile = page.locator("#profile-panel");
    const body = profile.locator(".profile-app");
    await expect(body).toHaveAttribute("aria-busy", "false");
    await noSidewaysScroll(page, "Profile panel");
    const split = page.getByRole("separator", { name: "Resize profile panel" });
    if (width === 360) {
      await expect(split).toHaveCount(0);
    } else {
      const previous = (await profile.boundingBox())!.width;
      const handle = (await split.boundingBox())!;
      await page.mouse.move(handle.x + handle.width / 2, handle.y + 110);
      await page.mouse.down();
      await page.mouse.move(handle.x + handle.width / 2 - 72, handle.y + 110, { steps: 6 });
      await page.mouse.up();
      await expect(split).toHaveAttribute("aria-valuenow", String(Math.round(previous + 72)));
      expect(Math.round((await profile.boundingBox())!.width)).toBe(Math.round(previous + 72));
      await split.focus();
      await page.keyboard.press("ArrowRight");
      await expect(split).toHaveAttribute("aria-valuenow", String(Math.round(previous + 48)));
      await page.keyboard.press("Home");
      await expect(split).toHaveAttribute("aria-valuenow", "420");
      expect((await profile.boundingBox())!.width).toBe(420);
      await noSidewaysScroll(page, "Profile panel at minimum width");
      await capture(page, info, "04-profile-narrow", width);
      await page.keyboard.press("End");
      const max = Number(await split.getAttribute("aria-valuemax"));
      expect(max).toBe(Math.min(720, Math.floor((await page.locator(".jobs-shell").boundingBox())!.width - 334)));
      await expect(split).toHaveAttribute("aria-valuenow", String(max));
      expect((await profile.boundingBox())!.width).toBe(max);
      await expect(split).toBeFocused();
      await noSidewaysScroll(page, "Profile panel at maximum width");
      await capture(page, info, "04-profile-wide", width);
      await page.keyboard.press("Home");
    }
    await profile.getByRole("button", { name: "Edit profile" }).click();
    const editor = profile.getByRole("dialog", { name: "Edit profile" });
    await expect(editor.getByLabel("Full name", { exact: true })).toBeVisible();
    await noSidewaysScroll(page, "Profile panel editor");
    await page.keyboard.press("Escape");
    await expect(editor).toHaveCount(0);
    await page.keyboard.press("Escape");
    await expect(profile).toHaveCount(0);

    await page.goto("/profile");
    await expect(page.locator("#profile-editor")).toHaveAttribute("aria-busy", "false");
    await noSidewaysScroll(page, "Profile page");
    await page.goto("/profile?edit=1");
    await expect(page.getByLabel("Full name", { exact: true })).toBeVisible();
    await noSidewaysScroll(page, "Profile page editor");

    await page.goto("/jobs/9001?layout=job");
    await expect(page.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
    await noSidewaysScroll(page, "Standalone job");
  }
});
