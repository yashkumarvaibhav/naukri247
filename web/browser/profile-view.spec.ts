import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Locator, Page, Route, TestInfo } from "@playwright/test";

const ACTION_MS = 15_000;

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1", "Requires isolated connected API");

const skill = (name: string, group = "languages") => ({ name, custom: false, group, level: "", years: null });
const PROFILE = {
  basics: {
    name: "Layout Example",
    headline: "Firmware and backend student",
    city: "Delhi NCR",
    contactEmail: "layout@example.test",
    phone: "+91 90000 00000",
    links: [{ label: "GitHub", url: "https://github.com/layout-example" }, { label: "LeetCode", url: "https://leetcode.com/u/layout-example" }],
  },
  summary: "Synthetic profile for the saved view.",
  education: [{ institute: "Synthetic Institute of Technology", degree: "BTech", branch: "Electronics and Communication", start: "2023-08", end: "2027-06", expectedGraduation: true, grade: "8.7/10", coursework: ["Digital design", "Operating systems"] }],
  experience: [{ company: "Example Devices", role: "Firmware intern", type: "internship", start: "2026-05", end: "2026-07", location: "Bengaluru", workMode: "hybrid", skills: [skill("Python")], bullets: ["Built a sensor simulator"] }],
  projects: [{ title: "Sensor Sandbox", oneLiner: "Simulates connected sensors for testing.", role: "Developer", teamSize: 1, start: "2025-01", end: "2025-04", links: [{ label: "Code", url: "https://github.com/layout-example/sandbox" }], skills: [skill("Go")], bullets: ["Designed the device emulator"] }],
  skills: [skill("Python"), skill("Go"), skill("JavaScript"), skill("PostgreSQL", "databases"), skill("Kubernetes", "cloud_devops")],
  achievements: [{ title: "Synthetic hackathon winner", issuer: "Example Club", date: "2025-03-01", description: "Created for CI evidence only" }],
  preferences: { jobTypes: ["internship"], workModes: ["remote", "hybrid"], locations: ["Delhi NCR"], remoteIndia: true },
};

async function expectSavedStacks(scope: Locator, sideBySide: boolean): Promise<void> {
  const main = scope.locator(".profile-saved-section[data-weight=main]").first();
  const support = scope.locator(".profile-saved-section[data-weight=support]").first();
  const nextMain = scope.locator(".profile-saved-section[data-weight=main]").nth(1);
  await expect(main).toBeVisible();
  await expect(support).toBeVisible();
  const mainBox = (await main.boundingBox())!;
  const supportBox = (await support.boundingBox())!;
  const card = (await scope.locator(".profile-empty-card").boundingBox())!;
  expect(mainBox && supportBox && card).toBeTruthy();
  if (sideBySide) {
    expect(Math.abs(mainBox.y - supportBox.y)).toBeLessThanOrEqual(2);
    expect(supportBox.x).toBeGreaterThanOrEqual(mainBox.x + mainBox.width - 1);
    const nextBox = (await nextMain.boundingBox())!;
    expect(Math.abs(nextBox.x - mainBox.x)).toBeLessThanOrEqual(2);
    expect(nextBox.y).toBeGreaterThan(mainBox.y + 8);
  } else {
    expect(supportBox.y).toBeGreaterThanOrEqual(mainBox.y + mainBox.height - 1);
    expect(Math.abs(supportBox.x - mainBox.x)).toBeLessThanOrEqual(2);
  }
  expect(card.y).toBeGreaterThan(Math.max(mainBox.y + mainBox.height, supportBox.y + supportBox.height) - 1);
  expect(Math.abs(card.x - mainBox.x)).toBeLessThanOrEqual(2);
  if (sideBySide) expect(card.width).toBeGreaterThan(mainBox.width + supportBox.width - 8);
}

