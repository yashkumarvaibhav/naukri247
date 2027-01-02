import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createHash } from "node:crypto";
import test from "node:test";
import { validPublication } from "./publication.ts";
import { parseJobQuery, queryJobs } from "./filter.ts";
import { handleRequest, jobSignInReturn, renderFailure, safeAdminNext, safeListReturn, safeNext, safeJobNext } from "./http.ts";
import { EMPTY_FILTERS_MESSAGE, FOOTER_DISCLAIMER } from "./render.ts";
import { loadPreview, parseOutageCatalog } from "./snapshot.ts";
import { OUTAGE_CATALOG_PATH } from "./live.ts";
import type { PreviewJob } from "./types.ts";

const raw = JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8"));
const snapshot = loadPreview({ ...raw, jobs: raw.jobs.map((job: object) => ({ ...job, lastCheckedAt: new Date().toISOString() })) }, {
  sha256: "ab".repeat(32),
  jobCount: (raw as { jobs: unknown[] }).jobs.length,
  schemaVersion: 1,
  sourceName: "preview-snapshot.json",
});

const unitCookie = "__Host-naukri247_session=unit-test-session";
const apiEnv = { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local", NAUKRI247_API_ORIGIN: "https://api.test" };
const publicEnv = { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local" };
const TYPES: Record<string, string> = { "soft-upto": "internship", "soft-unknown": "not-stated", "hard-closed": "internship", "soft-nopost": "part-time" };
const INTERN_TEXT = "Line one\nstill one\n\n<script>alert('x')</script> & <b>two</b>";
/** A stand-in for GET /api/jobs: the fixture filtered by the saved-list rules, page cursors "0_N". */
function fakeJobs(url: URL): Response {
  const jobs = (raw as { jobs: PreviewJob[] }).jobs.map((job) => ({ ...job, jobType: TYPES[job.id] ?? "full-time" }));
  const detail = /^\/api\/jobs\/([A-Za-z0-9_-]+)$/.exec(url.pathname);
  if (detail) {
    const job = jobs.find((item) => item.id === detail[1]);
    if (!job) return Response.json({ code: "not_found" }, { status: 404 });
    const { id, applyUrl, ...rest } = job;
    return Response.json({ slug: id, ...rest, applyUrl, description: id === "soft-upto" ? INTERN_TEXT : "", descriptionTruncated: id === "soft-paypal" });
  }
  const page = Number((url.searchParams.get("after") ?? url.searchParams.get("before") ?? "0_1").split("_")[1]);
  const query = { ...parseJobQuery(new URL("https://x/jobs" + url.search)), page };
  const types = url.searchParams.getAll("type");
  const result = queryJobs(jobs.filter((job) => types.length === 0 || types.includes(job.jobType)), query);
  return Response.json({
    jobs: result.jobs.map(({ id, applyUrl: _apply, ...rest }) => ({ slug: id, ...rest })),
    total: result.total,
    next: page < result.pageCount ? `0_${page + 1}` : null,
    prev: page > 1 ? `0_${page - 1}` : null,
  });
}
const calls: string[] = [];
const apiFetch: typeof fetch = async (input, init) => {
  const valid = new Headers(init?.headers).get("cookie")?.includes(unitCookie);
  const url = new URL(String(input));
  calls.push(url.pathname + url.search);
  const preview = /^\/api\/jobs\/([A-Za-z0-9_-]+)\/preview$/.exec(url.pathname);
  if (preview) {
    const job = (raw as { jobs: PreviewJob[] }).jobs.find((item) => item.id === preview[1]);
    if (!job) return Response.json({ code: "not_found" }, { status: 404 });
    return Response.json({ title: job.title, company: job.company });
  }
  if (url.pathname === "/api/tracker/suppressed" && valid) return Response.json([]);
  if (url.pathname.startsWith("/api/jobs")) return valid ? fakeJobs(url) : Response.json({ code: "signed_out" }, { status: 401 });
  return new Response(JSON.stringify(valid ? { authenticated: true, username: "unit.member", onboarding: false, profilePrompt: false } : { code: "signed_out" }), {
    status: valid ? 200 : 401, headers: { "content-type": "application/json", "set-cookie": valid ? unitCookie + "; Secure; HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000" : "" },
  });
};

async function get(path: string, cookie = "", upstream: typeof fetch = apiFetch): Promise<Response> {
  return handleRequest(new Request(`https://preview.local${path}`, { headers: { cookie: unitCookie + (cookie ? "; " + cookie : "") } }), snapshot, apiEnv, upstream);
}

function outageRows(checked: string | null) {
  return (raw as { jobs: PreviewJob[] }).jobs.map((job, index) => ({
    ...job,
    id: String(9001 + index),
    postedAt: job.postedAt === null ? null : new Date(job.postedAt).toISOString(),
    lastCheckedAt: checked,
  }));
}

function outagePayload(exportedAt: string, jobs = outageRows(exportedAt)) {
  return { schemaVersion: 1, exportedAt, refreshedAt: new Date(Date.parse(exportedAt) - 60_000).toISOString(), jobCount: jobs.length, jobs };
}

function outageResponse(payload: unknown, digest?: string) {
  const bytes = JSON.stringify(payload);
  return new Response(bytes, { headers: {
    "content-type": "application/json",
    "content-length": String(Buffer.byteLength(bytes)),
    "x-naukri247-snapshot-sha256": digest ?? createHash("sha256").update(bytes).digest("hex"),
  } });
}

const fixtureOutage = () => outageResponse(outagePayload(new Date(Date.now() - 2 * 3_600_000).toISOString()));

/** Session checks still pass, but the jobs read answers `jobs` (a status) or throws (offline). */
function jobsAnswer(jobs: number | "offline" | "garbage", saved = true): typeof fetch {
  return async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname === OUTAGE_CATALOG_PATH) return saved ? fixtureOutage() : new Response(null, { status: 503 });
    if (!url.pathname.startsWith("/api/jobs")) return apiFetch(input, init);
    if (jobs === "offline") throw new Error("offline");
    if (jobs === "garbage") return Response.json({ jobs: "nope" });
    return Response.json({ code: "x" }, { status: jobs, headers: jobs === 429 ? { "retry-after": "42" } : {} });
  };
}

async function anonymousHome(cookie=""): Promise<Response> { return handleRequest(new Request("https://preview.local/",{headers:{cookie}}),snapshot,publicEnv); }

async function text(response: Response): Promise<string> {
  return response.text();
}

// The tracker and ranked clients inline the edit-source validator. Exempt only
// that function inside the Worker script, preserving checks on copy and attributes.
function assertNoUpdateClaim(html: string): void {
  const markup = html.replace(/<script nonce="[^"]+">[\s\S]*?<\/script>/g,
    script => script.replaceAll(validPublication.toString(), ""));
  assert.doesNotMatch(markup, /updated/i);
}

