import type { Page, TestInfo } from "@playwright/test";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, test } from "./ci-test.ts";

const origin = "http://127.0.0.1:4173";
const actions = (page: Page) => page.getByRole("region", { name: "Job actions" });
const context = (page: Page) => page.getByRole("dialog", { name: "Application tracker" });
const panel = (page: Page) => page.locator("#job-panel");

async function update(page: Page, url: string, data: object) {
  const identity = await (await page.request.get("/api/auth/me")).json();
  const response = await page.request.put(url, { data, headers: { origin, "x-csrf-token": identity.csrf } });
  expect(response.status()).toBe(200);
  return response.json();
}

async function capture(page: Page, info: TestInfo, surface: string, theme: string) {
  await page.evaluate(() => document.fonts.ready);
  const overflowing = await page.locator("html,body,.jobs-shell,.job-panel,.job-panel-scroll,.job-tracker,.tracker-panel,.tracker-body,.tracker-board,.tracker-lane,.tracker-fields")
    .evaluateAll(elements => elements.filter(el => el.clientWidth > 0 && el.scrollWidth > el.clientWidth + 1)
      .map(el => el.id || el.className || el.tagName));
  expect(overflowing).toEqual([]);
  const name = `tracker-${surface}-${theme}-${page.viewportSize()!.width}`;
  const path = info.outputPath(name + ".png");
  await page.screenshot({ path, animations: "disabled" });
  await info.attach(name, { path, contentType: "image/png" });
}

test("signed-out tracker opens a sign-in prompt with the intended return", async ({ page }) => {
  await page.goto("/tracker");
  await expect(page).toHaveURL(/\/signin\?/);
  expect(new URL(page.url()).searchParams.get("next")).toBe("/jobs?pane=tracker");
});

