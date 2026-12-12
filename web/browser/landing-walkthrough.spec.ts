import { mkdir, rename, writeFile } from "node:fs/promises";
import { pathToFileURL } from "node:url";
import { expect, onlyLoopback, test } from "./ci-test.ts";

const origin = "http://127.0.0.1:4173";
const revision = process.env.NAUKRI247_LANDING_WALKTHROUGH;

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
    await page.goto(origin);
    await page.evaluate(() => document.fonts.ready);
    await expect(page.locator("#hero h1")).toBeInViewport();
    await page.screenshot({ path: info.outputPath(`${revision}-dark-hero.png`) });
    const maxY = await page.evaluate(() => document.documentElement.scrollHeight - innerHeight);
    for (let y = 0; y <= maxY; y += 360) {
      await page.evaluate((top) => window.scrollTo({ top, behavior: "instant" }), y);
      await page.waitForTimeout(120);
    }
    await expect(page.locator("footer")).toBeInViewport();
    await page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
    await expect(page.locator("#hero h1")).toBeInViewport();
    await writeFile(info.outputPath("scroll-comparison.json"), JSON.stringify({ revision, viewport }, null, 2));
  } finally {
    await context.close();
  }
  await rename(await video.path(), info.outputPath(`${revision}-full-scroll-${info.project.name}.webm`));
});

test("capture the light hero and representative scene in both themes", async ({ page, context }, info) => {
  test.skip(!revision, "Comparison and recording run only in the walkthrough workflow.");
  for (const theme of ["light", "dark"]) {
    await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
    await page.goto("/");
    await page.evaluate(() => document.fonts.ready);
    await expect(page.locator("#hero h1")).toBeInViewport();
    if (theme === "light") await page.screenshot({ path: info.outputPath(`${revision}-light-hero.png`) });
    await page.locator('#steps li[data-step="2"] .step-btn').click();
    await expect(page.locator("#hstage")).toHaveAttribute("data-how-phase", "match");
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
      .replace(/<form method="post" action="\/theme">[\s\S]*?<\/form>/g, `<a class="btn tiny" href="home-${other}.html">${other === "light" ? "Light" : "Dark"} theme</a>`);
    await writeFile(`${output}/home-${theme}.html`, html);
  }
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  try {
    const page = await context.newPage();
    await page.goto(pathToFileURL(output + "/home-dark.html").href);
    await expect(page.locator("#hero h1")).toBeInViewport();
    await page.getByRole("link", { name: "Light theme" }).first().click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  } finally {
    await context.close();
  }
});
