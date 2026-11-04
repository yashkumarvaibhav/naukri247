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

const AUTH_COOKIE = "naukri247_session=mock_sess_1";

async function get(path: string, cookie = ""): Promise<Response> {
  const parts = cookie ? [cookie] : [];
  if (path.startsWith("/jobs") && !cookie.includes("naukri247_session")) {
    parts.push(AUTH_COOKIE);
  }
  const headers = parts.length > 0 ? { cookie: parts.join("; ") } : {};
  return handleRequest(new Request(`https://preview.local${path}`, { headers }), snapshot);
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

test("accounts and profile screens render with copy and controls", async () => {
  // Sign in (U-3)
  const signin = await text(await get("/accounts/login"));
  assert.match(signin, /Sign in to your account/);
  assert.match(signin, /Continue with Google/);
  assert.match(signin, /Email or username/);
  assert.match(signin, /Forgot password\?/);
  assert.match(signin, /href="\/accounts\/signup/);

  // Sign up (separate step with username and profile name)
  const signup = await text(await get("/accounts/signup"));
  assert.match(signup, /Create your account/);
  assert.match(signup, /name="full_name"/);
  assert.match(signup, /name="username"/);
  assert.equal(signup.includes('name="headline"'), false);
  assert.equal(signup.includes('name="current_city"'), false);
  assert.match(signup, /name="password_confirm"/);
  assert.match(signup, /class="pwd-toggle"/);
  assert.match(signup, /Continue with Google/);
  assert.match(signup, /name="agree_privacy"/);
  assert.match(signup, /href="\/privacy"/);
  assert.match(signup, /href="\/accounts\/login/);

  // Email verification for signup
  const verifyScreen = await text(await get("/accounts/verify?email=yash%40example.com"));
  assert.match(verifyScreen, /Verify your email/);
  assert.match(verifyScreen, /yash@example.com/);
  assert.match(verifyScreen, /6-digit verification code/);

  // Forgot password with rate limits note
  const forgotScreen = await text(await get("/accounts/forgot-password"));
  assert.match(forgotScreen, /Reset your password/);
  assert.match(forgotScreen, /Rate limits/);
  assert.match(forgotScreen, /5 requests per hour/);

  // Privacy policy page
  const privacyScreen = await text(await get("/privacy"));
  assert.match(privacyScreen, /Privacy Policy/);
  assert.match(privacyScreen, /Public Job Data Collection/);
  assert.match(privacyScreen, /Account Deletion/);

  // U-4b: Choose username
  const usernameScreen = await text(await get("/accounts/username?suggestion=yash.vaibhav"));
  assert.match(usernameScreen, /Choose your username/);
  assert.match(usernameScreen, /yash\.vaibhav/);
  assert.match(usernameScreen, /cannot be changed later/);

  // U-5: Two-step setup with Skip option
  const totpScreen = await text(await get("/accounts/2fa/setup"));
  assert.match(totpScreen, /Set up two-step verification/);
  assert.match(totpScreen, /JBSW Y3DP EHPK 3PXP/);
  assert.match(totpScreen, /Skip for now/);

  // U-7: Profile build start with prompt for matching jobs
  const buildStart = await text(await get("/profile/build"));
  assert.match(buildStart, /Complete your profile to get matching jobs/);
  assert.match(buildStart, /Drop your resume here, or browse/);
  assert.match(buildStart, /Fill profile by hand/);
  assert.match(buildStart, /Skip to jobs for now/);
  assert.match(buildStart, /Drop your resume here, or browse/);
  assert.match(buildStart, /Start from scratch/);

  // U-8: Resume parse review
  const reviewScreen = await text(await get("/profile/review"));
  assert.match(reviewScreen, /Resume parse review/);
  assert.match(reviewScreen, /resume_2026\.pdf/);
  assert.match(reviewScreen, /Found/);
  assert.match(reviewScreen, /Check this/);
  assert.match(reviewScreen, /Empty/);
  assert.match(reviewScreen, /Skills we recognized/);
  assert.match(reviewScreen, /Looks good — save and edit/);

  // U-9: Profile editor
  const profileEditor = await text(await get("/profile"));
  assert.match(profileEditor, /Profile editor/);
  assert.match(profileEditor, /Years of Experience/);
  assert.match(profileEditor, /Override automatic calculation/);
  assert.match(profileEditor, /Target Roles \(Sub-domains from Taxonomy\)/);
  assert.match(profileEditor, /Software &amp; IT/);

  // U-16: Account & security
  const securityScreen = await text(await get("/accounts/security"));
  assert.match(securityScreen, /Account &amp; security/i);
  assert.match(securityScreen, /Verified ✓/);
  assert.match(securityScreen, /Immutable/);
  assert.match(securityScreen, /Active Sessions/);
  assert.match(securityScreen, /Delete account/);
});

test("jobs page gates unauthenticated users with message and links", async () => {
  // Unauthenticated GET /jobs shows gate message with login and signup links
  const unauthJobs = await handleRequest(new Request("https://preview.local/jobs"), snapshot);
  assert.equal(unauthJobs.status, 200);
  const jobsBody = await text(unauthJobs);
  assert.match(jobsBody, /Sign Up \/ Log In to view jobs/);
  assert.match(jobsBody, /href="\/accounts\/login\?next=%2Fjobs"/);
  assert.match(jobsBody, /href="\/accounts\/signup\?next=%2Fjobs"/);

  // Unauthenticated GET /jobs/:id also shows gate message
  const unauthDetail = await handleRequest(new Request("https://preview.local/jobs/soft-paypal"), snapshot);
  assert.equal(unauthDetail.status, 200);
  const detailBody = await text(unauthDetail);
  assert.match(detailBody, /Sign Up \/ Log In to view jobs/);
  assert.match(detailBody, /href="\/accounts\/login/);
  assert.match(detailBody, /href="\/accounts\/signup/);
});

test("signup form validates password matching and redirects to verify and 2fa setup", async () => {
  // Mismatched passwords return 400
  const mismatchForm = new FormData();
  mismatchForm.set("full_name", "Yash Vaibhav");
  mismatchForm.set("username", "yash.dev");
  mismatchForm.set("email", "yash@example.com");
  mismatchForm.set("password", "secretpassword1");
  mismatchForm.set("password_confirm", "differentpassword2");
  mismatchForm.set("agree_privacy", "on");

  const mismatchRes = await handleRequest(
    new Request("https://preview.local/accounts/signup", { method: "POST", body: mismatchForm }),
    snapshot
  );
  assert.equal(mismatchRes.status, 400);
  assert.match(await text(mismatchRes), /Passwords do not match/);

  // Valid signup redirects to verify
  mismatchForm.set("password_confirm", "secretpassword1");
  const validRes = await handleRequest(
    new Request("https://preview.local/accounts/signup", { method: "POST", body: mismatchForm }),
    snapshot
  );
  assert.equal(validRes.status, 303);
  const loc = validRes.headers.get("location") || "";
  assert.match(loc, /\/accounts\/verify\?email=yash%40example\.com/);
  assert.match(loc, /username=yash\.dev/);
  assert.match(loc, /name=Yash%20Vaibhav/);

  // Verifying code redirects to 2FA setup with session cookie and profile build target
  const verifyForm = new FormData();
  verifyForm.set("email", "yash@example.com");
  verifyForm.set("code", "123456");
  verifyForm.set("next", "/jobs");

  const verifyRes = await handleRequest(
    new Request("https://preview.local/accounts/verify", { method: "POST", body: verifyForm }),
    snapshot
  );
  assert.equal(verifyRes.status, 303);
  assert.match(verifyRes.headers.get("location") || "", /\/accounts\/2fa\/setup\?next=%2Fprofile%2Fbuild/);
  assert.match(verifyRes.headers.get("set-cookie") || "", /naukri247_session=/);
});