async function revealInPanel(page: Page, field: string): Promise<void> {
  const input = page.locator("#profile-panel").getByLabel(field, { exact: true });
  await expect(input, `revealInPanel ${field}`).toBeVisible({ timeout: ACTION_MS });
  const placed = await input.evaluate((el) => {
    document.documentElement.style.scrollBehavior = "auto";
    const scroller = el.closest(".profile-app");
    if (!(scroller instanceof HTMLElement)) return "scroller-missing";
    scroller.style.scrollBehavior = "auto";
    const top = el.getBoundingClientRect().top - scroller.getBoundingClientRect().top + scroller.scrollTop;
    scroller.scrollTop = Math.max(0, top - scroller.clientHeight / 3);
    return "ok";
  });
  expect(placed, `revealInPanel ${field}`).toBe("ok");
}

async function holdMethod(page: Page, pathname: string, method: string | null): Promise<{ release: () => void; stop: () => Promise<void> }> {
  let release!: () => void;
  const held = new Promise<void>((resolve) => { release = () => resolve(); });
  const matches = (url: URL) => url.pathname === pathname;
  const handler = async (route: Route) => {
    try {
      if (method !== null && route.request().method() !== method) {
        await route.fallback();
        return;
      }
      await held;
      await route.fallback();
    } catch (error) {
      await route.abort("failed").catch(() => undefined);
      throw error;
    }
  };
  await page.route(matches, handler);
  let stopped = false;
  return {
    release,
    stop: async () => {
      release();
      if (stopped) return;
      stopped = true;
      await page.unroute(matches, handler);
    },
  };
}

