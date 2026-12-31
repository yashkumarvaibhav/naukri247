import type { Page, Request, TestInfo } from "@playwright/test";
import { checkConfirmationRender, confirmationFixture } from "./confirmation-fixture.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, onlyLoopback, test } from "./ci-test.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Matching needs the connected API");
const ORIGIN = "http://127.0.0.1:4173";
const MATCH = "/api/matching/jobs";
const MATCH_ROUTE = "**/api/matching/jobs";
const skills = (names: string[]) => names.map(name => ({ name }));
const CLIENT_PROFILE = {
  basics: { name: "Matching Fixture", headline: "Backend engineer", city: "Bengaluru" },
  experienceOverride: 15,
  projects: [{ title: "Synthetic portfolio project", oneLiner: "A small API", skills: skills(["Go", "PostgreSQL", "Docker"]) }],
  skills: skills(["Go", "PostgreSQL", "Docker", "Java", "Python"]),
  preferences: {
    roles: ["backend"], jobTypes: ["full_time", "internship", "contract", "part_time"],
    workModes: ["remote", "hybrid", "onsite"],
    locations: ["Bengaluru", "Chennai", "Delhi NCR", "Gurugram", "Hyderabad", "Mumbai", "Pune"],
    remoteIndia: true,
  },
};

function matching(request: Request): boolean {
  return request.url() === ORIGIN + MATCH && request.method() === "POST";
}

async function saveProfile(page: Page, version = 0, experienceOverride = CLIENT_PROFILE.experienceOverride): Promise<void> {
  const me = await (await page.request.get("/api/auth/me")).json();
  const save = await page.request.put("/api/profile", {
    headers: { origin: ORIGIN, "x-csrf-token": me.csrf },
    data: { version, profile: { ...CLIENT_PROFILE, experienceOverride } },
  });
  expect(save.status(), await save.text()).toBe(200);
  const { computed } = await save.json();
  expect(computed.complete, JSON.stringify(computed.completion)).toBe(true);
}

async function layout(page: Page, info: TestInfo, state: string, theme: string, capture = true, prefix = "for-you"): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  const width = page.viewportSize()!.width;
  const overflow = await page.locator("html,body,.browse,.results,.filters-rail,.matching-band,.card,.job-panel,.job-panel-scroll,.match-why,.search-toolbar,.matching-summary,.matching-filters,.search-picker,.search-chips,.search-dialog")
    .evaluateAll(elements => elements.filter(el => el.clientWidth > 0 && el.scrollWidth > el.clientWidth + 1)
      .map(el => el.className || el.tagName));
  expect(overflow, `${state} in ${theme} at ${width}px`).toEqual([]);
  if (capture) {
    const name = `${prefix}-${state}-${theme}-${width}`;
    const path = info.outputPath(name + ".png");
    await page.screenshot({ path, animations: "disabled" });
    await info.attach(name, { path, contentType: "image/png" });
  }
}

test("ready and incomplete accounts, ranked panel, and actual cursor expiry at both capture widths", async ({ page, request }, info) => {
  info.setTimeout(95_000);
  const width = info.project.name === "mobile-360" ? 360 : 1440;
  await page.setViewportSize({ width, height: 900 });
  const forYou = page.getByRole("button", { name: "For you", exact: true });
  const allJobs = page.getByRole("button", { name: "All jobs", exact: true });
  const cards = page.locator("[data-match-cards] .card");
  const reasons = page.getByRole("region", { name: "Why this job" });

  for (const theme of ["dark", "light"] as const) {
    await isolatedSession(page, request, `match-${width}-${theme}`);
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
    const document = await page.goto("/jobs");
    expect(document?.headers()["cache-control"]).toBe("private, no-store");
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    await forYou.click();
    await expect(page.getByRole("link", { name: "Finish profile" })).toHaveAttribute("href", "/profile?edit=1");
    await layout(page, info, "finish-profile", theme);
    await allJobs.click();
    await expect(page.locator(".cards .card")).toHaveCount(20);

    await saveProfile(page);
    const ranked = page.waitForResponse(response => matching(response.request()));
    await forYou.click();
    const first = await ranked;
    expect(first.status(), await first.text()).toBe(200);
    expect(first.headers()["cache-control"]).toBe("private, no-store");
    expect(first.request().postDataJSON()).toEqual({ filters: { sort: "best_match" } });
    expect((await first.request().allHeaders())["x-csrf-token"]).toBeTruthy();
    const snapshot = await first.json();
    expect(snapshot.next).toBeTruthy();
    expect(snapshot.hasShowMore).toBe(true);
    await expect(cards).toHaveCount(20);
    await expect(page).toHaveURL("/jobs");
    const intern = cards.filter({ has: page.getByRole("heading", { name: "Software Engineering Intern" }) });
    await expect(intern.locator(".fresher-badge")).toHaveText("Fresher");
    await expect(intern.locator(".match-score")).toHaveText(/^\d+% · (?:Strong|Good|Possible) match$/);
    await layout(page, info, "list", theme);

    await intern.click();
    await expect(reasons.getByText(/Matched skills · /)).toContainText("PostgreSQL");
    await expect(reasons.getByText(/Also asks for · /)).toContainText("Kafka");
    await expect(reasons.getByText(/Bengaluru/)).toBeVisible();
    await expect(page.getByRole("heading", { name: "About the job" })).toBeAttached();
    await expect(page.getByRole("navigation", { name: "Jobs on this page" })).toContainText("of 20");
    await layout(page, info, "why-this-job", theme);
    if (width === 1440) {
      for (const extraWidth of [1280, 1920]) {
        await page.setViewportSize({ width: extraWidth, height: 900 });
        await layout(page, info, "why-this-job", theme, false);
      }
      await page.setViewportSize({ width, height: 900 });
    }
    await page.getByRole("button", { name: "Next job" }).click();
    await expect(page.locator("#job-panel-title")).not.toHaveText("Software Engineering Intern");
    await expect(reasons).toBeVisible();
    await page.getByRole("link", { name: "Back to results" }).click();
    await expect(reasons).toHaveCount(0);

    expect((await request.get("http://127.0.0.1:8799/advance?seconds=1861")).status()).toBe(200);
    const expired = page.waitForResponse(response => matching(response.request()) && response.status() === 410);
    await page.getByRole("button", { name: "Load more jobs" }).scrollIntoViewIfNeeded();
    expect((await expired).request().postDataJSON()).toEqual({ filters: { sort: "best_match" }, cursor: snapshot.next });
    await expect(cards).toHaveCount(20);
    const refresh = page.getByRole("button", { name: "Refresh results" });
    await refresh.scrollIntoViewIfNeeded();
    await layout(page, info, "refresh-results", theme);
    const renewed = page.waitForResponse(response => matching(response.request()));
    await refresh.click();
    expect((await renewed).request().postDataJSON()).toEqual({ filters: { sort: "best_match" } });
    await expect(refresh).toBeHidden();
    await expect(cards.first()).toBeVisible();

    const url = new URL(page.url());
    expect(url.search).toBe("");
    const storage = await page.evaluate(() => [...Object.entries(localStorage), ...Object.entries(sessionStorage)]);
    expect(storage.every(([key]) => /^naukri247-(results|filters)$/.test(key))).toBe(true);
    expect(JSON.stringify(storage)).not.toContain(snapshot.next);
    await page.goto("about:blank");
    await page.context().clearCookies({ name: "__Host-naukri247_session" });
  }
});

