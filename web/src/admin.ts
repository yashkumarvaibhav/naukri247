import { formatIst } from "./time.ts";

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const COUNTS = new Intl.NumberFormat("en-IN");
const COLORS = [
  "#c2410c", "#1d4ed8", "#047857", "#a16207", "#6d28d9", "#0f766e",
  "#be123c", "#1e3a8a", "#3f6212", "#0369a1", "#7c2d12", "#334155",
];
const SYSTEMS = new Map(Object.entries({
  ashby: "Ashby", eightfold: "Eightfold", freshteam: "Freshteam", greenhouse: "Greenhouse",
  jsonld: "Company career sites", keka: "Keka", lever: "Lever", phenom: "Phenom",
  smartrecruiters: "SmartRecruiters", workable: "Workable", workday: "Workday", zohorecruit: "Zoho Recruit",
}));

export interface OwnerOverview {
  generatedAt: string;
  windows: { days7: DateWindow; days30: DateWindow };
  accounts: {
    verified: number;
    newVerified: { days7: number; days30: number };
    signInActivity: { days7: number; days30: number };
    signupsByDay: { date: string; count: number }[];
    profiles?: number;
    alerts?: number;
  };
  catalog: OwnerCatalog | null;
  usageActivity: UsageActivity | null;
}

export type UsageCount = { status: "measured"; count: number } | { status: "missing" };

export type UsageRatio =
  | { status: "measured"; numerator: number; denominator: number }
  | { status: "undefined"; reason: "zero_denominator" }
  | { status: "missing" };

export interface UsageActivity {
  population: "opt_in_jobs_open";
  collectionStartedAt: string | null;
  reportDay: string;
  openDay: string;
  windows: { dau: UsageWindow; wau: UsageWindow; mau: UsageWindow };
  dau: UsageCount;
  wau: UsageCount;
  mau: UsageCount;
  dauOverMau: UsageRatio;
}

interface UsageWindow { start: string; end: string; days: number }

export interface OwnerCatalog {
  jobs: number | null;
  companies: number | null;
  trackedCompanies: number | null;
  fullTime: number | null;
  internships: number | null;
  updatedAt: string | null;
  boards: number | null;
  systems: { platform: string; boards: number }[] | null;
}

interface DateWindow { start: string; end: string }

export type OwnerView =
  | { kind: "ready"; overview: OwnerOverview }
  | { kind: "denied" }
  | { kind: "unavailable" };

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function keys(value: Record<string, unknown>, allowed: readonly string[]): boolean {
  const present = Object.keys(value);
  return present.length === allowed.length && allowed.every((key) => present.includes(key));
}

function count(value: unknown): number | null {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0 ? value : null;
}

function civilParts(iso: string): { year: number; month: number; day: number } | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso);
  if (match === null) return null;
  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  if (!Number.isInteger(year) || !Number.isInteger(month) || !Number.isInteger(day)) return null;
  return { year, month, day };
}

function civil(value: unknown): string | null {
  if (typeof value !== "string") return null;
  const parts = civilParts(value);
  if (parts === null) return null;
  const date = new Date(Date.UTC(parts.year, parts.month - 1, parts.day));
  return date.getUTCFullYear() === parts.year && date.getUTCMonth() === parts.month - 1 && date.getUTCDate() === parts.day ? value : null;
}

function nextCivil(iso: string): string {
  const parts = civilParts(iso);
  if (parts === null) return "";
  const date = new Date(Date.UTC(parts.year, parts.month - 1, parts.day + 1));
  return date.toISOString().slice(0, 10);
}

function windowOf(value: unknown): DateWindow | null {
  if (!isRecord(value) || !keys(value, ["start", "end"])) return null;
  const start = civil(value.start);
  const end = civil(value.end);
  if (start === null || end === null || start > end) return null;
  return { start, end };
}

