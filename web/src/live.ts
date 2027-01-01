import { validPostingTime, validPublication } from "./publication.ts";
import { readApi } from "./accounts.ts";
import type { AccountEnv } from "./accounts.ts";
import { BANDS, type Band } from "./for-you.ts";
import { isCatalogId, parseOutageCatalog, readOutageCatalog, type SavedCatalog } from "./snapshot.ts";
import { DOMAIN_IDS, FRESHER_REASONS, JOB_TYPES } from "./types.ts";
import type { Domain, JobFacts, JobQuery, JobType, LiveJob, PayBasis, PayUnit, PreviewJob } from "./types.ts";

/** One page of the live list (D-068): newest first, 20 per page, opaque keyset cursors. */
export interface LiveList {
  jobs: PreviewJob[];
  matches: ReadonlyMap<string, BrowseMatch>;
  total: number;
  openingTotal?: number;
  next: string | null;
  prev: string | null;
}

export interface BrowseMatch {
  percent: number;
  band: Band;
  experience: string;
  experienceUnverified: boolean;
  cardInformation?: string;
  judgeMoved?: boolean;
  experienceOutsideRange: boolean;
}

/**
 * What the Worker does with an API answer. Only "unavailable" falls back to the saved catalog;
 * session problems fail closed exactly like /api/auth/me (SPEC §3, D-045).
 */
export type Live<T> =
  | { kind: "ok"; value: T }
  | { kind: "signed_out" }
  | { kind: "account_unavailable" }
  | { kind: "prompt" }
  | { kind: "not_found" }
  | { kind: "limited"; retry: number }
  | { kind: "unavailable" };

const CURSOR = /^-?\d{1,17}_\d{1,18}$/;
const MAX_BODY = 262_144;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function text(value: unknown, limit: number): string | null {
  if (typeof value !== "string") return null;
  const trimmed = value.trim();
  return trimmed === "" ? null : trimmed.slice(0, limit);
}

function year(value: unknown): number | null {
  return typeof value === "number" && Number.isInteger(value) && value >= 0 && value <= 60 ? value : null;
}

function month(value: unknown): number | null {
  return typeof value === "number" && Number.isInteger(value) && value >= 0 && value <= 720 ? value : null;
}

const MONEY_LIMIT = 1_000_000_000;
const FOREIGN_PAY = /^[A-Z]{3} \d{4,12}(?:-\d{4,12})?$/;

function money(value: unknown): number | null {
  return typeof value === "number" && Number.isInteger(value) && value >= 0 && value <= MONEY_LIMIT ? value : null;
}

function bounds(minRaw: unknown, maxRaw: unknown, read: (value: unknown) => number | null): { min: number | null; max: number | null } {
  const min = read(minRaw);
  const max = read(maxRaw);
  if (min !== null && max !== null && min > max) return { min: null, max: null };
  return { min, max };
}

/**
 * Detail-only facts. A number without an explicit unit is dropped. A suggestion is dropped when
 * the employer already stated experience, or when the label is not the calibrated text.
 */
export function parseJobFacts(value: Record<string, unknown>, experienceMin: number | null, experienceMax: number | null): JobFacts {
  const months = bounds(value.experienceMonthsMin, value.experienceMonthsMax, month);
  const pay = bounds(value.payMin, value.payMax, money);
  const payUnit: PayUnit | null = value.payUnit === "INR/year" || value.payUnit === "INR/month" ? value.payUnit : null;
  const payOk = payUnit !== null && (pay.min !== null || pay.max !== null);
  const payBasis: PayBasis | null = payOk && (value.payBasis === "ctc" || value.payBasis === "fixed") ? value.payBasis : null;
  const stipend = bounds(value.stipendMin, value.stipendMax, money);
  const stipendOk = value.stipendUnit === "INR/month" && (stipend.min !== null || stipend.max !== null);
  const foreignPay = typeof value.foreignPay === "string" && FOREIGN_PAY.test(value.foreignPay) ? value.foreignPay : null;
  const suggested = bounds(value.suggestedMin, value.suggestedMax, year);
  const suggestOk = experienceMin === null && experienceMax === null && months.min === null && months.max === null
    && value.suggestedLabel === "Naukri24x7 suggested" && suggested.min !== null && suggested.max !== null;
  return {
    experienceMonthsMin: months.min,
    experienceMonthsMax: months.max,
    payMin: payOk ? pay.min : null,
    payMax: payOk ? pay.max : null,
    payUnit: payOk ? payUnit : null,
    payBasis,
    stipendMin: stipendOk ? stipend.min : null,
    stipendMax: stipendOk ? stipend.max : null,
    stipendUnit: stipendOk ? "INR/month" : null,
    foreignPay,
    suggestedMin: suggestOk ? suggested.min : null,
    suggestedMax: suggestOk ? suggested.max : null,
    suggestedLabel: suggestOk ? "Naukri24x7 suggested" : null,
  };
}

