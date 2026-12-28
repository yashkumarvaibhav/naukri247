import { writeFile } from "node:fs/promises";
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
  { kind: "posted", source: "datePosted", precision: "month", value: "2026-09", approximate: false },
  { kind: "posted", source: "datePosted", precision: "year", value: "2024", approximate: false },
];
const jobs = facts.map((publication, index) => ({
  id: String(index + 1), slug: String(index + 1), title: "Platform Engineer " + (index + 1),
  company: "Northwind Labs", locations: ["Bengaluru"], experienceMin: 1, experienceMax: 3,
  domains: ["software_it" as const], jobType: "full-time" as const, applyUrl: "https://example.test/jobs",
  postedAt: publication?.kind === "posted" && !publication.approximate && publication.value.length === 10 ? publication.value + "T00:00:00Z" : null,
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
    let pausePanel: Promise<void> | undefined;
    await page.route(url => /^\/jobs(\/\d+)?$/.test(url.pathname), async route => {
      if (route.request().headers()["x-naukri247-panel"]) await pausePanel;
      const url = new URL(route.request().url());
      const job = jobs[Number(url.pathname.split("/")[2]) - 1];
      const offline = url.searchParams.has("offline");
      const savedAt = offline ? "2026-12-21T12:00:00Z" : null;
      const open = job ? { selectedId: job.id, documentTitle: job.title,
        panel: renderJobPanel(job, "/jobs", url.origin, savedAt, offline) } : null;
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
      if (screen === "deep-link" || screen === "outage-detail" || screen.endsWith("-panel")) {
        const label = !fact ? "Date" : fact.kind === "first_seen" ? "First seen by us"
          : fact.kind === "online_since" ? "Online since at least" : "Posted";
        const value = !fact ? "unavailable" : (fact.precision === "week" ? "week of " : "") +
          fact.value + (fact.approximate ? " (approximate)" : "");
        const term = target.locator("dt").filter({ hasText: /^(Posted|Online since at least|First seen by us|Date)$/ });
        await expect(term).toHaveText(label);
        await expect(term.locator("..").locator("dd")).toHaveText(value);
      }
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
          const host = el.parentElement!;
          const bounds = host.getBoundingClientRect();
          return lines.length === 1 && lines[0]!.width > 0 && lines[0]!.height > 0 &&
            lines[0]!.left >= Math.max(0, bounds.left) - 1 &&
            lines[0]!.right <= Math.min(innerWidth, bounds.right) + 1 &&
            host.scrollWidth <= host.clientWidth + 1;
        });
        expect(fits, screen + " " + fact.value).toBe(true);
      }
      const state = fact ? fact.kind + "-" + fact.precision : "unavailable";
      const file = `publication-${info.project.name}-${theme}-${screen}-${i + 1}-${state}.png`;
      const path = info.outputPath(file);
      gallery.push(`<figure><a href="${file}"><img loading="lazy" src="${file}" alt="${screen}"></a>
        <figcaption>${screen} · ${postedLabel(jobs[i]!)}</figcaption></figure>`);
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
    // Hold the signed-in panel request to capture its real loading state.
    for (const screen of ["all", "for-you"]) {
      await page.goto("/jobs");
      await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
      if (screen === "for-you") await page.locator('[data-jobs-view="ranked"]').click();
      const cards = page.locator(screen === "for-you" ? "[data-match-cards] .card" : ".cards > .card");
      let release!: () => void;
      pausePanel = new Promise<void>(resolve => { release = resolve; });
      try {
        await cards.nth(4).click();
        await expect(page.locator("#job-panel [data-pending-facts]")).toContainText(postedLabel(jobs[4]!));
        await capture(screen + "-loading", 4);
      } finally { release(); }
      await expect(page.locator("#job-panel .detail dt").filter({ hasText: "Online since at least" })).toHaveCount(1);
      await capture(screen + "-panel", 4);
    }
    // Seven surfaces for each of 13 fixtures, plus two states in each list.
    expect(gallery).toHaveLength(95);
    expect(new Set(gallery).size).toBe(95);
    await writeFile(info.outputPath("index.html"), `<!doctype html><meta charset="utf-8">
      <title>Publication dates · ${info.project.name} · ${theme}</title>
      <style>body{font:16px system-ui;margin:2rem;color-scheme:${theme};background:Canvas;color:CanvasText}
      main{display:grid;grid-template-columns:repeat(auto-fit,minmax(320px,1fr));gap:2rem}
      figure{margin:0}img{width:100%}figcaption{margin-top:.5rem}</style>
      <h1>Publication dates · ${info.project.name} · ${theme}</h1><main>${gallery.join("")}</main>`);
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
    expect(errors).toEqual([]);
  });
}
