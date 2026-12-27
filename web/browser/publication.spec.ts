import { expect, test } from "./ci-test.ts";
import { emptyQuery } from "../src/filter.ts";
import { JOB_PANEL_SCRIPT } from "../src/panel.ts";
import { TRACKER_SCRIPT } from "../src/tracker.ts";
import { renderJobs, renderJobPanel, type ListView } from "../src/render.ts";
import type { Publication } from "../src/publication.ts";
import { postedLabel } from "../src/labels.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI === "1", "Synthetic gallery in web Actions");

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
];
const jobs = facts.map((publication, index) => ({
  id: String(index + 1), slug: String(index + 1), title: "Platform Engineer " + (index + 1),
  company: "Northwind Labs", locations: ["Bengaluru"], experienceMin: 1, experienceMax: 3,
  domains: ["software_it" as const], jobType: "full-time" as const, applyUrl: "https://example.test/jobs",
  postedAt: publication?.kind === "posted" && !publication.approximate ? publication.value + "T00:00:00Z" : null,
  publication, matchPercent: 82, band: "Strong match", reasons: { matchedSkills: ["Java"], missingSkills: [], experience: "1–3 years" },
}));
const entries = jobs.map(job => ({ id: job.id, jobId: job.id, title: job.title, company: job.company, location: "Bengaluru",
  status: "saved", version: 1, publication: job.publication, timeline: [], jobLink: job.applyUrl, description: "Build reliable services.",
  closedOn: null, keptUntil: null, appliedOn: null, nextStep: null, nextStepOn: null, suggestNoReply: false }));

for (const theme of ["light", "dark"] as const) {
  test("publication gallery " + theme, async ({ page }, info) => {
    test.setTimeout(120_000);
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
    await page.route(url => /^\/jobs(\/\d+)?$/.test(url.pathname), route => {
      const url = new URL(route.request().url());
      const job = jobs[Number(url.pathname.split("/")[2]) - 1];
      const offline = url.searchParams.has("offline");
      const savedAt = offline ? "2026-12-21T12:00:00Z" : null;
      const open = job ? { selectedId: job.id, documentTitle: job.title,
        panel: renderJobPanel(job, "/jobs", url.origin, savedAt, offline) } : null;
      return route.fulfill({ contentType: "text/html", body: route.request().headers()["x-naukri247-panel"] && open
        ? open.panel : renderJobs(emptyQuery(), { ...view, live: !offline, partial: offline, savedAt }, chrome, open) });
    });
    async function capture(screen: string, i: number) {
      const fact = facts[i];
      const state = fact ? fact.kind + "-" + fact.precision : "unavailable";
      const path = info.outputPath(`publication-${info.project.name}-${theme}-${screen}-${i + 1}-${state}.png`);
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
      await page.evaluate(() => document.fonts.ready);
      for (const [i, job] of jobs.entries()) {
        const card = cards.nth(i);
        await expect(card).toContainText(postedLabel(job));
        await card.scrollIntoViewIfNeeded();
        await capture(screen, i);
      }
    }
    for (const [i, job] of jobs.entries()) {
      await page.goto("/jobs?pane=tracker");
      await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
      await page.addScriptTag({ content: TRACKER_SCRIPT });
      await page.locator(".tracker-card").nth(i).click();
      await expect(page.locator(".tracker-editing")).toContainText(postedLabel(job));
      await capture("tracked-detail", i);
      for (const offline of [false, true]) {
        await page.goto("/jobs/" + job.id + (offline ? "?offline" : ""));
        await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
        const date = page.locator(".detail dt").filter({ hasText: /^(Posted|Online since at least|First seen by us|Date)$/ });
        await expect(date).toHaveCount(1);
        await date.scrollIntoViewIfNeeded();
        await capture(offline ? "outage-detail" : "deep-link", i);
      }
    }
    expect(errors).toEqual([]);
  });
}
