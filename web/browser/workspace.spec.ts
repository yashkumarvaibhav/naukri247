import type { Page, TestInfo } from "@playwright/test";
import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Workspace needs the connected job and account fixtures");

const panel = (page: Page) => page.locator("#job-panel");
const profile = (page: Page) => page.locator("#profile-panel");
const cards = (page: Page) => page.locator(".cards a.card");
const openedProfile = (page: Page) => page.locator("#open-profile");

async function openJob(page: Page, index = 0): Promise<void> {
  await cards(page).nth(index).click();
  await expect(panel(page).locator(".detail")).toBeVisible();
}

async function openProfile(page: Page): Promise<void> {
  if (page.viewportSize()!.width < 900 && await panel(page).isVisible()) {
    await panel(page).getByRole("button", { name: "Profile", exact: true }).click();
  } else {
    await openedProfile(page).click();
  }
  await expect(profile(page).locator("#profile-identity-name")).toHaveText("Browse Fixture");
}

async function captureTheme(page: Page, theme: "dark" | "light"): Promise<void> {
  if (await page.locator("html").getAttribute("data-theme") === theme) return;
  if (page.viewportSize()!.width < 900) {
    await page.evaluate((mode) => { document.documentElement.dataset.theme = mode; }, theme);
    return;
  }
  const mode = theme === "light" ? "Light theme" : "Dark theme";
  await page.getByRole("button", { name: mode, exact: true }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
}

async function fit(page: Page, info: TestInfo, label: string): Promise<void> {
  const offenders = await page.evaluate(() => Array.from(document.querySelectorAll<HTMLElement>(
    "html, body, #content, .jobs-shell, .browse, .results, .filters, .job-panel, .job-panel-scroll, .profile-panel, .profile-app, .profile-editor-dialog, .profile-sections",
  )).filter((node) => node.clientWidth > 0 && node.scrollWidth > node.clientWidth + 1).map((node) => node.id || node.className));
  expect(offenders, label).toEqual([]);
  const path = info.outputPath(`panel-03g-${label}-${page.viewportSize()!.width}.png`);
  await page.screenshot({ path, animations: "disabled" });
  await info.attach(label, { path, contentType: "image/png" });
}

test.beforeEach(async ({ page, request }, info) => {
  info.setTimeout(90_000);
  await isolatedSession(page, request, "workspace-" + info.project.name);
  await page.goto("/jobs");
});

test("card opens or replaces detail, focuses the heading and keeps context", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 900 });
  await openProfile(page);
  await openJob(page);
  await expect(panel(page).locator("h1")).toBeFocused();
  const title = (await panel(page).locator("h1").textContent())?.trim() ?? "";
  await expect(page.getByRole("dialog", { name: title, exact: true })).toBeVisible();
  await openJob(page, 1);
  await expect(panel(page).locator("h1")).toBeFocused();
  await expect(profile(page)).toBeVisible();
  await expect(panel(page)).toHaveCount(1);
  expect(new URL(page.url()).searchParams.get("pane")).toBe("profile");
});

test("pager and j/k select the same card on the results page", async ({ page }) => {
  await openJob(page);
  await page.keyboard.press("j");
  await expect(panel(page).locator(".job-step-count")).toHaveText("2 of 20");
  await expect(cards(page).nth(1)).toHaveAttribute("aria-current", "page");
  await page.keyboard.press("k");
  await expect(panel(page).locator(".job-step-count")).toHaveText("1 of 20");
  await expect(cards(page).nth(0)).toHaveAttribute("aria-current", "page");
});

