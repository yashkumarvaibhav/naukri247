import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { ADMIN_SCRIPT, ANNOUNCEMENT_SCRIPT } from "./admin-script.ts";
import { ADMIN_SECTION_ICONS } from "./admin-icons.ts";
import {
  ADMIN_SECTIONS,
  ROLE_PERMISSIONS,
  adminExpiry,
  adminGetAllowed,
  adminWriteAllowed,
  announcementFrom,
  decideAdmin,
  jobReportForm,
  maskEmailAddress,
  parseAdminSession,
  renderInvite,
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

function open(permissions: readonly string[], owner = false, roles = owner ? ["owner"] : ["support"]): Response {
  return json(session({ owner, permissions: [...permissions], roles }));
}

function navLabels(html: string): string[] {
  return [...html.matchAll(/<a class="adm-nav-link"[^>]*>(?:<svg[\s\S]*?<\/svg>)?<span(?: class="adm-nav-label")?>([^<]+)<\/span>/g)].map((m) => m[1] ?? "");
}

function assertNamed(html: string): void {
  assert.equal(html.includes("<script"), false);
  const ids = new Set([...html.matchAll(/\sid="([^"]+)"/g)].map((match) => match[1]));
  for (const match of html.matchAll(/<label[^>]*\bfor="([^"]+)"/g)) assert.ok(ids.has(match[1]), `missing control for label ${match[1]}`);
  for (const match of html.matchAll(/<button\b([^>]*)>([\s\S]*?)<\/button>/g)) {
    const attrs = match[1] ?? "";
    const text = (match[2] ?? "").replace(/<[^>]+>/g, "").trim();
    assert.equal(text.length > 0 || /aria-label="/.test(attrs), true);
  }
  assert.equal(html.includes("fresh confirmation is saved until"), false);
  assert.equal(html.includes("jobs_activity.enabled"), false);
}

test("session parser keeps the admin contract and drops unknown grants", () => {
  const parsed = parseAdminSession({ ...session({ owner: true, permissions: ["dashboard.read", "not.a.permission"], roles: ["support", "root"] }), token: "secret" });
  assert.equal(parsed?.owner, true);
  assert.deepEqual(parsed?.permissions, ["dashboard.read"]);
  assert.deepEqual(parsed?.roles, ["support"]);
  assert.equal(parseAdminSession({ ...session(), mode: "paused" }), null);
});

test("AU-1 navigation follows permissions with Nav.dc.html groups and owner-only approvals", () => {
  const owner = visibleNav(session({ owner: true })).map((item) => item.label);
  for (const label of [
    "Dashboard", "Jobs", "Boards", "Reports", "Quarantine", "Staged sources", "Bulk changes",
    "Progress and runs", "Board failures", "Published changes", "Control requests",
    "Account lookup", "Pilot invites", "Privacy requests",
    "Approvals", "User profiles", "Staff and roles", "Pause and resume", "Feature settings", "Announcements", "Audit trail", "Admin sessions", "Backup codes",
  ]) {
    assert.ok(owner.includes(label), label);
  }
  assert.equal(owner.indexOf("User profiles"), owner.indexOf("Approvals") + 1);
  assert.equal(visibleNav(session({ permissions: ["profiles.read"], roles: ["support"] })).some((item) => item.id === "profiles"), false);
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.support ?? [], roles: ["support"] })).map((item) => item.label), ["Account lookup", "Pilot invites", "Privacy requests", "Announcements"]);
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.privacy ?? [], roles: ["privacy"] })).map((item) => item.label), ["Privacy requests"]);
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.catalog ?? [], roles: ["catalog"] })).map((item) => item.group).filter((group, index, all) => all.indexOf(group) === index), ["CATALOG"]);
  assert.equal(visibleNav(session({ permissions: ROLE_PERMISSIONS.catalog ?? [] })).some((item) => item.group === "OWNER"), false);
  assert.deepEqual(visibleNav(session({ permissions: ROLE_PERMISSIONS.crawl_ops ?? [], roles: ["crawl_ops"] })).map((item) => item.label), ["Progress and runs", "Board failures", "Published changes", "Control requests"]);
  assert.deepEqual(visibleNav(session()), []);
});

test("AU-7 every ADMIN_SECTIONS id has an inline outline icon and group labels have none", async () => {
  assert.equal(Object.keys(ADMIN_SECTION_ICONS).length, ADMIN_SECTIONS.length);
  for (const section of ADMIN_SECTIONS) {
    const svg = ADMIN_SECTION_ICONS[section.id];
    assert.ok(svg, `missing icon for ADMIN_SECTIONS id "${section.id}"`);
    assert.match(svg, /^<svg\b[^>]*class="adm-nav-icon"[^>]*>[\s\S]+<\/svg>$/);
    assert.ok(svg.includes('width="18"'));
    assert.ok(svg.includes('height="18"'));
    assert.ok(svg.includes('viewBox="0 0 24 24"'));
    assert.ok(svg.includes('stroke="currentColor"'));
    assert.ok(svg.includes('stroke-width="1.75"'));
    assert.ok(svg.includes('stroke-linecap="round"'));
    assert.ok(svg.includes('stroke-linejoin="round"'));
    assert.ok(svg.includes('aria-hidden="true"'));
    assert.ok(svg.includes('focusable="false"'));
  }
  const dash = await decideAdmin({
    section: "dashboard",
    fragment: false,
    query: new URLSearchParams(),
    now: NOW,
    read: reader({ "/api/admin/session": open([], true), "/api/admin/overview": json({ nope: true }), "/api/admin/summary": json({ nope: true }) }),
  });
  assert.equal(dash.kind, "page");
  if (dash.kind === "page") {
    const links = [...dash.main.matchAll(/<a class="adm-nav-link"[\s\S]*?<\/a>/g)].map((m) => m[0]);
    assert.equal(links.length, ADMIN_SECTIONS.length);
    for (const link of links) {
      assert.match(link, /<svg class="adm-nav-icon"/);
      assert.match(link, /<span class="adm-nav-label">[^<]+<\/span>/);
    }
    const groupLabels = [...dash.main.matchAll(/<div class="adm-nav-group-label">[\s\S]*?<\/div>/g)].map((m) => m[0]);
    assert.equal(groupLabels.length, 5);
    for (const label of groupLabels) assert.equal(label.includes("<svg"), false);
    assert.match(dash.header.drawerHtml ?? "", /<svg class="adm-nav-icon"/);
  }
});