test("shows and restores the years source and opts into labelled experience estimates", async ({ page, request }, info) => {
  await isolatedSession(page, request, "experience-" + info.project.name);
  await saveProfile(page, 0, 2);
  await page.goto("/profile");
  const experience = page.getByRole("region", { name: "Experience", exact: true });
  await expect(experience.getByText("Years used for matching: 2 years (manual override)")).toBeVisible();
  await experience.getByRole("button", { name: "Edit experience", exact: true }).click();
  const override = page.getByLabel("Override full-time years (optional)");
  await expect(override).toHaveValue("2");
  await expect(page.getByText("Last saved for matching: 2 years (manual override)")).toBeVisible();
  await override.fill("");
  await page.getByRole("button", { name: "Save profile", exact: true }).click();
  await expect(experience.getByText("Years used for matching: 0 years (calculated full-time)")).toBeVisible();

  const me = await (await page.request.get("/api/auth/me")).json();
  const saved = await page.request.put("/api/search/default", {
    headers: { origin: ORIGIN, "x-csrf-token": me.csrf },
    data: { version: 0, filters: { experienceMin: 2, experienceMax: 2, includeCompanies: ["BlackRock", "Safe Co", "Fresh Co"], sort: "newest", showMore: true } },
  });
  expect(saved.status()).toBe(200);
  await page.goto("/jobs");
  await page.getByRole("button", { name: "For you", exact: true }).click();
  const source = page.locator("[data-search-experience]");
  await expect(source).toHaveText("Experience: 2 years · Saved custom range · Profile total: 0 years");
  const cards = page.locator("[data-match-cards] .card");
  const estimated = cards.filter({ hasText: "AI Scientist" });
  const unknown = cards.filter({ hasText: "Safe Co" });
  const stated = cards.filter({ hasText: "Junior Tester" });
  await expect(estimated.getByText(/Naukri24x7 suggested 5–7 years/)).toBeVisible();
  await expect(estimated.getByText("Not enough information: the post gives no years of experience", { exact: true })).toBeVisible();
  await expect(stated).toBeVisible();
  await expect(stated.getByText("Not enough information: the post gives no years of experience", { exact: true })).toHaveCount(0);
  await unknown.click();
  const reasons = page.getByRole("region", { name: "Why this job" });
  await expect(reasons.getByText("Not enough information: the post gives no years of experience", { exact: true })).toBeVisible();
  await expect(reasons.locator(".match-score")).not.toHaveText(/Good match|Strong match/);
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "Edit search", exact: true }).click();
  const editor = page.getByRole("region", { name: "Your search" });
  const editExperience = editor.getByRole("button", { name: "Edit 2 years", exact: true });
  await editExperience.focus();
  await page.keyboard.press("Enter");
  await expect(editor.getByLabel("Min", { exact: true })).toBeFocused();
  const estimate = editor.getByLabel("Use estimated experience in filters", { exact: true });
  await expect(estimate).not.toBeChecked();
  await estimate.focus();
  await page.keyboard.press("Space");
  await expect(estimate).toBeChecked();
  const theme = (await page.locator("html").getAttribute("data-theme")) ?? "dark";
  await layout(page, info, "experience-controls", theme);
  await editor.getByRole("button", { name: "Apply filters" }).click();
  await expect(estimated).toHaveCount(0);
  await expect(stated).toBeVisible();
  await expect(unknown).toBeVisible();

  const follow = page.getByRole("button", { name: "Use profile years", exact: true });
  const restored = page.waitForResponse(response => matching(response.request()) && !response.request().postDataJSON().cursor);
  await follow.focus();
  await page.keyboard.press("Enter");
  const filters = (await restored).request().postDataJSON().filters;
  expect(filters).toMatchObject({ includeCompanies: ["blackrock", "fresh co", "safe co"], sort: "newest", useEstimatedExperience: true });
  expect(filters).not.toHaveProperty("experienceMin");
  expect(filters).not.toHaveProperty("experienceMax");
  await expect(source).toHaveText("Experience: 0 years · Follows Profile · Profile total: 0 years");
  await editor.getByRole("button", { name: "Save as my default" }).click();
  await expect(editor.locator("[data-search-status]")).toHaveText("Default search saved.");
  await saveProfile(page, 2, 7);
  await page.reload();
  await page.getByRole("button", { name: "For you", exact: true }).click();
  await expect(source).toHaveText("Experience: 0–7 years · Follows Profile · Profile total: 7 years");
  await expect(estimated).toBeVisible();
});

test("shows employer years without an uncertainty label for a saved Any years search", async ({ page, request }, info) => {
  await isolatedSession(page, request, "unbounded-experience-" + info.project.name);
  await saveProfile(page, 0, 2);
  const me = await (await page.request.get("/api/auth/me")).json();
  const saved = await page.request.put("/api/search/default", {
    headers: { origin: ORIGIN, "x-csrf-token": me.csrf },
    data: {
      version: 0,
      filters: {
        experienceMin: null, experienceMax: null,
        includeCompanies: ["BlackRock", "Safe Co", "Fresh Co"], showMore: true,
      },
    },
  });
  expect(saved.status()).toBe(200);
  await page.goto("/jobs");
  const ranked = page.waitForResponse(response => matching(response.request()));
  await page.getByRole("button", { name: "For you", exact: true }).click();
  expect((await ranked).request().postDataJSON().filters).toMatchObject({ experienceMin: null, experienceMax: null });
  await expect(page.locator("[data-search-experience]")).toHaveText("Experience: Any years · Saved custom range · Profile total: 2 years");

  const cards = page.locator("[data-match-cards] .card");
  const stated = cards.filter({ hasText: "Junior Tester" });
  const unknown = cards.filter({ hasText: "Safe Co" });
  const estimate = cards.filter({ hasText: "AI Scientist" });
  await expect(stated).toBeVisible();
  await expect(stated.getByText("Not enough information: the post gives no years of experience", { exact: true })).toHaveCount(0);
  await expect(unknown.getByText("Not enough information: the post gives no years of experience", { exact: true })).toBeVisible();
  await expect(estimate.getByText("Not enough information: the post gives no years of experience", { exact: true })).toBeVisible();
  await expect(estimate.getByText(/Naukri24x7 suggested 5–7 years/)).toBeVisible();
  await stated.click();
  const reasons = page.getByRole("region", { name: "Why this job" });
  await expect(reasons.getByText("Employer asks for up to 2 years. Experience range not in this search.", { exact: true })).toBeVisible();
  await expect(reasons.getByText("Not enough information: the post gives no years of experience", { exact: true })).toHaveCount(0);
});

