import { appendPublication, type publicationAge, publicationParts, validPublication, validPostingTime, type Publication } from "./publication.ts";
import { experienceInterval, FRESHER_LABELS, jobTypeLabel, LOCATION_NOT_STATED } from "./labels.ts";
import { SEARCH_CONTROLS, SEARCH_PREFERENCES_CONFIG, type SearchPreferencesClient } from "./search-preferences.ts";
import { checkedAge, checkedLabel } from "./time.ts";
import { WAIT_DELAY_MS } from "./waiting.ts";
import type { FresherReason, JobType } from "./types.ts";

const PATH = "/api/matching/jobs";
export const JUDGE_LINE = "The skills add up, but the full post looks like a weaker fit";
export const BANDS = ["Strong match", "Good match", "Possible match", "Other matches"] as const;
export function informationLine(code: string | undefined, unverified: boolean | undefined, experience?: string): string {
  if (code === "unclear_years" || (!code && unverified && experience?.startsWith("Experience range isn't usable."))) {
    return "Not enough information: the years in the post aren't clear";
  }
  if (code === "no_years_or_skills") return "Not enough information: the post gives no years or skills";
  if (code === "no_skills") return "Not enough information: the post names no skills";
  return unverified ? "Not enough information: the post gives no years of experience" : "";
}
export type Band = (typeof BANDS)[number];
const VIEW_LABELS = ["All jobs", "For you"] as const;

export function jobsViewSwitch(forYou = false): string {
  return `<div class="jobs-view-switch" role="group" aria-label="Job results view" hidden>
    ${VIEW_LABELS.map((label, index) => `<button type="button" class="btn tiny" data-jobs-view="${index ? "ranked" : "all"}" aria-pressed="${Boolean(index) === forYou}">${label}</button>`).join("")}
  </div>`;
}

