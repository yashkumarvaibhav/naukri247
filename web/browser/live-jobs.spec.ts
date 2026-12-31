import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

// D-068: the jobs list and job page read the live API (CI seed: api JobSeed.java, 24 visible jobs).
test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Live jobs need the isolated API with seeded jobs");

async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  await expect(page.locator("footer .footer-note")).toContainText("naukri24x7 is not affiliated with the companies listed.");
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: false });
  await info.attach(name, { path, contentType: "image/png" });
}

async function expectInternshipList(page: Page): Promise<void> {
  await expect(page).toHaveURL(/\/jobs\?/);
  const current = new URL(page.url());
  expect(current.pathname).toBe("/jobs");
  expect(current.searchParams.get("type")).toBe("internship");
}

async function panelGeometry(page: Page, project: string): Promise<void> {
  const panel = page.locator("#job-panel");
  await expect(panel.locator(".company")).toBeVisible();
  let box = await panel.boundingBox();
  if (box === null) {
    await expect.poll(async () => (await panel.boundingBox()) !== null).toBe(true);
    box = await panel.boundingBox();
  }
  expect(box).not.toBeNull();
  if (project === "mobile-360") {
    expect(box!.x).toBeLessThanOrEqual(1);
    expect(box!.y).toBeLessThanOrEqual(1);
    expect(box!.width).toBeGreaterThanOrEqual(350);
    expect(box!.height).toBeGreaterThanOrEqual(800);
    return;
  }
  expect(box!.width).toBeGreaterThanOrEqual(480);
  expect(box!.x).toBeGreaterThan(600);
  const cards = await page.locator(".cards").boundingBox();
  expect(cards).not.toBeNull();
  expect(cards!.x + cards!.width).toBeLessThanOrEqual(box!.x + 2);
}

async function panelBox(page: Page) {
  const box = await page.locator("#job-panel").boundingBox();
  expect(box).not.toBeNull();
  return box!;
}

async function dragDivider(page: Page, deltaX: number): Promise<void> {
  const handle = await page.getByRole("separator", { name: "Resize job detail" }).boundingBox();
  expect(handle).not.toBeNull();
  const x = handle!.x + handle!.width / 2;
  const y = handle!.y + Math.min(140, handle!.height / 2);
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x + deltaX, y, { steps: 12 });
  await page.mouse.up();
}

async function wheelInsidePanel(page: Page, deltaY: number) {
  const panel = await panelBox(page);
  await page.evaluate(() => { document.documentElement.style.scrollBehavior = "auto"; });
  await page.mouse.move(panel.x + Math.min(48, panel.width / 3), panel.y + Math.min(220, panel.height - 40));
  const before = await page.evaluate(() => ({
    y: window.scrollY,
    top: document.querySelector("#job-panel .job-panel-scroll")!.scrollTop,
    results: document.querySelector(".results")!.getBoundingClientRect().top,
  }));
  await page.mouse.wheel(0, deltaY);
  const after = await page.evaluate(() => ({
    y: window.scrollY,
    top: document.querySelector("#job-panel .job-panel-scroll")!.scrollTop,
    results: document.querySelector(".results")!.getBoundingClientRect().top,
  }));
  expect(after.y).toBe(before.y);
  expect(Math.abs(after.results - before.results)).toBeLessThan(1);
  return { before, after };
}

