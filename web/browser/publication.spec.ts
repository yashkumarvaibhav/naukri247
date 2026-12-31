import { writeFile } from "node:fs/promises";
import { expect, test } from "./ci-test.ts";
import { emptyQuery } from "../src/filter.ts";
import { JOB_PANEL_SCRIPT } from "../src/panel.ts";
import { TRACKER_SCRIPT } from "../src/tracker.ts";
import { renderJobs, renderJobFrame, renderJobPanel, type ListView } from "../src/render.ts";
import type { Publication } from "../src/publication.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI === "1", "Synthetic gallery in web Actions");

test.use({ timezoneId: "America/Los_Angeles" });
const facts: (Publication | undefined)[] = [
  { kind: "posted", source: "heading", precision: "day", value: "2026-12-17", approximate: false },
  { kind: "posted", source: "lever.createdAt", precision: "instant", value: "2026-12-16", approximate: false },
  { kind: "posted", source: "legacy.posted_at", precision: "unknown", value: "2026-12-15", approximate: false },
  { kind: "first_seen", source: "first_seen_at", precision: "instant", value: "2026-12-19", approximate: false },
  { kind: "online_since", source: "createdAt", precision: "instant", value: "2026-12-12", approximate: false },
  { kind: "posted", source: "relative", precision: "day", value: "2026-12-05", approximate: true },
  { kind: "posted", source: "relative", precision: "week", value: "2026-12-01", approximate: true },
  { kind: "online_since", source: "relative", precision: "day", value: "2026-11-21", approximate: true },
  { kind: "posted", source: "relative", precision: "month", value: "2026-10", approximate: true },
  { kind: "posted", source: "relative", precision: "year", value: "2023", approximate: true },
  undefined,
  { kind: "posted", source: "datePosted", precision: "month", value: "2026-09", approximate: false },
  { kind: "posted", source: "datePosted", precision: "year", value: "2024", approximate: false },
  { kind: "posted", source: "heading", precision: "day", value: "2026-12-29", approximate: false },
  { kind: "first_seen", source: "first_seen_at", precision: "instant", value: "2026-12-28", approximate: false },
  { kind: "posted", source: "heading", precision: "day", value: "2026-12-30", approximate: false },
  undefined, // Old API or ten-field outage row with the exact same clock as the legacy fact.
];
// Independent of the formatter, the browser timezone and the host running Playwright.
const expected = [
  "Posted 2026-12-17 · 12 days ago",
  "Posted 2026-12-16 · 13 days ago",
  "Posted 2026-12-15 · 14 days ago",
  "First seen by us 2026-12-19 · 10 days ago",
  "Online since at least 2026-12-12 · at least 17 days ago",
  "Posted 2026-12-05 (approximate) · about 24 days ago",
  "Posted week of 2026-12-01 (approximate) · about 4 weeks ago",
  "Online since at least 2026-11-21 (approximate) · at least about 38 days ago",
  "Posted 2026-10 (approximate) · about 2 months ago",
  "Posted 2023 (approximate) · about 3 years ago",
  "Date unavailable",
  "Posted 2026-09 · 3 months ago",
  "Posted 2024 · 2 years ago",
  "Posted 2026-12-29 · today",
  "First seen by us 2026-12-28 · 1 day ago",
  "Posted 2026-12-30",
  "Date unavailable",
];
const jobs = facts.map((publication, index) => ({
  id: String(index + 1), slug: String(index + 1), title: "Platform Engineer " + (index + 1),
  company: "Northwind Labs", locations: ["Bengaluru"], experienceMin: 1, experienceMax: 3,
  domains: ["software_it" as const], jobType: "full-time" as const, applyUrl: "https://example.test/jobs",
  postedAt: index === 16 || publication?.source === "legacy.posted_at" ? "2026-12-14T18:30:00Z"
    : publication?.kind === "posted" && !publication.approximate && publication.value.length === 10 ? publication.value + "T00:00:00Z" : null,
  ...(index === 16 ? { lastCheckedAt: "2026-12-24T12:00:00Z" } : {}),
  publication, matchPercent: 82, band: "Strong match", reasons: { matchedSkills: ["Java"], missingSkills: [], experience: "1–3 years" },
}));
const entries = jobs.map(job => ({ id: job.id, jobId: job.id, title: job.title, company: job.company, location: "Bengaluru",
  status: "saved", version: 1, publication: job.publication ?? null, timeline: [], jobLink: job.applyUrl, description: "Build reliable services.",
  closedOn: job.publication ? null : "2026-12-23", keptUntil: job.publication ? null : "2027-06-23",
  appliedOn: null, nextStep: null, nextStepOn: null, suggestNoReply: false }));