test("switches sort snapshots, restores each saved sort, and opens the editor on demand", async ({ page, request }, info) => {
  info.setTimeout(100_000);
  const width = info.project.name === "mobile-360" ? 360 : 1440;
  const ranked = page.getByRole("button", { name: "For you", exact: true });
  const sorts = page.getByRole("group", { name: "Sort matches" });
  const best = sorts.getByRole("button", { name: "Best match", exact: true });
  const newest = sorts.getByRole("button", { name: "Newest", exact: true });
  const edit = page.getByRole("button", { name: "Edit search", exact: true });
  const editor = page.getByRole("region", { name: "Your search" });
  const picker = editor.locator("[data-search-picker]");
  const pickerToggle = picker.locator("summary");
  const chips = page.getByRole("group", { name: "Active search filters" });
  const cards = page.locator("[data-match-cards] .card");
  const dialog = page.locator(".search-dialog");
  await page.setViewportSize({ width, height: 900 });

  for (const theme of ["dark", "light"]) {
    await isolatedSession(page, request, `sort-${width}-${theme}`);
    await saveProfile(page);
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
    await page.goto("/jobs");
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    await expect(page.locator(".browse .filters-rail")).toHaveCount(1);
    await ranked.click();
    await expect(cards).toHaveCount(20);
    await expect(best).toHaveAttribute("aria-pressed", "true");
    await expect(editor).toBeHidden();
    await expect(edit).toHaveAttribute("aria-expanded", "false");
    await expect(page.locator(".browse .filters-rail")).toHaveCount(0);
    await expect(chips).toContainText("Delhi NCR");
    expect(await chips.locator("button").first().evaluate(el => getComputedStyle(el).fontSize)).toBe("13px");
    const bestPills = await cards.locator(".match-score").allTextContents();
    await layout(page, info, "best-match-chips", theme);

    const switched = page.waitForResponse(response => matching(response.request()));
    await newest.click();
    const first = await switched;
    expect(first.status(), await first.text()).toBe(200);
    expect(first.headers()["cache-control"]).toBe("private, no-store");
    expect(first.request().postDataJSON()).toEqual({ filters: { sort: "newest" } });
    const snapshot = await first.json();
    await expect(cards).toHaveCount(20);
    await expect(newest).toHaveAttribute("aria-pressed", "true");
    expect(await cards.locator(".match-score").allTextContents()).not.toEqual(bestPills);
    await layout(page, info, "newest-chips", theme);

    const appended = page.waitForResponse(response => matching(response.request()) && !!response.request().postDataJSON().cursor);
    await page.getByRole("button", { name: "Load more jobs" }).scrollIntoViewIfNeeded();
    const next = await appended;
    expect(next.status(), await next.text()).toBe(200);
    expect(next.request().postDataJSON()).toEqual({ filters: { sort: "newest" }, cursor: snapshot.next });
    await expect(cards).not.toHaveCount(20);
    await page.evaluate(() => window.scrollTo(0, 0));

    await edit.click();
    await expect(editor.getByRole("heading", { name: "Your search" })).toBeVisible();
    const editLocation = editor.getByRole("button", { name: /Edit .*Delhi NCR/ });
    await expect(editLocation).toBeVisible();
    await expect(editor.locator("form")).toBeHidden();
    await layout(page, info, "editor-open", theme);
    if (width === 1440) {
      await page.setViewportSize({ width: 1920, height: 900 });
      await layout(page, info, "editor-open", theme, false);
      await page.setViewportSize({ width, height: 900 });
    }
    await editLocation.click();
    await expect(editor.getByLabel("Locations", { exact: true })).toBeFocused();
    await editor.getByRole("button", { name: "Back to your search" }).click();
    await page.getByRole("button", { name: "Close editor" }).click();
    await expect(editor).toBeHidden();
    await edit.click();

    await editor.getByRole("button", { name: "Save as my default", exact: true }).click();
    await expect(editor.locator("[data-search-status]")).toHaveText("Default search saved.");
    await pickerToggle.click();
    await picker.getByRole("button", { name: "Save as a new search" }).click();
    await dialog.getByRole("textbox", { name: "Search name" }).fill("Sort fixture");
    await dialog.getByRole("button", { name: "Save search", exact: true }).click();
    await expect(pickerToggle).toContainText("Sort fixture");
    await best.click();
    await expect(cards).toHaveCount(20);
    await pickerToggle.click();
    await picker.getByRole("button", { name: "Save changes" }).click();
    await expect(editor.locator("[data-search-status]")).toHaveText("Search saved.");
    const { defaultSearch, saved } = await (await page.request.get("/api/search/preferences")).json();
    expect(defaultSearch.filters.sort).toBe("newest");
    expect(saved[0].filters.sort).toBe("best_match");

    await page.reload();
    await ranked.click();
    await expect(newest).toHaveAttribute("aria-pressed", "true");
    await expect(cards).toHaveCount(20);
    await edit.click();
    await pickerToggle.click();
    await picker.getByRole("button", { name: "Sort fixture", exact: true }).click();
    await expect(best).toHaveAttribute("aria-pressed", "true");
    await expect(cards).toHaveCount(20);
    await expect(page).toHaveURL("/jobs");
    const storage = await page.evaluate(() => JSON.stringify([Object.entries(localStorage), Object.entries(sessionStorage)]));
    expect(storage).not.toMatch(/best_match|newest|Sort fixture/);
    await page.goto("about:blank");
    await page.context().clearCookies({ name: "__Host-naukri247_session" });
  }
});

