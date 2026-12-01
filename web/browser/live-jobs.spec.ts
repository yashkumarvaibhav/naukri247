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
  const box = await page.locator("#job-panel").boundingBox();
  expect(box).not.toBeNull();
  if (project === "mobile-360") {
    expect(box!.x).toBeLessThanOrEqual(1);
    expect(box!.y).toBeLessThanOrEqual(1);
    expect(box!.width).toBeGreaterThanOrEqual(350);
    expect(box!.height).toBeGreaterThanOrEqual(800);
    return;
  }
  expect(box!.width).toBeLessThan(520);
  expect(box!.x).toBeGreaterThan(600);
  const cards = await page.locator(".cards").boundingBox();
  expect(cards).not.toBeNull();
  expect(cards!.x + cards!.width).toBeLessThanOrEqual(box!.x + 2);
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
  await expect(page.locator(".lede")).toContainText("Live jobs from company career sites, newest first.");
  await expect(page.locator(".notice")).toHaveCount(0);
  await expect(page.getByText("Showing 1–20 of 24")).toBeVisible();
  for (const hidden of ["US Only Engineer", "Sales Executive"]) await expect(page.locator(".cards")).not.toContainText(hidden);
  await capture(page, info, "live-01-list");

  await page.getByRole("link", { name: "Next", exact: true }).click();
  await expect(page).toHaveURL(/after=[0-9]+_9013&page=2$/);
  await expect(cards).toHaveCount(4);
  await expect(page.getByText("Showing 21–24 of 24")).toBeVisible();
  const pageCard = cards.first();
  await pageCard.click();
  await expect(page.locator("#job-panel")).toBeVisible();
  await expect(page.getByText("Showing 21–24 of 24")).toBeVisible();
  expect(decodeURIComponent(new URL(page.url()).searchParams.get("from") ?? "")).toContain("page=2");
  await page.keyboard.press("Escape");
  await expect(page).toHaveURL(/after=[0-9]+_9013&page=2$/);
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
  await expect(page.locator(".detail dd").filter({ hasText: /^Internship$/ })).toHaveCount(1);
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
    await expect(page.locator("#job-panel")).toBeVisible();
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
  await page.goForward({ waitUntil: "commit" });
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
  await expect(page.locator(".detail dd").filter({ hasText: /^Not stated$/ })).toHaveCount(1);
  await expect(page.getByText("This posting has no description here. The company site has the details.")).toBeVisible();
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
    await page.keyboard.press("Tab");
    await expect(page.locator("[data-panel-close]")).toBeFocused();
    await page.keyboard.press("Shift+Tab");
    expect(await page.evaluate(() => document.getElementById("job-panel")?.contains(document.activeElement) ?? false)).toBe(true);
    await page.keyboard.press("Tab");
    await expect(page.locator("[data-panel-close]")).toBeFocused();
  }
  const apply = page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" });
  await page.getByRole("button", { name: "Share", exact: true }).click();
  await expect(apply).toBeInViewport();
  const applyBox = await apply.boundingBox();
  const menuBox = await page.locator(".share-menu[open] > div").boundingBox();
  expect(applyBox !== null && menuBox !== null && applyBox.y + applyBox.height <= menuBox.y + 2).toBe(true);
  await capture(page, info, "panel-share-apply-dark");
  if (info.project.name === "mobile-360") {
    await page.keyboard.press("Escape");
    await page.keyboard.press("Escape");
    await expect(page.locator("#job-panel")).toHaveCount(0);
    await page.getByRole("button", { name: "Light theme" }).click();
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