for (const theme of ["light", "dark"] as const) {
  test("publication gallery " + theme, async ({ page }, info) => {
    test.setTimeout(240_000);
    const midnight = new Date("2026-12-28T18:30Z");
    await page.clock.setFixedTime(midnight);
    async function restoreAt(time: Date) {
      await page.clock.setFixedTime(time);
      await page.evaluate(() => window.dispatchEvent(new Event("pageshow")));
    }
    const errors: string[] = [];
    page.on("pageerror", error => errors.push(error.message));
    const session = { authenticated: true, profilePrompt: false, sessionId: "fixture", csrf: "fixture" };
    const chrome = { theme, account: true, returnTo: "/jobs", jobsSession: session.sessionId };
    const view: ListView = { live: true, jobs, page: 1, total: jobs.length, pageCount: 1,
      problem: "none", savedAt: null, firstHref: "/jobs", prevHref: null, nextHref: null, lastHref: null, typePaused: false };
    await page.route("**/api/auth/me", route => route.fulfill({ json: session }));
    await page.route("**/api/search/preferences", route => route.fulfill({ json: {
      profileFilters: {}, profileExperienceYears: 2, defaultSearch: null, saved: [], roles: [],
    } }));
    await page.route("**/api/matching/jobs", route => route.fulfill({ json: { jobs, next: null, snapshotCount: jobs.length } }));
    await page.route("**/api/tracker**", route => {
      const key = new URL(route.request().url()).pathname.split("/").pop();
      return route.fulfill({ json: key === "session" ? session : key === "tracker" ? entries : entries[Number(key) - 1] });
    });
    let pausePanel: Promise<void> | undefined;
    let offlinePanel = false;
    await page.route(url => /^\/jobs(\/\d+)?$/.test(url.pathname), async route => {
      if (route.request().headers()["x-naukri247-panel"]) await pausePanel;
      const url = new URL(route.request().url());
      const job = jobs[Number(url.pathname.split("/")[2]) - 1];
      const offline = url.searchParams.has("offline") || offlinePanel;
      const savedAt = offline ? "2026-12-21T12:00:00Z" : null;
      const open = job ? { selectedId: job.id, documentTitle: job.title,
        panel: renderJobPanel(job, "/jobs", url.origin, savedAt, offline) } : null;
      if (open && (url.searchParams.has("layout") || url.searchParams.has("no-list"))) {
        const standalone = url.searchParams.get("layout") === "job";
        return route.fulfill({ contentType: "text/html", body: renderJobFrame(open.panel, chrome, open.documentTitle,
          standalone ? "" : "We can't reach our servers right now, and there's no saved list to show. Try again in a moment.",
          standalone ? "job" : undefined) });
      }
      return route.fulfill({ contentType: "text/html", body: route.request().headers()["x-naukri247-panel"] && open
        ? open.panel : renderJobs(emptyQuery(), { ...view, live: !offline, partial: offline, savedAt }, chrome, open) });
    });
    const gallery: string[] = [];
    async function capture(screen: string, i: number) {
      const fact = facts[i];
      const target = screen === "saved" ? page.locator(".tracker-card").nth(i)
        : screen === "tracked-detail" ? page.locator(".tracker-editing")
        : screen === "for-you" ? page.locator("[data-match-cards] .card").nth(i)
        : screen === "all" || screen === "outage" ? page.locator(".cards > .card").nth(i)
        : screen.endsWith("-loading") ? page.locator("#job-panel [data-pending-facts]")
        : page.locator("#job-panel .detail .job-facts");
      if (screen === "deep-link" || (screen.endsWith("-detail") && screen !== "tracked-detail") || screen.endsWith("-panel")) {
        const label = !fact ? "Date" : fact.kind === "first_seen" ? "First seen by us"
          : fact.kind === "online_since" ? "Online since at least" : "Posted";
        const value = expected[i]!.slice(label.length + 1);
        const term = target.locator("dt").filter({ hasText: /^(Posted|Online since at least|First seen by us|Date)$/ });
        await expect(term).toHaveText(label);
        await expect(term.locator("..").locator("dd")).toHaveText(value);
        await expect(term).toBeVisible();
        await expect(term.locator("..").locator("dd")).toBeVisible();
      } else {
        await expect(target).toContainText(expected[i]!, { useInnerText: true });
        if (["all", "for-you", "outage", "saved"].includes(screen)) {
          const name = expected[i]!.replaceAll("(", "[(]").replaceAll(")", "[)]");
          await expect(target).toHaveAccessibleName(new RegExp(name));
        }
      }
      if (!fact && (screen === "saved" || screen === "tracked-detail")) {
        await expect(target).not.toContainText("Not listed here any more");
        await expect(target.locator(".tracker-closed")).toContainText("Closed on 23 Dec 2026");
        await expect(target.locator(".publication")).toHaveText("Date unavailable");
      }
      const line = target.locator(".publication, dt").filter({ hasText: /^(Posted|Online since at least|First seen by us|Date)\b/ });
      await line.evaluate(el => el.scrollIntoView({ block: "center", behavior: "instant" }));
      await expect(line).toBeVisible();
      if (!fact) await expect(target.locator(".publication-age")).toHaveCount(0);
      if (i === 16 && screen === "for-you") await expect(target.locator(".last-checked")).toHaveText("Last checked 5 days ago");
      const token = target.locator(".publication-date");
      await expect(token).toHaveCount(fact ? 1 : 0);
      if (fact) {
        await expect(token).toHaveText(fact.value);
        await page.evaluate(() => document.fonts.ready);
        await token.scrollIntoViewIfNeeded();
        const fits = await token.evaluate(el => {
          const range = document.createRange();
          range.selectNodeContents(el);
          const lines = Array.from(range.getClientRects());
          const host = el.closest<HTMLElement>(".meta, dd")!;
          const bounds = host.getBoundingClientRect();
          return lines.length === 1 && lines[0]!.width > 0 && lines[0]!.height > 0 &&
            lines[0]!.left >= Math.max(0, bounds.left) - 1 &&
            lines[0]!.right <= Math.min(innerWidth, bounds.right) + 1 &&
            host.scrollWidth <= host.clientWidth + 1 && host.scrollHeight <= host.clientHeight + 1 &&
            document.documentElement.scrollWidth <= innerWidth + 1;
        });
        expect(fits, screen + " " + fact.value).toBe(true);
      }
      const text = target.locator(".publication, dt + dd").filter({ hasText: fact ? fact.value : "unavailable" });
      const inView = await text.evaluate(el => {
        const range = document.createRange();
        range.selectNodeContents(el);
        const boxes = Array.from(range.getClientRects()).filter(box => box.width && box.height);
        return !el.closest('[aria-hidden="true"], [inert]') && boxes.length > 0 && boxes.every(box =>
          box.left >= -1 && box.right <= innerWidth + 1 && box.top >= -1 && box.bottom <= innerHeight + 1);
      });
      expect(inView, screen + " " + expected[i]).toBe(true);
      const state = fact ? fact.kind + "-" + fact.precision : "unavailable";
      const file = `publication-${info.project.name}-${theme}-${screen}-${i + 1}-${state}.png`;
      const path = info.outputPath(file);
      gallery.push(`<figure><a href="${file}"><img loading="lazy" src="${file}" alt="${screen}"></a>
        <figcaption>${screen} · ${expected[i]!}</figcaption></figure>`);
      await page.screenshot({ path, animations: "disabled" });
    }
    for (const screen of ["all", "for-you", "outage", "saved"]) {
      await page.goto(screen === "saved" ? "/jobs?pane=tracker" : screen === "outage" ? "/jobs?offline" : "/jobs");
      await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
      if (screen === "saved") await page.addScriptTag({ content: TRACKER_SCRIPT });
      if (screen === "for-you") await page.locator('[data-jobs-view="ranked"]').click();
      const cards = page.locator(screen === "saved" ? ".tracker-card" :
        screen === "for-you" ? "[data-match-cards] .card" : ".cards > .card");
      await expect(cards).toHaveCount(jobs.length);
      // Inline validators must reject edits without adding a freshness claim to the page.
      const visible = await page.locator("body").innerText();
      if (screen === "outage") expect(visible).toMatch(/saved list, updated/i);
      else expect(visible).not.toMatch(/updated/i);
      await page.evaluate(() => document.fonts.ready);
      for (const i of jobs.keys()) {
        const card = cards.nth(i);
        await expect(card).toContainText(expected[i]!);
        await card.scrollIntoViewIfNeeded();
        await capture(screen, i);
      }
    }
    for (const [i, job] of jobs.entries()) {
      await page.goto("/jobs?pane=tracker");
      await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
      await page.addScriptTag({ content: TRACKER_SCRIPT });
      await page.locator(".tracker-card").nth(i).click();
      await expect(page.locator(".tracker-editing")).toContainText(expected[i]!);
      await capture("tracked-detail", i);
      if (i === 13) {
        await restoreAt(new Date("2026-12-29T18:30Z"));
        await expect(page.locator(".tracker-editing .publication")).toHaveText("Posted 2026-12-29 · 1 day ago");
        await restoreAt(midnight);
      }
      for (const [screen, query] of [
        ["deep-link", ""], ["outage-detail", "?offline"], ["standalone-detail", "?layout=job"],
        ["standalone-outage-detail", "?layout=job&offline"], ["no-list-detail", "?no-list"],
      ] as const) {
        await page.goto("/jobs/" + job.id + query);
        await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
        const date = page.locator(".detail dt").filter({ hasText: /^(Posted|Online since at least|First seen by us|Date)$/ });
        await expect(date).toHaveCount(1);
        await date.scrollIntoViewIfNeeded();
        if (query.includes("layout=job")) await expect(page.locator("[data-job-page]")).toHaveCount(1);
        if (query.includes("offline")) await expect(page.locator("#job-panel")).toContainText(/saved list, updated/i);
        if (query === "?no-list") await expect(page.locator("main")).toContainText("no saved list");
        await capture(screen, i);
      }
    }
    // Hold the signed-in panel request to capture its real loading state.
    for (const screen of ["all", "for-you", "outage"]) {
      offlinePanel = screen === "outage";
      for (const i of facts.keys()) {
        await page.goto(screen === "outage" ? "/jobs?offline" : "/jobs");
        await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
        if (screen === "for-you") await page.locator('[data-jobs-view="ranked"]').click();
        const cards = page.locator(screen === "for-you" ? "[data-match-cards] .card" : ".cards > .card");
        let release!: () => void;
        pausePanel = new Promise<void>(resolve => { release = resolve; });
        try {
          await cards.nth(i).click();
          await expect(page.locator("#job-panel [data-pending-facts]")).toContainText(expected[i]!);
          await capture(screen + "-loading", i);
          if (i === 13) {
            // Resume on a different India day before the in-flight panel arrives.
            await restoreAt(new Date("2026-12-29T18:30Z"));
            await expect(page.locator("#job-panel [data-pending-facts]")).toContainText("Posted 2026-12-29 · 1 day ago");
          }
        } finally { release(); }
        await expect(page.locator("#job-panel .detail .job-facts")).toBeVisible();
        if (i === 13) {
          await expect(page.locator("#job-panel .detail .job-facts")).toContainText("2026-12-29 · 1 day ago");
          await restoreAt(midnight);
        }
        if (offlinePanel) await expect(page.locator("#job-panel")).toContainText(/saved list, updated/i);
        await capture(screen + "-panel", i);
      }
    }
    offlinePanel = false;
    // Ten surfaces plus loading and mounted panels from all three lists.
    expect(gallery).toHaveLength(272);
    expect(new Set(gallery).size).toBe(272);
    await writeFile(info.outputPath("index.html"), `<!doctype html><meta charset="utf-8">
      <title>Publication dates · ${info.project.name} · ${theme}</title>
      <style>body{font:16px system-ui;margin:2rem;color-scheme:${theme};background:Canvas;color:CanvasText}
      main{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,320px),1fr));gap:2rem}
      figure{margin:0}img{width:100%}figcaption{margin-top:.5rem}</style>
      <h1>Publication dates · ${info.project.name} · ${theme}</h1><main>${gallery.join("")}</main>`);
    // All jobs is detached while For you is active. Restore it on a different India day.
    if (info.project.name === "mobile-360") await page.setViewportSize({ width: 320, height: 800 });
    await page.goto("/jobs");
    await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
    await page.locator('[data-jobs-view="ranked"]').click();
    const ranked = page.locator("[data-match-cards] .card").nth(7);
    await expect(ranked).toContainText(expected[7]!);
    await page.clock.setFixedTime(new Date("2026-12-29T18:30Z"));
    await page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));
    await expect(ranked).toContainText("at least about 39 days ago");
    await page.locator('[data-jobs-view="all"]').click();
    const restored = page.locator(".cards > .card").nth(7);
    await expect(restored).toContainText("at least about 39 days ago");
    expect(await restored.evaluate(el => el.scrollWidth <= el.clientWidth + 1)).toBe(true);
    await expect(page.locator(".cards > .card").nth(15)).toContainText("Posted 2026-12-30 · today");
    // Exercise the shipped inline validator with incomplete and contradictory cards.
    const mixed = [
      { ...jobs[0]!, postedAt: undefined },
      { ...jobs[1]!, publication: { ...facts[1]!, source: "legacy.greenhouse.updated_at" } },
      { ...jobs[11]!, postedAt: undefined },
    ];
    await page.route("**/api/matching/jobs", route => route.fulfill({ json: {
      jobs: mixed, next: null, snapshotCount: mixed.length,
    } }));
    await page.goto("/jobs");
    await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
    await page.locator('[data-jobs-view="ranked"]').click();
    const cards = page.locator("[data-match-cards] .card");
    await expect(cards).toHaveCount(3);
    await expect(cards.nth(0)).toContainText("Date unavailable");
    await expect(cards.nth(1)).toContainText("Date unavailable");
    await expect(cards.nth(2)).toContainText("Posted 2026-09");
    await expect(cards.locator(".publication-age")).toHaveCount(1);
    expect(errors).toEqual([]);
  });
}

