import { employerApplyUrl } from "./apply.ts";
import { compareJobs, jobsHref, PAGE_SIZE } from "./filter.ts";
import { domainList, experienceLabel, fieldLabel, locationLabel, postedLabel } from "./labels.ts";
import { SITE_CSS } from "./styles.ts";
import type { Domain, JobQuery, PreviewJob, PreviewSnapshot, QueryResult, SnapshotMeta } from "./types.ts";

export const EMPTY_FILTERS_MESSAGE =
  "No jobs match all of these filters right now. Try widening the experience range or adding remote jobs.";

const counts = new Intl.NumberFormat("en-IN");

export type Chrome = {
  theme: "dark" | "light";
  returnTo: string;
  loggedIn?: boolean;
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

function sampleJobs(jobs: readonly PreviewJob[]): PreviewJob[] {
  const sorted = jobs.slice().sort(compareJobs);
  const picks: PreviewJob[] = [];
  const single = (domain: Domain) =>
    sorted.find((job) => job.domains.length === 1 && job.domains[0] === domain);
  const software = single("software_it");
  const hardware = single("hardware_electronics");
  const dual = sorted.find(
    (job) => job.domains.includes("software_it") && job.domains.includes("hardware_electronics"),
  );
  if (software) picks.push(software);
  if (hardware) picks.push(hardware);
  if (dual) picks.push(dual);
  return picks;
}

function shell(options: {
  title: string;
  chrome: Chrome;
  intro: boolean;
  current: "home" | "jobs" | "accounts" | "other";
  snapshot: PreviewSnapshot | null;
  meta: SnapshotMeta | null;
  main: string;
}): string {
  const current = (name: typeof options.current) => (options.current === name ? ' aria-current="page"' : "");
  const intro = options.intro
    ? `<div class="intro">
        <div class="intro-copy">
          <p class="kicker">naukri247</p>
          <h2>Tech jobs in India.<span>Without the duplicates.</span></h2>
          <p>One list, kept from company career sites.</p>
          <div class="bar" aria-hidden="true"><i></i></div>
        </div>
        <form method="post" action="/skip-intro" class="intro-skip">
          <input type="hidden" name="next" value="/">
          <button class="btn tiny" type="submit">Skip intro</button>
        </form>
      </div>`
    : "";
  const themeValue = options.chrome.theme === "dark" ? "light" : "dark";
  const themeLabel = options.chrome.theme === "dark" ? "Light theme" : "Dark theme";
  const theme = `<form method="post" action="/theme">
        <input type="hidden" name="next" value="${escapeHtml(options.chrome.returnTo)}">
        <button class="btn tiny" type="submit" name="theme" value="${themeValue}">${themeLabel}</button>
      </form>`;
  const themeColor = options.chrome.theme === "light" ? "#f6efe8" : "#15110f";
  const authLink = options.chrome.loggedIn
    ? `<a href="/profile">Profile</a><a href="/accounts/logout">Sign out</a>`
    : `<a href="/accounts"${current("accounts")}>Sign in</a>`;

  let navItems = "";
  if (options.current === "home") {
    navItems = `
        <a href="/jobs">Browse jobs</a>
        <a href="/#serve">What we serve</a>
        <a href="/#how">How it works</a>
        <a href="/#years">Experience</a>
        ${authLink}`;
  } else if (options.current === "accounts") {
    navItems = `
        <a href="/jobs">Browse jobs</a>
        ${options.chrome.loggedIn ? `<a href="/profile">Profile</a><a href="/accounts/logout">Sign out</a>` : ""}`;
  } else if (options.current === "jobs") {
    navItems = `
        <a href="/jobs"${current("jobs")}>Browse jobs</a>
        ${authLink}`;
  } else {
    navItems = `
        <a href="/jobs">Browse jobs</a>
        ${authLink}`;
  }

  return `<!DOCTYPE html>
<html lang="en" data-theme="${options.chrome.theme}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="theme-color" content="${themeColor}">
  <meta name="robots" content="noindex">
  <title>${escapeHtml(options.title)}</title>
  <link rel="icon" href="/favicon.svg" type="image/svg+xml">
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Bricolage+Grotesque:opsz,wght@12..96,500;12..96,600&amp;family=DM+Mono:wght@400;500&amp;family=DM+Sans:wght@400;500;700&amp;family=Instrument+Serif:ital@1&amp;display=swap">
  <style>${SITE_CSS}</style>
</head>
<body>
  <a class="skip" href="#content">Skip to content</a>
  ${intro}
  <header class="header">
    <div class="header-inner">
      <a class="wordmark" href="/">naukri<span>247</span></a>
      <nav class="nav" aria-label="Primary">
        ${navItems}
        ${theme}
      </nav>
    </div>
  </header>
  <main id="content" class="wrap">
    ${options.main}
  </main>
</body>
</html>`;
}

function jobCard(job: PreviewJob, href: string): string {
  const chips = job.domains
    .map((domain) => `<span class="chip">${escapeHtml(domain === "software_it" ? "Software & IT" : "Chips & Electronics")}</span>`)
    .join("");
  return `<a class="card" href="${escapeHtml(href)}">
    <p class="meta">${escapeHtml(job.company)}</p>
    <h2>${escapeHtml(job.title)}</h2>
    <p class="meta">${escapeHtml(locationLabel(job))} · ${escapeHtml(experienceLabel(job))} · ${escapeHtml(postedLabel(job.postedAt))}</p>
    <div class="chips">${chips}</div>
  </a>`;
}

function lockIcon(): string {
  return `<span class="locked-icon" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg></span>`;
}

function passwordToggle(): string {
  return `<button type="button" class="pwd-toggle" aria-label="Show password" title="Toggle password visibility">
    <svg class="eye-open" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z"/><circle cx="12" cy="12" r="3"/></svg>
    <svg class="eye-closed" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="display:none"><path d="m9.88 9.88a3 3 0 1 0 4.24 4.24"/><path d="M10.73 5.08A10.43 10.43 0 0 1 12 5c7 0 10 7 10 7a13.16 13.16 0 0 1-1.67 2.68"/><path d="M6.61 6.61A13.526 13.526 0 0 0 2 12s3 7 10 7a9.74 9.74 0 0 0 5.39-1.61"/><line x1="2" x2="22" y1="2" y2="22"/></svg>
  </button>`;
}

export function renderHome(snapshot: PreviewSnapshot, meta: SnapshotMeta, chrome: Chrome, intro: boolean): string {
  const companies = new Set(snapshot.jobs.map((job) => job.company)).size;
  const samples = chrome.loggedIn
    ? sampleJobs(snapshot.jobs)
        .map((job) => jobCard(job, `/jobs/${job.id}`))
        .join("")
    : `<div class="card locked-card">
        ${lockIcon()}
        <h3>Sign in to view jobs</h3>
        <p class="meta">3,494 verified tech jobs from company career sites across India & remote.</p>
        <div class="chips" style="margin:16px 0 20px">
          <span class="chip">Software & IT</span>
          <span class="chip">Chips & Electronics</span>
          <span class="chip">India & Remote</span>
        </div>
        <a class="btn primary" href="/accounts/login?next=/jobs">Sign in or sign up to view</a>
      </div>`;
  const main = `<section class="grid-2">
      <div>
        <h1>Every tech job in India. <span class="serif">Matched to you.</span></h1>
        <p class="lede">This preview is the public list already collected from company career sites. The same job is kept once, with the employer’s apply link. Personal matching comes later.</p>
        <div class="actions">
          <a class="btn primary" href="/jobs">Browse jobs</a>
          ${chrome.loggedIn ? `<a class="btn" href="/profile">My profile</a>` : `<a class="btn" href="/accounts">Sign up</a>`}
        </div>
        <div class="stats">
          <div><strong>${formatCount(snapshot.jobs.length)}</strong> jobs in this snapshot</div>
          <div><strong>${formatCount(companies)}</strong> companies</div>
          <div><strong>2</strong> role groups</div>
        </div>
      </div>
      <div class="deck">${samples}</div>
    </section>
    ${pairScene("serve", "rings", "What we serve", "Software, and chips.", "These are role groups, not degree rules. A job in both groups shows up in both lists.", [
      ["Software & IT", "CSE and IT roles from the public snapshot.", ["Software & IT"]],
      ["Chips & Electronics", "Hardware, silicon, and electronics roles.", ["Chips & Electronics"]],
    ])}
    ${pairScene("how", "sheets", "How the list is made", "Every career page.", "The same job is kept once, with the employer’s apply link. Personal matching comes later.", [
      ["Crawl", "Greenhouse, Lever, Ashby, SmartRecruiters, Workday, and company sites. This preview reads one saved public snapshot.", ["Career sites"]],
      ["No duplicates", "One listing keeps the employer apply link.", ["One listing"]],
    ])}
    ${pairScene("years", "panels", "Experience", "Years that overlap.", "A job matches when its stated years overlap the range you set. 7+ years is open at the top.", [
      ["A stated range", "Minimum and maximum are inclusive. A listing of 4–7 years matches a search from 5 to 6.", ["4–7 years"]],
      ["Not stated", "Jobs with no stated range stay in the list unless you untick that box.", ["Not stated"]],
    ])}
    <section class="peach">
      <h2>Software &amp; IT, and Chips &amp; Electronics.</h2>
      <p>These are role groups, not degree rules. A job in both groups shows up in both lists. Experience that a posting does not state stays visible as “Experience not stated”.</p>
      <a class="btn" href="/jobs">Browse the snapshot</a>
    </section>`;
  return shell({ title: "naukri247 — tech jobs in India", chrome, intro, current: "home", snapshot, meta, main });
}

function pairScene(
  id: string,
  art: "rings" | "sheets" | "panels",
  kicker: string,
  title: string,
  lede: string,
  cards: readonly (readonly [string, string, readonly string[]])[],
): string {
  const steps = cards
    .map(([label], index) => {
      const number = String(index + 1).padStart(2, "0");
      const pressed = index === 0 ? "true" : "false";
      return `<button type="button" data-phase="${index}" aria-pressed="${pressed}"><span>${number}</span> ${escapeHtml(label)}</button>`;
    })
    .join("");
  const articles = cards
    .map(([label, body, chips], index) => {
      const number = String(index + 1).padStart(2, "0");
      const chipHtml = chips.map((chip) => `<span class="chip">${escapeHtml(chip)}</span>`).join("");
      return `<article class="pair-card"><p class="kicker">${number} / ${String(cards.length).padStart(2, "0")}</p><h3>${escapeHtml(label)}</h3><p>${escapeHtml(body)}</p><div class="chips">${chipHtml}</div></article>`;
    })
    .join("");
  return `<section class="pair" id="${id}">
      <div class="pair-stage">
        <div class="scene-art scene-art-${art}" aria-hidden="true"><span style="--i:0"></span><span style="--i:1"></span><span style="--i:2"></span><span style="--i:3"></span><span style="--i:4"></span></div>
        <div class="pair-grid">
          <div class="pair-copy">
            <p class="kicker">${escapeHtml(kicker)}</p>
            <h2>${escapeHtml(title)}</h2>
            <p>${escapeHtml(lede)}</p>
            <div class="pair-steps">${steps}</div>
          </div>
          <div class="pair-cards">${articles}</div>
        </div>
        <div class="pair-progress" aria-hidden="true"><i></i></div>
      </div>
    </section>`;
}

function checked(on: boolean): string {
  return on ? " checked" : "";
}

function filters(query: JobQuery): string {
  return `<form class="filters" method="get" action="/jobs">
    <div>
      <label for="q">Keywords</label>
      <input id="q" name="q" type="search" maxlength="200" value="${escapeHtml(query.text)}" placeholder="Title, company, or city">
    </div>
    <fieldset>
      <legend>Field</legend>
      <div class="choices">
        <label><input type="radio" name="field" value="all"${checked(query.field === "all")}> All jobs</label>
        <label><input type="radio" name="field" value="software_it"${checked(query.field === "software_it")}> Software &amp; IT (CSE/IT)</label>
        <label><input type="radio" name="field" value="hardware_electronics"${checked(query.field === "hardware_electronics")}> Chips &amp; Electronics (ECE)</label>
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

function listState(query: JobQuery, result: QueryResult): string {
  if (query.yearsInvalid) {
    return `<div class="empty"><p>Enter whole years from 0 to 60.</p><div class="actions"><a class="btn" href="/jobs">Clear</a></div></div>`;
  }
  if (query.orderInvalid) {
    return `<div class="empty"><p>The minimum years is higher than the maximum. Lower the minimum, or clear one of the boxes.</p><div class="actions"><a class="btn" href="${escapeHtml(jobsHref(query, { min: null, max: null, minRaw: "", maxRaw: "", page: 1, orderInvalid: false }))}">Clear experience</a></div></div>`;
  }
  if (result.total === 0) {
    const clearExperience = jobsHref(query, { min: null, max: null, minRaw: "", maxRaw: "", includeUnknown: true, page: 1 });
    return `<div class="empty"><p>${EMPTY_FILTERS_MESSAGE}</p><div class="actions"><a class="btn primary" href="/jobs">Show all jobs</a><a class="btn" href="${escapeHtml(clearExperience)}">Clear experience</a></div></div>`;
  }
  if (result.jobs.length === 0) {
    const first = jobsHref(query, { page: 1 });
    const last = jobsHref(query, { page: result.pageCount });
    return `<div class="empty"><p>This page is past the end of the list.</p><div class="actions"><a class="btn primary" href="${escapeHtml(first)}">First page</a><a class="btn" href="${escapeHtml(last)}">Last page</a></div></div>`;
  }
  return "";
}

function showing(result: QueryResult): string {
  if (result.problem !== "none") return "";
  if (result.total === 0) return `<p class="meta">0 jobs</p>`;
  if (result.jobs.length === 0) {
    return `<p class="meta">0 jobs on this page. ${formatCount(result.total)} jobs match.</p>`;
  }
  const start = (result.page - 1) * PAGE_SIZE + 1;
  const end = start + result.jobs.length - 1;
  return `<p class="meta">Showing ${formatCount(start)}–${formatCount(end)} of ${formatCount(result.total)}</p>`;
}

function pager(query: JobQuery, result: QueryResult): string {
  if (result.problem !== "none" || result.jobs.length === 0 || result.pageCount < 2) return "";
  const prev = query.page > 1 ? `<a class="btn" href="${escapeHtml(jobsHref(query, { page: query.page - 1 }))}" rel="prev">Previous</a>` : "";
  const next = query.page < result.pageCount ? `<a class="btn" href="${escapeHtml(jobsHref(query, { page: query.page + 1 }))}" rel="next">Next</a>` : "";
  return `<nav class="pager" aria-label="Pages">${prev}<span class="meta">Page ${formatCount(result.page)} of ${formatCount(result.pageCount)}</span>${next}</nav>`;
}

export function renderJobs(
  snapshot: PreviewSnapshot,
  meta: SnapshotMeta,
  query: JobQuery,
  result: QueryResult,
  chrome: Chrome,
): string {
  const listHref = jobsHref(query);
  const cards = result.jobs
    .map((job) => jobCard(job, `/jobs/${job.id}?from=${encodeURIComponent(listHref)}`))
    .join("");
  const note = query.unrecognizedField ? `<p class="hint">That field isn't in this preview. Showing all jobs.</p>` : "";
  const filtersOn = query.text !== "" || query.field !== "all" || query.minRaw !== "" || query.maxRaw !== "" || !query.includeUnknown || query.unrecognizedField;
  const filtersOpen = filtersOn || query.yearsInvalid || query.orderInvalid ? " checked" : "";
  const filtersMark = filtersOn ? " · on" : "";
  const profilePrompt = chrome.loggedIn
    ? `<div class="note info" style="margin-bottom:16px;display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap">
        <div>
          <b style="color:var(--text)">Complete your profile for matching jobs</b>
          <div class="meta" style="font-size:13px;margin-top:2px">Upload your resume or fill your details to get match % scores and personalized recommendations.</div>
        </div>
        <a class="btn sm primary" href="/profile/build" style="white-space:nowrap">Complete profile</a>
      </div>`
    : "";
  const main = `<h1 class="page-title">Browse jobs</h1>
    <p class="lede">Public metadata only. No accounts, no match score, and no salary or work-mode claims.</p>
    <div class="browse">
      <input class="filters-toggle" id="filters-toggle" type="checkbox"${filtersOpen}>
      <label class="filters-toggle-label" for="filters-toggle"><span class="when-closed">Filters${filtersMark}</span><span class="when-open">Hide filters</span></label>
      <aside class="filters-rail" aria-label="Filters">${filters(query)}</aside>
      <div class="results">
        ${profilePrompt}
        ${note}
        ${showing(result)}
        ${listState(query, result)}
        <div class="cards">${cards}</div>
        ${pager(query, result)}
      </div>
    </div>`;
  return shell({ title: "Browse jobs — naukri247", chrome, intro: false, current: "jobs", snapshot, meta, main });
}

export function renderJob(
  snapshot: PreviewSnapshot,
  meta: SnapshotMeta,
  job: PreviewJob,
  back: string,
  chrome: Chrome,
): string {
  const apply = employerApplyUrl(job.applyUrl);
  const applyBlock = apply === null
    ? `<p>This preview doesn't have a verified employer link for this job.</p>`
    : `<a class="btn primary" href="${escapeHtml(apply)}" target="_blank" rel="noopener noreferrer">Apply on the company site (opens in a new tab)</a>`;
  const main = `<p><a href="${escapeHtml(back)}">Back to results</a></p>
    <article class="detail">
      <p class="meta">${escapeHtml(job.company)}</p>
      <h1>${escapeHtml(job.title)}</h1>
      <dl>
        <div><dt>Location</dt><dd>${escapeHtml(locationLabel(job))}</dd></div>
        <div><dt>Experience</dt><dd>${escapeHtml(experienceLabel(job))}</dd></div>
        <div><dt>Field</dt><dd>${escapeHtml(domainList(job))}</dd></div>
        <div><dt>Posted</dt><dd>${escapeHtml(postedLabel(job.postedAt))}</dd></div>
      </dl>
      ${applyBlock}
    </article>`;
  return shell({
    title: `${job.title} — ${job.company} — naukri247`,
    chrome,
    intro: false,
    current: "jobs",
    snapshot,
    meta,
    main,
  });
}

export function renderSignIn(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    identifier?: string;
    error?: string;
    message?: string;
    next?: string;
  } = {}
): string {
  const identVal = options.identifier ? escapeHtml(options.identifier) : "";
  const nextVal = options.next ? escapeHtml(options.next) : "/jobs";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";
  const msgBox = options.message ? `<div class="note info">${escapeHtml(options.message)}</div>` : "";

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
        <p class="kicker">Sign In</p>
        <h1 class="page-title">Sign in to your account</h1>
        <p class="lede">Enter your email or username and password.</p>
        ${msgBox}
        ${errBox}
        <button class="btn block btn-google disabled" disabled type="button" aria-disabled="true" title="Google sign-in is coming soon (OAuth setup in progress)">
          <svg class="google-icon" width="18" height="18" viewBox="0 0 18 18"><path fill="#4285F4" d="M17.64 9.2c0-.637-.057-1.251-.164-1.84H9v3.481h4.844c-.209 1.125-.843 2.078-1.796 2.717v2.258h2.908c1.702-1.567 2.684-3.874 2.684-6.616z"/><path fill="#34A853" d="M9 18c2.43 0 4.467-.806 5.956-2.184l-2.908-2.258c-.806.54-1.837.86-3.048.86-2.344 0-4.328-1.584-5.036-3.711H.957v2.332A8.997 8.997 0 009 18z"/><path fill="#FBBC05" d="M3.964 10.707c-.18-.54-.282-1.117-.282-1.707s.102-1.167.282-1.707V4.961H.957A8.996 8.996 0 000 9c0 1.452.348 2.827.957 4.039l3.007-2.332z"/><path fill="#EA4335" d="M9 3.58c1.321 0 2.508.454 3.44 1.345l2.582-2.58C13.463.891 11.426 0 9 0A8.997 8.997 0 00.957 4.961L3.964 7.293C4.672 5.166 6.656 3.58 9 3.58z"/></svg>
          <span>Continue with Google</span>
          <span class="chip-soon">Coming soon</span>
        </button>
        <div class="auth-divider"><span>OR</span></div>
        <form method="post" action="/accounts/login" class="stack">
          <input type="hidden" name="next" value="${nextVal}">
          <div class="field">
            <label for="identifier">Email or username</label>
            <input type="text" id="identifier" name="identifier" value="${identVal}" required autocomplete="username" autofocus>
          </div>
          <div class="field">
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:6px">
              <label for="password" style="margin:0">Password</label>
              <a href="/accounts/forgot-password?next=${encodeURIComponent(nextVal)}" style="font-size:12.5px;color:var(--accent);text-decoration:none">Forgot password?</a>
            </div>
            <div class="pwd-wrap">
              <input type="password" id="password" name="password" required autocomplete="current-password">
              ${passwordToggle()}
            </div>
          </div>
          <button class="btn primary block" type="submit">Sign in</button>
        </form>
        <div class="divider" style="margin:22px 0 16px;border-top:1px solid var(--line)"></div>
        <p class="auth-hint">
          Don't have an account? <a href="/accounts/signup?next=${encodeURIComponent(nextVal)}">Sign up</a>
        </p>
      </article>
    </div>`;

  return shell({ title: "Sign in — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderSignUp(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    fullName?: string;
    username?: string;
    email?: string;
    error?: string;
    message?: string;
    next?: string;
  } = {}
): string {
  const emailVal = options.email ? escapeHtml(options.email) : "";
  const nameVal = options.fullName ? escapeHtml(options.fullName) : "";
  const usernameVal = options.username ? escapeHtml(options.username) : "";
  const nextVal = options.next ? escapeHtml(options.next) : "/jobs";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";
  const msgBox = options.message ? `<div class="note info">${escapeHtml(options.message)}</div>` : "";

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
        <p class="kicker">Sign Up</p>
        <h1 class="page-title">Create your account</h1>
        <p class="lede">Sign up to build your profile and unlock verified tech jobs across India.</p>
        ${msgBox}
        ${errBox}
        <button class="btn block btn-google disabled" disabled type="button" aria-disabled="true" title="Google sign-in is coming soon (OAuth setup in progress)">
          <svg class="google-icon" width="18" height="18" viewBox="0 0 18 18"><path fill="#4285F4" d="M17.64 9.2c0-.637-.057-1.251-.164-1.84H9v3.481h4.844c-.209 1.125-.843 2.078-1.796 2.717v2.258h2.908c1.702-1.567 2.684-3.874 2.684-6.616z"/><path fill="#34A853" d="M9 18c2.43 0 4.467-.806 5.956-2.184l-2.908-2.258c-.806.54-1.837.86-3.048.86-2.344 0-4.328-1.584-5.036-3.711H.957v2.332A8.997 8.997 0 009 18z"/><path fill="#FBBC05" d="M3.964 10.707c-.18-.54-.282-1.117-.282-1.707s.102-1.167.282-1.707V4.961H.957A8.996 8.996 0 000 9c0 1.452.348 2.827.957 4.039l3.007-2.332z"/><path fill="#EA4335" d="M9 3.58c1.321 0 2.508.454 3.44 1.345l2.582-2.58C13.463.891 11.426 0 9 0A8.997 8.997 0 00.957 4.961L3.964 7.293C4.672 5.166 6.656 3.58 9 3.58z"/></svg>
          <span>Continue with Google</span>
          <span class="chip-soon">Coming soon</span>
        </button>
        <div class="auth-divider"><span>OR</span></div>
        <form method="post" action="/accounts/signup" class="stack" oninput="if(password_confirm.value &amp;&amp; password.value !== password_confirm.value){password_confirm.setCustomValidity('Passwords do not match')}else{password_confirm.setCustomValidity('')}">
          <input type="hidden" name="next" value="${nextVal}">
          
          <div class="field-row">
            <div class="field">
              <label for="full_name">Full name</label>
              <input type="text" id="full_name" name="full_name" value="${nameVal}" required autocomplete="name" placeholder="e.g. Yash Vaibhav" autofocus>
            </div>
            <div class="field">
              <label for="username">Username</label>
              <input type="text" id="username" name="username" value="${usernameVal}" required pattern="^[a-zA-Z0-9._-]{3,30}$" autocomplete="username" placeholder="e.g. yash.dev">
              <div class="field-hint">3–30 lowercase chars, ., _, -. Permanent.</div>
            </div>
          </div>

          <div class="field">
            <label for="email">Email</label>
            <input type="email" id="email" name="email" value="${emailVal}" required autocomplete="email" placeholder="name@example.com">
          </div>

          <div class="field-row">
            <div class="field">
              <label for="password">Password</label>
              <div class="pwd-wrap">
                <input type="password" id="password" name="password" required minlength="8" autocomplete="new-password" placeholder="At least 8 chars">
                ${passwordToggle()}
              </div>
            </div>
            <div class="field">
              <label for="password_confirm">Confirm password</label>
              <div class="pwd-wrap">
                <input type="password" id="password_confirm" name="password_confirm" required minlength="8" autocomplete="new-password" placeholder="Re-enter password">
                ${passwordToggle()}
              </div>
            </div>
          </div>

          <label class="check" style="margin:8px 0 16px;font-size:13.5px;align-items:flex-start;gap:10px">
            <input type="checkbox" name="agree_privacy" required style="margin-top:3px">
            <span>I agree to the <a href="/privacy" target="_blank" rel="noopener">Privacy Policy</a></span>
          </label>
          <button class="btn primary block" type="submit">Create account &amp; verify email</button>
        </form>
        <div class="divider" style="margin:22px 0 16px;border-top:1px solid var(--line)"></div>
        <p class="auth-hint">
          Already have an account? <a href="/accounts/login?next=${encodeURIComponent(nextVal)}">Sign in</a>
        </p>
      </article>
    </div>`;

  return shell({ title: "Sign up — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderEmailVerification(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    email: string;
    error?: string;
    message?: string;
    cooldown?: number;
    next?: string;
    hasResend?: boolean;
  }
): string {
  const emailVal = escapeHtml(options.email);
  const nextVal = options.next ? escapeHtml(options.next) : "/jobs";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";
  const msgBox = options.message ? `<div class="note info">${escapeHtml(options.message)}</div>` : "";
  const noticeBox = options.hasResend
    ? `<div class="note ok" style="margin-bottom:16px;font-size:13px">We sent a 6-digit code to <b>${emailVal}</b>. Check your inbox and spam folder.</div>`
    : `<div class="note warn" style="margin-bottom:16px;font-size:13px;line-height:1.45">
        <b>Preview Mode:</b> A live Resend API key is not yet connected to this Cloudflare Worker. Enter any 6-digit code (e.g. <span class="mono">123456</span>) to verify and continue.
       </div>`;

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
        <p class="kicker">Email Verification</p>
        <h1 class="page-title">Verify your email</h1>
        <p class="lede">Enter the 6-digit verification code sent to <b>${emailVal}</b> for successful sign up.</p>
        ${noticeBox}
        ${msgBox}
        ${errBox}
        <form method="post" action="/accounts/verify" class="stack">
          <input type="hidden" name="email" value="${emailVal}">
          <input type="hidden" name="next" value="${nextVal}">
          <div class="field">
            <label for="code">6-digit verification code</label>
            <div class="otp">
              <input type="text" id="code" name="code" maxlength="6" pattern="[0-9]{6}" inputmode="numeric" autocomplete="one-time-code" required autofocus placeholder="000000">
            </div>
            <p class="auth-hint">
              Resend in <span id="cooldown" class="mono">${options.cooldown || 60}s</span> (limits apply) · <a href="/accounts/signup?next=${encodeURIComponent(nextVal)}">Wrong email?</a>
            </p>
          </div>
          <button class="btn primary block" type="submit">Verify email &amp; complete signup</button>
        </form>
      </article>
    </div>`;

  return shell({ title: "Verify email — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderForgotPassword(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    email?: string;
    error?: string;
    message?: string;
    next?: string;
  } = {}
): string {
  const emailVal = options.email ? escapeHtml(options.email) : "";
  const nextVal = options.next ? escapeHtml(options.next) : "/jobs";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";
  const msgBox = options.message ? `<div class="note info">${escapeHtml(options.message)}</div>` : "";

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
        <p class="kicker">Password Reset</p>
        <h1 class="page-title">Reset your password</h1>
        <p class="lede">Enter your verified email. We'll send a 6-digit code to reset your password.</p>
        <div class="note info" style="font-size:13px;line-height:1.45;margin-bottom:18px">
          <b>Rate limits:</b> Up to 5 requests per hour. Daily and weekly limits enforced to protect your account. TOTP two-step verification can also be used if enabled.
        </div>
        ${msgBox}
        ${errBox}
        <form method="post" action="/accounts/forgot-password" class="stack">
          <input type="hidden" name="next" value="${nextVal}">
          <div class="field">
            <label for="email">Verified email</label>
            <input type="email" id="email" name="email" value="${emailVal}" required autocomplete="email" placeholder="name@example.com" autofocus>
          </div>
          <button class="btn primary block" type="submit">Send password reset code</button>
        </form>
        <div class="divider" style="margin:22px 0 16px;border-top:1px solid var(--line)"></div>
        <p class="auth-hint">
          <a href="/accounts/login?next=${encodeURIComponent(nextVal)}">Back to sign in</a>
        </p>
      </article>
    </div>`;

  return shell({ title: "Reset password — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderJobsGate(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  target: string = "/jobs"
): string {
  const targetVal = escapeHtml(target);
  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box" style="text-align:center">
        ${lockIcon()}
        <h1 class="page-title" style="margin:0 0 10px">Sign Up / Log In to view jobs</h1>
        <p class="lede" style="margin:0 auto 24px;max-width:38ch">
          Open tech jobs from company career sites across India &amp; remote are available to members. Sign in or create a free account to view and search jobs.
        </p>
        <div style="display:flex;flex-direction:column;gap:10px">
          <a class="btn primary block" href="/accounts/login?next=${encodeURIComponent(targetVal)}">Log in</a>
          <a class="btn block" href="/accounts/signup?next=${encodeURIComponent(targetVal)}">Sign up</a>
        </div>
        <div class="divider" style="margin:22px 0 16px;border-top:1px solid var(--line)"></div>
        <p class="auth-hint">
          <a href="/">Back to home</a> · <a href="/privacy" target="_blank" rel="noopener">Privacy Policy</a>
        </p>
      </article>
    </div>`;

  return shell({ title: "Sign Up / Log In to view jobs — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderPrivacy(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome
): string {
  const main = `
    <div style="max-width:760px;margin:0 auto;padding:24px 0 64px">
      <p class="kicker">Legal &amp; Privacy</p>
      <h1 class="page-title" style="font-size:clamp(32px, 4vw, 44px);margin-bottom:16px">Privacy Policy</h1>
      <p class="lede" style="margin-bottom:32px">naukri247 is committed to honest, privacy-first job discovery. Here is exactly how your data is handled.</p>

      <section class="panel stack" style="gap:24px;padding:32px">
        <div>
          <h3>1. Public Job Data Collection</h3>
          <p class="meta" style="color:var(--text);font-family:inherit;font-size:15px;line-height:1.6">
            We crawl publicly accessible company career sites and applicant tracking systems (Greenhouse, Lever, Ashby, SmartRecruiters, Workday, etc.) politely and transparently, respecting robots.txt and rate limits. No private or behind-login job portals are scraped.
          </p>
        </div>

        <div>
          <h3>2. Your Account &amp; Profile Data</h3>
          <p class="meta" style="color:var(--text);font-family:inherit;font-size:15px;line-height:1.6">
            When you sign up, we collect only your verified email, chosen username, and password (securely hashed with Argon2id). Any profile information you provide (education, experience, projects, skills, preferences) is used strictly to match you with relevant tech job postings.
          </p>
        </div>

        <div>
          <h3>3. Where Personal Data Lives</h3>
          <p class="meta" style="color:var(--text);font-family:inherit;font-size:15px;line-height:1.6">
            All personal profile and account data is stored securely in our primary PostgreSQL database with TLS encryption at rest and in transit. Personal data never leaves our primary systems and is never stored on auxiliary crawling or worker servers.
          </p>
        </div>

        <div>
          <h3>4. No Third-Party Tracking or Data Selling</h3>
          <p class="meta" style="color:var(--text);font-family:inherit;font-size:15px;line-height:1.6">
            We do not sell, rent, or trade your personal data. We do not use third-party advertising cookies or cross-site tracking scripts.
          </p>
        </div>

        <div>
          <h3>5. Account Deletion &amp; Data Rights</h3>
          <p class="meta" style="color:var(--text);font-family:inherit;font-size:15px;line-height:1.6">
            You can delete your account at any time from your Account &amp; Security page. Deletion is instantaneous and permanent: it immediately cascades to delete your profile, preferences, credentials, and active sessions.
          </p>
        </div>
      </section>

      <div style="margin-top:24px;text-align:center">
        <a class="btn primary" href="/accounts/signup">Sign up</a>
        <a class="btn" href="/accounts/login" style="margin-left:10px">Sign in</a>
      </div>
    </div>`;

  return shell({ title: "Privacy Policy — naukri247", chrome, intro: false, current: "other", snapshot, meta, main });
}

export function renderAccounts(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    view?: "email" | "code" | "pwd" | "forgot" | "signup" | "verify";
    email?: string;
    error?: string;
    message?: string;
    cooldown?: number;
    next?: string;
  } = {}
): string {
  if (options.view === "signup") {
    return renderSignUp(snapshot, meta, chrome, options);
  }
  if (options.view === "verify" || options.view === "code") {
    return renderEmailVerification(snapshot, meta, chrome, {
      email: options.email || "user@example.com",
      error: options.error,
      message: options.message,
      cooldown: options.cooldown,
      next: options.next,
    });
  }
  if (options.view === "forgot") {
    return renderForgotPassword(snapshot, meta, chrome, options);
  }
  return renderSignIn(snapshot, meta, chrome, {
    identifier: options.email,
    error: options.error,
    message: options.message,
    next: options.next,
  });
}

export function renderUsernameChoice(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: { suggestion?: string; error?: string } = {}
): string {
  const suggestion = options.suggestion ? escapeHtml(options.suggestion) : "yash.vaibhav";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
        <p class="kicker">Step 1 of 2</p>
        <h1 class="page-title">Choose your username</h1>
        <p class="lede">Choose a handle for your public link (naukri247.tech/u/username). It cannot be changed later.</p>
        ${errBox}
        <form method="post" action="/accounts/username" class="stack">
          <div class="field">
            <label for="username">Username</label>
            <input type="text" id="username" name="username" value="${suggestion}" required pattern="[a-z0-9._-]{3,30}" autocomplete="off" autofocus>
            <p class="auth-hint" style="text-align:left;font-size:12px;margin-top:6px">3–30 characters, lowercase letters, numbers, '.', '_', and '-'.</p>
          </div>
          <button class="btn primary block" type="submit">Confirm username</button>
        </form>
      </article>
    </div>`;

  return shell({ title: "Choose your username — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderTwoStepSetup(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: { secretKey: string; otpauthUri: string; recoveryCodes?: string[]; error?: string; next?: string }
): string {
  const nextVal = options.next ? escapeHtml(options.next) : "/jobs";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";
  let recoveryCodesSection = "";

  if (options.recoveryCodes && options.recoveryCodes.length > 0) {
    const codeSpans = options.recoveryCodes.map(c => `<span>${escapeHtml(c)}</span>`).join("");
    recoveryCodesSection = `
      <div class="note ok" style="margin-top:20px">
        <b>Two-step verification is active!</b>
        <p>Save these 10 one-time recovery codes in a safe place. Each code works once if you lose access to your authenticator app.</p>
        <div class="codes" style="margin:12px 0">${codeSpans}</div>
        <a class="btn primary block" href="${nextVal}">Done</a>
      </div>`;
  }

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
      <p class="kicker">Security · Optional</p>
      <h1 class="page-title">Set up two-step verification</h1>
      <p class="lede">Protect your account with an authenticator app (Google Authenticator, Authy, 1Password).</p>
      ${errBox}
      <div style="display:flex;gap:16px;align-items:center;margin:18px 0">
        <div class="qr" aria-label="Authenticator setup key">
          <i></i><i></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i></i><i></i>
          <i></i><i class="w"></i><i></i><i class="w"></i><i class="w"></i><i></i><i class="w"></i><i class="w"></i><i></i><i class="w"></i><i></i>
          <i></i><i></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i></i><i></i>
          <i class="w"></i><i class="w"></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i class="w"></i><i></i>
          <i></i><i class="w"></i><i></i><i></i><i></i><i class="w"></i><i></i><i></i><i class="w"></i><i></i><i class="w"></i>
          <i class="w"></i><i></i><i class="w"></i><i class="w"></i><i></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i></i>
          <i></i><i class="w"></i><i></i><i></i><i class="w"></i><i class="w"></i><i></i><i></i><i class="w"></i><i></i><i></i>
          <i class="w"></i><i class="w"></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i></i>
          <i></i><i></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i></i><i></i>
          <i></i><i class="w"></i><i></i><i class="w"></i><i class="w"></i><i></i><i class="w"></i><i></i><i class="w"></i><i></i><i></i>
          <i></i><i></i><i></i><i class="w"></i><i></i><i></i><i class="w"></i><i></i><i></i><i class="w"></i><i></i>
        </div>
        <div>
          <div class="meta">Or enter this key manually:</div>
          <div class="mono" style="font-weight:600;font-size:15px;margin-top:4px;color:var(--accent)">${escapeHtml(options.secretKey)}</div>
        </div>
      </div>
      <form method="post" action="/accounts/2fa/confirm" class="stack">
        <input type="hidden" name="secretKey" value="${escapeHtml(options.secretKey)}">
        <input type="hidden" name="next" value="${nextVal}">
        <div class="field">
          <label for="code">Enter the 6-digit code shown in your app</label>
          <div class="otp">
            <input type="text" id="code" name="code" maxlength="6" pattern="[0-9]{6}" inputmode="numeric" required placeholder="000000">
          </div>
        </div>
        <button class="btn primary block" type="submit">Verify and enable</button>
      </form>
      <div style="margin-top:16px;text-align:center">
        <a class="btn block" href="${nextVal}">Skip for now</a>
        <p class="auth-hint" style="margin-top:8px">You can always set up two-step verification later in Account &amp; Security.</p>
      </div>
      ${recoveryCodesSection}
    </article>
  </div>`;

  return shell({ title: "Two-step verification — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderProfileBuildStart(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: { error?: string; next?: string } = {}
): string {
  const nextVal = options.next ? escapeHtml(options.next) : "/jobs";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
      <p class="kicker">Profile · Getting Started</p>
      <h1 class="page-title">Complete your profile to get matching jobs</h1>
      <p class="lede">A complete profile unlocks personalized match % scores, tailored recommendations, and custom search across 3,494+ tech jobs.</p>
      ${errBox}
      <form method="post" action="/profile/upload" enctype="multipart/form-data" class="stack" style="margin-top:20px">
        <div class="drop">
          <p class="kicker" style="margin-bottom:6px">AUTOFILL FROM RESUME</p>
          <p style="font-weight:600">Drop your resume here, or browse</p>
          <p class="meta" style="font-size:13px">PDF or Word (.docx) · Up to 2 MB · Autofills draft for review</p>
          <input type="file" name="resume" id="resume-file" accept=".pdf,.docx,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document" style="display:none" onchange="this.form.submit()">
          <button class="btn sm" type="button" onclick="document.getElementById('resume-file').click()" style="margin-top:12px">Choose file</button>
        </div>
      </form>
      <div class="auth-divider"><span>OR</span></div>
      <div class="stack">
        <a class="btn primary block" href="/profile/edit" style="text-align:center">Fill profile by hand (Start from scratch)</a>
        <a class="btn block" href="${nextVal}" style="text-align:center">Skip to jobs for now</a>
      </div>
      <p class="auth-hint" style="margin-top:16px">You can always complete or edit your profile later from the navigation bar.</p>
    </article>
  </div>`;

  return shell({ title: "Build profile — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderResumeReview(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    filename: string;
    fileSize: number;
    statuses: Record<string, string>;
    skills: string[];
    message: string;
    error?: string;
  }
): string {
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";
  const secEntries = Object.entries(options.statuses).map(([name, status]) => {
    let chipClass = "chip";
    if (status === "Found") chipClass += " ok";
    else if (status === "Check this") chipClass += " warn";
    else chipClass += " err";
    return `<div class="sec"><b>${escapeHtml(name)}</b><span class="${chipClass}">${escapeHtml(status)}</span></div>`;
  }).join("");

  const skillChips = options.skills.map(s => `<span class="chip on">${escapeHtml(s)}</span>`).join("");

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
      <p class="kicker">Profile · 2 of 4</p>
      <h1 class="page-title">Resume parse review</h1>
      <div class="drop" style="margin-bottom:14px;padding:12px">
        <div class="meta" style="font-size:12px">UPLOADED</div>
        <b>${escapeHtml(options.filename)}</b>
        <div class="meta" style="font-size:13px">${Math.round(options.fileSize / 1024)} KB</div>
      </div>
      <div class="note info">${escapeHtml(options.message)}</div>
      ${errBox}
      <div class="stack" style="margin-bottom:18px">
        ${secEntries}
      </div>
      <div style="margin-bottom:18px">
        <div class="meta" style="margin-bottom:8px">Skills we recognized (${options.skills.length})</div>
        <div class="chips">${skillChips}</div>
      </div>
      <a class="btn primary block" href="/profile/edit" style="text-align:center">Looks good — save and edit</a>
    </article>
  </div>`;

  return shell({ title: "Resume review — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderProfileEditor(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    profile: any;
    taxonomy: any[];
    saved?: boolean;
    error?: string;
  }
): string {
  const p = options.profile || {};
  const msgBox = options.saved ? `<div class="note ok">Profile saved successfully.</div>` : "";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";

  // Target roles chips from taxonomy sub-domains
  let subDomainChips = "";
  if (options.taxonomy && options.taxonomy.length > 0) {
    for (const domain of options.taxonomy) {
      subDomainChips += `<div class="meta" style="font-weight:600;margin-top:10px">${escapeHtml(domain.name)}</div><div class="chips">`;
      for (const sub of domain.subdomains || []) {
        const isSelected = p.preferences?.targetRoles?.includes(sub.id);
        subDomainChips += `<label class="chip${isSelected ? " on" : ""}" style="cursor:pointer">
          <input type="checkbox" name="targetRoles" value="${escapeHtml(sub.id)}"${isSelected ? " checked" : ""}>
          ${escapeHtml(sub.name)}
        </label>`;
      }
      subDomainChips += `</div>`;
    }
  }

  const main = `
    <article class="panel" style="max-width:800px;margin:0 auto">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
        <div>
          <p class="kicker">Profile</p>
          <h1 class="page-title" style="margin:0">Profile editor</h1>
        </div>
        <span class="chip${p.complete ? " ok" : " warn"}">${p.complete ? "Complete ✓" : "Incomplete"}</span>
      </div>
      ${msgBox}
      ${errBox}

      <div class="profile-tabs">
        <a class="profile-tab active" href="#basics">Basics</a>
        <a class="profile-tab" href="#education">Education</a>
        <a class="profile-tab" href="#experience">Experience</a>
        <a class="profile-tab" href="#projects">Projects</a>
        <a class="profile-tab" href="#skills">Skills</a>
        <a class="profile-tab" href="#preferences">Work Preferences</a>
      </div>

      <form method="post" action="/profile/save" class="stack">
        <!-- Basics -->
        <fieldset id="basics">
          <legend><b>Basics</b></legend>
          <div class="field">
            <label for="fullName">Full Name *</label>
            <input type="text" id="fullName" name="fullName" value="${escapeHtml(p.fullName || "")}" required>
          </div>
          <div class="field">
            <label for="headline">Headline</label>
            <input type="text" id="headline" name="headline" value="${escapeHtml(p.headline || "")}" placeholder="e.g. SDE II · Distributed Systems">
          </div>
          <div class="field">
            <label for="currentCity">Current City</label>
            <input type="text" id="currentCity" name="currentCity" value="${escapeHtml(p.currentCity || "")}" placeholder="Bengaluru, Delhi NCR, etc.">
          </div>
          <div class="field">
            <label for="summary">Summary</label>
            <textarea id="summary" name="summary" rows="3" style="width:100%;background:var(--surface-2);color:var(--text);border:1px solid var(--line);border-radius:8px;padding:8px">${escapeHtml(p.summary || "")}</textarea>
          </div>
        </fieldset>

        <!-- Experience & YOE (PR-2) -->
        <fieldset id="experience">
          <legend><b>Experience & Years of Experience (PR-2)</b></legend>
          <p class="meta">Years of experience is computed automatically from full-time jobs. Internships are tracked separately.</p>
          <div style="display:flex;gap:16px;align-items:center;margin-bottom:14px">
            <div class="field" style="margin:0">
              <label for="yoe">Years of Experience</label>
              <input type="number" step="0.1" id="yoe" name="yearsOfExperience" value="${p.yearsOfExperience || "0.0"}" style="width:120px">
            </div>
            <label class="check" style="margin-top:20px">
              <input type="checkbox" name="yoeOverride" value="true"${p.yoeOverride ? " checked" : ""}>
              <span>Override automatic calculation</span>
            </label>
          </div>
        </fieldset>

        <!-- Skills (PR-1) -->
        <fieldset id="skills">
          <legend><b>Skills (exhaustive)</b></legend>
          <p class="meta">Add skills grouped by category. A profile needs at least 5 skills to be complete.</p>
          <div class="field">
            <label for="skillsInput">Skills (comma-separated)</label>
            <input type="text" id="skillsInput" name="skillsRaw" value="${escapeHtml((p.skills || []).map((s: any) => s.skillName).join(", "))}">
          </div>
        </fieldset>

        <!-- Preferences (PR-1, Taxonomy sub-domains) -->
        <fieldset id="preferences">
          <legend><b>Work Preferences</b></legend>
          <div class="field">
            <label>Target Roles (Sub-domains from Taxonomy)</label>
            ${subDomainChips}
          </div>
          <div class="field" style="margin-top:14px">
            <label for="prefLocations">Preferred Locations (comma-separated)</label>
            <input type="text" id="prefLocations" name="preferredLocationsRaw" value="${escapeHtml((p.preferences?.preferredLocations || []).join(", "))}" placeholder="Bengaluru, Hyderabad, Remote">
          </div>
        </fieldset>

        <button class="btn primary block" type="submit" style="margin-top:20px">Save profile</button>
      </form>
    </article>`;

  return shell({ title: "Profile editor — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
}

export function renderAccountSecurity(
  snapshot: PreviewSnapshot | null,
  meta: SnapshotMeta | null,
  chrome: Chrome,
  options: {
    user: any;
    sessions: any[];
    message?: string;
    error?: string;
  }
): string {
  const u = options.user || {};
  const msgBox = options.message ? `<div class="note info">${escapeHtml(options.message)}</div>` : "";
  const errBox = options.error ? `<div class="note err">${escapeHtml(options.error)}</div>` : "";

  const sessionItems = (options.sessions || []).map((s: any) => `
    <div class="sec">
      <div>
        <b>${escapeHtml(s.userAgent || "Browser")}</b>
        <div class="meta" style="font-size:12px">${escapeHtml(s.ipAddress || "")} · ${s.current ? '<span style="color:var(--accent)">Current session</span>' : 'Active'}</div>
      </div>
      ${s.current ? '' : `<form method="post" action="/accounts/sessions/revoke"><input type="hidden" name="sessionId" value="${escapeHtml(s.id)}"><button class="btn tiny" type="submit">Revoke</button></form>`}
    </div>`).join("");

  const main = `
    <div class="auth-wrapper">
      <article class="panel auth-box">
      <p class="kicker">Account</p>
      <h1 class="page-title">Account & Security</h1>
      ${msgBox}
      ${errBox}

      <div class="stack" style="margin-bottom:20px">
        <div class="sec">
          <div><div class="meta">Email</div><b>${escapeHtml(u.email || "")}</b></div>
          <span class="chip ok">Verified ✓</span>
        </div>
        <div class="sec">
          <div><div class="meta">Username</div><b>${escapeHtml(u.username || "Not set")}</b></div>
          <span class="chip">Immutable</span>
        </div>
        <div class="sec">
          <div><div class="meta">Two-step verification (TOTP)</div><b>${u.has2fa ? "Enabled" : "Off"}</b></div>
          <a class="btn tiny" href="${u.has2fa ? '/accounts/2fa/disable' : '/accounts/2fa/setup'}">${u.has2fa ? 'Turn off' : 'Set up'}</a>
        </div>
      </div>

      <fieldset style="margin-bottom:20px">
        <legend><b>Password</b></legend>
        <p class="meta">${u.hasPassword ? "Change your existing password." : "Optional password: sign in without waiting for an email code."}</p>
        <form method="post" action="/accounts/password/set" class="stack">
          <div class="field">
            <label for="newPassword">New Password (10+ characters)</label>
            <input type="password" id="newPassword" name="password" minlength="10" required>
          </div>
          <button class="btn sm" type="submit">Set password</button>
        </form>
      </fieldset>

      <fieldset style="margin-bottom:20px">
        <legend><b>Active Sessions</b></legend>
        <div class="stack">${sessionItems}</div>
        <form method="post" action="/accounts/sessions/revoke-others" style="margin-top:12px">
          <button class="btn tiny" type="submit">Sign out of other sessions</button>
        </form>
      </fieldset>

      <div class="divider"></div>
      <div style="display:flex;justify-content:space-between;align-items:center">
        <form method="post" action="/accounts/logout">
          <button class="btn" type="submit">Sign out</button>
        </form>
        <form method="post" action="/accounts/delete" onsubmit="return confirm('Are you sure you want to delete your account? This action cannot be undone.')">
          <button class="btn" style="color:#ff7a6b;border-color:#ff7a6b44" type="submit">Delete account</button>
        </form>
      </div>
    </article>
  </div>`;

  return shell({ title: "Account & security — naukri247", chrome, intro: false, current: "accounts", snapshot, meta, main });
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
  return shell({ title: `${title} — naukri247`, chrome, intro: false, current: "other", snapshot, meta, main });
}

export const FAVICON_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="8" fill="#15110f"/><text x="16" y="21" text-anchor="middle" font-family="ui-monospace,monospace" font-size="11" fill="#ff9b57">247</text></svg>`;