function pair(value: unknown): { days7: number; days30: number } | null {
  if (!isRecord(value) || !keys(value, ["days7", "days30"])) return null;
  const days7 = count(value.days7);
  const days30 = count(value.days30);
  if (days7 === null || days30 === null || days7 > days30) return null;
  return { days7, days30 };
}

function catalogOf(value: unknown): OwnerCatalog | null {
  if (!isRecord(value) || !keys(value, [
    "jobs", "companies", "trackedCompanies", "fullTime", "internships", "updatedAt", "boards", "systems",
  ])) return null;
  const jobs = value.jobs === null ? null : count(value.jobs);
  const companies = value.companies === null ? null : count(value.companies);
  const fullTime = value.fullTime === null ? null : count(value.fullTime);
  const internships = value.internships === null ? null : count(value.internships);
  if ((value.jobs !== null && jobs === null) || (value.companies !== null && companies === null)
    || (value.fullTime !== null && fullTime === null) || (value.internships !== null && internships === null)) return null;
  if (jobs !== null && fullTime !== null && internships !== null && fullTime + internships > jobs) return null;
  const updatedAt = value.updatedAt === null ? null : typeof value.updatedAt === "string" && value.updatedAt.length <= 40 && Number.isFinite(Date.parse(value.updatedAt)) ? value.updatedAt : null;
  if (value.updatedAt !== null && updatedAt === null) return null;
  if (value.systems === null || value.boards === null || value.trackedCompanies === null) {
    if (value.systems !== null || value.boards !== null || value.trackedCompanies !== null) return null;
    return { jobs, companies, trackedCompanies: null, fullTime, internships, updatedAt, boards: null, systems: null };
  }
  const boards = count(value.boards);
  const trackedCompanies = count(value.trackedCompanies);
  if (boards === null || trackedCompanies === null || !Array.isArray(value.systems)) return null;
  const systems: { platform: string; boards: number }[] = [];
  const seen = new Set<string>();
  let sum = 0;
  for (const row of value.systems) {
    if (!isRecord(row) || !keys(row, ["platform", "boards"]) || typeof row.platform !== "string"
      || !/^[a-z][a-z0-9-]{0,39}$/.test(row.platform) || seen.has(row.platform)) return null;
    const rowBoards = count(row.boards);
    if (rowBoards === null || rowBoards < 1) return null;
    seen.add(row.platform);
    sum += rowBoards;
    systems.push({ platform: row.platform, boards: rowBoards });
  }
  if (sum !== boards || (systems.length === 0) !== (boards === 0) || (boards === 0 && trackedCompanies !== 0)) return null;
  return { jobs, companies, trackedCompanies, fullTime, internships, updatedAt, boards, systems };
}

function plusDays(iso: string, days: number): string {
  let cursor = iso;
  for (let i = 0; i < days; i++) cursor = nextCivil(cursor);
  return cursor;
}

function usageWindow(value: unknown, end: string, days: number): UsageWindow | null {
  if (!isRecord(value) || !keys(value, ["start", "end", "days"])) return null;
  const start = civil(value.start);
  const windowEnd = civil(value.end);
  if (start === null || windowEnd === null || value.days !== days || windowEnd !== end || plusDays(start, days - 1) !== end) return null;
  return { start, end: windowEnd, days };
}

function usageCount(value: unknown): UsageCount | null {
  if (!isRecord(value)) return null;
  if (value.status === "missing" && keys(value, ["status"])) return { status: "missing" };
  if (value.status !== "measured" || !keys(value, ["status", "count"])) return null;
  const total = count(value.count);
  return total === null ? null : { status: "measured", count: total };
}

