import type { Page, TestInfo } from "@playwright/test";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, onlyLoopback, test } from "./ci-test.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Fresher filtering needs the connected API");

const ORIGIN = "http://127.0.0.1:4173";
const FIT_SURFACES = "html, body, .browse, .results, .filters-rail, .job-panel, .job-panel-scroll, .job-facts";

async function checkLayout(page: Page, info: TestInfo, state: string, theme: string): Promise<void> {
  const width = page.viewportSize()!.width;
  await page.evaluate(() => document.fonts.ready);
  const overflow = await page.locator(FIT_SURFACES).evaluateAll((elements) => elements
    .filter((el) => el.clientWidth > 0 && el.scrollWidth > el.clientWidth)
    .map((el) => el.className || el.tagName));
  const label = `${state}-${theme}-${width}`;
  expect(overflow, label).toEqual([]);
  if (width !== 360 && width !== 1440) return;
  const path = info.outputPath(`fresher-${label}.png`);
  await page.screenshot({ path, animations: "disabled" });
  await info.attach(label, { path, contentType: "image/png" });
}

test("fresher filter updates the list in place and the private labels fit in both themes", async ({ page, request }, info) => {
  info.setTimeout(120_000);
  const preview = await request.get("/jobs/9015?from=%2Fjobs%3Ffresher%3D1");
  expect(preview.status()).toBe(200);
  const previewHtml = await preview.text();
  expect(previewHtml).toContain("Software Engineering Intern");
  expect(previewHtml).toContain("Acme Systems");
  expect(previewHtml).not.toMatch(/class="[^"]*fresher-(?:badge|fact)|Fresher-friendly|₹25,000|About the job/);

  await isolatedSession(page, request, "fresher-" + info.project.name);
  const toggle = page.getByRole("radio", { name: /Freshers/ });
  const filterDisclosure = page.locator(".filters-toggle-label");
  const cards = page.locator(".cards > .card");
  const intern = cards.filter({ has: page.getByRole("heading", { name: "Software Engineering Intern" }) });
  const noMatches = "/jobs?field=hardware_electronics&fresher=1&type=full-time";

  for (const width of info.project.name === "mobile-360" ? [360] : [1280, 1440, 1920]) {
    await page.setViewportSize({ width, height: 900 });
    for (const theme of ["dark", "light"] as const) {
      await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
      await page.goto("/jobs");
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await expect(cards).toHaveCount(20);
      if (!(await toggle.isVisible())) await filterDisclosure.click();
      await expect(toggle).not.toBeChecked();
      await checkLayout(page, info, "filter-off", theme);
      const options = await page.locator(".level-options span").evaluateAll(spans => spans.map(span => {
        const row = span.getBoundingClientRect();
        const hint = span.querySelector("small")!.getBoundingClientRect();
        return { top: row.top, left: row.left, right: row.right, hintRight: hint.right, height: row.height };
      }));
      expect(options).toHaveLength(3);
      expect(new Set(options.map(option => option.top)).size).toBe(width === 360 ? 1 : 3);
      if (width >= 900) {
        expect(new Set(options.map(option => option.left)).size).toBe(1);
        for (const option of options) {
          expect(option.right - option.hintRight).toBeLessThanOrEqual(10);
          expect(option.height).toBeLessThan(40);
        }
      }

      await page.evaluate(() => { document.documentElement.dataset.fresherTest = "same-document"; });
      await toggle.check();
      await expect(page).toHaveURL(/\/jobs\?fresher=1$/);
      await expect(toggle).toBeChecked();
      await expect(toggle).toBeFocused();
      await expect(page.locator("html")).toHaveAttribute("data-fresher-test", "same-document");
      await expect(cards).toHaveCount(3);
      await expect(cards.locator(".fresher-badge")).toHaveText(["Fresher", "Fresher", "Fresher"]);
      await checkLayout(page, info, "freshers", theme);
      const early = page.getByRole("radio", { name: /Early career/ });
      await early.check();
      await expect(page).toHaveURL(/\/jobs\?fresher=early$/);
      await expect(cards).toHaveCount(5);
      await expect(cards.locator(".fresher-badge")).toHaveText([
        "Fresher", "Fresher", "Early career · ≤1 yr", "Early career · ≤1 yr", "Fresher",
      ]);
      await checkLayout(page, info, "early", theme);
      if (width === 360) await filterDisclosure.click();
      for (const [index, state] of [[0, "fresher-chip"], [2, "early-chip"]] as const) {
        await cards.nth(index).locator(".fresher-badge").scrollIntoViewIfNeeded();
        await checkLayout(page, info, state, theme);
      }
      await intern.click();
      await expect(page).toHaveURL(/\/jobs\/9015\?from=%2Fjobs%3Ffresher%3Dearly$/);
      const fact = page.locator("#job-panel .fresher-fact");
      await expect(fact.locator("dt")).toHaveText("Experience level");
      await expect(fact.locator("dd")).toHaveText("FresherInternship");
      await fact.scrollIntoViewIfNeeded();
      await checkLayout(page, info, "detail", theme);
      if (width >= 900) {
        const lines = await fact.locator("dt").evaluate(dt => {
          const range = document.createRange();
          range.selectNodeContents(dt);
          return range.getClientRects().length;
        });
        expect(lines).toBe(1);
        await expect(fact.locator(".fact-note")).toHaveCSS("border-left-width", "0px");
        await expect(fact.locator(".fact-note")).toHaveCSS("font-size", "14px");
      }
      await page.goto("/jobs/9024?from=%2Fjobs%3Ffresher%3Dearly");
      await expect(fact.locator(".fact-note")).toHaveText("Asks for up to 1 year");
      await fact.scrollIntoViewIfNeeded();
      await checkLayout(page, info, "six-month-detail", theme);

      await page.goto(noMatches);
      if (width === 360 && await toggle.isVisible()) await filterDisclosure.click();
      const empty = page.locator(".results .empty");
      await expect(empty).toContainText("No jobs for freshers match these filters right now.");
      const clear = empty.getByRole("link", { name: "Clear experience level" });
      await expect(clear).toBeVisible();
      await checkLayout(page, info, "empty", theme);
      await page.evaluate(() => { document.documentElement.dataset.fresherTest = "same-document"; });
      await empty.getByRole("link", { name: "Show early-career jobs" }).click();
      await expect(empty).toContainText("No early-career jobs match these filters right now.");
      await checkLayout(page, info, "early-empty", theme);
      await clear.click();
      await expect(page).toHaveURL(/\/jobs\?field=hardware_electronics&type=full-time$/);
      await expect(page.locator("html")).toHaveAttribute("data-fresher-test", "same-document");
      await expect(page.locator("#fresher")).not.toBeChecked();
      await expect(cards).toHaveCount(3);
    }
  }
});