test("idle and absolute expiry are ordered", () => {
  const live = session();
  assert.equal(adminExpiry(live, NOW), null);
  assert.equal(adminExpiry(live, Date.parse(IDLE)), "idle");
  assert.equal(adminExpiry(live, Date.parse(ABSOLUTE)), "absolute");
});

test("AU-4 locked screen has no staff-invite form and invite screen masks email", () => {
  const off = renderLocked(session({ mode: "locked", owner: true, twoStepOn: false, idleExpiresAt: null, expiresAt: null }));
  assert.match(off, /Unlock admin mode/);
  assert.match(off, /Two-step verification is off/);
  assert.match(off, /Open Account settings/);
  assert.equal(off.includes("Sign-in activity"), false);
  assert.equal(off.includes("invite"), false);
  assertNamed(off);

  const onOwner = renderLocked(session({ mode: "locked", owner: true }));
  assert.match(onOwner, /OWNER ACCOUNT · ADMIN MODE LOCKED/);
  assert.match(onOwner, /Authenticator code/);
  assert.match(onOwner, /Use a backup code instead/);
  assert.equal(onOwner.includes("invite"), false);
  assertNamed(onOwner);

  const onStaff = renderLocked(session({ mode: "locked", owner: false, roles: ["catalog"] }));
  assert.equal(onStaff.includes("Use a backup code instead"), false);
  assert.equal(onStaff.includes("invite"), false);
  assert.match(onStaff, /Catalog and moderation/);
  assert.match(onStaff, /href="\/jobs">Jobs site</);
  assert.equal(onOwner.includes("adm-unlock-staff"), false);

  assert.equal(maskEmailAddress("neha@gmail.com"), "ne***@g***.com");
  const inv = renderInvite({ email: "neha@gmail.com", twoStepOn: true });
  assert.match(inv, /ne\*\*\*@g\*\*\*\.com/);
  assert.equal(inv.includes("neha@gmail.com"), false);
  assert.match(inv, /Accept invite/);
  assertNamed(inv);
});

test("admin reads and writes stay on the AS-8 and AU-3 paths", () => {
  assert.equal(adminGetAllowed("/api/admin/overview"), true);
  assert.equal(adminGetAllowed("/api/admin/summary"), true);
  assert.equal(adminGetAllowed("/api/admin/summary?extra=1"), false);
  assert.equal(adminGetAllowed("/api/admin/overview?owner=1"), false);
  assert.equal(adminGetAllowed("/api/admin/audit?actor=12&action=invite"), true);
  assert.equal(adminGetAllowed("/api/admin/accounts/lookup?email=person@example.test"), true);
  assert.equal(adminGetAllowed("/api/admin/profiles?q=java&cursor=abc123"), true);
  assert.equal(adminGetAllowed("/api/admin/profiles/42?reason=support"), true);
  assert.equal(adminGetAllowed(`/api/admin/profiles/42?reason=${encodeURIComponent(`other:${"x".repeat(200)}`)}`), true);
  assert.equal(adminGetAllowed("/api/admin/profiles/42?extra=1"), false);
  assert.equal(adminWriteAllowed("/api/admin/session", "POST"), true);
  assert.equal(adminWriteAllowed("/api/admin/overview", "POST"), false);
  assert.equal(adminWriteAllowed("/api/admin/staff/invites", "DELETE"), false);
  assert.equal(adminWriteAllowed("/api/admin/controls/crawl_scheduled", "PUT"), true);
  assert.equal(adminWriteAllowed("/api/admin/settings/owner_profile_view", "PUT"), true);
  assert.equal(adminWriteAllowed("/api/admin/profiles/42", "POST"), false);
});