test("the inline edit validator cannot mask a visible update claim", () => {
  const script = `<script nonce="fixture">${validPublication.toString()}</script>`;
  assertNoUpdateClaim(script);
  assert.throws(() => assertNoUpdateClaim(script + "<p>Updated today</p>"), assert.AssertionError);
  assert.throws(() => assertNoUpdateClaim('<span aria-label="Updated"></span>' + script), assert.AssertionError);
});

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
    assertNoUpdateClaim(body);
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
  assert.match(await text(missing), /This job isn&#39;t open any more/);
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

test("the public home renders its explanation and entry links on the first request", async () => {
  const response = await anonymousHome();
  assert.equal(response.status, 200);
  assert.equal(response.headers.has("set-cookie"), false);
  const html = await response.text();
  assert.match(html, /<h1 id="landing-title"><span class="ln"><span>Tech jobs, straight <\/span><\/span><span class="ln"><span>from the source\.<\/span><\/span><\/h1>/);
  assert.match(html, /We check company career sites through the day, merge the duplicates and rank every opening for your profile\. Then you apply on the employer’s own site\./);
  assert.match(html, /href="\/signup"><span class="roll"><span data-t="Get my matches">Get my matches<\/span><\/span>/);
  assert.match(html, /href="\/signin"/);
  assert.match(html, /href="#how">How it works/);
  assert.match(html, /href="#features">Features/);
  assert.match(html, /href="#roles">Roles/);
  assert.match(html, /href="#faq">Questions/);
  assert.match(html, /href="\/coverage">Coverage/);
  assert.match(html, /id="ring"[\s\S]*id="marq"[\s\S]*id="win"[\s\S]*id="hstage"[\s\S]*id="chip"[\s\S]*id="car"/);
  assert.match(html, /<h2 id="product-title">Your list, ranked\. With reasons\.<\/h2>/);
  assert.match(html, /<h2 id="how-title">From career page to your list\.<\/h2>/);
  assert.match(html, /<h2[^>]*id="features-title"[^>]*>Small things that save you hours\.<\/h2>/);
  assert.match(html, /<h2 id="peach-title">Software, and chips\.<\/h2>/);
  assert.match(html, /<h2 id="roles-title">Search by role, skill or city\.<\/h2>/);
  assert.match(html, /<h2 id="faq-title">Questions, answered\.<\/h2>/);
  assert.match(html, /<h3>Collect<\/h3>[\s\S]*<h3>Merge<\/h3>[\s\S]*<h3>Match<\/h3>[\s\S]*<h3>Apply<\/h3>/);
  assert.match(html, /href="\/jobs\?q=backend"/);
  assert.doesNotMatch(html, /class="intro"|class="card"|Every tech job|Every career page|all tech jobs/i);
  assert.doesNotMatch(html, /PayPal|Cisco|BlackRock|Pure Storage|PhonePe|Razorpay|Sr Software Engineer|Platform Engineer|Firmware Engineer|Site Reliability Engineer/);
});

test("home with an unverified session stays public and never queries individual jobs", async () => {
  for (const status of [401, 403, 503]) {
    const calls: string[] = [];
    const upstream: typeof fetch = async (input) => {
      const path = new URL(String(input)).pathname;
      calls.push(path);
      if (path === "/api/auth/me") return Response.json({ code: "unavailable" }, { status });
      return Response.json({ jobs: 7, companies: 5, internships: 2, fullTime: 5, updatedAt: null, privateField: "private-job-marker" });
    };
    const request = new Request("https://preview.local/", { headers: { cookie: "__Host-naukri247_session=forged-or-stale" } });
    const response = await handleRequest(request, snapshot, apiEnv, upstream, { get: async () => null, put: async () => {} });
    assert.equal(response.status, 200);
    assert.deepEqual(calls, ["/api/auth/me", "/api/stats"]);
    const html = await response.text();
    assert.match(html, /<strong[^>]*>7<\/strong> <span data-catalog-jobs-label>open tech jobs<\/span>/);
    assert.doesNotMatch(html, /private-job-marker|forged-or-stale|id="header-signout"|data-stats-updated/);
  }
});

test("the theme preference keeps safe local return paths", async () => {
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
  const preference = await handleRequest(
    new Request("https://preview.local/theme", {
      method: "POST",
      headers: { "content-type": "application/x-www-form-urlencoded", origin: "https://preview.local", "x-naukri247-theme": "1" },
      body: "theme=dark&next=/jobs/soft-paypal",
    }),
    snapshot,
    publicEnv,
  );
  assert.equal(preference.status, 204);
  assert.equal(preference.headers.get("location"), null);
  assert.match(preference.headers.get("set-cookie") ?? "", /naukri247_theme=dark/);
  const preferenceOrigin = await handleRequest(
    new Request("https://preview.local/theme", {
      method: "POST",
      headers: { "content-type": "application/x-www-form-urlencoded", origin: "https://evil.test", "x-naukri247-theme": "1" },
      body: "theme=light&next=/jobs",
    }),
    snapshot,
    publicEnv,
  );
  assert.equal(preferenceOrigin.status, 403);
  assert.equal(preferenceOrigin.headers.get("set-cookie"), null);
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
  const live = await handleRequest(new Request("https://preview.local/jobs", { headers: { cookie: unitCookie } }), { ok: false }, apiEnv, apiFetch);
  assert.equal(live.status, 200);
  assert.match(await live.text(), /Sr Software Engineer/);
  const response = await handleRequest(new Request("https://preview.local/jobs", { headers: { cookie: unitCookie } }), { ok: false }, apiEnv, jobsAnswer(503, false));
  assert.equal(response.status, 503);
  const body = await response.text();
  assert.match(body, /there&#39;s no saved list to show/);
  assert.match(body, /<h1>/);
  const detail = await handleRequest(new Request("https://preview.local/jobs/soft-paypal", { headers: { cookie: unitCookie } }), { ok: false }, apiEnv, jobsAnswer("offline", false));
  assert.equal(detail.status, 503);
  assert.match(await detail.text(), /this job isn&#39;t in the saved list/);
});

test("fresher filter reaches the API and survives paging, panel returns and saved fallback", async () => {
  const fresher: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname !== "/api/jobs") return apiFetch(input, init);
    calls.push(url.pathname + url.search);
    assert.equal(url.searchParams.get("fresher"), "1");
    const card = {
      slug: "9015", title: "Software Engineering Intern", company: "Acme", domains: ["software_it"],
      jobType: "internship", fresherTier: "fresher", fresherFriendly: true, fresherReason: "internship",
    };
    return url.searchParams.get("field") === "hardware_electronics"
      ? Response.json({ jobs: [], total: 0 })
      : Response.json({ jobs: [card], total: 23, next: "1730000000000000_9015" });
  };
  const body = await text(await get("/jobs?fresher=1&type=internship", "", fresher));
  assert.match(body, /name="fresher" value="1" checked/);
  assert.ok(body.includes('class="chip fresher-badge peach">Fresher</span>'));
  assert.match(body, /href="\/jobs\/9015\?from=%2Fjobs%3Ffresher%3D1%26type%3Dinternship"/);
  assert.match(body, /href="\/jobs\?fresher=1&amp;type=internship&amp;after=1730000000000000_9015&amp;page=2" rel="next"/);
  const empty = await text(await get("/jobs?fresher=1&field=ece&type=full-time", "", fresher));
  assert.match(empty, /No jobs for freshers match these filters right now\./);
  assert.match(empty, /href="\/jobs\?field=hardware_electronics&amp;type=full-time">Clear experience level/);

  const saved = await text(await get("/jobs?fresher=1", "", jobsAnswer(503)));
  assert.match(saved, /The experience-level filter is paused while you&#39;re viewing the saved list/);
  assert.match(saved, /Showing 1–14 of 14/);
  assert.doesNotMatch(saved, /class="chip fresher-badge"/);
});

test("live list: job type filter and badge, API query, cursor pages, no saved-list notice", async () => {
  calls.length = 0;
  const body = await text(await get("/jobs?q=engineer&field=ece&ymin=1&ymax=9&unknown=0&type=internship"));
  assert.ok(calls.includes("/api/jobs?q=engineer&field=hardware_electronics&ymin=1&ymax=9&unknown=0&type=internship"), calls.join(" "));
  assert.match(body, /RTL Design Engineer/);
  assert.match(body, /<span class="chip type">Internship<\/span>/);
  assert.match(body, /<input type="radio" name="type" value="internship" checked> Internship/);
  assert.match(body, /<input type="radio" name="type" value="full-time"> Full-time/);
  assert.match(body, /<h1 class="page-title">Browse jobs<\/h1>/);
  assertNoUpdateClaim(body);
  assert.equal(body.includes('class="notice"'), false);
  const all = await text(await get("/jobs"));
  assert.match(all, /Showing 1–14 of 14/);
  assert.equal((all.match(/class="chip type">Full-time/g) ?? []).length >= 3, true);
  assert.equal(all.includes('class="chip type">Not stated'), false);
  assert.equal(all.includes('rel="next"') || all.includes('rel="prev"'), false);
  const paged: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (!url.pathname.startsWith("/api/jobs")) return apiFetch(input, init);
    calls.push(url.pathname + url.search);
    const card = { slug: "9001", title: "Paged Role", company: "Acme", domains: ["software_it"], locations: [], experienceMin: null, experienceMax: null, jobType: "not-stated", postedAt: null };
    return Response.json({ jobs: [card], total: 45, next: "1730000000000000_9001", prev: url.searchParams.has("after") ? "1730000000000001_9002" : null });
  };
  const first = await text(await get("/jobs?type=full-time", "", paged));
  assert.match(first, /Showing 1–1 of 45/);
  assert.match(first, /Page 1 of 3/);
  assert.match(first, /href="\/jobs\?type=full-time&amp;after=1730000000000000_9001&amp;page=2" rel="next"/);
  assert.equal(first.includes('rel="prev"'), false);
  assert.equal(first.includes('class="chip type"'), false);
  calls.length = 0;
  const second = await text(await get("/jobs?type=full-time&after=1730000000000000_9001&page=2", "", paged));
  assert.deepEqual(calls.filter((call) => call.startsWith("/api/jobs")), ["/api/jobs?type=full-time&after=1730000000000000_9001"]);
  assert.match(second, /Showing 21–21 of 45/);
  assert.match(second, /href="\/jobs\?type=full-time" rel="prev"/);
  assert.match(second, /href="\/jobs\?type=full-time&amp;after=1730000000000000_9001&amp;page=3" rel="next"/);
  const third = await text(await get("/jobs?after=1730000000000000_9001&page=3", "", paged));
  assert.match(third, /href="\/jobs\?before=1730000000000001_9002&amp;page=2" rel="prev"/);
  calls.length = 0;
  await get("/jobs?after=bad&before=1_2&page=4", "", paged);
  assert.deepEqual(calls.filter((call) => call.startsWith("/api/jobs")), ["/api/jobs?before=1_2"]);
  const odd = await text(await get("/jobs?type=remote"));
  assert.match(odd, /That job type isn&#39;t in this list. Showing all job types./);
  assert.equal((await get("/api/jobs")).status, 404);
  assert.equal((await get("/api/jobs/soft-paypal")).status, 404);
  assert.equal((await get("/api/jobs/9001/preview")).status, 404);
});

function shareBlock(body: string): string {
  const start = body.indexOf('class="share-menu"');
  const end = body.indexOf("</details>", start);
  return start === -1 || end === -1 ? "" : body.slice(start, end);
}

test("live job page: escaped text description, job type and the employer link", async () => {
  const intern = await text(await get("/jobs/soft-upto"));
  assert.match(intern, /<dt>Job type<\/dt><dd>Internship<\/dd>/);
  assert.match(intern, /<h2 id="about-job">About the job<\/h2><p>Line one<br>still one<\/p><p>&lt;script&gt;alert\(&#39;x&#39;\)&lt;\/script&gt; &amp; &lt;b&gt;two&lt;\/b&gt;<\/p>/);
  assert.equal(intern.includes("<script>alert"), false);
  assert.equal(intern.includes("<b>two</b>"), false);
  const titleAt = intern.indexOf('id="job-panel-title"');
  const applyAt = intern.indexOf("Apply on the company site");
  const aboutAt = intern.indexOf("About the job");
  assert.ok(applyAt > 0 && applyAt < titleAt && titleAt < aboutAt);
  assert.match(intern, /<p class="company">/);
  assert.match(intern, /aria-label="Hide results"/);
  assert.match(intern, /aria-label="Share"/);
  assert.match(intern, /aria-label="Open job in new tab"/);
  assert.match(intern, /aria-label="Back to results"/);
  assert.match(intern, /\/jobs\/soft-upto\?layout=job/);
  assert.match(intern, /id="job-panel"/);
  assert.match(intern, /class="job-panel-scroll"/);
  assert.match(intern, /class="job-split" role="separator" aria-orientation="vertical" aria-label="Resize job detail"/);
  assert.match(intern, /class="jobs-shell"/);
  assert.match(intern, /id="job-results"/);
  assert.match(intern, /class="cards"/);
  assert.match(intern, /<p class="page-title">Browse jobs<\/p>/);
  assert.equal(intern.includes('<h1 class="page-title">Browse jobs</h1>'), false);
  const share = shareBlock(intern);
  const canonical = "https://preview.local/jobs/soft-upto";
  const encoded = encodeURIComponent(canonical);
  assert.match(share, /<summary class="btn tiny icon" role="button" aria-label="Share">/);
  for (const label of ["WhatsApp", "LinkedIn", "X", "Facebook", "Telegram", "Email"]) assert.match(share, new RegExp(`>${label}<`));
  assert.match(share, /Copy link/);
  assert.match(share, /Phone share sheet/);
  assert.match(share, /hidden data-native-share/);
  assert.match(share, /class="share-mark"/);
  assert.match(share, /Simple Icons/);
  assert.equal(/<img\b/.test(share), false);
  assert.ok(share.indexOf("Copy link") < share.indexOf("data-native-share") && share.indexOf("data-native-share") < share.indexOf(">WhatsApp<"));
  assert.ok(share.includes(encoded), share);
  assert.equal(share.includes("example.com"), false);
  assert.equal(share.includes("from="), false);
  assert.equal(share.includes("type=internship") || share.includes("?type") || share.includes("&type") || share.includes("&amp;type"), false);
  assert.match(share, new RegExp(`data-copy-link="${canonical}"`));
  const paypal = await text(await get("/jobs/soft-paypal"));
  assert.doesNotMatch(paypal, /The rest of the description is on the company site/);
  assert.match(paypal, /The employer gives no description here/);
  assert.match(paypal, /href="https:\/\/example.com\/jobs\/paypal" target="_blank" rel="noopener noreferrer"/);
  assert.equal(shareBlock(paypal).includes("example.com"), false);
  const unknown = await text(await get("/jobs/soft-unknown"));
  assert.doesNotMatch(unknown, /<dt>Job type<\/dt><dd>Not stated<\/dd>/);
  assert.doesNotMatch(unknown, /<dt>Pay<\/dt><dd>Pay not stated<\/dd>/);
  assert.doesNotMatch(unknown, /class="fact-note">Naukri24x7 suggested/);
  const filtered = await text(await get("/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal"));
  assert.match(filtered, /href="\/jobs\?q=paypal" data-panel-close/);
  assert.match(filtered, /aria-current="page"/);
  const fragmentResponse = await handleRequest(
    new Request("https://preview.local/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal", { headers: { cookie: unitCookie, "x-naukri247-panel": "1" } }),
    snapshot,
    apiEnv,
    apiFetch,
  );
  assert.equal(fragmentResponse.status, 200);
  assert.match(fragmentResponse.headers.get("cache-control") ?? "", /no-store/);
  const fragment = await text(fragmentResponse);
  assert.match(fragment, /id="job-panel"/);
  assert.equal(fragment.includes('class="job-split"'), false);
  assert.equal(fragment.includes('class="cards"'), false);
  assert.equal(fragment.includes("Firmware Engineer"), false);
  assert.match(fragment, /data-copy-link="https:\/\/preview\.local\/jobs\/soft-paypal"/);
  assert.equal(shareBlock(fragment).includes("example.com"), false);
  assert.match(fragment, /href="\/jobs\?q=paypal" data-panel-close/);
  assert.equal(fragment.includes("saved list, updated"), false);
});

test("a panel returns only to a jobs list and a saved detail keeps its own timestamp", async () => {
  assert.equal(safeListReturn(null), "/jobs");
  assert.equal(safeListReturn("/profile"), "/jobs");
  assert.equal(safeListReturn("/jobs/soft-paypal"), "/jobs");
  assert.equal(safeListReturn("https://evil.example/jobs?q=paypal"), "/jobs");
  assert.equal(safeListReturn("/jobs?q=paypal&type=internship&page=2&not=a-filter"), "/jobs?q=paypal&type=internship&page=2");
  assert.equal(safeListReturn("/jobs?ymin=nope&q=paypal"), "/jobs?q=paypal");
  const rejected = await text(await get("/jobs/soft-paypal?from=%2Fprofile"));
  assert.match(rejected, /href="\/jobs" data-panel-close/);
  assert.equal(rejected.includes("from=%2Fprofile"), false);
  assert.equal(rejected.includes("from=/profile"), false);
  const kept = await text(await get("/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal%26type%3Dinternship%26page%3D2%26not%3Da-filter"));
  assert.match(kept, /href="\/jobs\?q=paypal&amp;type=internship&amp;page=2" data-panel-close/);
  const jobDown: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname === OUTAGE_CATALOG_PATH) return fixtureOutage();
    if (/^\/api\/jobs\/[^/]+$/.test(url.pathname)) return Response.json({ code: "x" }, { status: 503 });
    return apiFetch(input, init);
  };
  const mixed = await text(await get("/jobs/9001", "", jobDown));
  assert.match(mixed, /Showing 1–14 of 14/);
  const panelAt = mixed.indexOf('id="job-panel"');
  assert.equal(mixed.slice(0, panelAt).includes("saved list, updated"), false);
  assert.match(mixed.slice(panelAt, mixed.indexOf("</aside>", panelAt)), /saved list, updated \d+ (?:day|days|hour|hours) ago/);
  const savedFragment = await handleRequest(
    new Request("https://preview.local/jobs/9001?from=%2Fjobs%3Fq%3Dpaypal", { headers: { cookie: unitCookie, "x-naukri247-panel": "1" } }),
    snapshot,
    apiEnv,
    jobDown,
  );
  const savedBody = await text(savedFragment);
  assert.equal(savedFragment.status, 200);
  assert.match(savedBody, /id="job-panel"/);
  assert.match(savedBody, /saved list, updated/);
  assert.equal(savedBody.includes('class="cards"'), false);
  const listLimited: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/jobs") return Response.json({ code: "limited" }, { status: 429, headers: { "retry-after": "42" } });
    return apiFetch(input, init);
  };
  const frame = await text(await get("/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal%26page%3D2", "", listLimited));
  assert.match(frame, /data-panel-standalone/);
  assert.equal(frame.includes('class="browse"'), false);
  assert.equal(frame.includes('class="job-split"'), false);
  assert.equal(frame.includes('role="separator"'), false);
  assert.match(frame, /href="\/jobs\?q=paypal&amp;page=2" data-panel-close/);
  assert.match(frame, /You&#39;re searching very quickly/);
});

test("detail read overlaps the session check and private text waits for it", async () => {
  const events: string[] = [];
  let releaseSession: () => void = () => {};
  let releaseJob: () => void = () => {};
  const sessionHeld = new Promise<void>((resolve) => { releaseSession = resolve; });
  const jobHeld = new Promise<void>((resolve) => { releaseJob = resolve; });
  const upstream: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    events.push("start " + url.pathname);
    if (url.pathname === "/api/auth/me") await sessionHeld;
    else if (/^\/api\/jobs\/[^/]+$/.test(url.pathname)) await jobHeld;
    events.push("end " + url.pathname);
    return apiFetch(input, init);
  };
  const pending = handleRequest(
    new Request("https://preview.local/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal", { headers: { cookie: unitCookie, "x-naukri247-panel": "1" } }),
    snapshot,
    apiEnv,
    upstream,
  );
  try {
    await new Promise((resolve) => setTimeout(resolve, 30));
    assert.ok(events.includes("start /api/auth/me"), events.join(" "));
    assert.ok(events.includes("start /api/jobs/soft-paypal"), events.join(" "));
    assert.equal(events.includes("end /api/auth/me"), false);
    assert.equal(events.includes("end /api/jobs/soft-paypal"), false);
    assert.equal(events.some((event) => event === "start /api/jobs" || event.startsWith("start /api/jobs?")), false);
  } finally {
    releaseSession();
    releaseJob();
  }
  const fragment = await pending;
  assert.equal(fragment.status, 200);
  const fragmentBody = await fragment.text();
  assert.match(fragmentBody, /Sr Software Engineer/);
  assert.match(fragmentBody, /class="company">PayPal/);
  assert.equal(fragmentBody.includes('class="cards"'), false);

  const secret = "SECRET DESCRIPTION";
  const denied: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return Response.json({ authenticated: false }, { status: 401 });
    if (/^\/api\/jobs\/[^/]+$/.test(url.pathname)) {
      return Response.json({ slug: "soft-paypal", title: "SECRET TITLE", company: "SECRET CO", description: secret, descriptionTruncated: false, applyUrl: "https://example.com/jobs/paypal", domains: ["software_it"], locations: [], experienceMin: null, experienceMax: null, jobType: "full-time", postedAt: null });
    }
    return apiFetch(input, init);
  };
  const rejected = await get("/jobs/soft-paypal", "", denied);
  assert.equal(rejected.status, 303);
  assert.match(rejected.headers.get("location") ?? "", /^\/signin\?/);
  assert.equal(await rejected.text(), "");
  const prompted: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: true });
    if (/^\/api\/jobs\/[^/]+$/.test(url.pathname)) return Response.json({ slug: "soft-paypal", title: "SECRET TITLE", company: "SECRET CO", description: secret, descriptionTruncated: false, applyUrl: "https://example.com/jobs/paypal", domains: ["software_it"], locations: [], experienceMin: null, experienceMax: null, jobType: "full-time", postedAt: null });
    return apiFetch(input, init);
  };
  const welcome = await get("/jobs/soft-paypal", "", prompted);
  assert.equal(welcome.status, 303);
  assert.match(welcome.headers.get("location") ?? "", /^\/accounts\/welcome\?/);
  assert.equal((await welcome.text()).includes(secret), false);

  const paths: string[] = [];
  const recording: typeof fetch = async (input, init) => {
    paths.push(new URL(String(input)).pathname);
    return apiFetch(input, init);
  };
  const standalone = await get("/jobs/soft-paypal?layout=job&from=%2Fjobs%3Fq%3Dpaypal", "", recording);
  assert.equal(standalone.status, 200);
  assert.match(standalone.headers.get("cache-control") ?? "", /no-store/);
  const standaloneBody = await standalone.text();
  assert.match(standaloneBody, /data-panel-standalone/);
  assert.match(standaloneBody, /Sr Software Engineer/);
  assert.match(standaloneBody, /Apply on the company site/);
  assert.match(standaloneBody, /href="\/jobs\?q=paypal" data-panel-close/);
  assert.equal(standaloneBody.includes('class="cards"'), false);
  assert.equal(standaloneBody.includes('class="job-split"'), false);
  assert.equal(standaloneBody.includes("javascript:"), false);
  assert.equal(paths.some((path) => path === "/api/jobs" || path.startsWith("/api/jobs?")), false);
  assert.match(standaloneBody, /data-copy-link="https:\/\/preview\.local\/jobs\/soft-paypal"/);
  assert.equal(/data-copy-link="[^"]*layout/.test(standaloneBody), false);
  assert.ok(paths.includes("/api/jobs/soft-paypal"));
  assert.ok(paths.includes("/api/auth/me"));

  const previewPaths: string[] = [];
  const preview: typeof fetch = async (input, init) => {
    previewPaths.push(new URL(String(input)).pathname);
    return apiFetch(input, init);
  };
  const anon = await handleRequest(new Request("https://preview.local/jobs/soft-paypal?layout=job"), snapshot, apiEnv, preview);
  assert.equal(anon.status, 200);
  assert.match(anon.headers.get("cache-control") ?? "", /no-store/);
  const anonBody = await anon.text();
  assert.deepEqual(previewPaths, ["/api/jobs/soft-paypal/preview"]);
  assert.match(anonBody, /Sr Software Engineer/);
  assert.match(anonBody, /PayPal/);
  assert.match(anonBody, /href="\/signin\?next=%2Fjobs%2Fsoft-paypal%3Flayout%3Djob"/);
  assert.match(anonBody, /href="\/signup\?next=%2Fjobs%2Fsoft-paypal%3Flayout%3Djob"/);
  assert.match(anonBody, /name="next" value="\/jobs\/soft-paypal\?layout=job"/);
  assert.match(anonBody, /og:url" content="https:\/\/preview\.local\/jobs\/soft-paypal"/);
  assert.equal(anonBody.includes("data-copy-link"), false);
  assert.equal(anonBody.includes("About the job"), false);
  const unsafe = await text(await get("/jobs/soft-js?layout=job"));
  assert.match(unsafe, /doesn't have a verified employer link/);
  assert.equal(unsafe.includes("javascript:"), false);
  assert.equal(unsafe.includes('class="cards"'), false);
  assert.equal(unsafe.includes('class="job-split"'), false);
  assert.equal(anonBody.includes("example.com"), false);
  assert.equal(anonBody.includes(secret), false);
});