test("the GET form applies and clears fresher eligibility with JavaScript off", async ({ browser, page, request }, info) => {
  await isolatedSession(page, request, "fresher-no-js-" + info.project.name);
  const context = await browser.newContext({
    baseURL: ORIGIN, viewport: page.viewportSize()!, javaScriptEnabled: false,
    storageState: await page.context().storageState(),
  });
  try {
    await onlyLoopback(context);
    const plain = await context.newPage();
    await plain.goto("/jobs?field=hardware_electronics&type=full-time");
    const toggle = plain.getByRole("radio", { name: /Freshers/ });
    await toggle.check();
    await plain.getByRole("button", { name: "Show jobs" }).click();
    await expect(plain).toHaveURL(/fresher=1/);
    await expect(toggle).toBeChecked();
    await expect(plain.locator(".results .empty")).toContainText("No jobs for freshers match");
    await plain.getByRole("link", { name: "Clear experience level" }).click();
    await expect(plain).toHaveURL(/\/jobs\?field=hardware_electronics&type=full-time$/);
    await expect(toggle).not.toBeChecked();
    await expect(plain.locator(".cards .card")).toHaveCount(3);
  } finally {
    await context.close();
  }
});

test("a refresh mid-word keeps the live input, selection and final results", async ({ page, request }, info) => {
  await isolatedSession(page, request, "keyword-caret-" + info.project.name);
  await page.goto("/jobs");
  const input = page.locator("#q");
  if (!(await input.isVisible())) await page.locator(".filters-toggle-label").click();
  await input.click();
  const original = await input.elementHandle();
  await page.keyboard.type("browse");
  await expect(page).toHaveURL(/\/jobs\?q=browse$/);
  await expect(input).toBeFocused();
  await page.keyboard.type("rstack");
  await expect(page).toHaveURL(/\/jobs\?q=browserstack$/);
  await expect(input).toHaveValue("browserstack");
  expect(await original!.evaluate(el => el === document.activeElement)).toBe(true);
  expect(await input.evaluate((el: HTMLInputElement) => [el.selectionStart, el.selectionEnd])).toEqual([12, 12]);
  await expect(page.locator(".results .card")).toHaveCount(0);
  await expect(page.locator(".results .empty")).toBeAttached();
  for (const key of ["ymin", "ymax"]) {
    const year = page.locator("#" + key);
    await year.fill("12");
    await year.evaluate((el: HTMLInputElement) => el.setSelectionRange(0, 1));
    await expect(page).toHaveURL(new RegExp(key + "=12"));
    await expect(year).toBeFocused();
    expect(await year.evaluate((el: HTMLInputElement) => [el.selectionStart, el.selectionEnd])).toEqual([0, 1]);
  }
});
