import headings from "../../crawler/internal/filter/description_headings.json" with { type: "json" };
import { displayPublication } from "./publication.ts";
import { BOT_SIGNATURE_AGENT, KEY_DIRECTORY_URL } from "./web-bot-auth.ts";
import { PROFILE_MAIN, PROFILE_VIEW_MAIN } from "./profile.ts";
import { ACCOUNT_MAIN } from "./accounts.ts";
import { employerApplyUrl } from "./apply.ts";
import type { CoverageView } from "./coverage.ts";
import { jobsHref, PAGE_SIZE } from "./filter.ts";
import { BANDS, JUDGE_LINE, informationLine, forYouTemplate, jobsViewSwitch } from "./for-you.ts";
import type { BrowseMatch } from "./live.ts";
import { canonicalJobUrl, shareDestinations } from "./share.ts";
import { experienceInterval, experienceLabel, fieldLabel, fresherLabel, jobTypeLabel, locationLabel, moneyAmount, moneyInterval, yearInterval } from "./labels.ts";
import { ownerDashboardMain } from "./admin.ts";
import { jobReportForm, type AdminHeaderMeta } from "./admin-suite.ts";
import type { OwnerView } from "./admin.ts";
import { LANDING_HIRING_SYSTEMS, renderLandingMain } from "./landing.ts";
import { ADMIN_CSS, COVERAGE_CSS, LANDING_CSS, SITE_CSS, TRACKER_CSS } from "./styles.ts";
import { WAIT_TEMPLATE } from "./waiting.ts";
import type { HomeStats } from "./stats.ts";
import { agoLabel, checkedAge, checkedLabel, formatIst } from "./time.ts";
import type { JobQuery, LiveJob, PreviewJob, PreviewSnapshot, QueryProblem, SnapshotMeta } from "./types.ts";

/** D-060: shown under the privacy links on every page. */
export const FOOTER_DISCLAIMER =
  "naukri24x7 is not affiliated with the companies listed. Company names belong to their owners. All applications happen on the employers' own sites.";

export const EMPTY_FILTERS_MESSAGE =
  "No jobs match all of these filters right now. Try widening the experience range or adding remote jobs.";

/** UX-SPEC "Backend down", for the packaged list shown when live jobs can't be read (WE-1). */
export function savedNotice(savedAt: string, now: number = Date.now(), partial = false): string {
  return `We can't reach our servers right now. You're seeing the saved list, updated ${agoLabel(savedAt, now)}.` +
    (partial ? " This list shows only the newest jobs that fit in the saved copy." : "");
}

/** One page of the jobs list, live from the API or from the private saved catalog. */
export interface ListView {
  live: boolean;
  jobs: PreviewJob[];
  matches?: ReadonlyMap<string, BrowseMatch>;
  total: number;
  openingTotal?: number;
  page: number;
  pageCount: number;
  problem: QueryProblem;
  prevHref: string | null;
  nextHref: string | null;
  firstHref: string;
  lastHref: string | null;
  /** Saved list only: when the catalog was exported. */
  savedAt: string | null;
  partial?: boolean;
  /** Saved list only: a job-type filter was asked for, but the snapshot has no job types. */
  typePaused: boolean;
}

const counts = new Intl.NumberFormat("en-IN");

export type Chrome = {
  theme: "dark" | "light";
  returnTo: string;
  account?: boolean;
  adminOnly?: boolean;
  jobsSession?: string;
};

export function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function formatCount(value: number): string {
  return counts.format(value);
}

function shell(options: {
  title: string;
  chrome: Chrome;
  current: "home" | "jobs" | "accounts" | "coverage" | "admin" | "other";
  snapshot: PreviewSnapshot | null;
  meta: SnapshotMeta | null;
  main: string;
  /** D-064 preview only. og:description is the company name, not the job description. */
  openGraph?: { title: string; description: string; url: string };
  /** More head elements, fixed markup only. */
  head?: string;
  signInHref?: string;
  signUpHref?: string;
}): string {
  const current = (name: typeof options.current) => (options.current === name ? ' aria-current="page"' : "");
  const home = options.current === "home";
  const themeValue = options.chrome.theme === "dark" ? "light" : "dark";
  const themeLabel = options.chrome.theme === "dark" ? "Light theme" : "Dark theme";
  const theme = `<form method="post" action="/theme">
        <input type="hidden" name="next" value="${escapeHtml(options.chrome.returnTo)}">
        <button class="btn tiny" type="submit" name="theme" value="${themeValue}">${themeLabel}</button>
        <p id="theme-status" class="theme-status" role="status"></p>
      </form>`;
  const themeColor = options.chrome.theme === "light" ? "#f4f4f5" : "#101012";
  const signInHref = options.signInHref ?? "/signin";
  const signUpHref = options.signUpHref ?? "/signup";
  const graph = options.openGraph;
  const openGraph = graph
    ? `<meta property="og:title" content="${escapeHtml(graph.title)}">
  <meta property="og:description" content="${escapeHtml(graph.description)}">
  <meta property="og:site_name" content="naukri24x7">
  <meta property="og:type" content="website">${graph.url === "" ? "" : `
  <meta property="og:url" content="${escapeHtml(graph.url)}">`}`
    : "";
  if (home) {
    const landingHeader = `<header class="hd" id="hd">
    <div class="wrap hd-in">
      <a class="wordmark" href="/">naukri<span>24x7</span></a>
      <nav class="nav" aria-label="Primary">
        <a href="#how">How it works</a><a href="#features">Features</a><a href="#roles">Roles</a><a href="#faq">Questions</a><a href="/coverage">Coverage</a>
      </nav>
      <div class="hd-act">
        <a class="lnk" href="${escapeHtml(signInHref)}">Sign in</a>
        <a class="btn btn-sm pri" href="${escapeHtml(signUpHref)}"><span class="roll"><span data-t="Sign up">Sign up</span></span></a>
        ${theme}
        <details class="hd-menu" id="hdMenu">
          <summary class="menu-b" id="menuB" aria-label="Open menu"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M4 8h16M4 16h16"/></svg></summary>
          <nav class="sheet" id="sheet" aria-label="Menu">
            <a href="#how">How it works</a><a href="#features">Features</a><a href="#roles">Roles</a><a href="#faq">Questions</a><a href="/coverage">Coverage</a><a href="${escapeHtml(signInHref)}">Sign in</a>
            ${theme}
          </nav>
        </details>
      </div>
    </div>
  </header>`;
    const landingFooter = `<footer class="ft" id="ft">
    <div class="wrap ft-g">
      <a class="wordmark" href="#top" aria-label="naukri24x7 top">naukri<span>24x7</span></a>
      <nav aria-label="Footer"><a href="/jobs">Jobs</a><a href="/coverage">Coverage</a><a href="/bot">Crawler policy</a><a href="/privacy">Privacy</a><a href="/terms">Terms</a></nav>
      <p class="footer-note">${FOOTER_DISCLAIMER}</p>
    </div>
    <div class="giant" id="giant" aria-hidden="true">naukri<b>24x7</b></div>
  </footer>`;
    return `<!DOCTYPE html>
<html lang="en" data-theme="${options.chrome.theme}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="theme-color" content="${themeColor}">
  <meta name="robots" content="noindex">
  ${openGraph}
  <title>${escapeHtml(options.title)}</title>
  <link rel="icon" href="/favicon.svg" type="image/svg+xml">
  <style>${SITE_CSS}${LANDING_CSS}</style>
</head>
<body class="landing-page" id="top">
  <a class="skip" href="#content">Skip to content</a>
  ${landingHeader}
  <main id="content" class="landing-main" tabindex="-1" data-catalog-refresh>
    ${options.main}
  </main>
  ${landingFooter}
</body>
</html>`;
  }
  return `<!DOCTYPE html>
<html lang="en" data-theme="${options.chrome.theme}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="theme-color" content="${themeColor}">
  <meta name="robots" content="noindex">
  ${openGraph}
  <title>${escapeHtml(options.title)}</title>
  <link rel="icon" href="/favicon.svg" type="image/svg+xml">
  ${options.head ?? ""}
  <style>${SITE_CSS}${home ? LANDING_CSS : options.current === "admin" ? ADMIN_CSS : TRACKER_CSS}${options.current === "coverage" ? COVERAGE_CSS : ""}</style>
</head>
<body${home ? ' class="landing-page"' : ""}>
  ${home ? "" : WAIT_TEMPLATE}
  <a class="skip" href="#content">Skip to content</a>
  <header class="header">
    <div class="header-inner">
      <a class="wordmark" href="${options.chrome.adminOnly ? "/admin" : options.chrome.account ? "/jobs" : "/"}">naukri<span>24x7</span></a>
      <nav class="nav" aria-label="Primary">
        ${options.chrome.adminOnly ? `<a href="/admin"${current("admin")}>Admin</a><a href="/accounts"${current("accounts")}>Account settings</a><button type="button" id="header-signout" class="btn tiny">Sign out</button><p id="header-status" role="status"></p>` : options.chrome.account ? `<a href="/jobs"${current("jobs")}>Jobs</a><a href="/jobs?pane=tracker"${options.current === "jobs" ? ' id="open-tracker"' : ""}>Tracker</a><a href="/profile"${options.current === "jobs" ? ' id="open-profile"' : ""}>Profile</a><details class="account-menu"><summary class="btn tiny">Account</summary><div><a href="/accounts">Account settings</a><button type="button" id="header-signout" class="btn tiny">Sign out</button><p id="header-status" role="status"></p></div></details>` : home ? `<a href="/#serve">What we serve</a><a href="/#how">How it works</a><a href="/#years">Experience</a><a href="/coverage">Coverage</a><a href="${escapeHtml(signInHref)}">Sign in</a><a href="${escapeHtml(signUpHref)}">Sign up</a>` : `<a href="/jobs"${current("jobs")}>Browse jobs</a><a href="/coverage"${current("coverage")}>Coverage</a><a href="${escapeHtml(signInHref)}"${options.current === "accounts" && (options.chrome.returnTo.startsWith("/signin") || options.chrome.returnTo.startsWith("/reset-password")) ? ' aria-current="page"' : ""}>Sign in</a><a href="${escapeHtml(signUpHref)}"${options.current === "accounts" && options.chrome.returnTo.startsWith("/signup") ? ' aria-current="page"' : ""}>Sign up</a>`}
        ${theme}
      </nav>
    </div>
  </header>
  <main id="content" class="wrap"${home ? ' tabindex="-1"' : ""}>
    ${options.main}
  </main>
  <footer class="wrap"><p class="muted"><a href="/privacy">Privacy notice</a> · <a href="/terms">Terms of Use</a> · <a href="mailto:privacy@naukri247.tech">Privacy requests</a> · <a href="/bot">Crawler policy</a> · <a href="/coverage"${current("coverage")}>Coverage</a></p><p class="footer-note">${FOOTER_DISCLAIMER}</p></footer>
</body>
</html>`;
}

