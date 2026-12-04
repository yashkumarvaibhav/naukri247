import assert from "node:assert/strict";
import test from "node:test";
import { COVERAGE_TTL_MS, edgeCoverageStore } from "./coverage.ts";
import { handleRequest } from "./http.ts";

const env = {
  NAUKRI247_PUBLIC_ORIGIN: "https://preview.local",
  NAUKRI247_API_ORIGIN: "https://api.test",
  NAUKRI247_GATEWAY_KEY: "fixture-gateway-key",
};
const T0 = Date.parse("2026-12-04T16:00:00Z");
const DATA = {
  companyCount: 2, activeJobs: 24, fullTime: 10, internships: 6, updatedAt: "2026-12-04T15:55:00Z",
  systems: [{ platform: "greenhouse", boards: 2 }, { platform: "lever", boards: 1 }],
  companies: [
    { name: "Zeta", systems: ["lever"], openJobs: 13, title: "Private title fixture" },
    { name: "Atlas <Labs>", systems: ["greenhouse", "lever"] },
  ],
  jobs: [{ title: "Private title fixture", applyUrl: "https://example.test/private-job" }],
};

test("coverage caches only the public projection and serves a dated last good copy during a same-day outage", async () => {
  const entries = new Map<string, Response>();
  const cache = {
    match: async (key: string) => entries.get(key)?.clone(),
    put: async (key: string, response: Response) => { entries.set(key, response.clone()); },
  };
  const previous = Object.getOwnPropertyDescriptor(globalThis, "caches");
  Object.defineProperty(globalThis, "caches", { configurable: true, value: { default: cache } });
  let store, coldIsolate;
  try {
    store = edgeCoverageStore();
    coldIsolate = edgeCoverageStore();
  } finally {
    if (previous) Object.defineProperty(globalThis, "caches", previous);
    else Reflect.deleteProperty(globalThis, "caches");
  }
  const calls: string[] = [];
  let available = true;
  const upstream: typeof fetch = async (url, options) => {
    const path = new URL(String(url)).pathname;
    calls.push(path);
    if (path === "/api/auth/me") return Response.json({ code: "unavailable" }, { status: 503 });
    assert.equal(path, "/api/coverage");
    const headers = new Headers(options?.headers);
    assert.equal(headers.get("cookie"), null);
    assert.equal(headers.get("x-naukri247-gateway"), env.NAUKRI247_GATEWAY_KEY);
    return available ? Response.json(DATA) : Response.json({ code: "unavailable" }, { status: 503 });
  };
  async function page(at: number, path = "/coverage", cookies = "", cacheStore = store) {
    const response = await handleRequest(
      new Request("https://preview.local" + path, { headers: cookies ? { cookie: cookies } : {} }),
      { ok: false }, env, upstream, undefined, () => at, cacheStore,
    );
    assert.equal(response.status, 200);
    assert.equal(response.headers.get("cache-control"), "private, no-store");
    assert.equal(response.headers.get("location"), null);
    return response.text();
  }
  const live = await page(T0);
  assert.match(live, /Last updated <time datetime="2026-12-04T15:55:00Z">2026-12-04 21:25 IST<\/time>/);
  assert.ok(live.indexOf("Atlas &lt;Labs&gt;") < live.indexOf("Zeta"));
  assert.doesNotMatch(live, /Private title fixture|private-job|openJobs/);
  assert.equal(entries.size, 1);
  const cachedResponse = entries.values().next().value!;
  assert.doesNotMatch(await cachedResponse.clone().text(), /Private title fixture|private-job|openJobs/);

  available = false;
  const filtered = await page(T0 + COVERAGE_TTL_MS - 1, "/coverage?q=ATLAS", "naukri247_theme=light; __Host-naukri247_session=forged", coldIsolate);
  assert.match(filtered, /data-theme="light"/);
  assert.match(filtered, /Atlas &lt;Labs&gt;/);
  assert.doesNotMatch(filtered, /Zeta|Showing saved coverage/);
  assert.deepEqual(calls, ["/api/coverage", "/api/auth/me"]);

  const stale = await page(T0 + COVERAGE_TTL_MS, "/coverage", "", coldIsolate);
  assert.match(stale, /Showing saved coverage, retrieved <time.*2026-12-04 21:30 IST/);
  assert.match(stale, /Zeta/);
  const nextDay = await page(Date.parse("2026-12-04T18:30:00Z"));
  assert.match(nextDay, /Coverage data is temporarily unavailable/);
  assert.match(nextDay, /href="\/bot"/);
  assert.doesNotMatch(nextDay, /Atlas &lt;Labs&gt;|Zeta|Showing saved coverage/);
});
