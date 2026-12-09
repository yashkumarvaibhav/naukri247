import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { ADMIN_SCRIPT, ANNOUNCEMENT_SCRIPT } from "./admin-script.ts";
import {
  ROLE_PERMISSIONS,
  adminExpiry,
  adminGetAllowed,
  adminWriteAllowed,
  announcementFrom,
  decideAdmin,
  jobReportForm,
  parseAdminSession,
  renderLocked,
  visibleNav,
} from "./admin-suite.ts";
import type { AdminRead, AdminSession } from "./admin-suite.ts";
import { handleRequest } from "./http.ts";
import { loadPreview } from "./snapshot.ts";

const NOW = Date.parse("2026-12-09T03:00:00.000Z");
const IDLE = "2026-12-09T03:15:00.000Z";
const ABSOLUTE = "2026-12-09T11:00:00.000Z";

function session(partial: Partial<AdminSession> = {}): AdminSession {
  return {
    mode: "open",
    owner: false,
    roles: [],
    permissions: [],
    twoStepOn: true,
    idleExpiresAt: IDLE,
    expiresAt: ABSOLUTE,
    stepUpUntil: null,
    ...partial,
  };
}

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json" } });
}

function reader(routes: Record<string, Response | null>): AdminRead {
  return async (path) => {
    if (!Object.prototype.hasOwnProperty.call(routes, path)) return json({ code: "not_found" }, 404);
    const hit = routes[path];
    return hit === null || hit === undefined ? null : hit.clone();
  };
}

function open(permissions: readonly string[], owner = false): Response {
  return json(session({ owner, permissions: [...permissions], roles: owner ? [] : ["support"] }));
}

function labels(html: string): string[] {
  return [...html.matchAll(/>([^<]+)<\/a>/g)].map((match) => match[1] ?? "").filter((label) => label.length > 0 && !label.includes("Try again") && !label.includes("Browse"));
}

function assertNamed(html: string): void {
  assert.equal(html.includes("<script"), false);
  const ids = new Set([...html.matchAll(/\sid="([^"]+)"/g)].map((match) => match[1]));
  for (const match of html.matchAll(/<label for="([^"]+)"/g)) assert.ok(ids.has(match[1]), match[1]);
  for (const match of html.matchAll(/<button\b([^>]*)>([\s\S]*?)<\/button>/g)) {
    const attrs = match[1] ?? "";
    const text = (match[2] ?? "").replace(/<[^>]+>/g, "").trim();
    assert.equal(text.length > 0 || /aria-label="/.test(attrs), true);
  }
}

test("session parser keeps the admin contract and drops unknown grants", () => {
  const parsed = parseAdminSession({ ...session({ owner: true, permissions: ["dashboard.read", "not.a.permission"], roles: ["support", "root"] }), token: "secret" });
  assert.equal(parsed?.owner, true);
  assert.deepEqual(parsed?.permissions, ["dashboard.read"]);
  assert.deepEqual(parsed?.roles, ["support"]);
  assert.equal(parseAdminSession({ ...session(), mode: "paused" }), null);
});

test("navigation follows the role, including no role", () => {
  const owner = visibleNav(session({ owner: true })).map((item) => item.label);
  for (const label of ["Dashboard", "Staff and invites", "Roles", "Audit trail", "Approvals", "Pause and resume", "Feature settings", "Announcements", "Admin sessions", "Backup codes", "Account lookup", "Pilot invites", "Privacy requests", "Jobs", "Boards", "Reports", "Quarantine", "Staged sources", "Bulk proposals", "Live progress", "Runs", "Board failures", "Published changes", "Control requests"]) {
    assert.ok(owner.includes(label), label);
  }
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.support ?? [], roles: ["support"] })).map((item) => item.label), ["Approvals", "Announcements", "Account lookup", "Pilot invites", "Privacy requests"]);
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.privacy ?? [], roles: ["privacy"] })).map((item) => item.label), ["Privacy requests"]);
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.catalog ?? [], roles: ["catalog"] })).map((item) => item.group).filter((group, index, all) => all.indexOf(group) === index), ["Owner", "Catalog"]);
  assert.equal(visibleNav(session({ permissions: ROLE_PERMISSIONS.catalog ?? [] })).some((item) => item.label === "Staff and invites"), false);
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.crawl_ops ?? [], roles: ["crawl_ops"] })).map((item) => item.label), ["Live progress", "Runs", "Board failures", "Published changes", "Control requests"]);
  assert.deepEqual(visibleNav(session()), []);
});

