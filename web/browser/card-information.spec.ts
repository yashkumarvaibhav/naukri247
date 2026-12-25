import { decideAdmin } from "../src/admin-suite.ts";
import { emptyQuery } from "../src/filter.ts";
import { JOB_PANEL_SCRIPT } from "../src/panel.ts";
import { renderAdminSuite, renderJobs, type ListView } from "../src/render.ts";
import { expect, test } from "./ci-test.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI === "1", "Synthetic fixtures for the web run");

const notes = [
  "Not enough information: the post gives no years of experience",
  "Not enough information: the post names no skills",
  "Not enough information: the post gives no years or skills",
  "Not enough information: the years in the post aren't clear",
];
const jobs = [
  ["Ledgerline", "Backend Engineer", "Bengaluru", "hybrid", "no_years"],
  ["Northwind Labs", "Software Engineer I", "Pune", "onsite", "no_skills"],
  ["Brightpath", "Associate Developer", "Hyderabad", "", "no_years_or_skills"],
  ["Example", "Developer", "Pune", "", "unclear_years"],
].map(([company, title, city, workMode, cardInformation], i) => ({
  id: String(i + 1), slug: String(i + 1), company: company!, title: title!, locations: [city!], workMode,
  domains: ["software_it" as const], jobType: "full-time" as const, applyUrl: "https://example.com",
  postedAt: "2026-12-" + [22, 23, 21, 20][i] + "T00:00:00Z",
  experienceMin: i === 1 ? 0 : null, experienceMax: i === 1 ? 2 : null,
  matchPercent: [59, 52, 44, 42][i]!, band: "Possible match" as const,
  experienceUnverified: i !== 1, cardInformation,
  reasons: {
    matchedSkills: i ? [] : ["Java", "Spring Boot", "PostgreSQL"], missingSkills: i ? [] : ["Kafka"],
    experience: i === 1 ? "Employer asks for 0–2 years, inside your 0-2 year search."
      : i === 3 ? "Experience range isn't usable." : "Experience not stated.",
  },
}));

test("job information on personal scores and ranked cards", async ({ page }, info) => {
  const line = "The skills add up, but the full post looks like a weaker fit";
  const moved = { ...jobs[1]!, id: "5", slug: "5", band: "Good match" as const,
    matchPercent: 86, cardInformation: "complete", judgeMoved: true };
  const items = [moved, ...jobs];
  const view: ListView = {
    live: true, jobs: items, page: 1, total: items.length, pageCount: 1, problem: "none", savedAt: null,
    firstHref: "/jobs", prevHref: null, nextHref: null, lastHref: null, typePaused: false,
    matches: new Map(items.map(job => [job.id, {
      percent: job.matchPercent, band: job.band, experience: job.reasons.experience,
      experienceOutsideRange: false, experienceUnverified: job.experienceUnverified,
      cardInformation: job.cardInformation, ...("judgeMoved" in job ? { judgeMoved: true } : {}),
    }])),
  };
  await page.route("**/jobs/5?*", route => route.fulfill({ contentType: "text/html",
    body: '<aside id="job-panel" class="job-panel" data-job-id="5"><h1 tabindex="-1">Software Engineer I</h1>' +
      '<div class="job-panel-scroll"><div class="detail">A synthetic posting</div></div></aside>' }));
  const chrome = { theme: "dark" as const, returnTo: "/jobs", jobsSession: "fixture" };
  expect(renderJobs(emptyQuery(), view, chrome)).not.toContain("Not enough information:");
  expect(renderJobs(emptyQuery(), view, chrome)).not.toContain('class="meta fact-note judge-line"');
  await page.route("**/jobs", route => route.fulfill({ contentType: "text/html",
    body: renderJobs(emptyQuery(), view, { ...chrome, account: true }) }));
  await page.route("**/api/auth/me", route => route.fulfill({ json: {
    authenticated: true, profilePrompt: false, sessionId: "fixture", csrf: "fixture",
  } }));
  await page.route("**/api/search/preferences", route => route.fulfill({ json: {
    profileFilters: {}, profileExperienceYears: 2, defaultSearch: null, saved: [], roles: [],
  } }));
  await page.route("**/api/matching/jobs", route => route.fulfill({ json: {
    jobs: items, next: null, snapshotCount: items.length,
  } }));
  await page.goto("/jobs");
  await expect(page.locator(".judge-line")).toHaveText([line]);
  await expect(page.locator(".match-information")).toHaveText(notes);
  await page.addScriptTag({ content: JOB_PANEL_SCRIPT });
  await page.locator('[data-jobs-view="ranked"]').click();
  const ranked = page.locator("[data-match-cards] .card");
  await expect(ranked.locator(".judge-line")).toHaveText([line]);
  await expect(ranked.first()).toContainText("86% · Good match");
  const cards = page.locator('[aria-labelledby="match-band-2"] .card');
  await expect(cards.locator(".match-information")).toHaveText(notes);
  await expect(cards.nth(2)).not.toContainText("Experience not stated");
  await expect(cards.nth(1)).toContainText("Employer asks for 0–2 years");
  for (const width of info.project.name === "mobile-360" ? [320, 390] : [1440]) {
    await page.setViewportSize({ width, height: 960 });
    await page.evaluate(() => document.fonts.ready);
    for (const theme of ["dark", "light"]) {
      await page.evaluate(value => { document.documentElement.dataset.theme = value; }, theme);
      for (const [index, job] of jobs.slice(0, 3).entries()) {
        const card = cards.nth(index);
        expect(await card.evaluate(el => el.scrollWidth <= el.clientWidth + 1)).toBe(true);
        const path = info.outputPath(`card-information-${job.cardInformation}-${theme}-${width}.png`);
        await card.screenshot({ path, animations: "disabled" });
      }
    }
  }
  await ranked.first().click();
  const panel = page.locator("#job-panel:has(.detail) [data-why-this-job]");
  await expect(panel.locator(".judge-line")).toHaveText([line]);
  await expect(panel.locator(".match-score")).toHaveText("86% · Good match");
});

test("Jobs publication hint follows the company in the admin card", async ({ page }, info) => {
  test.skip(info.project.name !== "desktop-1280");
  const job = { id: 1042, title: "Platform engineer", company: "Example", state: "unpublished",
    publicationReason: "unpublished" };
  const now = Date.parse("2026-12-09T03:00:00Z");
  const routes: Record<string, unknown> = {
    "/api/admin/session": { mode: "open", owner: true, roles: ["owner"], permissions: [], twoStepOn: true,
      idleExpiresAt: "2026-12-09T03:15:00Z", expiresAt: "2026-12-09T11:00:00Z", stepUpUntil: null },
    "/api/admin/summary": {},
    "/api/admin/catalog/jobs": { items: [job], next: null },
    "/api/admin/catalog/jobs/1042": job,
  };
  const result = await decideAdmin({ section: "jobs", fragment: false, query: new URLSearchParams("id=1042"),
    now, read: async path => routes[path] ? Response.json(routes[path]) : null });
  if (result.kind !== "page") throw Error(result.kind);
  await page.goto("/jobs");
  await page.setContent(renderAdminSuite({ theme: "dark", returnTo: "/admin" }, "Jobs", result.main,
    { mode: "open", owner: true, roles: ["owner"] }));
  await expect(page.locator(".adm-card .adm-lbl + .adm-hint")).toHaveText("This job is currently unpublished.");
  await page.screenshot({ path: info.outputPath("card-information-admin-jobs.png"), animations: "disabled" });
});