test("live list → job-type filter → job page → apply link, newest first, both themes", async ({ page, context, request }, info) => {
  info.setTimeout(60_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.addInitScript(() => {
    (navigator as Navigator & { share?: (data: { title?: string; url?: string; text?: string }) => Promise<void> }).share = async (data) => {
      (window as unknown as { __shared?: { title?: string; url?: string; text?: string } }).__shared = data;
    };
  });
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "live-" + info.project.name);

  await page.goto("/jobs");
  const cards = page.locator(".cards > .card");
  await expect(cards).toHaveCount(20);
  await expect(cards.first()).toContainText("Software Engineering Intern");
  await expect(cards.first().locator(".chip.type")).toHaveText("Internship");
  await expect(page.getByRole("heading", { name: "Browse jobs" })).toBeVisible();
  await expect(page.locator(".notice")).toHaveCount(0);
  await expect(page.getByText("Showing 1–20 of 24")).toBeVisible();
  await expect(cards.nth(2).locator(".publication-date")).toHaveText("2026-11-04");
  await expect(cards.nth(3).locator(".publication-date")).toHaveText("2026-11-03");
  for (const hidden of ["US Only Engineer", "Sales Executive"]) await expect(page.locator(".cards")).not.toContainText(hidden);
  await capture(page, info, "live-01-list");

  await page.getByRole("link", { name: "Next", exact: true }).click();
  await expect(page).toHaveURL(/after=[0-9]+_9012&page=2$/);
  await expect(cards).toHaveCount(4);
  await expect(page.getByText("Showing 21–24 of 24")).toBeVisible();
  await expect(cards.nth(2).locator(".publication-date")).toHaveText("2026-10");
  await expect(cards.nth(3).locator(".publication-date")).toHaveText("2025");
  await expect(page.locator(".cards")).not.toContainText("(approximate)");
  const pageCard = cards.first();
  await pageCard.click();
  await expect(page.locator("#job-panel")).toBeVisible();
  await expect(page.getByText("Showing 21–24 of 24")).toBeVisible();
  expect(decodeURIComponent(new URL(page.url()).searchParams.get("from") ?? "")).toContain("page=2");
  await page.keyboard.press("Escape");
  await expect(page).toHaveURL(/after=[0-9]+_9012&page=2$/);
  await expect(page.locator("#job-panel")).toHaveCount(0);
  await expect(page.getByText("Showing 21–24 of 24")).toBeVisible();
  await expect(pageCard).toBeFocused();
  await page.getByRole("link", { name: "Previous", exact: true }).click();
  await expect(page).toHaveURL(/\/jobs$/);
  await expect(cards).toHaveCount(20);

  if (info.project.name === "mobile-360") {
    await expect(page.locator(".filters-rail")).toBeHidden();
    await page.locator(".filters-toggle-label").click();
  }
  await page.getByRole("radio", { name: "Internship", exact: true }).check();
  await expect(page).toHaveURL(/type=internship/);
  await expect(cards).toHaveCount(2);
  await expect(page.locator(".cards .chip.type")).toHaveText(["Internship", "Internship"]);
  await expect(page.locator(".filters-toggle-label")).toContainText(/Filters · on|Hide filters/);
  await capture(page, info, "live-02-internship");
  await page.getByRole("radio", { name: "Full-time", exact: true }).check();
  await expect(page).toHaveURL(/type=full-time/);
  await expect(cards).toHaveCount(18);
  await expect(page.locator(".cards")).not.toContainText("Intern");
  await page.getByRole("radio", { name: "Internship", exact: true }).check();
  await expect(cards).toHaveCount(2);

  await page.getByRole("link", { name: /Software Engineering Intern/ }).click();
  await expect(page).toHaveURL(/\/jobs\/9015\?from=%2Fjobs%3Ftype%3Dinternship$/);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Software Engineering Intern");
  await expect(page.locator(".detail dt:text-is('Job type') + dd")).toHaveText("Internship");
  const about = page.locator(".description");
  await expect(about.getByRole("heading", { name: "About the job" })).toBeVisible();
  await expect(about).toContainText("<script>alert('x')</script> <b>Not bold</b> & more");
  await expect(about.locator("script, b")).toHaveCount(0);
  await expect(about.locator("p")).toHaveCount(3);
  const apply = page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" });
  await expect(apply).toHaveAttribute("href", "https://example.com/jobs/acme-intern");
  await expect(apply).toHaveAttribute("target", "_blank");
  await expect(apply).toHaveAttribute("rel", "noopener noreferrer");
  const applyBox = await apply.boundingBox();
  const aboutBox = await about.boundingBox();
  expect(applyBox && aboutBox && applyBox.y < aboutBox.y).toBe(true);
  await expect(page.locator(".cards > .card")).toHaveCount(2);
  await expect(page.getByRole("radio", { name: "Internship", exact: true })).toBeChecked();
  await panelGeometry(page, info.project.name);
  const canonical = "http://127.0.0.1:4173/jobs/9015";
  await page.getByRole("button", { name: "Share", exact: true }).click();
  for (const name of ["WhatsApp", "LinkedIn", "X", "Facebook", "Telegram", "Email"]) {
    const href = await page.getByRole("link", { name, exact: true }).getAttribute("href");
    expect(href ?? "").toContain(encodeURIComponent(canonical));
    expect(href ?? "").not.toContain("example.com");
    expect(href ?? "").not.toContain("from=");
    expect(href ?? "").not.toContain("type=");
  }
  await expect(page.getByRole("link", { name: "Email", exact: true })).not.toHaveAttribute("target", "_blank");
  await page.getByRole("button", { name: "Copy link", exact: true }).click();
  const shareStatus = page.locator("#share-status");
  await expect(shareStatus).toHaveAttribute("role", "status");
  await expect(shareStatus).toHaveText(/Link copied|Select the link and copy it/);
  if ((await shareStatus.textContent()) === "Link copied") expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(canonical);
  else await expect(page.locator(".share-url")).toHaveValue(canonical);
  await page.getByRole("button", { name: "Phone share sheet" }).click();
  const shared = await page.evaluate(() => (window as unknown as { __shared: { url: string; title: string; text?: string } }).__shared);
  expect(shared.url).toBe(canonical);
  expect(shared.title).toBe("Software Engineering Intern — Acme Systems");
  expect(shared.text).toBeUndefined();
  await capture(page, info, "live-03-job-dark");
  if (info.project.name === "mobile-360") {
    await page.keyboard.press("Escape");
    await page.keyboard.press("Escape");
    await expect(page.locator("#job-panel")).toHaveCount(0);
    await page.getByRole("button", { name: "Light theme" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await page.getByRole("link", { name: /Software Engineering Intern/ }).click();
    await expect(page.locator("#job-panel .company")).toBeVisible();
  } else {
    await page.getByRole("button", { name: "Light theme" }).click();
    await expect(page).toHaveURL(/\/jobs\/9015/);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await expect(page.locator("#job-panel")).toBeVisible();
  }
  await panelGeometry(page, info.project.name);
  await capture(page, info, "live-04-job-light");
  await page.getByRole("link", { name: "Back to results" }).click();
  await expectInternshipList(page);
  await expect(cards).toHaveCount(2);
  const internCard = page.getByRole("link", { name: /Software Engineering Intern/ });
  await internCard.click();
  await expect(page.locator("#job-panel")).toBeVisible();
  await page.keyboard.press("Escape");
  await expectInternshipList(page);
  await expect(page.locator("#job-panel")).toHaveCount(0);
  await expect(internCard).toBeFocused();
  await internCard.click();
  await expect(page).toHaveURL(/\/jobs\/9015\?from=/);
  await expect(page.locator("#job-panel")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Software Engineering Intern");
  await page.goBack({ waitUntil: "commit" });
  await expectInternshipList(page);
  await expect(page.locator("#job-panel")).toHaveCount(0);
  await capture(page, info, "live-05-list-light");

  await page.goto("/jobs/9004");
  await expect(page.locator("#job-panel")).toBeVisible();
  if (info.project.name === "mobile-360") await expect(page.locator(".cards > .card").first()).toBeAttached();
  else await expect(page.locator(".cards > .card").first()).toBeVisible();
  await expect(page.locator(".detail dt").filter({ hasText: /^Job type$/ })).toHaveCount(0);
  await expect(page.locator(".description p")).toHaveText("The employer gives no description here. Open the job on the employer's site to read more.");
  await page.goto("/jobs/9001");
  await expect(page.getByText("The rest of the description is on the company site.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" })).toHaveAttribute("href", "https://example.com/jobs/paypal");
  for (const id of ["9010", "9011", "9012"]) {
    await page.goto("/jobs/" + id);
    await expect(page.getByText("This preview doesn't have a verified employer link for this job.")).toBeVisible();
  }
  const gone = await page.goto("/jobs/9025");
  expect(gone?.status()).toBe(404);
  await expect(page.getByRole("heading", { name: "Job not found" })).toBeVisible();
  await expect(page.getByText("This job isn't open any more, or the link is out of date.")).toBeVisible();
  expect(errors).toEqual([]);
});

test("direct visit traps mobile focus, keeps Apply visible beside Share, and accepts only a list return", async ({ page, context, request }, info) => {
  info.setTimeout(60_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "panel-" + info.project.name);
  const listFrom = "/jobs?q=paypal&type=internship&page=2&not=a-filter";
  await page.goto("/jobs/9001?from=" + encodeURIComponent(listFrom));
  await expect(page.locator("[data-panel-close]")).toHaveAttribute("href", "/jobs?q=paypal&type=internship&page=2");
  if (info.project.name === "mobile-360") {
    await expect(page.locator("#job-panel")).toBeFocused();
    await expect(page.locator("header")).toHaveAttribute("inert", "");
    await expect(page.locator("footer")).toHaveAttribute("inert", "");
    const back = page.getByRole("link", { name: "Back to results", exact: true });
    await page.keyboard.press("Tab");
    await expect(back).toBeFocused();
    await page.keyboard.press("Shift+Tab");
    expect(await page.evaluate(() => document.getElementById("job-panel")?.contains(document.activeElement) ?? false)).toBe(true);
    await page.keyboard.press("Tab");
    await expect(back).toBeFocused();
  }
  const apply = page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" });
  const shareButton = page.getByRole("button", { name: "Share", exact: true });
  await shareButton.click();
  await expect(apply).toBeVisible();
  const shareBox = await shareButton.boundingBox();
  const menuBox = await page.locator(".share-menu[open] > div").boundingBox();
  expect(shareBox !== null && menuBox !== null && menuBox.y >= shareBox.y && menuBox.x >= 0 && menuBox.x + menuBox.width <= (page.viewportSize()?.width ?? 0)).toBe(true);
  await capture(page, info, "panel-share-apply-dark");
  if (info.project.name === "mobile-360") {
    await page.keyboard.press("Escape");
    await page.keyboard.press("Escape");
    await expect(page.locator("#job-panel")).toHaveCount(0);
    const stored = page.waitForResponse((response) => new URL(response.url()).pathname === "/theme" && response.request().method() === "POST");
    await page.getByRole("button", { name: "Light theme" }).click();
    expect((await stored).status()).toBe(204);
    await page.goto("/jobs/9001?from=" + encodeURIComponent(listFrom));
    await expect(page.locator("#job-panel")).toBeFocused();
  } else {
    await page.getByRole("button", { name: "Light theme" }).click();
    await expect(page.locator("#job-panel")).toBeVisible();
  }
  await page.getByRole("button", { name: "Share", exact: true }).click();
  await expect(apply).toBeInViewport();
  await capture(page, info, "panel-share-apply-light");
  await page.goto("/jobs/9001?from=/profile");
  await expect(page.locator("[data-panel-close]")).toHaveAttribute("href", "/jobs");
  expect(errors).toEqual([]);
});

test("the divider resizes the detail and the description scrolls inside the panel", async ({ page, context, request }, info) => {
  info.setTimeout(90_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "resize-" + info.project.name);
  const split = page.getByRole("separator", { name: "Resize job detail" });

  if (info.project.name === "mobile-360") {
    await page.goto("/jobs/9001");
    await expect(page.locator("#job-panel")).toBeFocused();
    await expect(split).toHaveCount(0);
    const sheet = await panelBox(page);
    expect(sheet.x).toBeLessThanOrEqual(1);
    expect(sheet.y).toBeLessThanOrEqual(1);
    expect(sheet.width).toBeGreaterThanOrEqual(350);
    expect(sheet.height).toBeGreaterThanOrEqual(800);
    await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = 0; });
    const above = await wheelInsidePanel(page, -240);
    expect(above.after.top).toBe(0);
    const moved = await wheelInsidePanel(page, 280);
    expect(moved.after.top).toBeGreaterThan(moved.before.top + 40);
    await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = el.scrollHeight; });
    const end = await wheelInsidePanel(page, 400);
    expect(end.before.top).toBeGreaterThan(200);
    expect(end.after.top).toBe(end.before.top);
    await capture(page, info, "live-08-resize-sheet");
    await page.keyboard.press("Escape");
    await expect(page.locator("#job-panel")).toHaveCount(0);
    expect(errors).toEqual([]);
    return;
  }

  await page.goto("/jobs");
  const card = page.locator(".cards > .card").first();
  await card.click();
  await expect(split).toBeVisible();
  await split.focus();
  await page.keyboard.press("Escape");
  await expect(page.locator("#job-panel")).toHaveCount(0);
  await expect(split).toHaveCount(0);
  await expect(card).toBeFocused();

  await page.goto("/jobs/9001");
  await expect(page.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
  await expect(page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" })).toBeVisible();
  await expect(split).toBeVisible();
  const initial = await panelBox(page);
  await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = 0; });
  const top = await wheelInsidePanel(page, -300);
  expect(top.after.top).toBe(0);
  const middle = await wheelInsidePanel(page, 320);
  expect(middle.after.top).toBeGreaterThan(middle.before.top + 40);
  await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = el.scrollHeight; });
  const bottom = await wheelInsidePanel(page, 480);
  expect(bottom.before.top).toBeGreaterThan(200);
  expect(bottom.after.top).toBe(bottom.before.top);

  await dragDivider(page, -150);
  const wider = await panelBox(page);
  expect(wider.width).toBeGreaterThan(initial.width + 100);
  expect(Number(await split.getAttribute("aria-valuenow"))).toBe(Math.round(wider.width));
  const wideList = await page.locator(".cards").boundingBox();
  expect(wideList).not.toBeNull();
  expect(wideList!.width).toBeGreaterThan(180);
  expect(wideList!.x + wideList!.width).toBeLessThanOrEqual(wider.x + 2);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  await capture(page, info, "live-06-resize-wide");
  await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = 0; });
  const wideTop = await wheelInsidePanel(page, -200);
  expect(wideTop.after.top).toBe(0);
  await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = el.scrollHeight; });
  const wideEnd = await wheelInsidePanel(page, 400);
  expect(wideEnd.after.top).toBe(wideEnd.before.top);
  expect(wideEnd.after.y).toBe(wideTop.after.y);

  await dragDivider(page, 220);
  const narrower = await panelBox(page);
  expect(narrower.width).toBeLessThan(wider.width - 120);
  expect(narrower.width).toBeGreaterThanOrEqual(480);
  expect(Number(await split.getAttribute("aria-valuenow"))).toBe(Math.round(narrower.width));
  const narrowList = await page.locator(".browse").boundingBox();
  expect(narrowList).not.toBeNull();
  expect(narrowList!.width).toBeGreaterThan(500);
  expect(narrowList!.x + narrowList!.width).toBeLessThanOrEqual(narrower.x + 2);
  await capture(page, info, "live-07-resize-narrow");
  await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = 40; });
  const afterDrag = await wheelInsidePanel(page, 200);
  expect(afterDrag.after.top).toBeGreaterThan(afterDrag.before.top + 40);
  expect(afterDrag.after.y).toBe(afterDrag.before.y);

  await split.focus();
  const keyed = await panelBox(page);
  await page.keyboard.press("ArrowLeft");
  const keyedWider = await panelBox(page);
  expect(keyedWider.width).toBeGreaterThan(keyed.width + 16);
  expect(Math.abs(Number(await split.getAttribute("aria-valuenow")) - Math.round(keyedWider.width))).toBeLessThanOrEqual(1);
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  const keyedNarrower = await panelBox(page);
  expect(keyedNarrower.width).toBe(Math.max(480, keyedWider.width - 48));
  expect(Math.abs(Number(await split.getAttribute("aria-valuenow")) - Math.round(keyedNarrower.width))).toBeLessThanOrEqual(1);
  await expect(split).toBeFocused();

  await page.setViewportSize({ width: 899, height: 900 });
  await expect(split).toHaveCount(0);
  await expect(page.locator("#job-panel")).toBeFocused();
  const phone = await panelBox(page);
  expect(phone.x).toBeLessThanOrEqual(1);
  expect(phone.width).toBeGreaterThanOrEqual(899);
  expect(phone.height).toBeGreaterThanOrEqual(800);
  await page.locator("#job-panel .job-panel-scroll").evaluate((el) => { el.scrollTop = 0; });
  const phoneTop = await wheelInsidePanel(page, -200);
  expect(phoneTop.after.top).toBe(0);
  expect(phoneTop.after.y).toBe(phoneTop.before.y);
  const phoneMoved = await wheelInsidePanel(page, 240);
  expect(phoneMoved.after.top).toBeGreaterThan(phoneMoved.before.top + 40);
  expect(phoneMoved.after.y).toBe(phoneMoved.before.y);

  await page.setViewportSize({ width: 900, height: 900 });
  await expect(split).toBeVisible();
  const fitted = await panelBox(page);
  const list = await page.locator(".browse").boundingBox();
  expect(list).not.toBeNull();
  expect(list!.width).toBeGreaterThanOrEqual(320);
  expect(fitted.width).toBeGreaterThanOrEqual(480);
  expect(list!.x + list!.width).toBeLessThanOrEqual(fitted.x + 2);
  expect(fitted.x + fitted.width).toBeLessThanOrEqual(900);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  await split.focus();
  await page.keyboard.press("End");
  const at900 = await panelBox(page);
  await page.keyboard.press("ArrowRight");
  const nudged = await panelBox(page);
  expect(nudged.width).toBeLessThan(at900.width - 8);
  expect(Math.abs(Number(await split.getAttribute("aria-valuenow")) - Math.round(nudged.width))).toBeLessThanOrEqual(1);
  await capture(page, info, "live-09-resize-900");
  await page.keyboard.press("Escape");
  await expect(page.locator("#job-panel")).toHaveCount(0);
  await expect(split).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("missing description keeps Apply and job facts in both themes", async ({ page, context, request }, info) => {
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "note-" + info.project.name);
  for (const theme of ["dark", "light"]) {
    if (theme === "light") {
      await page.goto("/jobs");
      const stored = page.waitForResponse(r => new URL(r.url()).pathname === "/theme" && r.request().method() === "POST");
      await page.getByRole("button", { name: "Light theme" }).click();
      expect((await stored).status()).toBe(204);
    }
    await page.goto("/jobs/9004");
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    const link = page.locator(".description a");
    await expect(link).toHaveAttribute("href", "https://example.com/jobs/blackrock");
    await expect(page.locator("#job-panel")).toContainText("Mumbai");
    await link.scrollIntoViewIfNeeded();
    await expect(link).toBeInViewport();
    await capture(page, info, "no-description-" + theme);
  }
});
