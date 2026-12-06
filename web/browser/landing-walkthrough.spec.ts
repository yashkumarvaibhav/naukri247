import { mkdir, rename, writeFile } from "node:fs/promises";
import { pathToFileURL } from "node:url";
import { expect, onlyLoopback, test } from "./ci-test.ts";
import type { Page } from "@playwright/test";

const origin = "http://127.0.0.1:4173";
const revision = process.env.NAUKRI247_LANDING_WALKTHROUGH;

async function sceneState(page: Page, id: string) {
  return page.locator(id).evaluate((scene) => {
    const stage = scene.querySelector(".pair-stage")!;
    const art = scene.querySelector(".scene-art")!;
    return {
      position: getComputedStyle(stage).position,
      top: Math.round(stage.getBoundingClientRect().top),
      progress: getComputedStyle(stage).getPropertyValue("--scene-progress").trim(),
      art: [getComputedStyle(art).transform, getComputedStyle(art.firstElementChild!).transform],
      cardOpacity: Array.from(scene.querySelectorAll(".pair-card"), (el) => getComputedStyle(el).opacity),
    };
  });
}

test("record Home from the first screen through the footer and back", async ({ browser }, info) => {
  test.skip(!revision, "Comparison and recording run only in the walkthrough workflow.");
  test.setTimeout(120_000);
  const mobile = info.project.name === "mobile-360";
  const viewport = { width: mobile ? 360 : 1280, height: 900 };
  const context = await browser.newContext({
    viewport, isMobile: mobile, hasTouch: mobile,
    recordVideo: { dir: info.outputDir, size: viewport },
  });
  await onlyLoopback(context);
  await context.addCookies([{ name: "naukri247_theme", value: "dark", url: origin }]);
  const page = await context.newPage();
  const video = page.video()!;
  try {
    await context.addCookies([{ name: "naukri247_intro", value: "1", url: origin }]);
    await page.goto(origin);
    await page.evaluate(() => document.fonts.ready);
    await expect(page.locator(".home-hero h1")).toBeInViewport();
    await page.screenshot({ path: info.outputPath(`${revision}-dark-hero.png`) });
    await page.waitForTimeout(900);

    const cdp = mobile ? await context.newCDPSession(page) : null;
    async function scroll(distance: number) {
      if (cdp) {
        for (let remaining = distance; remaining > 0;) {
          const step = Math.min(460, remaining);
          const start = 740;
          await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [{ x: 180, y: start }] });
          for (let frame = 1; frame <= 12; frame++) {
            await cdp.send("Input.dispatchTouchEvent", {
              type: "touchMove", touchPoints: [{ x: 180, y: start - (step + 16) * frame / 12 }],
            });
            await page.waitForTimeout(22);
          }
          await page.waitForTimeout(140);
          await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
          remaining -= step;
        }
      } else {
        await page.mouse.move(viewport.width - 54, 780);
        for (let remaining = distance; Math.abs(remaining) > 0;) {
          const step = Math.sign(remaining) * Math.min(78, Math.abs(remaining));
          await page.mouse.wheel(0, step);
          remaining -= step;
          await page.waitForTimeout(68);
        }
      }
      await page.waitForTimeout(250);
    }

    const comparison = [];
    for (const id of ["#serve", "#how", "#years"]) {
      const scene = page.locator(id);
      const box = await scene.boundingBox();
      const header = await page.locator(".header").boundingBox();
      const distance = Math.round((box?.y ?? 0) - (header?.height ?? 0) + 18);
      if (distance > 0) await scroll(distance);
      const start = await sceneState(page, id);
      await scroll(370);
      comparison.push({ id, start, afterScroll: await sceneState(page, id) });
      await page.waitForTimeout(380);
    }
    await scroll(await page.evaluate(() => document.documentElement.scrollHeight - innerHeight - scrollY + 16));
    if (mobile) await scroll(190);
    await expect(page.locator("footer")).toBeInViewport();
    await page.waitForTimeout(750);
    if (!mobile) {
      const how = await page.locator("#how").boundingBox();
      await scroll(Math.round((how?.y ?? 0) - 88 + 180));
      const first = page.locator("#how [data-phase]").first();
      const last = page.locator("#how [data-phase]").last();
      if (await last.isVisible()) {
        await last.click();
        await expect(last).toHaveAttribute("aria-pressed", "true");
        await page.waitForTimeout(530);
        await first.click();
        await expect(first).toHaveAttribute("aria-pressed", "true");
        await page.waitForTimeout(530);
        comparison.push({ id: "#how", afterPhaseReturn: await sceneState(page, "#how") });
      }
      await scroll(-Math.ceil(await page.evaluate(() => scrollY)));
      await expect(page.locator(".home-hero h1")).toBeInViewport();
    }
    await page.waitForTimeout(500);
    await writeFile(info.outputPath("scroll-comparison.json"), JSON.stringify({ revision, viewport, scenes: comparison }, null, 2));
  } finally {
    await context.close();
  }
  await rename(await video.path(), info.outputPath(`${revision}-full-scroll-${info.project.name}.webm`));
});