/** One card from the API, or null when it can't be shown safely (skipped, not fatal). */
export function parseLiveCard(value: unknown): PreviewJob | null {
  if (!isRecord(value)) return null;
  const id = typeof value.slug === "string" && /^[A-Za-z0-9_-]{1,64}$/.test(value.slug) ? value.slug : null;
  const title = text(value.title, 300);
  const company = text(value.company, 200);
  if (id === null || title === null || company === null) return null;
  const domains = Array.isArray(value.domains)
    ? [...new Set(value.domains.filter((item): item is Domain => (DOMAIN_IDS as readonly unknown[]).includes(item)))]
    : [];
  if (domains.length === 0) return null;
  const placeLine = text(value.placeLine, 120);
  const locations = Array.isArray(value.locations)
    ? value.locations.map((place) => text(place, 120)).filter((place): place is string => place !== null).slice(0, 20)
    : [];
  const posted = validPostingTime(value.postedAt) ? value.postedAt : null;
  const publication = (value.postedAt == null || posted !== null) && validPublication(value.publication, posted)
    ? value.publication : undefined;
  const checked = typeof value.lastCheckedAt === "string" && value.lastCheckedAt.length <= 40
    && Number.isFinite(Date.parse(value.lastCheckedAt)) ? value.lastCheckedAt : undefined;
  const jobType: JobType = (JOB_TYPES as readonly unknown[]).includes(value.jobType) ? (value.jobType as JobType) : "not-stated";
  const fresherFriendly = value.fresherFriendly === true;
  const fresherReason = fresherFriendly ? FRESHER_REASONS.find((reason) => reason === value.fresherReason) : undefined;
  return {
    id,
    title,
    company,
    domains,
    ...(typeof value.openingCount === "number" && Number.isSafeInteger(value.openingCount) && value.openingCount > 1
      ? { openingCount: value.openingCount } : {}),
    applyUrl: "",
    postedAt: value.publication === undefined || publication ? posted : null,
    ...(publication ? { publication } : {}),
    ...(checked === undefined ? {} : { lastCheckedAt: checked }),
    locations,
    ...(placeLine ? { placeLine } : {}),
    experienceMin: year(value.experienceMin),
    experienceMax: year(value.experienceMax),
    jobType,
    fresherFriendly,
    fresherTier: value.fresherTier === "fresher" || value.fresherTier === "early_career" ? value.fresherTier : null,
    ...(fresherReason === undefined ? {} : { fresherReason }),
  };
}

export function parseLiveList(value: unknown): LiveList | null {
  if (!isRecord(value) || !Array.isArray(value.jobs) || value.jobs.length > 50) return null;
  const total = value.total;
  if (typeof total !== "number" || !Number.isInteger(total) || total < 0 || total > 10_000_000) return null;
  const cursor = (raw: unknown) => (typeof raw === "string" && CURSOR.test(raw) ? raw : null);
  const jobs: PreviewJob[] = [];
  const matches = new Map<string, BrowseMatch>();
  for (const row of value.jobs) {
    const job = parseLiveCard(row);
    if (job === null || !isRecord(row)) continue;
    jobs.push(job);
    const match = parseBrowseMatch(row.match);
    if (match) matches.set(job.id, match);
  }
  const count = value.openingTotal;
  const openingTotal = typeof count === "number" && Number.isSafeInteger(count) && count > total ? count : undefined;
  return { jobs, matches, total, ...(openingTotal ? { openingTotal } : {}), next: cursor(value.next), prev: cursor(value.prev) };
}

