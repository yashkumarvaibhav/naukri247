import { checkedAge } from "./time.ts";
import { readApi } from "./accounts.ts";
import type { AccountEnv } from "./accounts.ts";

/** Aggregate totals from GET /api/stats (D-069). No job data. */
export interface LiveStats {
  jobs: number;
  companies: number;
  internships: number;
  fullTime: number;
  updatedAt: string | null;
}

/** What the landing page shows: live or last-known API numbers, or the packaged snapshot's own. */
export type HomeStats =
  | { kind: "live" | "cached"; stats: LiveStats; fetchedAt: number }
  | { kind: "snapshot" };

export interface CachedStats {
  stats: LiveStats;
  fetchedAt: number;
}

export interface StatsStore {
  get(): Promise<CachedStats | null>;
  put(value: CachedStats): Promise<void>;
}

/** Fresh for about ten minutes at the edge; older numbers are still kept as the API-down fallback. */
export const STATS_TTL_MS = 10 * 60 * 1000;
const MAX_BODY = 4096;

function count(value: unknown): number | null {
  return typeof value === "number" && Number.isInteger(value) && value >= 0 && value <= 10_000_000 ? value : null;
}

export function parseStats(value: unknown): LiveStats | null {
  if (typeof value !== "object" || value === null || Array.isArray(value)) return null;
  const raw = value as Record<string, unknown>;
  const jobs = count(raw.jobs);
  const companies = count(raw.companies);
  const internships = count(raw.internships);
  const fullTime = count(raw.fullTime);
  if (jobs === null || companies === null || internships === null || fullTime === null) return null;
  const at = raw.updatedAt;
  const updatedAt = typeof at === "string" && at.length <= 40 && !Number.isNaN(Date.parse(at)) ? at : null;
  return { jobs, companies, internships, fullTime, updatedAt };
}

/** One in-memory copy per Worker instance; used when the Cache API is missing (tests, local). */
export function memoryStatsStore(): StatsStore {
  let held: CachedStats | null = null;
  return { get: async () => held, put: async (value) => { held = value; } };
}

// Older Worker releases counted listings without confirmation evidence.
const CACHE_URL = "https://naukri247.internal/cache/home-stats-confirmed";

/** The edge cache (Cache API, per data centre), falling back to memory when unavailable. */
export function edgeStatsStore(): StatsStore {
  const memory = memoryStatsStore();
  const cache = (globalThis as { caches?: { default?: Cache } }).caches?.default;
  if (!cache) return memory;
  return {
    async get() {
      try {
        const hit = await cache.match(CACHE_URL);
        if (hit) {
          const body = (await hit.json()) as { stats?: unknown; fetchedAt?: unknown };
          const stats = parseStats(body.stats);
          if (stats && typeof body.fetchedAt === "number" && Number.isFinite(new Date(body.fetchedAt).getTime())) return { stats, fetchedAt: body.fetchedAt };
        }
      } catch { /* fall through to memory */ }
      return memory.get();
    },
    async put(value) {
      await memory.put(value);
      try {
        await cache.put(CACHE_URL, new Response(JSON.stringify(value), { headers: { "content-type": "application/json", "cache-control": "public, max-age=86400" } }));
      } catch { /* memory copy still works */ }
    },
  };
}

async function fetchStats(request: Request, env: AccountEnv, upstream: typeof fetch): Promise<LiveStats | null> {
  const response = await readApi(request, env, upstream, "/api/stats", 2500);
  if (response === null) return null;
  try {
    if (response.status !== 200 || !(response.headers.get("content-type") ?? "").toLowerCase().startsWith("application/json")) return null;
    const text = await response.text();
    if (text.length > MAX_BODY) return null;
    return parseStats(JSON.parse(text));
  } catch {
    return null;
  } finally {
    if (response.body !== null && !response.bodyUsed) await response.body.cancel().catch(() => undefined);
  }
}

/** Live numbers (cached ~10 minutes), else the last cached ones, else the packaged snapshot. Never throws. */
export async function homeStats(request: Request, env: AccountEnv, upstream: typeof fetch, store: StatsStore, now: number): Promise<HomeStats> {
  let cached: CachedStats | null = null;
  try { cached = await store.get(); } catch { cached = null; }
  if (cached && checkedAge(new Date(cached.fetchedAt).toISOString(), now) !== 0) cached = null;
  if (cached && now - cached.fetchedAt < STATS_TTL_MS) return { kind: "live", stats: cached.stats, fetchedAt: cached.fetchedAt };
  const fresh = await fetchStats(request, env, upstream);
  if (fresh) {
    try { await store.put({ stats: fresh, fetchedAt: now }); } catch { /* showing it is enough */ }
    return { kind: "live", stats: fresh, fetchedAt: now };
  }
  if (cached) return { kind: "cached", stats: cached.stats, fetchedAt: cached.fetchedAt };
  return { kind: "snapshot" };
}