function publicationHtml(parts: ReturnType<typeof displayPublication>, detail = false): string {
  const { label, prefix, date, qualifier, age, unit, approximate, bound } = parts;
  const value = date
    ? prefix + `<span class="publication-date">${escapeHtml(date)}</span>${qualifier}` +
      `<span class="publication-age" data-unit="${unit}"${approximate ? " data-approximate" : ""}${bound ? " data-bound" : ""}>${age}</span>`
    : qualifier;
  return detail ? value : `<span class="publication">${label} ${value}</span>`;
}

function lastCheckedNote(job: PreviewJob): string {
  const text = checkedLabel(checkedAge(job.lastCheckedAt));
  return text ? `<p class="meta last-checked">${text}</p>` : "";
}

function jobCard(job: PreviewJob, href: string, selected: boolean, match?: BrowseMatch): string {
  const type = job.jobType !== undefined && job.jobType !== "not-stated" ? jobTypeLabel(job.jobType) : null;
  const fresher = fresherLabel(job);
  const typeChip = type !== null ? `<span class="chip type">${escapeHtml(type)}</span>` : "";
  const fresherChip = !fresher ? "" : job.fresherTier === "fresher"
    ? '<span class="chip fresher-badge peach">Fresher</span>'
    : '<span class="chip fresher-badge">Early career · ≤1 yr</span>';
  const chips = typeChip + fresherChip + job.domains
    .map((domain) => `<span class="chip">${escapeHtml(domain === "software_it" ? "Software & IT" : "Chips & Electronics")}</span>`)
    .join("");
  const score = match ? `<span class="chip match-score" data-browse-match data-band="${BANDS.indexOf(match.band)}">${match.percent}% · ${match.band}</span>` : "";
  const note = match && informationLine(match.cardInformation, match.experienceUnverified, match.experience);
  const notes = (match && (match.experienceOutsideRange || match.experience.startsWith("Naukri24x7 suggested"))
    ? `<p class="meta fact-note" data-browse-match>${escapeHtml(match.experience)}</p>` : "")
    + (match?.judgeMoved === true ? `<p class="meta fact-note judge-line" data-browse-match>${JUDGE_LINE}</p>` : "")
    + (note ? `<p class="meta fact-note match-information" data-browse-match>${escapeHtml(note)}</p>` : "");
  const marked = job.fresherTier === "fresher" || job.fresherTier === "early_career";
  const yearsText = (match?.experienceUnverified || marked) && job.experienceMin === null && job.experienceMax === null
    ? "" : experienceLabel(job);
  const years = yearsText ? ` · ${escapeHtml(yearsText)}` : "";
  const date = displayPublication(job);
  return `<a class="card" href="${escapeHtml(href)}" data-location="${escapeHtml(locationLabel(job))}" data-years="${escapeHtml(yearsText)}"${selected ? ' aria-current="page"' : ""}>
    <p class="meta">${escapeHtml(job.company)}</p>
    <h2>${escapeHtml(job.title)}</h2>
    <p class="meta">${escapeHtml(locationLabel(job))}${years} · ${publicationHtml(date)}</p>
    ${job.openingCount && job.openingCount > 1 ? `<p class="meta opening-count">${formatCount(job.openingCount)} openings</p>` : ""}
    ${lastCheckedNote(job)}
    <div class="chips">${score}${chips}</div>
    ${notes}
  </a>`;
}

export function renderHome(
  snapshot: PreviewSnapshot | null,
  chrome: Chrome,
  stats: HomeStats,
  now: number,
  systems: readonly string[] = LANDING_HIRING_SYSTEMS,
): string {
  return shell({
    title: "naukri24x7 — tech jobs in India",
    chrome,
    current: "home",
    snapshot: null,
    meta: null,
    main: renderLandingMain(snapshot, stats, now, systems),
  });
}

function checked(on: boolean): string {
  return on ? " checked" : "";
}

function filters(query: JobQuery): string {
  return `<form class="filters" method="get" action="/jobs">
    <div>
      <label for="q">Keywords</label>
      <input id="q" name="q" type="search" maxlength="200" value="${escapeHtml(query.text)}" placeholder="Title, company, city">
    </div>
    <fieldset class="level-filter">
      <legend>Experience level</legend>
      <div class="level-options">
        <label><input type="radio" name="fresher" value=""${checked(!query.fresher)}><span>Any<small>all jobs</small></span></label>
        <label><input id="fresher" type="radio" name="fresher" value="1"${checked(query.fresher === "1")}><span>Freshers<small>0 yrs</small></span></label>
        <label><input type="radio" name="fresher" value="early"${checked(query.fresher === "early")}><span>Early career<small>≤1 yr</small></span></label>
      </div>
      <p>Freshers: internships, graduate roles, "freshers can apply" and 0-year minimums. Early career also shows roles asking up to 1 year.</p>
    </fieldset>
    <fieldset>
      <legend>Field</legend>
      <div class="choices">
        <label><input type="radio" name="field" value="all"${checked(query.field === "all")}> All jobs</label>
        <label><input type="radio" name="field" value="software_it"${checked(query.field === "software_it")}> Software &amp; IT</label>
        <label><input type="radio" name="field" value="hardware_electronics"${checked(query.field === "hardware_electronics")}> Electronics (ECE)</label>
      </div>
    </fieldset>
    <fieldset>
      <legend>Job type</legend>
      <div class="choices">
        <label><input type="radio" name="type" value="all"${checked(query.jobType === "all")}> Any type</label>
        <label><input type="radio" name="type" value="full-time"${checked(query.jobType === "full-time")}> Full-time</label>
        <label><input type="radio" name="type" value="internship"${checked(query.jobType === "internship")}> Internship</label>
        ${query.jobType === "all" || query.jobType === "full-time" || query.jobType === "internship" ? "" : `<label><input type="radio" name="type" value="${escapeHtml(query.jobType)}" checked> ${escapeHtml(jobTypeLabel(query.jobType))}</label>`}
      </div>
    </fieldset>
    <fieldset>
      <legend>Experience in years</legend>
      <div class="years">
        <div>
          <label for="ymin">Minimum</label>
          <input id="ymin" name="ymin" type="text" inputmode="numeric" maxlength="2" value="${escapeHtml(query.minRaw)}">
        </div>
        <div>
          <label for="ymax">Maximum</label>
          <input id="ymax" name="ymax" type="text" inputmode="numeric" maxlength="2" value="${escapeHtml(query.maxRaw)}">
        </div>
      </div>
      <label class="check"><input type="checkbox" name="unknown" value="1"${checked(query.includeUnknown)}> Include jobs that don't state experience</label>
      <input type="hidden" name="unknown" value="0">
    </fieldset>
    <div class="actions">
      <button class="btn primary" type="submit">Show jobs</button>
      <a class="btn" href="/jobs">Clear</a>
    </div>
  </form>
  <p class="hint">A job matches when its stated years overlap this range. 7+ years is open at the top, and “up to N years” is open at the bottom. Jobs with no stated range stay in the list unless you untick the box.</p>`;
}