function usageRatio(value: unknown, dau: UsageCount, mau: UsageCount): UsageRatio | null {
  if (!isRecord(value)) return null;
  const dauMissing = dau.status === "missing" || mau.status === "missing";
  if (value.status === "missing") return dauMissing && keys(value, ["status"]) ? { status: "missing" } : null;
  if (dau.status !== "measured" || mau.status !== "measured") return null;
  if (mau.count === 0) {
    return value.status === "undefined" && keys(value, ["status", "reason"]) && value.reason === "zero_denominator"
      ? { status: "undefined", reason: "zero_denominator" }
      : null;
  }
  if (value.status !== "measured" || !keys(value, ["status", "numerator", "denominator"])) return null;
  const numerator = count(value.numerator);
  const denominator = count(value.denominator);
  if (numerator === null || denominator === null || numerator !== dau.count || denominator !== mau.count || numerator > denominator) return null;
  return { status: "measured", numerator, denominator };
}

function usageActivityOf(value: unknown): UsageActivity | null {
  if (value === null) return null;
  if (!isRecord(value) || !keys(value, [
    "population", "collectionStartedAt", "reportDay", "openDay", "windows", "dau", "wau", "mau", "dauOverMau",
  ])) return null;
  if (value.population !== "opt_in_jobs_open") return null;
  let collectionStartedAt: string | null = null;
  if (value.collectionStartedAt !== null) {
    if (typeof value.collectionStartedAt !== "string" || value.collectionStartedAt.length > 40
      || value.collectionStartedAt.includes("@") || !Number.isFinite(Date.parse(value.collectionStartedAt))) return null;
    collectionStartedAt = value.collectionStartedAt;
  }
  const reportDay = civil(value.reportDay);
  const openDay = civil(value.openDay);
  if (reportDay === null || openDay === null || openDay !== plusDays(reportDay, 1)) return null;
  if (!isRecord(value.windows) || !keys(value.windows, ["dau", "wau", "mau"])) return null;
  const dauWindow = usageWindow(value.windows.dau, reportDay, 1);
  const wauWindow = usageWindow(value.windows.wau, reportDay, 7);
  const mauWindow = usageWindow(value.windows.mau, reportDay, 30);
  const dau = usageCount(value.dau);
  const wau = usageCount(value.wau);
  const mau = usageCount(value.mau);
  if (dauWindow === null || wauWindow === null || mauWindow === null || dau === null || wau === null || mau === null) return null;
  if (wauWindow.start < mauWindow.start || dauWindow.start < wauWindow.start) return null;
  const ratio = usageRatio(value.dauOverMau, dau, mau);
  if (ratio === null) return null;
  if (dau.status === "measured" && wau.status === "measured" && mau.status === "measured"
    && (dau.count > wau.count || wau.count > mau.count)) return null;
  return {
    population: "opt_in_jobs_open",
    collectionStartedAt,
    reportDay,
    openDay,
    windows: { dau: dauWindow, wau: wauWindow, mau: mauWindow },
    dau,
    wau,
    mau,
    dauOverMau: ratio,
  };
}

