import { validPostingTime, validPublication } from "./publication.ts";
import { checkedAge } from "./time.ts";
import type { Domain, LastFullCrawl, PreviewJob, PreviewSnapshot, SnapshotMeta } from "./types.ts";

export class SnapshotError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "SnapshotError";
  }
}

export type LoadedPreview =
  | { ok: true; snapshot: PreviewSnapshot; meta: SnapshotMeta }
  | { ok: false };

const TOP_KEYS = ["schemaVersion", "exportedAt", "lastFullCrawl", "jobs"] as const;
const CRAWL_KEYS = ["finishedAt", "boardsOk", "boardsFailed", "boardsNotModified"] as const;
const JOB_KEYS = [
  "id",
  "title",
  "company",
  "domains",
  "applyUrl",
  "postedAt",
  "locations",
  "experienceMin",
  "experienceMax",
] as const;
const JOB_KEYS_WITH_CHECK = [...JOB_KEYS, "lastCheckedAt"];
const META_KEYS = ["sha256", "jobCount", "schemaVersion", "sourceName"] as const;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function exactKeys(value: Record<string, unknown>, allowed: readonly string[]): boolean {
  const keys = Object.keys(value);
  return keys.length === allowed.length && allowed.every((key) => Object.hasOwn(value, key));
}

function isTimestamp(value: unknown): value is string {
  return typeof value === "string" && value.length <= 40 && !Number.isNaN(Date.parse(value));
}

function isCount(value: unknown): value is number {
  return typeof value === "number" && Number.isInteger(value) && value >= 0 && value <= 1_000_000;
}

function isYear(value: unknown): value is number | null {
  return value === null || (typeof value === "number" && Number.isInteger(value) && value >= 0 && value <= 60);
}

function parseCrawl(value: unknown): LastFullCrawl {
  if (!isRecord(value) || !exactKeys(value, CRAWL_KEYS)) {
    throw new SnapshotError("lastFullCrawl must contain only the crawl summary fields");
  }
  if (!isTimestamp(value.finishedAt) || !isCount(value.boardsOk) || !isCount(value.boardsFailed) || !isCount(value.boardsNotModified)) {
    throw new SnapshotError("lastFullCrawl has a field that is not a timestamp or a count");
  }
  return {
    finishedAt: value.finishedAt,
    boardsOk: value.boardsOk,
    boardsFailed: value.boardsFailed,
    boardsNotModified: value.boardsNotModified,
  };
}

function parseDomains(value: unknown, index: number): Domain[] {
  if (!Array.isArray(value) || value.length < 1 || value.length > 2) {
    throw new SnapshotError(`jobs[${index}] needs one or two domains`);
  }
  const domains: Domain[] = [];
  for (const item of value) {
    if (item !== "software_it" && item !== "hardware_electronics") {
      throw new SnapshotError(`jobs[${index}] has a domain this preview does not use`);
    }
    if (domains.includes(item)) throw new SnapshotError(`jobs[${index}] repeats a domain`);
    domains.push(item);
  }
  return domains;
}