function listState(query: JobQuery, view: ListView): string {
  if (query.yearsInvalid) {
    return `<div class="empty"><p>Enter whole years from 0 to 60.</p><div class="actions"><a class="btn" href="/jobs">Clear</a></div></div>`;
  }
  if (query.orderInvalid) {
    return `<div class="empty"><p>The minimum years is higher than the maximum. Lower the minimum, or clear one of the boxes.</p><div class="actions"><a class="btn" href="${escapeHtml(jobsHref(query, { min: null, max: null, minRaw: "", maxRaw: "", page: 1, orderInvalid: false }))}">Clear experience</a></div></div>`;
  }
  if (view.total === 0) {
    if (query.fresher && view.live) {
      const clearFresher = jobsHref(query, { fresher: false, page: 1 });
      const early = jobsHref(query, { fresher: "early", page: 1 });
      const strict = query.fresher === "1";
      return `<div class="empty"><p>${strict ? "No jobs for freshers" : "No early-career jobs"} match these filters right now.</p>
        ${strict ? "<p>Roles asking up to 1 year may still fit you.</p>" : ""}
        <div class="actions">${strict ? `<a class="btn primary" href="${escapeHtml(early)}">Show early-career jobs</a>` : ""}
        <a class="btn" href="${escapeHtml(clearFresher)}">Clear experience level</a></div></div>`;
    }
    const clearExperience = jobsHref(query, { min: null, max: null, minRaw: "", maxRaw: "", includeUnknown: true, page: 1 });
    return `<div class="empty"><p>${EMPTY_FILTERS_MESSAGE}</p><div class="actions"><a class="btn primary" href="/jobs">Show all jobs</a><a class="btn" href="${escapeHtml(clearExperience)}">Clear experience</a></div></div>`;
  }
  if (view.jobs.length === 0) {
    const last = view.lastHref === null ? "" : `<a class="btn" href="${escapeHtml(view.lastHref)}">Last page</a>`;
    return `<div class="empty"><p>This page is past the end of the list.</p><div class="actions"><a class="btn primary" href="${escapeHtml(view.firstHref)}">First page</a>${last}</div></div>`;
  }
  return "";
}

function showing(view: ListView): string {
  if (view.problem !== "none") return "";
  if (view.total === 0) return `<p class="meta">0 jobs</p>`;
  const total = view.openingTotal && view.openingTotal > view.total
    ? `${formatCount(view.total)} ${view.total === 1 ? "job" : "jobs"} · ${formatCount(view.openingTotal)} openings`
    : formatCount(view.total);
  if (view.jobs.length === 0 && view.openingTotal) return `<p class="meta">${total}</p>`;
  if (view.jobs.length === 0) {
    return `<p class="meta">0 jobs on this page. ${formatCount(view.total)} jobs match.</p>`;
  }
  const start = (view.page - 1) * PAGE_SIZE + 1;
  const end = Math.min(view.total, start + view.jobs.length - 1);
  return `<p class="meta">Showing ${formatCount(Math.min(start, end))}–${formatCount(end)} of ${total}</p>`;
}

function pager(view: ListView): string {
  if (view.problem !== "none" || view.jobs.length === 0 || (view.prevHref === null && view.nextHref === null)) return "";
  const prev = view.prevHref !== null ? `<a class="btn" href="${escapeHtml(view.prevHref)}" rel="prev">Previous</a>` : "";
  const next = view.nextHref !== null ? `<a class="btn" href="${escapeHtml(view.nextHref)}" rel="next">Next</a>` : "";
  return `<nav class="pager" aria-label="Pages">${prev}<span class="meta">Page ${formatCount(view.page)} of ${formatCount(Math.max(view.page, view.pageCount))}</span>${next}</nav>`;
}

function savedBanner(savedAt: string | null, partial = false): string {
  return savedAt === null ? "" : `<p class="notice" role="status">${escapeHtml(savedNotice(savedAt, Date.now(), partial))}</p>`;
}

export function renderWaitingFrame(chrome: Chrome, google = false): string {
  const title = google ? "Signing in — naukri24x7" : "Browse jobs — naukri24x7";
  const main = google
    ? '<div data-google-callback><noscript><a class="btn" href="/signin">Return to sign-in</a></noscript></div>'
    : "";
  return shell({ title, chrome, current: google ? "accounts" : "jobs", snapshot: null, meta: null, main });
}

export interface OpenJob {
  panel: string;
  selectedId: string;
  openingIds?: string[];
  documentTitle: string;
}

export function renderJobs(query: JobQuery, view: ListView, chrome: Chrome, open: OpenJob | null = null, fragment = false): string {
  const listHref = jobsHref(query, { page: view.page });
  const panel = open?.panel ?? "";
  const session = view.live && chrome.account ? chrome.jobsSession : undefined;
  const selected = view.jobs.find(job => job.id === open?.selectedId)
    ?? view.jobs.find(job => open?.openingIds?.includes(job.id));
  const cards = view.jobs
    .map((job) => jobCard(job, `/jobs/${job.id}?from=${encodeURIComponent(listHref)}`, job === selected, session ? view.matches?.get(job.id) : undefined))
    .join("");
  const notes = [
    query.unrecognizedField ? "That field isn't in this list. Showing all jobs." : "",
    query.unrecognizedType ? "That job type isn't in this list. Showing all job types." : "",
    view.typePaused ? "The saved list doesn't have job types, so that filter is paused until live jobs are back." : "",
    query.fresher && !view.live ? "The experience-level filter is paused while you're viewing the saved list." : "",
  ].filter((note) => note !== "").map((note) => `<p class="hint">${escapeHtml(note)}</p>`).join("");
  const filtersOn = query.text !== "" || query.field !== "all" || query.jobType !== "all" || query.fresher || query.minRaw !== "" || query.maxRaw !== "" || !query.includeUnknown || query.unrecognizedField || query.unrecognizedType;
  const filtersOpen = filtersOn || query.yearsInvalid || query.orderInvalid ? " checked" : "";
  const filtersMark = filtersOn ? " · on" : "";
  const lede = view.savedAt === null ? "" : '<p class="lede">Explore the saved jobs.</p>';
  const heading = panel === "" ? `<h1 class="page-title">Browse jobs</h1>` : `<p class="page-title">Browse jobs</p>`;
  const split = panel === "" ? "" : `<div class="job-split" role="separator" aria-orientation="vertical" aria-label="Resize job detail" aria-valuemin="280" aria-valuenow="400" aria-valuemax="668" tabindex="0"></div>`;
  const browse = `<div class="browse" id="job-results"${session ? ` data-jobs-session="${escapeHtml(session)}"` : ""}>
        <div class="jobs-intro">
          ${heading}
          ${jobsViewSwitch()}
          ${showing(view)}
          ${lede}
          ${savedBanner(view.savedAt, view.partial)}
          <button class="btn tiny" type="button" data-results-toggle aria-controls="job-results" hidden>Show results</button>
        </div>
        <input class="filters-toggle" id="filters-toggle" type="checkbox"${filtersOpen}>
        <label class="filters-toggle-label" for="filters-toggle">${ICON_FILTER}<span class="when-closed">Filters${filtersMark}</span><span class="when-open">Hide filters</span></label>
        <aside class="filters-rail" aria-label="Filters">${filters(query)}</aside>
        <div class="results">
          ${notes}
          ${listState(query, view)}
          <div class="cards">${cards}</div>
          ${pager(view)}
        </div>
      </div>`;
  if (fragment) return `<!DOCTYPE html><html lang="en"><body>${browse}</body></html>`;
  const main = `<div class="jobs-shell">${panel}${split}${browse}${forYouTemplate()}<template id="job-panel-shell">${jobPanelHead(null, listHref, "", "")}<div class="job-panel-scroll"><p class="job-pending" role="status">Loading this job</p><p class="meta" data-pending-facts></p><div class="job-skeleton" aria-hidden="true"><i></i><i></i><i></i><i></i></div></div></template></div>`;
  return shell({ title: open?.documentTitle || "Browse jobs — naukri24x7", chrome, current: "jobs", snapshot: null, meta: null, main });
}