/** Accept only the aggregate contract. Any other field fails closed. A missing usage section stays readable. */
export function parseOwnerOverview(value: unknown): OwnerOverview | null {
  if (!isRecord(value)) return null;
  const withUsage = Object.prototype.hasOwnProperty.call(value, "usageActivity");
  const allowed = withUsage
    ? ["generatedAt", "timezone", "windows", "accounts", "catalog", "usageActivity"]
    : ["generatedAt", "timezone", "windows", "accounts", "catalog"];
  if (!keys(value, allowed)) return null;
  if (value.timezone !== "Asia/Kolkata" || typeof value.generatedAt !== "string" || value.generatedAt.length > 40
    || !Number.isFinite(Date.parse(value.generatedAt))) return null;
  if (!isRecord(value.windows) || !keys(value.windows, ["days7", "days30"])) return null;
  const days7 = windowOf(value.windows.days7);
  const days30 = windowOf(value.windows.days30);
  if (days7 === null || days30 === null || days7.start < days30.start || days7.end !== days30.end) return null;
  if (!isRecord(value.accounts)) return null;
  const seekerCounts = "profiles" in value.accounts || "alerts" in value.accounts;
  const accountKeys = seekerCounts
    ? ["verified", "newVerified", "signInActivity", "signupsByDay", "profiles", "alerts"]
    : ["verified", "newVerified", "signInActivity", "signupsByDay"];
  if (!keys(value.accounts, accountKeys)) return null;
  const verified = count(value.accounts.verified);
  const created = pair(value.accounts.newVerified);
  const signIns = pair(value.accounts.signInActivity);
  const profiles = seekerCounts ? count(value.accounts.profiles) : null;
  const alerts = seekerCounts ? count(value.accounts.alerts) : null;
  if (seekerCounts && (profiles === null || alerts === null)) return null;
  if (verified === null || created === null || signIns === null || created.days30 > verified || signIns.days30 > verified
    || !Array.isArray(value.accounts.signupsByDay) || value.accounts.signupsByDay.length !== 30) return null;
  const signupsByDay: { date: string; count: number }[] = [];
  let sum = 0;
  let recent = 0;
  for (let i = 0; i < value.accounts.signupsByDay.length; i++) {
    const row = value.accounts.signupsByDay[i];
    if (!isRecord(row) || !keys(row, ["date", "count"])) return null;
    const date = civil(row.date);
    const rowCount = count(row.count);
    if (date === null || rowCount === null) return null;
    if (i === 0 && date !== days30.start) return null;
    const previous = i > 0 ? signupsByDay[i - 1] : undefined;
    if (i > 0 && (previous === undefined || date !== nextCivil(previous.date))) return null;
    if (i === 23 && date !== days7.start) return null;
    if (i === 29 && date !== days30.end) return null;
    sum += rowCount;
    if (i >= 23) recent += rowCount;
    signupsByDay.push({ date, count: rowCount });
  }
  if (sum !== created.days30 || recent !== created.days7) return null;
  const catalog = value.catalog === null ? null : catalogOf(value.catalog);
  const usageActivity = !withUsage || value.usageActivity === null ? null : usageActivityOf(value.usageActivity);
  return {
    generatedAt: value.generatedAt,
    windows: { days7, days30 },
    accounts: {
      verified,
      newVerified: created,
      signInActivity: signIns,
      signupsByDay,
      ...(profiles === null || alerts === null ? {} : { profiles, alerts }),
    },
    catalog,
    usageActivity,
  };
}

function escapeHtml(value: string): string {
  return value.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;").replaceAll("'", "&#39;");
}

function civilLabel(iso: string): string {
  const parts = civilParts(iso);
  if (parts === null) return iso;
  return `${parts.day} ${MONTHS[parts.month - 1] ?? ""} ${parts.year}`;
}

function rangeLabel(window: DateWindow): string {
  return `${civilLabel(window.start)} – ${civilLabel(window.end)} IST`;
}

function kpi(id: string, label: string, value: string, unit: string, range: string): string {
  const valueClass = /[A-Za-z]/.test(value) ? "kpi-value kpi-text" : "kpi-value";
  return `<article class="kpi" aria-labelledby="${id}"><h2 id="${id}">${escapeHtml(label)}</h2><div class="kpi-body"><p class="${valueClass}">${escapeHtml(value)}</p><p class="kpi-unit">${escapeHtml(unit)}</p><p class="kpi-range">${escapeHtml(range)}</p></div></article>`;
}

function numberOrUnavailable(value: number | null): string {
  return value === null ? "Unavailable" : COUNTS.format(value);
}