test("idle and absolute expiry are ordered", () => {
  const live = session();
  assert.equal(adminExpiry(live, NOW), null);
  assert.equal(adminExpiry(live, Date.parse(IDLE)), "idle");
  assert.equal(adminExpiry(live, Date.parse(ABSOLUTE)), "absolute");
});

test("locked state explains two-step setup and asks for a code when it is on", () => {
  const off = renderLocked(session({ mode: "locked", twoStepOn: false, idleExpiresAt: null, expiresAt: null }));
  assert.match(off, /Admin mode is locked/);
  assert.match(off, /Turn it on in Account settings/);
  assert.match(off, /ten recovery codes/);
  assert.equal(off.includes("Sign-in activity"), false);
  assertNamed(off);
  const on = renderLocked(session({ mode: "locked" }));
  assert.match(on, /Authenticator or recovery code/);
  assert.match(on, /Unlock admin mode/);
  assert.match(on, /Accept a staff invite/);
  assertNamed(on);
});

test("admin reads and writes stay on the AS-8 paths", () => {
  assert.equal(adminGetAllowed("/api/admin/overview"), true);
  assert.equal(adminGetAllowed("/api/admin/overview?owner=1"), false);
  assert.equal(adminGetAllowed("/api/admin/audit?actor=12&action=invite"), true);
  assert.equal(adminGetAllowed("/api/admin/accounts/lookup?email=person@example.test"), true);
  assert.equal(adminWriteAllowed("/api/admin/session", "POST"), true);
  assert.equal(adminWriteAllowed("/api/admin/overview", "POST"), false);
  assert.equal(adminWriteAllowed("/api/admin/staff/invites", "DELETE"), false);
  assert.equal(adminWriteAllowed("/api/admin/controls/crawl_scheduled", "PUT"), true);
});

test("owner, each role, no role, lock, expiry and a failed read", async () => {
  const owner = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": open([], true), "/api/admin/overview": json({ nope: true }) }) });
  assert.equal(owner.kind, "page");
  if (owner.kind === "page") {
    assert.equal(owner.status, 200);
    assert.match(owner.main, /Admin suite/);
    assert.match(owner.main, /Backup codes/);
    assert.match(owner.main, /The owner dashboard is temporarily unavailable/);
    assert.match(owner.main, /aria-label="Admin sections"/);
    assert.equal(owner.main.includes("secret@example.test"), false);
    assertNamed(owner.main);
  }
  const support = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": open(ROLE_PERMISSIONS.support ?? []), "/api/admin/approvals": json({ items: [], next: null }) }) });
  if (support.kind === "page") {
    const shown = labels(support.main);
    assert.deepEqual(shown.filter((label) => ["Account lookup", "Pilot invites", "Privacy requests", "Announcements", "Approvals"].includes(label)).sort(), ["Account lookup", "Announcements", "Approvals", "Pilot invites", "Privacy requests"]);
    assert.equal(shown.includes("Dashboard"), false);
    assert.equal(shown.includes("Backup codes"), false);
    assertNamed(support.main);
  }
  for (const [role, expected] of [
    ["privacy", "Privacy requests"],
    ["catalog", "Jobs"],
    ["crawl_ops", "Live progress"],
  ] as const) {
    const permissions = ROLE_PERMISSIONS[role] ?? [];
    const page = await decideAdmin({
      section: "",
      fragment: false,
      query: new URLSearchParams(),
      now: NOW,
      read: reader({
        "/api/admin/session": open(permissions),
        "/api/admin/privacy-requests": json({ items: [], next: null }),
        "/api/admin/catalog/jobs": json({ items: [], next: null }),
        "/api/admin/crawl/status": json({ running: false, paused: false, boardsDone: 1, boardsTotal: 4, activity: null, updatedAt: IDLE }),
      }),
    });
    assert.equal(page.kind, "page");
    if (page.kind === "page") assert.match(page.main, new RegExp(expected));
  }
  const none = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": json(session()) }) });
  assert.equal(none.kind, "page");
  if (none.kind === "page") {
    assert.equal(none.status, 403);
    assert.match(none.main, /This page isn't available for this account/);
    assert.equal(none.main.includes("Owner"), false);
    assert.equal(none.main.includes("Sign-in activity"), false);
  }
  const locked = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": json(session({ mode: "locked", twoStepOn: false, idleExpiresAt: null, expiresAt: null })) }) });
  if (locked.kind === "page") assert.match(locked.main, /data-admin-state="locked"/);
  const expired = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: Date.parse(ABSOLUTE), read: reader({ "/api/admin/session": open([], true) }) });
  if (expired.kind === "page") {
    assert.match(expired.main, /ended after 8 hours/);
    assert.match(expired.main, /data-admin-locked="1"/);
  }
  const idle = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: Date.parse(IDLE), read: reader({ "/api/admin/session": open([], true) }) });
  if (idle.kind === "page") assert.match(idle.main, /15 minutes/);
  const mode = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": json({ code: "admin_mode_required" }, 401) }) });
  assert.equal(mode.kind, "page");
  if (mode.kind === "page") {
    assert.equal(mode.status, 200);
    assert.match(mode.main, /Admin mode is locked/);
    assert.equal(mode.main.includes("Owner"), false);
  }
  const degraded = await decideAdmin({ section: "staff", fragment: true, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": open([], true), "/api/admin/staff": null }) });
  assert.equal(degraded.kind, "fragment");
  if (degraded.kind === "fragment") assert.equal(degraded.status, 503);
});