test("capture the light hero and representative scene in both themes", async ({ page, context }, info) => {
  test.skip(!revision, "Comparison and recording run only in the walkthrough workflow.");
  for (const theme of ["light", "dark"]) {
    await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }, { name: "naukri247_intro", value: "1", url: origin }]);
    await page.goto("/");
    await page.evaluate(() => document.fonts.ready);
    await expect(page.locator(".home-hero h1")).toBeInViewport();
    if (theme === "light") await page.screenshot({ path: info.outputPath(`${revision}-light-hero.png`) });
    await page.locator("#how").evaluate((el, extra) => {
      const header = document.querySelector(".header")!.getBoundingClientRect().height;
      window.scrollBy({ top: el.getBoundingClientRect().top - header + extra, behavior: "instant" });
    }, info.project.name === "mobile-360" ? 0 : 465);
    await page.waitForTimeout(250);
    await page.screenshot({ path: info.outputPath(`${revision}-${theme}-scene.png`) });
  }
});

test("package an interactive copy of candidate Home for branch review", async ({ browser, request }, info) => {
  test.skip(revision !== "candidate" || info.project.name !== "desktop-1280", "Candidate preview is packaged once.");
  const output = info.outputPath("branch-preview");
  await mkdir(output + "/fonts", { recursive: true });
  for (const asset of ["/favicon.svg", "/check.svg", "/check-light.svg", "/fonts/bricolage-grotesque.woff2",
    "/fonts/dm-sans.woff2", "/fonts/dm-mono-400.woff2", "/fonts/dm-mono-500.woff2", "/fonts/licenses.txt"]) {
    const response = await request.get(origin + asset);
    expect(response.ok(), asset).toBe(true);
    await writeFile(output + asset, await response.body());
  }
  for (const theme of ["dark", "light"]) {
    const response = await request.get(origin, { headers: { cookie: `naukri247_theme=${theme}` } });
    expect(response.ok()).toBe(true);
    const other = theme === "dark" ? "light" : "dark";
    const html = (await response.text())
      .replace(/(href|url\()=?("\/(?:fonts\/|favicon\.svg|check(?:-light)?\.svg))/g, (prefix) => prefix.replace('"/', '"./'))
      .replaceAll('href="/#', 'href="#')
      .replaceAll('href="/"', `href="home-${theme}.html"`)
      .replace(/href="\/(signin|signup|coverage|privacy|bot)"/g, 'href="https://naukri247.tech/$1"')
      .replace(/<form method="post" action="\/theme">[\s\S]*?<\/form>/, `<a class="btn tiny" href="home-${other}.html">${other === "light" ? "Light" : "Dark"} theme</a>`);
    await writeFile(`${output}/home-${theme}.html`, html);
  }
  await writeFile(output + "/README.txt", [
    "Open home-dark.html or home-light.html in a browser.",
    "This copy uses the Actions fixture's aggregate totals. Theme links switch the local file.",
    "Account, Coverage and policy links lead to the live site.",
    "The recordings and checks exercise the actual branch Worker in Actions.",
  ].join("\n"));
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  try {
    const page = await context.newPage();
    await page.goto(pathToFileURL(output + "/home-dark.html").href);
    await expect(page.locator(".home-hero h1")).toBeInViewport();
    await expect(page.locator("#how [data-phase]").last()).toBeEnabled();
    await page.locator("#how [data-phase]").last().click();
    await expect(page.locator("#how [data-phase]").last()).toHaveAttribute("aria-pressed", "true");
    await page.getByRole("link", { name: "Light theme" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  } finally {
    await context.close();
  }
});