function parseJob(value: unknown, index: number, privateCatalog = false): PreviewJob {
  let placeLine: string | undefined;
  if (privateCatalog && isRecord(value) && Object.hasOwn(value, "placeLine")) {
    if (typeof value.placeLine !== "string" || !value.placeLine.trim() || value.placeLine.length > 120)
      throw new SnapshotError("Invalid place line");
    const { placeLine: line, ...rest } = value;
    placeLine = line;
    value = rest;
  }
  if (!isRecord(value) || !(exactKeys(value, JOB_KEYS_WITH_CHECK) ||
      exactKeys(value, [...JOB_KEYS_WITH_CHECK, "publication"]) ||
      (privateCatalog && exactKeys(value, [...JOB_KEYS_WITH_CHECK, "publication", "group", "openingRank"])) ||
      (!privateCatalog && (exactKeys(value, JOB_KEYS) || exactKeys(value, [...JOB_KEYS, "publication"]))))) {
    throw new SnapshotError(`jobs[${index}] has unexpected or missing fields`);
  }
  if (typeof value.id !== "string" || !/^[A-Za-z0-9_-]{1,64}$/.test(value.id)) {
    throw new SnapshotError(`jobs[${index}] has an id this preview cannot link`);
  }
  if (typeof value.title !== "string" || value.title.trim() === "" || value.title.length > 300) {
    throw new SnapshotError(`jobs[${index}] needs a title`);
  }
  if (typeof value.company !== "string" || value.company.trim() === "" || value.company.length > 200) {
    throw new SnapshotError(`jobs[${index}] needs a company`);
  }
  if (typeof value.applyUrl !== "string" || value.applyUrl.length > 2000) {
    throw new SnapshotError(`jobs[${index}] needs an apply URL string`);
  }
  if (value.postedAt !== null && !validPostingTime(value.postedAt)) {
    throw new SnapshotError(`jobs[${index}] has a posted time this preview cannot read`);
  }
  if (!Array.isArray(value.locations) || value.locations.length > 20) {
    throw new SnapshotError(`jobs[${index}] has a location list this preview cannot read`);
  }
  const locations: string[] = [];
  for (const place of value.locations) {
    if (typeof place !== "string" || place.trim() === "" || place.length > 120) {
      throw new SnapshotError(`jobs[${index}] has a location this preview cannot read`);
    }
    locations.push(place);
  }
  if (!isYear(value.experienceMin) || !isYear(value.experienceMax)) {
    throw new SnapshotError(`jobs[${index}] has an experience bound this preview cannot read`);
  }
  const publication = value.publication;
  if ("publication" in value && !validPublication(publication, value.postedAt)) {
    throw new SnapshotError("invalid publication evidence");
  }
  const checked = privateCatalog && value.lastCheckedAt === null ? undefined : value.lastCheckedAt;
  if (checked !== undefined && !isTimestamp(checked)) {
    throw new SnapshotError(`jobs[${index}] has a last-checked time this preview cannot read`);
  }
  const group = value.group;
  const rank = value.openingRank;
  if (("group" in value || "openingRank" in value) &&
      (!isCatalogId(group) || typeof rank !== "number" || !Number.isSafeInteger(rank) || rank < 1))
    throw new SnapshotError("invalid opening membership");
  return {
    ...(typeof group === "string" && typeof rank === "number" ? { group, openingRank: rank } : {}),
    ...(checked === undefined ? {} : { lastCheckedAt: checked }),
    id: value.id,
    title: value.title,
    company: value.company,
    domains: parseDomains(value.domains, index),
    applyUrl: value.applyUrl,
    postedAt: value.postedAt,
    ...(validPublication(publication) ? { publication } : {}),
    locations,
    ...(placeLine ? { placeLine } : {}),
    experienceMin: value.experienceMin,
    experienceMax: value.experienceMax,
  };
}

export function parseSnapshot(value: unknown): PreviewSnapshot {
  if (!isRecord(value) || !exactKeys(value, TOP_KEYS)) {
    throw new SnapshotError("snapshot must contain only schemaVersion, exportedAt, lastFullCrawl, and jobs");
  }
  if (value.schemaVersion !== 1) throw new SnapshotError("snapshot schemaVersion must be 1");
  if (!isTimestamp(value.exportedAt)) throw new SnapshotError("snapshot exportedAt must be a timestamp");
  if (!Array.isArray(value.jobs) || value.jobs.length > 100_000) {
    throw new SnapshotError("snapshot jobs must be a list");
  }
  const seen = new Set<string>();
  const jobs: PreviewJob[] = [];
  for (let index = 0; index < value.jobs.length; index += 1) {
    const job = parseJob(value.jobs[index], index);
    if (seen.has(job.id)) throw new SnapshotError(`jobs[${index}] repeats an id`);
    seen.add(job.id);
    jobs.push(job);
  }
  return {
    schemaVersion: 1,
    exportedAt: value.exportedAt,
    lastFullCrawl: parseCrawl(value.lastFullCrawl),
    jobs,
  };
}

export function parseMeta(value: unknown): SnapshotMeta {
  if (!isRecord(value) || !exactKeys(value, META_KEYS)) {
    throw new SnapshotError("snapshot meta must contain only sha256, jobCount, schemaVersion, and sourceName");
  }
  if (typeof value.sha256 !== "string" || !/^[a-f0-9]{64}$/.test(value.sha256)) {
    throw new SnapshotError("snapshot meta sha256 is not a hex digest");
  }
  if (!isCount(value.jobCount)) throw new SnapshotError("snapshot meta jobCount is not a count");
  if (value.schemaVersion !== 1) throw new SnapshotError("snapshot meta schemaVersion must be 1");
  if (typeof value.sourceName !== "string" || !/^[A-Za-z0-9._-]{1,120}$/.test(value.sourceName)) {
    throw new SnapshotError("snapshot meta sourceName is not a file name");
  }
  return {
    sha256: value.sha256,
    jobCount: value.jobCount,
    schemaVersion: 1,
    sourceName: value.sourceName,
  };
}

export function loadPreview(snapshot: unknown, meta: unknown): LoadedPreview {
  try {
    const parsed = parseSnapshot(snapshot);
    const parsedMeta = parseMeta(meta);
    if (parsedMeta.schemaVersion !== parsed.schemaVersion || parsedMeta.jobCount !== parsed.jobs.length) {
      return { ok: false };
    }
    return { ok: true, snapshot: parsed, meta: parsedMeta };
  } catch {
    return { ok: false };
  }
}