test("detail close and focused Escape remove only detail and replace the URL", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 900 });
  await openProfile(page);
  await openJob(page);
  const account = page.locator(".account-menu summary");
  await account.click();
  await page.keyboard.press("Escape");
  await expect(account).toBeFocused();
  await expect(panel(page)).toBeVisible();
  await panel(page).locator("h1").focus();
  await page.keyboard.press("j");
  const historySize = await page.evaluate(() => history.length);
  await panel(page).getByRole("button", { name: "Close job", exact: true }).click();
  await expect(panel(page)).toHaveCount(0);
  await expect(profile(page)).toBeVisible();
  await expect(page).toHaveURL(/\/jobs\?pane=profile$/);
  expect(await page.evaluate(() => history.length)).toBe(historySize);
  await openJob(page);
  await page.keyboard.press("Escape");
  await expect(panel(page)).toHaveCount(0);
  await expect(profile(page)).toBeVisible();
});

test("Profile uses two, one or zero side panels and restores the URL on reload", async ({ page }, info) => {
  const identity = await (await page.request.get("/api/auth/me")).json() as { csrf: string };
  const current = await (await page.request.get("/api/profile")).json();
  const populated = {
    ...current.profile,
    basics: { ...current.profile.basics, headline: "Platform engineering student", city: "Delhi NCR" },
    summary: "I build reliable services and enjoy making infrastructure easier for developers to use.",
    education: [{ institute: "Example Institute of Technology", degree: "BTech", start: "2023-08" }],
    experience: [{ company: "Example Research Lab", role: "Software engineer", type: "internship", start: "2025-06", end: "2025-08", bullets: ["Built a data quality dashboard with reusable checks and documented the handoff. Added a scheduled workflow to alert the team when a daily dataset needed attention."] }],
    projects: [{ title: "Service Monitor", oneLiner: "A lightweight health dashboard for small teams." }],
  };
  const headers = { origin: "http://127.0.0.1:4173", "x-csrf-token": identity.csrf };
  expect((await page.request.put("/api/profile", { data: { version: current.version, profile: populated }, headers })).ok()).toBe(true);
  const widths = info.project.name === "mobile-360" ? [360] : [1920, 1440, 1280];
  for (const width of widths) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/jobs");
    await openJob(page);
    for (const theme of ["dark", "light"] as const) {
      await captureTheme(page, theme);
      await fit(page, info, "detail-" + theme);
    }
    await openProfile(page);
    await expect(page).toHaveURL(/pane=profile/);
    if (width >= 1500) {
      await expect(panel(page)).toBeVisible();
      await expect(page.locator(".filters-rail")).toBeHidden();
      const job = (await panel(page).boundingBox())!, context = (await profile(page).boundingBox())!;
      expect(job.x + job.width).toBeLessThan(context.x);
      expect(job.y).toBe(context.y);
    } else {
      await expect(panel(page)).toBeHidden();
      await expect(profile(page).getByRole("button", { name: /Back to job/ })).toBeVisible();
      if (width < 900) expect((await profile(page).boundingBox())!.width).toBe(width);
    }
    for (const theme of ["dark", "light"] as const) {
      await captureTheme(page, theme);
      await fit(page, info, "context-" + theme);
    }
    await page.reload();
    await expect(profile(page)).toBeVisible();
    if (width >= 1500) await expect(panel(page)).toBeVisible();
    else {
      await profile(page).getByRole("button", { name: /Back to job/ }).click();
      await expect(panel(page)).toBeVisible();
    }
  }
});

test("closing Profile reveals the loaded job without requesting it again", async ({ page }) => {
  await openJob(page);
  const job = new URL(page.url()).pathname;
  await openProfile(page);
  const detailRequests: string[] = [];
  page.on("request", (req) => { if (new URL(req.url()).pathname === job) detailRequests.push(req.url()); });
  const historySize = await page.evaluate(() => history.length);
  await page.keyboard.press("Escape");
  await expect(profile(page)).toHaveCount(0);
  await expect(panel(page)).toBeVisible();
  await expect(panel(page).locator("h1")).toBeFocused();
  expect(await page.evaluate(() => history.length)).toBe(historySize);
  expect(detailRequests).toEqual([]);
  await openProfile(page);
  await profile(page).getByRole("button", { name: "Close", exact: true }).click();
  await expect(profile(page)).toHaveCount(0);
  await expect(panel(page)).toBeVisible();
});

