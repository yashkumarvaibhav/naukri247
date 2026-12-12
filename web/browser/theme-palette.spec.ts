import { inflateSync } from "node:zlib";
import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

type RGB = [number, number, number];

function pngByte(bytes: Uint8Array, index: number): number {
  const value = bytes[index];
  if (value === undefined) throw new Error(`png truncated at ${index}`);
  return value;
}

function readPng(buffer: Buffer): { width: number; height: number; pixels: Uint8Array } {
  if (buffer.subarray(0, 8).toString("hex") !== "89504e470d0a1a0a") throw new Error("not a png");
  let offset = 8;
  let width = 0;
  let height = 0;
  let colorType = -1;
  const parts: Buffer[] = [];
  while (offset + 12 <= buffer.length) {
    const length = buffer.readUInt32BE(offset);
    const type = buffer.toString("ascii", offset + 4, offset + 8);
    const start = offset + 8;
    const end = start + length;
    if (end + 4 > buffer.length) throw new Error("png chunk truncated");
    const data = buffer.subarray(start, end);
    if (type === "IHDR") {
      width = data.readUInt32BE(0);
      height = data.readUInt32BE(4);
      if (pngByte(data, 8) !== 8 || pngByte(data, 12) !== 0) throw new Error("unsupported png");
      colorType = pngByte(data, 9);
    } else if (type === "IDAT") parts.push(data);
    else if (type === "IEND") break;
    offset = end + 4;
  }
  const channels = colorType === 6 ? 4 : colorType === 2 ? 3 : 0;
  if (width < 1 || height < 1 || channels === 0) throw new Error(`unsupported png color ${colorType}`);
  const raw = inflateSync(Buffer.concat(parts));
  const stride = width * channels;
  const pixels = new Uint8Array(width * height * 4);
  const prior = new Uint8Array(stride);
  const recon = new Uint8Array(stride);
  let src = 0;
  for (let y = 0; y < height; y += 1) {
    const filter = pngByte(raw, src);
    src += 1;
    for (let index = 0; index < stride; index += 1) {
      const left = index >= channels ? pngByte(recon, index - channels) : 0;
      const up = pngByte(prior, index);
      const upLeft = index >= channels ? pngByte(prior, index - channels) : 0;
      const value = pngByte(raw, src);
      src += 1;
      let next = value;
      if (filter === 1) next = (value + left) & 255;
      else if (filter === 2) next = (value + up) & 255;
      else if (filter === 3) next = (value + Math.floor((left + up) / 2)) & 255;
      else if (filter === 4) {
        const estimate = left + up - upLeft;
        const leftDistance = Math.abs(estimate - left);
        const upDistance = Math.abs(estimate - up);
        const diagonal = Math.abs(estimate - upLeft);
        const predictor = leftDistance <= upDistance && leftDistance <= diagonal ? left : upDistance <= diagonal ? up : upLeft;
        next = (value + predictor) & 255;
      } else if (filter !== 0) throw new Error(`png filter ${filter}`);
      recon[index] = next;
    }
    for (let x = 0; x < width; x += 1) {
      const index = x * channels;
      const out = (y * width + x) * 4;
      pixels[out] = pngByte(recon, index);
      pixels[out + 1] = pngByte(recon, index + 1);
      pixels[out + 2] = pngByte(recon, index + 2);
      pixels[out + 3] = channels === 4 ? pngByte(recon, index + 3) : 255;
    }
    prior.set(recon);
  }
  return { width, height, pixels };
}

function colorDistance(left: RGB, right: RGB): number {
  const red = left[0] - right[0];
  const green = left[1] - right[1];
  const blue = left[2] - right[2];
  return red * red + green * green + blue * blue;
}

// The checked control is 18px with a 1.5px border. The 12px mark is centered in the padding box,
// so viewBox point (x, y) lands at element point (3 + x, 3 + y). These are the two stroke midpoints.
const CHECK_ARMS: Array<[number, number]> = [[6.3, 10.6], [10.3, 9]];
const CHECK_FILL: Array<[number, number]> = [[4, 4], [15, 14]];

