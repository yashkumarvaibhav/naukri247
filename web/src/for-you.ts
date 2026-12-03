import { experienceInterval, FRESHER_LABELS, jobTypeLabel } from "./labels.ts";
import { WAIT_DELAY_MS } from "./waiting.ts";
import type { FresherReason, JobType } from "./types.ts";

const PATH = "/api/matching/jobs";
const BANDS = ["Strong match", "Good match", "Possible match", "Other matches"] as const;
type Band = (typeof BANDS)[number];
const VIEW_LABELS = ["All jobs", "For you"] as const;

export function jobsViewSwitch(forYou = false): string {
  return `<div class="jobs-view-switch" role="group" aria-label="Job results view" hidden>
    ${VIEW_LABELS.map((label, index) => `<button type="button" class="btn tiny" data-jobs-view="${index ? "ranked" : "all"}" aria-pressed="${Boolean(index) === forYou}">${label}</button>`).join("")}
  </div>`;
}

function select(label: string, name: string, options: [string, string][]): string {
  return `<label>${label}<select name="${name}">${options.map(([value, text]) => `<option value="${value}">${text}</option>`).join("")}</select></label>`;
}

export function forYouTemplate(filterIcon: string): string {
  return `<template id="for-you-template"><div class="browse matching-browse" id="job-results">
    <div class="jobs-intro">
      <p class="page-title">Browse jobs</p>
      ${jobsViewSwitch(true)}
      <p class="meta" data-match-count></p>
      <button class="btn tiny" type="button" data-results-toggle aria-controls="job-results" hidden>Show results</button>
    </div>
    <input class="filters-toggle" id="filters-toggle" type="checkbox">
    <label class="filters-toggle-label" for="filters-toggle">${filterIcon}<span class="when-closed">Filters</span><span class="when-open">Hide filters</span></label>
    <aside class="filters-rail" aria-label="Your search filters">
      <form class="filters matching-filters" method="post" action="${PATH}" autocomplete="off">
        ${select("Field", "field", [["", "All fields"], ["software_it", "Software &amp; IT"], ["hardware_electronics", "Electronics (ECE)"]])}
        ${select("Posted within", "postedWithinDays", [["", "Any time"], ["1", "1 day"], ["3", "3 days"], ["7", "7 days"], ["30", "30 days"]])}
        <label>Locations <input type="text" name="locations" placeholder="Use profile locations" maxlength="600" aria-describedby="match-locations-hint"></label>
        <p class="meta" id="match-locations-hint">Separate cities with commas.</p>
        ${select("Remote in India", "remoteIndia", [["", "Use profile"], ["true", "Include"], ["false", "Exclude"],])}
        <details class="matching-more-filters">
          <summary>More filters</summary>
          ${select("Job type", "jobTypes", [["", "Use profile"], ["any", "Any type"], ["full-time", "Full-time"], ["internship", "Internship"], ["contract", "Contract"], ["part-time", "Part-time"], ["apprenticeship", "Apprenticeship"]])}
          ${select("Work mode", "workModes", [["", "Use profile"], ["any", "Any mode"], ["remote", "Remote"], ["hybrid", "Hybrid"], ["onsite", "On-site"]])}
          <fieldset><legend>Experience in years</legend>
            <div class="matching-years"><label>Min<input name="experienceMin" type="number" min="0" max="60" placeholder="Profile"></label>
            <label>Max<input name="experienceMax" type="number" min="0" max="60" placeholder="Profile"></label></div>
          </fieldset>
          <label class="check"><input name="fresherFriendly" type="checkbox">Include fresher-friendly jobs</label>
          <label class="check"><input name="hideUnknownExperience" type="checkbox">Hide jobs without stated years</label>
          <label class="check"><input name="hideUnknownLocation" type="checkbox">Hide jobs without a location</label>
          ${select("Minimum match", "minimumMatchPercent", [["", "Any match"], ["40", "40%"], ["60", "60%"], ["80", "80%"]])}
        </details>
        <div class="matching-filter-actions"><button type="submit" class="btn primary tiny">Apply filters</button>
          <button type="reset" class="btn tiny">Reset</button></div>
      </form>
    </aside>
    <div class="results">
      <section class="matching-summary" aria-label="Your search">
        <p><strong>Your search</strong> <span class="meta">Starts with the roles, experience and work preferences in your profile.</span></p>
        <button type="button" class="btn tiny" data-match-edit>Edit search</button>
      </section>
      <div class="match-new" hidden><button type="button" class="btn tiny" data-match-refresh>New jobs — refresh</button></div>
      <div class="notice match-narrowed" hidden><p>We ranked the newest 20,000 eligible jobs. Narrow the search by posted date or location to see more relevant matches.</p>
        <button type="button" class="btn tiny" data-match-edit>Narrow search</button></div>
      <div class="jobs-list-status" data-match-pending hidden><p class="job-pending" role="status">Finding matches…</p>
        <div class="list-skeleton" aria-hidden="true"><i></i><i></i><i></i></div></div>
      <div data-match-cards></div>
      <div class="notice match-message" data-match-message hidden>
        <p role="status"></p><div class="actions"></div>
      </div>
      <div class="matching-page-actions">
        <button type="button" class="btn" data-match-more hidden>Show more</button>
        <button type="button" class="btn" data-match-next hidden>Load more jobs</button>
      </div>
    </div>
  </div></template>`;
}

