import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { handleRequest, renderFailure, safeNext, safeJobNext } from "./http.ts";
import { EMPTY_FILTERS_MESSAGE, FOOTER_DISCLAIMER } from "./render.ts";
import { loadPreview } from "./snapshot.ts";

const raw = JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8"));
const snapshot = loadPreview(raw, {
  sha256: "ab".repeat(32),
  jobCount: (raw as { jobs: unknown[] }).jobs.length,
  schemaVersion: 1,
  sourceName: "preview-snapshot.json",
});

const unitCookie = "__Host-naukri247_session=unit-test-session";
const apiEnv = { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local", NAUKRI247_API_ORIGIN: "https://api.test" };
const publicEnv = { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local" };
const apiFetch: typeof fetch = async (_url, init) => {
  const valid = new Headers(init?.headers).get("cookie")?.includes(unitCookie);
  return new Response(JSON.stringify(valid ? { authenticated: true, username: "unit.member", onboarding: false, profilePrompt: false } : { code: "signed_out" }), {
    status: valid ? 200 : 401, headers: { "content-type": "application/json", "set-cookie": valid ? unitCookie + "; Secure; HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000" : "" },
  });
};

async function get(path: string, cookie = ""): Promise<Response> {
  return handleRequest(new Request(`https://preview.local${path}`, { headers: { cookie: unitCookie + (cookie ? "; " + cookie : "") } }), snapshot, apiEnv, apiFetch);
}

async function anonymousHome(cookie=""): Promise<Response> { return handleRequest(new Request("https://preview.local/",{headers:{cookie}}),snapshot,publicEnv); }

async function text(response: Response): Promise<string> {
  return response.text();
}

test("pages leave the export log, crawl log, and file hash off the screen", async () => {
  for (const path of ["/", "/jobs", "/jobs/soft-paypal"]) {
    const body = await text(await get(path));
    assert.equal(body.includes("Last full crawl"), false);
    assert.equal(body.includes("Snapshot exported"), false);
    assert.equal(body.includes("Review preview"), false);
    assert.equal(body.includes("SHA-256"), false);
    assert.equal(body.includes("Public preview"), false);
    assert.equal(body.includes("/ snapshot"), false);
    assert.equal(body.includes("last refresh"), false);
    assert.equal(body.toLowerCase().includes("updated"), false);
  }
});

test("browse filters, empty copy, escaping, and the employer link", async () => {
  const paypal = await text(await get("/jobs?q=%3Cpaypal%3E"));
  assert.match(paypal, /No jobs match/);
  assert.equal(paypal.includes(EMPTY_FILTERS_MESSAGE), true);
  assert.match(paypal, /&lt;paypal&gt;/);
  assert.equal(paypal.includes("<paypal>"), false);

  const software = await text(await get("/jobs?field=software_it"));
  assert.match(software, /Firmware Engineer/);
  assert.equal(software.includes("RTL Design Engineer"), false);
  const hardware = await text(await get("/jobs?field=ece"));
  assert.match(hardware, /Firmware Engineer/);
  assert.match(hardware, /RTL Design Engineer/);

  const unknown = await text(await get("/jobs?q=BlackRock"));
  assert.match(unknown, /Experience not stated/);
  const open = await text(await get("/jobs?ymin=8&ymax=12"));
  assert.match(open, /Platform Engineer/);
  assert.match(open, /Experience not stated/);
  assert.equal(open.includes("Junior Tester"), false);
  assert.equal(open.includes("Sr Software Engineer"), false);

  const detail = await text(await get("/jobs/soft-html"));
  assert.match(detail, /Designer &lt;b&gt;bold&lt;\/b&gt;/);
  assert.equal(detail.includes("<b>bold</b>"), false);
  const good = await text(await get("/jobs/soft-paypal"));
  assert.match(good, /href="https:\/\/example.com\/jobs\/paypal"/);
  assert.match(good, /Apply on the company site/);
  for (const id of ["soft-js", "soft-http", "soft-user"]) {
    const body = await text(await get(`/jobs/${id}`));
    assert.match(body, /doesn't have a verified employer link/);
    assert.equal(body.includes("javascript:"), false);
    assert.equal(body.includes("user:pass"), false);
    assert.equal(body.includes('href="http://'), false);
  }
  const missing = await get("/jobs/missing-job");
  assert.equal(missing.status, 404);
  assert.match(await text(missing), /isn&#39;t in this preview/);
});

test("keyboard-reachable controls and a bad next path stay on this site", async () => {
  const jobs = await get("/jobs");
  const browse = await text(jobs);
  assert.match(browse, /id="filters-toggle"/);
  assert.match(browse, /class="filters-rail"/);
  assert.equal(browse.includes('id="filters-toggle" type="checkbox" checked'), false);
  assert.match(browse, /<label for="q">/);
  assert.match(browse, /<h1 class="page-title">Browse jobs<\/h1>/);
  assert.match(browse, /\.cards \.card h2 \{ font-size: 16px; \}/);
  assert.match(browse, /requestSubmit/);
  const nonce = /script-src 'nonce-([^']+)'/.exec(jobs.headers.get("content-security-policy") ?? "")?.[1] ?? "";
  assert.notEqual(nonce, "");
  assert.match(browse, new RegExp(`<script nonce="${nonce}">`));
  assert.match(browse, /name="field"/);
  assert.match(browse, /Include jobs that don't state experience/);
  assert.match(browse, /href="#content"/);
  assert.equal(safeNext("https://evil.example/phish", "/jobs"), "/jobs");
  assert.equal(safeNext("//evil.example", "/jobs"), "/jobs");
  const detail = await text(await get("/jobs/soft-paypal?from=https://evil.example"));
  assert.match(detail, /href="\/jobs"/);
  assert.equal(detail.includes("evil.example"), false);
});

test("intro is first visit only and the how steps play in sequence", async () => {
  const first = await anonymousHome();
  const firstBody = await text(first);
  assert.match(firstBody, /class="intro"/);
  assert.match(first.headers.get("set-cookie") ?? "", /naukri247_intro=1/);
  const again = await text(await anonymousHome("naukri247_intro=1"));
  assert.equal(again.includes('class="intro"'), false);
  assert.equal(again.includes("Pause motion"), false);
  assert.equal(again.includes("Play motion"), false);
  assert.equal(again.includes('action="/motion"'), false);
  assert.equal(again.includes("170vh"), false);
  assert.match(again, /id="how"/);
  assert.match(again, /prefers-reduced-motion/);

  const paused = await handleRequest(
    new Request("https://preview.local/motion", {
      method: "POST",
      headers: { "content-type": "application/x-www-form-urlencoded", origin: "https://preview.local" },
      body: "state=paused&next=/",
    }),
    snapshot,
    publicEnv,
  );
  assert.equal(paused.status, 405);
  assert.match(again, /data-theme="dark"/);
  assert.match(again, /Light theme/);
  assert.match(firstBody, /Skip intro/);
  assert.equal(again.includes("Skip intro"), false);
  assert.equal(again.includes('id="skills"'), false);
  assert.equal(again.includes('id="experience"'), false);
  assert.equal(again.includes('id="sources"'), false);
  assert.match(again, /id="serve"/);
  assert.match(again, /id="how"/);
  assert.match(again, /id="years"/);
  assert.match(again, /class="pair-card"/);
  assert.match(again, /scene-art-rings/);
  assert.match(again, /scene-art-sheets/);
  assert.match(again, /scene-art-panels/);
  assert.match(again, /--scene-height/);
  assert.equal(again.includes("100svh"), false);
  assert.match(again, /Every career page/);
  assert.match(again, /No duplicates/);
  assert.match(again, /Matched to you/);

  const themed = await handleRequest(
    new Request("https://preview.local/theme", {
      method: "POST",
      headers: { "content-type": "application/x-www-form-urlencoded", origin: "https://preview.local" },
      body: "theme=light&next=/jobs%3Ffield%3Dsoftware_it",
    }),
    snapshot,
    publicEnv,
  );
  assert.equal(themed.status, 303);
  assert.equal(themed.headers.get("location"), "/jobs?field=software_it");
  assert.match(themed.headers.get("set-cookie") ?? "", /naukri247_theme=light/);
  const light = await text(await get("/jobs?field=software_it", "naukri247_theme=light"));
  assert.match(light, /data-theme="light"/);
  assert.match(light, /Dark theme/);
  assert.match(light, /name="next" value="\/jobs\?field=software_it"/);
  const rejected = await handleRequest(
    new Request("https://preview.local/theme", {
      method: "POST",
      headers: { "content-type": "application/x-www-form-urlencoded", origin: "https://preview.local" },
      body: "theme=blue&next=https://evil.example",
    }),
    snapshot,
    publicEnv,
  );
  assert.equal(rejected.status, 400);
});

test("a missing snapshot is a calm page, not an empty response", async () => {
  const response = await handleRequest(new Request("https://preview.local/jobs", { headers: { cookie: unitCookie } }), { ok: false }, apiEnv, apiFetch);
  assert.equal(response.status, 503);
  const body = await response.text();
  assert.match(body, /can&#39;t read its job snapshot/);
  assert.match(body, /<h1>/);
});


test("job list/detail require a freshly validated complete server session", async () => {
  for (const path of ["/jobs?q=paypal", "/jobs/soft-paypal", "/jobs/missing-job"]) {
    for (const cookie of ["", "__Host-naukri247_session=arbitrary"]) {
      const response = await handleRequest(new Request("https://preview.local" + path, { headers: { cookie } }), snapshot, apiEnv, apiFetch);
      assert.equal(response.status, 303); assert.equal(await response.text(), "");
      const next = new URL(response.headers.get("location")!, "https://preview.local");
      assert.equal(next.pathname, "/signin"); assert.equal(next.searchParams.get("next"), path);
      assert.match(response.headers.get("cache-control")!, /private, no-store/);
    }
  }
  for (const identity of [{ authenticated: true, username: "unit.member", onboarding: true, profilePrompt: false }, { authenticated: false }, { authenticated: true, username: null }]) {
    const response = await handleRequest(new Request("https://preview.local/jobs"), snapshot, apiEnv, async () => Response.json(identity));
    assert.equal(response.status, 303); assert.equal(await response.text(), "");
  }
  const nudge = await handleRequest(new Request("https://preview.local/jobs?q=paypal"), snapshot, apiEnv, async () => Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: true }));
  assert.match(nudge.headers.get("location")!, /^\/accounts\/welcome\?/);
  const authed = await get("/jobs"); assert.equal(authed.status, 200); assert.match(authed.headers.get("set-cookie")!, /Max-Age=2592000/); assert.equal(authed.headers.get("vary"), "Cookie");
});

test("missing/offline backend and safe return targets fail closed without job HTML", async () => {
  for (const env of [publicEnv, apiEnv]) {
    const response = await handleRequest(new Request("https://preview.local/jobs/soft-paypal", { headers: { cookie: unitCookie } }), snapshot, env, async () => { throw new Error("offline"); });
    assert.equal(response.status, 303); assert.match(response.headers.get("location")!, /^\/signin\?/); assert.equal(await response.text(), "");
  }
  for (const next of ["https://evil.test/jobs", "//evil.test/jobs", "/api/auth/me", "/jobs/../signin", "/jobs#fragment", "/jobs\\evil"]) assert.equal(safeJobNext(next), "/jobs");
  assert.equal(safeJobNext("/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal"), "/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal");
});

test("signed-out landing and alternate routes contain no individual job metadata", async () => {
  for (const path of ["/", "/data/preview-snapshot.json", "/fixtures/preview-snapshot.json", "/api/jobs", "/snapshot.json", "/assets/preview-snapshot.json"]) {
    const response = await handleRequest(new Request("https://preview.local" + path), snapshot, publicEnv);
    const body = await response.text();
    for (const job of raw.jobs) {
      assert.equal(body.includes(job.id), false, path + " leaked a job ID");
      assert.equal(body.includes(job.company), false, path + " leaked a company");
      assert.equal(body.includes(job.title), false, path + " leaked a title");
    }
    if (path !== "/") assert.equal(response.status, 404);
  }
});


test("cross-origin preference posts cannot change cookies", async () => {
  for (const path of ["/theme", "/skip-intro"]) {
    const response = await handleRequest(new Request("https://preview.local" + path, { method: "POST", headers: { Origin: "https://evil.test", "Content-Type": "application/x-www-form-urlencoded" }, body: "theme=light&next=/jobs" }), snapshot, publicEnv);
    assert.equal(response.status, 403); assert.equal(response.headers.has("set-cookie"), false);
  }
});

test("served aliases canonicalize before any browser state or upstream lookup", async () => {
  let calls = 0;
  const upstream: typeof fetch = async () => { calls++; return Response.json({}); };
  const env = { NAUKRI247_API_ORIGIN: "https://api.test" };
  for (const alias of ["www.naukri247.tech", "naukri247-preview.example.workers.dev", "version-naukri247-preview.example.workers.dev"]) {
    for (const method of ["GET", "HEAD"]) {
      for (const path of ["/signup?next=%2Fjobs%3Fq%3Dpaypal", "/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal", "/api/auth/bootstrap", "/api/auth/google/callback?code=fixture&state=fixture", "//evil.test/jobs?next=https%3A%2F%2Fevil.test"]) {
        const incoming = new URL("https://" + alias + path);
        const response = await handleRequest(new Request(incoming, { method, headers: { cookie: "__Host-naukri247_preauth=alias-only" } }), snapshot, env, upstream);
        assert.equal(response.status, 308);
        assert.equal(response.headers.get("location"), "https://naukri247.tech" + incoming.pathname + incoming.search);
        assert.equal(response.headers.has("set-cookie"), false);
        assert.equal(response.headers.get("referrer-policy"), "no-referrer");
        assert.match(response.headers.get("cache-control")!, /no-store/);
        assert.equal(await response.text(), "");
      }
    }
    for (const path of ["/api/auth/password", "/api/auth/google/start", "/theme"]) {
      const response = await handleRequest(new Request("https://" + alias + path, { method: "POST", headers: { origin: "https://" + alias }, body: "{}" }), snapshot, env, upstream);
      assert.equal(response.status, 403);
      assert.equal(response.headers.has("location"), false);
      assert.equal(response.headers.has("set-cookie"), false);
    }
  }
  assert.equal(calls, 0);
  const canonical = await handleRequest(new Request("https://naukri247.tech/signup?next=%2Fjobs%3Fq%3Dpaypal"), snapshot, env, upstream);
  assert.equal(canonical.status, 200); assert.equal(canonical.headers.has("location"), false);
});

test("environment canonical origin is fixed and invalid configuration fails closed", async () => {
  for (const origin of ["https://staging.example.test", "http://127.0.0.1:4173"]) {
    const env = { NAUKRI247_PUBLIC_ORIGIN: origin };
    const alias = await handleRequest(new Request("https://preview.example.workers.dev/signin?next=%2Fjobs%3Fq%3Dx"), snapshot, env);
    assert.equal(alias.status, 308); assert.equal(alias.headers.get("location"), origin + "/signin?next=%2Fjobs%3Fq%3Dx");
    const canonical = await handleRequest(new Request(origin + "/signin"), snapshot, env);
    assert.equal(canonical.status, 200); assert.equal(canonical.headers.has("location"), false);
  }
  for (const origin of ["", "https://u:p@site.test", "https://site.test/path", "https://site.test?next=x", "http://site.test", "https://site.test/#fragment"]) {
    const response = await handleRequest(new Request("https://site.test/api/auth/bootstrap"), snapshot, { NAUKRI247_PUBLIC_ORIGIN: origin, NAUKRI247_API_ORIGIN: "https://api.test" }, async () => { throw new Error("must not forward"); });
    assert.equal(response.status, 503); assert.equal(response.headers.has("set-cookie"), false); assert.equal(response.headers.has("location"), false);
  }
});

test("D-051 display name stays in every page title and header, including unavailable pages", async () => {
  const paths = ["/", "/jobs", "/jobs/soft-paypal", "/jobs/missing-job", "/signin", "/signup", "/reset-password", "/reset-password/verify", "/signin/factor", "/signup/credentials", "/accounts", "/accounts/welcome", "/profile", "/privacy", "/missing-page"];
  for (const theme of ["dark", "light"]) {
    for (const path of paths) {
      const html = await text(path==="/"?await anonymousHome("naukri247_theme="+theme):await get(path, "naukri247_theme=" + theme));
      assert.match(html, /<title>[^<]*naukri24x7[^<]*<\/title>/, path);
      assert.doesNotMatch(html, /<title>[^<]*naukri247[^<]*<\/title>/, path);
      assert.match(html, /<a class="wordmark" href="\/(?:jobs)?">naukri<span>24x7<\/span><\/a>/, path);
      assert.doesNotMatch(html, /naukri<span>247<\/span>/, path);
      const footer = html.slice(html.indexOf("<footer"), html.indexOf("</footer>"));
      assert.ok(footer.includes('href="/privacy"') && footer.includes(FOOTER_DISCLAIMER), path);
      assert.equal(html.includes("function profileClient"), path === "/profile", path);
    }
  }
  assert.ok((await renderFailure().text()).includes(FOOTER_DISCLAIMER));
  const unavailable = await handleRequest(new Request("https://preview.local/"), { ok: false }, publicEnv);
  assert.equal(unavailable.status, 503);
  assert.match(await renderFailure().text(), /<title>[^<]*naukri24x7[^<]*<\/title>/);
  const html = await unavailable.text();
  assert.match(html, /<title>[^<]*naukri24x7[^<]*<\/title>/);
  assert.match(html, /naukri<span>24x7<\/span>/);
  const icon = await text(await get("/favicon.svg"));
  assert.match(icon, />24x7<\/text>/);
});

 test("signed-in home redirects to jobs and app chrome has no marketing or auth links",async()=>{const home=await get("/");assert.equal(home.status,303);assert.equal(home.headers.get("location"),"/jobs");for(const path of ["/jobs","/profile","/accounts","/privacy"]){const html=await text(await get(path));const header=html.slice(html.indexOf('<header'),html.indexOf('</header>'));assert.match(header,/href="\/jobs">naukri/);assert.match(header,/Account &amp; sessions/);assert.match(header,/id="header-signout"/);assert.doesNotMatch(header,/Sign in|Sign up|What we serve|How it works|Experience/);}});