test("a saved list and its open panel roll over at India midnight and on restore", async ({ page }) => {
  await page.clock.install({ time: new Date("2026-12-29T18:29:30Z") });
  const job = jobs[13]!;
  const savedAt = "2026-12-29T12:00:00Z";
  const view: ListView = { live: false, partial: true, jobs: [job], page: 1, total: 1, pageCount: 1,
    problem: "none", savedAt, firstHref: "/jobs", prevHref: null, nextHref: null, lastHref: null, typePaused: false };
  const chrome = { theme: "light" as const, account: true, returnTo: "/jobs", jobsSession: "fixture" };
  await page.route("**/jobs/**", route => {
    const panel = renderJobPanel(job, "/jobs", new URL(route.request().url()).origin, savedAt, true);
    return route.fulfill({ contentType: "text/html", body: renderJobs(emptyQuery(), view, chrome,
      { selectedId: job.id, documentTitle: job.title, panel }) });
  });
  await page.goto("/jobs/" + job.id);
  await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
  const card = page.locator(".cards > .card");
  const detail = page.locator("#job-panel .detail .job-facts");
  for (const target of [card, detail]) await expect(target).toContainText("2026-12-29 · today");
  const requests: string[] = [];
  page.on("request", request => requests.push(request.url()));
  await page.clock.fastForward(31_000);
  for (const target of [card, detail]) await expect(target).toContainText("2026-12-29 · 1 day ago");
  await page.clock.setSystemTime(new Date("2027-01-01T00:00Z"));
  await page.evaluate(() => window.dispatchEvent(new Event("pageshow")));
  for (const target of [card, detail]) await expect(target).toContainText("2026-12-29 · 3 days ago");
  expect(requests).toEqual([]);
});