test("expand and restore the previous panes and resize geometry", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 900 });
  await openJob(page);
  await openProfile(page);
  const before = await panel(page).boundingBox();
  for (const [label, target, other] of [["job", panel(page), profile(page)], ["profile", profile(page), panel(page)]] as const) {
    await target.getByRole("button", { name: "Expand " + label, exact: true }).click();
    await expect(other).toBeHidden();
    await expect(page.locator(".browse")).toBeHidden();
    await expect(page).toHaveURL(/layout=(detail|profile)/);
    await target.getByRole("button", { name: "Restore panels" }).click();
    await expect(other).toBeVisible();
    await expect(page.locator(".browse")).toBeVisible();
    expect(await panel(page).boundingBox()).toEqual(before);
  }
  await page.setViewportSize({ width: 1499, height: 900 });
  await expect(page.locator(".jobs-shell")).toHaveAttribute("data-slots", "1");
  await page.setViewportSize({ width: 899, height: 900 });
  await expect(page.locator(".jobs-shell")).toHaveAttribute("data-slots", "0");
  await expect(page.getByRole("button", { name: /Expand (job|profile)/ })).toHaveCount(0);
});

test("new-tab control opens a standalone job without the results or Profile slot", async ({ page }) => {
  await openJob(page);
  const opened = page.waitForEvent("popup");
  await panel(page).getByRole("link", { name: "Open job in new tab" }).click();
  const tab = await opened;
  await expect(tab).toHaveURL(/layout=job/);
  await expect(panel(tab).locator(".detail")).toBeVisible();
  await expect(tab.locator(".browse, #profile-panel")).toHaveCount(0);
  await tab.close();
});

test("filters and paging update the list in place and keep or close an excluded job", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await openJob(page);
  const job = new URL(page.url()).pathname;
  const documents: string[] = [];
  page.on("request", (request) => { if (request.resourceType() === "document") documents.push(request.url()); });
  await page.getByRole("radio", { name: "Internship", exact: true }).check();
  await expect(cards(page)).toHaveCount(2);
  await expect(panel(page).locator("[data-outside-results]")).toHaveCount(0);
  await page.getByRole("radio", { name: "Full-time", exact: true }).check();
  await expect(panel(page).getByText("This job is not in these results.")).toBeVisible();
  expect(new URL(page.url()).pathname).toBe(job);
  await panel(page).getByRole("button", { name: "Keep open" }).click();
  await expect(panel(page).locator(".detail")).toBeVisible();
  await page.getByRole("radio", { name: "Any type", exact: true }).check();
  await expect(cards(page)).toHaveCount(20);
  await page.getByRole("link", { name: "Next", exact: true }).click();
  await expect(cards(page)).toHaveCount(4);
  await expect(panel(page).getByText("This job is not in these results.")).toBeVisible();
  await panel(page).getByRole("link", { name: "Close job" }).click();
  await expect(panel(page)).toHaveCount(0);
  await expect(page).toHaveURL(/page=2/);
  expect(documents).toEqual([]);
});

test("sign-out from another tab clears list, job and profile", async ({ page, context }) => {
  await openJob(page);
  await openProfile(page);
  const other = await context.newPage();
  try {
    await other.goto("/jobs");
    await other.locator(".account-menu summary").click();
    await other.getByRole("button", { name: "Sign out", exact: true }).click({ noWaitAfter: true });
    await expect(page).toHaveURL(/\/signin(?:\?|$)/);
    await expect(page.locator(".cards, #job-panel, #profile-panel")).toHaveCount(0);
  } finally {
    await other.close();
  }
});

