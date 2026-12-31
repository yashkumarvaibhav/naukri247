import { validPostingTime, validPublication } from "./publication.ts";
import { JOB_TYPES } from "./types.ts";
import type { Field, JobQuery, JobType, PreviewJob, QueryResult, TypeFilter } from "./types.ts";

export const PAGE_SIZE = 20;

const FIELD_ALIASES: Record<string, Field> = {
  all: "all",
  software_it: "software_it",
  "software-it": "software_it",
  cse: "software_it",
  "cse-it": "software_it",
  cse_it: "software_it",
  hardware_electronics: "hardware_electronics",
  ece: "hardware_electronics",
  "chips-electronics": "hardware_electronics",
};

function parseYear(raw: string | null): { kind: "empty" } | { kind: "ok"; value: number; raw: string } | { kind: "bad"; raw: string } {
  if (raw === null) return { kind: "empty" };
  const trimmed = raw.trim();
  if (trimmed === "") return { kind: "empty" };
  const shown = trimmed.slice(0, 16);
  if (!/^(?:0|[1-9]\d?)$/.test(trimmed)) return { kind: "bad", raw: shown };
  const value = Number(trimmed);
  if (value > 60) return { kind: "bad", raw: shown };
  return { kind: "ok", value, raw: String(value) };
}

const CURSOR = /^-?\d{1,17}_\d{1,18}$/;

function parseCursor(raw: string | null): string | null {
  return raw !== null && CURSOR.test(raw) ? raw : null;
}

function parseType(raw: string | null): { type: TypeFilter; unrecognized: boolean } {
  const value = (raw ?? "").trim().toLowerCase();
  if (value === "" || value === "all") return { type: "all", unrecognized: false };
  const aliased = value === "fulltime" || value === "full_time" ? "full-time" : value;
  return (JOB_TYPES as readonly string[]).includes(aliased)
    ? { type: aliased as JobType, unrecognized: false }
    : { type: "all", unrecognized: true };
}

function parsePage(raw: string | null): number {
  if (raw === null || raw === "") return 1;
  if (!/^[1-9]\d{0,4}$/.test(raw)) return 1;
  return Number(raw);
}

export function parseJobQuery(url: URL): JobQuery {
  const fieldRaw = (url.searchParams.get("field") ?? "").trim().toLowerCase();
  const aliased = fieldRaw === "" ? "all" : FIELD_ALIASES[fieldRaw];
  const field: Field = aliased ?? "all";
  const minParsed = parseYear(url.searchParams.get("ymin"));
  const maxParsed = parseYear(url.searchParams.get("ymax"));
  const yearsInvalid = minParsed.kind === "bad" || maxParsed.kind === "bad";
  const min = minParsed.kind === "ok" ? minParsed.value : null;
  const max = maxParsed.kind === "ok" ? maxParsed.value : null;
  const unknownValues = url.searchParams.getAll("unknown");
  const firstUnknown = unknownValues[0];
  const type = parseType(url.searchParams.get("type"));
  const after = parseCursor(url.searchParams.get("after"));
  const before = after === null ? parseCursor(url.searchParams.get("before")) : null;
  return {
    text: (url.searchParams.get("q") ?? "").trim().slice(0, 200),
    field,
    unrecognizedField: fieldRaw !== "" && aliased === undefined,
    min,
    max,
    minRaw: minParsed.kind === "empty" ? "" : minParsed.raw,
    maxRaw: maxParsed.kind === "empty" ? "" : maxParsed.raw,
    includeUnknown: firstUnknown === undefined ? true : firstUnknown !== "0",
    fresher: url.searchParams.get("fresher") === "early" ? "early" : url.searchParams.get("fresher") === "1" ? "1" : false,
    jobType: type.type,
    unrecognizedType: type.unrecognized,
    after,
    before,
    page: parsePage(url.searchParams.get("page")),
    yearsInvalid,
    orderInvalid: !yearsInvalid && min !== null && max !== null && min > max,
  };
}

export function jobsHref(query: JobQuery, patch: Partial<JobQuery> = {}): string {
  const next: JobQuery = { ...query, ...patch };
  // A filter change or "first page" link starts the live list again from the newest job.
  if (next.page <= 1 && patch.after === undefined && patch.before === undefined) {
    next.after = null;
    next.before = null;
  }
  const params = new URLSearchParams();
  if (next.text !== "") params.set("q", next.text);
  if (next.field !== "all") params.set("field", next.field);
  if (next.min !== null && !next.yearsInvalid) params.set("ymin", String(next.min));
  if (next.max !== null && !next.yearsInvalid) params.set("ymax", String(next.max));
  if (!next.includeUnknown) params.set("unknown", "0");
  if (next.fresher) params.set("fresher", next.fresher);
  if (next.jobType !== "all") params.set("type", next.jobType);
  if (next.after !== null) params.set("after", next.after);
  else if (next.before !== null) params.set("before", next.before);
  if (next.page > 1) params.set("page", String(next.page));
  const search = params.toString();
  return search === "" ? "/jobs" : `/jobs?${search}`;
}