test("list read overlaps the session check and private cards wait for it", async () => {
  const events: string[] = [];
  let releaseSession: () => void = () => {};
  let releaseList: () => void = () => {};
  const sessionHeld = new Promise<void>((resolve) => { releaseSession = resolve; });
  const listHeld = new Promise<void>((resolve) => { releaseList = resolve; });
  const upstream: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    events.push("start " + url.pathname);
    if (url.pathname === "/api/auth/me") await sessionHeld;
    else if (url.pathname === "/api/jobs") await listHeld;
    events.push("end " + url.pathname);
    return apiFetch(input, init);
  };
  const pending = get("/jobs?q=paypal", "", upstream);
  try {
    await new Promise((resolve) => setTimeout(resolve, 30));
    assert.ok(events.includes("start /api/auth/me"), events.join(" "));
    assert.ok(events.includes("start /api/jobs"), events.join(" "));
    assert.equal(events.includes("end /api/auth/me"), false);
    assert.equal(events.includes("end /api/jobs"), false);
  } finally {
    releaseSession();
    releaseList();
  }
  const page = await pending;
  assert.equal(page.status, 200);
  const body = await page.text();
  assert.match(body, /class="cards"/);
  assert.match(body, /PayPal/);
  assert.match(body, /Loading jobs/);
  assert.match(body, /This theme couldn't be saved/);

  const secret = "SECRET LISTING";
  const listing = { jobs: [{ slug: "soft-paypal", title: secret, company: "Hidden", domains: ["software_it"], locations: [], experienceMin: null, experienceMax: null, jobType: "full-time", postedAt: null }], total: 1, next: null, prev: null };
  const denied: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return Response.json({ authenticated: false }, { status: 401 });
    if (url.pathname === "/api/jobs") return Response.json(listing);
    return apiFetch(input, init);
  };
  const rejected = await get("/jobs?q=paypal", "", denied);
  assert.equal(rejected.status, 303);
  assert.match(rejected.headers.get("location") ?? "", /^\/signin\?next=%2Fjobs%3Fq%3Dpaypal/);
  assert.equal(await rejected.text(), "");
  const prompted: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: true });
    if (url.pathname === "/api/jobs") return Response.json(listing);
    return apiFetch(input, init);
  };
  const welcome = await get("/jobs?q=paypal", "", prompted);
  assert.equal(welcome.status, 303);
  assert.match(welcome.headers.get("location") ?? "", /^\/accounts\/welcome\?/);
  assert.equal((await welcome.text()).includes(secret), false);

  const paths: string[] = [];
  const anonymous = await handleRequest(new Request("https://preview.local/jobs?q=paypal"), snapshot, apiEnv, async (input, init) => {
    paths.push(new URL(String(input)).pathname);
    return apiFetch(input, init);
  });
  assert.equal(anonymous.status, 303);
  assert.equal(await anonymous.text(), "");
  assert.equal(paths.includes("/api/jobs"), false);
});