test("filters collapse independently and the session remembers the choice", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.locator(".filters-toggle-label").click();
  await expect(page.locator(".filters-rail")).toBeHidden();
  await expect(cards(page).first()).toBeVisible();
  await page.reload();
  await expect(page.locator(".filters-rail")).toBeHidden();
  await openJob(page);
  await panel(page).getByRole("button", { name: "Close job", exact: true }).click();
  await expect(page.locator(".filters-rail")).toBeHidden();
  await page.locator(".filters-toggle-label").click();
  await expect(page.locator(".filters-rail")).toBeVisible();
});

test("a section editor opens in a dialog and saves through the existing CSRF endpoint", async ({ page }, info) => {
  const identity = await (await page.request.get("/api/auth/me")).json() as { csrf: string };
  const current = await (await page.request.get("/api/profile")).json();
  const seeded = { ...current.profile, experience: [{ company: "Example Lab", role: "Engineer", type: "internship", start: "2025-06" }] };
  const headers = { origin: "http://127.0.0.1:4173", "x-csrf-token": identity.csrf };
  expect((await page.request.put("/api/profile", { data: { version: current.version, profile: seeded }, headers })).ok()).toBe(true);
  await openProfile(page);
  await profile(page).getByRole("button", { name: "Edit experience", exact: true }).click();
  const editor = profile(page).getByRole("dialog", { name: "Edit experience" });
  await expect(editor.getByLabel("Company", { exact: true })).toHaveValue("Example Lab");
  await editor.getByLabel("Company", { exact: true }).fill("Updated Lab");
  const save = page.waitForRequest((request) => request.method() === "PUT" && new URL(request.url()).pathname === "/api/profile");
  await editor.getByRole("button", { name: "Save profile", exact: true }).click();
  expect((await save).headers()["x-csrf-token"]).toBeTruthy();
  await expect(profile(page).getByText("Updated Lab", { exact: true })).toBeVisible();
  await expect(editor).toHaveCount(0);
  await profile(page).getByRole("button", { name: "Add experience", exact: true }).click();
  const add = profile(page).getByRole("dialog", { name: "Add experience" });
  await expect(add).toBeVisible();
  await expect(add.getByLabel("Company", { exact: true })).toHaveValue("");
  await expect(add.getByLabel("Company", { exact: true })).toBeFocused();
  await fit(page, info, "section-dialog");
  page.once("dialog", (confirmation) => { void confirmation.accept(); });
  await page.keyboard.press("Escape");
  await expect(profile(page).getByRole("dialog")).toHaveCount(0);
  const returned = profile(page).getByRole("button", { name: "Edit profile", exact: true });
  await expect(returned).toBeFocused();
  await expect(returned).toHaveCSS("outline-width", "2px");
});

test("long employer and job names wrap while missing facts stay out of the strip", async ({ page }, info) => {
  const title = "Senior infrastructure, developer tooling and distributed payments platform engineering specialist";
  const employer = "International Research and Production Systems Engineering Cooperative";
  await page.route((url) => url.pathname === "/jobs/9010", async (route) => {
    const response = await route.fetch();
    const html = await response.text();
    const titleMatch = /id="job-panel-title">([^<]+)</.exec(html)?.[1];
    const companyMatch = /<p class="company">([^<]+)</.exec(html)?.[1];
    if (!titleMatch || !companyMatch) { await route.fulfill({ response }); return; }
    await route.fulfill({ response, body: html.replaceAll(titleMatch, title).replaceAll(companyMatch, employer) });
  });
  const widths = info.project.name === "mobile-360" ? [360] : [1280, 1440, 1920];
  for (const width of widths) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/jobs/9010");
    await expect(panel(page).locator("h1")).toHaveText(title);
    await expect(panel(page).locator(".company")).toHaveText(employer);
    await expect(panel(page).locator(".job-facts dt").filter({ hasText: /^Pay$/ })).toHaveCount(0);
    for (const theme of ["dark", "light"] as const) {
      await captureTheme(page, theme);
      await fit(page, info, "long-job-" + theme);
    }
  }
});