function signupChart(overview: OwnerOverview): string {
  const rows = overview.accounts.signupsByDay;
  const max = Math.max(1, ...rows.map((row) => row.count));
  const total = rows.reduce((sum, row) => sum + row.count, 0);
  const empty = total === 0 ? `<p class="owner-empty">No new verified accounts in these 30 IST days.</p>` : "";
  const body = rows.map((row) => {
    const parts = civilParts(row.date);
    const month = parts === null ? "" : (MONTHS[parts.month - 1] ?? "");
    const day = parts === null ? row.date : String(parts.day);
    const when = parts === null ? row.date : `${parts.day} ${month}`;
    return `<tr><th scope="row"><time datetime="${row.date}"><span class="signup-full sr-only">${escapeHtml(civilLabel(row.date))}</span><span class="signup-day" aria-hidden="true">${escapeHtml(day)}</span><span class="signup-when" aria-hidden="true">${escapeHtml(when)}</span></time></th><td><span class="signup-count">${COUNTS.format(row.count)}</span><span class="signup-plot"><span class="signup-bar" style="--n:${row.count};--max:${max}"></span></span></td></tr>`;
  }).join("");
  return `<section class="owner-panel" aria-labelledby="signup-chart"><h2 id="signup-chart">New verified accounts by day</h2><p class="owner-note">${escapeHtml(rangeLabel(overview.windows.days30))}. Each entry is one IST calendar day.</p>${empty}<table class="signup-chart" data-signup-days="${rows.length}"><caption class="sr-only">New verified accounts for each IST day from ${escapeHtml(civilLabel(overview.windows.days30.start))} to ${escapeHtml(civilLabel(overview.windows.days30.end))}.</caption><thead><tr><th scope="col">IST day</th><th scope="col">New verified accounts</th></tr></thead><tbody>${body}</tbody></table></section>`;
}

function donut(catalog: OwnerCatalog): string {
  const heading = `<h2 id="board-donut">Boards by hiring system</h2>`;
  if (catalog.systems === null || catalog.boards === null) {
    return `<section class="owner-panel" aria-labelledby="board-donut">${heading}<p class="owner-empty">Board counts are temporarily unavailable.</p></section>`;
  }
  if (catalog.boards === 0 || catalog.systems.length === 0) {
    return `<section class="owner-panel" aria-labelledby="board-donut">${heading}<p class="owner-empty">No tracked boards in the published roster.</p></section>`;
  }
  const systems = catalog.systems
    .map((row) => ({ ...row, name: SYSTEMS.get(row.platform) ?? row.platform }))
    .sort((a, b) => a.name.localeCompare(b.name, "en"));
  const total = catalog.boards;
  let offset = 0;
  const circles = systems.map((row, index) => {
    const color = COLORS[index % COLORS.length];
    const length = (row.boards / total) * 100;
    const circle = systems.length === 1
      ? `<circle cx="21" cy="21" r="15.915" fill="none" stroke="${color}" stroke-width="6"></circle>`
      : `<circle cx="21" cy="21" r="15.915" fill="none" stroke="${color}" stroke-width="6" pathLength="100" stroke-dasharray="${length} ${Math.max(0, 100 - length)}" stroke-dashoffset="${-offset}"></circle>`;
    offset += length;
    return circle;
  }).join("");
  const legend = systems.map((row, index) => `<li data-boards="${row.boards}"><span class="swatch" style="background:${COLORS[index % COLORS.length]}"></span><span>${escapeHtml(row.name)}</span><strong>${COUNTS.format(row.boards)}</strong><span>of ${COUNTS.format(total)} tracked boards</span></li>`).join("");
  return `<section class="owner-panel" aria-labelledby="board-donut">${heading}<div class="owner-boards"><div class="donut"><svg class="donut-svg" viewBox="0 0 42 42" aria-hidden="true"><g transform="rotate(-90 21 21)">${circles}</g></svg><p class="donut-total"><strong>${COUNTS.format(total)}</strong><span>tracked boards</span></p></div><ul class="board-legend" aria-label="Tracked boards by hiring system" data-board-total="${total}">${legend}</ul></div><p class="owner-note">The denominator is the sum of tracked boards in the published coverage roster.</p></section>`;
}