test("saves, resets and switches private searches with responsive controls", async ({ page, request }, info) => {
  info.setTimeout(100_000);
  const width = info.project.name === "mobile-360" ? 360 : 1440;
  const ranked = page.getByRole("button", { name: "For you", exact: true });
  const edit = page.getByRole("button", { name: "Edit search", exact: true });
  const summary = page.getByRole("region", { name: "Your search" });
  const picker = page.locator("[data-search-picker]");
  const current = picker.locator("summary");
  const dialog = page.locator(".search-dialog");
  const status = summary.locator("[data-search-status]");
  const chips = page.getByRole("group", { name: "Active search filters" });
  const cards = page.locator("[data-match-cards] .card");
  const reset = summary.getByRole("button", { name: "Reset to my profile", exact: true });
  const saveDefault = summary.getByRole("button", { name: "Save as my default", exact: true });
  const experience = chips.getByRole("button", { name: "Remove 0–15 years", exact: true });
  const newSearch = picker.getByRole("button", { name: "Save as a new search", exact: true });
  await page.setViewportSize({ width, height: 900 });

  for (const theme of ["dark", "light"]) {
    const capture = async (state: string) => layout(page, info, state, theme, true, "search-preferences");
    await isolatedSession(page, request, `search-prefs-${width}-${theme}-v1`);
    await saveProfile(page);
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
    await page.goto("/jobs");
    await ranked.click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    await edit.click();
    await expect(summary.getByText("We'll show you jobs that …")).toBeVisible();
    await expect(summary.getByRole("button", { name: "Edit 0–15 years", exact: true })).toBeVisible();
    await expect(cards.first()).toBeVisible();
    const placement = await cards.evaluateAll(items => items.map(card => {
      const badge = card.querySelector(".match-score")!.getBoundingClientRect();
      const outer = card.getBoundingClientRect();
      return [Math.round(outer.right - badge.right), Math.round(badge.top - outer.top)].join(":");
    }));
    expect(new Set(placement).size).toBe(1);
    await capture("summary");
    await chips.scrollIntoViewIfNeeded();
    await capture("chips");

    const fresh = page.waitForResponse(response => matching(response.request()) && !response.request().postDataJSON().cursor);
    await experience.click();
    expect((await fresh).request().postDataJSON()).toEqual({ filters: { experienceMin: null, experienceMax: null, sort: "best_match" } });
    await expect(experience).toHaveCount(0);
    await expect(cards.first()).toBeVisible();
    await reset.click();
    await expect(dialog).toHaveAccessibleName("Reset to my profile?");
    await expect(dialog.getByRole("button", { name: "Cancel", exact: true })).toBeFocused();
    await capture("reset-confirm");
    await page.keyboard.press("Escape");
    await expect(dialog).toBeHidden();
    await expect(experience).toHaveCount(0);
    await saveDefault.click();
    await expect(status).toHaveAttribute("role", "status");
    await expect(status).toHaveText("Default search saved.");
    await page.reload();
    await ranked.click();
    await edit.click();
    await expect(summary).toBeVisible();
    await expect(experience).toHaveCount(0);
    await expect(cards.first()).toBeVisible();

    for (const name of ["Backend roles", "Remote roles", "Product roles", "Internships", "New listings"]) {
      await current.click();
      await newSearch.click();
      const input = dialog.getByRole("textbox", { name: "Search name" });
      const save = dialog.getByRole("button", { name: "Save search", exact: true });
      if (name === "Remote roles") {
        await input.fill("backend roles");
        await save.click();
        await expect(dialog.getByRole("status")).toHaveText("That name is already in use. Try a different name.");
      }
      await input.fill(name);
      await save.click();
      await expect(dialog).toBeHidden();
      await expect(current).toContainText(name);
    }
    await current.click();
    await expect(picker.getByRole("button", { name: "New listings", exact: true })).toHaveAttribute("aria-pressed", "true");
    await capture("saved-picker");
    await expect(newSearch).toBeDisabled();
    const limit = picker.getByText("You have 5 saved searches. Delete one to save another.");
    await expect(limit).toBeVisible();
    await limit.scrollIntoViewIfNeeded();
    await capture("saved-limit");

    await picker.getByRole("button", { name: "Rename search", exact: true }).click();
    await dialog.getByRole("textbox", { name: "Search name" }).fill("Recent listings");
    await dialog.getByRole("button", { name: "Save name", exact: true }).click();
    await expect(current).toContainText("Recent listings");
    await chips.getByRole("button", { name: "Remove Remote in India", exact: true }).click();
    await reset.click();
    await expect(dialog).toHaveAccessibleName("Reset to my profile?");
    await dialog.getByRole("button", { name: "Reset search", exact: true }).click();
    await expect(experience).toBeVisible();
    await expect(cards.first()).toBeVisible();
    if (await picker.getAttribute("open") === null) await current.click();
    await picker.getByRole("button", { name: "Recent listings", exact: true }).click();
    await expect(experience).toHaveCount(0);
    await expect(cards.first()).toBeVisible();
    await current.click();
    await picker.getByRole("button", { name: "Delete search", exact: true }).click();
    await dialog.getByRole("button", { name: "Delete search", exact: true }).click();
    await expect(current).toContainText("Default search");
    await expect(experience).toBeVisible();
    await expect(limit).toBeHidden();
    await expect(page).toHaveURL("/jobs");

    const onDisk = await (await page.request.get("/api/search/preferences")).json();
    expect(onDisk.defaultSearch).toBeNull();
    expect(onDisk.saved.map((item: { name: string }) => item.name)).toEqual(["Backend roles", "Internships", "Product roles", "Remote roles"]);
    const profile = await (await page.request.get("/api/profile")).json();
    expect(profile.version).toBe(1);
    expect(profile.profile.preferences.locations).toEqual(CLIENT_PROFILE.preferences.locations);
    const stored = await page.evaluate(() => JSON.stringify([Object.entries(localStorage), Object.entries(sessionStorage)]));
    expect(stored).not.toMatch(/Backend roles|Recent listings|experienceMin|locations/);
    if (width === 1440) {
      await page.setViewportSize({ width: 1920, height: 900 });
      await layout(page, info, "wide", theme, false);
      await page.setViewportSize({ width, height: 900 });
    }
  }
});