test("decideAdmin follows role landing, expiry, lock and degraded boundaries", async () => {
  const owner = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": open([], true), "/api/admin/overview": json({ nope: true }), "/api/admin/summary": json({ nope: true }) }) });
  assert.equal(owner.kind, "page");
  if (owner.kind === "page") {
    assert.equal(owner.status, 200);
    assert.match(owner.main, /Backup codes/);
    assert.match(owner.main, /aria-label="Admin sections"/);
    assert.equal(owner.header.owner, true);
    assertNamed(owner.main);
  }
  const support = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": open(ROLE_PERMISSIONS.support ?? [], false, ["support"]), "/api/admin/summary": json({}) }) });
  if (support.kind === "page") {
    const shown = navLabels(support.main);
    assert.deepEqual(shown, ["Account lookup", "Pilot invites", "Privacy requests", "Announcements"]);
    assert.equal(shown.includes("Dashboard"), false);
    assert.equal(shown.includes("Approvals"), false);
    assertNamed(support.main);
  }
  for (const [role, expected] of [
    ["privacy", "Privacy requests"],
    ["catalog", "Jobs"],
    ["crawl_ops", "Progress and runs"],
  ] as const) {
    const permissions = ROLE_PERMISSIONS[role] ?? [];
    const page = await decideAdmin({
      section: "",
      fragment: false,
      query: new URLSearchParams(),
      now: NOW,
      read: reader({
        "/api/admin/session": open(permissions, false, [role]),
        "/api/admin/summary": json({}),
        "/api/admin/privacy-requests": json({ items: [], next: null }),
        "/api/admin/catalog/jobs": json({ items: [], next: null }),
        "/api/admin/crawl/status": json({ running: false, paused: false, boardsDone: 1, boardsTotal: 4, activity: null, updatedAt: IDLE }),
        "/api/admin/crawl/runs": json({ items: [], next: null }),
      }),
    });
    assert.equal(page.kind, "page");
    if (page.kind === "page") assert.match(page.main, new RegExp(expected));
  }
  const none = await decideAdmin({ section: "", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": json(session()) }) });
  assert.equal(none.kind, "page");
  if (none.kind === "page") {
    assert.equal(none.status, 403);
    assert.match(none.main, /This page isn't available/);
  }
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
    assert.match(mode.main, /Unlock admin mode/);
    assert.equal(mode.main.includes("invite"), false);
  }
  const degraded = await decideAdmin({ section: "staff", fragment: true, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": open([], true), "/api/admin/summary": json({}), "/api/admin/staff": null }) });
  assert.equal(degraded.kind, "fragment");
  if (degraded.kind === "fragment") assert.equal(degraded.status, 503);
});

test("the staff catalog shows both picked roles and the full lead on a resolved job", async () => {
  const job = {
    id: 1042, title: "Platform engineer", company: "Example", board: "greenhouse", state: "visible",
    publicationReason: "role_table", publicationRoles: "it_systems, frontend", publicationLead: 0.2135,
  };
  const page = await decideAdmin({
    section: "jobs", fragment: false, query: new URLSearchParams("id=1042"), now: NOW,
    read: reader({
      "/api/admin/session": open([], true),
      "/api/admin/summary": json({}),
      "/api/admin/catalog/jobs": json({ items: [job], next: null }),
      "/api/admin/catalog/jobs/1042": json(job),
    }),
  });
  assert.equal(page.kind, "page");
  if (page.kind === "page") {
    assert.match(page.main, /Published by the role table · it_systems, frontend · lead 0\.2135/);
  }
});

test("every rebuilt section renders controls, badges and AU-2 copy safely", async () => {
  const routes: Record<string, Response> = {
    "/api/admin/session": open([], true),
    "/api/admin/summary": json({ approvalsWaiting: 2, openReports: 1, openPrivacyRequests: 1, lastRunFailedBoards: 1, lastRunTotalBoards: 9, lastRunEndedAt: IDLE, crawlScheduleIst: ["05:30", "13:30", "21:30"] }),
    "/api/admin/overview": json({
      generatedAt: IDLE, timezone: "Asia/Kolkata",
      windows: { days7: { start: "2026-12-03", end: "2026-12-09" }, days30: { start: "2026-11-10", end: "2026-12-09" } },
      accounts: { verified: 12, newVerified: { days7: 3, days30: 10 }, signInActivity: { days7: 5, days30: 11 }, signupsByDay: [] },
      catalog: { jobs: 10707, companies: 250, freshness: IDLE, boards: 766, platforms: [] },
      usageActivity: null,
    }),
    "/api/admin/staff": json({ items: [{ accountId: 42, email: "ya***@g***.com", roles: ["support"], grantedAt: "2026-12-01T03:00:00.000Z" }], next: null }),
    "/api/admin/audit": json({ items: [
      { id: "3f1c2d4e-5a6b-4789-8abc-def012345678", at: IDLE, actorAccountId: 7, actorRoles: ["support"], adminSessionId: "6b1e2a44-1c2d-4e5f-8a9b-0c1d2e3f4a5b", action: "accounts.lookup", targetType: "account", targetId: "42", reason: "Checked a support request", outcome: "ok", requestId: "req-1", summary: "{}" },
      { id: "7b2c3d4e-5a6b-4789-8abc-def012345679", at: IDLE, actorAccountId: 1, actorRoles: ["owner"], adminSessionId: "fc644918-1234-4abc-9def-0123456789ab", action: "admin.session.revoke", targetType: "admin_session", targetId: "fc644918-1234-4abc-9def-0123456789ab", reason: "Revoked idle session", outcome: "ok", requestId: "req-2", summary: "{}" },
    ], next: null }),
    "/api/admin/audit?action=controls.write": json({ items: [], next: null }),
    "/api/admin/approvals?status=pending": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", type: "catalog_bulk_change", status: "pending", payloadSha256: "ab".repeat(32), proposedBy: 7, proposedByEmail: "su***@e***.test", proposedAt: IDLE, expiresAt: ABSOLUTE, decidedBy: null, summary: "Hide 2 jobs from Nimbus Staffing", changes: [{ what: "Role 1 · Nimbus Staffing", effect: "Live → Hidden" }], reason: "Duplicate campus listings" }], next: null }),
    "/api/admin/approvals/3f1c2d4e-5a6b-4789-8abc-def012345678": json({ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", type: "catalog_bulk_change", status: "pending", payloadSha256: "ab".repeat(32), proposedBy: 7, proposedByEmail: "su***@e***.test", proposedAt: IDLE, expiresAt: ABSOLUTE, decidedBy: null, summary: "Hide 2 jobs from Nimbus Staffing", changes: [{ what: "Role 1 · Nimbus Staffing", effect: "Live → Hidden" }], reason: "Duplicate campus listings", payload: { note: "do-not-render" } }),
    "/api/admin/controls": json({ items: [{ key: "crawl_scheduled", paused: false, reason: "Running", changedBy: 7, changedAt: IDLE }, { key: "digest_scheduled", paused: false, reason: "Running", changedBy: 7, changedAt: IDLE }], next: null }),
    "/api/admin/settings": json({ items: [{ key: "digest.enabled", value: false }, { key: "jobs_activity.enabled", value: true }, { key: "pilot.invite_only_signup", value: false }, { key: "announcements.enabled", value: true }], next: null }),
    "/api/admin/announcements": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", text: "Catalog checks are running late.", link: "/jobs", status: "published", startsAt: IDLE, endsAt: ABSOLUTE }], next: null }),
    "/api/admin/sessions": json({ items: [{ id: "6b1e2a44-1c2d-4e5f-8a9b-0c1d2e3f4a5b", accountId: 7, device: "Chrome · Linux", createdAt: IDLE, lastSeenAt: IDLE, idleExpiresAt: IDLE, expiresAt: ABSOLUTE, current: true }], next: null }),
    "/api/admin/accounts/lookup?id=42": json({ accountId: 42, email: "pe***@e***.test", created: "2026-11-01", verified: true, twoStep: true, lastSignIn: "2026-12-01", activeSessions: 1, suspension: { active: false, until: null }, pilotInvite: "none" }),
    "/api/admin/accounts/42/email-events": json({ items: [{ id: "9c0b1a22-3d4e-4f5a-8b6c-7d8e9f0a1b2c", type: "verification", providerMessageId: "msg-1", status: "accepted", at: IDLE }], next: null }),
    "/api/admin/invites": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", email: "ya***@g***.com", expiresAt: ABSOLUTE, used: false, revoked: false }], next: null }),
    "/api/admin/privacy-requests": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", accountId: 42, type: "export", channel: "email", status: "received", recordedAt: IDLE, note: "hidden@example.test" }], next: null }),
    "/api/admin/catalog/jobs": json({ items: [
      { id: 1042, title: "Platform engineer", company: "Example", board: "greenhouse", state: "visible", publicationReason: "role_table", publicationRoles: "embedded_firmware", publicationLead: 0.2 },
      { id: 1043, title: "Junior tester", company: "Fresh Co", board: "greenhouse", state: "hidden" },
    ], next: "1043" }),
    "/api/admin/catalog/jobs/1042": json({
      id: 1042, title: "Platform engineer", company: "Example", board: "greenhouse", state: "needs_review",
      publicationReason: "role_table", publicationRoles: "embedded_firmware", publicationLead: 0.2,
      evidence: [{ label: "Apply link (greenhouse)", url: "https://boards.greenhouse.io/example/jobs/1042" }],
      moderation: null,
      override: { url: "https://example.com/apply", evidenceUrl: "https://example.com/jobs", needsReview: true, sourceApplyUrl: "https://boards.greenhouse.io/example/jobs/1042" },
      reports: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", jobId: 1042, reason: "broken_link", status: "open", note: "hidden@example.test", resolution: null }],
    }),
    "/api/admin/catalog/boards?state=quarantined": json({ items: [{ id: 7, name: "example", company: "Example", platform: "greenhouse", state: "quarantined" }], next: null }),
    "/api/admin/catalog/boards": json({ items: [
      { id: 7, name: "example", company: "Example", platform: "greenhouse", state: "active" },
      { id: 8, name: "paused", company: "Paused Co", platform: "lever", state: "quarantined" },
    ], next: null }),
    "/api/admin/catalog/boards/7": json({
      id: 7, name: "example", company: "Example", platform: "greenhouse", state: "active",
      verification: [{ label: "Board (greenhouse)", url: "https://boards.greenhouse.io/example" }],
      recentRuns: [{ id: 18, at: IDLE, outcome: "ok", jobsNew: 3, jobsUpdated: 1, jobsClosed: 0 }],
      failures: [],
    }),
    "/api/admin/catalog/reports?status=open": json({ items: [{ id: "3f1c2d4e-5a6b-4789-8abc-def012345678", jobId: 1042, reason: "broken_link", status: "open", note: "hidden@example.test", resolution: null }], next: null }),
    "/api/admin/catalog/staged-sources": json({ items: [{ id: 3, company: "Example", platform: "greenhouse", url: "https://boards.greenhouse.io/example", evidenceUrl: "https://example.com/careers", status: "staged" }], next: null }),
    "/api/admin/crawl/status": json({ running: true, paused: false, boardsDone: 2, boardsTotal: 9, activity: IDLE, updatedAt: IDLE }),
    "/api/admin/crawl/runs": json({ items: [{ id: 18, startedAt: IDLE, finishedAt: ABSOLUTE, status: "ok", published: { new: 3, updated: 1, closed: 0 }, failures: [{ boardId: 7, boardName: "Example example", reason: "timed out" }] }], next: null }),
    "/api/admin/crawl/runs/18": json({
      id: 18, startedAt: IDLE, finishedAt: ABSOLUTE, status: "ok",
      published: { new: 3, updated: 1, closed: 0 },
      failures: [{ boardId: 7, boardName: "Example example", reason: "timed out" }],
      boards: [{ company: "Example", platform: "greenhouse", board: "example", outcome: "failed", reason: "timed out", jobsNew: 0, jobsUpdated: 0, jobsClosed: 0 }],
    }),
    "/api/admin/crawl/requests": json({ items: [{ id: 4, type: "retry_board", boardId: 7, status: "queued", reason: "Retry one board after a timeout", at: IDLE }], next: null }),
  };

  const sections = [
    "dashboard", "staff", "audit", "approvals", "controls", "settings", "announcements",
    "sessions", "backup-codes", "lookup", "pilot", "privacy", "jobs", "boards", "reports",
    "quarantine", "staged", "bulk", "runs", "failures", "changes", "requests",
  ];
  for (const section of sections) {
    const query = section === "lookup" ? new URLSearchParams("id=42") : new URLSearchParams();
    const page = await decideAdmin({ section, fragment: false, query, now: NOW, read: reader(routes) });
    assert.equal(page.kind, "page", section);
    if (page.kind !== "page") continue;
    assert.equal(page.main.includes("<script"), false, section);
    assert.match(page.main, /<h1 /, section);
    assertNamed(page.main);
    if (section === "jobs") assert.match(page.main, /Published by the role table · embedded_firmware · lead 0\.2/);
    if (section === "sessions") assert.match(page.main, /Chrome · Linux/);
    if (section === "approvals") {
      assert.match(page.main, /abab…abab/);
      assert.match(page.main, /Hide 2 jobs from Nimbus Staffing/);
      assert.match(page.main, /Role 1 · Nimbus Staffing/);
      assert.match(page.main, /Live → Hidden/);
      assert.match(page.main, /Duplicate campus listings/);
      assert.match(page.main, /su\*\*\*@e\*\*\*\.test/);
      assert.equal(page.main.includes("do-not-render"), false);
    }
    if (section === "audit") {
      assert.match(page.main, />#fc644918<\/span>/);
    }
    if (section === "bulk") {
      assert.match(page.main, /Platform engineer · Example/);
    }
    if (section === "privacy" || section === "reports") {
      assert.equal(page.main.includes("hidden@example.test"), false);
    }
  }

  const bulkPre = await decideAdmin({ section: "bulk", fragment: false, query: new URLSearchParams("action=hide&targets=1042"), now: NOW, read: reader(routes) });
  assert.equal(bulkPre.kind, "page");
  if (bulkPre.kind === "page") {
    assert.match(bulkPre.main, /Platform engineer · Example/);
    assert.match(bulkPre.main, /Live → Hidden/);
    assert.match(bulkPre.main, /Send 1 change for approval/);
  }

  const bulkMixed = await decideAdmin({ section: "bulk", fragment: false, query: new URLSearchParams("action=hide&targets=1042%0A1043"), now: NOW, read: reader(routes) });
  assert.equal(bulkMixed.kind, "page");
  if (bulkMixed.kind === "page") {
    assert.match(bulkMixed.main, /Live → Hidden/);
    assert.match(bulkMixed.main, /Already hidden · no change/);
    assert.equal(bulkMixed.main.includes("Hidden → Hidden"), false);
    assert.match(bulkMixed.main, /Send 1 change for approval/);
    assert.match(bulkMixed.main, /1 will change · 1 already hidden/);
  }

  const bulkRestoreNoOp = await decideAdmin({ section: "bulk", fragment: false, query: new URLSearchParams("action=restore&targets=1042"), now: NOW, read: reader(routes) });
  assert.equal(bulkRestoreNoOp.kind, "page");
  if (bulkRestoreNoOp.kind === "page") {
    assert.match(bulkRestoreNoOp.main, /Already live · no change/);
    assert.match(bulkRestoreNoOp.main, /Send request \(no changes\)/);
  }

  const bulkQuarNoOp = await decideAdmin({ section: "bulk", fragment: false, query: new URLSearchParams("action=quarantine&targets=8"), now: NOW, read: reader(routes) });
  assert.equal(bulkQuarNoOp.kind, "page");
  if (bulkQuarNoOp.kind === "page") {
    assert.match(bulkQuarNoOp.main, /Already quarantined · no change/);
    assert.match(bulkQuarNoOp.main, /Send request \(no changes\)/);
  }

  const bulkReleaseNoOp = await decideAdmin({ section: "bulk", fragment: false, query: new URLSearchParams("action=release&targets=7"), now: NOW, read: reader(routes) });
  assert.equal(bulkReleaseNoOp.kind, "page");
  if (bulkReleaseNoOp.kind === "page") {
    assert.match(bulkReleaseNoOp.main, /Already active · no change/);
    assert.match(bulkReleaseNoOp.main, /Send request \(no changes\)/);
  }

  const supportRoutes = {
    ...routes,
    "/api/admin/session": open([...ROLE_PERMISSIONS.support ?? [], ...ROLE_PERMISSIONS.privacy ?? []], false, ["support", "privacy"]),
  };
  const staffAnn = await decideAdmin({ section: "announcements", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(supportRoutes) });
  assert.equal(staffAnn.kind, "page");
  if (staffAnn.kind === "page") {
    assert.equal(staffAnn.main.includes('<div class="adm-nav-group-label">OWNER</div>'), false);
    assert.match(staffAnn.main, /<div class="adm-nav-group-label">SUPPORT<\/div>[\s\S]*Announcements/);
  }

  const applyLink = await decideAdmin({ section: "jobs", fragment: false, query: new URLSearchParams("job=1042&panel=apply-link"), now: NOW, read: reader(routes) });
  assert.equal(applyLink.kind, "page");
  if (applyLink.kind === "page") {
    assert.match(applyLink.main, /Fix an apply link/);
    assert.match(applyLink.main, /https:\/\/example\.com\/apply/);
    assertNamed(applyLink.main);
  }

  const runDetail = await decideAdmin({ section: "runs", fragment: false, query: new URLSearchParams("run=18"), now: NOW, read: reader(routes) });
  assert.equal(runDetail.kind, "page");
  if (runDetail.kind === "page") {
    assert.match(runDetail.main, /Run 18/);
    assert.match(runDetail.main, /timed out/);
    assertNamed(runDetail.main);
  }
});

test("board failures, dashboard, runs and run detail agree when a run has no crawl_run_boards rows", async () => {
  const unrecordedRoutes: Record<string, Response> = {
    "/api/admin/session": open([], true),
    "/api/admin/summary": json({ approvalsWaiting: 0, openReports: 0, openPrivacyRequests: 0, lastRunFailedBoards: 1, lastRunTotalBoards: 1063, lastRunEndedAt: IDLE, crawlScheduleIst: ["05:30", "13:30", "21:30"] }),
    "/api/admin/overview": json({
      generatedAt: IDLE, timezone: "Asia/Kolkata",
      windows: { days7: { start: "2026-12-03", end: "2026-12-09" }, days30: { start: "2026-11-10", end: "2026-12-09" } },
      accounts: { verified: 3, newVerified: { days7: 1, days30: 3 }, signInActivity: { days7: 2, days30: 3 }, signupsByDay: [] },
      catalog: { jobs: 10707, companies: 250, freshness: IDLE, boards: 1063, platforms: [] },
      usageActivity: null,
    }),
    "/api/admin/audit": json({ items: [], next: null }),
    "/api/admin/crawl/status": json({ running: false, paused: false, boardsDone: 1063, boardsTotal: 1063, activity: IDLE, updatedAt: IDLE }),
    "/api/admin/crawl/runs": json({
      items: [{
        id: 124,
        startedAt: "2026-12-09T16:00:00.000Z",
        finishedAt: "2026-12-09T16:28:00.000Z",
        status: "ok",
        boardsOk: 1062,
        boardsFailed: 1,
        published: { new: 123, updated: 192, closed: 67 },
        failures: [],
      }],
      next: null,
    }),
    "/api/admin/crawl/runs/124": json({
      id: 124,
      startedAt: "2026-12-09T16:00:00.000Z",
      finishedAt: "2026-12-09T16:28:00.000Z",
      status: "ok",
      boardsOk: 1062,
      boardsFailed: 1,
      published: { new: 123, updated: 192, closed: 67 },
      failures: [],
      boards: [],
    }),
  };

  const dash = await decideAdmin({ section: "dashboard", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(unrecordedRoutes) });
  assert.equal(dash.kind, "page");
  if (dash.kind === "page") {
    assert.match(dash.main, /Board failures, last crawl[\s\S]*?>1<\/p>[\s\S]*?1 of 1063 boards/);
    assert.match(dash.main, /1062 boards OK, 1 failed\./);
  }

  const failures = await decideAdmin({ section: "failures", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(unrecordedRoutes) });
  assert.equal(failures.kind, "page");
  if (failures.kind === "page") {
    assert.match(failures.main, /The 9 Dec, 21:30 IST run had 1 failed board; this crawler version didn&#39;t record which one\./);
    assert.equal(failures.main.includes("finished cleanly"), false);
    assert.equal(failures.main.includes("Zero failures"), false);
  }

  const runs = await decideAdmin({ section: "runs", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(unrecordedRoutes) });
  assert.equal(runs.kind, "page");
  if (runs.kind === "page") {
    assert.match(runs.main, /#124[\s\S]*?adm-card-warn-num[^>]*><span class="adm-cell-label">Failed<\/span>1<\/td>/);
    for (const label of ["Took", "Failed", "New", "Updated", "Closed"]) {
      assert.match(runs.main, new RegExp(`<span class="adm-cell-label">${label}</span>`));
    }
  }

  const runDetail124 = await decideAdmin({ section: "runs", fragment: false, query: new URLSearchParams("run=124"), now: NOW, read: reader(unrecordedRoutes) });
  assert.equal(runDetail124.kind, "page");
  if (runDetail124.kind === "page") {
    assert.match(runDetail124.main, /Boards OK<\/p><p class="adm-num sm">1062<\/p>/);
    assert.match(runDetail124.main, /Failed<\/p><p class="adm-num sm adm-card-warn-num">1<\/p>/);
    assert.match(runDetail124.main, /Failed boards · 1/);
    assert.match(runDetail124.main, /The 9 Dec, 21:30 IST run had 1 failed board; this crawler version didn&#39;t record which one\./);
  }
});

test("step-up retries the write once and a second 428 stops", async () => {
  globalThis.NAUKRI247_ADMIN_TEST = "1";
  const ask = globalThis as { naukri247Admin?: { exchange: (req: { url: string; method: string; body: unknown; reasonRequired: boolean; reason: string; destructive: boolean; confirmed: boolean }, io: { fetch: (url: string, init: { method: string }) => Promise<{ status: number; body: unknown }>; askCode: () => Promise<string> }) => Promise<{ kind: string; message: string; steppedUp: boolean }>; bulkPreviewSummary: (action: string, validIds: string[], known: Record<string, { label: string; state: string }>) => { rows: Array<{ label: string; effect: string }>; changeCount: number; noOpCount: number; submitLabel: string; summaryHint: string } } };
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
  const liveBulk = ask.naukri247Admin?.bulkPreviewSummary("hide", ["1042", "1043"], {
    "job:1042": { label: "Platform engineer · Example", state: "Live" },
    "job:1043": { label: "Junior tester · Fresh Co", state: "Hidden" },
  });
  assert.equal(liveBulk?.changeCount, 1);
  assert.equal(liveBulk?.noOpCount, 1);
  assert.equal(liveBulk?.rows[1]?.effect, "Already hidden · no change");
  assert.equal(liveBulk?.submitLabel, "Send 1 change for approval");
  assert.match(liveBulk?.summaryHint ?? "", /1 will change · 1 already hidden/);
  const liveRel = ask.naukri247Admin?.bulkPreviewSummary("release", ["7"], {
    "board:7": { label: "Example · greenhouse", state: "Active" },
  });
  assert.equal(liveRel?.changeCount, 0);
  assert.equal(liveRel?.rows[0]?.effect, "Already active · no change");
  assert.equal(liveRel?.submitLabel, "Send request (no changes)");
  delete ask.naukri247Admin;
  delete globalThis.NAUKRI247_ADMIN_TEST;
});

test("a missed announcement leaves the page alone and a job report is labelled", async () => {
  assert.equal(announcementFrom(null), null);
  assert.equal(announcementFrom({ announcement: null }), null);
  assert.deepEqual(announcementFrom({ announcement: { id: "3f1c2d4e-5a6b-4789-8abc-def012345678", text: "Catalog checks are running late.", link: "/coverage" } }), { text: "Catalog checks are running late.", href: "/coverage" });
  const report = jobReportForm("1042");
  assert.equal(jobReportForm("soft-paypal"), "");
  assert.match(report, /Report this job/);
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

test("worker serves rebuilt admin shell, /admin/invite, roles redirect, and keeps legacy fallback", async () => {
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
    if (url.pathname === "/api/auth/me") return json({ authenticated: true, username: "unit.owner", onboarding: false, adminOnly: true, totpEnabled: true });
    if (url.pathname === "/api/admin/session") return json(session({ mode: "locked", owner: true, twoStepOn: true }));
    return json({ code: "not_found" }, 404);
  });
  assert.equal(locked.status, 200);
  const lockedHtml = await locked.text();
  assert.match(lockedHtml, /Unlock admin mode/);
  assert.match(lockedHtml, />Account settings</);
  assert.match(lockedHtml, /adm-mobile-strip-locked[\s\S]*>Account settings<[\s\S]*data-admin-signout>Sign out</);
  const lockedMarkup = lockedHtml.replace(/<script[\s\S]*?<\/script>/g, "");
  assert.equal(lockedMarkup.includes('href="/jobs"'), false);

  const staffLocked = await handleRequest(new Request("https://preview.local/admin", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return json({ authenticated: true, username: "unit.catalog", onboarding: false, adminOnly: false, totpEnabled: true });
    if (url.pathname === "/api/admin/session") return json(session({ mode: "locked", owner: false, roles: ["catalog"], twoStepOn: true }));
    return json({ code: "not_found" }, 404);
  });
  assert.equal(staffLocked.status, 200);
  const staffLockedHtml = await staffLocked.text();
  assert.match(staffLockedHtml, /adm-unlock-staff[\s\S]*Catalog and moderation[\s\S]*href="\/jobs">Jobs site</);

  const rolesRedirect = await handleRequest(new Request("https://preview.local/admin/sections/roles", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async () => json({}));
  assert.equal(rolesRedirect.status, 303);
  assert.equal(rolesRedirect.headers.get("location"), "/admin/sections/staff");

  const inviteSignedOut = await handleRequest(new Request("https://preview.local/admin/invite"), snapshot, apiEnv, async () => json({}));
  assert.equal(inviteSignedOut.status, 303);
  assert.equal(inviteSignedOut.headers.get("location"), "/signin?next=%2Fadmin%2Finvite");

  const approvalsSignedOut = await handleRequest(new Request("https://preview.local/admin/sections/approvals"), snapshot, apiEnv, async () => json({}));
  assert.equal(approvalsSignedOut.status, 303);
  assert.equal(approvalsSignedOut.headers.get("location"), "/signin?next=%2Fadmin%2Fsections%2Fapprovals");

  const approvals401 = await decideAdmin({ section: "approvals", fragment: false, query: new URLSearchParams(), now: NOW, read: reader({ "/api/admin/session": json({ code: "signed_out" }, 401) }) });
  assert.deepEqual(approvals401, { kind: "redirect", location: "/signin?next=%2Fadmin%2Fsections%2Fapprovals" });

  const inviteSignedIn = await handleRequest(new Request("https://preview.local/admin/invite", { headers: { cookie: unitCookie } }), snapshot, apiEnv, async (input) => {
    const url = new URL(String(input));
    if (url.pathname === "/api/auth/me") return json({ authenticated: true, username: "neha.member", onboarding: false, email: "neha@gmail.com", totpEnabled: true });
    if (url.pathname === "/api/admin/session") return json(session({ mode: "locked" }));
    return json({ code: "not_found" }, 404);
  });
  assert.equal(inviteSignedIn.status, 200);
  const invHtml = await inviteSignedIn.text();
  assert.match(invHtml, /Join the naukri24x7 team/);
  assert.match(invHtml, /ne\*\*\*@g\*\*\*\.com/);
  assert.equal(invHtml.includes("neha@gmail.com"), false);
});

test("AS-10 owner profile view enforces off state, masking, reason prompt, detail, and staff denial", async () => {
  const offRoutes: Record<string, Response> = {
    "/api/admin/session": open(["profiles.read", "settings.write"], true),
    "/api/admin/summary": json({ approvalsWaiting: 0, openReports: 0, openPrivacyRequests: 0 }),
    "/api/admin/profiles": json({ code: "profile_view_off" }, 409),
  };
  const offPage = await decideAdmin({ section: "profiles", fragment: false, query: new URLSearchParams(), now: NOW, read: reader(offRoutes) });
  assert.equal(offPage.kind, "page");
  if (offPage.kind === "page") {
    assert.equal(offPage.status, 200);
    assert.match(offPage.main, /Owner profile view is turned off/);
    assert.match(offPage.main, /Open Feature settings/);
    assert.equal(offPage.main.includes("owner_profile_view"), false);
    assertNamed(offPage.main);
  }
  const offFrag = await decideAdmin({ section: "profiles", fragment: true, query: new URLSearchParams(), now: NOW, read: reader(offRoutes) });
  assert.equal(offFrag.kind, "fragment");
  if (offFrag.kind === "fragment") {
    assert.equal(offFrag.status, 200);
    assert.match(offFrag.html, /Owner profile view is turned off/);
  }

  const settingsPage = await decideAdmin({
    section: "settings",
    fragment: false,
    query: new URLSearchParams(),
    now: NOW,
    read: reader({
      "/api/admin/session": open(["settings.write", "profiles.read"], true),
      "/api/admin/summary": json({ approvalsWaiting: 0, openReports: 0, openPrivacyRequests: 0 }),
      "/api/admin/settings": json({ items: [{ key: "owner_profile_view", value: false }], next: null }),
    }),
  });
  assert.equal(settingsPage.kind, "page");
  if (settingsPage.kind === "page") {
    assert.match(settingsPage.main, /Owner profile view/);
    assert.match(settingsPage.main, /data-setting-pick="owner-profiles"/);
    assert.equal(settingsPage.main.includes("owner_profile_view"), false);
  }

  const staffDenied = await decideAdmin({
    section: "profiles",
    fragment: false,
    query: new URLSearchParams(),
    now: NOW,
    read: reader({
      "/api/admin/session": open(ROLE_PERMISSIONS.support ?? [], false, ["support"]),
      "/api/admin/summary": json({ approvalsWaiting: 0, openReports: 0, openPrivacyRequests: 0 }),
    }),
  });
  assert.equal(staffDenied.kind, "page");
  if (staffDenied.kind === "page") {
    assert.equal(staffDenied.status, 403);
    assert.match(staffDenied.main, /This needs Owner access/);
    assert.equal(staffDenied.main.includes("User profiles"), false);
  }

  const listBody = {
    items: [{
      accountId: 42,
      username: "rohan.kapoor",
      firstName: "Rohan",
      email: "ro***@e***.test",
      created: "2026-12-08",
      verified: true,
      completeness: { filled: 9, total: 11 },
      skills: ["Java", "Go", "PostgreSQL", "TypeScript", "Docker"],
    }],
    next: "cursor-next-25",
  };
  const onRoutes: Record<string, Response> = {
    "/api/admin/session": open(["profiles.read"], true),
    "/api/admin/summary": json({ approvalsWaiting: 0, openReports: 0, openPrivacyRequests: 0 }),
    "/api/admin/profiles": json(listBody),
    "/api/admin/profiles/42?reason=other%3AInvestigating%20duplicate%20reports": json({
      accountId: 42,
      username: "rohan.kapoor",
      name: "Rohan Kapoor",
      accountName: "Rohan Kapoor",
      created: "2026-12-08",
      verified: true,
      contact: { email: "rohan.kapoor@example.test", contactEmail: "rohan.work@example.test", phone: "+91-9876543210" },
      completeness: { filled: 9, total: 11 },
      hasProfile: true,
      updatedDay: "2026-12-10",
      sectionUpdatedDays: { basics: "2026-12-10", summary: "2026-12-10", education: "2026-12-10", experience: "2026-12-10", projects: "2026-12-10", skills: "2026-12-10", achievements: null, certifications: null, publications: null, availability: "2026-12-10", preferences: "2026-12-10" },
      profile: {
        basics: { name: "Rohan Kapoor", headline: "Backend Engineer", city: "Bengaluru", contactEmail: "rohan.work@example.test", phone: "+91-9876543210", links: [{ label: "GitHub", url: "https://github.com/rohan" }] },
        summary: "Builds distributed systems.",
        education: [{ institute: "IIIT Delhi", degree: "B.Tech", branch: "CSE", start: "2020-08", end: "2024-05", expectedGraduation: false, grade: "9.1", coursework: ["Databases"] }],
        experience: [{ company: "Acme Cloud", role: "Software Engineer", type: "full_time", start: "2024-06", end: "", ongoing: true, location: "Bengaluru", workMode: "hybrid", skills: [{ name: "Java" }], bullets: ["Built APIs"] }],
        projects: [{ title: "Indexer", oneLiner: "Fast search", role: "Author", teamSize: 1, start: "2024-01", end: "2024-04", links: [], skills: [], bullets: ["Indexed jobs"] }],
        skills: [{ name: "Java", level: "advanced", years: 3 }],
        achievements: [],
        certifications: [],
        publications: [],
        availability: { noticeDays: 30, earliestJoining: "2026-12-20", graduation: "2024-05" },
        preferences: { roles: ["backend"], jobTypes: ["full_time"], workModes: ["remote", "hybrid"], locations: ["Bengaluru"], relocate: true, remoteIndia: true, salaryMin: 1800000, salaryMax: 2400000, stipendMin: null, companyTypes: ["product"] },
        experienceOverride: null,
      },
    }),
  };

  let fetchedPaths: string[] = [];
  const baseRead = reader(onRoutes);
  const trackingRead: AdminRead = async (path) => {
    fetchedPaths.push(path);
    return baseRead(path);
  };

  const listPage = await decideAdmin({ section: "profiles", fragment: false, query: new URLSearchParams("id=42"), now: NOW, read: trackingRead });
  assert.equal(listPage.kind, "page");
  assert.equal(fetchedPaths.some((p) => p.includes("/api/admin/profiles/42")), false);
  if (listPage.kind === "page") {
    assert.match(listPage.main, /ro\*\*\*@e\*\*\*\.test/);
    assert.equal(listPage.main.includes("rohan.kapoor@example.test"), false);
    assert.match(listPage.main, /9 \/ 11/);
    assert.match(listPage.main, /<span class="adm-cell-label">Joined<\/span>/);
    assert.match(listPage.main, /<span class="adm-cell-label">Profile<\/span>/);
    assert.match(listPage.main, /Next 25/);
    assert.match(listPage.main, /Why are you viewing Rohan\?/);
    assert.equal(listPage.main.includes("Export CSV"), false);
    assertNamed(listPage.main);
  }

  const badReasonPage = await decideAdmin({ section: "profiles", fragment: false, query: new URLSearchParams("id=42&reason=bogus"), now: NOW, read: trackingRead });
  assert.equal(badReasonPage.kind, "page");
  if (badReasonPage.kind === "page") {
    assert.match(badReasonPage.main, /Choose a reason, or enter 10–200 characters for Other/);
    assertNamed(badReasonPage.main);
  }

  const detailPage = await decideAdmin({
    section: "profiles",
    fragment: false,
    query: new URLSearchParams("id=42&reason=other%3AInvestigating+duplicate+reports"),
    now: NOW,
    read: trackingRead,
  });
  assert.equal(detailPage.kind, "page");
  if (detailPage.kind === "page") {
    assert.match(detailPage.main, /rohan\.kapoor@example\.test/);
    assert.match(detailPage.main, /\+91-9876543210/);
    assert.match(detailPage.main, /Acme Cloud/);
    assert.match(detailPage.main, /IIIT Delhi/);
    assert.match(detailPage.main, /Other — Investigating duplicate reports/);
    assert.match(detailPage.main, /data-profile-detail/);
    assert.equal(detailPage.main.includes("Suspend"), false);
    assert.equal(detailPage.main.includes("Send message"), false);
    assertNamed(detailPage.main);
  }
});

test("crawl progress keeps the saved trial separate on runs and overview", async () => {
  const trial = { running: true, paused: false, boardsDone: 5, boardsTotal: 3000, updatedAt: IDLE };
  async function render(status: object | null, section = "runs") {
    const page = await decideAdmin({ section, fragment: false, query: new URLSearchParams(), now: NOW, read: reader({
      "/api/admin/session": open([], true),
      "/api/admin/summary": json({ approvalsWaiting: 0, openReports: 0, openPrivacyRequests: 0, crawlScheduleIst: ["05:30"] }),
      "/api/admin/crawl/status": status && json(status),
      "/api/admin/crawl/runs": json({ items: [], next: null }),
    }) });
    assert.equal(page.kind, "page");
    return page.main;
  }
  for (const section of ["runs", "dashboard"]) {
    for (const currentBoardsDone of [0, 143]) {
      const html = await render({ ...trial, currentBoardsDone }, section);
      if (section === "dashboard") {
        assert.match(html, /<p class="adm-num has-count adm-crawl-state">Running<\/p><p class="adm-lbl adm-crawl-count">/);
        assert.ok(html.includes(`<p class="adm-lbl adm-crawl-count">${currentBoardsDone} of 3,000 boards</p>`));
        assert.doesNotMatch(html, /Running ·/);
      } else {
        assert.ok(html.includes(`Running · ${currentBoardsDone} of 3,000 boards`));
        assert.doesNotMatch(html, /Running · 5 of/);
      }
    }
    for (const status of [trial, { ...trial, currentBoardsDone: null }]) {
      const html = await render(status, section);
      assert.match(html, />Running</);
      assert.doesNotMatch(html, /Running ·/);
      assert.doesNotMatch(html, /adm-crawl-count/);
    }
    const previousFull = await render({ ...trial, boardsDone: 3000, currentBoardsDone: 1 }, section);
    if (section === "dashboard") {
      assert.match(previousFull, /<p class="adm-num has-count adm-crawl-state">Running<\/p><p class="adm-lbl adm-crawl-count">1 of 3,000 boards<\/p>/);
      assert.doesNotMatch(previousFull, /3,000 of|Running ·/);
    } else {
      assert.match(previousFull, /Running · 1 of 3,000 boards/);
      assert.doesNotMatch(previousFull, /Running · 3,000/);
    }
    const failed = await render(null, section);
    assert.doesNotMatch(failed, /Idle ·|running on schedule|Running ·/);
    if (section === "dashboard") {
      assert.match(failed, /<p class="adm-num sm adm-crawl-state">Status unavailable<\/p>/);
    } else {
      assert.match(failed, /margin-bottom:28px"><section class="adm-card" data-admin-degraded="1">[\s\S]*Live crawl status/);
    }
  }
  const first = await render({ ...trial, lastFinishedAt: null, currentBoardsDone: null });
  assert.doesNotMatch(first, /Last finished run|Running ·/);
  const activePaused = await render({ ...trial, paused: true, currentBoardsDone: 2 });
  assert.match(activePaused, /Running · 2 of 3,000 boards/);
  assert.match(activePaused, /Scheduled crawls are paused/);
  const idle = await render({ ...trial, running: false, currentBoardsDone: null });
  assert.match(idle, /Idle · next crawl at 05:30 IST/);
  assert.match(idle, /Last finished run · 5 boards · [^<]+IST/);
  assert.match(await render({ ...trial, running: false, paused: true }), /Paused · scheduled crawls are off/);
});