test.describe("connected tracker", () => {
  test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Needs the connected API");
  test.use({ timezoneId: "America/Los_Angeles" });

  test("actions, private editor, timeline and context slot at both widths and themes", async ({ page, request }, info) => {
    info.setTimeout(120_000);
    const width = info.project.name === "mobile-360" ? 360 : 1440;
    await page.setViewportSize({ width, height: 940 });
    for (const theme of ["dark", "light"] as const) {
      await isolatedSession(page, request, `tracker-${width}-${theme}`);
      await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
      await update(page, "/api/tracker/jobs/9002", { action: "save" });
      await update(page, "/api/tracker/jobs/9003", { action: "applied" });
      const offered = await update(page, "/api/tracker/jobs/9004", { action: "applied" });
      await update(page, "/api/tracker/" + offered.entry.id, { version: 1, status: "offer" });

      await page.goto("/jobs/9001");
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await expect(panel(page).getByRole("heading", { name: "Sr Software Engineer" })).toBeVisible();
      await expect(actions(page).getByRole("button", { name: "Not interested" })).toBeVisible();
      await capture(page, info, "job-actions", theme);
      await actions(page).getByRole("button", { name: "Save", exact: true }).click();
      await expect(actions(page).getByText("Saved in your tracker.")).toBeVisible();
      await actions(page).getByRole("button", { name: "Applied", exact: true }).click();

      const tracker = context(page);
      await expect(tracker.getByRole("heading", { name: "Status timeline" })).toBeVisible();
      await expect(tracker.getByRole("combobox", { name: "Status", exact: true })).toHaveValue("applied");
      await expect(tracker.getByLabel("Applied date")).not.toHaveValue("");
      await tracker.getByRole("combobox", { name: "Status", exact: true }).selectOption("interview");
      await tracker.getByLabel("Where applied (link)").fill("https://example.test/applications/platform");
      await tracker.getByLabel("Referral person").fill("Fixture Referrer");
      await tracker.getByLabel("Referral contact").fill("fixture@example.test");
      await tracker.getByLabel("Referral status").selectOption("referred");
      await tracker.getByLabel("Notes", { exact: true }).fill("Review API design and write down two example projects.");
      await tracker.getByLabel("Next step", { exact: true }).fill("Prepare for system design");
      await tracker.getByLabel("Next step date").fill("2026-12-12");
      await tracker.getByLabel("Resume version").fill("Platform v2");
      if (theme === "dark") {
        const entryRoute = /\/api\/tracker\/[a-f0-9-]{36}$/;
        await page.route(entryRoute, route => route.request().method() === "PUT"
          ? route.fulfill({ status: 503, json: { code: "unavailable" } }) : route.continue());
        await tracker.getByRole("button", { name: "Save changes" }).click();
        await expect(tracker.getByText("Changes couldn’t be saved. Your draft is still here.")).toBeVisible();
        await expect(tracker.getByLabel("Resume version")).toHaveValue("Platform v2");
        await expect(tracker.locator(".tracker-timeline li strong")).toHaveText(["Applied", "Saved"]);
        await page.unroute(entryRoute);
        await tracker.getByRole("button", { name: "Try again" }).click();
      } else await tracker.getByRole("button", { name: "Save changes" }).click();
      await expect(tracker.getByText("Changes saved.")).toBeVisible();
      await expect(tracker.locator(".tracker-timeline li strong")).toHaveText(["Interview", "Applied", "Saved"]);
      await tracker.locator(".tracker-body").evaluate(element => { element.scrollTop = 0; });
      await capture(page, info, "editor", theme);

      await tracker.getByRole("button", { name: "All applications" }).click();
      await expect(tracker.getByRole("heading", { name: "Application tracker" })).toBeVisible();
      const card = tracker.getByRole("region", { name: "Interview" }).getByRole("button", { name: /Sr Software Engineer/ });
      await expect(card).toBeVisible();
      await expect(card.locator('time[datetime="2026-12-12"]')).toHaveText("12 Dec 2026");
      const columns = await tracker.locator(".tracker-board").evaluate(element => getComputedStyle(element).gridTemplateColumns.split(" ").length);
      expect(columns).toBe(width === 360 ? 1 : 2);
      await capture(page, info, width === 360 ? "list" : "board", theme);

      await tracker.getByRole("button", { name: "Profile", exact: true }).click();
      await expect(page.locator("#profile-panel")).toHaveCount(1);
      await expect(page.getByRole("dialog", { name: /profile/i }).locator("#profile-identity-name")).toBeVisible();
      expect(new URL(page.url()).searchParams.get("pane")).toBe("profile");
      await page.locator("#profile-panel").getByRole("button", { name: "Tracker", exact: true }).click();
      await expect(tracker.getByRole("heading", { name: "Application tracker" })).toBeVisible();
      await tracker.getByRole("button", { name: "Back to job" }).click();
      await expect(tracker).toHaveCount(0);
      await expect(panel(page).getByRole("heading", { name: "Sr Software Engineer" })).toBeFocused();
    }
  });

  test("backdating an application updates the Applied timeline step without reloading", async ({ page, request }, info) => {
    await isolatedSession(page, request, "tracker-backdate-" + info.project.name);
    await page.goto("/jobs/9001");
    await actions(page).getByRole("button", { name: "Applied", exact: true }).click();

    const tracker = context(page);
    const appliedDate = tracker.getByLabel("Applied date");
    const appliedStep = tracker.locator(".tracker-timeline li")
      .filter({ has: page.getByText("Applied", { exact: true }) }).locator("time");
    await expect(appliedStep).toBeVisible();
    const originalDate = await appliedDate.inputValue();
    await expect(appliedStep).toHaveAttribute("datetime", originalDate);
    const originalText = await appliedStep.innerText();

    await appliedDate.fill("2026-11-09");
    await tracker.getByRole("combobox", { name: "Status", exact: true }).selectOption("rejected");
    const save = tracker.getByRole("button", { name: "Save changes" });
    await save.click();
    await expect(tracker.getByText("Changes saved.")).toBeVisible();
    await expect(appliedDate).toHaveValue("2026-11-09");
    await expect(appliedStep).toHaveAttribute("datetime", "2026-11-09");
    await expect(appliedStep).toHaveText("9 Nov 2026");

    await appliedDate.fill("");
    await save.click();
    await expect(tracker.getByText("Changes saved.")).toBeVisible();
    await expect(appliedStep).toHaveAttribute("datetime", originalDate);
    await expect(appliedStep).toHaveText(originalText);
  });

  test("hide rolls back on failure, persists across reads and undoes in Browse and For you", async ({ page, request }, info) => {
    info.setTimeout(95_000);
    await isolatedSession(page, request, "tracker-hide-" + info.project.name);
    await update(page, "/api/profile", { version: 0, profile: {
      basics: { name: "Matching Fixture", headline: "Backend engineer", city: "Bengaluru" },
      experienceOverride: 15,
      projects: [{ title: "Fixture project", oneLiner: "A small API" }],
      skills: ["Go", "PostgreSQL", "Docker", "Java", "Python"].map(name => ({ name })),
      preferences: { roles: ["backend"], jobTypes: ["full_time", "internship", "contract", "part_time"],
        workModes: ["remote", "hybrid", "onsite"], locations: ["Bengaluru", "Pune", "Mumbai"], remoteIndia: true },
    } });
    await page.goto("/jobs");
    const first = page.locator(".cards a.card").first();
    const href = await first.getAttribute("href");
    const jobId = /^\/jobs\/([^?]+)/.exec(href ?? "")?.[1];
    expect(jobId).toBeTruthy();
    const card = page.locator(`.cards a.card[href^="/jobs/${jobId}?"]`);
    await card.click();
    const hide = actions(page).getByRole("button", { name: "Hide", exact: true });
    // The initial job-state read paints aria-pressed. Let it finish before testing rollback.
    await expect(hide).toHaveAttribute("aria-pressed", "false");
    let release = () => {};
    const hold = new Promise<void>(resolve => { release = resolve; });
    const mutation = "**/api/tracker/jobs/" + jobId;
    await page.route(mutation, async route => {
      if (route.request().method() !== "PUT") return route.continue();
      await hold;
      await route.fulfill({ status: 503, json: { code: "unavailable" } });
    });
    await hide.click();
    await expect(card).toHaveAttribute("hidden", "");
    release();
    await expect(actions(page).getByText("That change couldn’t be saved.")).toBeVisible();
    await expect(card).not.toHaveAttribute("hidden", "");
    await page.unroute(mutation);
    await actions(page).getByRole("button", { name: "Try again" }).click();
    await expect(actions(page).getByText("Job hidden from your results.")).toBeVisible();
    await expect(card).toHaveCount(0);
    await page.reload();
    await expect(actions(page).getByRole("button", { name: "Undo", exact: true })).toBeVisible();
    await expect(card).toHaveCount(0);
    await actions(page).getByRole("button", { name: "Undo", exact: true }).click();
    await expect(card).toHaveCount(1);
    await panel(page).getByRole("button", { name: "Close job" }).click();

    await page.getByRole("button", { name: "For you", exact: true }).click();
    const ranked = page.locator("[data-match-cards] .card");
    await expect(ranked.first()).toBeVisible();
    const rankedHref = await ranked.first().getAttribute("href");
    const rankedId = /^\/jobs\/([^?]+)/.exec(rankedHref ?? "")?.[1];
    const rankedCard = page.locator(`[data-match-cards] .card[href^="/jobs/${rankedId}?"]`);
    await rankedCard.click();
    const notInterested = actions(page).getByRole("button", { name: "Not interested", exact: true });
    await expect(notInterested).toHaveAttribute("aria-pressed", "false");
    await notInterested.click();
    await expect(actions(page).getByText("Marked not interested.")).toBeVisible();
    await expect(rankedCard).toHaveCount(0);
    await actions(page).getByRole("button", { name: "Undo", exact: true }).click();
    await expect(rankedCard).toHaveCount(1);
  });

  test("a tracker response arriving after cookie clearing leaves the shared preview signed out", async ({ page, request }, info) => {
    await isolatedSession(page, request, "tracker-late-" + info.project.name);
    const endpoint = "**/api/tracker/jobs/9001";
    let observed!: (status: number) => void;
    const upstream = new Promise<number>(resolve => { observed = resolve; });
    let release!: () => void;
    const hold = new Promise<void>(resolve => { release = resolve; });
    await page.route(endpoint, async route => {
      const response = await route.fetch();
      observed(response.status());
      await hold;
      await route.fulfill({ response });
    });
    const late = page.waitForResponse(response => response.url().endsWith("/api/tracker/jobs/9001"));
    try {
      await page.goto("/jobs/9001");
      expect(await upstream).toBe(200);
      await page.context().clearCookies();
    } finally {
      release();
    }
    expect(await (await late).headerValue("set-cookie")).toBeNull();
    await page.goto("/jobs/9001");
    await expect(page.locator(".shared-preview h1")).toHaveText("Sr Software Engineer");
    await expect(page.getByRole("link", { name: "Sign in to see the full job and apply" })).toBeVisible();
  });

  test("tracker list retries a temporary outage without losing the Jobs page", async ({ page, request }, info) => {
    await isolatedSession(page, request, "tracker-retry-" + info.project.name);
    await page.route("**/api/tracker", route => route.fulfill({ status: 503, json: { code: "unavailable" } }));
    await page.goto("/jobs?pane=tracker");
    await expect(context(page).getByText("Your tracker is taking a break. Try again in a moment.")).toBeVisible();
    await page.unroute("**/api/tracker");
    await context(page).getByRole("button", { name: "Try again" }).click();
    await expect(context(page).getByRole("heading", { name: "Start with a job" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(context(page)).toHaveCount(0);
    await expect(page.locator("#open-tracker")).toBeFocused();
  });
});