function seekerCountNote(overview: OwnerOverview): string {
  const profiles = overview.accounts.profiles;
  const alerts = overview.accounts.alerts;
  if (profiles === undefined || alerts === undefined) return "";
  return `<p class="owner-note" id="seeker-counts" data-profiles="${profiles}" data-alerts="${alerts}">Saved profiles: ${COUNTS.format(profiles)}. Email alerts on: ${COUNTS.format(alerts)}. The account that runs the site is left out of new verified accounts, these two counts, and Jobs activity.</p>`;
}

function catalogUnavailable(): string {
  return `<section class="owner-panel owner-unavailable" aria-labelledby="catalog-unavailable"><h2 id="catalog-unavailable">Published catalog is temporarily unavailable</h2><p>Account totals above are still current. Published jobs, companies and board counts are not.</p></section>`;
}

function catalogCards(catalog: OwnerCatalog): string {
  const freshness = catalog.updatedAt === null ? "Unavailable" : (formatIst(catalog.updatedAt) ?? "Unavailable");
  return `${kpi("kpi-jobs", "Published jobs", numberOrUnavailable(catalog.jobs), catalog.jobs === null ? "Not available" : "jobs", "Published catalog")}${kpi("kpi-companies", "Companies with a published job", numberOrUnavailable(catalog.companies), catalog.companies === null ? "Not available" : "companies", "Published catalog")}${kpi("kpi-tracked", "Companies tracked", numberOrUnavailable(catalog.trackedCompanies), catalog.trackedCompanies === null ? "Not available" : "companies", "Published coverage roster")}${kpi("kpi-freshness", "Catalog freshness", freshness, "Qualifying catalog time", "Published catalog")}`;
}

function catalogSplit(catalog: OwnerCatalog | null): string {
  if (catalog === null || catalog.fullTime === null || catalog.internships === null) return "";
  return `<p class="owner-note">${COUNTS.format(catalog.fullTime)} full-time · ${COUNTS.format(catalog.internships)} internships, from the published catalog.</p>`;
}

function usageFigure(id: string, label: string, value: string, unit: string, range: string): string {
  const text = /[A-Za-z]/.test(value);
  return `<article class="kpi" aria-labelledby="${id}"><h2 id="${id}">${escapeHtml(label)}</h2><p class="kpi-value${text ? " usage-value" : ""}">${escapeHtml(value)}</p><p class="kpi-unit">${escapeHtml(unit)}</p><p class="kpi-range">${escapeHtml(range)}</p></article>`;
}

function usageNumber(metric: UsageCount): string {
  return metric.status === "measured" ? COUNTS.format(metric.count) : "Not measured";
}

function usageRatioText(metric: UsageRatio): string {
  if (metric.status === "measured") return `${COUNTS.format(metric.numerator)}/${COUNTS.format(metric.denominator)}`;
  return metric.status === "undefined" ? "Undefined" : "Not measured";
}

function usageSection(activity: UsageActivity | null): string {
  const heading = `<h2 id="usage-activity">Jobs activity</h2>`;
  if (activity === null) {
    return `<section class="owner-panel" aria-labelledby="usage-activity" data-usage-activity="unavailable">${heading}<p>Jobs activity is temporarily unavailable.</p></section>`;
  }
  const started = activity.collectionStartedAt === null
    ? "Collection has not started."
    : `Collection started ${formatIst(activity.collectionStartedAt) ?? activity.collectionStartedAt}.`;
  const figures = [
    usageFigure("usage-dau", "Daily active accounts", usageNumber(activity.dau), "accounts", rangeLabel(activity.windows.dau)),
    usageFigure("usage-wau", "Weekly active accounts", usageNumber(activity.wau), "accounts", rangeLabel(activity.windows.wau)),
    usageFigure("usage-mau", "Monthly active accounts", usageNumber(activity.mau), "accounts", rangeLabel(activity.windows.mau)),
    usageFigure("usage-ratio", "DAU/MAU", usageRatioText(activity.dauOverMau), "Daily divided by monthly", rangeLabel({ start: activity.windows.mau.start, end: activity.windows.dau.end })),
  ].join("");
  return `<section class="owner-panel" aria-labelledby="usage-activity" data-usage-activity="${activity.dau.status}">${heading}<p class="owner-note">Opt-in population: accounts that turned on Jobs activity and opened the Jobs workspace or a signed-in job page. This is not every verified account.</p><p class="owner-note">${escapeHtml(started)}</p><p class="owner-note">These windows end on ${escapeHtml(civilLabel(activity.reportDay))} IST. ${escapeHtml(civilLabel(activity.openDay))} is still open, so it is not counted as zero.</p><div class="usage-metrics">${figures}</div></section>`;
}