// Compare UTC timestamps without dropping PostgreSQL microseconds. Period prefixes
// sort below more specific evidence from the same period, as in Publication.ORDER.
function evidenceKey(job: PreviewJob): string {
  // A ten-field row can retain an edit clock. Rank only evidence that agrees
  // with the nullable saved timestamp, using the same checks as the label.
  const postedAt = job.postedAt ?? null;
  if ((postedAt !== null && !validPostingTime(postedAt)) || !validPublication(job.publication, postedAt)) return "";
  if (postedAt === null) return "0" + job.publication.value;
  // Normalize the whole second only. Date would truncate an offset instant's
  // fractional part to milliseconds before comparing it with a UTC timestamp.
  const second = postedAt.endsWith("Z") ? postedAt.slice(0, 19)
    : new Date(postedAt).toISOString().slice(0, 19);
  const fraction = /\.(\d+)/.exec(postedAt)?.[1] ?? "";
  return "1" + second + "." + fraction.padEnd(9, "0");
}

export function compareJobs(a: PreviewJob, b: PreviewJob): number {
  return compareOrder(a, b, evidenceKey(a), evidenceKey(b));
}

function compareOrder(a: PreviewJob, b: PreviewJob, left: string, right: string): number {
  if (left !== right) return left < right ? 1 : -1;
  if (a.id === b.id) return 0;
  if (/^\d+$/.test(a.id) && /^\d+$/.test(b.id))
    return b.id.length - a.id.length || (a.id < b.id ? 1 : -1);
  return a.id < b.id ? -1 : 1;
}

function matchesText(job: PreviewJob, text: string): boolean {
  const terms = text.toLowerCase().split(/\s+/).filter((term) => term.length > 0);
  if (terms.length === 0) return true;
  const haystack = `${job.title}\n${job.company}\n${job.locations.join("\n")}`.toLowerCase();
  return terms.every((term) => haystack.includes(term));
}

function matchesExperience(job: PreviewJob, query: JobQuery): boolean {
  const unknown = job.experienceMin === null && job.experienceMax === null;
  if (unknown) return query.includeUnknown;
  const numeric = query.min !== null || query.max !== null;
  if (!numeric) return true;
  if (job.experienceMin !== null && job.experienceMax !== null && job.experienceMin > job.experienceMax) {
    return false;
  }
  const low = job.experienceMin ?? Number.NEGATIVE_INFINITY;
  const high = job.experienceMax ?? Number.POSITIVE_INFINITY;
  const wantLow = query.min ?? Number.NEGATIVE_INFINITY;
  const wantHigh = query.max ?? Number.POSITIVE_INFINITY;
  return low <= wantHigh && wantLow <= high;
}

function matches(job: PreviewJob, query: JobQuery): boolean {
  if (query.field !== "all" && !job.domains.includes(query.field)) return false;
  if (!matchesText(job, query.text)) return false;
  return matchesExperience(job, query);
}

export function queryJobs(jobs: readonly PreviewJob[], query: JobQuery, pageSize = PAGE_SIZE, tracked: ReadonlySet<string> = new Set()): QueryResult {
  if (query.yearsInvalid) return { total: 0, page: 1, pageCount: 1, jobs: [], problem: "years" };
  if (query.orderInvalid) return { total: 0, page: 1, pageCount: 1, jobs: [], problem: "order" };
  // Validate each matching row once, even when sorting the full saved catalog.
  const matched = jobs.filter((job) => matches(job, query)).map(job => ({ job, key: evidenceKey(job) }));
  const groups = new Map<string, { chosen: PreviewJob; count: number }>();
  for (const { job } of matched) {
    if (!job.group) continue;
    const group = groups.get(job.group);
    if (!group) groups.set(job.group, { chosen: job, count: 1 });
    else {
      group.count++;
      const prefer = Number(tracked.has(job.id)) - Number(tracked.has(group.chosen.id));
      if (prefer > 0 || (prefer === 0 && job.openingRank! < group.chosen.openingRank!)) group.chosen = job;
    }
  }
  const cards = matched.filter(({ job }) => !job.group || groups.get(job.group)?.chosen === job);
  cards.sort((a, b) => compareOrder(a.job, b.job, a.key, b.key));
  const pageCount = Math.max(1, Math.ceil(cards.length / pageSize));
  const start = (query.page - 1) * pageSize;
  const pageJobs = cards.slice(start, start + pageSize).map(({ job }) => {
    const count = job.group && groups.get(job.group)?.count;
    return count && count > 1 ? { ...job, openingCount: count } : job;
  });
  return { total: cards.length, ...(cards.length < matched.length ? { openingTotal: matched.length } : {}), page: query.page, pageCount, jobs: pageJobs, problem: "none" };
}

export function emptyQuery(patch: Partial<JobQuery> = {}): JobQuery {
  return {
    text: "",
    field: "all",
    unrecognizedField: false,
    min: null,
    max: null,
    minRaw: "",
    maxRaw: "",
    includeUnknown: true,
    fresher: false,
    jobType: "all",
    unrecognizedType: false,
    after: null,
    before: null,
    page: 1,
    yearsInvalid: false,
    orderInvalid: false,
    ...patch,
  };
}