test("appends the same search, refreshes arrivals, and edits private filters", async ({ page, request }, info) => {
  await page.setViewportSize({ width: info.project.name === "mobile-360" ? 360 : 1440, height: 900 });
  await isolatedSession(page, request, "match-paging-" + info.project.name);
  await page.context().addCookies([{ name: "naukri247_theme", value: "dark", url: ORIGIN }]);
  await saveProfile(page);
  await page.route(MATCH_ROUTE, async route => {
    const input = route.request().postDataJSON();
    if (!input.cursor) return route.continue();
    const response = await route.fetch();
    const json = await response.json();
    await route.fulfill({ response, json: { ...json, newJobsAvailable: true, narrowed: true } });
  });

  await page.goto("/jobs");
  const firstResponse = page.waitForResponse(response => matching(response.request()));
  await page.getByRole("button", { name: "For you", exact: true }).click();
  const first = await (await firstResponse).json();
  const cards = page.locator("[data-match-cards] .card");
  await expect(cards).toHaveCount(20);
  const original = await cards.evaluateAll(items => items.map(card => card.getAttribute("href")));

  const appended = page.waitForResponse(response => matching(response.request()) && !!response.request().postDataJSON().cursor);
  await page.getByRole("button", { name: "Load more jobs" }).scrollIntoViewIfNeeded();
  const second = await appended;
  expect(second.status()).toBe(200);
  expect(second.request().postDataJSON()).toEqual({ filters: { sort: "best_match" }, cursor: first.next });
  const next = await second.json();
  await expect(cards).toHaveCount(first.jobs.length + next.jobs.length);
  expect((await cards.evaluateAll(items => items.map(card => card.getAttribute("href")))).slice(0, 20)).toEqual(original);
  await expect(page.getByRole("button", { name: "New jobs — refresh" })).toBeVisible();
  await expect(page.getByText(/ranked the newest 1,00,000 eligible jobs/)).toBeVisible();
  await page.evaluate(() => window.scrollTo(0, 0));
  await layout(page, info, "new-jobs", "dark");
  await page.getByRole("button", { name: "Light theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await layout(page, info, "new-jobs", "light");
  await page.getByRole("button", { name: "Narrow search" }).click();
  await expect(page.getByLabel("Posted within")).toBeFocused();
  await page.keyboard.press("Tab");
  const locations = page.getByLabel("Locations", { exact: true });
  await expect(locations).toBeFocused();
  const ring = await locations.evaluate((el) => {
    const style = getComputedStyle(el);
    return { style: style.outlineStyle, width: style.outlineWidth };
  });
  expect(ring.style, JSON.stringify(ring)).not.toBe("none");
  expect(Number.parseFloat(ring.width), JSON.stringify(ring)).toBeGreaterThan(0);
  await locations.fill("Bengaluru");
  const filtered = page.waitForResponse(response => matching(response.request()));
  await page.getByRole("button", { name: "Apply filters", exact: true }).click();
  expect((await filtered).request().postDataJSON()).toEqual({ filters: { locations: ["Bengaluru"], sort: "best_match" } });
  await expect(page.getByRole("button", { name: "New jobs — refresh" })).toBeHidden();
  await expect(page).toHaveURL("/jobs");
  const saved = await (await page.request.get("/api/profile")).json();
  expect(saved.version).toBe(1);
  expect(saved.profile.preferences.locations).toEqual(CLIENT_PROFILE.preferences.locations);

  const more = page.getByRole("button", { name: "Show more", exact: true });
  await expect(more).toBeVisible();
  const shown = page.waitForResponse(response => matching(response.request()));
  await more.click();
  expect((await shown).request().postDataJSON()).toEqual({ filters: { locations: ["Bengaluru"], showMore: true, sort: "best_match" } });
  await expect(page.getByRole("heading", { name: "Other matches", exact: true })).toBeVisible();
});

test("keeps errors in the view and resets private state after a profile save and account switch", async ({ page, request, browser }, info) => {
  info.setTimeout(75_000);
  await isolatedSession(page, request, "match-errors-" + info.project.name);
  await saveProfile(page);
  const errors = [
    { status: 503, code: "matching_unavailable" },
    { status: 429, code: "too_many_searches" },
    { status: 400, code: "experience_order" },
    { status: 409, code: "matching_filters_changed" },
  ];
  let release!: () => void;
  const held = new Promise<void>(resolve => { release = resolve; });
  await page.route(MATCH_ROUTE, async route => {
    const error = errors.shift();
    if (!error) return route.continue();
    if (error.status === 503) await held;
    await route.fulfill({ status: error.status, json: { code: error.code }, headers: { "retry-after": "2" } });
  });

  await page.goto("/jobs");
  try {
    await page.getByRole("button", { name: "For you", exact: true }).click();
    await expect(page.getByText("FINDING MATCHES", { exact: true })).toBeVisible();
  } finally {
    release();
  }
  const notice = page.locator("[data-match-message]");
  await expect(notice).toContainText("Matches are taking a break.");
  await expect(page.getByRole("button", { name: "All jobs", exact: true })).toBeVisible();
  const retry = page.getByRole("button", { name: "Try again", exact: true });
  await retry.click();
  await expect(notice).toContainText("Too many searches at once.");
  await expect(retry).toBeDisabled();
  await expect(retry).toBeEnabled();
  await retry.click();
  await expect(notice).toContainText("The minimum experience must be at or below the maximum.");
  await page.getByRole("button", { name: "Apply filters", exact: true }).click();
  await expect(notice).toContainText("Your search changed.");
  await page.getByRole("button", { name: "Refresh results", exact: true }).click();
  await expect(page.locator("[data-match-cards] .card").first()).toBeVisible();

  await page.locator("#open-profile").click();
  const profile = page.locator("#profile-panel");
  await profile.getByRole("button", { name: "Edit profile", exact: true }).click();
  await profile.getByLabel("Headline", { exact: true }).fill("Fresh profile version");
  const rerank = page.waitForResponse(response => matching(response.request()));
  await profile.getByRole("button", { name: "Save profile", exact: true }).click();
  const refreshed = await rerank;
  expect(refreshed.status()).toBe(200);
  expect(refreshed.request().postDataJSON()).toEqual({ filters: { sort: "best_match" } });
  await expect(profile.getByText("Saved ✓", { exact: true })).toBeVisible();
  await profile.locator("#profile-panel-close").click();

  const other = await browser.newContext({ baseURL: ORIGIN });
  try {
    await onlyLoopback(other);
    const otherPage = await other.newPage();
    await isolatedSession(otherPage, request, "match-new-user-" + info.project.name);
    const session = (await other.cookies()).find(cookie => cookie.name === "__Host-naukri247_session");
    expect(session).toBeTruthy();
    await page.context().addCookies([session!]);
    const navigated = page.waitForEvent("framenavigated", { predicate: frame => frame === page.mainFrame() && frame.url() === ORIGIN + "/jobs" });
    await page.evaluate(() => window.dispatchEvent(new Event("focus")));
    await navigated;
    await expect(page.getByRole("button", { name: "All jobs", exact: true })).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator("[data-match-cards]")).toHaveCount(0);
    await page.getByRole("button", { name: "For you", exact: true }).click();
    await expect(page.getByRole("link", { name: "Finish profile" })).toBeVisible();

    await page.getByText("Account", { exact: true }).click();
    await page.getByRole("button", { name: "Sign out", exact: true }).click();
    await expect(page).toHaveURL(/\/signin(?:\?next=%2Fjobs)?$/);
    await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "For you", exact: true })).toHaveCount(0);
    const signedOut = await page.request.post(MATCH, { headers: { origin: ORIGIN }, data: {} });
    expect([401, 403]).toContain(signedOut.status());
    expect(signedOut.headers()["cache-control"]).toBe("private, no-store");
    expect(await signedOut.text()).not.toContain("matchPercent");
    const savedSearches = await page.request.get("/api/search/preferences");
    expect(savedSearches.status()).toBe(401);
    expect(savedSearches.headers()["cache-control"]).toBe("private, no-store");
    expect(await savedSearches.json()).toEqual({ code: "signed_out" });
    const shared = await page.request.get("/jobs/9015");
    expect(shared.status()).toBe(200);
    const html = await shared.text();
    expect(html).toContain("Software Engineering Intern");
    expect(html).not.toMatch(/Why this job|matchPercent|naukri247-profile|for-you-template/);
  } finally {
    await other.close();
  }
});

test("For you shows the check note and excludes unchecked roles from its match count", async ({ page, request }, info) => {
  await isolatedSession(page, request, `ranked-check-${info.project.name}`);
  await saveProfile(page);
  const me = await (await page.request.get("/api/auth/me")).json();
  const saved = await page.request.put("/api/search/default", {
    headers: { origin: ORIGIN, "x-csrf-token": me.csrf },
    data: {
      version: 0,
      filters: {
        includeCompanies: ["Cisco", "PayPal", "Unchecked Fixture Company"],
        minimumMatchPercent: 0,
        showMore: true,
        experienceMin: null,
        experienceMax: null,
      },
    },
  });
  expect(saved.status(), await saved.text()).toBe(200);
  const { seed, midnight } = confirmationFixture();
  // Same connected rows and account on both reads. Only the browser clock advances.
  for (const [read, label] of [
    [midnight - 1, "Last checked 4 days ago"],
    [midnight, "Last checked 5 days ago"],
  ] as const) {
    await page.clock.setFixedTime(new Date(read));
    for (const theme of ["dark", "light"] as const) {
      await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
      await page.goto("/jobs");
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      const response = page.waitForResponse(r => matching(r.request()));
      await page.getByRole("button", { name: "For you", exact: true }).click();
      const result = await response;
      expect(result.status()).toBe(200);
      const { jobs } = await result.json() as { jobs: { slug: string; lastCheckedAt: string }[] };
      expect(jobs).toHaveLength(2);
      for (const id of ["9001", "9002"] as const) {
        expect(jobs.find(job => job.slug === id)?.lastCheckedAt).toBe(seed[id]);
      }
      const cards = page.locator("[data-match-cards] .card");
      const aged = cards.filter({ has: page.getByRole("heading", { name: "Platform Engineer", exact: true }) });
      const fresh = cards.filter({ has: page.getByRole("heading", { name: "Sr Software Engineer", exact: true }) });
      await expect(aged.locator(".last-checked")).toHaveText(label);
      await checkConfirmationRender(page, jobs, read, label, theme);
      await expect(fresh).toBeVisible();
      await expect(fresh.locator(".last-checked")).toHaveCount(0);
      await expect(cards).toHaveCount(2);
      await expect(page.locator("[data-match-count]")).toHaveText("2 matches");
      await expect(cards.filter({ hasText: "Unchecked Fixture" })).toHaveCount(0);
      console.log("LJ-11 checked matches", theme, new Date(read).toISOString(), jobs.length, label);
    }
    console.log("LJ-11 card, detail and For you", JSON.stringify(seed), new Date(read).toISOString(), label);
  }
});