export function ownerDashboardMain(state: OwnerView): string {
  if (state.kind === "denied") {
    return `<section class="owner-dashboard" data-owner-state="denied"><h1 class="page-title">This page isn't available</h1><p>This page isn't available for this account.</p><p><a class="btn" href="/jobs">Browse jobs</a></p></section>`;
  }
  if (state.kind === "unavailable") {
    return `<section class="owner-dashboard" data-owner-state="unavailable"><h1 class="page-title">Owner dashboard unavailable</h1><p>The owner dashboard is temporarily unavailable.</p><p><a class="btn" href="/admin">Try again</a></p></section>`;
  }
  const { overview } = state;
  const asOf = formatIst(overview.generatedAt) ?? overview.generatedAt;
  return `<section class="owner-dashboard" data-owner-state="ready"><p class="kicker">Private</p><h1 class="page-title">Owner dashboard</h1><p class="owner-note">As of ${escapeHtml(asOf)}. Counts are aggregates only.</p><div class="owner-kpis">${kpi("kpi-verified", "Verified accounts", COUNTS.format(overview.accounts.verified), "accounts", "Current")}${kpi("kpi-new-7", "New verified accounts, 7 days", COUNTS.format(overview.accounts.newVerified.days7), "accounts", rangeLabel(overview.windows.days7))}${kpi("kpi-new-30", "New verified accounts, 30 days", COUNTS.format(overview.accounts.newVerified.days30), "accounts", rangeLabel(overview.windows.days30))}${kpi("kpi-sign-7", "Sign-in activity, 7 days", COUNTS.format(overview.accounts.signInActivity.days7), "accounts", rangeLabel(overview.windows.days7))}${kpi("kpi-sign-30", "Sign-in activity, 30 days", COUNTS.format(overview.accounts.signInActivity.days30), "accounts", rangeLabel(overview.windows.days30))}${overview.catalog ? catalogCards(overview.catalog) : ""}</div>${overview.catalog ? catalogSplit(overview.catalog) : catalogUnavailable()}<p class="owner-note" id="signin-activity-note">Sign-in activity counts current accounts by their latest recorded sign-in. It is not a session count.</p>${seekerCountNote(overview)}${usageSection(overview.usageActivity)}${signupChart(overview)}${overview.catalog ? donut(overview.catalog) : ""}<section class="owner-panel" aria-labelledby="count-rules"><h2 id="count-rules">How these numbers are counted</h2><ul><li>Windows include today and the previous 6 or 29 IST calendar dates. A time uses its Asia/Kolkata date.</li><li>Verified accounts are account rows that still exist. Pending sign-up is not an account. Locked accounts, and accounts marked deleting, stay until the row is removed.</li><li>New verified accounts use the email verification time. Sign-in activity uses the latest recorded sign-in. Extra, expired or revoked sessions do not add another account. Opening this dashboard does not count as a new sign-in.</li><li>Deleting an account removes it from the current total, every signup day and sign-in activity. These totals do not keep a leftover count.</li><li>Published jobs, companies and freshness come from the published catalog. Companies tracked and boards by hiring system come from the published coverage roster, not the onboarding queue.</li></ul></section></section>`;
}