/** Saved jobs carry no hiring system, so they keep the shorter seven-day window. */
export function visibleSavedJobs(snapshot: { jobs: PreviewJob[] }, now: number): PreviewJob[] {
  return snapshot.jobs.filter((job) => checkedAge(job.lastCheckedAt, now) <= 7);
}

export interface SavedCatalog {
  partial?: boolean;
  exportedAt: string;
  jobs: PreviewJob[];
}

const CATALOG_KEYS = ["schemaVersion", "exportedAt", "refreshedAt", "jobCount", "jobs"];
const MAX_CATALOG_JOBS = 20_000;
const MAX_CATALOG_BYTES = 8 * 1024 * 1024;

// Files use UTC and may carry PostgreSQL microseconds or JVM nanoseconds. Normalize to the
// same sortable form, validating the calendar date before comparing sub-millisecond times.
function utcOrder(value: unknown): string {
  if (typeof value !== "string") throw new SnapshotError("invalid catalog timestamp");
  const match = /^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?Z$/.exec(value);
  const stamp = Date.parse(value);
  if (!match || value.startsWith("0000") || !Number.isFinite(stamp) ||
      new Date(stamp).toISOString().slice(0, 19) !== match[1]) throw new SnapshotError("invalid catalog timestamp");
  return match[1] + "." + (match[2] ?? "").padEnd(9, "0");
}

export function isCatalogId(value: unknown): value is string {
  return typeof value === "string" && /^[1-9]\d{0,18}$/.test(value) &&
    (value.length < 19 || value <= "9223372036854775807");
}

export function parseOutageCatalog(value: unknown, now: number): SavedCatalog {
  if (!isRecord(value) || !(exactKeys(value, CATALOG_KEYS) ||
      (value.partial === true && exactKeys(value, [...CATALOG_KEYS, "partial"]))) || value.schemaVersion !== 1 ||
      !Array.isArray(value.jobs) || value.jobs.length > MAX_CATALOG_JOBS || value.jobCount !== value.jobs.length)
    throw new SnapshotError("invalid outage catalog envelope");
  const exportedAt = value.exportedAt;
  if (typeof exportedAt !== "string") throw new SnapshotError("invalid export timestamp");
  const exported = utcOrder(exportedAt);
  if (utcOrder(value.refreshedAt) > exported || exported > utcOrder(new Date(now).toISOString()))
    throw new SnapshotError("invalid catalog timestamp order");
  const seen = new Set<string>();
  const jobs = value.jobs.map((item, index) => {
    const job = parseJob(item, index, true);
    if (!isCatalogId(job.id) || seen.has(job.id) ||
        (job.lastCheckedAt !== undefined && utcOrder(job.lastCheckedAt) > exported))
      throw new SnapshotError("invalid catalog row");
    if (job.postedAt !== null) utcOrder(job.postedAt);
    seen.add(job.id);
    return job;
  });
  return { exportedAt, jobs, ...(value.partial === true ? { partial: true } : {}) };
}

/** Only fully received, bounded and digest-verified bytes are passed to the schema parser. */
export async function readOutageCatalog(response: Response): Promise<unknown> {
  const sha = response.headers.get("X-Naukri247-Snapshot-SHA256");
  if (!sha || !/^[a-f0-9]{64}$/.test(sha) || !response.body ||
      !(response.headers.get("content-type") ?? "").toLowerCase().startsWith("application/json"))
    return undefined;
  // Fetch may decode compression while leaving the wire length in the response headers.
  const encoding = response.headers.get("content-encoding");
  const declared = encoding && encoding.toLowerCase() !== "identity" ? null : response.headers.get("content-length");
  const length = declared === null ? MAX_CATALOG_BYTES : Number(declared);
  if (!Number.isInteger(length) || length <= 0 || length > MAX_CATALOG_BYTES) return undefined;
  const bytes = new Uint8Array(length);
  const reader = response.body.getReader();
  let received = 0;
  try {
    for (;;) {
      const part = await reader.read();
      if (part.done) break;
      if (received + part.value.byteLength > length) return undefined;
      bytes.set(part.value, received);
      received += part.value.byteLength;
    }
  } finally {
    await reader.cancel().catch(() => undefined);
  }
  if (declared !== null && received !== length) return undefined;
  const payload = bytes.subarray(0, received);
  const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", payload));
  if (Array.from(digest, (byte) => byte.toString(16).padStart(2, "0")).join("") !== sha) return undefined;
  return JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(payload));
}