test("All jobs scores the same opening as For you and keeps its own page and filters", async ({ page, request }, info) => {
  info.setTimeout(60_000);
  await isolatedSession(page, request, "browse-score-" + info.project.name);
  await page.goto("/jobs?q=Platform+Engineer");
  const cisco = page.locator(".cards .card").filter({ has: page.getByRole("heading", { name: "Platform Engineer", exact: true }) });
  await expect(cisco).toBeVisible();
  await expect(cisco.locator(".match-score")).toHaveCount(0);

  await saveProfile(page, 0, 15);
  const me = await (await page.request.get("/api/auth/me")).json();
  const saved = await page.request.put("/api/search/default", {
    headers: { origin: ORIGIN, "x-csrf-token": me.csrf },
    data: {
      version: 0,
      filters: { includeCompanies: ["Cisco", "BlackRock", "Fresh Co"], experienceMin: 0, experienceMax: 1, showMore: true },
    },
  });
  expect(saved.status(), await saved.text()).toBe(200);
  const document = await page.goto("/jobs?q=Platform+Engineer");
  expect(document?.headers()["cache-control"]).toBe("private, no-store");
  expect(document?.headers().vary).toContain("Cookie");
  await expect(cisco.locator(".match-score")).toHaveText(/^\d+% · (?:Possible match|Other matches)$/);
  await expect(cisco.getByText("Employer asks for 7+ years, outside your search.", { exact: true })).toBeVisible();
  await layout(page, info, "outside-range", (await page.locator("html").getAttribute("data-theme")) ?? "dark", true, "for-you-all-jobs");

  await page.goto("/jobs?q=BlackRock");
  const estimate = page.locator(".cards .card").filter({ hasText: "AI Scientist" });
  const badge = estimate.locator(".match-score");
  await expect(badge).toBeVisible();
  const allScore = await badge.innerText();
  const evidence = estimate.getByText(/^Naukri24x7 suggested 5–7 years/);
  const allEvidence = await evidence.innerText();
  await expect(estimate.getByText("Not enough information: the post gives no years of experience", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "For you", exact: true }).click();
  await expect(badge).toHaveText(allScore);
  await expect(evidence).toHaveText(allEvidence);
  await expect(estimate.getByText("Not enough information: the post gives no years of experience", { exact: true })).toBeVisible();
  await expect(cisco).toHaveCount(0);

  await page.getByRole("button", { name: "Use profile years", exact: true }).click();
  await expect(cisco).toBeVisible();
  await page.getByRole("button", { name: "All jobs", exact: true }).click();
  await expect(badge).toHaveText(allScore);
  await expect(evidence).toHaveText(allEvidence);
  await expect(page).toHaveURL("/jobs?q=BlackRock");

  await page.getByRole("button", { name: "For you", exact: true }).click();
  await page.getByRole("button", { name: "Use profile years", exact: true }).click();
  await expect(cisco).toBeVisible();
  await page.getByRole("button", { name: "Edit search", exact: true }).click();
  const editor = page.getByRole("region", { name: "Your search" });
  await editor.getByRole("button", { name: "Save as my default" }).click();
  await expect(editor.locator("[data-search-status]")).toHaveText("Default search saved.");
  await page.getByRole("button", { name: "All jobs", exact: true }).click();
  await expect(evidence).toHaveText("Naukri24x7 suggested 5–7 years, inside your search.");

  await page.goto("/jobs");
  const browse = page.locator(".cards .card");
  await expect(browse).toHaveCount(20);
  await expect(browse.locator(".match-score")).toHaveCount(20);
  const first = await browse.first().getAttribute("href");
  await page.getByRole("link", { name: "Next", exact: true }).click();
  await expect(page).toHaveURL(/after=[0-9]+_\d+&page=2$/);
  await expect(browse.first()).not.toHaveAttribute("href", first!);
  await expect(browse.first().locator(".match-score")).toBeVisible();
  await page.getByRole("link", { name: "Previous", exact: true }).click();
  await expect(browse.first()).toHaveAttribute("href", first!);
  const storage = await page.evaluate(() => JSON.stringify([Object.entries(localStorage), Object.entries(sessionStorage)]));
  expect(storage).not.toMatch(/Not enough information: the post gives no years of experience|matchPercent|Naukri24x7 suggested/);
});

test("All jobs updates visible scores after a Profile save and clears them on session loss and sign-out", async ({ page, request }, info) => {
  await isolatedSession(page, request, "browse-session-" + info.project.name);
  await saveProfile(page, 0, 1);
  await page.goto("/jobs?q=Platform+Engineer");
  const card = page.locator(".cards .card").filter({ hasText: "Platform Engineer" });
  const mismatch = card.getByText(/outside your search/);
  await expect(mismatch).toBeVisible();
  await page.locator("#open-profile").click();
  const panel = page.locator("#profile-panel");
  await panel.getByRole("button", { name: "Edit experience", exact: true }).click();
  await panel.getByLabel("Override full-time years (optional)").fill("7");
  const refreshes: string[] = [];
  page.on("request", request => {
    if (request.headers()["x-naukri247-results"] === "1" && request.url().startsWith(ORIGIN + "/jobs"))
      refreshes.push(request.url());
  });
  await panel.getByRole("button", { name: "Save profile", exact: true }).click();
  await expect(panel.getByText("Saved ✓", { exact: true })).toBeVisible();
  await panel.locator("#profile-panel-close").click();
  await expect(card.locator(".match-score")).toBeVisible();
  expect(refreshes, "one profile save refreshes All jobs once").toHaveLength(1);
  expect(new URL(refreshes[0]!).searchParams.get("q")).toBe("Platform Engineer");
  await expect(mismatch).toHaveCount(0);

  await page.context().clearCookies({ name: "__Host-naukri247_session" });
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await expect(page).toHaveURL(/\/signin\?next=/);
  await expect(page.locator("[data-browse-match]")).toHaveCount(0);

  await isolatedSession(page, request, "browse-signout-" + info.project.name);
  await saveProfile(page, 0, 1);
  await page.goto("/jobs?q=Platform+Engineer");
  await expect(card.locator(".match-score")).toBeVisible();
  await page.locator(".account-menu summary").click();
  const signout = page.waitForResponse(response => response.url() === ORIGIN + "/api/auth/signout" && response.request().method() === "POST");
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  expect((await signout).status()).toBe(200);
  await expect(page).toHaveURL(/\/signin(?:\?|$)/);
  expect((await page.request.get("/api/auth/me")).status()).toBe(401);
  await page.goBack();
  await expect(page.locator("[data-browse-match]")).toHaveCount(0);
  const preview = await page.request.get("/jobs/9002");
  expect(preview.ok()).toBe(true);
  expect(await preview.text()).not.toMatch(/data-browse-match|data-jobs-session|outside your search/);
});