/** Plain text from the API as escaped paragraphs: never HTML (D-068). */
export function descriptionHtml(text: string): string {
  return text
    .split(/\n{2,}/)
    .map((paragraph) => paragraph.trim())
    .filter((paragraph) => paragraph !== "")
    .slice(0, 400)
    .map((paragraph) => {
      if (/^(?:About (?:us|the role|the company)|What you(?: will|'ll) do|Responsibilities|Qualifications|Requirements|Preferred qualifications|Benefits|How to apply):?$/i.test(paragraph)) {
        return `<h3>${escapeHtml(paragraph.replace(/:$/, ""))}</h3>`;
      }
      const lines = paragraph.split("\n");
      if (lines.length > 1 && lines.every((line) => /^[•*-] +/.test(line))) {
        return `<ul>${lines.map((line) => `<li>${escapeHtml(line.replace(/^[•*-] +/, ""))}</li>`).join("")}</ul>`;
      }
      return `<p>${escapeHtml(paragraph).replaceAll("\n", "<br>")}</p>`;
    })
    .join("");
}

export function jobDocumentTitle(job: PreviewJob): string {
  return `${job.title} — ${job.company} — naukri24x7`;
}

const ICON_RESULTS = `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M4 5h6v14H4zM13 7h7M13 12h7M13 17h7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
const ICON_SHARE = `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M12 16V4M8 8l4-4 4 4M5 13v6a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
const ICON_OPEN = `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M14 5h5v5M19 5l-8 8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M17 13v5a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1V8a1 1 0 0 1 1-1h5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
const ICON_CLOSE = `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M6 6l12 12M18 6L6 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>`;
const ICON_COPY = `<svg class="share-mark" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><rect x="8" y="8" width="12" height="12" rx="2" fill="none" stroke="currentColor" stroke-width="2"/><path d="M6 16H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1" fill="none" stroke="currentColor" stroke-width="2"/></svg>`;
const ICON_EMAIL = `<svg class="share-mark" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><rect x="3" y="5" width="18" height="14" rx="2" fill="none" stroke="currentColor" stroke-width="2"/><path d="M4 7l8 6 8-6" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"/></svg>`;
const ICON_SHEET = `<svg class="share-mark" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M12 15V3M8 7l4-4 4 4M6 13v6a1 1 0 0 0 1 1h10a1 1 0 0 0 1-1v-6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;

/**
 * Social destination marks are the Simple Icons glyphs (CC0-1.0,
 * https://github.com/simple-icons/simple-icons), inlined so the page does not
 * request another host. WhatsApp, LinkedIn, X, Facebook and Telegram names and
 * logos belong to their owners. Copy, Email and the device share sheet use
 * original utility icons, not those marks.
 */
function brandMark(path: string, fill: string): string {
  return `<svg class="share-mark" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path fill="${fill}" d="${path}"/></svg>`;
}

const SHARE_MARKS: Record<string, string> = {
  WhatsApp: brandMark("M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 0 1-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 0 1-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 0 1 2.893 6.994c-.003 5.45-4.435 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0 0 12.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 0 0 5.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 0 0-3.48-8.413", "#25D366"),
  LinkedIn: brandMark("M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85 3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433a2.062 2.062 0 0 1-2.063-2.065 2.064 2.064 0 1 1 2.063 2.065zm1.782 13.019H3.555V9h3.564v11.452zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0h.003z", "#0A66C2"),
  X: brandMark("M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z", "currentColor"),
  Facebook: brandMark("M24 12.073c0-6.627-5.373-12-12-12s-12 5.373-12 12c0 5.99 4.388 10.954 10.125 11.854v-8.385H7.078v-3.47h3.047V9.43c0-3.007 1.792-4.669 4.533-4.669 1.312 0 2.686.235 2.686.235v2.953H15.83c-1.491 0-1.956.925-1.956 1.874v2.25h3.328l-.532 3.47h-2.796v8.385C19.612 23.027 24 18.062 24 12.073z", "#1877F2"),
  Telegram: brandMark("M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z", "#26A5E4"),
  Email: ICON_EMAIL,
};

/** Standalone detail. `layout=job` skips the results read. The shared URL stays `/jobs/<id>`. */
function standaloneJobHref(id: string, back: string): string {
  const params = new URLSearchParams();
  params.set("layout", "job");
  if (back !== "/jobs") params.set("from", back);
  return `/jobs/${id}?${params.toString()}`;
}

function shareMenu(job: PreviewJob, origin: string): string {
  const url = canonicalJobUrl(origin, job.id);
  if (url === null) return "";
  const title = `${job.title} — ${job.company}`;
  const links = shareDestinations(url, title).map((link) => {
    const blank = link.label === "Email" ? "" : ` target="_blank" rel="noopener noreferrer"`;
    return `<a class="share-row" href="${escapeHtml(link.href)}"${blank}>${SHARE_MARKS[link.label] ?? ""}<span>${link.label}</span></a>`;
  }).join("");
  return `<details class="share-menu"><summary class="btn tiny icon" role="button" aria-label="Share">${ICON_SHARE}</summary><!-- Destination marks: Simple Icons CC0-1.0 (https://github.com/simple-icons/simple-icons). Names and logos belong to their owners. Copy, Email and the device share sheet use utility icons. --><div>
      <button type="button" class="share-row" data-copy-link="${escapeHtml(url)}">${ICON_COPY}<span>Copy link</span></button>
      <button type="button" class="share-row" hidden data-native-share data-share-url="${escapeHtml(url)}" data-share-title="${escapeHtml(title)}">${ICON_SHEET}<span>Phone share sheet</span></button>
      <p id="share-status" class="meta" role="status"></p>
      <input class="share-url" type="text" readonly hidden spellcheck="false" aria-label="Job link" value="${escapeHtml(url)}">
      ${links}
    </div></details>`;
}

/** Signed-out single job (D-064): title, company, branding and a sign-in return. No other job fields. */
export function renderSharedJob(job: { title: string; company: string }, signInHref: string, signUpHref: string, chrome: Chrome, pageUrl: string): string {
  const main = `<article class="shared-preview">
      <p class="meta">${escapeHtml(job.company)}</p>
      <h1>${escapeHtml(job.title)}</h1>
      <div class="actions"><a class="btn primary" href="${escapeHtml(signInHref)}">Sign in to see the full job and apply</a></div>
      <p class="muted">Sign in to save this job or track your application.</p>
    </article>`;
  return shell({
    title: `${job.title} — ${job.company} — naukri24x7`,
    chrome,
    current: "jobs",
    snapshot: null,
    meta: null,
    main,
    openGraph: { title: job.title, description: job.company, url: pageUrl },
    signInHref,
    signUpHref,
  });
}

/** Employer experience in the stated unit, or a labelled suggestion. */
function experienceFact(job: PreviewJob | LiveJob): string {
  const facts = "facts" in job ? job.facts : null;
  if (facts !== null && (facts.experienceMonthsMin !== null || facts.experienceMonthsMax !== null)) {
    const label = experienceInterval(facts.experienceMonthsMin, facts.experienceMonthsMax, "month");
    return `<div><dt>Experience</dt><dd>${escapeHtml(label)}</dd></div>`;
  }
  const marked = job.fresherTier === "fresher" || job.fresherTier === "early_career";
  if (
    facts !== null
    && !marked
    && facts.suggestedLabel === "Naukri24x7 suggested"
    && job.experienceMin === null
    && job.experienceMax === null
    && facts.suggestedMin !== null
    && facts.suggestedMax !== null
  ) {
    return `<div><dt>Experience</dt><dd class="suggested-experience"><span class="suggested-years">${escapeHtml(yearInterval(facts.suggestedMin, facts.suggestedMax))}</span><span class="fact-note">${escapeHtml(facts.suggestedLabel)}</span></dd></div>`;
  }
  if (job.experienceMin === null && job.experienceMax === null) return "";
  return `<div><dt>Experience</dt><dd>${escapeHtml(experienceLabel(job))}</dd></div>`;
}

/** Supported compensation only. The saved snapshot has no facts object, so this row stays off that fallback. */
function payFacts(job: PreviewJob | LiveJob): string {
  if (!("facts" in job)) return "";
  const facts = job.facts;
  const rows: string[] = [];
  const period = facts.payUnit === "INR/year" ? "a year" : facts.payUnit === "INR/month" ? "a month" : null;
  const pay = moneyAmount(facts.payMin, facts.payMax);
  if (pay !== null && period !== null) {
    const basis = facts.payBasis === "ctc" ? ", CTC" : facts.payBasis === "fixed" ? ", fixed pay" : "";
    const terms = escapeHtml(period + basis);
    const range = facts.payMin !== null && facts.payMax !== null && facts.payMin !== facts.payMax;
    rows.push(range
      ? `<div class="fact-pay-range"><dt>Pay</dt><dd>${escapeHtml(pay)} <span class="fact-pay-terms">${terms}</span></dd></div>`
      : `<div><dt>Pay</dt><dd>${escapeHtml(pay)} ${terms}</dd></div>`);
  }
  const stipend = facts.stipendUnit === "INR/month" ? moneyInterval(facts.stipendMin, facts.stipendMax, "a month") : null;
  if (stipend !== null) rows.push(`<div><dt>Stipend</dt><dd>${escapeHtml(stipend)}</dd></div>`);
  if (facts.foreignPay !== null) {
    rows.push(`<div><dt>Stated pay</dt><dd>${escapeHtml(facts.foreignPay)}<span class="fact-note">Not converted to INR</span></dd></div>`);
  }
  return rows.join("");
}

const ICON_FILTER = '<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M3 6h18M6 12h12M9 18h6"/></svg>';
const ICON_BACK = '<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6"><path d="m14 5-7 7 7 7"/></svg>';
const ICON_EXPAND = '<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M14 4h6v6m0-6-6 6M10 20H4v-6m0 6 6-6"/></svg>';

function jobPanelHead(job: PreviewJob | null, back: string, origin: string, apply: string, hint = ""): string {
  const company = job?.company ?? "";
  const initials = company.trim().split(/\s+/u).slice(0, 2).map((part) => Array.from(part)[0] ?? "").join("").toUpperCase();
  const pending = job === null;
  const actions = pending
    ? '<span data-job-actions aria-hidden="true"></span>'
    : `${shareMenu(job, origin)}<a class="btn tiny icon" href="${escapeHtml(standaloneJobHref(job.id, back))}" target="_blank" rel="noopener noreferrer" aria-label="Open job in new tab">${ICON_OPEN}</a>`;
  const backLabel = pending ? "Close" : "Back to results";
  return `<div class="job-panel-head">
    <div class="job-panel-bar">
      <a class="btn tiny icon" href="${escapeHtml(back)}" data-panel-close aria-label="${backLabel}">${ICON_BACK}</a>
      <button type="button" class="btn tiny icon" data-results-toggle aria-pressed="false" aria-controls="job-results" aria-label="Hide results">${ICON_RESULTS}</button>
      <span class="job-crumb"><span>Jobs</span><span aria-hidden="true">/</span><strong data-job-crumb>${escapeHtml(company)}</strong></span>
      ${actions}
      <button type="button" class="btn tiny icon" data-pane-expand="detail" aria-label="Expand job">${ICON_EXPAND}</button>
      <button type="button" class="btn tiny icon" data-close-job aria-label="Close job">${ICON_CLOSE}</button>
      <button type="button" class="btn tiny" data-jobs-profile>Profile</button>
    </div>
    <div class="job-heading">
      <div class="job-company-row">
        <span class="identity-tile" aria-hidden="true">${escapeHtml(initials)}</span>
        <div class="job-heading-copy"><p class="company">${escapeHtml(company)}</p><p class="meta" data-job-location>${job ? escapeHtml(locationLabel(job)) : ""}</p></div>
        ${pending ? '<span class="job-apply-placeholder" aria-hidden="true"></span>' : apply}
      </div>
      ${hint}
      <h1 tabindex="-1" id="job-panel-title">${escapeHtml(job?.title ?? "")}</h1>
      ${job ? lastCheckedNote(job) : ""}
    </div>
  </div>`;
}

/** The signed-in job. Title and company lead; Apply sits with them. Share uses the canonical site URL. */
function openingLinks(job: PreviewJob, offset: number): string {
  const count = job.openingCount;
  if (!count || count < 2 || !job.openings?.length) return "";
  const items = job.openings.map((item, index) => {
    const url = employerApplyUrl(item.applyUrl);
    const label = "Opening " + formatCount(offset + index + 1);
    const destination = item.careersPage ? " · Careers page" : "";
    const link = url
      ? `<a href="${escapeHtml(url)}" target="_blank" rel="noopener noreferrer" aria-label="Apply for ${label.toLowerCase()}${destination} (opens in a new tab)">${label}${destination} ↗</a>`
      : `<span>${label} · Link unavailable</span>`;
    return `<li data-opening="${escapeHtml(item.id)}">${link}<span class="meta">${publicationHtml(displayPublication(item))}</span></li>`;
  }).join("");
  const end = offset + job.openings.length;
  const more = end < count ? `<button type="button" class="btn tiny" data-more-openings="${end}">Show more</button>` : "";
  return `<section class="identical-openings" aria-labelledby="opening-title">
    <h2 id="opening-title">${formatCount(count)} identical openings</h2>
    <ul>${items}</ul>${more}<span role="status" class="meta"></span></section>`;
}

// Keep the same ordered, whole-word consumption as filter.EmptyDescription.
const headingWords = headings.map(heading => heading.split(" "));
function descriptionWords(text: string): string[] {
  return text.toLowerCase().match(/[\p{L}\p{M}\p{N}]+/gu) ?? [];
}

function emptyDescription(title: string, text: string): boolean {
  const words = descriptionWords(text);
  const titleWords = new Set(descriptionWords(title));
  for (let i = 0; i < words.length;) {
    const heading = headingWords.find(parts => parts.every((part, j) => words[i + j] === part));
    if (heading) i += heading.length;
    else if (titleWords.has(words[i]!)) i++;
    else return false;
  }
  return true;
}

export function renderJobPanel(job: PreviewJob | LiveJob, back: string, origin: string, savedAt: string | null = null, partial = false, openingOffset = 0): string {
  const apply = employerApplyUrl(job.applyUrl);
  const place = job.locations.length === 1 ? " in " + escapeHtml(locationLabel(job)) : "";
  const hint = apply && job.careersPage
    ? `<p class="meta" id="apply-hint">Opens the careers page of ${escapeHtml(job.company)}. Look there for "${escapeHtml(job.title)}"${place}.</p>`
    : "";
  const applyBlock = apply === null
    ? `<p class="apply-missing">This preview doesn't have a verified employer link for this job.</p>`
    : `<a class="btn primary" href="${escapeHtml(apply)}" target="_blank" rel="noopener noreferrer" aria-label="Apply on the company site (opens in a new tab)"${hint ? ' aria-describedby="apply-hint"' : ""}>Apply</a>`;
  const type = job.jobType === undefined || job.jobType === "not-stated" ? "" : `<div><dt>Job type</dt><dd>${escapeHtml(jobTypeLabel(job.jobType))}</dd></div>`;
  const workMode = "workMode" in job ? job.workMode : null;
  const work = workMode === "remote" ? "Remote" : workMode === "hybrid" ? "Hybrid" : workMode === "onsite" ? "On-site" : "";
  const workFact = work ? `<div><dt>Work mode</dt><dd>${work}${"workModeFromDescription" in job && job.workModeFromDescription ? '<span class="fact-note">From the description</span>' : ""}</dd></div>` : "";
  const date = displayPublication(job);
  const posted = `<div><dt>${escapeHtml(date.label)}</dt><dd>${publicationHtml(date, true)}</dd></div>`;
  const fresher = fresherLabel(job);
  const level = job.fresherTier === "fresher" ? "Fresher" : "Early career";
  const fresherFact = fresher === null ? "" : `<div class="fresher-fact"><dt>Experience level</dt><dd>${level}<span class="fact-note">${escapeHtml(fresher)}</span></dd></div>`;
  const facts = experienceFact(job) + fresherFact + payFacts(job) + workFact + type + posted;
  let about = "";
  if ("description" in job) {
    let body: string;
    if (emptyDescription(job.title, job.description)) {
      const more = apply && !job.careersPage
        ? ` <a href="${escapeHtml(apply)}" target="_blank" rel="noopener noreferrer">Open the job on the employer's site</a> to read more.`
        : "";
      body = `<p>The employer gives no description here.${more}</p>`;
    } else {
      body = descriptionHtml(job.description);
      if (job.descriptionTruncated) body += `<p class="meta">The rest of the description is on the company site.</p>`;
    }
    about = `<section class="description" aria-labelledby="about-job"><h2 id="about-job">About the job</h2>${body}</section>`;
  }
  const saved = savedAt === null ? "" : `<p class="notice" role="status">${escapeHtml(savedNotice(savedAt, Date.now(), partial))}</p>`;
  return `<aside id="job-panel" class="job-panel" role="dialog" aria-modal="false" aria-labelledby="job-panel-title" tabindex="-1" data-job-id="${escapeHtml(job.id)}"${job.openingIds ? ` data-opening-ids="${escapeHtml(job.openingIds.join(" "))}"` : ""} data-document-title="${escapeHtml(jobDocumentTitle(job))}">
    ${jobPanelHead(job, back, origin, applyBlock, hint)}
    <div class="job-panel-scroll">
      ${saved}
      <section class="job-tracker" data-job-tracker aria-label="Job actions">
        <div class="tracker-actions" aria-label="Your choices">
          <button class="btn tiny" type="button" data-track-action="save">Save</button>
          <button class="btn tiny" type="button" data-track-action="applied">Applied</button>
          <button class="btn tiny" type="button" data-track-action="hide">Hide</button>
          <button class="btn tiny" type="button" data-track-action="not_interested">Not interested</button>
        </div>
        <p class="meta" data-track-status role="status"></p>
        <div class="tracker-actions" data-track-extra></div>
      </section>
      <article class="detail">
        ${facts ? `<dl class="job-facts">${facts}</dl>` : ""}
        ${openingLinks(job, openingOffset)}
        ${about}
      </article>
      ${jobReportForm(job.id)}
    </div>
  </aside>`;
}

/** A job the list could not be drawn beside. The panel is still the same detail. */
export function renderJobFrame(panel: string, chrome: Chrome, documentTitle: string, note = "", layout?: "job"): string {
  const notice = note === "" ? "" : `<p class="notice" role="status">${escapeHtml(note)}</p>`;
  return shell({
    title: documentTitle,
    chrome,
    current: "jobs",
    snapshot: null,
    meta: null,
    main: `${notice}<div class="jobs-shell" data-panel-standalone${layout === "job" ? " data-job-page" : ""}>${panel}</div>`,
  });
}

export function renderAccounts(snapshot: PreviewSnapshot | null, meta: SnapshotMeta | null, chrome: Chrome, intended = "/jobs", welcome = false): string {
  return shell({ title: "Account settings — naukri24x7", chrome, current: "accounts", snapshot, meta, main: ACCOUNT_MAIN.replace('id="account-panel"', 'id="account-panel"'+(welcome?' data-welcome-upload':'')+' data-next="' + escapeHtml(intended) + '"') });
}

export function renderAlertsOff(chrome: Chrome, main: string): string {
  // The address of this page holds a key. Chromium sends the full address when an inline stylesheet asks for a
  // font, whatever the page's referrer policy says. These requests come first and send none.
  const head = ["bricolage-grotesque", "dm-sans"].map((font) =>
    `<link rel="preload" href="/fonts/${font}.woff2" as="font" type="font/woff2" crossorigin referrerpolicy="no-referrer">`).join("\n  ");
  return shell({ title: "Job alerts — naukri24x7", chrome, current: "other", snapshot: null, meta: null, main, head });
}

export function renderAccountDeleted(chrome: Chrome): string {
  return shell({
    title: "Your account was deleted — naukri24x7", chrome, current: "other",
    snapshot: null, meta: null,
    main: `<div class="settings-page"><article class="settings-step">
      <h1>Your account was deleted</h1>
      <p>You've been signed out. Thank you for using naukri24x7.</p>
      <p>Copies in our encrypted backups expire within about 8 weeks.</p>
      <a class="btn primary" href="/">Go to the homepage</a>
    </article></div>`,
  });
}

export function renderStatus(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  title: string,
  message: string,
  actions: string,
): string {
  const main = `<article class="empty"><h1>${escapeHtml(title)}</h1><p>${escapeHtml(message)}</p><div class="actions">${actions}</div></article>`;
  return shell({ title: `${title} — naukri24x7`, chrome, current: "other", snapshot, meta, main });
}

export const FAVICON_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="8" fill="#101012"/><text x="16" y="21" text-anchor="middle" font-family="ui-monospace,monospace" font-size="10" fill="#ff7438">24x7</text></svg>`;

/** Original check marks. Same-origin so img-src 'self' can paint them; data URLs cannot. */
export const CHECK_SVG = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><path d="M2 6.2 4.6 9 10 3" fill="none" stroke="#101012" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
export const CHECK_LIGHT_SVG = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><path d="M2 6.2 4.6 9 10 3" fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;

export function renderProfile(chrome: Chrome, editing = false): string { return shell({ title: editing ? "Build your profile — naukri24x7" : "Your profile — naukri24x7", chrome, current: "other", snapshot: null, meta: null, main: editing ? PROFILE_MAIN : PROFILE_VIEW_MAIN }); }

import { TERMS, PRIVACY_VERSION, PRIVACY_ADDITIONS } from "./legal.ts";

export function renderTerms(chrome: Chrome): string {
  return shell({ title: "Terms of Use — naukri24x7", chrome, current: "other", snapshot: null, meta: null,
    main: `<article class="profile-page legal">${TERMS}</article>` });
}

export function renderPrivacy(chrome: Chrome): string {
  return shell({title:"Privacy notice — naukri24x7",chrome,current:"other",snapshot:null,meta:null,main:`<article class="profile-page legal">
  <p class="kicker">Open sign-up pilot · Updated ${PRIVACY_VERSION}</p><h1>Privacy notice</h1>
  <p>naukri24x7 is the job search service at naukri247.tech. You agree to this notice when you create an account, together with our Terms of Use. You must be 18 or older. Anyone can sign up during this pilot.</p>
  <section class="legal-additions">${PRIVACY_ADDITIONS}</section>
  <h2>What we store</h2><p>We store your verified email, username, name, a password hash if you use a password, and your saved profile: the contact details, education, work, projects, skills and preferences you choose to enter. The site owner can view your saved profile, including your contact details, to run this pilot: answering support requests, checking safety and abuse, and checking job matches. Staff can't see it, every view is logged, and we never sell or share it. We also keep sessions, sign-in and security events, limited abuse-prevention records, encrypted two-step secrets and hashed recovery codes when enabled. We do not store plain-text passwords.</p>
  <p>When you save a search, we keep its filters and any name you give it in your account on the same Azure database. Unsaved search edits stay in the open For you view. You can delete a named search or reset the default to your profile from For you. Removed searches can remain in encrypted backups until those backups expire.</p>
  <p>Your tracker, including application notes and referrals, is private to your account. You can remove an entry at any time. Closed-job entries are kept for six months after the posting closes, and deleting your account removes all tracker data from the live database.</p>
  <h2>Where it goes</h2><p>Account and profile records are stored in Azure Database for PostgreSQL in East Asia (Hong Kong), with the API in the same region. Cloudflare serves and protects the website and forwards account requests; your browser holds secure sign-in cookies and site preferences. Unsaved profile drafts stay only in the page memory until you save or leave. Modal gets only the facts named in “How we double-check Strong matches”, under a random key, and nothing else from your account.</p>
  <p>Resend sends verification and recovery email and receives the delivery address and message. If you turn on email alerts, Resend also receives your current verified address and the digest of public job listings. We keep alert preferences and delivery records in your account. You can turn alerts off in Account settings. Google receives sign-in information only if you choose Continue with Google; we request your verified email, name and stable Google identifier. We do not keep Google access tokens.</p>
  <h2>Resume imports and optional copies</h2><p>We read PDF and DOCX resumes in memory on the API server to create an editable draft. No imported profile is saved until you confirm it. Unsaved drafts and selected files stay only in page memory. We keep a private copy in Cloudflare R2 in Asia-Pacific only when private storage is configured and you tick “Keep a private copy of my resume” (off by default). When storage is off, the file is discarded after reading. The database stores metadata for retained copies, without extracted text. You can delete a retained copy from your profile at any time; deleting a copy does not remove your saved profile.</p>
  <h2>Why we keep it</h2><p>We use this information to run your account, save your profile, verify sign-ins and protect the service. We do not sell your information or use it for ads. We do not use advertising trackers or third-party analytics.</p>
  <h2>Jobs activity</h2><p>Jobs activity is off by default. You can turn it on in Account settings. If you do, and only while recording is on, we store that your account opened the Jobs workspace or a signed-in job page on that IST calendar day. One day is one row, including when you use more than one device or the page tries again. We do not add an analytics cookie. We do not store search text, job details or profile data for this count. The existing sign-in cookie is what tells us the account. Turning Jobs activity off deletes those days. Deleting your account deletes them too. A day is deleted after 45 days. These days are not included in the encrypted account backups. The owner dashboard shows only the resulting counts.</p>
  <h2>Retention and deletion requests</h2><p>Your account and saved profile remain until deletion is requested. Sessions expire after 30 days without renewal. Expired sign-in flows and abuse records are cleaned regularly; security events are kept for up to 90 days. Azure keeps automatic database restore points for 7 days. We also make encrypted nightly backups of account and profile records, kept in Cloudflare R2 in Asia-Pacific for up to about 8 weeks (14 daily + 8 weekly copies). A bucket rule deletes anything older than 70 days. Removed records can remain in these encrypted backups until they age out.</p>
  <p>To delete your account, open <a href="/accounts">Account settings</a> and choose Delete account. Account data is removed when you confirm. Private resume copies are removed from Cloudflare R2 within 24 hours. If you can’t use the in-app option or have a privacy question, email <a href="mailto:privacy@naukri247.tech">privacy@naukri247.tech</a> from your verified account email. We will verify ownership and handle the request manually. If our hosting region changes, we will update this notice first.</p>
  </article>`});
}

export function renderBot(chrome: Chrome): string {
  return shell({
    title: "Crawler policy — naukri24x7", chrome, current: "other", snapshot: null, meta: null,
    main: `<article class="profile-page crawler-policy">
      <h1>Crawler policy</h1>
      <p>The naukri24x7 crawler reads public job listings on company career sites and their hiring systems. This user agent identifies our requests.</p>
      <p><code>naukri247-bot/&lt;version&gt; (+https://naukri247.tech/bot)</code></p>
      <h2>Site controls</h2>
      <p>We respect your <code>robots.txt</code>. Add these two lines to opt out.</p>
      <pre><code>User-agent: naukri247-bot
Disallow: /</code></pre>
      <p>If a site answers one of our requests with a bot challenge, we send it no more requests for the rest of that crawl. We do not solve challenges, imitate a web browser or switch IP addresses.</p>
      <h2>How requests are sent</h2>
      <p>Our crawler sends most requests with its own built-in HTTP client. Some sites, including Workday career sites, are read with the standard curl program instead. Every request carries the same naukri247-bot user agent and follows the same robots.txt, rate and challenge rules.</p>
      <p>When Web Bot Auth is enabled, we sign every crawler request so sites can verify that it came from us. The <code>Signature-Agent</code> value is <code>${BOT_SIGNATURE_AGENT}</code>. The public key directory is <a href="${KEY_DIRECTORY_URL}"><code>${KEY_DIRECTORY_URL}</code></a>.</p>
      <h2>Schedule and rate</h2>
      <p>Scheduled checks start at 05:30, 13:30 and 21:30 IST. We make at most one request per second per host, and go slower on some hiring systems or when a site asks us to wait.</p>
      <h2>Contact</h2>
      <p>For crawling or opt-out questions, email <a href="mailto:privacy@naukri247.tech">privacy@naukri247.tech</a>.</p>
    </article>`,
  });
}

const hiringSystemNames = new Map(Object.entries({
  ashby: "Ashby", eightfold: "Eightfold", freshteam: "Freshteam", greenhouse: "Greenhouse",
  jsonld: "Company career sites", keka: "Keka", lever: "Lever", phenom: "Phenom",
  smartrecruiters: "SmartRecruiters", workable: "Workable", workday: "Workday", zohorecruit: "Zoho Recruit",
}));

export function hiringSystem(platform: string): string {
  return hiringSystemNames.get(platform) ?? platform;
}

const coverageAlphabet = new Intl.Collator("en-IN", { sensitivity: "base", numeric: true });

export function renderCoverage(chrome: Chrome, view: CoverageView, rawQuery: string): string {
  const query = rawQuery.trim().slice(0, 120);
  const how = `<section class="coverage-method" aria-labelledby="coverage-method">
    <h2 id="coverage-method">How we collect jobs</h2>
    <p>We collect public listings from company career sites and their hiring systems. We use public directories and links to find employers’ official career pages.</p>
    <p>Scheduled checks run about three times a day. Workday and Eightfold career sites are checked once a day. We hide listings once we confirm they are closed, or when more than seven days pass without confirmation (14 days for Workday listings). We don’t list jobs posted more than a year ago.</p>
    <p>We do not collect jobs from LinkedIn, Indeed or Naukri.</p>
    <p>We follow robots.txt, identify ourselves as naukri247-bot on every request and keep requests slow. If a site answers with a bot challenge, we stop requesting it for the rest of that crawl. Companies can ask us to stop at any time. <a href="/bot">Read our crawler policy</a>.</p>
  </section>`;
  let main = `${how}<section class="coverage-unavailable" aria-labelledby="coverage-unavailable">
    <h2 id="coverage-unavailable">Coverage data is temporarily unavailable</h2>
    <p>Check back shortly for the totals and company list.</p><a class="btn" href="/coverage">Try again</a>
  </section>`;
  if (view) {
    const data = view.data;
    const updated = data.updatedAt ? formatIst(data.updatedAt) : null;
    const lastUpdated = updated && data.updatedAt
      ? `Last updated <time datetime="${escapeHtml(data.updatedAt)}">${updated}</time>`
      : "Last updated time is unavailable";
    const totals: [string, number][] = [
      ["Companies tracked", data.companyCount], ["Active jobs", data.activeJobs],
      ["Full-time jobs", data.fullTime], ["Internships", data.internships],
    ];
    const systems = data.systems
      .map(({ platform, boards }) => ({ name: hiringSystem(platform), boards }))
      .sort((a, b) => coverageAlphabet.compare(a.name, b.name));
    const search = query.toLocaleLowerCase("en-IN");
    const companies = data.companies
      .filter(({ name }) => name.toLocaleLowerCase("en-IN").includes(search))
      .sort((a, b) => coverageAlphabet.compare(a.name, b.name));
    const directory = companies.length > 0
      ? `<ul class="coverage-companies" role="list">${companies.map(({ name, systems }) => `<li>
          <strong>${escapeHtml(name)}</strong>
          <span>${escapeHtml(systems.map(hiringSystem).sort(coverageAlphabet.compare).join(" · "))}</span>
        </li>`).join("")}</ul>`
      : `<p class="muted">${query ? "No company names match that search." : "There are no active boards in the company directory yet."}</p>`;
    main = `<section aria-label="Coverage totals">
      <dl class="coverage-totals">${totals.map(([label, count]) => `<div><dt>${label}</dt><dd>${formatCount(count)}</dd></div>`).join("")}</dl>
      <p class="coverage-updated muted">${lastUpdated}.${view.cached ? ` Showing saved coverage, retrieved <time datetime="${new Date(view.fetchedAt).toISOString()}">${formatIst(new Date(view.fetchedAt).toISOString())}</time>.` : ""}</p>
    </section>
    <div class="coverage-summary">
      ${how}
      <section class="coverage-systems" aria-labelledby="coverage-systems">
        <h2 id="coverage-systems">Active boards by hiring system</h2>
        ${systems.length ? `<dl>${systems.map(({ name, boards }) =>
          `<div><dt>${escapeHtml(name)}</dt><dd>${formatCount(boards)}</dd></div>`).join("")}</dl>`
          : '<p class="muted">There are no active boards right now.</p>'}
      </section>
    </div>
    <section class="coverage-directory" id="companies" aria-labelledby="coverage-companies">
      <h2 id="coverage-companies">Companies A–Z</h2>
      <form action="/coverage#companies" method="get" role="search" aria-label="Company directory">
        <label for="coverage-query">Search by company name</label>
        <div>
          <input id="coverage-query" name="q" type="search" maxlength="120" value="${escapeHtml(query)}">
          <button class="btn" type="submit">Search</button>
          ${query ? '<a class="btn" href="/coverage#companies">Clear</a>' : ""}
        </div>
      </form>
      ${query && companies.length ? `<p class="muted">${formatCount(companies.length)} of ${formatCount(data.companyCount)} companies</p>` : ""}
      ${directory}
    </section>`;
  }
  return shell({
    title: "Coverage — naukri24x7", chrome, current: "coverage", snapshot: null, meta: null,
    main: `<article class="coverage-page">
      <header class="coverage-intro"><h1>Coverage</h1><p class="lede">Where naukri24x7 finds tech jobs in India and remote roles open to India.</p></header>
      ${main}
    </article>`,
  });
}

const ADMIN_ROLE_LABELS: Record<string, string> = {
  support: "Support",
  privacy: "Privacy",
  catalog: "Catalog and moderation",
  crawl_ops: "Crawl operations",
};

function adminRoleText(roles: readonly string[]): string {
  return roles.map((role) => ADMIN_ROLE_LABELS[role] ?? role).filter(Boolean).join(", ");
}

export function renderAdminSuite(
  chrome: Chrome,
  title: string,
  main: string,
  adminHeader?: AdminHeaderMeta,
): string {
  const meta = adminHeader ?? { mode: "locked" as const, owner: chrome.adminOnly === true, roles: [] };
  const open = meta.mode === "open";
  const showMenu = Boolean(open && meta.showMenu && meta.drawerHtml);
  const locksAt = meta.locksAt ? escapeHtml(meta.locksAt) : "";
  const lockCopy = locksAt ? `locks ${locksAt} IST, or after 15 idle minutes` : "active";
  const themeColor = chrome.theme === "light" ? "#f4f4f5" : "#101012";
  const themeValue = chrome.theme === "dark" ? "light" : "dark";
  const themeLabel = chrome.theme === "dark" ? "Light theme" : "Dark theme";
  const staffRoleLine = !meta.owner && meta.roles.length > 0
    ? `<span class="adm-role-label">${escapeHtml(adminRoleText(meta.roles))}</span><a class="adm-top-site" href="/jobs">Jobs site</a>`
    : "";
  const statusLine = open
    ? `<span class="adm-status-text" data-adm-header-status><span class="adm-dot ok" aria-hidden="true"></span><span>Admin mode open · ${lockCopy}</span></span><button type="button" class="adm-btn adm-lock-btn" data-admin-lock-now>Lock now</button>`
    : `<span class="adm-status-text" data-adm-header-status><span class="adm-dot" aria-hidden="true"></span><span>Admin mode locked</span></span>`;
  const mobileStrip = showMenu
    ? `<div class="adm-mobile-strip" data-adm-mobile-strip><span><span class="adm-dot ok" aria-hidden="true"></span><span>Open${locksAt ? ` · locks ${locksAt} IST` : ""}</span></span><button type="button" class="adm-strip-lock" data-admin-lock-now>Lock now</button></div>`
    : `<div class="adm-mobile-strip adm-mobile-strip-locked"><span><span class="adm-dot" aria-hidden="true"></span><span>${meta.mode === "locked" ? "Locked" : "Admin"}</span></span><span class="adm-strip-actions"><a class="adm-strip-link" href="/accounts">Account settings</a><button type="button" class="adm-strip-link" data-admin-signout>Sign out</button></span></div>`;
  const drawer = showMenu
    ? `<div id="adm-drawer" class="adm-drawer" hidden role="dialog" aria-modal="true" aria-label="Admin sections">
      <div class="adm-drawer-backdrop" data-adm-drawer-close></div>
      <div class="adm-drawer-panel">
        <div class="adm-drawer-head">
          <div class="adm-brand"><span class="adm-wordmark">naukri<span>24x7</span></span><span class="adm-pill">ADMIN</span></div>
          <button type="button" class="adm-menu-btn adm-drawer-close" aria-label="Close admin menu" data-adm-drawer-close><svg width="20" height="20" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="M5 5l10 10M15 5L5 15"></path></svg></button>
        </div>
        ${!meta.owner && meta.roles.length > 0 ? `<div class="adm-drawer-role">${escapeHtml(adminRoleText(meta.roles))} · <a href="/jobs">Jobs site</a></div>` : ""}
        <div class="adm-drawer-nav">${meta.drawerHtml}</div>
        <div class="adm-drawer-foot">
          <a class="adm-btn" href="/accounts">Account settings</a>
          <button type="button" class="adm-btn" data-admin-signout>Sign out</button>
          <form method="post" action="/theme" class="adm-drawer-theme">
            <input type="hidden" name="next" value="${escapeHtml(chrome.returnTo)}">
            <button class="adm-btn" type="submit" name="theme" value="${themeValue}">${themeLabel}</button>
          </form>
        </div>
      </div>
    </div>`
    : "";
  return `<!DOCTYPE html>
<html lang="en" data-theme="${chrome.theme}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="theme-color" content="${themeColor}">
  <meta name="robots" content="noindex">
  <title>${escapeHtml(title)} — naukri24x7</title>
  <link rel="icon" href="/favicon.svg" type="image/svg+xml">
  <style>${SITE_CSS}${ADMIN_CSS}</style>
</head>
<body class="adm-page" data-has-menu="${showMenu ? "1" : "0"}">
  ${WAIT_TEMPLATE}
  <a class="skip" href="#content">Skip to content</a>
  <header class="adm-header">
    <div class="adm-brand">
      <a class="adm-wordmark" href="/admin">naukri<span>24x7</span></a>
      <span class="adm-pill">ADMIN</span>
      ${staffRoleLine}
    </div>
    <div class="adm-top-actions">
      ${statusLine}
      <a class="adm-top-link adm-top-account" href="/accounts">Account settings</a>
      <button type="button" id="header-signout" class="adm-top-btn adm-top-signout">Sign out</button>
      <form method="post" action="/theme" class="adm-theme-form">
        <input type="hidden" name="next" value="${escapeHtml(chrome.returnTo)}">
        <button class="adm-btn adm-tiny" type="submit" name="theme" value="${themeValue}">${themeLabel}</button>
        <p id="theme-status" class="theme-status" role="status"></p>
      </form>
      ${showMenu ? `<button type="button" class="adm-menu-btn" aria-label="Open admin menu" aria-expanded="false" aria-controls="adm-drawer"><svg width="20" height="20" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="M3 5h14M3 10h14M3 15h14"></path></svg></button>` : ""}
    </div>
    <p id="header-status" role="status" class="adm-header-status"></p>
  </header>
  ${mobileStrip}
  ${drawer}
  ${main}
</body>
</html>`;
}

export function renderOwnerDashboard(chrome: Chrome, state: OwnerView): string {
  const title = state.kind === "ready"
    ? "Owner dashboard — naukri24x7"
    : state.kind === "denied"
      ? "This page isn't available — naukri24x7"
      : "Owner dashboard unavailable — naukri24x7";
  return shell({
    title, chrome, current: "admin", snapshot: null, meta: null, main: ownerDashboardMain(state),
  });
}