async function expectRenderedCheck(page: Page, label: string): Promise<void> {
  const theme = await page.locator("html").getAttribute("data-theme");
  const ink: RGB = theme === "light" ? [255, 255, 255] : [16, 16, 18];
  const fill: RGB = theme === "light" ? [154, 52, 18] : [255, 116, 56];
  await page.evaluate(() => {
    document.getElementById("palette-check-probe")?.remove();
    const probe = document.createElement("input");
    probe.type = "checkbox";
    probe.checked = true;
    probe.id = "palette-check-probe";
    probe.setAttribute("aria-label", "Checked state probe");
    probe.style.position = "fixed";
    probe.style.left = "12px";
    probe.style.bottom = "12px";
    probe.style.margin = "0";
    probe.style.zIndex = "2147483647";
    document.body.appendChild(probe);
  });
  const probe = page.locator("#palette-check-probe");
  try {
    await expect(probe).toBeVisible();
    await probe.evaluate(async (element) => {
      const declared = getComputedStyle(element).backgroundImage;
      const match = /url\((['"]?)([^'")]+)\1\)/.exec(declared);
      const source = match?.[2];
      if (!source || source.startsWith("data:")) throw new Error(`check image is not same-origin: ${declared}`);
      await new Promise<void>((resolve, reject) => {
        const image = new Image();
        image.onload = () => resolve();
        image.onerror = () => reject(new Error(`check image blocked: ${source}`));
        image.src = source;
      });
    });
    const box = await probe.boundingBox();
    if (!box || box.width < 8 || box.height < 8) throw new Error("check probe has no box");
    const png = readPng(await page.screenshot({ clip: { x: box.x, y: box.y, width: box.width, height: box.height } }));
    const sample = (x: number, y: number): RGB => {
      const px = Math.min(png.width - 1, Math.max(0, Math.floor((x / box.width) * png.width)));
      const py = Math.min(png.height - 1, Math.max(0, Math.floor((y / box.height) * png.height)));
      const index = (py * png.width + px) * 4;
      return [pngByte(png.pixels, index), pngByte(png.pixels, index + 1), pngByte(png.pixels, index + 2)];
    };
    const problems: string[] = [];
    const radius = Math.max(4, Math.round((4 * png.width) / box.width));
    for (const [x, y] of CHECK_ARMS) {
      let nearest = Number.POSITIVE_INFINITY;
      for (let dy = -radius; dy <= radius; dy += 1) {
        for (let dx = -radius; dx <= radius; dx += 1) {
          nearest = Math.min(nearest, colorDistance(sample(x + dx, y + dy), ink));
        }
      }
      if (nearest > 110 * 110) problems.push(`arm ${x},${y} is ${Math.sqrt(nearest).toFixed(0)} away from the check ink`);
    }
    for (const [x, y] of CHECK_FILL) {
      const gap = colorDistance(sample(x, y), fill);
      if (gap > 50 * 50) problems.push(`fill ${x},${y} is ${Math.sqrt(gap).toFixed(0)} away from the orange square`);
    }
    expect(problems, `${label} rendered check`).toEqual([]);
  } finally {
    await page.evaluate(() => document.getElementById("palette-check-probe")?.remove());
  }
}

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
    for (const element of document.querySelectorAll(".muted, .lede, .meta, .kicker, .hint, .chip, .footer-note, .live, .ring-note, .jc .src, .jc h3, .jc .jm, .jc .tag, .stats strong, .stats span, .proof-p, .show-c p, .ticks li, .fy .co, .fy .ti, .fy .me, .pn h4, .pn ul, .pn .ab, .steps p, .bx p, .yr-o, .peach h2, .peach p, .rc-b h3, .rc-b p, .rc-go, details summary, details p, .end p, .ft nav a, .text-button, .account-panel, .auth-wall strong, .auth-wall b, .auth-caption, .auth-caption small, .account-panel label, .account-message, .job-panel, .description, footer")) {
      if (element.closest("a, button") && !element.matches(".rc-b h3, .rc-b p, .rc-go, .ft nav a, .fy .co, .fy .ti, .fy .me")) continue;
      checkText(element, 4.5, element.className || element.tagName);
    }
    const word = document.querySelector(".wordmark");
    const mark = document.querySelector(".wordmark span");
    if (word) checkText(word, 4.5, "wordmark");
    if (mark) checkText(mark, 4.5, "wordmark accent");
    for (const element of document.querySelectorAll("a:not(.btn):not(.rc):not(.wordmark):not(.giant)")) checkText(element, 4.5, "link");
    for (const element of document.querySelectorAll(".account-panel .google, .profile-choice, .btn.primary, .btn.pri, .btn.gho, .btn.dk")) checkText(element, 4.5, element.className || "control");
    for (const element of document.querySelectorAll(".landing-page .btn.gho, .landing-page .arw, .landing-page .sw, .landing-page .menu-b, .auth-tabs, .account-panel .google, .profile-choice")) {
      if (!shown(element)) continue;
      const border = parse(getComputedStyle(element).borderTopColor);
      if (border) {
        const edge = ratio([border[0], border[1], border[2]], outside(element));
        if (edge < 3) problems.push(`${element.className} border ${edge.toFixed(2)} < 3`);
      }
    }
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
    const focus = document.querySelector('form[action="/theme"] button[name="theme"]:not([hidden])');
    const visibleFocus = Array.from(document.querySelectorAll<HTMLElement>('button[name="theme"], #menuB')).find((el) => shown(el));
    if (visibleFocus) {
      const focusWithRing = HTMLElement.prototype.focus as (this: HTMLElement, options?: { preventScroll?: boolean; focusVisible?: boolean }) => void;
      focusWithRing.call(visibleFocus, { preventScroll: true, focusVisible: true });
      const outline = parse(getComputedStyle(visibleFocus).outlineColor);
      const width = Number.parseFloat(getComputedStyle(visibleFocus).outlineWidth);
      if (!outline || width < 2) problems.push("focus outline missing");
      else {
        const score = ratio([outline[0], outline[1], outline[2]], outside(visibleFocus));
        if (score < 3) problems.push(`focus outline ${score.toFixed(2)} < 3`);
      }
    } else if (focus) {
      problems.push("visible focus target missing");
    }
    return problems;
  });
  expect(failures, `${label} contrast`).toEqual([]);
  await expectRenderedCheck(page, label);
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
