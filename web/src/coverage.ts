import { readApi, type AccountEnv } from "./accounts.ts";
import { checkedAge } from "./time.ts";

export interface Coverage {
  companyCount: number;
  activeJobs: number;
  fullTime: number;
  internships: number;
  updatedAt: string | null;
  companies: { name: string; systems: string[] }[];
  systems: { platform: string; boards: number }[];
}

export interface CoverageSnapshot {
  data: Coverage;
  fetchedAt: number;
}

export interface CoverageStore {
  get(): Promise<CoverageSnapshot | null>;
  put(value: CoverageSnapshot): Promise<void>;
}

export type CoverageView = (CoverageSnapshot & { cached: boolean }) | null;

export const COVERAGE_TTL_MS = 5 * 60_000;
const CACHE_KEY = "https://naukri247.internal/cache/coverage-v1";

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isCount(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0;
}

function isPlatform(value: unknown): value is string {
  return typeof value === "string" && /^[a-z][a-z0-9-]{0,39}$/.test(value);
}

function parseCoverage(value: unknown): Coverage | null {
  if (!isRecord(value)) return null;
  const { companyCount, activeJobs, fullTime, internships, updatedAt, companies, systems } = value;
  if (!isCount(companyCount) || !isCount(activeJobs) || !isCount(fullTime) || !isCount(internships)
      || fullTime + internships > activeJobs || !Array.isArray(companies) || companies.length !== companyCount
      || !Array.isArray(systems)
      || !(updatedAt === null || (typeof updatedAt === "string" && updatedAt.length <= 40 && Number.isFinite(Date.parse(updatedAt))))) return null;
  const systemRows: Coverage["systems"] = [];
  const platforms = new Set<string>();
  for (const row of systems) {
    if (!isRecord(row) || !isPlatform(row.platform) || !isCount(row.boards) || row.boards < 1 || platforms.has(row.platform)) return null;
    systemRows.push({ platform: row.platform, boards: row.boards });
    platforms.add(row.platform);
  }
  const companyRows: Coverage["companies"] = [];
  for (const row of companies) {
    if (!isRecord(row) || typeof row.name !== "string" || row.name.trim() === "" || row.name.length > 300 || !Array.isArray(row.systems)
        || row.systems.length === 0 || !row.systems.every((platform) => isPlatform(platform) && platforms.has(platform))) return null;
    companyRows.push({ name: row.name, systems: row.systems });
  }
  return { companyCount, activeJobs, fullTime, internships, updatedAt, companies: companyRows, systems: systemRows };
}

/** Store the projected public payload only. Worker HTML varies by theme and session. */
export function edgeCoverageStore(): CoverageStore {
  let memory: CoverageSnapshot | null = null;
  const cache = (globalThis as { caches?: { default?: Cache } }).caches?.default;
  return {
    async get() {
      try {
        const hit = await cache?.match(CACHE_KEY);
        if (hit) {
          const value = await hit.json() as { data?: unknown; fetchedAt?: unknown };
          const data = parseCoverage(value.data);
          if (data && typeof value.fetchedAt === "number" && Number.isFinite(new Date(value.fetchedAt).getTime())
              && (!memory || value.fetchedAt >= memory.fetchedAt)) return { data, fetchedAt: value.fetchedAt };
        }
      } catch { /* The isolate may still have a last good copy. */ }
      return memory;
    },
    async put(value) {
      memory = value;
      try {
        // Retain the last good copy for outages. The freshness and IST cutoff are checked on reads.
        await cache?.put(CACHE_KEY, Response.json(value, { headers: { "cache-control": "public, max-age=86400" } }));
      } catch { /* The in-memory copy is still usable. */ }
    },
  };
}

async function fetchCoverage(request: Request, env: AccountEnv, upstream: typeof fetch): Promise<Coverage | null> {
  const response = await readApi(request, env, upstream, "/api/coverage", 2500);
  if (response === null) return null;
  try {
    if (response.status !== 200 || !(response.headers.get("content-type") ?? "").toLowerCase().startsWith("application/json")) return null;
    const body = await response.text();
    return body.length <= 1_000_000 ? parseCoverage(JSON.parse(body)) : null;
  } catch {
    return null;
  } finally {
    if (response.body !== null && !response.bodyUsed) await response.body.cancel().catch(() => undefined);
  }
}

export async function publicCoverage(
  request: Request, env: AccountEnv, upstream: typeof fetch, store: CoverageStore, now: number,
): Promise<CoverageView> {
  let saved = await store.get().catch(() => null);
  // At IST midnight previously counted jobs can age out of the published view.
  if (saved && checkedAge(new Date(saved.fetchedAt).toISOString(), now) !== 0) saved = null;
  if (saved && now - saved.fetchedAt < COVERAGE_TTL_MS) return { ...saved, cached: false };
  const data = await fetchCoverage(request, env, upstream);
  if (!data) return saved ? { ...saved, cached: true } : null;
  const fresh = { data, fetchedAt: now };
  await store.put(fresh).catch(() => {});
  return { ...fresh, cached: false };
}