test("For you score clears company and title at every card density", async ({ page, request }, info) => {
  const widths = info.project.name === "mobile-360"
    ? [320, 360, 600, 768]
    : [900, 999, 1000, 1024, 1100, 1280, 1440, 1920];
  info.setTimeout(90_000);
  await isolatedSession(page, request, "match-geometry");
  await saveProfile(page);
  const cards = page.locator("[data-match-cards] .card");
  for (const theme of ["light", "dark"]) {
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
    await page.goto("/jobs");
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    if (!(await cards.count())) await page.getByRole("button", { name: "For you", exact: true }).click();
    await expect(cards).toHaveCount(20);
    for (const state of ["closed", "open"]) {
      if (state === "open") {
        await cards.first().click();
        await expect(page.locator(".match-why")).toBeVisible();
      }
      const columns = new Set<number>();
      for (const width of widths) {
        await page.setViewportSize({ width, height: 900 });
        await page.evaluate(() => document.fonts.ready);
        await expect(cards.first()).toBeAttached();
        columns.add(await cards.first().evaluate(card =>
          getComputedStyle(card.parentElement!).gridTemplateColumns.split(" ").length));
        const collisions = await cards.evaluateAll(nodes => {
          const failures: string[] = [];
          for (const card of nodes) {
            const score = card.querySelector(".match-score")!;
            const company = card.querySelector(".match-card-title .meta")!;
            const title = card.querySelector("h2")!;
            const original = [company.textContent, title.textContent, score.textContent] as const;
            for (const sample of [original, ["21K School", "SeniorSoftwareEngineer".repeat(4), "100% · Strong match"],
              ["LongCompanyName".repeat(6), "Senior Software Engineer", "100% · Strong match"]] as const) {
              [company.textContent, title.textContent, score.textContent] = sample;
              const badge = score.getBoundingClientRect();
              for (const el of [company, title]) {
                const range = document.createRange();
                range.selectNodeContents(el);
                if ([el.getBoundingClientRect(), ...Array.from(range.getClientRects())].some(box =>
                  box.left < badge.right && box.right > badge.left && box.top < badge.bottom && box.bottom > badge.top)) {
                  failures.push(el.tagName);
                }
              }
            }
            [company.textContent, title.textContent, score.textContent] = original;
          }
          return failures;
        });
        expect(collisions, theme + " " + state + " " + width).toEqual([]);
        if ([360, 768, 1024, 1280, 1920].includes(width)) {
          await layout(page, info, "gallery-" + state, theme);
        }
      }
      if (state === "closed") {
        const required = info.project.name === "mobile-360" ? [1, 2] : [3, 4];
        expect([...columns]).toEqual(expect.arrayContaining(required));
      }
    }
    await page.getByRole("link", { name: "Back to results" }).click();
  }
});

test("four and five saved skills show keyboard-accessible next steps", async ({ page, request }, info) => {
  info.setTimeout(90_000);
  const width = info.project.name === "mobile-360" ? 390 : 1280;
  await page.setViewportSize({ width, height: 900 });
  for (const theme of ["dark", "light"]) {
    await isolatedSession(page, request, `skills-${width}-${theme}`);
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
    for (const version of [0, 1]) {
      const me = await (await page.request.get("/api/auth/me")).json();
      const save = await page.request.put("/api/profile", {
        headers: { origin: ORIGIN, "x-csrf-token": me.csrf },
        data: { version, profile: { skills: CLIENT_PROFILE.skills.slice(0, 4 + version) } },
      });
      expect(save.status(), await save.text()).toBe(200);
      await page.goto("/jobs");
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      const tab = page.getByRole("button", { name: "For you", exact: true });
      const note = page.locator("[data-search-any]");
      const noteLayout = () => note.evaluate(el => {
        const years = document.querySelector("[data-search-experience]")!;
        const style = getComputedStyle(el);
        const reference = getComputedStyle(years);
        return {
          offset: el.getBoundingClientRect().top - years.getBoundingClientRect().top,
          sameStyle: style.color === reference.color && style.lineHeight === reference.lineHeight,
        };
      });
      let loading: Awaited<ReturnType<typeof noteLayout>> | undefined;
      if (version === 1) {
        await page.evaluate(() => document.fonts.ready);
        await page.route(MATCH_ROUTE, async route => {
          loading = await noteLayout();
          await route.continue();
        }, { times: 1 });
      }
      await tab.focus();
      await page.keyboard.press("Enter");
      const target = version === 0 ? page.getByRole("link", { name: "Add skills" })
        : page.getByRole("button", { name: "Edit search", exact: true });
      const text = version === 0 ? "Add at least 5 skills to your profile to see your matches."
        : "Showing any role, place and work mode. Choose yours in Edit search.";
      await expect(page.getByText(text, { exact: true })).toBeVisible();
      await expect(target).toBeVisible();
      if (version === 1) {
        await expect(page.locator("[data-match-count]")).toHaveText(/match(es)?$/);
        const loaded = await noteLayout();
        expect(loaded.sameStyle).toBe(true);
        expect(loaded.offset).toBeGreaterThan(0);
        expect(loaded).toEqual(loading);
      }
      await layout(page, info, version === 0 ? "add-skills" : "any-preference", theme);
      for (let i = 0; i < 30 && !await target.evaluate(el => el === document.activeElement); i++)
        await page.keyboard.press("Tab");
      await expect(target).toBeFocused();
      await page.keyboard.press("Enter");
      if (version === 0) {
        await expect(page).toHaveURL("/profile?edit=1");
      } else {
        await expect(page.locator("[data-search-toggle]")).toHaveAttribute("aria-expanded", "true");
      }
    }
  }
});