test("theme preference does not wait for an account lookup", async () => {
  const seen: string[] = [];
  let release: () => void = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  const upstream: typeof fetch = async (input, init) => {
    seen.push(new URL(String(input)).pathname);
    await held;
    return apiFetch(input, init);
  };
  const pending = handleRequest(new Request("https://preview.local/theme", {
    method: "POST",
    headers: { cookie: unitCookie, "content-type": "application/x-www-form-urlencoded", origin: "https://preview.local", "x-naukri247-theme": "1" },
    body: "theme=light&next=/jobs/soft-paypal?layout=job",
  }), snapshot, apiEnv, upstream);
  try {
    const response = await Promise.race([
      pending,
      new Promise<Response>((_, reject) => setTimeout(() => reject(new Error("theme waited")), 80)),
    ]);
    assert.equal(response.status, 204);
    assert.equal(response.headers.get("location"), null);
    assert.match(response.headers.get("set-cookie") ?? "", /naukri247_theme=light/);
    assert.equal(seen.includes("/api/auth/me"), false);
  } finally {
    release();
  }
  const form = await handleRequest(new Request("https://preview.local/theme", {
    method: "POST",
    headers: { cookie: unitCookie, "content-type": "application/x-www-form-urlencoded", origin: "https://preview.local" },
    body: "theme=dark&next=/jobs/soft-paypal?layout=job",
  }), snapshot, apiEnv, async () => { throw new Error("no account"); });
  assert.equal(form.status, 303);
  assert.equal(form.headers.get("location"), "/jobs/soft-paypal?layout=job");
  assert.match(form.headers.get("set-cookie") ?? "", /naukri247_theme=dark/);
  const rejected = await handleRequest(new Request("https://preview.local/theme", {
    method: "POST",
    headers: { cookie: unitCookie, "content-type": "application/x-www-form-urlencoded", origin: "https://evil.test", "x-naukri247-theme": "1" },
    body: "theme=light&next=/jobs",
  }), snapshot, apiEnv, async () => { throw new Error("no account"); });
  assert.equal(rejected.status, 403);
  assert.equal(rejected.headers.get("set-cookie"), null);
});