interface Reasons {
  matchedSkills: string[];
  missingSkills: string[];
  experience: string;
  location: string;
}
interface RankedCard {
  slug: string;
  title: string;
  company: string;
  domains: string[];
  locations: string[];
  experienceMin: number | null;
  experienceMax: number | null;
  jobType: JobType;
  postedAt: string | null;
  workMode: string | null;
  pay?: Compensation | null;
  stipend?: Compensation | null;
  fresherFriendly: boolean;
  fresherReason?: FresherReason;
  matchPercent: number;
  band: Band | "Show more";
  reasons: Reasons | null;
}
interface Compensation {
  min: number | null;
  max: number | null;
  unit: "INR/year" | "INR/month";
  basis?: "ctc" | "fixed" | null;
}
interface RankedPage {
  jobs: RankedCard[];
  next: string | null;
  snapshotCount: number;
  narrowed: boolean;
  hasShowMore: boolean;
  newJobsAvailable: boolean;
}
type Filters = Record<string, string | number | boolean | string[]>;
interface Workspace {
  jobHref: (id: string) => string;
  beforeSwitch: () => void;
  changed: (settled: boolean) => void;
  leave: (path: string) => void;
}

/** Mounted only inside the signed-in Jobs workspace. The ranked list lives for this tab view. */
function forYouClient(
  root: HTMLElement,
  workspace: Workspace,
  path: string,
  bands: readonly Band[],
  fresherLabels: Record<FresherReason, string>,
  years: typeof experienceInterval,
  typeLabel: typeof jobTypeLabel,
  waitDelay: number,
) {
  const template = root.querySelector<HTMLTemplateElement>("#for-you-template");
  if (!template) return null;
  const jobs = new Map<string, RankedCard>();
  const mountedBands = new Map<Band, HTMLElement>();
  let browse: HTMLElement | null = null;
  let allJobs: HTMLElement | null = null;
  let sessionId = "";
  let next: string | null = null;
  let filters: Filters = {};
  let flight: AbortController | null = null;
  let retryAt = 0;
  let retryTimer = 0;
  let checking: AbortController | null = null;
  let stopped = false;
  let showMore = false;
  const channel = typeof BroadcastChannel === "undefined" ? null : new BroadcastChannel("naukri247-profile");
  const dates = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Kolkata", dateStyle: "short" });

  function element<K extends keyof HTMLElementTagNameMap>(tag: K, css = "", text = ""): HTMLElementTagNameMap[K] {
    const node = document.createElement(tag);
    if (css) node.className = css;
    if (text) node.textContent = text;
    return node;
  }
  function append(parent: Node, ...children: Node[]): void {
    for (const child of children) parent.appendChild(child);
  }
  function control<T extends HTMLElement = HTMLElement>(selector: string): T {
    return browse!.querySelector<T>(selector)!;
  }
  function strings(value: unknown, cap: number): string[] {
    return Array.isArray(value) ? value.filter((item): item is string => typeof item === "string" && item.length > 0).slice(0, cap) : [];
  }
  function enable(inBrowse: HTMLElement | null): void {
    const controls = inBrowse?.querySelector<HTMLElement>(".jobs-view-switch");
    if (controls) controls.hidden = false;
  }
  function clear(): void {
    observer?.disconnect();
    next = null;
    jobs.clear();
    mountedBands.clear();
    control("[data-match-cards]").replaceChildren();
    control("[data-match-count]").textContent = "";
    for (const selector of [".match-new", ".match-narrowed", "[data-match-more]", "[data-match-next]"]) {
      control(selector).hidden = true;
    }
    message("");
  }
  function cancel(): void {
    flight?.abort();
    flight = null;
    checking?.abort();
    checking = null;
    if (browse) control("[data-match-pending]").hidden = true;
    window.clearTimeout(retryTimer);
  }
  function showAll(focus = false): void {
    if (!browse || !allJobs) return;
    cancel();
    clear();
    browse.replaceWith(allJobs);
    if (focus) allJobs.querySelector<HTMLButtonElement>('[data-jobs-view="all"]')?.focus();
    browse = null;
    allJobs = null;
    filters = {};
    showMore = false;
    workspace.changed(true);
  }
  function showRanked(): void {
    if (browse || stopped) return;
    allJobs = root.querySelector<HTMLElement>(":scope > .browse");
    if (!allJobs) return;
    workspace.beforeSwitch();
    browse = template!.content.firstElementChild!.cloneNode(true) as HTMLElement;
    control<HTMLInputElement>(".filters-toggle").checked = allJobs.querySelector<HTMLInputElement>(".filters-toggle")!.checked;
    enable(browse);
    allJobs.replaceWith(browse);
    control('[data-jobs-view="ranked"]').focus();
    workspace.changed(false);
    void readPage(false, true);
  }

  function badge(job: RankedCard): HTMLElement {
    const band = job.band === "Show more" ? bands[3]! : job.band;
    const chip = element("span", "chip match-score", job.matchPercent + "% · " + band);
    chip.dataset.band = String(bands.indexOf(band));
    return chip;
  }
  function compensation(value: Compensation | null | undefined): string {
    if (!value || (value.unit !== "INR/year" && value.unit !== "INR/month")) return "";
    const { min, max } = value;
    if (!(min === null || Number.isSafeInteger(min) && min > 0) || !(max === null || Number.isSafeInteger(max) && max > 0)) return "";
    if (min !== null && max !== null && min > max) return "";
    const rupees = (amount: number) => "₹" + amount.toLocaleString("en-IN");
    const lower = min === null ? "" : rupees(min);
    const upper = max === null ? "" : rupees(max);
    if (!lower && !upper) return "";
    const range = !lower ? "Up to " + upper : !upper ? "From " + lower : lower === upper ? lower : lower + "–" + upper;
    const basis = value.basis === "ctc" ? " CTC" : value.basis === "fixed" ? " fixed" : "";
    return range + (value.unit === "INR/year" ? " a year" : " a month") + basis;
  }
  function card(job: RankedCard): HTMLAnchorElement {
    const link = element("a", "card");
    // The panel navigator reads the original relative href, including its list return context.
    link.setAttribute("href", workspace.jobHref(job.slug));
    const locations = strings(job.locations, 20).join(", ") || "Location not stated";
    const experience = years(job.experienceMin, job.experienceMax, "year");
    link.dataset.location = locations;
    link.dataset.years = experience;
    const headline = element("div", "match-card-head");
    append(headline, element("h2", "", job.title), badge(job));
    const mode = job.workMode === "remote" ? "Remote" : job.workMode === "hybrid" ? "Hybrid" : job.workMode === "onsite" ? "On-site" : "";
    const posted = job.postedAt && Number.isFinite(Date.parse(job.postedAt)) ? "Posted " + dates.format(new Date(job.postedAt)) : "";
    const suggestion = job.reasons?.experience?.startsWith("Naukri24x7 suggested") ? job.reasons.experience : "";
    const metadata = [locations, mode, suggestion ? "" : experience, posted].filter(Boolean).join(" · ");
    append(link, element("p", "meta", job.company), headline, element("p", "meta", metadata));
    const pay = compensation(job.pay);
    const stipend = compensation(job.stipend);
    if (pay) append(link, element("p", "meta", pay));
    if (stipend) append(link, element("p", "meta", stipend + " stipend"));
    if (suggestion) append(link, element("p", "meta fact-note", suggestion));
    const matched = strings(job.reasons?.matchedSkills, 3);
    const missing = strings(job.reasons?.missingSkills, 2);
    if (matched.length) append(link, element("p", "meta match-skills", "Matches " + matched.join(", ")));
    if (missing.length) append(link, element("p", "meta", "Also asks for " + missing.join(", ")));
    if (!matched.length && !missing.length && !suggestion && job.reasons?.experience) {
      append(link, element("p", "meta", job.reasons.experience));
    }
    const chips = element("div", "chips");
    const type = job.jobType && job.jobType !== "not-stated" ? typeLabel(job.jobType) : "";
    const fresher = job.fresherFriendly && job.fresherReason && Object.hasOwn(fresherLabels, job.fresherReason)
      ? fresherLabels[job.fresherReason] : "";
    if (type && type !== fresher) append(chips, element("span", "chip type", type));
    if (fresher) {
      const chip = element("span", "chip fresher-badge" + (type === fresher ? " type" : ""), fresher);
      chip.title = job.fresherReason === "low_experience_minimum" ? "Minimum experience" : "Fresher-friendly";
      append(chips, chip);
    }
    for (const domain of strings(job.domains, 2)) {
      const name = domain === "software_it" ? "Software & IT" : domain === "hardware_electronics" ? "Chips & Electronics" : "";
      if (name) append(chips, element("span", "chip", name));
    }
    append(link, chips);
    return link;
  }
  function addCard(job: RankedCard): void {
    const band = job.band === "Show more" ? bands[3]! : job.band;
    if (jobs.has(job.slug)) return;
    let cards = mountedBands.get(band);
    if (!cards) {
      const section = element("section", "matching-band");
      const heading = element("h2", "matching-band-title", band);
      heading.id = "match-band-" + bands.indexOf(band);
      section.setAttribute("aria-labelledby", heading.id);
      cards = element("div", "cards");
      append(section, heading, cards);
      control("[data-match-cards]").appendChild(section);
      mountedBands.set(band, cards);
    }
    jobs.set(job.slug, job);
    append(cards, card(job));
  }
  function paintWhy(panel: HTMLElement): void {
    panel.querySelector("[data-why-this-job]")?.remove();
    const job = jobs.get(panel.dataset.jobId ?? "");
    const scroll = panel.querySelector(".job-panel-scroll");
    if (!browse || !job || !scroll || (!panel.hasAttribute("data-pending") && !scroll.querySelector(".detail"))) return;
    const section = element("section", "match-why");
    section.setAttribute("data-why-this-job", "");
    section.setAttribute("aria-labelledby", "why-this-job");
    const heading = element("h2", "", "Why this job");
    heading.id = "why-this-job";
    const top = element("div", "match-card-head");
    append(top, heading, badge(job));
    append(section, top);
    const list = element("ul");
    const matched = strings(job.reasons?.matchedSkills, 3);
    const missing = strings(job.reasons?.missingSkills, 2);
    if (matched.length) append(list, element("li", "", "Matched skills · " + matched.join(", ")));
    if (missing.length) append(list, element("li", "", "Also asks for · " + missing.join(", ")));
    if (job.reasons?.experience) append(list, element("li", "", job.reasons.experience));
    if (job.reasons?.location) append(list, element("li", "", job.reasons.location));
    if (list.childElementCount) append(section, list);
    else append(section, element("p", "meta", "The explanation is unavailable for this listing."));
    scroll.insertBefore(section, scroll.firstChild);
  }

  function message(text: string, action?: HTMLElement): void {
    const notice = control("[data-match-message]");
    notice.hidden = !text;
    notice.querySelector("p")!.textContent = text;
    notice.querySelector(".actions")!.replaceChildren(...(action ? [action] : []));
  }
  function action(label: string, click: () => void): HTMLButtonElement {
    const button = element("button", "btn tiny", label);
    button.type = "button";
    button.addEventListener("click", click);
    return button;
  }
  function editFilters(): void {
    const toggle = control<HTMLInputElement>(".filters-toggle");
    if (!toggle.checked) {
      toggle.checked = true;
      toggle.dispatchEvent(new Event("change", { bubbles: true }));
    }
    const field = control('select[name="postedWithinDays"]');
    field.focus();
    field.scrollIntoView({ block: "nearest" });
  }
  function needsProfile(): void {
    clear();
    browse!.setAttribute("data-profile-needed", "");
    const link = element("a", "btn tiny primary", "Finish profile");
    link.href = "/profile?edit=1";
    message("Finish your profile to see jobs matched to your skills and preferences.", link);
    workspace.changed(true);
  }
  function retry(append: boolean): HTMLButtonElement {
    const button = action("Try again", () => { void readPage(append); });
    const remaining = retryAt - Date.now();
    if (remaining > 0) {
      button.disabled = true;
      retryTimer = window.setTimeout(() => { button.disabled = false; }, remaining);
    }
    return button;
  }

  function currentRequest(signal: AbortSignal): boolean {
    return Boolean(browse && !stopped && !signal.aborted);
  }
  async function session(signal: AbortSignal): Promise<string | null> {
    const response = await fetch("/api/auth/me", { cache: "no-store", credentials: "same-origin", signal });
    if (!currentRequest(signal)) return null;
    if (response.status === 401 || response.status === 403) {
      workspace.leave(response.status === 401 ? "/signin?next=%2Fjobs" : "/signin?notice=account_unavailable&next=%2Fjobs");
      return null;
    }
    if (!response.ok) throw Error("session unavailable");
    const me = await response.json() as {
      authenticated?: boolean; onboarding?: boolean; profilePrompt?: boolean; sessionId?: string; csrf?: string;
    };
    if (!currentRequest(signal)) return null;
    if (sessionId && me.sessionId !== sessionId) {
      workspace.leave("/jobs");
      return null;
    }
    if (me.authenticated !== true || me.onboarding === true || me.profilePrompt !== false) {
      workspace.leave("/accounts/welcome?next=%2Fjobs");
      return null;
    }
    if (typeof me.sessionId !== "string" || typeof me.csrf !== "string") throw Error("session unavailable");
    sessionId = me.sessionId;
    return me.csrf;
  }
  function validPage(value: RankedPage): boolean {
    return Array.isArray(value.jobs) && value.jobs.length <= 20
      && (value.next === null || typeof value.next === "string" && value.next.length <= 100)
      && Number.isInteger(value.snapshotCount) && value.snapshotCount >= 0
      && value.jobs.every(job => job && typeof job.slug === "string" && /^[A-Za-z0-9_-]{1,64}$/.test(job.slug)
        && typeof job.title === "string" && typeof job.company === "string"
        && Number.isInteger(job.matchPercent) && job.matchPercent >= 0 && job.matchPercent <= 100
        && (job.band === "Show more" || bands.includes(job.band)));
  }

  async function readPage(append: boolean, first = false): Promise<void> {
    if (!browse || stopped || flight || (append && !next)) return;
    if (Date.now() < retryAt) {
      message("Too many searches at once. Try again in a moment.", retry(append));
      return;
    }
    const snapshotCursor = append ? next : null;
    const body = JSON.stringify({ filters: { ...filters, ...(showMore ? { showMore: true } : {}) }, ...(snapshotCursor ? { cursor: snapshotCursor } : {}) });
    const controller = new AbortController();
    const signal = controller.signal;
    flight = controller;
    const loadMore = control<HTMLButtonElement>("[data-match-next]");
    loadMore.disabled = true;
    observer?.disconnect();
    message("");
    const pending = control("[data-match-pending]");
    const timer = window.setTimeout(() => { pending.hidden = false; }, waitDelay);
    const stopWaiting = first ? window.naukri247Wait?.("FINDING MATCHES") : undefined;
    let restart = false;
    try {
      const csrf = await session(signal);
      if (!csrf || !currentRequest(signal)) return;
      const response = await fetch(path, {
        method: "POST", cache: "no-store", credentials: "same-origin", signal,
        headers: { "content-type": "application/json", "x-csrf-token": csrf }, body,
      });
      const data = await response.json().catch(() => ({})) as RankedPage & { code?: string };
      if (!currentRequest(signal)) return;
      if (response.status === 401 || response.status === 403) {
        workspace.leave("/signin?next=%2Fjobs");
      } else if (response.status === 409 && (data.code === "profile_prompt" || data.code === "username_required")) {
        workspace.leave("/accounts/welcome?next=%2Fjobs");
      } else if (response.status === 409 && data.code === "matching_profile_required") {
        needsProfile();
      } else if (response.status === 409 && snapshotCursor) {
        clear();
        workspace.changed(false);
        restart = true;
      } else if (response.status === 410 || data.code === "invalid_cursor") {
        next = null;
        loadMore.hidden = true;
        message("Refresh to see current matches.", action("Refresh results", () => { void readPage(false); }));
      } else if (response.status === 400 || response.status === 413) {
        message(data.code === "experience_order" ? "The minimum experience must be at or below the maximum." : "Check your search filters and try again.", action("Edit filters", editFilters));
        editFilters();
      } else if (response.status === 409) {
        message("Your search changed. Refresh to see a new list.", action("Refresh results", () => { void readPage(false); }));
      } else if (response.status === 429) {
        const seconds = Math.max(1, Number(response.headers.get("retry-after")) || 60);
        retryAt = Date.now() + seconds * 1000;
        message("Too many searches at once. Try again in a moment.", retry(append));
      } else if (!response.ok || !validPage(data)) {
        message("Matches are taking a break. Try again or browse All jobs.", retry(append));
      } else {
        if (!append) clear();
        browse!.removeAttribute("data-profile-needed");
        for (const job of data.jobs) addCard(job);
        next = data.next;
        if (data.newJobsAvailable) control(".match-new").hidden = false;
        control(".match-narrowed").hidden = !data.narrowed;
        control("[data-match-more]").hidden = showMore || !data.hasShowMore;
        control("[data-match-count]").textContent = data.snapshotCount.toLocaleString("en-IN") + (data.snapshotCount === 1 ? " match" : " matches");
        loadMore.hidden = !next;
        if (!jobs.size) message(data.hasShowMore ? "No matches at 40% or above." : "No jobs match these filters right now.");
        workspace.changed(true);
        if (next) observer?.observe(loadMore);
      }
    } catch {
      if (currentRequest(signal)) message("Matches are taking a break. Try again or browse All jobs.", retry(append));
    } finally {
      window.clearTimeout(timer);
      stopWaiting?.();
      if (flight === controller) {
        pending.hidden = true;
        loadMore.disabled = false;
        flight = null;
        if (restart) void readPage(false);
      }
    }
  }

  function applyFilters(form: HTMLFormElement): void {
    const formData = new FormData(form);
    const overrides: Filters = {};
    const value = (name: string) => String(formData.get(name) ?? "").trim();
    if (value("field")) overrides.field = value("field");
    if (value("remoteIndia")) overrides.remoteIndia = value("remoteIndia") === "true";
    for (const name of ["jobTypes", "workModes"]) {
      const selected = value(name);
      if (selected) overrides[name] = selected === "any" ? [] : [selected];
    }
    for (const name of ["postedWithinDays", "experienceMin", "experienceMax", "minimumMatchPercent"]) {
      if (value(name)) overrides[name] = Number(value(name));
    }
    for (const name of ["fresherFriendly", "hideUnknownExperience", "hideUnknownLocation"]) {
      if (formData.has(name)) overrides[name] = true;
    }
    const locations = value("locations").split(",").map(city => city.trim()).filter(Boolean);
    if (locations.length) overrides.locations = locations;
    filters = overrides;
    showMore = false;
    resetAndRead();
  }
  function resetAndRead(): void {
    if (!browse) return;
    cancel();
    clear();
    workspace.changed(false);
    void readPage(false);
  }
  const observer = typeof IntersectionObserver === "undefined" ? null : new IntersectionObserver(entries => {
    const button = entries[0]?.target as HTMLButtonElement | undefined;
    if (entries[0]?.isIntersecting && button?.isConnected && !button.hidden && !button.disabled) void readPage(true);
  });

  root.addEventListener("click", event => {
    if (!(event.target instanceof Element)) return;
    const view = event.target.closest<HTMLButtonElement>("[data-jobs-view]");
    if (view?.dataset.jobsView === "ranked") showRanked();
    if (view?.dataset.jobsView === "all") showAll(true);
    if (!browse?.contains(event.target)) return;
    if (event.target.closest("[data-match-edit]")) editFilters();
    if (event.target.closest("[data-match-refresh]")) void readPage(false);
    if (event.target.closest("[data-match-next]")) void readPage(true);
    if (event.target.closest("[data-match-more]")) {
      showMore = true;
      resetAndRead();
    }
  });
  root.addEventListener("submit", event => {
    if (!(event.target instanceof HTMLFormElement) || !event.target.matches(".matching-filters")) return;
    event.preventDefault();
    applyFilters(event.target);
  });
  root.addEventListener("reset", event => {
    const form = event.target;
    if (!(form instanceof HTMLFormElement) || !form.matches(".matching-filters")) return;
    queueMicrotask(() => { if (browse?.contains(form)) applyFilters(form); });
  });
  window.addEventListener("naukri247:profile-saved", resetAndRead);
  channel?.addEventListener("message", event => { if (event.data === "saved") resetAndRead(); });

  async function revalidate(): Promise<void> {
    if (!browse || stopped || !sessionId || flight || checking) return;
    const controller = new AbortController();
    checking = controller;
    try {
      await session(controller.signal);
    } catch {
      // Keep the open list during a transient outage. A new page still requires a live session.
    } finally {
      if (checking === controller) checking = null;
    }
  }
  window.addEventListener("focus", () => { void revalidate(); });
  document.addEventListener("visibilitychange", () => { if (!document.hidden) void revalidate(); });
  enable(root.querySelector(":scope > .browse"));
  return {
    enable, showAll, paintWhy,
    stop() {
      stopped = true;
      channel?.close();
      cancel();
      if (browse) clear();
      browse = null;
      allJobs = null;
      filters = {};
      sessionId = "";
    },
  };
}

export const FOR_YOU_CLIENT = `(${forYouClient.toString()})`;
export const FOR_YOU_CONFIG = [
  JSON.stringify(PATH), JSON.stringify(BANDS), JSON.stringify(FRESHER_LABELS),
  experienceInterval.toString(), jobTypeLabel.toString(), String(WAIT_DELAY_MS),
].join(",");
