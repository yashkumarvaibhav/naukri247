import type { Page, Request, TestInfo } from "@playwright/test";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, test } from "./ci-test.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Matching needs the connected API");
const ORIGIN = "http://127.0.0.1:4173";
const MATCH = "/api/matching/jobs";
const MATCH_ROUTE = "**/api/matching/jobs";
const skills = (names: string[]) => names.map(name => ({ name }));
const CLIENT_PROFILE = {
  basics: { name: "Matching Fixture", city: "Bengaluru" },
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

async function saveProfile(page: Page, version = 0): Promise<void> {
  const me = await (await page.request.get("/api/auth/me")).json();
  const save = await page.request.put("/api/profile", {
    headers: { origin: ORIGIN, "x-csrf-token": me.csrf },
    data: { version, profile: CLIENT_PROFILE },
  });
  expect(save.status(), await save.text()).toBe(200);
  expect((await save.json()).computed.complete).toBe(true);
}

async function layout(page: Page, info: TestInfo, state: string, theme: string, capture = true): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  const width = page.viewportSize()!.width;
  const overflow = await page.locator("html,body,.browse,.results,.filters-rail,.matching-band,.card,.job-panel,.job-panel-scroll,.match-why")
    .evaluateAll(elements => elements.filter(el => el.clientWidth > 0 && el.scrollWidth > el.clientWidth + 1)
      .map(el => el.className || el.tagName));
  expect(overflow, `${state} in ${theme} at ${width}px`).toEqual([]);
  if (capture) {
    const name = `for-you-${state}-${theme}-${width}`;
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
    expect(first.request().postDataJSON()).toEqual({ filters: {} });
    expect((await first.request().allHeaders())["x-csrf-token"]).toBeTruthy();
    const snapshot = await first.json();
    expect(snapshot.next).toBeTruthy();
    expect(snapshot.hasShowMore).toBe(true);
    await expect(cards).toHaveCount(20);
    await expect(page).toHaveURL("/jobs");
    const intern = cards.filter({ has: page.getByRole("heading", { name: "Software Engineering Intern" }) });
    await expect(intern.locator(".fresher-badge")).toHaveText("Internship");
    await expect(intern.locator(".match-score")).toHaveText(/^\d+% · (?:Strong|Good|Possible) match$/);
    await expect(cards.getByText(/Naukri24x7 suggested/)).toHaveCount(1);
    await layout(page, info, "list", theme);

    await intern.click();
    await expect(reasons.getByText(/Matched skills · /)).toContainText("PostgreSQL");
    await expect(reasons.getByText(/Also asks for · /)).toContainText("Kafka");
    await expect(reasons.getByText(/Bengaluru/)).toBeVisible();
    await expect(page.getByRole("heading", { name: "About the job" })).toBeAttached();
    await expect(page.getByRole("navigation", { name: "Jobs on this page" })).toContainText("of 20");
    await layout(page, info, "why-this-job", theme);
    await page.getByRole("button", { name: "Next job" }).click();
    await expect(page.locator("#job-panel-title")).not.toHaveText("Software Engineering Intern");
    await expect(reasons).toBeVisible();
    await page.getByRole("link", { name: "Back to results" }).click();
    await expect(reasons).toHaveCount(0);

    expect((await request.get("http://127.0.0.1:8799/advance?seconds=1861")).status()).toBe(200);
    const expired = page.waitForResponse(response => matching(response.request()) && response.status() === 410);
    await page.getByRole("button", { name: "Load more jobs" }).scrollIntoViewIfNeeded();
    expect((await expired).request().postDataJSON()).toEqual({ filters: {}, cursor: snapshot.next });
    await expect(cards).toHaveCount(20);
    const refresh = page.getByRole("button", { name: "Refresh results" });
    await refresh.scrollIntoViewIfNeeded();
    await layout(page, info, "refresh-results", theme);
    const renewed = page.waitForResponse(response => matching(response.request()));
    await refresh.click();
    expect((await renewed).request().postDataJSON()).toEqual({ filters: {} });
    await expect(refresh).toBeHidden();
    await expect(cards.first()).toBeVisible();

    if (width === 1440) {
      for (const extraWidth of [1280, 1920]) {
        await page.setViewportSize({ width: extraWidth, height: 900 });
        await layout(page, info, "list", theme, false);
      }
      await page.setViewportSize({ width, height: 900 });
    }
    const url = new URL(page.url());
    expect(url.search).toBe("");
    const storage = await page.evaluate(() => [...Object.entries(localStorage), ...Object.entries(sessionStorage)]);
    expect(storage.every(([key]) => /^naukri247-(results|filters)$/.test(key))).toBe(true);
    expect(JSON.stringify(storage)).not.toContain(snapshot.next);
  }
});

test("appends the same search, refreshes arrivals, and edits private filters", async ({ page, request }, info) => {
  await isolatedSession(page, request, "match-paging-" + info.project.name);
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
  expect(second.request().postDataJSON()).toEqual({ filters: {}, cursor: first.next });
  const next = await second.json();
  await expect(cards).toHaveCount(first.jobs.length + next.jobs.length);
  expect((await cards.evaluateAll(items => items.map(card => card.getAttribute("href")))).slice(0, 20)).toEqual(original);
  await expect(page.getByRole("button", { name: "New jobs — refresh" })).toBeVisible();
  await expect(page.getByText(/ranked the newest 20,000 eligible jobs/)).toBeVisible();
  await page.getByRole("button", { name: "Narrow search" }).click();
  await expect(page.getByLabel("Posted within")).toBeFocused();
  await page.getByLabel("Locations", { exact: true }).fill("Bengaluru");
  const filtered = page.waitForResponse(response => matching(response.request()));
  await page.getByRole("button", { name: "Apply filters", exact: true }).click();
  expect((await filtered).request().postDataJSON()).toEqual({ filters: { locations: ["Bengaluru"] } });
  await expect(page.getByRole("button", { name: "New jobs — refresh" })).toBeHidden();
  await expect(page).toHaveURL("/jobs");
  const saved = await (await page.request.get("/api/profile")).json();
  expect(saved.version).toBe(1);
  expect(saved.profile.preferences.locations).toEqual(CLIENT_PROFILE.preferences.locations);

  const more = page.getByRole("button", { name: "Show more", exact: true });
  await expect(more).toBeVisible();
  const shown = page.waitForResponse(response => matching(response.request()));
  await more.click();
  expect((await shown).request().postDataJSON()).toEqual({ filters: { locations: ["Bengaluru"], showMore: true } });
  await expect(page.getByRole("heading", { name: "Other matches", exact: true })).toBeVisible();
});