test("identical openings stay addressable in both lists and the saved catalog", async ({ page, request }, info) => {
  info.setTimeout(120_000);
  const fixture = async (state: string) => {
    expect((await request.get("http://127.0.0.1:8799/same-openings?state=" + state)).status()).toBe(200);
  };
  const width = info.project.name === "mobile-360" ? 360 : 1280;
  await page.setViewportSize({ width, height: 900 });
  for (const theme of ["light", "dark"] as const) {
    const shift = theme === "light" ? 0 : 200;
    const shot = (state: string) => layout(page, info, "openings-" + state, theme);
    await isolatedSession(page, request, "openings-" + theme);
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: ORIGIN }]);
    await saveProfile(page);
    await page.goto("/jobs?q=PayPal");
    await expect(page.locator(".cards .card").first()).toBeVisible();
    await expect(page.locator(".opening-count")).toHaveCount(0);
    await shot("single");
    try {
      await fixture(theme);
      await page.goto("/jobs?q=Copperline");
      await expect(page.locator(".cards .card")).toHaveCount(3);
      await expect(page.getByText("63 openings", { exact: true })).toBeVisible();
      await expect(page.getByText(/3 jobs · 77 openings/)).toBeVisible();
      await shot("browse");
      await page.goto("/jobs?q=Copperline+63");
      await expect(page.getByText(/1 job · 63 openings/)).toBeVisible();
      await shot("one");
      await page.goto("/jobs/" + (71692 + shift) + "?from=%2Fjobs%3Fq%3DPayPal");
      await expect(page.locator("[data-outside-results]")).toBeVisible();
      await expect(page.locator(".cards .card[aria-current]")).toHaveCount(0);
      await shot("outside");
      await page.goto("/jobs?q=Copperline");
      await page.getByRole("button", { name: "For you", exact: true }).click();
      await expect(page.locator("[data-match-cards] .opening-count")).toHaveCount(3);
      await expect(page.locator("[data-match-count]")).toHaveText(/jobs · [\d,]+ openings/);
      await shot("ranked");
      for (const size of [2, 12, 63]) {
        const id = 71000 + shift + 10 * size + 1;
        await page.goto("/jobs/" + id + "?from=%2Fjobs%3Fq%3DCopperline");
        const title = page.getByRole("heading", { name: size + " identical openings", exact: true });
        await expect(title).toBeVisible();
        const links = page.locator(".identical-openings a:visible");
        await expect(links).toHaveCount(Math.min(10, size));
        await expect(links.first()).toHaveAttribute("href", "https://example.test/apply/" + (id - 1));
        const current = page.locator('.cards .card[aria-current="page"]');
        await expect(current).toHaveAttribute("href", new RegExp("^/jobs/" + (id - 1) + "[?]"));
        await expect(page.locator("[data-outside-results]")).toHaveCount(0);
        const position = await current.evaluate(card =>
          Array.from(document.querySelectorAll(".cards .card")).indexOf(card) + 1);
        await expect(page.locator(".job-step-count")).toHaveText(position + " of 3");
        await shot(String(size));
        for (let n = 10; n < size; n += 10) {
          await page.locator("[data-more-openings]").click();
          await expect(links).toHaveCount(Math.min(n + 10, size));
          if (n === 10) await shot(size + "-more");
        }
        await expect(page.locator("[data-more-openings]:visible")).toHaveCount(0);
        if (size !== 2) continue;
        for (const action of ["save", "applied"]) {
          await page.locator('[data-track-action="' + action + '"]').click();
          await expect(page.locator("[data-track-status]")).toHaveText(action === "save" ? "Saved in your tracker." : "Applied in your tracker.");
          if (action === "applied") {
            await expect(page.getByRole("heading", { name: "Status timeline" })).toBeVisible();
            await expect(page.getByText(/Closed on/)).toHaveCount(0);
          } else {
            await expect(page.locator(`.card[href^="/jobs/${71021 + shift}?"]`)).toHaveCount(1);
          }
          await shot(action);
          await page.goto("/jobs?q=Copperline");
          const pinned = page.locator(`.card[href^="/jobs/${71021 + shift}?"]`);
          await expect(pinned).toBeVisible();
          await pinned.click();
          await expect(page.locator(`#job-panel[data-job-id="${71021 + shift}"]`)).toBeVisible();
        }
      }
      // Hide one of the ten displayed siblings between detail requests.
      await page.goto("/jobs/" + (71121 + shift));
      const me = await (await page.request.get("/api/auth/me")).json();
      const change = async (action: string) => {
        const answer = await page.request.put("/api/tracker/jobs/" + (71120 + shift), {
          headers: { origin: ORIGIN, "x-csrf-token": me.csrf }, data: { action },
        });
        expect(answer.status()).toBe(200);
      };
      await change("hide");
      await page.locator("[data-more-openings]").click();
      await expect(page.getByRole("heading", { name: "11 identical openings" })).toBeVisible();
      await expect(page.locator(`[data-opening="${71120 + shift}"]`)).toHaveCount(0);
      await expect(page.locator(".identical-openings a")).toHaveCount(10);
      await shot("changed");
      await page.locator("[data-more-openings]").click();
      await expect(page.locator(".identical-openings a")).toHaveCount(11);
      await change("show");
      await fixture("saved");
      await page.goto("/jobs?q=Copperline");
      await expect(page.locator(".cards .opening-count")).toHaveCount(3);
      await expect(page.locator(`.card[href^="/jobs/${71021 + shift}?"]`)).toBeVisible();
      await expect(page.getByText(/3 jobs · 77 openings/)).toBeVisible();
      await shot("saved-copy");
      await page.goto("/jobs/" + (71631 + shift) + "?from=%2Fjobs%3Fq%3DCopperline");
      await expect(page.getByRole("heading", { name: "63 identical openings" })).toBeVisible();
      await expect(page.locator('.cards .card[aria-current="page"]')).toHaveAttribute("href",
        new RegExp("^/jobs/" + (71630 + shift) + "[?]"));
      await expect(page.locator("[data-outside-results]")).toHaveCount(0);
      await shot("saved-detail");
      // Only fail the next link batch. A concurrent panel prefetch can use the same URL.
      const detailUrl = "**/jobs/" + (71631 + shift);
      await page.route(detailUrl, route => route.request().headers()["x-naukri247-opening-offset"] === "10"
        ? route.fulfill({ status: 503 }) : route.fallback());
      await Promise.all([
        page.waitForResponse(response => response.status() === 503 &&
          response.request().headers()["x-naukri247-opening-offset"] === "10"),
        page.locator("[data-more-openings]").click(),
      ]);
      await page.unroute(detailUrl);
      await expect(page.getByText("Couldn’t load more openings. Try again.")).toBeVisible();
      await shot("saved-retry");
      await page.locator("[data-more-openings]").click();
      await expect(page.locator(".identical-openings a")).toHaveCount(20);
      await shot("saved-more");
      // A saved representative can be far outside the ten links in the panel.
      const last = 71692 + shift;
      const pin = await page.request.put("/api/tracker/jobs/" + last, {
        headers: { origin: ORIGIN, "x-csrf-token": me.csrf }, data: { action: "save" },
      });
      expect(pin.status()).toBe(200);
      await page.goto("/jobs/" + (71631 + shift) + "?from=%2Fjobs%3Fq%3DCopperline");
      await expect(page.locator(`[data-opening="${last}"]`)).toHaveCount(0);
      await expect(page.locator('.cards .card[aria-current="page"]')).toHaveAttribute("href",
        new RegExp("^/jobs/" + last + "[?]"));
      await expect(page.locator("[data-outside-results]")).toHaveCount(0);
      await shot("saved-pinned");
    } finally {
      await fixture("clear");
    }
  }
});