async function shot(page: Page, info: TestInfo, label: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  const panelOpen = await page.locator("#profile-panel").count();
  if (panelOpen === 0) await page.evaluate(() => scrollTo(0, 0));
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  const path = info.outputPath(`profile-view-${label}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: panelOpen === 0 });
  await info.attach(label, { path, contentType: "image/png" });
}

async function finishWithin(label: string, work: Promise<unknown>): Promise<void> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const guarded = work.then(() => undefined, (error: unknown) => error);
  const limit = new Promise<unknown>((resolve) => {
    timer = setTimeout(() => resolve(new Error(`${label} did not finish within ${ACTION_MS}ms`)), ACTION_MS);
  });
  try {
    const result = await Promise.race([guarded, limit]);
    if (result instanceof Error) throw result;
  } finally {
    if (timer) clearTimeout(timer);
  }
}

async function answerConfirm(page: Page, action: () => Promise<void>, accept: boolean): Promise<void> {
  const dialogPromise = page.waitForEvent("dialog", { timeout: 8_000 }).then(async (dialog) => {
    const type = dialog.type();
    await (accept ? dialog.accept() : dialog.dismiss());
    return type;
  });
  const acted = action().then(() => undefined, (error: unknown) => error);
  let type: string;
  try {
    type = await dialogPromise;
  } catch (error) {
    const detail = error instanceof Error ? error.message : String(error);
    const actionError = await acted;
    const actionDetail = actionError instanceof Error ? ` Action: ${actionError.message}` : "";
    throw new Error(`confirm dialog did not open on ${page.url()}: ${detail}.${actionDetail}`);
  }
  expect(type, `confirm dialog on ${page.url()}`).toBe("confirm");
  const actionError = await acted;
  if (actionError instanceof Error) throw actionError;
}

async function theme(page: Page, value: "dark" | "light", ready: () => Promise<void>): Promise<void> {
  if (await page.locator("html").getAttribute("data-theme") !== value) {
    await page.getByRole("button", { name: /theme/i }).click();
    await ready();
  }
  await expect(page.locator("html")).toHaveAttribute("data-theme", value);
}

async function saveProfile(page: Page, profile: object): Promise<void> {
  const boot = await (await page.request.get("/api/auth/me")).json();
  expect((await page.request.put("/api/profile", {
    headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": boot.csrf as string },
    data: { version: 0, profile },
  })).status()).toBe(200);
}

test("saved profile view loads without edit data, then edits with save and cancel", async ({ page, request }, info) => {
  info.setTimeout(180_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await isolatedSession(page, request, "view-" + info.project.name);
  let catalog = 0;
  let copies = 0;
  page.on("request", (req) => {
    const path = new URL(req.url()).pathname;
    if (path === "/api/profile/catalog") catalog += 1;
    if (path === "/api/profile/resume" && req.method() === "GET") copies += 1;
  });
  const profileLoad = await holdMethod(page, "/api/profile", "GET");
  try {
    await page.goto("/profile", { waitUntil: "domcontentloaded" });
    await expect(page.locator("#profile-save-state")).toHaveText("Loading your profile…");
    await expect(page.getByRole("heading", { name: "Your profile", exact: true })).toBeVisible();
    await shot(page, info, "page-loading-dark");
    profileLoad.release();
    await expect(page.getByRole("heading", { name: "Browse Fixture", exact: true })).toBeVisible();
  } finally {
    await profileLoad.stop();
  }
  await expect(page.getByRole("button", { name: "Edit profile", exact: true })).toBeVisible();
  await expect(page.getByText("Add a headline that describes what you do.", { exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Nothing else is saved yet", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Add the missing sections", exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Education", exact: true })).toHaveCount(0);
  await expect(page.getByText("Nothing here yet.", { exact: true })).toHaveCount(0);
  await expect(page.locator("#profile-editor").getByText(/employers/i)).toHaveCount(0);
  const emptyName = await page.locator(".profile-identity h1").evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
  expect(emptyName).toBeLessThanOrEqual(36);
  expect(catalog).toBe(0);
  expect(copies).toBe(0);
  expect(page.url()).not.toContain("Browse");
  expect(await page.evaluate(() => ({ local: Object.keys(localStorage), session: Object.keys(sessionStorage) }))).toEqual({ local: [], session: [] });
  await shot(page, info, "page-empty-dark");
  await theme(page, "light", async () => { await expect(page.getByRole("heading", { name: "Browse Fixture", exact: true })).toBeVisible(); });
  await shot(page, info, "page-empty-light");

  await saveProfile(page, PROFILE);
  await page.reload();
  await expect(page.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: "GitHub", exact: true })).toHaveAttribute("href", "https://github.com/layout-example");
  await expect(page.getByText("Synthetic Institute of Technology", { exact: true })).toBeVisible();
  await expect(page.getByText("Aug 2023 – Jun 2027 (expected)", { exact: false })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Education", exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Some sections are still empty", exact: true })).toBeVisible();
  await expect(page.getByText("Certifications, Publications, Availability.", { exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Certifications", exact: true })).toHaveCount(0);
  await expect(page.getByText("Nothing here yet.", { exact: true })).toHaveCount(0);
  if (info.project.name !== "mobile-360") {
    const app = (await page.locator("#profile-editor").boundingBox())!;
    expect(app.width).toBeLessThanOrEqual(940);
    expect(app.width).toBeGreaterThan(640);
  }
  expect(page.url()).not.toContain("Layout");
  expect(page.url()).not.toContain("layout@example.test");
  await expectSavedStacks(page.locator("#profile-editor"), info.project.name === "desktop-1280");
  await shot(page, info, "page-populated-light");
  await theme(page, "dark", async () => { await expect(page.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible(); });
  await shot(page, info, "page-populated-dark");

  const editorLoad = await holdMethod(page, "/api/profile/catalog", null);
  try {
    await page.getByRole("button", { name: "Edit profile", exact: true }).click({ timeout: ACTION_MS });
    await expect(page).toHaveURL(/\/profile\?edit=1$/);
    await expect(page.locator("#profile-save-state")).toHaveText("Loading the editor…");
    await shot(page, info, "page-editor-loading-dark");
    editorLoad.release();
    await expect(page.getByLabel("Full name", { exact: true })).toHaveValue("Layout Example");
  } finally {
    await editorLoad.stop();
  }
  await expect(page.getByText("Upload resume", { exact: true })).toBeVisible();
  await expect(page.locator(".profile-tools")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Save profile", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Cancel", exact: true })).toBeVisible();
  expect(catalog).toBeGreaterThan(0);
  await shot(page, info, "page-editing-dark");
  await theme(page, "light", async () => {
    await expect(page).toHaveURL(/\/profile\?edit=1$/);
    await expect(page.getByLabel("Full name", { exact: true })).toHaveValue("Layout Example");
    await expect(page.getByLabel("Current city", { exact: true })).toBeVisible();
  });
  await shot(page, info, "page-editing-light");

  await page.getByLabel("Current city", { exact: true }).fill("Discarded city");
  await answerConfirm(page, () => page.getByRole("button", { name: "Cancel", exact: true }).click({ timeout: 15000 }), true);
  await expect(page).toHaveURL(/\/profile$/);
  await expect(page.getByRole("button", { name: "Edit profile", exact: true })).toBeFocused();
  await expect(page.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  await expect(page.getByText("Delhi NCR", { exact: false }).first()).toBeVisible();
  await expect(page.getByText("Discarded city", { exact: true })).toHaveCount(0);

  await page.getByRole("button", { name: "Edit profile", exact: true }).click();
  await expect(page.getByLabel("Headline", { exact: true })).toBeVisible();
  await page.getByLabel("Headline", { exact: true }).fill("Saved from the view");
  await page.getByRole("button", { name: "Save profile", exact: true }).click();
  await expect(page).toHaveURL(/\/profile$/);
  await expect(page.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  await expect(page.getByText("Saved from the view", { exact: true })).toBeVisible();
  await expect(page.getByLabel("Headline", { exact: true })).toHaveCount(0);
  await page.reload();
  await expect(page.getByText("Saved from the view", { exact: true })).toBeVisible();

  await page.route((url) => url.pathname === "/api/profile", (route) => route.request().method() === "GET"
    ? route.fulfill({ status: 503, contentType: "application/json", body: '{"code":"unavailable"}' })
    : route.continue());
  await page.reload();
  await expect(page.getByRole("heading", { name: "Your profile is taking a break", exact: true })).toBeVisible();
  await page.unrouteAll({ behavior: "ignoreErrors" });
  await page.getByRole("button", { name: "Try again", exact: true }).click({ timeout: ACTION_MS });
  await expect(page.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.dataset.profileListeners)).toBe("1");
  expect(errors).toEqual([]);
});

test("jobs profile panel keeps the list, edits one section, and restores focus", async ({ page, request, context }, info) => {
  info.setTimeout(180_000);
  const session = await isolatedSession(page, request, "panel-" + info.project.name);
  await saveProfile(page, PROFILE);
  await page.goto("/jobs?q=paypal");
  await expect(page.getByText("Browse jobs", { exact: true })).toBeVisible();
  const cards = await page.locator(".card").count();
  const profileLink = page.locator("#open-profile");
  await expect(profileLink).toHaveAttribute("href", "/profile");

  const panelLoad = await holdMethod(page, "/api/profile", "GET");
  const panel = page.locator("#profile-panel");
  try {
    await profileLink.click({ timeout: ACTION_MS });
    await expect(panel).toBeVisible();
    await expect(page).toHaveURL(/\/jobs\?q=paypal/);
    await expect(panel.locator("#profile-save-state")).toHaveText("Loading your profile…");
    await expect(panel).toHaveAttribute("aria-label", "Your profile");
    await expect(panel).toHaveAccessibleName(/^Your profile$/);
    await expect(panel.getByRole("button", { name: "Close", exact: true })).toBeFocused();
    await shot(page, info, "panel-loading-dark");
    panelLoad.release();
    await expect(panel.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
    await expectSavedStacks(panel, false);
    await expect(panel).toHaveAccessibleName(/^Layout Example$/);
    const panelName = await panel.locator(".profile-identity h1").evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
    expect(panelName).toBeLessThanOrEqual(24);
  } finally {
    await panelLoad.stop();
  }
  await expect(panel.getByRole("button", { name: "Edit profile", exact: true })).toBeEnabled();
  await expect(panel.getByRole("link", { name: "Open full page", exact: true })).toHaveAttribute("href", "/profile");
  const box = (await panel.boundingBox())!;
  const viewport = page.viewportSize()!;
  if (info.project.name === "mobile-360") {
    expect(box.width).toBeGreaterThanOrEqual(viewport.width - 1);
    expect(box.height).toBeGreaterThanOrEqual(viewport.height - 1);
    expect(box.x).toBeLessThanOrEqual(1);
    expect(box.y).toBeLessThanOrEqual(1);
  } else {
    expect(box.width).toBeLessThan(480);
    expect(box.height).toBeGreaterThanOrEqual(viewport.height - 110);
    expect(box.x).toBeGreaterThan(700);
    expect(box.y).toBeGreaterThanOrEqual(90);
  }
  await panel.locator("#profile-panel-close").focus();
  await page.keyboard.press("Shift+Tab");
  expect(await page.evaluate(() => !!document.activeElement?.closest("#profile-panel"))).toBe(true);
  await shot(page, info, "panel-populated-dark");
  await page.keyboard.press("Escape");
  await expect(panel).toHaveCount(0);
  await theme(page, "light", async () => {
    await expect(page).toHaveURL(/\/jobs\?q=paypal/);
    await profileLink.click();
    await expect(panel.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  });
  await shot(page, info, "panel-populated-light");

  await panel.getByRole("button", { name: "Edit profile", exact: true }).focus();
  await page.keyboard.press("Enter");
  await expect(panel.getByLabel("Full name", { exact: true })).toBeVisible();
  const nameBox = (await panel.getByLabel("Full name", { exact: true }).boundingBox())!;
  expect(nameBox.y + nameBox.height).toBeLessThan(viewport.height);
  await expect(panel.getByText("Upload resume", { exact: true })).toBeHidden();
  const saveBox = (await panel.getByRole("button", { name: "Save profile", exact: true }).boundingBox())!;
  const cancelBox = (await panel.getByRole("button", { name: "Cancel", exact: true }).boundingBox())!;
  expect(saveBox.y).toBeGreaterThan(nameBox.y);
  expect(saveBox.y + saveBox.height).toBeLessThanOrEqual(viewport.height + 2);
  expect(cancelBox.y + cancelBox.height).toBeLessThanOrEqual(viewport.height + 2);
  await expect(panel.locator(".profile-preview")).toBeHidden();
  await expect(page).toHaveURL(/\/jobs\?q=paypal/);
  await shot(page, info, "panel-editing-light");
  await test.step("reveal the headline and dismiss close", async () => {
    const kept = panel.getByLabel("Headline", { exact: true });
    await revealInPanel(page, "Headline");
    await kept.fill("Kept after a dismissed close", { timeout: ACTION_MS });
    await answerConfirm(page, () => panel.getByRole("button", { name: "Close", exact: true }).click({ timeout: ACTION_MS }), false);
    await expect(panel.getByLabel("Headline", { exact: true })).toHaveValue("Kept after a dismissed close");
  });
  await test.step("dismiss open full page and save the headline", async () => {
    await answerConfirm(page, () => panel.getByRole("link", { name: "Open full page", exact: true }).click({ timeout: ACTION_MS, noWaitAfter: true }), false);
    await expect(page).toHaveURL(/\/jobs\?q=paypal/);
    await panel.getByLabel("Headline", { exact: true }).fill("Saved in the panel", { timeout: ACTION_MS });
    await panel.getByRole("button", { name: "Save profile", exact: true }).click({ timeout: ACTION_MS });
    await expect(panel.getByText("Saved in the panel", { exact: true })).toBeVisible();
    await expect(panel.getByLabel("Headline", { exact: true })).toHaveCount(0);
    await expect(page).toHaveURL(/\/jobs\?q=paypal/);
  });
  await test.step("reveal the city and accept discard", async () => {
    await panel.getByRole("button", { name: "Edit profile", exact: true }).click({ timeout: ACTION_MS });
    await expect(panel.getByLabel("Current city", { exact: true })).toBeVisible();
    await revealInPanel(page, "Current city");
    await panel.getByLabel("Current city", { exact: true }).fill("Panel discard", { timeout: ACTION_MS });
    await answerConfirm(page, () => panel.getByRole("button", { name: "Cancel", exact: true }).click({ timeout: ACTION_MS }), true);
    await expect(panel.getByText("Panel discard", { exact: true })).toHaveCount(0);
    await expect(panel.getByText("Delhi NCR", { exact: false }).first()).toBeVisible();
    await expect(panel.getByRole("button", { name: "Edit profile", exact: true })).toBeFocused();
  });
  await test.step("restore focus and the jobs scroll", async () => {
    await finishWithin("Escape", page.keyboard.press("Escape"));
    await expect(panel).toHaveCount(0);
    await expect(profileLink).toBeFocused();
    if (info.project.name !== "mobile-360") {
      await finishWithin("Enter", page.keyboard.press("Enter"));
      await expect(panel).toHaveCount(1);
      await finishWithin("Escape", page.keyboard.press("Escape"));
      await expect(panel).toHaveCount(0);
      await expect(profileLink).toBeFocused();
    }
    await expect(page).toHaveURL(/\/jobs\?q=paypal/);
    expect(await page.locator(".card").count()).toBe(cards);
    await page.evaluate(() => scrollTo(0, 80));
    const again = await page.evaluate(() => scrollY);
    await page.evaluate(() => {
      const link = document.getElementById("open-profile");
      link?.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true, cancelable: true }));
      link?.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    });
    await expect(panel).toHaveCount(1);
    const restored = await page.evaluate(() => {
      const saved = document.getElementById("profile-panel")?.dataset.jobsScroll ?? "";
      scrollTo(0, 0);
      document.getElementById("profile-panel-close")?.click();
      return saved + "=" + scrollY;
    });
    expect(restored).toBe(again + "=" + again);
    await expect(panel).toHaveCount(0);
    expect(await page.evaluate(() => document.documentElement.dataset.profileListeners)).toBe("1");
  });
  await test.step("sign out this session from the accounts page", async () => {
    await profileLink.click({ timeout: ACTION_MS });
    await expect(panel.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
    const other = await context.newPage();
    await other.goto("/accounts", { timeout: ACTION_MS, waitUntil: "domcontentloaded" });
    await expect(other.getByRole("heading", { name: "Account & sessions", exact: true })).toBeVisible();
    const signOut = other.getByRole("button", { name: "Sign out this session", exact: true });
    await expect(signOut, "current-session sign-out").toBeVisible();
    const signedOut = other.waitForURL(/\/signin(?:\?|$)/, { timeout: ACTION_MS, waitUntil: "commit" });
    await signOut.click({ timeout: ACTION_MS, noWaitAfter: true });
    await signedOut;
    await expect(other.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible({ timeout: ACTION_MS });
    await expect(panel.getByRole("heading", { name: "Sign in to open your profile", exact: true })).toBeVisible();
    await expect(page.getByText(session.email, { exact: true })).toHaveCount(0);
    await expect(page.getByText("Layout Example", { exact: true })).toHaveCount(0);
    await finishWithin("close accounts page", other.close());
  });
});

test("an empty profile is useful in the jobs panel", async ({ page, request }, info) => {
  info.setTimeout(90_000);
  await isolatedSession(page, request, "panel-empty-" + info.project.name);
  await page.goto("/jobs");
  await expect(page.locator("#open-profile")).toBeVisible();
  await page.locator("#open-profile").click();
  const panel = page.locator("#profile-panel");
  await expect(panel.getByRole("heading", { name: "Browse Fixture", exact: true })).toBeVisible();
  await expect(panel.getByText("Add a headline that describes what you do.", { exact: true })).toBeVisible();
  await expect(panel.getByRole("heading", { name: "Nothing else is saved yet", exact: true })).toBeVisible();
  await expect(panel.getByRole("heading", { name: "Education", exact: true })).toHaveCount(0);
  await expect(panel.getByText(/employers/i)).toHaveCount(0);
  await expect(panel.getByRole("button", { name: "Edit profile", exact: true })).toBeEnabled();
  const emptyPanelName = await panel.locator(".profile-identity h1").evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
  expect(emptyPanelName).toBeLessThanOrEqual(24);
  await shot(page, info, "panel-empty-dark");
  await page.keyboard.press("Escape");
  await theme(page, "light", async () => {
    await page.locator("#open-profile").click();
    await expect(panel.getByRole("heading", { name: "Browse Fixture", exact: true })).toBeVisible();
  });
  await shot(page, info, "panel-empty-light");
  await panel.getByRole("link", { name: "Open full page", exact: true }).click({ timeout: ACTION_MS });
  await expect(page).toHaveURL(/\/profile$/);
  await expect(page.getByRole("button", { name: "Edit profile", exact: true })).toBeVisible();
});

test("panel cancel, close and open-full-page wait for a save already in flight", async ({ page, request }, info) => {
  info.setTimeout(120_000);
  await isolatedSession(page, request, "panel-save-" + info.project.name);
  await saveProfile(page, PROFILE);
  await page.goto("/jobs?q=paypal");
  await page.locator("#open-profile").click();
  const panel = page.locator("#profile-panel");
  await expect(panel.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  await panel.getByRole("button", { name: "Edit profile", exact: true }).click();
  await expect(panel.getByLabel("Headline", { exact: true })).toBeVisible();
  const saveHold = await holdMethod(page, "/api/profile", "PUT");
  try {
    let confirmations = 0;
    page.on("dialog", async (dialog) => { confirmations += 1; await dialog.dismiss(); });
    await panel.getByLabel("Headline", { exact: true }).fill("Held save", { timeout: ACTION_MS });
    await panel.getByRole("button", { name: "Save profile", exact: true }).click({ timeout: ACTION_MS });
    await expect(panel.locator("#profile-message")).toHaveText("Saving…");
    await panel.getByRole("button", { name: "Cancel", exact: true }).focus();
    await finishWithin("Enter", page.keyboard.press("Enter"));
    await expect(panel.locator("#profile-message")).toHaveText("Still saving your profile. It stays here until that finishes.");
    await expect(panel.locator("#profile-save-state")).toHaveText("Saving…");
    await expect(panel.getByLabel("Headline", { exact: true })).toHaveValue("Held save");
    await panel.getByRole("button", { name: "Close", exact: true }).click({ timeout: ACTION_MS });
    await expect(panel).toBeVisible();
    await finishWithin("Escape", page.keyboard.press("Escape"));
    await expect(panel).toBeVisible();
    await panel.getByRole("link", { name: "Open full page", exact: true }).click({ timeout: ACTION_MS });
    await expect(page).toHaveURL(/\/jobs\?q=paypal/);
    await expect(panel.getByLabel("Headline", { exact: true })).toHaveValue("Held save");
    expect(confirmations).toBe(0);
    saveHold.release();
    await expect(panel.getByText("Held save", { exact: true })).toBeVisible();
    await expect(panel.getByLabel("Headline", { exact: true })).toHaveCount(0);
    await expect(page).toHaveURL(/\/jobs\?q=paypal/);
  } finally {
    await saveHold.stop();
  }
});

test("an open desktop job stays put when Profile is the top layer", async ({ page, request }, info) => {
  test.skip(info.project.name !== "desktop-1280", "Both layers are visible together from 960px; the phone sheet keeps the header inert.");
  info.setTimeout(120_000);
  await page.context().addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, "job-profile-" + info.project.name);
  await saveProfile(page, PROFILE);
  await page.goto("/jobs");
  await page.locator(".cards > .card").first().click();
  await expect(page.locator("#job-panel .company")).toBeVisible();
  const jobId = await page.locator("#job-panel").getAttribute("data-job-id");
  expect(jobId).toBeTruthy();
  const selected = await page.locator('.cards a[aria-current="page"]').getAttribute("href");
  const place = await page.evaluate(() => {
    document.documentElement.style.scrollBehavior = "auto";
    const scroller = document.querySelector(".job-panel-scroll") as HTMLElement;
    scroller.scrollTop = 48;
    window.scrollTo(0, 160);
    return { y: window.scrollY, top: scroller.scrollTop };
  });
  expect(place.y).toBeGreaterThan(80);
  const profileLink = page.locator("#open-profile");
  const profileHold = await holdMethod(page, "/api/profile", "GET");
  const panel = page.locator("#profile-panel");
  try {
  await profileLink.click({ timeout: ACTION_MS });
  await expect(panel.getByRole("button", { name: "Close", exact: true })).toBeFocused();
  await expect(panel).toHaveAttribute("aria-label", "Your profile");
  const layer = await page.evaluate(() => {
    const host = document.getElementById("profile-panel")!;
    const box = host.getBoundingClientRect();
    const hit = document.elementFromPoint(box.left + 24, box.top + 28);
    const job = document.getElementById("job-panel");
    return {
      inProfile: !!hit && host.contains(hit),
      profileZ: Number(getComputedStyle(host).zIndex),
      jobZ: job ? Number(getComputedStyle(job).zIndex) || 0 : 0,
    };
  });
  expect(layer.inProfile).toBe(true);
  expect(layer.profileZ).toBeGreaterThan(layer.jobZ);
  await shot(page, info, "job-open-profile");
  profileHold.release();
  await expect(panel.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  } finally {
    await profileHold.stop();
  }
  await finishWithin("Escape", page.keyboard.press("Escape"));
  await expect(panel).toHaveCount(0);
  await expect(profileLink).toBeFocused();
  await expect(page.locator("#job-panel")).toHaveAttribute("data-job-id", jobId!);
  await expect(page.locator('.cards a[aria-current="page"]')).toHaveAttribute("href", selected ?? "");
  const restored = await page.evaluate(() => ({
    y: window.scrollY,
    top: (document.querySelector(".job-panel-scroll") as HTMLElement).scrollTop,
  }));
  expect(restored).toEqual(place);
  await expect(page).toHaveURL(new RegExp(`/jobs/${jobId}(?:\\?|$)`));

  await profileLink.click({ timeout: ACTION_MS });
  await expect(panel.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Light theme" }).click({ timeout: ACTION_MS });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(panel.getByRole("heading", { name: "Layout Example", exact: true })).toBeVisible();
  await expect(page.locator("#job-panel")).toHaveAttribute("data-job-id", jobId!);
  await expect(page).toHaveURL(new RegExp(`/jobs/${jobId}(?:\\?|$)`));
  await panel.getByRole("button", { name: "Edit profile", exact: true }).click({ timeout: ACTION_MS });
  await panel.getByLabel("Headline", { exact: true }).fill("Combined save", { timeout: ACTION_MS });
  await answerConfirm(page, () => finishWithin("Escape", page.keyboard.press("Escape")), false);
  await expect(panel.getByLabel("Headline", { exact: true })).toHaveValue("Combined save");
  await page.getByRole("button", { name: "Dark theme" }).click({ timeout: ACTION_MS });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(panel.getByLabel("Headline", { exact: true })).toHaveValue("Combined save");
  await expect(page.locator("#job-panel")).toHaveAttribute("data-job-id", jobId!);
  await panel.getByRole("button", { name: "Save profile", exact: true }).click({ timeout: ACTION_MS });
  await expect(panel.getByText("Combined save", { exact: true })).toBeVisible();
  await expect(page).toHaveURL(new RegExp(`/jobs/${jobId}(?:\\?|$)`));
  await panel.getByRole("link", { name: "Open full page", exact: true }).click({ timeout: ACTION_MS });
  await expect(page).toHaveURL(/\/profile$/);
  await expect(page.getByText("Combined save", { exact: true })).toBeVisible();
  await page.goto("/jobs/" + jobId);
  await expect(page.locator("#job-panel")).toHaveAttribute("data-job-id", jobId!);
  await expect(page.getByRole("heading", { name: "Layout Example", exact: true })).toHaveCount(0);
});
