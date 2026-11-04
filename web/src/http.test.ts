import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { handleRequest, safeNext } from "./http.ts";
import { EMPTY_FILTERS_MESSAGE } from "./render.ts";
import { loadPreview } from "./snapshot.ts";

const raw = JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8"));
const snapshot = loadPreview(raw, {
  sha256: "ab".repeat(32),
  jobCount: (raw as { jobs: unknown[] }).jobs.length,
  schemaVersion: 1,
  sourceName: "preview-snapshot.json",
});

async function get(path: string, cookie = ""): Promise<Response> {
  return handleRequest(new Request(`https://preview.local${path}`, { headers: cookie ? { cookie } : {} }), snapshot);
}

async function text(response: Response): Promise<string> {
  return response.text();
}

test("home, browse, and detail show the snapshot and the crawl separately", async () => {
  for (const path of ["/", "/jobs", "/jobs/soft-paypal"]) {
    const body = await text(await get(path));
    assert.match(body, /Snapshot/);
    assert.match(body, /2026-11-04 06:31 IST/);
    assert.match(body, /Last full crawl/);
    assert.match(body, /2026-11-03 08:26 IST/);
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
  const browse = await text(await get("/jobs"));
  assert.match(browse, /<label for="q">/);
  assert.match(browse, /name="field"/);
  assert.match(browse, /Include jobs that don't state experience/);
  assert.match(browse, /href="#content"/);
  assert.equal(safeNext("https://evil.example/phish", "/jobs"), "/jobs");
  assert.equal(safeNext("//evil.example", "/jobs"), "/jobs");
  const detail = await text(await get("/jobs/soft-paypal?from=https://evil.example"));
  assert.match(detail, /href="\/jobs"/);
  assert.equal(detail.includes("evil.example"), false);
});

test("intro is first visit only and motion can be paused", async () => {
  const first = await get("/");
  const firstBody = await text(first);
  assert.match(firstBody, /class="intro"/);
  assert.match(first.headers.get("set-cookie") ?? "", /naukri247_intro=1/);
  const again = await text(await get("/", "naukri247_intro=1"));
  assert.equal(again.includes('class="intro"'), false);

  const paused = await handleRequest(
    new Request("https://preview.local/motion", {
      method: "POST",
      headers: { "content-type": "application/x-www-form-urlencoded" },
      body: "state=paused&next=/",
    }),
    snapshot,
  );
  assert.equal(paused.status, 303);
  assert.equal(paused.headers.get("location"), "/");
  assert.match(paused.headers.get("set-cookie") ?? "", /naukri247_motion=paused/);
  const home = await text(await get("/", "naukri247_intro=1; naukri247_motion=paused"));
  assert.match(home, /data-motion="paused"/);
  assert.match(home, /Play motion/);
  assert.match(home, /prefers-reduced-motion/);
});

test("a missing snapshot is a calm page, not an empty response", async () => {
  const response = await handleRequest(new Request("https://preview.local/jobs"), { ok: false });
  assert.equal(response.status, 503);
  const body = await response.text();
  assert.match(body, /can&#39;t read its job snapshot/);
  assert.match(body, /<h1>/);
});
