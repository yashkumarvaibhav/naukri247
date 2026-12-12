import { checkedAge } from "./time.ts";
import { readApi } from "./accounts.ts";
import type { AccountEnv } from "./accounts.ts";

/** Aggregate totals from GET /api/stats (D-069, LJ-8). No job data. */
export interface LiveStats {
  jobs: number;
  companies: number;
  internships: number;
  fullTime: number;
  updatedAt: string | null;
  activityAt: string | null;
  liveUntil: string | null;
  /** "current" when the API sent the activity keys, including nulls. "legacy" when those keys are absent. */
  telemetry: "current" | "legacy";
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

/** Short enough that a visible homepage sees a lease start or finish within about a minute. */
export const STATS_TTL_MS = 15 * 1000;
const MAX_BODY = 4096;
const CATALOG_POLL_MS = 30_000;
const CATALOG_GAP_MS = 20_000;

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
  const updatedAt = stamp(raw.updatedAt);
  const current = Object.prototype.hasOwnProperty.call(raw, "activityAt") || Object.prototype.hasOwnProperty.call(raw, "liveUntil");
  return {
    jobs, companies, internships, fullTime, updatedAt,
    activityAt: current ? stamp(raw.activityAt) : null,
    liveUntil: current ? stamp(raw.liveUntil) : null,
    telemetry: current ? "current" : "legacy",
  };
}

/** The cache stores the normalized object, which always has the activity keys. Trust the telemetry it saved. */
function storedTelemetry(value: unknown): LiveStats["telemetry"] | null {
  if (typeof value !== "object" || value === null || Array.isArray(value)) return null;
  const telemetry = (value as { telemetry?: unknown }).telemetry;
  return telemetry === "legacy" || telemetry === "current" ? telemetry : null;
}

function stamp(value: unknown): string | null {
  return typeof value === "string" && value.length <= 40 && !Number.isNaN(Date.parse(value)) ? value : null;
}

/** A cached future lease must not keep the badge on after its timestamp. */
export function shownStats(stats: LiveStats, now: number): LiveStats {
  if (stats.liveUntil !== null && Date.parse(stats.liveUntil) > now) return stats;
  if (stats.liveUntil === null) return stats;
  return { ...stats, liveUntil: null };
}

/** One in-memory copy per Worker instance; used when the Cache API is missing (tests, local). */
export function memoryStatsStore(): StatsStore {
  let held: CachedStats | null = null;
  return { get: async () => held, put: async (value) => { held = value; } };
}

// Older keys (home-stats-catalog, home-stats-confirmed) are left unread.
const CACHE_URL = "https://naukri247.internal/cache/home-stats-activity";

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
          const telemetry = storedTelemetry(body.stats);
          if (stats && telemetry) stats.telemetry = telemetry;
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

/** Live numbers (cached ~15 seconds), else the last cached ones, else the packaged snapshot. Never throws. */
export async function homeStats(request: Request, env: AccountEnv, upstream: typeof fetch, store: StatsStore, now: number): Promise<HomeStats> {
  let cached: CachedStats | null = null;
  try { cached = await store.get(); } catch { cached = null; }
  if (cached && checkedAge(new Date(cached.fetchedAt).toISOString(), now) !== 0) cached = null;
  if (cached && now - cached.fetchedAt < STATS_TTL_MS) return { kind: "live", stats: shownStats(cached.stats, now), fetchedAt: cached.fetchedAt };
  const fresh = await fetchStats(request, env, upstream);
  if (fresh) {
    try { await store.put({ stats: fresh, fetchedAt: now }); } catch { /* showing it is enough */ }
    return { kind: "live", stats: shownStats(fresh, now), fetchedAt: now };
  }
  if (cached) return { kind: "cached", stats: shownStats(cached.stats, now), fetchedAt: cached.fetchedAt };
  return { kind: "snapshot" };
}

/** Same-origin aggregate refresh. Counts, timestamps and status only. */
export async function catalogResponse(request: Request, env: AccountEnv, upstream: typeof fetch, store: StatsStore, now: number): Promise<Response> {
  const headers = { "content-type": "application/json; charset=utf-8", "cache-control": "private, no-store", "x-content-type-options": "nosniff", "x-robots-tag": "noindex" };
  const stats = await homeStats(request, env, upstream, store, now);
  if (stats.kind === "snapshot") return new Response(JSON.stringify({ unavailable: true }), { status: 200, headers });
  const body = {
    jobs: stats.stats.jobs,
    companies: stats.stats.companies,
    internships: stats.stats.internships,
    fullTime: stats.stats.fullTime,
    activityAt: stats.stats.activityAt,
    liveUntil: stats.stats.liveUntil,
    updatedAt: stats.stats.updatedAt,
    telemetry: stats.stats.telemetry,
    cached: stats.kind === "cached",
  };
  return new Response(JSON.stringify(body), { status: 200, headers });
}