export function forYouTemplate(): string {
  return `<template id="for-you-template"><div class="browse matching-browse" id="job-results">
    <div class="jobs-intro">
      <p class="page-title">Browse jobs</p>
      ${jobsViewSwitch(true)}
      <p class="meta" data-match-count></p>
      <button class="btn tiny" type="button" data-results-toggle aria-controls="job-results" hidden>Show results</button>
    </div>
    <div class="results">
      ${SEARCH_CONTROLS}
      <div class="match-new" hidden><button type="button" class="btn tiny" data-match-refresh>New jobs — refresh</button></div>
      <div class="notice match-narrowed" hidden><p>We ranked the newest 1,00,000 eligible jobs. Narrow the search by posted date or location to see more relevant matches.</p>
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
  openingCount?: number;
  title: string;
  company: string;
  domains: string[];
  locations: string[];
  placeLine?: string;
  experienceMin: number | null;
  experienceMax: number | null;
  jobType: JobType;
  postedAt: string | null;
  publication?: Publication;
  lastCheckedAt?: string;
  workMode: string | null;
  pay?: Compensation | null;
  stipend?: Compensation | null;
  fresherFriendly: boolean;
  fresherReason?: FresherReason;
  fresherTier?: "fresher" | "early_career" | null;
  matchPercent: number;
  experienceUnverified?: boolean;
  cardInformation?: string;
  judgeMoved?: boolean;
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
  openingTotal?: number;
  narrowed: boolean;
  hasShowMore: boolean;
  newJobsAvailable: boolean;
}
interface Workspace {
  jobHref: (id: string) => string;
  beforeSwitch: () => void;
  changed: (settled: boolean) => void;
  restoreAll: (scoresChanged?: boolean) => void;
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
  searchClient: SearchPreferencesClient,
  searchPrefix: string,
  searchLimit: number,
  age: typeof checkedAge,
  checked: typeof checkedLabel,
  information: typeof informationLine,
  judgeLine: string,
  dateParts: typeof publicationParts,
  validateDate: typeof validPublication,
  validTime: typeof validPostingTime,
  appendDate: typeof appendPublication,
  missingLocation: string,
  elapsed: typeof publicationAge,
) {
  const template = root.querySelector<HTMLTemplateElement>("#for-you-template");
  if (!template) return null;
  const jobs = new Map<string, RankedCard>();
  const mountedBands = new Map<Band, HTMLElement>();
  let browse: HTMLElement | null = null;
  let allJobs: HTMLElement | null = null;
  let sessionId = root.querySelector<HTMLElement>(":scope > .browse")?.dataset.jobsSession ?? "";
  let next: string | null = null;
  let preferences: ReturnType<SearchPreferencesClient> | null = null;
  let flight: AbortController | null = null;
  let retryAt = 0;
  let retryTimer = 0;
  let checking: AbortController | null = null;
  let stopped = false;
  let scoresChanged = false;
  const channel = typeof BroadcastChannel === "undefined" ? null : new BroadcastChannel("naukri247-profile");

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
    preferences?.stop();
    clear();
    browse.replaceWith(allJobs);
    if (focus) allJobs.querySelector<HTMLButtonElement>('[data-jobs-view="all"]')?.focus();
    browse = null;
    allJobs = null;
    preferences = null;
    workspace.changed(true);
    if (focus || scoresChanged) workspace.restoreAll(scoresChanged);
    scoresChanged = false;
  }
  function showRanked(): void {
    if (browse || stopped) return;
    allJobs = root.querySelector<HTMLElement>(":scope > .browse");
    if (!allJobs) return;
    workspace.beforeSwitch();
    browse = template!.content.firstElementChild!.cloneNode(true) as HTMLElement;
    enable(browse);
    preferences = searchClient(browse, {
      changed: () => resetAndRead(),
      defaultChanged() {
        invalidateBrowseScores();
        channel?.postMessage("default-saved");
      },
      years,
      fail: sessionFailure,
      async request(route, method, signal, body) {
        const csrf = await session(signal);
        if (!csrf || !currentRequest(signal)) return null;
        return fetch(route, {
          method, signal, cache: "no-store", credentials: "same-origin",
          headers: { "content-type": "application/json", "x-csrf-token": csrf },
          body: body === undefined ? undefined : JSON.stringify(body),
        });
      },
    }, searchPrefix, searchLimit);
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
  function explanation(job: RankedCard) {
    const raw = job.reasons?.experience ?? "";
    const note = information(job.cardInformation, job.experienceUnverified, raw);
    const detail = job.experienceUnverified
      ? raw.replace(/^(Experience not stated|Experience range isn't usable)\.\s*/, "")
      : raw;
    return { note, detail };
  }
  function card(job: RankedCard): HTMLAnchorElement {
    const link = element("a", "card");
    // The panel navigator reads the original relative href, including its list return context.
    link.setAttribute("href", workspace.jobHref(job.slug));
    const locations = strings(job.locations, 20).join(", ") || job.placeLine || missingLocation;
    const experience = years(job.experienceMin, job.experienceMax, "year");
    const hasEmployerYears = job.experienceMin !== null || job.experienceMax !== null;
    const marked = job.fresherTier === "fresher" || job.fresherTier === "early_career";
    link.dataset.location = locations;
    link.dataset.years = hasEmployerYears || !marked ? experience : "";
    const headline = element("div", "match-card-head");
    const title = element("div", "match-card-title");
    append(title, element("p", "meta", job.company), element("h2", "", job.title));
    append(headline, title, badge(job));
    const mode = job.workMode === "remote" ? "Remote" : job.workMode === "hybrid" ? "Hybrid" : job.workMode === "onsite" ? "On-site" : "";
    // A missing nullable field on a ranked card is null. Only tracker facts
    // intentionally omit the compatibility timestamp for confirmed postings.
    const posted = dateParts({ publication: job.publication, postedAt: job.postedAt ?? null }, validateDate, validTime, elapsed);
    const suggestion = job.reasons?.experience?.startsWith("Naukri24x7 suggested") ? job.reasons.experience : "";
    const metadata = [locations, locations.startsWith(mode) ? "" : mode, hasEmployerYears ? experience : ""].filter(Boolean).join(" · ");
    const line = element("p", "meta", metadata + " · ");
    appendDate(line, posted);
    append(link, headline, line);
    if (Number.isSafeInteger(job.openingCount) && job.openingCount! > 1)
      append(link, element("p", "meta opening-count", job.openingCount!.toLocaleString("en-IN") + " openings"));
    const lastChecked = checked(age(job.lastCheckedAt));
    if (lastChecked) append(link, element("p", "meta last-checked", lastChecked));
    const pay = compensation(job.pay);
    const stipend = compensation(job.stipend);
    if (pay) append(link, element("p", "meta", pay));
    if (stipend) append(link, element("p", "meta", stipend + " stipend"));
    if (suggestion) append(link, element("p", "meta fact-note", suggestion));
    const { note, detail } = explanation(job);
    if (job.judgeMoved === true) append(link, element("p", "meta fact-note judge-line", judgeLine));
    if (note) append(link, element("p", "meta fact-note match-information", note));
    const matched = strings(job.reasons?.matchedSkills, 3);
    const missing = strings(job.reasons?.missingSkills, 2);
    if (matched.length) append(link, element("p", "meta match-skills", "Matches " + matched.join(", ")));
    if (missing.length) append(link, element("p", "meta", "Also asks for " + missing.join(", ")));
    if (!matched.length && !missing.length && !suggestion && detail) {
      append(link, element("p", "meta", detail));
    }
    const chips = element("div", "chips");
    const type = job.jobType && job.jobType !== "not-stated" ? typeLabel(job.jobType) : "";
    if (type) append(chips, element("span", "chip type", type));
    if (job.fresherFriendly && job.fresherReason && Object.hasOwn(fresherLabels, job.fresherReason)) {
      if (job.fresherTier === "fresher") append(chips, element("span", "chip fresher-badge peach", "Fresher"));
      if (job.fresherTier === "early_career") append(chips, element("span", "chip fresher-badge", "Early career · ≤1 yr"));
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
    if (job.judgeMoved === true) append(list, element("li", "judge-line", judgeLine));
    const matched = strings(job.reasons?.matchedSkills, 3);
    const missing = strings(job.reasons?.missingSkills, 2);
    if (matched.length) append(list, element("li", "", "Matched skills · " + matched.join(", ")));
    if (missing.length) append(list, element("li", "", "Also asks for · " + missing.join(", ")));
    const { note, detail } = explanation(job);
    if (note) append(list, element("li", "match-information", note));
    if (detail) append(list, element("li", "", detail));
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
  function needsProfile(needsSkills: boolean): void {
    clear();
    browse!.setAttribute("data-profile-needed", "");
    const link = element("a", "btn tiny primary", needsSkills ? "Add skills" : "Finish profile");
    link.href = "/profile?edit=1";
    message(needsSkills ? "Add at least 5 skills to your profile to see your matches."
      : "Finish your profile to see jobs matched to your skills and preferences.", link);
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
    if (stopped || signal.aborted) return null;
    if (response.status === 401 || response.status === 403) {
      workspace.leave(response.status === 401 ? "/signin?next=%2Fjobs" : "/signin?notice=account_unavailable&next=%2Fjobs");
      return null;
    }
    if (!response.ok) throw Error("session unavailable");
    const me = await response.json() as {
      authenticated?: boolean; onboarding?: boolean; profilePrompt?: boolean; sessionId?: string; csrf?: string;
    };
    if (stopped || signal.aborted) return null;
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
  function sessionFailure(response: Response, code: string): boolean {
    if (response.status === 401 || response.status === 403) {
      workspace.leave("/signin?next=%2Fjobs");
    } else if (response.status === 409 && (code === "profile_prompt" || code === "username_required")) {
      workspace.leave("/accounts/welcome?next=%2Fjobs");
    } else if (response.status === 409 && code === "matching_profile_required") {
      needsProfile(response.headers.get("x-matching-needs-skills") === "1");
    } else return false;
    return true;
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
      const loaded = await preferences!.load(signal);
      if (!currentRequest(signal) || loaded === "handled") return;
      if (loaded !== "ready") {
        message("Search preferences are temporarily unavailable. Try again or browse All jobs.", retry(append));
        return;
      }
      const csrf = await session(signal);
      if (!csrf || !currentRequest(signal)) return;
      const filters = preferences!.rankFilters();
      const body = JSON.stringify({ filters, ...(snapshotCursor ? { cursor: snapshotCursor } : {}) });
      const response = await fetch(path, {
        method: "POST", cache: "no-store", credentials: "same-origin", signal,
        headers: { "content-type": "application/json", "x-csrf-token": csrf }, body,
      });
      const data = await response.json().catch(() => ({})) as RankedPage & { code?: string };
      if (!currentRequest(signal)) return;
      if (sessionFailure(response, data.code ?? "")) return;
      if (response.status === 409 && snapshotCursor) {
        if (data.code === "matching_profile_changed") preferences!.refreshProfile();
        clear();
        workspace.changed(false);
        restart = true;
      } else if (response.status === 410 || data.code === "invalid_cursor") {
        next = null;
        loadMore.hidden = true;
        message("Refresh to see current matches.", action("Refresh results", () => { void readPage(false); }));
      } else if (response.status === 400 || response.status === 413) {
        const edit = () => preferences?.editFilters(data.code === "experience_order" ? "experience" : undefined);
        message(data.code === "experience_order" ? "The minimum experience must be at or below the maximum." : "Check your search filters and try again.", action("Edit filters", edit));
        edit();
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
        control("[data-match-more]").hidden = filters.showMore === true || !data.hasShowMore;
        control("[data-match-count]").textContent = data.snapshotCount.toLocaleString("en-IN") +
          (Number.isSafeInteger(data.openingTotal) && data.openingTotal! > data.snapshotCount
            ? (data.snapshotCount === 1 ? " job" : " jobs") + " · " + data.openingTotal!.toLocaleString("en-IN") + " openings"
            : data.snapshotCount === 1 ? " match" : " matches");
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
    if (event.target.closest("[data-match-edit]")) preferences?.editFilters();
    if (event.target.closest("[data-match-refresh]")) void readPage(false);
    if (event.target.closest("[data-match-next]")) void readPage(true);
    if (event.target.closest("[data-match-more]")) preferences?.showMore();
  });
  function invalidateBrowseScores(): void {
    if (stopped) return;
    const target = allJobs ?? root.querySelector(":scope > .browse");
    target?.querySelectorAll("[data-browse-match]").forEach(node => node.remove());
    if (browse) scoresChanged = true;
    else workspace.restoreAll(true);
  }
  function profileChanged(): void {
    invalidateBrowseScores();
    preferences?.refreshProfile();
    resetAndRead();
  }
  // This page dispatches the event and then posts "saved" so other tabs refresh.
  // The post is a different BroadcastChannel, so this page hears it too. A second
  // All-jobs refresh aborts the first while the API's single browse-score worker
  // can still be scoring that request, and the replacement page then has no scores.
  let ownSaves = 0;
  window.addEventListener("naukri247:profile-saved", () => {
    ownSaves++;
    profileChanged();
  });
  channel?.addEventListener("message", event => {
    if (event.data === "saved") {
      if (ownSaves > 0) {
        ownSaves--;
        return;
      }
      profileChanged();
    }
    if (event.data === "default-saved") invalidateBrowseScores();
  });

  async function revalidate(): Promise<void> {
    if (stopped || !sessionId || flight || checking) return;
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
    acceptSession(next: HTMLElement) {
      const incoming = next.dataset.jobsSession;
      if (incoming && sessionId && incoming !== sessionId) {
        workspace.leave("/jobs");
        return false;
      }
      if (incoming) sessionId = incoming;
      return true;
    },
    refreshVisibility() {
      if (!browse) return false;
      cancel();
      void readPage(false);
      return true;
    },
    stop() {
      stopped = true;
      channel?.close();
      cancel();
      preferences?.stop();
      preferences = null;
      if (browse) clear();
      browse = null;
      allJobs = null;
      sessionId = "";
    },
  };
}

export const FOR_YOU_CLIENT = `(${forYouClient.toString()})`;
export const FOR_YOU_CONFIG = [
  JSON.stringify(PATH), JSON.stringify(BANDS), JSON.stringify(FRESHER_LABELS),
  experienceInterval.toString(), jobTypeLabel.toString(), String(WAIT_DELAY_MS), SEARCH_PREFERENCES_CONFIG,
  checkedAge.toString(), checkedLabel.toString(),
  informationLine.toString(), JSON.stringify(JUDGE_LINE), publicationParts.toString(), validPublication.toString(), validPostingTime.toString(),
  appendPublication.toString(), JSON.stringify(LOCATION_NOT_STATED),
].join(",");
