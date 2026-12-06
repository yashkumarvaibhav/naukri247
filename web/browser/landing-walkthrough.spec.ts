import { mkdir, rename, writeFile } from "node:fs/promises";
import { pathToFileURL } from "node:url";
import { expect, onlyLoopback, test } from "./ci-test.ts";
import type { Page } from "@playwright/test";

const origin = "http://127.0.0.1:4173";
const revision = process.env.NAUKRI247_LANDING_WALKTHROUGH;

async function sceneState(page: Page, id: string) {
  return page.locator(id).evaluate((scene) => {
    if (scene.classList.contains("listing-step")) {
      const world = document.querySelector<HTMLElement>(".listing-world")!;
      const sheet = world.querySelector("[data-listing-subject]")!;
      const bounds = sheet.getBoundingClientRect();
      return {
        phase: world.dataset.phaseState,
        progress: world.style.getPropertyValue("--listing-progress"),
        transform: getComputedStyle(sheet).transform,
        sheetTop: Math.round(bounds.top),
        copies: getComputedStyle(world.querySelector(".listing-source")!).opacity,
        reason: getComputedStyle(world.querySelector(".listing-reason")!).opacity,
      };
    }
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
  const candidate = revision === "candidate";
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
        for (let remaining = distance; Math.abs(remaining) > 0;) {
          const step = Math.sign(remaining) * Math.min(430, Math.abs(remaining));
          const start = step > 0 ? 740 : 230;
          await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [{ x: 180, y: start }] });
          for (let frame = 1; frame <= 12; frame++) {
            await cdp.send("Input.dispatchTouchEvent", {
              type: "touchMove", touchPoints: [{ x: 180, y: start - (step + 16 * Math.sign(step)) * frame / 12 }],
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
    const order = candidate ? ["#how-phase-0", "#how-phase-1", "#how-phase-2", "#serve", "#years"] : ["#serve", "#how", "#years"];
    async function moveTo(id: string, offset: number) {
      const box = await page.locator(id).boundingBox();
      const header = await page.locator(".header").boundingBox();
      await scroll(Math.round((box?.y ?? 0) - (header?.height ?? 0) - offset));
    }
    const world = page.locator(".listing-world");
    for (const id of order) {
      const listingPhase = id.startsWith("#how-phase-");
      if (listingPhase) {
        const offset = mobile ? (await world.boundingBox())!.height + 16 : Math.round((viewport.height - 89) * 0.36) - 22;
        await moveTo(id, offset);
        const phase = { "#how-phase-0": "collect", "#how-phase-1": "merge", "#how-phase-2": "match" }[id];
        await expect(world).toHaveAttribute("data-phase-state", phase!);
        comparison.push({ id, atPhase: await sceneState(page, id) });
      } else {
        const box = await page.locator(id).boundingBox();
        const header = await page.locator(".header").boundingBox();
        const distance = Math.round((box?.y ?? 0) - (header?.height ?? 0) + 18);
        if (distance > 0) await scroll(distance);
        const start = await sceneState(page, id);
        await scroll(370);
        comparison.push({ id, start, afterScroll: await sceneState(page, id) });
      }
      await page.waitForTimeout(560);
    }
    await scroll(await page.evaluate(() => document.documentElement.scrollHeight - innerHeight - scrollY + 16));
    if (mobile) await scroll(180);
    await expect(page.locator("footer")).toBeInViewport();
    await page.waitForTimeout(750);
    if (!mobile) {
      await moveTo(candidate ? "#how-phase-1" : "#how", candidate ? 270 : -180);
      const controls = page.locator(candidate ? ".listing-controls" : "#how");
      const first = controls.locator("[data-phase]").first();
      const last = controls.locator("[data-phase]").last();
      await last.click();
      await expect(last).toHaveAttribute("aria-pressed", "true");
      await page.waitForTimeout(530);
      await first.click();
      await expect(first).toHaveAttribute("aria-pressed", "true");
      await page.waitForTimeout(530);
      comparison.push({ afterPhaseReturn: await sceneState(page, candidate ? "#how-phase-0" : "#how") });
    }
    await scroll(-Math.ceil(await page.evaluate(() => scrollY)));
    if (mobile) await scroll(-120);
    await expect(page.locator(".home-hero h1")).toBeInViewport();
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
    const mobile = info.project.name === "mobile-360";
    if (revision === "candidate") {
      if (mobile) {
        await page.locator("#how-phase-2").evaluate((step) => {
          const world = document.querySelector(".listing-world")!.getBoundingClientRect();
          const header = document.querySelector(".header")!.getBoundingClientRect().height;
          window.scrollBy({ top: step.getBoundingClientRect().top - world.height - header - 26, behavior: "instant" });
        });
      } else {
        await page.getByRole("button", { name: "Match", exact: true }).click();
      }
      await expect(page.locator(".listing-world")).toHaveAttribute("data-phase-state", "match");
      await expect(page.locator("[data-listing-reason]")).toHaveCSS("opacity", "1");
    } else {
      await page.locator("#how").evaluate((el, extra) => {
        const header = document.querySelector(".header")!.getBoundingClientRect().height;
        window.scrollBy({ top: el.getBoundingClientRect().top - header + extra, behavior: "instant" });
      }, mobile ? 0 : 465);
    }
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
    await expect(page.locator(".listing-controls [data-phase]").last()).toBeEnabled();
    await page.locator(".listing-controls [data-phase]").last().click();
    await expect(page.locator(".listing-controls [data-phase]").last()).toHaveAttribute("aria-pressed", "true");
    await page.getByRole("link", { name: "Light theme" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  } finally {
    await context.close();
  }
});