test("jobs read failure after a valid session shows the saved list with updated X ago, never an error", async () => {
  for (const answer of [503, 500, 400, "offline", "garbage"] as const) {
    const response = await get("/jobs?type=internship", "", jobsAnswer(answer));
    assert.equal(response.status, 200, String(answer));
    const body = await response.text();
    assert.match(body, /We can&#39;t reach our servers right now. You&#39;re seeing the saved list, updated \d+ (?:day|days|hour|hours) ago\./);
    assert.match(body, /The saved list doesn&#39;t have job types, so that filter is paused/);
    assert.match(body, /Showing 1–14 of 14/);
    assert.equal(body.includes('class="chip type"'), false);
    const detail = await get("/jobs/9001", "", jobsAnswer(answer));
    assert.equal(detail.status, 200);
    const page = await detail.text();
    assert.match(page, /You&#39;re seeing the saved list, updated/);
    assert.match(page, /href="https:\/\/example.com\/jobs\/paypal"/);
    assert.equal(page.includes("About the job"), false);
    assert.equal(page.includes("<dt>Pay"), false);
    const jobPanel = page.slice(page.indexOf('id="job-panel"'), page.indexOf("</aside>", page.indexOf('id="job-panel"')));
    assert.equal(jobPanel.includes("Naukri24x7 suggested"), false);
    assert.equal(jobPanel.includes("₹"), false);
  }
  const limited = await get("/jobs", "", jobsAnswer(429));
  assert.equal(limited.status, 429);
  assert.match(await limited.text(), /You&#39;re searching very quickly/);
  for (const [status, target] of [[401, /^\/signin\?next=%2Fjobs%3Fq%3Dx$/], [403, /^\/signin\?next=%2Fjobs%3Fq%3Dx&notice=account_unavailable$/], [409, /^\/accounts\/welcome\?next=%2Fjobs%3Fq%3Dx$/]] as const) {
    const response = await get("/jobs?q=x", "", jobsAnswer(status));
    assert.equal(response.status, 303);
    assert.match(response.headers.get("location")!, target);
    assert.equal(await response.text(), "");
  }
});


test("job list/detail require a freshly validated complete server session", async () => {
  for (const cookie of ["", "__Host-naukri247_session=arbitrary"]) {
    const response = await handleRequest(new Request("https://preview.local/jobs?q=paypal", { headers: { cookie } }), snapshot, apiEnv, apiFetch);
    assert.equal(response.status, 303); assert.equal(await response.text(), "");
    const next = new URL(response.headers.get("location")!, "https://preview.local");
    assert.equal(next.pathname, "/signin"); assert.equal(next.searchParams.get("next"), "/jobs?q=paypal");
    assert.match(response.headers.get("cache-control")!, /private, no-store/);
  }
  for (const path of ["/jobs/soft-paypal", "/jobs/missing-job"]) {
    const response = await handleRequest(new Request("https://preview.local" + path, { headers: { cookie: "__Host-naukri247_session=arbitrary" } }), snapshot, apiEnv, apiFetch);
    assert.equal(response.status, 303); assert.equal(await response.text(), "");
    const next = new URL(response.headers.get("location")!, "https://preview.local");
    assert.equal(next.pathname, "/signin"); assert.equal(next.searchParams.get("next"), path);
  }
  for (const identity of [{ authenticated: true, username: "unit.member", onboarding: true, profilePrompt: false }, { authenticated: false }, { authenticated: true, username: null }]) {
    const response = await handleRequest(new Request("https://preview.local/jobs"), snapshot, apiEnv, async () => Response.json(identity));
    assert.equal(response.status, 303); assert.equal(await response.text(), "");
  }
  const nudge = await handleRequest(new Request("https://preview.local/jobs?q=paypal"), snapshot, apiEnv, async () => Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: true }));
  assert.match(nudge.headers.get("location")!, /^\/accounts\/welcome\?/);
  const authed = await get("/jobs"); assert.equal(authed.status, 200); assert.match(authed.headers.get("set-cookie")!, /Max-Age=2592000/); assert.equal(authed.headers.get("vary"), "Cookie");
});

test("the private catalog uses export age and reevaluates seven IST days across midnight", async () => {
  const exported = "2026-12-05T15:30:00Z";
  const before = Date.parse("2026-12-05T18:29:59.999Z");
  const rows = outageRows(null).slice(0, 3);
  rows[0]!.title = "Private marker, day seven";
  rows[0]!.lastCheckedAt = "2026-11-27T18:30:00Z"; // 2026-11-28, 00:00 IST
  rows[1]!.title = "Private marker, day eight";
  rows[1]!.lastCheckedAt = "2026-11-27T18:29:59.999Z";
  rows[2]!.title = "Private marker, no confirmation";
  const payload = outagePayload(exported, rows);
  let reads = 0;
  const upstream: typeof fetch = async (input, init) => {
    if (new URL(String(input)).pathname === OUTAGE_CATALOG_PATH) {
      reads++;
      assert.equal(new Headers(init?.headers).get("cookie"), unitCookie);
      assert.equal(init?.cache, "no-store");
      assert.equal(new Headers(init?.headers).get("x-naukri247-publication"), "2");
      const response = outageResponse(payload);
      // Fetch exposes the decoded body while the headers can still describe the wire encoding.
      response.headers.set("content-encoding", "gzip");
      response.headers.set("content-length", "64");
      return response;
    }
    return jobsAnswer(503)(input, init);
  };
  const read = (path: string, now: number) => handleRequest(
    new Request("https://preview.local" + path, { headers: { cookie: unitCookie } }), snapshot, apiEnv, upstream,
    undefined, () => now,
  );
  const list = await read("/jobs", before);
  assert.equal(list.status, 200);
  assert.match(list.headers.get("cache-control")!, /private, no-store/);
  const html = await list.text();
  assert.match(html, /Private marker, day seven/);
  assert.doesNotMatch(html, /Private marker, day eight|no confirmation/);
  assert.match(html, /saved list, updated/);
  const noResults = await (await read("/jobs?q=missing", before)).text();
  assert.ok(noResults.includes(EMPTY_FILTERS_MESSAGE));
  assert.doesNotMatch(noResults, /saved list, updated/);
  const detail = await read("/jobs/9001", before);
  assert.equal(detail.status, 200);
  assert.match(await detail.text(), /Private marker, day seven/);
  assert.equal(reads, 3); // detail and its side list share one read
  for (const path of ["/jobs", "/jobs/9001", "/jobs/9002"]) {
    const next = await read(path, before + 1);
    assert.equal(next.status, 503);
    assert.doesNotMatch(await next.text(), /Private marker|saved list, updated/);
  }
  const aged = await get("/jobs?type=internship", "", jobsAnswer(503));
  assert.match(await aged.text(), /saved list, updated 2 hours ago/);
});

const SUPPRESSED_PATH = "/api/tracker/suppressed";

function visibilityUpstream(reply: () => Response, liveDetail = false): typeof fetch {
  return async (input, init) => {
    const path = new URL(String(input)).pathname;
    if (path === SUPPRESSED_PATH) return reply();
    if (liveDetail && path === "/api/jobs/soft-paypal") return apiFetch(input, init);
    return jobsAnswer(503)(input, init);
  };
}

test("valid visibility results filter saved Browse, fragments and the side list", async () => {
  const upstream = visibilityUpstream(() => Response.json(["9001", "9002"]));
  for (const [path, headers] of [
    ["/jobs", {}],
    ["/jobs", { "x-naukri247-results": "1" }],
    ["/jobs/9003", {}],
  ] as const) {
    const result = await handleRequest(new Request("https://preview.local" + path, {
      headers: { ...headers, cookie: unitCookie },
    }), snapshot, apiEnv, upstream);
    assert.equal(result.status, 200);
    const body = await result.text();
    assert.match(body, /saved list, updated/);
    assert.match(body, /Junior Tester/);
    assert.doesNotMatch(body, /Sr Software Engineer|Platform Engineer/);
  }
  const empty = await get("/jobs", "", visibilityUpstream(() =>
    Response.json(outageRows(null).map((job) => job.id))));
  assert.equal(empty.status, 200);
  assert.match(await empty.text(), /0 jobs/);
});

test("an unavailable or malformed visibility lookup keeps offline browse cards out of the response", async () => {
  for (const reply of [
    () => { throw new Error("tracker offline"); },
    () => new Response(null, { status: 503 }),
    () => new Response("[", { headers: { "content-type": "application/json" } }),
    () => new Response("[]"),
    () => Response.json({ hidden: [] }),
    () => Response.json(["9001", 9002]),
    () => Response.json(["9001", "invalid"]),
  ]) {
    const upstream = visibilityUpstream(reply, true);
    const result = await get("/jobs", "", upstream);
    assert.equal(result.status, 503);
    const browse = await result.text();
    assert.match(browse, /Job list unavailable/);
    assert.doesNotMatch(browse, /Junior Tester|saved list, updated/);
    const side = await get("/jobs/soft-paypal", "", upstream);
    assert.equal(side.status, 200);
    const shell = await side.text();
    assert.match(shell, /Sr Software Engineer/);
    assert.match(shell, /there&#39;s no saved list to show/);
    assert.doesNotMatch(shell, /Junior Tester|saved list, updated/);
  }
});

test("a later visibility denial closes fragments and detail shells after a successful catalog read", async () => {
  for (const [status, destination] of [[401, "/signin"], [403, "/signin"], [409, "/accounts/welcome"]] as const) {
    for (const [path, headers] of [
      ["/jobs", { "x-naukri247-results": "1" }],
      ["/jobs/9001", {}],
      ["/jobs/9001", { "x-naukri247-panel": "1" }],
      ["/jobs/9001?layout=job", {}],
      ["/jobs/soft-paypal", {}],
    ] as const) {
      const seen: string[] = [];
      const result = await handleRequest(new Request("https://preview.local" + path, {
        headers: { ...headers, cookie: unitCookie },
      }), snapshot, apiEnv, async (input, init) => {
        seen.push(new URL(String(input)).pathname);
        return visibilityUpstream(() => new Response(null, { status }), true)(input, init);
      });
      assert.ok(seen.indexOf(OUTAGE_CATALOG_PATH) >= 0);
      assert.ok(seen.indexOf(SUPPRESSED_PATH) > seen.indexOf(OUTAGE_CATALOG_PATH));
      assert.equal(result.status, 303);
      const location = new URL(result.headers.get("location")!, "https://preview.local");
      assert.equal(location.pathname, destination);
      assert.equal(location.searchParams.get("notice"), status === 403 ? "account_unavailable" : null);
      assert.equal(await result.text(), "");
    }
  }
});

test("the initial waiting stream releases only the visibility-checked result or the closed response", async () => {
  for (const status of [200, 401, 403, 409, 503]) {
    let release!: () => void;
    const held = new Promise<void>((resolve) => { release = resolve; });
    const response = await handleRequest(new Request("https://preview.local/jobs", {
      headers: { cookie: unitCookie, "sec-fetch-mode": "navigate" },
    }), snapshot, apiEnv, async (input, init) => {
      if (new URL(String(input)).pathname === "/api/jobs") await held;
      return visibilityUpstream(() => status === 200 ? Response.json(["9001"]) : new Response(null, { status }))(input, init);
    });
    const read = response.body!.getReader();
    const decoder = new TextDecoder();
    try {
      const waiting = decoder.decode((await read.read()).value);
      assert.match(waiting, /data-initial-jobs/);
      assert.doesNotMatch(waiting, /Sr Software Engineer|Junior Tester/);
    } finally {
      release();
    }
    let html = "";
    for (;;) {
      const next = await read.read();
      if (next.done) break;
      html += decoder.decode(next.value);
    }
    assert.doesNotMatch(html, /Sr Software Engineer/);
    if (status === 200) {
      assert.match(html, /Junior Tester/);
    } else {
      assert.doesNotMatch(html, /Junior Tester|saved list, updated/);
      assert.match(html, status === 503 ? /Job list unavailable/ : /Continue to sign-in/);
      if (status === 409) assert.match(html, /accounts\/welcome/);
      if (status === 403) assert.match(html, /notice=account_unavailable/);
    }
  }
});

test("a corrupt, partial, unknown or future-dated catalog cannot supply a saved row", async () => {
  const exported = new Date(Date.now() - 3_600_000).toISOString();
  const payload = outagePayload(exported);
  const job = payload.jobs[0]!;
  for (const response of [
    () => outageResponse(payload, "a".repeat(64)),
    () => {
      const response = outageResponse(payload);
      response.headers.set("content-length", String(Number(response.headers.get("content-length")) + 1));
      return response;
    },
    () => outageResponse({ ...payload, schemaVersion: 2 }),
    () => outageResponse({ ...payload, refreshedAt: new Date(Date.now() + 60_000).toISOString() }),
    () => outageResponse({ ...payload, exportedAt: "2026-11-31T00:00:00Z" }),
    () => outageResponse({ ...payload, jobs: payload.jobs.slice(1) }),
    () => outageResponse({ ...payload, jobs: [payload.jobs[1], ...payload.jobs.slice(1)] }),
    () => outageResponse({ ...payload, jobs: [{ ...job, lastCheckedAt: "garbage" }, ...payload.jobs.slice(1)] }),
    () => outageResponse({ ...payload, jobs: [{ ...job, lastCheckedAt: new Date(Date.now() + 1000).toISOString() }, ...payload.jobs.slice(1)] }),
    () => outageResponse({ ...payload, jobs: [{ ...job, description: "Private marker" }, ...payload.jobs.slice(1)] }),
    () => outageResponse({ ...payload, jobs: [{ ...job, title: "\u00a0\ufeff" }, ...payload.jobs.slice(1)] }),
    () => outageResponse({ ...payload, jobs: [{ ...job, locations: ["\u202f\u3000"] }, ...payload.jobs.slice(1)] }),
    () => new Response('{"jobs":[', { headers: { "content-type": "application/json", "x-naukri247-snapshot-sha256": "a".repeat(64) } }),
    () => new Response(null, { headers: { "content-type": "application/json", "content-length": "8388609", "x-naukri247-snapshot-sha256": "a".repeat(64) } }),
  ]) {
    const result = await get("/jobs", "", async (input, init) =>
      new URL(String(input)).pathname === OUTAGE_CATALOG_PATH ? response() : jobsAnswer(503)(input, init));
    assert.equal(result.status, 503);
    assert.doesNotMatch(await result.text(), /Sr Software Engineer|Private marker|saved list, updated/);
  }
});

test("the catalog is fetched only after a valid session and a qualifying jobs error", async () => {
  for (const [path, session, jobsStatus] of [
    ["/", undefined, 503], ["/coverage", undefined, 503], ["/jobs/9001", undefined, 503],
    ["/jobs", undefined, 503], ["/jobs", 503, 503], ["/jobs/9001", 503, 503],
    ["/jobs", 401, 503], ["/jobs/9001", 401, 503], ["/jobs", 403, 503],
    ["/jobs", 200, 401], ["/jobs", 200, 403], ["/jobs", 200, 409], ["/jobs", 200, 429],
    ["/jobs", 200, 200], ["/jobs/9001", 200, 404], [OUTAGE_CATALOG_PATH, 200, 200],
  ] as const) {
    let reads = 0;
    const response = await handleRequest(new Request("https://preview.local" + path, {
      headers: session === undefined ? {} : { cookie: unitCookie },
    }), snapshot, apiEnv, async (input, init) => {
      const api = new URL(String(input)).pathname;
      if (api === OUTAGE_CATALOG_PATH) { reads++; return fixtureOutage(); }
      if (api === "/api/auth/me" && session !== undefined && session !== 200) return new Response(null, { status: session });
      return jobsStatus === 200 ? apiFetch(input, init) : jobsAnswer(jobsStatus)(input, init);
    });
    assert.equal(reads, 0, path);
    assert.doesNotMatch(await response.text(), /saved list, updated/);
    if (path === OUTAGE_CATALOG_PATH) assert.equal(response.status, 404);
  }
  for (const status of [401, 403, 409] as const) {
    const outcome = await get("/jobs/9001", "", async (input, init) =>
      new URL(String(input)).pathname === OUTAGE_CATALOG_PATH ? new Response(null, { status }) : jobsAnswer(503)(input, init));
    assert.equal(outcome.status, 303);
    assert.equal(await outcome.text(), "");
  }
});

test("signed-out single job is title and company, then a safe sign-in return", async () => {
  const seen: string[] = [];
  const upstream: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    seen.push(url.pathname);
    assert.equal(new Headers(init?.headers).get("cookie") ?? "", "");
    return apiFetch(input, init);
  };
  const page = await handleRequest(new Request("https://preview.local/jobs/soft-paypal"), snapshot, apiEnv, upstream);
  assert.equal(page.status, 200);
  assert.match(page.headers.get("cache-control") ?? "", /private, no-store/);
  assert.equal(page.headers.get("vary"), "Cookie");
  assert.equal(page.headers.get("x-robots-tag"), "noindex");
  const html = await page.text();
  assert.match(html, /<meta name="robots" content="noindex">/);
  assert.match(html, /<meta property="og:title" content="Sr Software Engineer">/);
  assert.match(html, /<meta property="og:description" content="PayPal">/);
  assert.match(html, /<meta property="og:site_name" content="naukri24x7">/);
  assert.match(html, /<meta property="og:url" content="https:\/\/preview\.local\/jobs\/soft-paypal">/);
  assert.match(html, /<article class="shared-preview">/);
  assert.match(html, /<h1>Sr Software Engineer<\/h1>/);
  assert.match(html, /Sign in to see the full job and apply/);
  assert.match(html, /href="\/signin\?next=%2Fjobs%2Fsoft-paypal"/);
  assert.match(html, /href="\/signup\?next=%2Fjobs%2Fsoft-paypal"/);
  assert.match(html, /naukri<span>24x7<\/span>/);
  assert.ok(html.includes(FOOTER_DISCLAIMER));
  for (const forbidden of ["Bengaluru", "example.com", "Apply on the company", "About the job", "<dt>Location", "<dt>Experience", "<dt>Pay", "Naukri24x7 suggested", "₹", "Platform Engineer", "Cisco", "Hyderabad", 'class="detail"', 'class="card"', 'class="job-split"', "og:description\" content=\"Sr"]) {
    assert.equal(html.includes(forbidden), false, forbidden);
  }
  assert.deepEqual(seen, ["/api/jobs/soft-paypal/preview"]);

  const markup = await text(await handleRequest(new Request("https://preview.local/jobs/soft-html"), snapshot, apiEnv, apiFetch));
  assert.match(markup, /Designer &lt;b&gt;bold&lt;\/b&gt;/);
  assert.equal(markup.includes("<b>bold</b>"), false);
  assert.equal(markup.includes("example.com/jobs/safe"), false);
  assert.equal(markup.includes("Delhi NCR"), false);

  const back = await text(await handleRequest(new Request("https://preview.local/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal"), snapshot, apiEnv, apiFetch));
  assert.match(back, /next=%2Fjobs%2Fsoft-paypal%3Ffrom%3D%252Fjobs%253Fq%253Dpaypal/);
  const evil = await text(await handleRequest(new Request("https://preview.local/jobs/soft-paypal?from=https://evil.example"), snapshot, apiEnv, apiFetch));
  assert.equal(evil.includes("evil.example"), false);
  assert.match(evil, /href="\/signin\?next=%2Fjobs%2Fsoft-paypal"/);

  const missing = await handleRequest(new Request("https://preview.local/jobs/missing-job"), snapshot, apiEnv, apiFetch);
  assert.equal(missing.status, 404);
  const missingHtml = await missing.text();
  assert.match(missingHtml, /This job isn&#39;t open any more/);
  assert.equal(missingHtml.includes("PayPal"), false);
  assert.equal(missingHtml.includes("Platform Engineer"), false);
  assert.equal(missingHtml.includes('class="shared-preview"'), false);

  const leaky: typeof fetch = async (input) => {
    const url = new URL(String(input));
    if (url.pathname.endsWith("/preview")) {
      return Response.json({ title: "Sr Software Engineer", company: "PayPal", description: "SECRET ROLE", applyUrl: "https://example.com/jobs/paypal", locations: ["Bengaluru"] });
    }
    return apiFetch(input);
  };
  const refused = await handleRequest(new Request("https://preview.local/jobs/soft-paypal"), snapshot, apiEnv, leaky);
  assert.equal(refused.status, 503);
  const refusedHtml = await refused.text();
  assert.match(refusedHtml, /Job unavailable right now/);
  for (const forbidden of ["SECRET ROLE", "example.com", "Bengaluru", "PayPal", "Sr Software Engineer", 'class="shared-preview"']) {
    assert.equal(refusedHtml.includes(forbidden), false, forbidden);
  }

  const down = await handleRequest(new Request("https://preview.local/jobs/soft-paypal"), snapshot, apiEnv, async () => { throw new Error("offline"); });
  assert.equal(down.status, 503);
  const downHtml = await down.text();
  assert.match(downHtml, /We can&#39;t reach our servers right now\. Try again in a moment\./);
  assert.equal(downHtml.includes("saved list"), false);
  assert.equal(downHtml.includes("example.com"), false);
  assert.equal(downHtml.includes("PayPal"), false);

  const limited = await handleRequest(new Request("https://preview.local/jobs/soft-paypal"), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname.endsWith("/preview")) return Response.json({ code: "too_many_searches" }, { status: 429, headers: { "retry-after": "17" } });
    return apiFetch(input);
  });
  assert.equal(limited.status, 429);
  assert.equal(limited.headers.get("retry-after"), "17");
  const limitedHtml = await limited.text();
  assert.match(limitedHtml, /You&#39;re searching very quickly/);
  assert.equal(limitedHtml.includes("PayPal"), false);

  const list = await handleRequest(new Request("https://preview.local/jobs?q=paypal"), snapshot, apiEnv, apiFetch);
  assert.equal(list.status, 303);
  assert.equal(new URL(list.headers.get("location")!, "https://preview.local").searchParams.get("next"), "/jobs?q=paypal");

  for (const [identity, target] of [
    [async () => Response.json({ authenticated: true, username: "unit.member", onboarding: true, profilePrompt: false }), /^\/signin\?next=%2Fjobs%2Fsoft-paypal&notice=unavailable$/],
    [async () => Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: true }), /^\/accounts\/welcome\?next=%2Fjobs%2Fsoft-paypal$/],
    [async () => Response.json({ code: "account_unavailable" }, { status: 403 }), /^\/signin\?next=%2Fjobs%2Fsoft-paypal&notice=account_unavailable$/],
    [async () => Response.json({ code: "signed_out" }, { status: 401 }), /^\/signin\?next=%2Fjobs%2Fsoft-paypal$/],
  ] as const) {
    const response = await handleRequest(new Request("https://preview.local/jobs/soft-paypal", { headers: { cookie: unitCookie } }), snapshot, apiEnv, identity);
    assert.equal(response.status, 303);
    assert.match(response.headers.get("location")!, target);
    assert.equal(await response.text(), "");
  }

  const signed = await text(await get("/jobs/soft-paypal"));
  assert.match(signed, /Apply on the company site/);
  assert.match(signed, /href="https:\/\/example.com\/jobs\/paypal"/);
  assert.equal(signed.includes('class="shared-preview"'), false);
  assert.equal(signed.includes("og:title"), false);
  assert.equal(signed.includes("Sign in to see the full job and apply"), false);
});

test("missing/offline backend and safe return targets fail closed without job HTML", async () => {
  for (const env of [publicEnv, apiEnv]) {
    const response = await handleRequest(new Request("https://preview.local/jobs/soft-paypal", { headers: { cookie: unitCookie } }), snapshot, env, async () => { throw new Error("offline"); });
    assert.equal(response.status, 303); assert.match(response.headers.get("location")!, /^\/signin\?/); assert.equal(await response.text(), "");
  }
  assert.equal(safeAdminNext("/admin"), "/admin");
  assert.equal(safeAdminNext("/admin/invite"), "/admin/invite");
  assert.equal(safeAdminNext("/admin/sections/approvals"), "/admin/sections/approvals");
  for (const bad of ["https://evil.test/admin/sections/approvals", "//evil.test/admin", "/admin/sections/../jobs", "/admin/sections/approvals?x=1", "/admin/sections/approvals#frag", "/admin/sections/approvals\\x", "/jobs"]) {
    assert.equal(safeAdminNext(bad), "/admin");
  }
  for (const next of ["https://evil.test/jobs", "//evil.test/jobs", "/api/auth/me", "/jobs/../signin", "/jobs#fragment", "/jobs\\evil"]) assert.equal(safeJobNext(next), "/jobs");
  assert.equal(safeJobNext("/accounts"), "/accounts");
  assert.equal(safeJobNext("/admin"), "/admin");
  assert.equal(safeJobNext("/admin/invite"), "/admin/invite");
  assert.equal(safeJobNext("/admin/sections/catalog"), "/admin/sections/catalog");
  assert.equal(safeJobNext("/admin/sections/../jobs"), "/jobs");
  assert.equal(safeJobNext("/admin?owner=1"), "/jobs");
  assert.equal(safeJobNext("/accounts?next=https://evil.test"), "/jobs");
  assert.equal(safeJobNext("/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal"), "/jobs/soft-paypal?from=%2Fjobs%3Fq%3Dpaypal");
  assert.equal(safeJobNext("/jobs/soft-paypal?layout=job&from=%2Fjobs%3Fq%3Dpaypal"), "/jobs/soft-paypal?layout=job&from=%2Fjobs%3Fq%3Dpaypal");
  const overlong = "/jobs/" + "a".repeat(64) + "?from=" + encodeURIComponent("/jobs?q=" + "b".repeat(450));
  assert.ok(overlong.length > 500);
  assert.equal(safeJobNext(overlong), "/jobs");
});

test("sign-in keeps the job and drops list context that is unsupported or overlong", async () => {
  const fit = "/jobs?q=paypal&field=software_it";
  assert.equal(jobSignInReturn("/jobs/soft-paypal", fit), "/jobs/soft-paypal?from=" + encodeURIComponent(fit));
  assert.equal(jobSignInReturn("/jobs/soft-paypal", null), "/jobs/soft-paypal");
  for (const unsupported of ["/profile", "/jobs/other", "https://evil.example/jobs?q=paypal", "/jobs?q=paypal&q=other", "//evil.example/jobs", "/jobs#fragment"]) {
    assert.equal(jobSignInReturn("/jobs/soft-paypal", unsupported), "/jobs/soft-paypal", unsupported);
  }
  assert.equal(jobSignInReturn("/jobs/soft-paypal", "/jobs?q=paypal&next=/admin"), "/jobs/soft-paypal?from=" + encodeURIComponent("/jobs?q=paypal"));
  assert.equal(jobSignInReturn("/jobs/soft-paypal", fit, "job"), "/jobs/soft-paypal?layout=job&from=" + encodeURIComponent(fit));
  assert.equal(jobSignInReturn("/jobs/soft-paypal", null, "job"), "/jobs/soft-paypal?layout=job");
  assert.equal(jobSignInReturn("/jobs/soft-paypal", fit, "other"), "/jobs/soft-paypal?from=" + encodeURIComponent(fit));
  const longList = "/jobs?q=" + "a".repeat(480);
  assert.ok(("/jobs/soft-paypal?from=" + encodeURIComponent(longList)).length > 500);
  assert.equal(jobSignInReturn("/jobs/soft-paypal", longList), "/jobs/soft-paypal");
  assert.equal(jobSignInReturn("/jobs/soft-paypal", longList, "job"), "/jobs/soft-paypal?layout=job");

  const kept = await text(await handleRequest(new Request("https://preview.local/jobs/soft-paypal?from=" + encodeURIComponent(fit)), snapshot, apiEnv, apiFetch));
  assert.match(kept, /href="\/signin\?next=%2Fjobs%2Fsoft-paypal%3Ffrom%3D%252Fjobs%253Fq%253Dpaypal%2526field%253Dsoftware_it"/);

  const dropped = await text(await handleRequest(new Request("https://preview.local/jobs/soft-paypal?from=" + encodeURIComponent(longList)), snapshot, apiEnv, apiFetch));
  assert.match(dropped, /href="\/signin\?next=%2Fjobs%2Fsoft-paypal"/);
  assert.equal(dropped.includes("aaaa"), false);

  const expired = async (from: string) => {
    const response = await handleRequest(new Request("https://preview.local/jobs/soft-paypal?from=" + encodeURIComponent(from), { headers: { cookie: unitCookie } }), snapshot, apiEnv, async () => Response.json({ code: "signed_out" }, { status: 401 }));
    assert.equal(response.status, 303);
    assert.equal(await response.text(), "");
    return new URL(response.headers.get("location")!, "https://preview.local").searchParams.get("next");
  };
  assert.equal(await expired(fit), "/jobs/soft-paypal?from=" + encodeURIComponent(fit));
  assert.equal(await expired(longList), "/jobs/soft-paypal");
  assert.equal(await expired("/profile"), "/jobs/soft-paypal");
  const expiredStandalone = await handleRequest(new Request("https://preview.local/jobs/soft-paypal?layout=job&from=" + encodeURIComponent(fit), { headers: { cookie: unitCookie } }), snapshot, apiEnv, async () => Response.json({ code: "signed_out" }, { status: 401 }));
  assert.equal(expiredStandalone.status, 303);
  assert.equal(await expiredStandalone.text(), "");
  assert.equal(new URL(expiredStandalone.headers.get("location")!, "https://preview.local").searchParams.get("next"), "/jobs/soft-paypal?layout=job&from=" + encodeURIComponent(fit));
});

test("a shared link opens that job's panel after sign-in, with or without list context", async () => {
  const open = async (from: string) => {
    const shared = await handleRequest(new Request("https://preview.local/jobs/soft-paypal?from=" + encodeURIComponent(from)), snapshot, apiEnv, apiFetch);
    assert.equal(shared.status, 200);
    const html = await shared.text();
    assert.match(html, /class="shared-preview"/);
    assert.match(html, /<h1>Sr Software Engineer<\/h1>/);
    const href = html.match(/href="(\/signin\?[^"]+)"/);
    if (href === null || href[1] === undefined) throw new Error("missing sign-in link");
    const next = new URL(href[1], "https://preview.local").searchParams.get("next");
    if (next === null) throw new Error("missing sign-in return");
    assert.equal(next, jobSignInReturn("/jobs/soft-paypal", from));
    const signed = await handleRequest(new Request("https://preview.local" + next, { headers: { cookie: unitCookie } }), snapshot, apiEnv, apiFetch);
    assert.equal(signed.status, 200);
    const panel = await signed.text();
    assert.match(panel, /id="job-panel"/);
    assert.match(panel, /id="job-panel-title">Sr Software Engineer/);
    assert.match(panel, /Apply on the company site/);
    assert.equal(panel.includes('class="shared-preview"'), false);
    assert.equal(panel.includes("og:title"), false);
    return panel;
  };
  const normal = await open("/jobs?q=paypal&type=internship&page=2");
  assert.match(normal, /href="\/jobs\?q=paypal&amp;type=internship&amp;page=2" data-panel-close/);
  const invalid = await open("/profile");
  assert.match(invalid, /href="\/jobs" data-panel-close/);
  assert.equal(invalid.includes("from=%2Fprofile"), false);
  assert.equal(invalid.includes("from=/profile"), false);
  const overlong = await open("/jobs?q=" + "a".repeat(480));
  assert.match(overlong, /href="\/jobs" data-panel-close/);
  assert.equal(overlong.includes("aaaa"), false);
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
  const response = await handleRequest(new Request("https://preview.local/theme", { method: "POST", headers: { Origin: "https://evil.test", "Content-Type": "application/x-www-form-urlencoded" }, body: "theme=light&next=/jobs" }), snapshot, publicEnv);
  assert.equal(response.status, 403);
  assert.equal(response.headers.has("set-cookie"), false);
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
      assert.equal(html.includes("function profileClient"), path === "/accounts/welcome" || path === "/profile" || path === "/jobs" || path === "/jobs/soft-paypal", path);
    }
  }
  assert.ok((await renderFailure().text()).includes(FOOTER_DISCLAIMER));
  const unavailable = await handleRequest(new Request("https://preview.local/"), { ok: false }, publicEnv);
  assert.equal(unavailable.status, 200);
  assert.match(await renderFailure().text(), /<title>[^<]*naukri24x7[^<]*<\/title>/);
  const html = await unavailable.text();
  assert.match(html, /Live job totals are temporarily unavailable/);
  assert.match(html, /<title>[^<]*naukri24x7[^<]*<\/title>/);
  assert.match(html, /naukri<span>24x7<\/span>/);
  const icon = await text(await get("/favicon.svg"));
  assert.match(icon, />24x7<\/text>/);
});

 test("signed-in home redirects to jobs and app chrome has no marketing or auth links",async()=>{const home=await get("/");assert.equal(home.status,303);assert.equal(home.headers.get("location"),"/jobs");for(const path of ["/jobs","/profile","/accounts","/privacy"]){const html=await text(await get(path));const header=html.slice(html.indexOf('<header'),html.indexOf('</header>'));assert.match(header,/href="\/jobs">naukri/);assert.match(header,/Account settings/);assert.match(header,/id="header-signout"/);assert.doesNotMatch(header,/Sign in|Sign up|How it works|Features|Roles|Questions/);}});