test("every section renders its controls from a mocked list", async () => {
  const routes: Record<string, Response> = {
    "/api/admin/session": open([], true),
    "/api/admin/staff": json({ items: [{ accountId: 42, email: "ya***@g***.com", roles: ["support"], grantedAt: "2026-12-01T03:00:00.000Z" }], next: null }),
    "/api/admin/audit": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", at: IDLE, actorAccountId: 7, actorRoles: ["support"], adminSessionId: "6b1e2a44-1c2d-4e5f-8a9b-0c1d2e3f4a5b", action: "accounts.lookup", targetType: "account", targetId: "42", reason: "Checked a support request", outcome: "ok", requestId: "req-1", summary: "{}" }], next: null }),
    "/api/admin/approvals": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", type: "announcement", status: "pending", payloadSha256: "ab".repeat(32), proposedBy: 7, proposedAt: IDLE, expiresAt: ABSOLUTE, decidedBy: null, payload: { note: "do-not-render" } }], next: null }),
    "/api/admin/controls": json({ items: [{ key: "crawl_scheduled", paused: true, reason: "Pause the nightly sweep", changedBy: 7, changedAt: IDLE }, { key: "digest_scheduled", paused: false, reason: "Running", changedBy: 7, changedAt: IDLE }], next: null }),
    "/api/admin/settings": json({ items: [{ key: "digest.enabled", value: false }, { key: "jobs_activity.enabled", value: true }, { key: "pilot.invite_only_signup", value: false }, { key: "announcements.enabled", value: true }], next: null }),
    "/api/admin/announcements": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", text: "Catalog checks are running late.", link: "/jobs", status: "published", startsAt: IDLE, endsAt: ABSOLUTE }], next: null }),
    "/api/admin/sessions": json({ items: [{ id: "6b1e2a44-1c2d-4e5f-8a9b-0c1d2e3f4a5b", accountId: 7, createdAt: IDLE, lastSeenAt: IDLE, idleExpiresAt: IDLE, expiresAt: ABSOLUTE, current: true }], next: null }),
    "/api/admin/accounts/lookup?id=42": json({ accountId: 42, email: "pe***@e***.test", created: "2026-11-01", verified: true, twoStep: true, lastSignIn: "2026-12-01", activeSessions: 1, suspension: { active: false, until: null }, pilotInvite: "none" }),
    "/api/admin/accounts/42/email-events": json({ items: [{ id: "9c0b1a22-3d4e-4f5a-8b6c-7d8e9f0a1b2c", type: "verification", providerMessageId: "msg-1", status: "accepted", at: IDLE }], next: null }),
    "/api/admin/invites": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", email: "ya***@g***.com", expiresAt: ABSOLUTE, used: false, revoked: false }], next: null }),
    "/api/admin/privacy-requests": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", accountId: 42, type: "export", channel: "email", status: "received", recordedAt: IDLE, note: "hidden@example.test" }], next: null }),
    "/api/admin/catalog/jobs": json({ items: [{ id: 1042, title: "Platform engineer", company: "Example", board: "greenhouse", state: "visible" }], next: "1042" }),
    "/api/admin/catalog/jobs/1042": json({
      id: 1042, title: "Platform engineer", company: "Example", board: "greenhouse", state: "needs_review",
      evidence: [{ label: "Apply link (greenhouse)", url: "https://boards.greenhouse.io/example/jobs/1042" }],
      moderation: null,
      override: { url: "https://example.com/apply", evidenceUrl: "https://example.com/jobs", needsReview: true, sourceApplyUrl: "https://boards.greenhouse.io/example/jobs/1042" },
      reports: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", jobId: 1042, reason: "broken_link", status: "open", note: "hidden@example.test", resolution: null }],
    }),
    "/api/admin/catalog/boards?state=quarantined": json({ items: [{ id: 7, name: "example", company: "Example", platform: "greenhouse", state: "quarantined" }], next: null }),
    "/api/admin/catalog/boards": json({ items: [{ id: 7, name: "example", company: "Example", platform: "greenhouse", state: "active" }], next: null }),
    "/api/admin/catalog/boards/7": json({
      id: 7, name: "example", company: "Example", platform: "greenhouse", state: "active",
      verification: [{ label: "Board (greenhouse)", url: "https://boards.greenhouse.io/example" }],
      recentRuns: [{ id: 18, at: IDLE, outcome: "ok", jobsNew: 3, jobsUpdated: 1, jobsClosed: 0 }],
      failures: [],
    }),
    "/api/admin/catalog/reports": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", jobId: 1042, reason: "broken_link", status: "open", note: "hidden@example.test", resolution: null }], next: null }),
    "/api/admin/catalog/staged-sources": json({ items: [{ id: 3, company: "Example", platform: "greenhouse", url: "https://boards.greenhouse.io/example", evidenceUrl: "https://example.com/careers", status: "staged" }], next: null }),
    "/api/admin/crawl/status": json({ running: true, paused: false, boardsDone: 2, boardsTotal: 9, activity: IDLE, updatedAt: IDLE }),
    "/api/admin/crawl/runs": json({ items: [{ id: 18, startedAt: IDLE, finishedAt: ABSOLUTE, status: "ok", published: { new: 3, updated: 1, closed: 0 }, failures: [{ boardId: 7, boardName: "Example example", reason: "timed out" }] }], next: null }),
    "/api/admin/crawl/requests": json({ items: [{ id: 4, type: "retry_board", boardId: 7, status: "queued", reason: "Retry one board after a timeout", at: IDLE }], next: null }),
  };
  const sections = ["staff", "roles", "audit", "approvals", "controls", "settings", "announcements", "sessions", "backup-codes", "lookup", "invites", "privacy", "jobs", "boards", "reports", "quarantine", "staged", "bulk", "crawl", "runs", "failures", "changes", "requests"];
  for (const section of sections) {
    const query = section === "lookup" ? new URLSearchParams("id=42") : new URLSearchParams();
    const page = await decideAdmin({ section, fragment: false, query, now: NOW, read: reader(routes) });
    assert.equal(page.kind, "page", section);
    if (page.kind !== "page") continue;
    assert.equal(page.main.includes("<script"), false, section);
    assert.match(page.main, /<h1 /, section);
    assertNamed(page.main);
    const writes = new Set(["staff", "roles", "approvals", "controls", "settings", "announcements", "sessions", "lookup", "invites", "privacy", "jobs", "boards", "reports", "quarantine", "staged", "bulk", "requests"]);
    if (writes.has(section)) assert.match(page.main, /name="reason"/, section);
    if (section === "backup-codes") assert.equal(page.main.includes('name="reason"'), false);
  }
  const lookup = await decideAdmin({ section: "lookup", fragment: false, query: new URLSearchParams("id=42"), now: NOW, read: reader(routes) });
  if (lookup.kind === "page") {
    assert.match(lookup.main, /pe\*\*\*@e\*\*\*\.test/);
    assert.match(lookup.main, /2026-11-01/);
    assert.equal(lookup.main.includes("person@example.test"), false);
    assert.match(lookup.main, /Email events/);
    assert.match(lookup.main, /Resend verification/);
    assert.match(lookup.main, /data-confirm="Suspend this account/);
  }
  const staff = await decideAdmin({ section: "staff", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (staff.kind === "page") assert.match(staff.main, /ya\*\*\*@g\*\*\*\.com/);
  const announcements = await decideAdmin({ section: "announcements", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (announcements.kind === "page") {
    assert.match(announcements.main, /\/jobs/);
    assert.match(announcements.main, /name="link"/);
  }
  const privacy = await decideAdmin({ section: "privacy", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (privacy.kind === "page") assert.equal(privacy.main.includes("hidden@example.test"), false);
  const approvals = await decideAdmin({ section: "approvals", fragment: false, query: new URLSearchParams("id=3f1c2d4e-5a6b-4789-8abc-def012345678"), now: NOW, read: reader({ ...routes, "/api/admin/approvals/3f1c2d4e-5a6b-4789-8abc-def012345678": json({ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", type: "announcement", status: "pending", payloadSha256: "ab".repeat(32), proposedBy: 7, proposedAt: IDLE, expiresAt: ABSOLUTE, decidedBy: null, payload: { note: "do-not-render" } }) }) });
  if (approvals.kind === "page") {
    assert.match(approvals.main, new RegExp("ab".repeat(32)));
    assert.equal(approvals.main.includes("do-not-render"), false);
  }
  const failures = await decideAdmin({ section: "failures", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (failures.kind === "page") assert.match(failures.main, /timed out/);
  const changes = await decideAdmin({ section: "changes", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (changes.kind === "page") assert.match(changes.main, />3</);
  const requests = await decideAdmin({ section: "requests", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (requests.kind === "page") {
    assert.match(requests.main, /Queue retry/);
    assert.match(requests.main, /graceful stop/i);
    assert.match(requests.main, /Cancel request/);
    assert.match(requests.main, /at most 10 requests/);
    assert.match(requests.main, /refused for a minute/);
    assert.match(requests.main, /retry_board/);
  }
  const jobs = await decideAdmin({ section: "jobs", fragment: false, query: new URLSearchParams("id=1042"), now: NOW, read: reader(routes) });
  if (jobs.kind === "page") {
    assert.match(jobs.main, /Platform engineer/);
    assert.match(jobs.main, /needs_review/);
    assert.match(jobs.main, /https:\/\/example\.com\/apply/);
    assert.match(jobs.main, /12 to 2000 characters/);
    assert.match(jobs.main, /maxlength="2000"/);
    assert.equal(jobs.main.includes("hidden@example.test"), false);
    assert.match(jobs.main, /broken_link/);
  }
  const boards = await decideAdmin({ section: "boards", fragment: false, query: new URLSearchParams("id=7"), now: NOW, read: reader(routes) });
  if (boards.kind === "page") {
    assert.match(boards.main, /Quarantine board/);
    assert.match(boards.main, /Release board/);
    assert.match(boards.main, /https:\/\/boards\.greenhouse\.io\/example/);
  }
  const quarantine = await decideAdmin({ section: "quarantine", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (quarantine.kind === "page") assert.match(quarantine.main, /quarantined/);
  const staged = await decideAdmin({ section: "staged", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (staged.kind === "page") {
    assert.match(staged.main, /Submit for enrollment/);
    assert.match(staged.main, /name="token"/);
    assert.match(staged.main, /name="wd"/);
    assert.match(staged.main, /staged/);
  }
  const bulk = await decideAdmin({ section: "bulk", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(routes) });
  if (bulk.kind === "page") {
    assert.match(bulk.main, /500/);
    assert.match(bulk.main, /does not change the catalog/);
    assert.match(bulk.main, /name="targets"/);
  }
});

test("step-up retries the write once and a second 428 stops", async () => {
  globalThis.NAUKRI247_ADMIN_TEST = "1";
  const ask = globalThis as { naukri247Admin?: { exchange: (req: { url: string; method: string; body: unknown; reasonRequired: boolean; reason: string; destructive: boolean; confirmed: boolean }, io: { fetch: (url: string, init: { method: string }) => Promise<{ status: number; body: unknown }>; askCode: () => Promise<string> }) => Promise<{ kind: string; message: string; steppedUp: boolean }> } };
  eval(ADMIN_SCRIPT);
  const exchange = ask.naukri247Admin?.exchange;
  assert.equal(typeof exchange, "function");
  if (exchange === undefined) return;
  const calls: string[] = [];
  const once = await exchange({
    url: "/api/admin/controls/crawl_scheduled",
    method: "PUT",
    body: { paused: true, reason: "Pause scheduled crawls today" },
    reasonRequired: true,
    reason: "Pause scheduled crawls today",
    destructive: true,
    confirmed: true,
  }, {
    askCode: async () => "123456",
    fetch: async (url) => {
      calls.push(url);
      if (url.endsWith("/step-up")) return { status: 200, body: { stepUpUntil: ABSOLUTE } };
      if (calls.filter((item) => item === url).length === 1) return { status: 428, body: { code: "step_up_required" } };
      return { status: 200, body: { paused: true } };
    },
  });
  assert.equal(once.kind, "ok");
  assert.equal(once.steppedUp, true);
  assert.equal(calls.filter((item) => item.endsWith("crawl_scheduled")).length, 2);
  const again = await exchange({
    url: "/api/admin/controls/digest_scheduled",
    method: "PUT",
    body: { paused: true, reason: "Pause the digest for review" },
    reasonRequired: true,
    reason: "Pause the digest for review",
    destructive: false,
    confirmed: false,
  }, {
    askCode: async () => "654321",
    fetch: async (url) => {
      if (url.endsWith("/step-up")) return { status: 200, body: {} };
      return { status: 428, body: { code: "step_up_required" } };
    },
  });
  assert.equal(again.message, "Verify it's you again to continue.");
  const short = await exchange({
    url: "/api/admin/controls/crawl_scheduled",
    method: "PUT",
    body: { paused: true, reason: "too short" },
    reasonRequired: true,
    reason: "too short",
    destructive: false,
    confirmed: false,
  }, { askCode: async () => "123456", fetch: async () => { throw new Error("must not send"); } });
  assert.equal(short.message, "Enter a reason of 10–500 characters.");
  const invalid = await exchange({
    url: "/api/admin/catalog/jobs/1042/apply-override",
    method: "PUT",
    body: { url: "http://example.test/apply", evidenceUrl: "https://example.test/jobs", reason: "Replace a broken apply link" },
    reasonRequired: true,
    reason: "Replace a broken apply link",
    destructive: true,
    confirmed: true,
  }, { askCode: async () => "123456", fetch: async () => ({ status: 422, body: { code: "invalid" } }) });
  assert.equal(invalid.message, "Check the details and try again. Nothing else was changed.");
  const paused = await exchange({
    url: "/api/admin/crawl/requests",
    method: "POST",
    body: { type: "retry_board", boardId: "7", reason: "Retry one board after a timeout" },
    reasonRequired: true,
    reason: "Retry one board after a timeout",
    destructive: false,
    confirmed: false,
  }, { askCode: async () => "123456", fetch: async () => ({ status: 409, body: { code: "conflict" } }) });
  assert.match(paused.message, /still here/);
  const limited = await exchange({
    url: "/api/admin/crawl/requests",
    method: "POST",
    body: { type: "graceful_stop", reason: "Stop the sweep after this board" },
    reasonRequired: true,
    reason: "Stop the sweep after this board",
    destructive: false,
    confirmed: false,
  }, { askCode: async () => "123456", fetch: async () => ({ status: 429, body: { code: "rate_limited", retryAfter: 60 } }) });
  assert.equal(limited.message, "Too many tries. Please wait 60 seconds before trying again.");
  const down = await exchange({
    url: "/api/admin/staff/invites",
    method: "POST",
    body: { email: "person@example.test", roles: ["support"], reason: "Invite the support reviewer" },
    reasonRequired: true,
    reason: "Invite the support reviewer",
    destructive: false,
    confirmed: false,
  }, { askCode: async () => "123456", fetch: async () => { throw new Error("offline"); } });
  assert.equal(down.kind, "degraded");
  assert.match(down.message, /Nothing else on the page was changed/);
  delete ask.naukri247Admin;
  delete globalThis.NAUKRI247_ADMIN_TEST;
});

test("a missed announcement leaves the page alone and a job report is labelled", async () => {
  assert.equal(announcementFrom(null), null);
  assert.equal(announcementFrom({ announcement: null }), null);
  assert.deepEqual(announcementFrom({ announcement: { id: "3f1c2d4e-5a6b-4789-8abc-def012345678", text: "Catalog checks are running late.", link: "/coverage" } }), { text: "Catalog checks are running late.", href: "/coverage" });
  assert.deepEqual(announcementFrom({ text: "Catalog checks are running late.", href: "/coverage" }), { text: "Catalog checks are running late.", href: "/coverage" });
  assert.equal(announcementFrom({ text: "x".repeat(281) }), null);
  assert.equal(announcementFrom({ text: "Hello", href: "https://example.test" })?.href, null);
  const inserted: { role?: string | null; text?: string }[] = [];
  async function paint(payload: unknown, ok = true) {
    inserted.length = 0;
    const document = {
      getElementById(id: string) {
        return id === "content" ? { parentNode: { insertBefore(node: { getAttribute: (name: string) => node.attrs[name]; text: string; attrs: Record<string, string> }) { inserted.push({ role: node.getAttribute("role"), text: node.text }); } } } : null;
      },
      createElement() {
        const node = {
          attrs: {} as Record<string, string>,
          text: "",
          className: "",
          setAttribute(name: string, value: string) { this.attrs[name] = value; },
          getAttribute(name: string) { return this.attrs[name] ?? null; },
          append(...children: { text?: string }[]) { this.text += children.map((child) => child.text ?? "").join(""); },
        };
        return node;
      },
      createTextNode(text: string) { return { text }; },
    };
    const fetch = async () => ({ ok, json: async () => payload });
    eval(ANNOUNCEMENT_SCRIPT);
    await new Promise((resolve) => setTimeout(resolve, 0));
  }
  await paint({ announcement: { id: "3f1c2d4e-5a6b-4789-8abc-def012345678", text: "Catalog checks are running late.", link: "/coverage" } });
  assert.equal(inserted[0]?.role, "status");
  assert.match(inserted[0]?.text ?? "", /Catalog checks are running late/);
  await paint(null, false);
  assert.equal(inserted.length, 0);
  const report = jobReportForm("1042");
  assert.equal(jobReportForm("soft-paypal"), "");
  assert.match(report, /Report this job/);
  assert.match(report, /for="report-reason"/);
  assert.match(report, /data-report-job/);
  assert.equal(jobReportForm("../etc"), "");
  assertNamed(report);
});

const raw = JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8"));
const snapshot = loadPreview({ ...raw, jobs: raw.jobs.map((job: object) => ({ ...job, lastCheckedAt: new Date().toISOString() })) }, {
  sha256: "ab".repeat(32),
  jobCount: (raw as { jobs: unknown[] }).jobs.length,
  schemaVersion: 1,
  sourceName: "preview-snapshot.json",
});
const unitCookie = "__Host-naukri247_session=unit-test-session";
const apiEnv = { NAUKRI247_PUBLIC_ORIGIN: "https://preview.local", NAUKRI247_API_ORIGIN: "https://api.test" };

test("the worker renders the suite from the session and keeps the old dashboard when session is absent", async () => {
  const signupsByDay = Array.from({ length: 30 }, (_, index) => ({ date: new Date(Date.UTC(2026, 10, 8 + index)).toISOString().slice(0, 10), count: 0 }));
  const overview = { generatedAt: "2026-12-07T12:00:00Z", timezone: "Asia/Kolkata", windows: { days7: { start: "2026-12-01", end: "2026-12-07" }, days30: { start: "2026-11-08", end: "2026-12-07" } }, accounts: { verified: 1, newVerified: { days7: 0, days30: 0 }, signInActivity: { days7: 0, days30: 0 }, signupsByDay }, catalog: null, usageActivity: null };
  const legacy = await handleRequest(new Request("https://preview.local/admin", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: false });
    if (url.pathname === "/api/admin/session") return json({ code: "not_found" }, 404);
    if (url.pathname === "/api/admin/overview") return json(overview);
    return json({ code: "not_found" }, 404);
  });
  assert.equal(legacy.status, 200);
  assert.match(await legacy.text(), /data-owner-state="ready"/);
  const locked = await handleRequest(new Request("https://preview.local/admin", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: false });
    if (url.pathname === "/api/admin/session") return json(session({ mode: "locked", twoStepOn: true }));
    return json({ code: "not_found" }, 404);
  });
  assert.equal(locked.status, 200);
  assert.equal(locked.headers.get("referrer-policy"), "no-referrer");
  const lockedHtml = await locked.text();
  assert.match(lockedHtml, /Admin mode is locked/);
  assert.equal(lockedHtml.includes("Sign-in activity"), false);
  const down = await handleRequest(new Request("https://preview.local/admin", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return json({ authenticated: true, username: "unit.member", onboarding: false, profilePrompt: false });
    if (url.pathname === "/api/admin/session") return json({ code: "unavailable" }, 503);
    throw new Error("overview must not be read when the session read failed");
  });
  assert.equal(down.status, 503);
  assert.match(await down.text(), /The admin suite is temporarily unavailable/);
});