test.describe("server-rendered publication labels", () => {
  test.use({ javaScriptEnabled: false });

  test("live and saved cards, direct and standalone details need no client correction", async ({ page }) => {
    const chrome = { theme: "dark" as const, account: true, returnTo: "/jobs", jobsSession: "fixture" };
    const rows = [jobs[16]!, jobs[2]!];
    const days = Math.floor((Date.now() + 19_800_000 - Date.parse("2026-12-15")) / 86_400_000);
    const age = days < 0 ? "" : days === 0 ? " · today" : days === 1 ? " · 1 day ago" : " · " + days + " days ago";
    const value = "2026-12-15" + age;
    for (const live of [true, false]) {
      const savedAt = live ? null : "2026-12-21T12:00:00Z";
      const view: ListView = { live, jobs: rows, page: 1, total: 2, pageCount: 1, problem: "none",
        savedAt, firstHref: "/jobs", prevHref: null, nextHref: null, lastHref: null, typePaused: false };
      await page.setContent(renderJobs(emptyQuery(), view, chrome));
      const cards = page.locator(".cards > .card");
      await expect(cards.nth(0).locator(".publication")).toHaveText("Date unavailable");
      await expect(cards.nth(1).locator(".publication")).toHaveText("Posted " + value);
      for (const [i, job] of rows.entries()) {
        const panel = renderJobPanel(job, "/jobs", "http://127.0.0.1:4173", savedAt);
        for (const html of [
          renderJobs(emptyQuery(), view, chrome, { selectedId: job.id, documentTitle: job.title, panel }),
          renderJobFrame(panel, chrome, job.title, "", "job"),
        ]) {
          await page.setContent(html);
          const detail = page.locator("#job-panel");
          const term = detail.locator("dt").filter({ hasText: /^(Posted|Date)$/ });
          await expect(term).toHaveText(i ? "Posted" : "Date");
          await expect(term.locator("..").locator("dd")).toHaveText(i ? value : "unavailable");
          await expect(detail.locator(".notice")).toHaveCount(live ? 0 : 1);
        }
      }
    }
  });
});