function parseBrowseMatch(value: unknown): BrowseMatch | null {
  if (!isRecord(value)) return null;
  const { percent, experienceUnverified, experienceOutsideRange } = value;
  const band = value.band === "Show more" ? BANDS[3] : BANDS.find(label => label === value.band);
  const experience = text(value.experience, 180);
  if (typeof percent !== "number" || !Number.isInteger(percent) || percent < 0 || percent > 100
    || !band || !experience || typeof experienceUnverified !== "boolean" || typeof experienceOutsideRange !== "boolean") return null;
  const cardInformation = text(value.cardInformation, 32) ?? undefined;
  return { percent, band, experience, experienceUnverified, experienceOutsideRange, cardInformation,
    ...(value.judgeMoved === true ? { judgeMoved: true } : {}) };
}

/** Title and company only (D-064). Any other key is refused so it cannot be rendered. */
export interface SharedPreview {
  title: string;
  company: string;
}

export function parseSharedPreview(value: unknown): SharedPreview | null {
  if (!isRecord(value)) return null;
  const keys = Object.keys(value);
  if (keys.length !== 2 || !keys.includes("title") || !keys.includes("company")) return null;
  const title = text(value.title, 300);
  const company = text(value.company, 200);
  if (title === null || company === null) return null;
  return { title, company };
}

export function parseLiveJob(value: unknown): LiveJob | null {
  const card = parseLiveCard(value);
  if (card === null || !isRecord(value)) return null;
  const openings = Array.isArray(value.openings) ? value.openings.slice(0, 10).flatMap((item: unknown) => {
    if (!isRecord(item) || !isCatalogId(item.id) || typeof item.applyUrl !== "string") return [];
    const time = validPostingTime(item.postedAt) ? item.postedAt : null;
    const publication = validPublication(item.publication, time) ? item.publication : undefined;
    return [{ id: item.id, applyUrl: item.applyUrl.slice(0, 2000),
      ...(item.careersPage === true ? { careersPage: true } : {}), publication, postedAt: publication ? time : null }];
  }) : [];
  const description = typeof value.description === "string" ? value.description.slice(0, 20_000) : "";
  return {
    ...card,
    ...(value.careersPage === true ? { careersPage: true } : {}),
    ...(openings.length ? { openings } : {}),
    ...(Array.isArray(value.openingIds) && value.openingIds.length === card.openingCount &&
        value.openingIds.every(isCatalogId) && value.openingIds.includes(card.id)
      ? { openingIds: value.openingIds } : {}),
    jobType: card.jobType ?? "not-stated",
    applyUrl: typeof value.applyUrl === "string" ? value.applyUrl.slice(0, 2000) : "",
    description,
    descriptionTruncated: value.descriptionTruncated === true,
    ...(value.workMode === "remote" || value.workMode === "hybrid" || value.workMode === "onsite"
      ? { workMode: value.workMode, workModeFromDescription: value.workModeFromDescription === true }
      : {}),
    facts: parseJobFacts(value, card.experienceMin, card.experienceMax),
  };
}

/** The API query for a validated JobQuery. Only values the API accepts are sent. */
export function apiListPath(query: JobQuery): string {
  const params = new URLSearchParams();
  if (query.text !== "") params.set("q", query.text);
  if (query.field !== "all") params.set("field", query.field);
  if (query.min !== null) params.set("ymin", String(query.min));
  if (query.max !== null) params.set("ymax", String(query.max));
  if (!query.includeUnknown) params.set("unknown", "0");
  if (query.fresher) params.set("fresher", query.fresher);
  if (query.jobType !== "all") params.set("type", query.jobType);
  if (query.after !== null) params.set("after", query.after);
  else if (query.before !== null) params.set("before", query.before);
  const search = params.toString();
  return search === "" ? "/api/jobs" : `/api/jobs?${search}`;
}