test("D-072 black and orange tokens, theme-color and favicon", async () => {
  const dark = await text(await anonymousHome());
  assert.match(dark, /data-theme="dark"/);
  assert.match(dark, /name="theme-color" content="#101012"/);
  assert.match(dark, /--bg: #101012;/);
  assert.match(dark, /--surface: #18181b;/);
  assert.match(dark, /--surface-2: #202024;/);
  assert.match(dark, /--accent: #ff7438;/);
  assert.match(dark, /--control: #ff7438;/);
  assert.match(dark, /html\[data-theme="light"\]/);
  assert.match(dark, /--accent: #9a3412;/);
  assert.match(dark, /--bg: #f4f4f5;/);
  assert.match(dark, /--line: #303035;/);
  assert.match(dark, /--edge: #8a8a96;/);
  assert.match(dark, /--line: #d4d4d8;/);
  assert.match(dark, /--edge: #6a6a74;/);
  assert.match(dark, /url\("\/check\.svg"\)/);
  assert.match(dark, /url\("\/check-light\.svg"\)/);
  assert.equal(dark.includes("data:image"), false);
  const home = await anonymousHome();
  const policy = home.headers.get("content-security-policy") ?? "";
  assert.match(policy, /img-src 'self'/);
  assert.equal(policy.includes("data:"), false);
  const light = await text(await get("/signin", "naukri247_theme=light"));
  assert.match(light, /data-theme="light"/);
  assert.match(light, /name="theme-color" content="#f4f4f5"/);
  for (const retired of ["#15110f", "#ff9b57", "#f6efe8", "#ffc391", "#211813", "#8d4826", "#3b2112", "#ffb77f", "#080604"]) {
    assert.equal(dark.includes(retired), false, retired);
    assert.equal(light.includes(retired), false, retired);
  }
  const icon = await text(await get("/favicon.svg"));
  assert.match(icon, /fill="#101012"/);
  assert.match(icon, /fill="#ff7438"/);
  assert.match(icon, />24x7<\/text>/);
  assert.equal(icon.includes("#ff9b57"), false);
  const mark = await text(await get("/check.svg"));
  assert.equal(mark.includes("data:"), false);
  assert.match(mark, /stroke="#101012"/);
  assert.match(mark, /M2 6\.2 4\.6 9 10 3/);
  const lightMark = await text(await get("/check-light.svg"));
  assert.match(lightMark, /stroke="#ffffff"/);
  assert.match(lightMark, /M2 6\.2 4\.6 9 10 3/);
  assert.equal((await get("/check.svg")).headers.get("content-type"), "image/svg+xml; charset=utf-8");
});

test("profile opens on the saved view and drops every query except edit=1", async () => {
  const viewResponse = await get("/profile");
  assert.match(viewResponse.headers.get("cache-control") ?? "", /private, no-store/);
  const viewHtml = await text(viewResponse);
  const view = viewHtml.slice(0, viewHtml.indexOf("<script"));
  assert.match(view, /Your profile/);
  assert.match(view, /Loading your profile/);
  assert.equal(view.includes("Build your profile"), false);
  assert.equal(view.includes("Upload resume"), false);
  const edit = (await text(await get("/profile?edit=1"))).split("<script")[0]!;
  assert.match(edit, /Build your profile/);
  assert.match(edit, /Upload resume/);
  const leaked = await get("/profile?name=Secret+Person&city=Delhi");
  assert.equal(leaked.status, 303);
  assert.equal(leaked.headers.get("location"), "/profile");
  assert.equal(await leaked.text(), "");
  const mixed = await get("/profile?edit=1&email=person@example.test");
  assert.equal(mixed.status, 303);
  assert.equal(mixed.headers.get("location"), "/profile?edit=1");
  const jobs = await text(await get("/jobs"));
  assert.match(jobs, /id="open-profile"/);
  assert.match(jobs, /href="\/profile"/);
});

test("a slow verified Jobs document streams the waiting mark before its single list read finishes", async () => {
  const document = new Request("https://preview.local/jobs", {
    headers: { cookie: unitCookie, "sec-fetch-mode": "navigate" },
  });
  let finish!: () => void;
  const held = new Promise<void>((resolve) => { finish = resolve; });
  let reads = 0;
  const upstream: typeof fetch = async (input, init) => {
    if (new URL(String(input)).pathname === "/api/jobs") {
      reads++;
      await held;
    }
    return apiFetch(input, init);
  };
  const pending = handleRequest(document, snapshot, apiEnv, upstream);
  try {
    const response = await pending;
    assert.equal(response.headers.get("cache-control"), "private, no-store");
    const reader = response.body!.getReader();
    const decoder = new TextDecoder();
    const shell = decoder.decode((await reader.read()).value);
    assert.match(shell, /<div class="brand-wait" data-initial-jobs>/);
    assert.match(shell, /<p role="status">LOADING JOBS<\/p>/);
    assert.doesNotMatch(shell, /Sr Software Engineer|<main id="content"/);
    finish();
    const complete = decoder.decode((await reader.read()).value);
    assert.match(complete, /<main id="content" class="wrap">/);
    assert.match(complete, /Sr Software Engineer/);
    const nonce = /'nonce-([a-f0-9]+)'/.exec(response.headers.get("content-security-policy") ?? "")?.[1];
    assert.ok(nonce && complete.includes(`<script nonce="${nonce}">`));
    assert.equal((await reader.read()).done, true);
    assert.equal(reads, 1);
  } finally {
    finish();
  }
  const fast = await handleRequest(document, snapshot, apiEnv, apiFetch);
  assert.doesNotMatch(await fast.text(), /<div class="brand-wait" data-initial-jobs>/);
});

test("the Google navigation shell keeps the callback query out of its HTML and forwards cookies on completion", async () => {
  const oauth = "https://preview.local/api/auth/google/callback?code=fixture-code&state=fixture-state";
  const upstream: typeof fetch = async (input) => {
    const forwarded = new URL(String(input));
    assert.equal(forwarded.searchParams.get("code"), "fixture-code");
    return new Response(null, { status: 303, headers: {
      location: "/accounts",
      "set-cookie": "__Host-naukri247_session=fixture; Secure; HttpOnly; Path=/",
    } });
  };
  const shell = await handleRequest(new Request(oauth, { headers: { "sec-fetch-mode": "navigate" } }), snapshot, apiEnv, upstream);
  assert.equal(shell.status, 200);
  assert.equal(shell.headers.get("referrer-policy"), "no-referrer");
  const page = await shell.text();
  assert.match(page, /<div data-google-callback>/);
  assert.doesNotMatch(page, /fixture-code|fixture-state/);
  const finish = await handleRequest(new Request(oauth, { headers: { "x-naukri247-google-finish": "1" } }), snapshot, apiEnv, upstream);
  assert.equal(finish.status, 204);
  assert.equal(finish.headers.get("x-naukri247-next"), "/accounts");
  assert.match(finish.headers.get("set-cookie") ?? "", /__Host-naukri247_session=fixture/);
  assert.equal(await finish.text(), "");
});

test("owner dashboard is private, unlisted and fails closed", async () => {
  const signedOut = await handleRequest(new Request("https://preview.local/admin"), snapshot, apiEnv, async () => { throw new Error("signed out must not call the API"); });
  assert.equal(signedOut.status, 303);
  assert.equal(signedOut.headers.get("location"), "/signin?next=%2Fadmin");
  assert.equal(signedOut.headers.get("cache-control"), "private, no-store");
  assert.equal(signedOut.headers.get("referrer-policy"), "no-referrer");
  const deepSignedOut = await handleRequest(new Request("https://preview.local/admin/sections/approvals"), snapshot, apiEnv, async () => { throw new Error("signed out must not call the API"); });
  assert.equal(deepSignedOut.status, 303);
  assert.equal(deepSignedOut.headers.get("location"), "/signin?next=%2Fadmin%2Fsections%2Fapprovals");
  assert.match(deepSignedOut.headers.get("set-cookie") ?? "", /naukri247_next=%2Fadmin%2Fsections%2Fapprovals/);
  const deepInvalidSession = await handleRequest(new Request("https://preview.local/admin/sections/approvals?status=pending", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return new Response(JSON.stringify({ code: "signed_out" }), { status: 401 });
    return new Response(null, { status: 404 });
  });
  assert.equal(deepInvalidSession.status, 303);
  assert.equal(deepInvalidSession.headers.get("location"), "/signin?next=%2Fadmin%2Fsections%2Fapprovals");
  const deepTraversal = await handleRequest(new Request("https://preview.local/admin/sections/..%2Fjobs"), snapshot, apiEnv, async () => { throw new Error("invalid path must not call API"); });
  assert.notEqual(deepTraversal.headers.get("location"), "/signin?next=%2Fjobs");
  const query = await handleRequest(new Request("https://preview.local/admin?owner=1", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async () => { throw new Error("a query is not a privilege"); });
  assert.equal(query.status, 303);
  assert.equal(query.headers.get("location"), "/admin");
  assert.equal(query.headers.get("cache-control"), "private, no-store");
  const signupsByDay = Array.from({ length: 30 }, (_, index) => ({ date: new Date(Date.UTC(2026, 10, 8 + index)).toISOString().slice(0, 10), count: 0 }));
  const usageActivity = { population: "opt_in_jobs_open", collectionStartedAt: null, reportDay: "2026-12-06", openDay: "2026-12-07", windows: { dau: { start: "2026-12-06", end: "2026-12-06", days: 1 }, wau: { start: "2026-11-30", end: "2026-12-06", days: 7 }, mau: { start: "2026-11-07", end: "2026-12-06", days: 30 } }, dau: { status: "missing" }, wau: { status: "missing" }, mau: { status: "missing" }, dauOverMau: { status: "missing" } };
  const overview = { generatedAt: "2026-12-07T12:00:00Z", timezone: "Asia/Kolkata", windows: { days7: { start: "2026-12-01", end: "2026-12-07" }, days30: { start: "2026-11-08", end: "2026-12-07" } }, accounts: { verified: 1, newVerified: { days7: 0, days30: 0 }, signInActivity: { days7: 0, days30: 0 }, signupsByDay }, catalog: null, usageActivity };
  let ownerHeader: string | null = "unset";
  let overviewVersion: string | null = null;
  const upstream: typeof fetch = async (input, init) => {
    const url = new URL(String(input));
    const headers = new Headers(init?.headers);
    if (url.pathname === "/api/auth/me") return Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: true });
    if (url.pathname === "/api/admin/overview") {
      ownerHeader = headers.get("x-naukri247-owner");
      overviewVersion = headers.get("x-naukri247-overview");
      assert.equal(headers.get("cookie"), unitCookie);
      assert.equal(url.search, "");
      return Response.json(overview);
    }
    return Response.json({ code: "not_found" }, { status: 404 });
  };
  const page = await handleRequest(new Request("https://preview.local/admin", { headers: { cookie: unitCookie, "x-naukri247-owner": "1" } }), snapshot, apiEnv, upstream);
  assert.equal(page.status, 200);
  assert.equal(page.headers.get("cache-control"), "private, no-store");
  assert.equal(page.headers.get("referrer-policy"), "no-referrer");
  assert.equal(ownerHeader, null);
  assert.equal(overviewVersion, "2");
  const html = await page.text();
  const jobsOpen = html.indexOf("function recordJobsOpen");
  assert.ok(jobsOpen > 0);
  const gate = html.indexOf("collectionEnabled!==true", jobsOpen);
  const post = html.indexOf('method:"POST"', jobsOpen);
  assert.ok(gate > jobsOpen && post > gate);
  assert.match(html, /Owner dashboard — naukri24x7/);
  assert.match(html, /data-owner-state="ready"/);
  assert.match(html, /data-usage-activity="missing"/);
  assert.match(html, /Opt-in population/);
  assert.match(html, /Collection has not started/);
  const grid = html.slice(html.indexOf('class="owner-kpis"'), html.indexOf('class="usage-metrics"'));
  assert.equal(grid.includes("Daily active accounts"), false);
  assert.equal(html.includes('href="/admin"'), false);
  const denied = await handleRequest(new Request("https://preview.local/admin", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: false });
    return Response.json({ code: "forbidden", email: "secret@example.test" }, { status: 403 });
  });
  assert.equal(denied.status, 403);
  assert.equal(denied.headers.get("cache-control"), "private, no-store");
  const deniedHtml = await denied.text();
  assert.match(deniedHtml, /This page isn't available for this account/);
  assert.equal(deniedHtml.includes("secret@example.test"), false);
  const deniedMain = deniedHtml.slice(deniedHtml.indexOf("<main"), deniedHtml.indexOf("</main>"));
  assert.equal(deniedHtml.includes("Sign-in activity"), false);
  assert.equal(deniedMain.includes("Jobs activity"), false);
  assert.equal(deniedMain.includes("Daily active accounts"), false);
  assert.equal(deniedMain.includes("Opt-in population"), false);
});

test("an interrupted owner overview body is the private unavailable page", async () => {
  const upstream: typeof fetch = async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return Response.json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: false });
    if (url.pathname === "/api/admin/overview") {
      return new Response(new ReadableStream({
        start(controller) {
          controller.enqueue(new TextEncoder().encode('{"email":"secret@example.test"'));
          controller.error(new Error("interrupted secret@example.test"));
        },
      }), { status: 200, headers: { "content-type": "application/json" } });
    }
    return Response.json({ code: "not_found" }, { status: 404 });
  };
  const page = await handleRequest(new Request("https://preview.local/admin", { headers: { cookie: unitCookie } }), snapshot, apiEnv, upstream);
  assert.equal(page.status, 503);
  assert.equal(page.headers.get("cache-control"), "private, no-store");
  assert.equal(page.headers.get("referrer-policy"), "no-referrer");
  const html = await page.text();
  assert.match(html, /data-owner-state="unavailable"/);
  assert.match(html, /The owner dashboard is temporarily unavailable/);
  assert.equal(html.includes("secret@example.test"), false);
  assert.equal(html.includes("interrupted"), false);
  assert.equal(html.includes("Sign-in activity"), false);
});

test("a signed-in owner is sent to admin and the public job preview stays put", async () => {
  const owner: typeof fetch = async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") {
      return Response.json({ authenticated: true, username: "owner.ci", onboarding: false, profilePrompt: true, adminOnly: true, sessionId: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa" });
    }
    if (url.pathname.startsWith("/api/jobs")) {
      return Response.json({ title: "SECRET TITLE", company: "SECRET CO", description: "SECRET DESCRIPTION", jobs: [], total: 0 });
    }
    return Response.json({ code: "not_found" }, { status: 404 });
  };
  for (const path of ["/", "/accounts/welcome", "/jobs", "/jobs/soft-paypal", "/profile", "/tracker"]) {
    const response = await handleRequest(new Request("https://preview.local" + path, { headers: { cookie: unitCookie } }), snapshot, apiEnv, owner);
    assert.equal(response.status, 303, path);
    assert.equal(response.headers.get("location"), "/admin", path);
    assert.equal(response.headers.get("cache-control"), "private, no-store", path);
    assert.equal(await response.text(), "", path);
  }
  const prefetch = await handleRequest(new Request("https://preview.local/jobs/soft-paypal", {
    headers: { cookie: unitCookie, "x-naukri247-panel": "1", "x-naukri247-prefetch": "1" },
  }), snapshot, apiEnv, owner);
  assert.equal(prefetch.status, 401);
  assert.equal(prefetch.headers.get("cache-control"), "private, no-store");
  assert.equal((await prefetch.text()).includes("SECRET"), false);
  const accounts = await handleRequest(new Request("https://preview.local/accounts", { headers: { cookie: unitCookie } }), snapshot, apiEnv, owner);
  assert.equal(accounts.status, 200);
  const header = await accounts.text();
  const nav = header.slice(header.indexOf("<header"), header.indexOf("</header>"));
  assert.match(nav, /href="\/admin"[^>]*>Admin/);
  assert.match(nav, /Account settings/);
  assert.match(nav, /id="header-signout"/);
  assert.equal(nav.includes(">Jobs<"), false);
  assert.equal(nav.includes(">Profile<"), false);
  assert.equal(nav.includes(">Tracker<"), false);
  const signedOut = await get("/jobs/soft-paypal");
  assert.equal(signedOut.status, 200);
  assert.equal(signedOut.headers.get("location"), null);
  assert.equal((await signedOut.text()).includes("SECRET"), false);
});

test("pending Terms take precedence over signed-in pages and onboarding but leave legal links public", async () => {
  const upstream: typeof fetch = async input => new URL(String(input)).pathname === "/api/auth/me"
    ? Response.json({ authenticated: true, username: "pending.user", acceptanceRequired: true, profilePrompt: true })
    : Response.json({ code: "acceptance_required" }, { status: 403 });
  for (const [path, next] of [
    ["/profile?edit=1", "/profile?edit=1"], ["/jobs?q=java", "/jobs?q=java"], ["/admin", "/admin"], ["/admin/invite", "/admin/invite"],
    ["/accounts", "/accounts"], ["/signin?next=//invalid.test", "/jobs"], ["/signin?next=%2Fprofile", "/profile"],
  ] as const) {
    const response = await handleRequest(new Request("https://preview.local" + path, { headers: {cookie: unitCookie} }), snapshot, apiEnv, upstream);
    assert.equal(response.status, 303, path);
    assert.equal(response.headers.get("location"), "/accept?next=" + encodeURIComponent(next), path);
    assert.match(response.headers.get("cache-control") ?? "", /no-store/);
  }
  for (const path of ["/privacy", "/terms", "/accept"]) {
    const response = await handleRequest(new Request("https://preview.local" + path, { headers: {cookie: unitCookie} }), snapshot, apiEnv, upstream);
    assert.equal(response.status, 200, path);
    assert.doesNotMatch(await response.text(), /id="header-signout"/);
  }
});

test("bounded outage lists identify a subset only on saved pages", async () => {
  const payload = outagePayload(new Date(Date.now() - 3_600_000).toISOString());
  for (const path of ["/jobs", "/jobs/9001"]) {
    for (const partial of [true, undefined, "yes"]) {
      const response = await get(path, "", async (input, init) =>
        new URL(String(input)).pathname === OUTAGE_CATALOG_PATH
          ? outageResponse({ ...payload, partial }) : jobsAnswer(503)(input, init));
      assert.equal(response.status, partial === "yes" ? 503 : 200);
      assert.equal((await response.text()).includes("only the newest jobs that fit"), partial === true);
    }
  }
});

test("server HTML distinguishes an old clock from evidenced posting before any scripts run", async t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-29T12:00:00Z") });
  const exported = "2026-12-29T10:00:00Z";
  const raw = { ...outageRows("2026-12-24T12:00:00Z")[0]!, postedAt: "2026-12-14T18:30:00Z" };
  const publication = { kind: "posted", precision: "unknown", source: "legacy.posted_at", value: "2026-12-15", approximate: false };
  for (const saved of [false, true]) for (const evidenced of [false, true]) {
    const row = evidenced ? { ...raw, publication } : raw;
    const live = { ...row, slug: row.id };
    const upstream: typeof fetch = async (input, init) => {
      const path = new URL(String(input)).pathname;
      if (path === OUTAGE_CATALOG_PATH) return outageResponse(outagePayload(exported, [row]));
      if (path === "/api/jobs" || path === "/api/jobs/9001") {
        if (saved) return new Response(null, { status: 503 });
        return Response.json(path === "/api/jobs" ? { jobs: [live], total: 1 } : live);
      }
      return apiFetch(input, init);
    };
    for (const path of ["/jobs", "/jobs/9001", "/jobs/9001?layout=job"]) {
      const response = await get(path, "", upstream);
      assert.equal(response.status, 200);
      const html = (await response.text()).replace(/<script\b[^>]*>[\s\S]*?<\/script>/g, "");
      const card = html.match(/<a class="card"[^>]*>[\s\S]*?<\/a>/)?.[0];
      const panel = html.match(/<aside id="job-panel"[\s\S]*?<\/aside>/)?.[0];
      assert.equal(Boolean(card), !path.includes("layout=job"), path);
      assert.equal(Boolean(panel), path !== "/jobs", path);
      assert.equal(html.includes("saved list, updated 2 hours ago"), saved);
      for (const block of [card, panel]) {
        if (!block) continue;
        assert.match(block, /Last checked 5 days ago/);
        const plain = block.replace(/<[^>]*>/g, "");
        if (evidenced) assert.match(plain, /Posted ?2026-12-15 · 14 days ago/);
        else {
          assert.match(plain, /Date ?unavailable/);
          assert.doesNotMatch(block, /publication-age|publication-date|2026-12-1[45]|Posted/);
        }
      }
    }
  }
});

test("a jobs outage orders mixed v1 rows before slicing the saved list and detail side list", async t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-29T12:00:00Z") });
  const exported = "2026-12-29T10:00:00Z";
  const raw = { ...outageRows(exported)[0]!, postedAt: "2026-12-14T18:30:00.123456Z" };
  const day = { kind: "posted", precision: "day", source: "datePosted", value: "2026-12-10", approximate: false } as const;
  const rows = [
    raw,
    { ...raw, id: "2", postedAt: exported },
    { ...raw, id: "10", postedAt: null },
    { ...raw, id: "11", postedAt: null, publication: { ...day, precision: "month", value: "2026-12" } },
    { ...raw, id: "12", postedAt: null, publication: { ...day, kind: "first_seen", source: "first_seen_at",
      precision: "instant", value: "2026-12-28" } },
    ...Array.from({ length: 18 }, (_, i) => ({ ...raw, id: String(20 + i),
      postedAt: "2026-12-10T00:00:00Z", publication: day })),
    { ...raw, id: "1", lastCheckedAt: "2026-12-24T12:00:00Z",
      publication: { ...day, source: "legacy.posted_at", precision: "unknown", value: "2026-12-15" } },
  ];
  const payload = outagePayload(exported, rows);
  const parsed = parseOutageCatalog(payload, Date.now());
  assert.equal(parsed.jobs[0]!.postedAt, raw.postedAt);
  assert.equal(parsed.jobs[0]!.publication, undefined);
  assert.equal(parsed.jobs.at(-1)!.postedAt, raw.postedAt);
  const down = jobsAnswer(503);
  const upstream: typeof fetch = async (input, init) => new URL(String(input)).pathname === OUTAGE_CATALOG_PATH
    ? outageResponse(payload) : down(input, init);
  const read = async (path: string) => {
    const response = await get(path, "", upstream);
    assert.equal(response.status, 200);
    const html = (await response.text()).replace(/<script\b[^>]*>[\s\S]*?<\/script>/g, "");
    assert.match(html, /saved list, updated 2 hours ago/);
    return [...html.matchAll(/<a class="card" href="\/jobs\/(\d+)\?[^>]*>[\s\S]*?<\/a>/g)]
      .map(match => ({ id: match[1], text: match[0].replace(/<[^>]*>/g, "") }));
  };
  const first = await read("/jobs");
  const second = await read("/jobs?page=2");
  assert.deepEqual(first.map(c => c.id), ["1", ...Array.from({ length: 18 }, (_, i) => String(37 - i)), "12"]);
  assert.deepEqual(second.map(c => c.id), ["11", "9001", "10", "2"]);
  assert.match(first[0]!.text, /Posted ?2026-12-15/);
  assert.match(first[19]!.text, /First seen by us ?2026-12-28/);
  assert.match(second[0]!.text, /Posted ?2026-12 ·/);
  for (const card of second.slice(1)) assert.match(card.text, /Date ?unavailable/);
  assert.deepEqual(await read("/jobs/1"), first);
});

test("a subset still requires a complete, counted envelope within the row limit", () => {
  const now = Date.now();
  const exported = new Date(now - 60_000).toISOString();
  const row = outageRows(exported)[0]!;
  const rows = Array.from({ length: 20_000 }, (_, i) => ({ ...row, id: String(i + 1) }));
  const legacy = outagePayload(exported, rows);
  assert.equal(parseOutageCatalog(legacy, now).jobs.length, 20_000);
  assert.equal(parseOutageCatalog(legacy, now).partial, undefined);
  const full = { ...legacy, partial: true };
  assert.equal(parseOutageCatalog(full, now).jobs.length, 20_000);
  assert.throws(() => parseOutageCatalog({ ...full, jobCount: 20_001 }, now));
  assert.throws(() => parseOutageCatalog({ ...full, partial: false }, now));
  rows.push({ ...row, id: "20001" });
  assert.throws(() => parseOutageCatalog({ ...full, jobCount: 20_001 }, now));
});

test("job page and panel show the location label, while the empty loading shell has none", async () => {
  const list = await (await get("/jobs")).text();
  assert.match(list, /<template id="job-panel-shell">[\s\S]*?data-job-location><\/p>/);
  for (const [locations, label] of [
    [["Delhi"], "Delhi"],
    [["Delhi", "Pune"], "Delhi, Pune"],
    [[], "Location not stated"],
    [[], "Remote, India"],
    [[], "Gujarat, India"],
    [[], "Remote, worldwide"],
  ] as const) {
    const upstream: typeof fetch = async (input, init) => {
      const response = await apiFetch(input, init);
      if (new URL(String(input)).pathname !== "/api/jobs/soft-paypal") return response;
      return Response.json({ ...await response.json(), locations, placeLine: locations.length === 0 && label !== "Location not stated" ? label : undefined });
    };
    for (const suffix of ["?layout=job", ""]) {
      const html = await (await get("/jobs/soft-paypal" + suffix, "", upstream)).text();
      assert.equal(html.match(/<p class="meta" data-job-location>(.*?)<\/p>/)?.[1], label, label + suffix);
    }
  }
});