/** Visible-tab refresh. No aria-live. The lease timestamp clears the badge without another fetch. */
export const CATALOG_REFRESH_SCRIPT = `(function(){
  var root=document.querySelector("[data-catalog-refresh]");
  if(!root)return;
  var status=root.querySelector("[data-catalog-status]");
  var statusText=(status&&status.querySelector("[data-catalog-status-text]"))||status;
  var label=root.querySelector("[data-catalog-jobs-label]");
  var companiesLine=root.querySelector("[data-catalog-companies]");
  var counts=root.querySelectorAll("strong");
  var jobsCount=root.querySelector("[data-catalog-jobs-count]")||counts[0];
  var companiesCount=root.querySelector("[data-catalog-companies-count]")||counts[1];
  var gap=${CATALOG_GAP_MS}, every=${CATALOG_POLL_MS}, last=0, flip=0;
  var fmt=new Intl.NumberFormat("en-IN");
  function ago(iso,now){
    var then=Date.parse(iso);
    if(Number.isNaN(then))return "a while ago";
    var minutes=Math.max(0,Math.floor((now-then)/60000));
    if(minutes<1)return "just now";
    if(minutes<60)return minutes===1?"1 minute ago":minutes+" minutes ago";
    var hours=Math.floor(minutes/60);
    if(hours<24)return hours===1?"1 hour ago":hours+" hours ago";
    var days=Math.floor(hours/24);
    return days===1?"1 day ago":days+" days ago";
  }
  function line(data,now){
    var telemetry=data.telemetry==="current"?"current":"legacy";
    var live=typeof data.liveUntil==="string"?Date.parse(data.liveUntil):NaN;
    if(telemetry==="current"&&live>now)return "Live · scanning employers";
    if(telemetry==="current"){
      var activity=typeof data.activityAt==="string"?data.activityAt:"";
      if(activity&&!Number.isNaN(Date.parse(activity)))return (data.cached?"Last known numbers, last catalog activity ":"Last catalog activity ")+ago(activity,now);
      return data.cached?"Last known numbers":"Catalog activity is temporarily unavailable";
    }
    var updated=typeof data.updatedAt==="string"?data.updatedAt:"";
    if(updated&&!Number.isNaN(Date.parse(updated)))return (data.cached?"Last known numbers, updated ":"Updated ")+ago(updated,now);
    return data.cached?"Last known numbers":"";
  }
  function whole(n){return typeof n==="number"&&n>=0&&n<=10000000&&Math.floor(n)===n;}
  function setStatus(text){
    if(!status||!statusText)return;
    if(statusText.textContent!==text)statusText.textContent=text;
    status.hidden=text==="";
    status.classList.toggle("is-live",text==="Live · scanning employers");
  }
  function paint(data){
    if(!data||data.unavailable)return;
    if(whole(data.jobs)&&jobsCount){
      var jobs=fmt.format(data.jobs);
      if(jobsCount.textContent!==jobs)jobsCount.textContent=jobs;
      jobsCount.setAttribute("data-n",String(data.jobs));
      if(label)label.textContent="open tech jobs";
      if(companiesLine){
        companiesLine.hidden=false;
        if(companiesLine.textContent.indexOf("companies")<0)companiesLine.appendChild(document.createTextNode(" companies hiring"));
      }
    }
    if(whole(data.companies)&&companiesCount){
      var comp=fmt.format(data.companies);
      if(companiesCount.textContent!==comp)companiesCount.textContent=comp;
      companiesCount.setAttribute("data-n",String(data.companies));
    }
    if(!status)return;
    var now=Date.now();
    setStatus(line(data,now));
    if(flip)clearTimeout(flip);
    var live=typeof data.liveUntil==="string"?Date.parse(data.liveUntil):NaN;
    if(data.telemetry==="current"&&live>now){
      flip=setTimeout(function(){setStatus(line(data,Date.now()));},Math.max(0,live-now+50));
    }
  }
  function pull(){
    if(document.visibilityState==="hidden")return;
    var now=Date.now();
    if(now-last<gap)return;
    last=now;
    fetch("/home/catalog",{cache:"no-store",credentials:"omit"}).then(function(response){
      if(!response.ok)return null;
      return response.json();
    }).then(function(data){if(data)paint(data);}).catch(function(){});
  }
  document.addEventListener("visibilitychange",pull);
  window.addEventListener("focus",function(){if(last!==0)pull();});
  setInterval(pull,every);
  if(status)paint({
    telemetry:status.getAttribute("data-catalog-telemetry"),
    liveUntil:status.getAttribute("data-live-until")||null,
    activityAt:status.getAttribute("data-activity-at")||null,
    updatedAt:status.getAttribute("data-updated-at")||null,
    cached:status.getAttribute("data-catalog-cached")==="1"
  });
})();`;