async function readJson(response: Response): Promise<unknown> {
  if (!(response.headers.get("content-type") ?? "").toLowerCase().startsWith("application/json")) return undefined;
  if (response.body === null) return undefined;
  const reader = response.body.getReader();
  const chunks: Uint8Array[] = [];
  let length = 0;
  for (;;) {
    const part = await reader.read();
    if (part.done) break;
    length += part.value.length;
    if (length > MAX_BODY) {
      await reader.cancel();
      return undefined;
    }
    chunks.push(part.value);
  }
  const bytes = new Uint8Array(length);
  let offset = 0;
  for (const chunk of chunks) {
    bytes.set(chunk, offset);
    offset += chunk.length;
  }
  try {
    return JSON.parse(new TextDecoder().decode(bytes));
  } catch {
    return undefined;
  }
}

async function call<T>(request: Request, env: AccountEnv, upstream: typeof fetch, path: string, parse: (value: unknown) => T | null, decode = readJson): Promise<Live<T>> {
  const response = await readApi(request, env, upstream, path);
  if (response === null) return { kind: "unavailable" };
  try {
    if (response.status === 401) return { kind: "signed_out" };
    if (response.status === 403) return { kind: "account_unavailable" };
    if (response.status === 409) return { kind: "prompt" };
    if (response.status === 404) return { kind: "not_found" };
    if (response.status === 429) {
      const retry = Number(response.headers.get("retry-after"));
      return { kind: "limited", retry: Number.isInteger(retry) && retry > 0 && retry <= 3600 ? retry : 60 };
    }
    if (response.status !== 200) return { kind: "unavailable" };
    const value = parse(await decode(response));
    return value === null ? { kind: "unavailable" } : { kind: "ok", value };
  } catch {
    return { kind: "unavailable" };
  } finally {
    if (response.body !== null && !response.bodyUsed) await response.body.cancel().catch(() => undefined);
  }
}

export function fetchLiveList(request: Request, env: AccountEnv, upstream: typeof fetch, query: JobQuery): Promise<Live<LiveList>> {
  return call(request, env, upstream, apiListPath(query), parseLiveList);
}

export function fetchLiveJob(request: Request, env: AccountEnv, upstream: typeof fetch, slug: string): Promise<Live<LiveJob>> {
  if (!/^[A-Za-z0-9_-]{1,64}$/.test(slug)) return Promise.resolve({ kind: "not_found" });
  const offset = openingOffset(request);
  return call(request, env, upstream, `/api/jobs/${slug}` + (offset ? "?openingOffset=" + offset : ""), parseLiveJob);
}

export function fetchSharedPreview(request: Request, env: AccountEnv, upstream: typeof fetch, slug: string): Promise<Live<SharedPreview>> {
  if (!/^[A-Za-z0-9_-]{1,64}$/.test(slug)) return Promise.resolve({ kind: "not_found" });
  return call(request, env, upstream, `/api/jobs/${slug}/preview`, parseSharedPreview);
}

export const OUTAGE_CATALOG_PATH = "/api/jobs/outage/catalog";

export function fetchOutageCatalog(request: Request, env: AccountEnv, upstream: typeof fetch, now: () => number): Promise<Live<SavedCatalog>> {
  return call(request, env, upstream, OUTAGE_CATALOG_PATH, (body) => parseOutageCatalog(body, now()), readOutageCatalog);
}

export function openingOffset(request: Request): number {
  const offset = request.headers.get("x-naukri247-opening-offset");
  return offset && /^[1-9]\d{0,6}0$/.test(offset) ? Number(offset) : 0;
}

export interface SavedChoices { hidden: Set<string>; tracked: Set<string> }

export async function fetchSavedSuppressions(request: Request, env: AccountEnv, upstream: typeof fetch): Promise<Live<SavedChoices>> {
  const result = await call(request, env, upstream, "/api/tracker/suppressed", (body) => {
    const choices = Array.isArray(body) ? { hidden: body, tracked: [] } : body;
    if (!isRecord(choices) || !Array.isArray(choices.hidden) || !choices.hidden.every(isCatalogId)
        || !Array.isArray(choices.tracked) || !choices.tracked.every(isCatalogId)) return null;
    return { hidden: new Set<string>(choices.hidden), tracked: new Set<string>(choices.tracked) };
  },
    (response) => response.headers.get("content-type")?.split(";")[0]?.trim().toLowerCase() === "application/json"
      ? readJson(response) : Promise.resolve(undefined),
  );
  return result.kind === "limited" || result.kind === "not_found" ? { kind: "unavailable" } : result;
}
