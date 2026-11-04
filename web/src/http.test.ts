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
  const first = await get("/");
  const firstBody = await text(first);
  assert.match(firstBody, /class="intro"/);
  assert.match(first.headers.get("set-cookie") ?? "", /naukri247_intro=1/);
  const again = await text(await get("/", "naukri247_intro=1"));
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
      headers: { "content-type": "application/x-www-form-urlencoded" },
      body: "state=paused&next=/",
    }),
    snapshot,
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
      headers: { "content-type": "application/x-www-form-urlencoded" },
      body: "theme=light&next=/jobs%3Ffield%3Dsoftware_it",
    }),
    snapshot,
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
      headers: { "content-type": "application/x-www-form-urlencoded" },
      body: "theme=blue&next=https://evil.example",
    }),
    snapshot,
  );
  assert.equal(rejected.status, 400);
});

test("a missing snapshot is a calm page, not an empty response", async () => {
  const response = await handleRequest(new Request("https://preview.local/jobs"), { ok: false });
  assert.equal(response.status, 503);
  const body = await response.text();
  assert.match(body, /can&#39;t read its job snapshot/);
  assert.match(body, /<h1>/);
});