test.describe("Apply destinations", () => {
  test.use({ javaScriptEnabled: false });
  test("long title with and without a careers page hint", async ({ page }, info) => {
    const widths = info.project.name === "mobile-360" ? [360] : [768, 1280];
    for (const width of widths) {
      await page.setViewportSize({ width, height: 900 });
      for (const theme of ["light", "dark"] as const) {
        for (const careersPage of [true, false]) {
          const job = { ...jobs[2]!, careersPage, company: "Northwind Engineering and Technology Services",
            title: "Senior Java Developer for Distributed Systems and Cloud Infrastructure" };
          const panel = renderJobPanel(job, "/jobs", "http://127.0.0.1:4173");
          await page.setContent(renderJobFrame(panel, { theme, account: true, returnTo: "/jobs", jobsSession: "fixture" }, job.title, "", "job"));
          await page.evaluate(() => document.fonts.ready);
          const apply = page.locator("#job-panel .btn.primary").filter({ hasText: /^Apply$/ });
          await expect(apply).toHaveAttribute("href", job.applyUrl);
          await expect(apply).toHaveAccessibleDescription(careersPage
            ? `Opens the careers page of ${job.company}. Look there for "${job.title}" in Bengaluru.` : "");
          if (careersPage) await expect(page.locator("#apply-hint")).toBeInViewport({ ratio: 1 });
          expect(await page.locator(".job-heading").first().evaluate(el => el.scrollWidth <= el.clientWidth + 1)).toBe(true);
          const name = `apply-${careersPage ? "general" : "direct"}-${width}-${theme}`;
          const path = info.outputPath(name + ".png");
          await page.screenshot({ path });
          await info.attach(name, { path, contentType: "image/png" });
        }
      }
    }
  });
});
