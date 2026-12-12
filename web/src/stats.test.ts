import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { gzipSync } from "node:zlib";
import test from "node:test";
import { handleRequest } from "./http.ts";
import { LANDING_SCRIPT } from "./landing.ts";
import { loadPreview } from "./snapshot.ts";
import { CATALOG_REFRESH_SCRIPT, edgeStatsStore, memoryStatsStore, parseStats, STATS_TTL_MS } from "./stats.ts";

const raw = JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8")) as { jobs: { title: string; company: string }[]; exportedAt: string };
const T0 = Date.parse("2026-11-07T12:00:00Z");
const snapshot = loadPreview({ ...raw, jobs: raw.jobs.map((job) => ({ ...job, lastCheckedAt: new Date(T0).toISOString() })) }, { sha256: "ab".repeat(32), jobCount: raw.jobs.length, schemaVersion: 1, sourceName: "preview-snapshot.json" });
const env = { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local", NAUKRI247_API_ORIGIN: "https://api.test", NAUKRI247_GATEWAY_KEY: "k".repeat(40) };
const BODY = { jobs: 12345, companies: 678, internships: 90, fullTime: 11000, updatedAt: "2026-11-07T10:00:00Z" };

interface Seen { url: string; cookie: string | null; gateway: string | null }
function api(seen: Seen[], answer: () => Response | Promise<Response>): typeof fetch {
  return (async (input: RequestInfo | URL, init?: RequestInit) => {
    const headers = new Headers(init?.headers);
    seen.push({ url: String(input), cookie: headers.get("cookie"), gateway: headers.get("x-naukri247-gateway") });
    return answer();
  }) as typeof fetch;
}
async function home(upstream: typeof fetch, store = memoryStatsStore(), at = T0, cookie = ""): Promise<string> {
  const response = await handleRequest(new Request("https://preview.local/", { headers: cookie ? { cookie } : {} }), snapshot, env, upstream, store, () => at);
  assert.equal(response.status, 200);
  return response.text();
}
const down = () => new Response("{}", { status: 503 });
function hero(html: string): string {
  const start = html.indexOf('id="hero"');
  const end = html.indexOf('id="marq"');
  return start >= 0 && end > start ? html.slice(start, end) : html;
}

test("home shows live numbers and 'updated X ago', not 'snapshot'; the API gets the gateway key and no cookie", async () => {
  const seen: Seen[] = [];
  const html = await home(api(seen, () => Response.json(BODY)), memoryStatsStore(), T0, "naukri247_theme=dark");
  assert.match(html, /<strong[^>]*>12,345<\/strong> <span data-catalog-jobs-label>open tech jobs<\/span>/);
  assert.match(html, /<strong[^>]*>678<\/strong> <span>companies hiring<\/span>/);
  assert.match(html, /Updated 2 hours ago/);
  assert.doesNotMatch(html, /in this snapshot/);
  assert.deepEqual(seen.map((item) => item.url), ["https://api.test/api/stats"]);
  assert.equal(seen[0]?.gateway, env.NAUKRI247_GATEWAY_KEY);
  assert.equal(seen[0]?.cookie, null);
});

test("signed-out home shows totals only: no job titles or company names", async () => {
  const html = await home(api([], () => Response.json(BODY)));
  for (const job of raw.jobs) {
    assert.equal(html.includes(job.title), false, job.title);
    assert.equal(html.includes(`>${job.company}<`), false, job.company);
  }
});

test("numbers are cached briefly, then refreshed", async () => {
  const seen: Seen[] = [];
  const store = memoryStatsStore();
  const upstream = api(seen, () => Response.json(BODY));
  await home(upstream, store, T0);
  await home(upstream, store, T0 + STATS_TTL_MS - 1000);
  assert.equal(seen.length, 1);
  await home(upstream, store, T0 + STATS_TTL_MS + 1000);
  assert.equal(seen.length, 2);
});

test("unknown catalog freshness leaves live and cached totals without an age", async () => {
  const html = await home(api([], () => Response.json({ ...BODY, updatedAt: null })), memoryStatsStore(), T0);
  assert.match(html, /<strong[^>]*>12,345<\/strong> <span data-catalog-jobs-label>open tech jobs<\/span>/);
  assert.doesNotMatch(hero(html), /data-stats-updated|just now|Updated /);
  const store = memoryStatsStore();
  await home(api([], () => Response.json({ ...BODY, updatedAt: null })), store, T0);
  const cached = await home(api([], down), store, T0 + STATS_TTL_MS + 1000);
  assert.match(hero(cached), /Last known numbers<\/span>/);
  assert.doesNotMatch(hero(cached), /data-stats-updated|just now|Updated /);
});

test("the new Worker ignores listing dates from the legacy totals cache", async () => {
  const legacyKey = "https://naukri247.internal/cache/home-stats-catalog";
  const entries = new Map([[legacyKey, Response.json({ stats: BODY, fetchedAt: T0 })]]);
  const cache = {
    match: async (key: string) => entries.get(key)?.clone(),
    put: async (key: string, response: Response) => { entries.set(key, response.clone()); },
  };
  const previous = Object.getOwnPropertyDescriptor(globalThis, "caches");
  Object.defineProperty(globalThis, "caches", { configurable: true, value: { default: cache } });
  let store;
  try {
    store = edgeStatsStore();
  } finally {
    if (previous) Object.defineProperty(globalThis, "caches", previous);
    else Reflect.deleteProperty(globalThis, "caches");
  }
  const seen: Seen[] = [];
  const html = await home(api(seen, () => Response.json({ ...BODY, updatedAt: null })), store);
  assert.equal(seen.length, 1);
  assert.match(html, /<strong[^>]*>12,345<\/strong> <span data-catalog-jobs-label>open tech jobs<\/span>/);
  assert.doesNotMatch(html, /data-stats-updated/);
  assert.equal(entries.size, 2);
  const cached = await home(api([], down), store, T0 + STATS_TTL_MS + 1000);
  assert.match(cached, /Last known numbers<\/span>/);
  assert.doesNotMatch(cached, /data-stats-updated/);
});

test("API down: last cached numbers with their time; never an error or blank", async () => {
  const store = memoryStatsStore();
  await home(api([], () => Response.json(BODY)), store, T0);
  const html = await home(api([], down), store, T0 + 3 * 3600_000);
  assert.match(html, /<strong[^>]*>12,345<\/strong> <span data-catalog-jobs-label>open tech jobs<\/span>/);
  assert.match(html, /Last known numbers, updated 5 hours ago/);
  const thrown = await home((async () => { throw new Error("offline"); }) as typeof fetch, store, T0 + 3 * 3600_000);
  assert.match(thrown, /Last known numbers/);
});

test("API down and nothing cached: the packaged snapshot's own numbers, dated", async () => {
  for (const bad of [down, () => Response.json({ jobs: "many" }), () => new Response("<html>", { headers: { "content-type": "text/html" } })]) {
    const html = await home(api([], bad));
    const savedJobs = snapshot.ok ? snapshot.snapshot.jobs.length : 0;
    assert.match(html, new RegExp(`<strong[^>]*>${savedJobs}</strong> <span data-catalog-jobs-label>jobs in the saved list from \\d{4}-\\d{2}-\\d{2}</span>`));
    assert.match(html, /data-catalog-refresh/);
    assert.doesNotMatch(html, /in this snapshot/);
    assert.doesNotMatch(hero(html), /open tech jobs/);
  }
});

test("no API configured: snapshot numbers, no fetch", async () => {
  const seen: Seen[] = [];
  const response = await handleRequest(new Request("https://preview.local/"), snapshot, { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local" }, api(seen, () => Response.json(BODY)), memoryStatsStore(), () => T0);
  assert.match(await response.text(), /jobs in the saved list/);
  assert.equal(seen.length, 0);
});

test("a missing fallback catalog still shows live totals or a calm unavailable state", async () => {
  for (const answer of [() => Response.json(BODY), down]) {
    const response = await handleRequest(new Request("https://preview.local/"), { ok: false }, env, api([], answer), memoryStatsStore(), () => T0);
    assert.equal(response.status, 200);
    const html = await response.text();
    assert.match(html, /href="\/signup">/);
    assert.match(html, answer === down ? /Live job totals are temporarily unavailable/ : /<strong[^>]*>12,345<\/strong> <span data-catalog-jobs-label>open tech jobs<\/span>/);
    assert.doesNotMatch(html, /Job list unavailable/);
  }
});

test("parseStats rejects malformed bodies and tells a legacy payload from catalog activity", () => {
  assert.deepEqual(parseStats(BODY), { ...BODY, activityAt: null, liveUntil: null, telemetry: "legacy" });
  assert.equal(parseStats(null), null);
  assert.equal(parseStats({ ...BODY, jobs: -1 }), null);
  assert.equal(parseStats({ ...BODY, companies: 1.5 }), null);
  assert.equal(parseStats({ ...BODY, updatedAt: "nope" })?.updatedAt, null);
  const current = parseStats({ ...BODY, activityAt: "2026-11-07T11:00:00Z", liveUntil: "nope" });
  assert.equal(current?.telemetry, "current");
  assert.equal(current?.activityAt, "2026-11-07T11:00:00Z");
  assert.equal(current?.liveUntil, null);
  assert.equal(parseStats({ ...BODY, activityAt: null, liveUntil: null })?.telemetry, "current");
});

test("a current catalog shows the live badge, then idle activity, and a past lease does not stay on", async () => {
  const liveUntil = new Date(T0 + 60_000).toISOString();
  const activityAt = "2026-11-07T07:00:00Z";
  const html = await home(api([], () => Response.json({ ...BODY, activityAt, liveUntil })), memoryStatsStore(), T0);
  assert.match(hero(html), /Live · scanning employers/);
  assert.match(html, /data-catalog-refresh/);
  assert.doesNotMatch(hero(html), /Last catalog activity|Updated /);
  const store = memoryStatsStore();
  await home(api([], () => Response.json({ ...BODY, activityAt, liveUntil: new Date(T0 + 5_000).toISOString() })), store, T0);
  const expired = await home(api([], () => Response.json({ jobs: 1 })), store, T0 + 10_000);
  assert.match(hero(expired), /Last catalog activity 5 hours ago/);
  assert.doesNotMatch(hero(expired), /Live · scanning employers/);
  const idle = await home(api([], () => Response.json({ ...BODY, activityAt, liveUntil: null })), memoryStatsStore(), T0);
  assert.match(hero(idle), /Last catalog activity 5 hours ago/);
  const unknown = await home(api([], () => Response.json({ ...BODY, activityAt: null, liveUntil: null })), memoryStatsStore(), T0);
  assert.match(hero(unknown), /Catalog activity is temporarily unavailable/);
  assert.doesNotMatch(hero(unknown), /Live · scanning employers|Updated /);
});

test("home catalog refresh is aggregate, strips an expired lease, and stays calm when telemetry is down", async () => {
  const seen: Seen[] = [];
  const store = memoryStatsStore();
  const liveUntil = new Date(T0 + 5_000).toISOString();
  const upstream = api(seen, () => Response.json({ ...BODY, activityAt: "2026-11-07T11:00:00Z", liveUntil, secretBoard: "hidden-board" }));
  const first = await handleRequest(new Request("https://preview.local/home/catalog", { headers: { cookie: "naukri247_theme=dark" } }), snapshot, env, upstream, store, () => T0);
  assert.equal(first.status, 200);
  assert.equal(first.headers.get("cache-control"), "private, no-store");
  const json = (await first.json()) as Record<string, unknown>;
  assert.deepEqual(Object.keys(json).sort(), ["activityAt", "cached", "companies", "fullTime", "internships", "jobs", "liveUntil", "telemetry", "updatedAt"]);
  assert.equal(json.liveUntil, liveUntil);
  assert.equal(json.telemetry, "current");
  assert.equal(json.cached, false);
  assert.equal(JSON.stringify(json).includes("hidden-board"), false);
  assert.equal(seen[0]?.cookie, null);
  assert.equal(seen[0]?.url, "https://api.test/api/stats");
  const second = await handleRequest(new Request("https://preview.local/home/catalog"), snapshot, env, upstream, store, () => T0 + 10_000);
  const again = (await second.json()) as { liveUntil: string | null };
  assert.equal(again.liveUntil, null);
  assert.equal(seen.length, 1);
  const quiet: Seen[] = [];
  const unavailable = await handleRequest(new Request("https://preview.local/home/catalog"), snapshot, { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local" }, api(quiet, () => Response.json(BODY)), memoryStatsStore(), () => T0);
  assert.deepEqual(await unavailable.json(), { unavailable: true });
  assert.equal(quiet.length, 0);
  const saved = await home(api([], down), memoryStatsStore(), T0);
  assert.match(saved, /data-catalog-refresh/);
  assert.match(saved, /data-catalog-jobs-label/);
  assert.match(CATALOG_REFRESH_SCRIPT, /30000/);
  assert.match(CATALOG_REFRESH_SCRIPT, /20000/);
  assert.match(CATALOG_REFRESH_SCRIPT, /\/home\/catalog/);
  assert.match(CATALOG_REFRESH_SCRIPT, /textContent/);
  assert.match(CATALOG_REFRESH_SCRIPT, /en-IN/);
  assert.doesNotMatch(CATALOG_REFRESH_SCRIPT, /aria-live/);
});

test("a legacy payload stays legacy on an edge hit and after the API drops", async () => {
  const entries = new Map<string, Response>();
  const cache = {
    match: async (key: string) => entries.get(key)?.clone(),
    put: async (key: string, response: Response) => { entries.set(key, response.clone()); },
  };
  const previous = Object.getOwnPropertyDescriptor(globalThis, "caches");
  Object.defineProperty(globalThis, "caches", { configurable: true, value: { default: cache } });
  try {
    const store = edgeStatsStore();
    const seen: Seen[] = [];
    const fresh = await home(api(seen, () => Response.json(BODY)), store, T0);
    assert.equal(seen.length, 1);
    assert.match(hero(fresh), /Updated 2 hours ago/);
    assert.doesNotMatch(hero(fresh), /Catalog activity is temporarily unavailable|Last catalog activity|Live · scanning employers/);
    const hit = await home(api([], () => { throw new Error("edge hit should not fetch"); }), store, T0 + 1000);
    assert.match(hero(hit), /Updated 2 hours ago/);
    assert.doesNotMatch(hero(hit), /Catalog activity is temporarily unavailable|Last catalog activity/);
    const outage = await home(api([], down), store, T0 + 3 * 3600_000);
    assert.match(hero(outage), /Last known numbers, updated 5 hours ago/);
    assert.doesNotMatch(hero(outage), /Catalog activity is temporarily unavailable/);
  } finally {
    if (previous) Object.defineProperty(globalThis, "caches", previous);
    else Reflect.deleteProperty(globalThis, "caches");
  }
});

test("render.ts and landing.ts hold no hand-written job counts", () => {
  for (const file of ["./render.ts", "./landing.ts"]) {
    const source = readFileSync(new URL(file, import.meta.url), "utf8");
    assert.doesNotMatch(source, /in this snapshot/);
    assert.doesNotMatch(source, /\b\d{1,3},\d{3}\b/);
  }
});

test("home script stays small when gzipped", () => {
  const rawBytes = Buffer.byteLength(LANDING_SCRIPT, "utf8");
  const gzipBytes = gzipSync(LANDING_SCRIPT).byteLength;
  const catalogGzipBytes = gzipSync(CATALOG_REFRESH_SCRIPT).byteLength;
  console.log(JSON.stringify({ homeScriptRawBytes: rawBytes, homeScriptGzipBytes: gzipBytes, catalogScriptGzipBytes: catalogGzipBytes }));
  assert.ok(gzipBytes < 8192, `home script gzip ${gzipBytes} >= 8192`);
});
