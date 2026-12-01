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
    await page.getByRole("button", { name: /theme/i }).click();
  }
  await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
}

async function expectPalette(page: Page, label: string): Promise<void> {
  const failures = await page.evaluate(() => {
    type RGB = [number, number, number];
    const problems: string[] = [];
    const parse = (color: string): [number, number, number, number] | null => {
      const match = color.match(/rgba?\(\s*([\d.]+)[,\s]+([\d.]+)[,\s]+([\d.]+)(?:[,\s/]+([\d.]+))?\s*\)/);
      if (!match) return null;
      return [Number(match[1]), Number(match[2]), Number(match[3]), match[4] === undefined ? 1 : Number(match[4])];
    };
    const channel = (value: number): number => {
      const unit = value / 255;
      return unit <= 0.04045 ? unit / 12.92 : ((unit + 0.055) / 1.055) ** 2.4;
    };
    const luminance = (rgb: RGB): number => 0.2126 * channel(rgb[0]) + 0.7152 * channel(rgb[1]) + 0.0722 * channel(rgb[2]);
    const ratio = (a: RGB, b: RGB): number => {
      const left = luminance(a);
      const right = luminance(b);
      const lighter = Math.max(left, right);
      const darker = Math.min(left, right);
      return (lighter + 0.05) / (darker + 0.05);
    };
    const mix = (over: [number, number, number, number], under: RGB): RGB => {
      const alpha = over[3];
      if (alpha >= 1) return [over[0], over[1], over[2]];
      if (alpha <= 0) return under;
      return [
        over[0] * alpha + under[0] * (1 - alpha),
        over[1] * alpha + under[1] * (1 - alpha),
        over[2] * alpha + under[2] * (1 - alpha),
      ];
    };
    const backdrop = (element: Element): RGB => {
      const chain: Element[] = [];
      let node: Element | null = element;
      while (node) {
        chain.push(node);
        node = node.parentElement;
      }
      let color: RGB = [255, 255, 255];
      for (let index = chain.length - 1; index >= 0; index -= 1) {
        const layer = chain[index];
        if (!layer) continue;
        const parsed = parse(getComputedStyle(layer).backgroundColor);
        if (parsed) color = mix(parsed, color);
      }
      return color;
    };
    const outside = (element: Element): RGB => backdrop(element.parentElement ?? element);
    const shown = (element: Element): boolean => {
      const style = getComputedStyle(element);
      if (style.display === "none" || style.visibility === "hidden") return false;
      const box = element.getBoundingClientRect();
      return box.width >= 2 && box.height >= 2;
    };
    const paint = (element: Element): RGB | null => {
      const parsed = parse(getComputedStyle(element).color);
      return parsed ? mix(parsed, backdrop(element)) : null;
    };
    const checkText = (element: Element, minimum: number, name: string): void => {
      if (!shown(element)) return;
      const fill = paint(element);
      const sample = (element.textContent || name).trim().replace(/\s+/g, " ").slice(0, 42);
      if (!fill) {
        problems.push(`${sample} has no readable color`);
        return;
      }
      const score = ratio(fill, backdrop(element));
      if (score < minimum) problems.push(`${sample} text ${score.toFixed(2)} < ${minimum}`);
    };
    const theme = document.documentElement.dataset.theme === "light" ? "light" : "dark";
    const expected = theme === "light"
      ? { bg: "#f4f4f5", surface: "#ffffff", raised: "#e4e4e7", accent: "#9a3412", control: "#ff7438" }
      : { bg: "#101012", surface: "#18181b", raised: "#202024", accent: "#ff7438", control: "#ff7438" };
    const root = getComputedStyle(document.documentElement);
    const token = (name: string): string => root.getPropertyValue(name).trim().toLowerCase();
    for (const [name, value] of [["--bg", expected.bg], ["--surface", expected.surface], ["--surface-2", expected.raised], ["--accent", expected.accent], ["--control", expected.control]] as const) {
      if (token(name) !== value) problems.push(`${name} is ${token(name)} not ${value}`);
    }
    const themeColor = document.querySelector('meta[name="theme-color"]')?.getAttribute("content")?.toLowerCase();
    if (themeColor !== expected.bg) problems.push(`theme-color ${themeColor} not ${expected.bg}`);
    checkText(document.body, 4.5, "body");
    for (const element of document.querySelectorAll(".muted, .lede, .meta, .kicker, .hint, .chip, .footer-note, .serif, .text-button, .account-panel, .job-panel, .description, footer")) {
      if (element.closest("a, button")) continue;
      checkText(element, 4.5, element.className || element.tagName);
    }
    const word = document.querySelector(".wordmark");
    const mark = document.querySelector(".wordmark span");
    if (word) checkText(word, 4.5, "wordmark");
    if (mark) checkText(mark, 4.5, "wordmark accent");
    for (const element of document.querySelectorAll("a:not(.btn)")) checkText(element, 4.5, "link");
    for (const element of document.querySelectorAll(".btn.primary, .peach, .peach p, .peach .btn")) checkText(element, 4.5, element.className || "control");
    for (const element of document.querySelectorAll('input[type="text"], input[type="search"], input[type="password"], input[type="email"], input[type="number"], textarea')) {
      if (!shown(element)) continue;
      checkText(element, 4.5, "field");
      const border = parse(getComputedStyle(element).borderTopColor);
      if (!border) {
        problems.push("field border missing");
        continue;
      }
      const edge = ratio([border[0], border[1], border[2]], outside(element));
      if (edge < 3) problems.push(`field border ${edge.toFixed(2)} < 3`);
      const placeholder = parse(getComputedStyle(element, "::placeholder").color);
      if (placeholder) {
        const score = ratio(mix(placeholder, backdrop(element)), backdrop(element));
        if (score < 4.5) problems.push(`placeholder ${score.toFixed(2)} < 4.5`);
      }
    }
    for (const element of document.querySelectorAll('input[type="checkbox"], input[type="radio"]')) {
      if (!shown(element)) continue;
      const border = parse(getComputedStyle(element).borderTopColor);
      if (!border) continue;
      const edge = ratio([border[0], border[1], border[2]], outside(element));
      if (edge < 3) problems.push(`check border ${edge.toFixed(2)} < 3`);
      if (!(element as HTMLInputElement).checked) continue;
      const fill = parse(getComputedStyle(element).backgroundColor);
      if (!fill || fill[3] === 0) continue;
      const ink: RGB = theme === "light" && element.getAttribute("type") === "checkbox" ? [255, 255, 255] : [16, 16, 18];
      const score = ratio(ink, [fill[0], fill[1], fill[2]]);
      if (score < 3) problems.push(`check mark ${score.toFixed(2)} < 3`);
    }
    const probe = document.createElement("span");
    document.body.appendChild(probe);
    for (const status of ["--ok", "--warn", "--err", "--info"]) {
      for (const surface of ["--bg", "--surface", "--surface-2"]) {
        probe.style.color = `var(${status})`;
        probe.style.background = `var(${surface})`;
        const ink = parse(getComputedStyle(probe).color);
        const fill = parse(getComputedStyle(probe).backgroundColor);
        if (!ink || !fill) {
          problems.push(`${status} on ${surface} unreadable`);
          continue;
        }
        const score = ratio([ink[0], ink[1], ink[2]], [fill[0], fill[1], fill[2]]);
        if (score < 4.5) problems.push(`${status} on ${surface} ${score.toFixed(2)} < 4.5`);
      }
    }
    probe.remove();
    const focus = document.querySelector('button[name="theme"]');
    if (focus instanceof HTMLElement) {
      const focusWithRing = HTMLElement.prototype.focus as (this: HTMLElement, options?: { preventScroll?: boolean; focusVisible?: boolean }) => void;
      focusWithRing.call(focus, { preventScroll: true, focusVisible: true });
      const outline = parse(getComputedStyle(focus).outlineColor);
      const width = Number.parseFloat(getComputedStyle(focus).outlineWidth);
      if (!outline || width < 2) problems.push("focus outline missing");
      else {
        const score = ratio([outline[0], outline[1], outline[2]], outside(focus));
        if (score < 3) problems.push(`focus outline ${score.toFixed(2)} < 3`);
      }
    }
    return problems;
  });
  expect(failures, `${label} contrast`).toEqual([]);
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
    await expect(page.getByLabel("Full name", { exact: true })).toBeVisible();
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
    await page.goto("/jobs/soft-paypal");
    await expect(page.locator("#job-panel")).toBeVisible();
    await expectPalette(page, `saved panel ${theme}`);
    await shot(page, info, `theme-saved-panel-${theme}`);
  }
});
