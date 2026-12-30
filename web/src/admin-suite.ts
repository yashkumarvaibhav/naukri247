import { ownerDashboardMain, parseOwnerOverview, type OwnerOverview } from "./admin.ts";
import { adminSectionIcon } from "./admin-icons.ts";
import { agoLabel, formatIst, formatIstDay, formatIstDayTime, formatIstHeadingDate, formatIstTime } from "./time.ts";

/**
 * Admin UI rebuild (AU-1..AU-6) on top of the AS-1..AS-9 / AS-1b backend contracts.
 */

const PERMISSIONS = [
  "staff.manage", "audit.read", "approvals.decide", "controls.write", "settings.write",
  "privacy.approve", "announcements.approve", "dashboard.read", "admin_sessions.manage", "profiles.read",
  "accounts.lookup", "accounts.verification.resend", "accounts.sessions.revoke", "accounts.suspend",
  "invites.pilot", "privacy.record", "announcements.draft", "privacy.fulfil",
  "catalog.read", "catalog.jobs.hide", "catalog.apply_override", "catalog.reports.resolve",
  "catalog.boards.quarantine", "catalog.sources.stage", "catalog.bulk.propose",
  "crawl.read", "crawl.retry", "crawl.cancel", "crawl.stop",
] as const;

const ROLES = ["support", "privacy", "catalog", "crawl_ops"] as const;

export const SETTING_KEYS = [
  "jobs_activity.enabled", "digest.enabled", "pilot.invite_only_signup", "announcements.enabled", "owner_profile_view",
] as const;

export const CONTROL_KEYS = ["crawl_scheduled", "digest_scheduled"] as const;

const STAGED_PLATFORMS = [
  "greenhouse", "lever", "ashby", "workday", "smartrecruiters", "workable",
  "keka", "darwinbox", "zohorecruit", "freshteam", "bamboohr", "recruitee", "pinpoint", "icims",
] as const;

export const ROLE_PERMISSIONS: Record<string, readonly string[]> = {
  support: ["accounts.lookup", "accounts.verification.resend", "accounts.sessions.revoke", "accounts.suspend", "invites.pilot", "privacy.record", "announcements.draft"],
  privacy: ["privacy.fulfil"],
  catalog: ["catalog.read", "catalog.jobs.hide", "catalog.apply_override", "catalog.reports.resolve", "catalog.boards.quarantine", "catalog.sources.stage", "catalog.bulk.propose"],
  crawl_ops: ["crawl.read", "crawl.retry", "crawl.cancel", "crawl.stop"],
};

const ROLE_DESCRIPTIONS: Record<string, { label: string; desc: string }> = {
  support: { label: "Support", desc: "Look up an account, resend verification, end sessions, suspend, pilot invites." },
  privacy: { label: "Privacy", desc: "Complete approved export and erasure requests. Usually given with Support." },
  catalog: { label: "Catalog and moderation", desc: "Hide jobs, fix apply links, resolve reports, quarantine boards, propose boards." },
  crawl_ops: { label: "Crawl operations", desc: "See runs and failures, retry a board, stop a crawl gracefully." },
};

const SETTING_META: Record<string, { uiKey: string; label: string; desc: string; whenOn: string; whenOff: string }> = {
  "jobs_activity.enabled": {
    uiKey: "activity",
    label: "Jobs activity",
    desc: "Count daily and monthly active accounts for the dashboard. Only for people who agreed.",
    whenOn: "Starts counting activity for accounts that agreed.",
    whenOff: "Stops counting Jobs activity until turned back on.",
  },
  "digest.enabled": {
    uiKey: "digest",
    label: "Email digests",
    desc: "Send job alert emails to people who turned them on.",
    whenOn: "Starts sending scheduled job alert email digests.",
    whenOff: "Stops all digest emails until turned back on.",
  },
  "pilot.invite_only_signup": {
    uiKey: "invite-only",
    label: "Sign-up by invite only",
    desc: "New accounts need a pilot invite. Existing accounts are not affected.",
    whenOn: "From now on, sign-up asks for a pilot invite code.",
    whenOff: "Anyone can create a new account without a pilot invite.",
  },
  "announcements.enabled": {
    uiKey: "banner",
    label: "Announcement banner",
    desc: "Show an approved announcement across the site.",
    whenOn: "Shows any active approved announcement on the site.",
    whenOff: "Hides any live announcement.",
  },
  "owner_profile_view": {
    uiKey: "owner-profiles",
    label: "Owner profile view",
    desc: "Let the site owner read users' saved profiles for support, safety, and checking job matches. Staff never get access.",
    whenOn: "Turns on User profiles for the site owner. Every list page and detail open is logged.",
    whenOff: "Stops profile reads right away. User profiles shows why it is off.",
  },
};

export interface NavItem {
  id: string;
  label: string;
  group: "OVERVIEW" | "CATALOG" | "CRAWL" | "SUPPORT" | "OWNER";
  anyOf: readonly string[];
  ownerOnly?: boolean;
  badge?: "reports" | "failures" | "privacy" | "approvals";
  warnBadge?: boolean;
}

export const ADMIN_SECTIONS: readonly NavItem[] = [
  { id: "dashboard", label: "Dashboard", group: "OVERVIEW", anyOf: ["dashboard.read"] },
  { id: "jobs", label: "Jobs", group: "CATALOG", anyOf: ["catalog.read"] },
  { id: "boards", label: "Boards", group: "CATALOG", anyOf: ["catalog.read"] },
  { id: "reports", label: "Reports", group: "CATALOG", anyOf: ["catalog.reports.resolve"], badge: "reports" },
  { id: "quarantine", label: "Quarantine", group: "CATALOG", anyOf: ["catalog.boards.quarantine", "catalog.read"] },
  { id: "staged", label: "Staged sources", group: "CATALOG", anyOf: ["catalog.sources.stage"] },
  { id: "bulk", label: "Bulk changes", group: "CATALOG", anyOf: ["catalog.bulk.propose"] },
  { id: "runs", label: "Progress and runs", group: "CRAWL", anyOf: ["crawl.read"] },
  { id: "failures", label: "Board failures", group: "CRAWL", anyOf: ["crawl.read"], badge: "failures", warnBadge: true },
  { id: "changes", label: "Published changes", group: "CRAWL", anyOf: ["crawl.read"] },
  { id: "requests", label: "Control requests", group: "CRAWL", anyOf: ["crawl.read", "crawl.retry", "crawl.cancel", "crawl.stop"] },
  { id: "lookup", label: "Account lookup", group: "SUPPORT", anyOf: ["accounts.lookup"] },
  { id: "pilot", label: "Pilot invites", group: "SUPPORT", anyOf: ["invites.pilot"] },
  { id: "privacy", label: "Privacy requests", group: "SUPPORT", anyOf: ["privacy.record", "privacy.fulfil", "privacy.approve"], badge: "privacy" },
  { id: "approvals", label: "Approvals", group: "OWNER", anyOf: ["approvals.decide"], ownerOnly: true, badge: "approvals" },
  { id: "profiles", label: "User profiles", group: "OWNER", anyOf: ["profiles.read"], ownerOnly: true },
  { id: "staff", label: "Staff and roles", group: "OWNER", anyOf: ["staff.manage"], ownerOnly: true },
  { id: "controls", label: "Pause and resume", group: "OWNER", anyOf: ["controls.write"], ownerOnly: true },
  { id: "settings", label: "Feature settings", group: "OWNER", anyOf: ["settings.write"], ownerOnly: true },
  { id: "announcements", label: "Announcements", group: "OWNER", anyOf: ["announcements.approve", "announcements.draft"] },
  { id: "audit", label: "Audit trail", group: "OWNER", anyOf: ["audit.read"], ownerOnly: true },
  { id: "sessions", label: "Admin sessions", group: "OWNER", anyOf: ["admin_sessions.manage"], ownerOnly: true },
  { id: "backup-codes", label: "Backup codes", group: "OWNER", anyOf: [], ownerOnly: true },
];

export interface AdminSession {
  mode: "locked" | "open";
  owner: boolean;
  roles: string[];
  permissions: string[];
  twoStepOn: boolean;
  idleExpiresAt: string | null;
  expiresAt: string | null;
  stepUpUntil: string | null;
}

export interface AdminSummary {
  approvalsWaiting?: number;
  openReports?: number;
  openPrivacyRequests?: number;
  lastRunFailedBoards?: number;
  lastRunTotalBoards?: number;
  lastRunEndedAt?: string | null;
  crawlScheduleIst?: string[];
}

export interface AdminHeaderMeta {
  mode: "open" | "locked";
  owner: boolean;
  roles: readonly string[];
  locksAt?: string | null;
  drawerHtml?: string;
  showMenu?: boolean;
}

export type AdminExpiry = "idle" | "absolute";

export interface AdminRead {
  (pathAndQuery: string): Promise<Response | null>;
}

export type AdminDecision =
  | { kind: "legacy" }
  | { kind: "redirect"; location: string }
  | { kind: "page"; status: number; title: string; main: string; header: AdminHeaderMeta }
  | { kind: "fragment"; status: number; html: string };

const GET_RULES: { pattern: RegExp; keys: readonly string[] }[] = [
  { pattern: /^\/api\/admin\/session$/, keys: [] },
  { pattern: /^\/api\/admin\/summary$/, keys: [] },
  { pattern: /^\/api\/admin\/sessions$/, keys: [] },
  { pattern: /^\/api\/admin\/overview$/, keys: [] },
  { pattern: /^\/api\/admin\/staff$/, keys: [] },
  { pattern: /^\/api\/admin\/audit$/, keys: ["actor", "action", "target", "from", "to", "cursor"] },
  { pattern: /^\/api\/admin\/audit\/export\.csv$/, keys: ["actor", "action", "target", "from", "to"] },
  { pattern: /^\/api\/admin\/approvals$/, keys: ["status", "cursor"] },
  { pattern: /^\/api\/admin\/approvals\/[A-Za-z0-9_-]{1,80}$/, keys: [] },
  { pattern: /^\/api\/admin\/controls$/, keys: [] },
  { pattern: /^\/api\/admin\/settings$/, keys: [] },
  { pattern: /^\/api\/admin\/announcements$/, keys: [] },
  { pattern: /^\/api\/admin\/accounts\/lookup$/, keys: ["email", "id"] },
  { pattern: /^\/api\/admin\/accounts\/[A-Za-z0-9_-]{1,40}\/email-events$/, keys: [] },
  { pattern: /^\/api\/admin\/invites$/, keys: [] },
  { pattern: /^\/api\/admin\/privacy-requests$/, keys: [] },
  { pattern: /^\/api\/admin\/catalog\/jobs$/, keys: ["q", "company", "board", "state", "cursor"] },
  { pattern: /^\/api\/admin\/catalog\/jobs\/[A-Za-z0-9_-]{1,80}$/, keys: [] },
  { pattern: /^\/api\/admin\/catalog\/boards$/, keys: ["state", "cursor"] },
  { pattern: /^\/api\/admin\/catalog\/boards\/[A-Za-z0-9_-]{1,80}$/, keys: [] },
  { pattern: /^\/api\/admin\/catalog\/reports$/, keys: ["status", "cursor"] },
  { pattern: /^\/api\/admin\/catalog\/staged-sources$/, keys: ["cursor"] },
  { pattern: /^\/api\/admin\/crawl\/status$/, keys: [] },
  { pattern: /^\/api\/admin\/crawl\/runs$/, keys: ["cursor"] },
  { pattern: /^\/api\/admin\/crawl\/runs\/[A-Za-z0-9_-]{1,80}$/, keys: [] },
  { pattern: /^\/api\/admin\/crawl\/requests$/, keys: [] },
  { pattern: /^\/api\/admin\/profiles$/, keys: ["q", "cursor"] },
  { pattern: /^\/api\/admin\/profiles\/[1-9][0-9]{0,18}$/, keys: ["reason"] },
  { pattern: /^\/api\/announcements\/active$/, keys: [] },
];

const WRITE_RULES: { pattern: RegExp; methods: readonly string[] }[] = [
  { pattern: /^\/api\/admin\/session$/, methods: ["POST", "DELETE"] },
  { pattern: /^\/api\/admin\/session\/step-up$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/sessions\/[A-Za-z0-9_-]{1,80}$/, methods: ["DELETE"] },
  { pattern: /^\/api\/admin\/backup-codes$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/staff\/invites$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/staff\/invites\/accept$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/staff\/invites\/[A-Za-z0-9_-]{1,80}$/, methods: ["DELETE"] },
  { pattern: /^\/api\/admin\/staff\/(?!invites$)[A-Za-z0-9_-]{1,40}\/roles$/, methods: ["PUT"] },
  { pattern: /^\/api\/admin\/staff\/(?!invites$)[A-Za-z0-9_-]{1,40}$/, methods: ["DELETE"] },
  { pattern: /^\/api\/admin\/approvals\/[A-Za-z0-9_-]{1,80}\/(?:approve|reject)$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/controls\/(?:crawl_scheduled|digest_scheduled)$/, methods: ["PUT"] },
  { pattern: /^\/api\/admin\/settings\/(?:jobs_activity\.enabled|digest\.enabled|pilot\.invite_only_signup|announcements\.enabled|owner_profile_view)$/, methods: ["PUT"] },
  { pattern: /^\/api\/admin\/announcements$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/announcements\/[A-Za-z0-9_-]{1,80}\/(?:submit|end)$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/accounts\/[A-Za-z0-9_-]{1,40}\/verification\/resend$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/accounts\/[A-Za-z0-9_-]{1,40}\/sessions\/revoke$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/accounts\/[A-Za-z0-9_-]{1,40}\/(?:suspend|restore)$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/invites$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/invites\/[A-Za-z0-9_-]{1,80}$/, methods: ["DELETE"] },
  { pattern: /^\/api\/admin\/privacy-requests$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/privacy-requests\/[A-Za-z0-9_-]{1,80}\/fulfil$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/catalog\/jobs\/[A-Za-z0-9_-]{1,80}\/(?:hide|restore)$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/catalog\/jobs\/[A-Za-z0-9_-]{1,80}\/apply-override$/, methods: ["PUT", "DELETE"] },
  { pattern: /^\/api\/admin\/catalog\/boards\/[A-Za-z0-9_-]{1,80}\/(?:quarantine|release)$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/catalog\/reports\/[A-Za-z0-9_-]{1,80}\/resolve$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/catalog\/staged-sources$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/catalog\/staged-sources\/[A-Za-z0-9_-]{1,80}\/submit$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/catalog\/bulk$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/crawl\/requests$/, methods: ["POST"] },
  { pattern: /^\/api\/admin\/crawl\/requests\/[A-Za-z0-9_-]{1,80}\/cancel$/, methods: ["POST"] },
];

const COUNTS = new Intl.NumberFormat("en-IN");

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function esc(value: string): string {
  return value.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;").replaceAll("'", "&#39;");
}

function clip(value: unknown, max: number): string | null {
  if (typeof value !== "string") return null;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed.length > max || /[\u0000-\u001f<>]/.test(trimmed)) return null;
  return trimmed;
}

function ident(value: unknown, max = 80): string | null {
  if (typeof value === "number" && Number.isSafeInteger(value) && value > 0 && String(value).length <= max) return String(value);
  const text = clip(value, max);
  return text !== null && /^[A-Za-z0-9_-]+$/.test(text) ? text : null;
}

function numVal(value: unknown): number | null {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0 && value <= 1_000_000_000 ? value : null;
}

function when(value: unknown): string {
  const text = clip(value, 40);
  if (text === null) return "—";
  if (/^\d{4}-\d{2}-\d{2}$/.test(text)) return text;
  return formatIstDayTime(text) ?? formatIst(text) ?? "—";
}

function shortDay(value: unknown): string {
  const text = clip(value, 40);
  if (text === null) return "—";
  if (/^\d{4}-\d{2}-\d{2}$/.test(text)) return formatIstDay(`${text}T00:00:00Z`) ?? text;
  return formatIstDay(text) ?? "—";
}

function shortTime(value: unknown): string {
  const text = clip(value, 40);
  return text === null ? "—" : (formatIstTime(text) ?? "—");
}

function durationLabel(start: unknown, end: unknown): string {
  const s = typeof start === "string" ? Date.parse(start) : NaN;
  const e = typeof end === "string" ? Date.parse(end) : NaN;
  if (!Number.isFinite(s) || !Number.isFinite(e) || e < s) return "—";
  const mins = Math.max(1, Math.round((e - s) / 60_000));
  return `${mins} min`;
}

export function maskEmailAddress(raw: string): string {
  const at = raw.indexOf("@");
  if (at <= 0 || at === raw.length - 1) return "Signed-in account";
  const local = raw.slice(0, at);
  const domain = raw.slice(at + 1);
  const dot = domain.indexOf(".");
  const host = dot < 0 ? domain : domain.slice(0, dot);
  const rest = dot < 0 ? "" : domain.slice(dot);
  return `${local.slice(0, Math.min(2, local.length))}***@${host.slice(0, Math.min(1, host.length))}***${rest}`;
}

function maskedEmail(value: unknown): string {
  const text = clip(value, 80);
  if (text === null || !text.includes("@") || !text.includes("*") || /[^\w.*@+-]/.test(text)) return "Hidden";
  return text;
}

function noteText(value: unknown): string {
  const text = clip(value, 500);
  if (text === null || text.includes("@")) return "";
  return text;
}

function approvalText(value: unknown, max = 500): string | null {
  return clip(value, max);
}

function shortSha(value: unknown): string {
  const s = clip(value, 128);
  if (!s) return "—";
  return s.length > 12 ? `${s.slice(0, 4)}…${s.slice(-4)}` : s;
}

function shortAuditTargetId(value: unknown): { shown: string; full: string } | null {
  const s = clip(value, 120);
  if (!s) return null;
  if (/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(s)) {
    return { shown: s.slice(0, 8), full: s };
  }
  return { shown: s, full: s };
}

function httpsUrl(value: unknown): string | null {
  const text = clip(value, 2000);
  if (text === null) return null;
  try {
    const url = new URL(text);
    if (url.protocol !== "https:" || url.username !== "" || url.password !== "") return null;
    return url.href;
  } catch {
    return null;
  }
}

function sitePath(value: unknown): string | null {
  const text = clip(value, 200);
  if (text === null || !text.startsWith("/") || text.startsWith("//") || text.includes("\\") || text.includes("?")) return null;
  return text;
}

function linkHtml(value: unknown, label: string, cls = ""): string {
  const href = httpsUrl(value);
  const classAttr = cls ? ` class="${esc(cls)}"` : "";
  return href === null ? esc(label) : `<a${classAttr} href="${esc(href)}" rel="noopener noreferrer">${esc(label)}</a>`;
}

function allowed(session: AdminSession, permission: string): boolean {
  return session.owner || session.permissions.includes(permission);
}

export function canSee(session: AdminSession, id: string): boolean {
  const item = ADMIN_SECTIONS.find((section) => section.id === id);
  if (item === undefined) return false;
  if (session.owner) return true;
  if (item.ownerOnly) return false;
  return item.anyOf.some((permission) => session.permissions.includes(permission));
}

export function visibleNav(session: AdminSession): NavItem[] {
  return ADMIN_SECTIONS.filter((item) => canSee(session, item.id));
}

export function adminExpiry(session: AdminSession, now: number): AdminExpiry | null {
  if (session.mode !== "open") return null;
  const absolute = Date.parse(session.expiresAt ?? "");
  const idle = Date.parse(session.idleExpiresAt ?? "");
  if (Number.isFinite(absolute) && absolute <= now) return "absolute";
  if (Number.isFinite(idle) && idle <= now) return "idle";
  return null;
}

export function adminGetAllowed(pathAndQuery: string): boolean {
  if (pathAndQuery.length === 0 || pathAndQuery.length > 2000 || pathAndQuery.includes("#") || pathAndQuery.includes("\\")) return false;
  let url: URL;
  try {
    url = new URL(pathAndQuery, "https://naukri247.tech");
  } catch {
    return false;
  }
  if (url.origin !== "https://naukri247.tech") return false;
  const rule = GET_RULES.find((item) => item.pattern.test(url.pathname));
  if (rule === undefined) return false;
  const keys = [...url.searchParams.keys()];
  if (new Set(keys).size !== keys.length) return false;
  for (const key of keys) {
    if (!rule.keys.includes(key)) return false;
    const value = url.searchParams.get(key) ?? "";
    const limit = key === "email" ? 320 : key === "reason" ? 220 : 200;
    if (value.length === 0 || value.length > limit || /[\r\n<>]/.test(value)) return false;
  }
  return true;
}

export function adminWriteAllowed(pathname: string, method: string): boolean {
  return WRITE_RULES.some((rule) => rule.pattern.test(pathname) && rule.methods.includes(method));
}

export function suitePublicRoute(pathname: string, method: string): boolean {
  if (pathname === "/api/announcements/active" && (method === "GET" || method === "HEAD")) return true;
  return method === "POST" && /^\/api\/jobs\/[1-9][0-9]{0,17}\/report$/.test(pathname);
}

function instant(value: unknown): string | null {
  const text = clip(value, 40);
  if (text === null || !Number.isFinite(Date.parse(text))) return null;
  return text;
}

export function parseAdminSession(value: unknown): AdminSession | null {
  if (!isRecord(value)) return null;
  if (value.mode !== "locked" && value.mode !== "open") return null;
  if (typeof value.owner !== "boolean" || typeof value.twoStepOn !== "boolean") return null;
  if (!Array.isArray(value.roles) || !Array.isArray(value.permissions)) return null;
  const roles = value.roles.filter((role): role is string => typeof role === "string" && (ROLES as readonly string[]).includes(role));
  const permissions = value.permissions.filter((item): item is string => typeof item === "string" && (PERMISSIONS as readonly string[]).includes(item));
  const idle = value.idleExpiresAt === null ? null : instant(value.idleExpiresAt);
  const expires = value.expiresAt === null ? null : instant(value.expiresAt);
  const step = value.stepUpUntil === null ? null : instant(value.stepUpUntil);
  if (value.idleExpiresAt !== null && idle === null) return null;
  if (value.expiresAt !== null && expires === null) return null;
  if (value.stepUpUntil !== null && step === null) return null;
  return { mode: value.mode, owner: value.owner, roles, permissions, twoStepOn: value.twoStepOn, idleExpiresAt: idle, expiresAt: expires, stepUpUntil: step };
}

function parseSummary(slot: Slot | undefined): AdminSummary | null {
  if (!slot?.ok || !isRecord(slot.value)) return null;
  const v = slot.value;
  return {
    approvalsWaiting: numVal(v.approvalsWaiting) ?? undefined,
    openReports: numVal(v.openReports) ?? undefined,
    openPrivacyRequests: numVal(v.openPrivacyRequests) ?? undefined,
    lastRunFailedBoards: numVal(v.lastRunFailedBoards) ?? undefined,
    lastRunTotalBoards: numVal(v.lastRunTotalBoards) ?? undefined,
    lastRunEndedAt: v.lastRunEndedAt === null ? null : (instant(v.lastRunEndedAt) ?? undefined),
    crawlScheduleIst: Array.isArray(v.crawlScheduleIst)
      ? v.crawlScheduleIst.filter((t): t is string => typeof t === "string" && /^\d{2}:\d{2}$/.test(t))
      : undefined,
  };
}

export function announcementFrom(value: unknown): { text: string; href: string | null } | null {
  const source = isRecord(value) && "announcement" in value ? value.announcement : value;
  if (source === null || source === undefined || !isRecord(source)) return null;
  const text = clip(source.text, 280);
  if (text === null) return null;
  return { text, href: sitePath(source.link) ?? sitePath(source.href) };
}

export function jobReportForm(jobId: string): string {
  if (!/^[1-9][0-9]{0,17}$/.test(jobId)) return "";
  return `<section class="job-report" aria-labelledby="report-job"><h2 id="report-job">Report this job</h2><p class="meta">Signed-in reports help us check a listing. Choose a reason. A note is optional.</p><form data-report-job data-job-id="${esc(jobId)}"><div class="admin-field"><label for="report-reason">What's wrong</label><select id="report-reason" name="reason" required><option value="scam">Scam</option><option value="duplicate">Duplicate</option><option value="broken_link">Broken link</option><option value="other">Other</option></select></div><div class="admin-field"><label for="report-note">Note, optional</label><textarea id="report-note" name="note" maxlength="500" rows="3"></textarea></div><button class="btn" type="submit">Send report</button><p data-report-status role="status"></p></form></section>`;
}

function sectionHref(id: string, query?: string): string {
  const base = id === "dashboard" ? "/admin" : `/admin/sections/${encodeURIComponent(id)}`;
  return query ? `${base}?${query}` : base;
}

function badgeCount(badge: NavItem["badge"], summary: AdminSummary | null): number | null {
  if (!badge) return null;
  if (!summary) return 0;
  if (badge === "reports") return summary.openReports ?? null;
  if (badge === "failures") return summary.lastRunFailedBoards ?? null;
  if (badge === "privacy") return summary.openPrivacyRequests ?? null;
  if (badge === "approvals") return summary.approvalsWaiting ?? null;
  return null;
}

function navLinksHtml(session: AdminSession, current: string, summary: AdminSummary | null): string {
  const items = visibleNav(session);
  const groups: { label: string; items: NavItem[] }[] = [];
  for (const item of items) {
    const groupLabel = !session.owner && item.id === "announcements" ? "SUPPORT" : item.group;
    let group = groups.find((entry) => entry.label === groupLabel);
    if (!group) {
      group = { label: groupLabel, items: [] };
      groups.push(group);
    }
    group.items.push(item);
  }
  return groups.map((group) => {
    const links = group.items.map((item) => {
      const active = item.id === current;
      const count = badgeCount(item.badge, summary);
      const countTag = count === null
        ? ""
        : `<span class="adm-nav-count${item.warnBadge && count > 0 ? " warn" : ""}">${count}</span>`;
      return `<a class="adm-nav-link" href="${sectionHref(item.id)}" data-admin-section="${esc(item.id)}"${active ? ' aria-current="page"' : ""}>${adminSectionIcon(item.id)}<span class="adm-nav-label">${esc(item.label)}</span>${countTag}</a>`;
    }).join("");
    return `<div class="adm-nav-group"><div class="adm-nav-group-label">${esc(group.label)}</div>${links}</div>`;
  }).join("");
}

function roleText(roles: readonly string[]): string {
  return roles.map((r) => ROLE_DESCRIPTIONS[r]?.label ?? r).filter(Boolean).join(", ");
}

function staffBanner(session: AdminSession, current: string): string {
  if (session.owner || session.roles.length === 0) return "";
  const firstPermitted = visibleNav(session)[0]?.id ?? current;
  if (current !== firstPermitted && session.roles.length > 0) return "";
  const items = session.roles.map((r) => {
    const info = ROLE_DESCRIPTIONS[r];
    return info ? `<li><strong>${esc(info.label)}:</strong> ${esc(info.desc)}</li>` : "";
  }).join("");
  const note = session.roles.includes("catalog")
    ? " Bulk changes and new boards go to the owner for approval."
    : session.roles.includes("support")
      ? " Account exports and erasures go to the owner for approval."
      : "";
  return `<div class="adm-card" style="display:flex;flex-wrap:wrap;justify-content:space-between;gap:12px;align-items:center;padding:14px 18px;margin-bottom:24px;font-size:14px">
    <span>You have <strong>${esc(roleText(session.roles))}</strong> access.${esc(note)}</span>
    <button type="button" class="adm-linkbtn" style="min-height:44px" data-staff-perms-toggle aria-expanded="false" aria-controls="adm-staff-perms">What can I do?</button>
    <div id="adm-staff-perms" hidden style="flex:1 0 100%;padding-top:10px;border-top:1px solid var(--line)"><ul style="margin:0;padding-left:18px;color:var(--muted)">${items}</ul></div>
  </div>`;
}

function reasonControl(id: string): string {
  return `<label class="adm-fl" for="${id}-reason">Reason (kept in the audit trail)</label>
    <textarea id="${id}-reason" class="adm-fld adm-reason" name="reason" required minlength="10" maxlength="500" rows="3" placeholder="At least 10 characters" data-char-count="${id}-reason-count" aria-describedby="${id}-reason-count"></textarea>
    <p id="${id}-reason-count" class="adm-char-count">0 / 500</p>`;
}

function stepUpControl(id: string): string {
  return `<label class="adm-fl" for="${id}-code">Authenticator code</label>
    <input id="${id}-code" class="adm-fld adm-mono" style="letter-spacing:.3em" name="stepUpCode" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="••••••" aria-describedby="${id}-code-hint">
    <p id="${id}-code-hint" class="adm-hint">Asked once every 5 minutes for changes like this.</p>`;
}

function changeForm(options: {
  id: string;
  action: string;
  method?: string;
  confirm?: string;
  undoAction?: string;
  undoLabel?: string;
  stepUp?: boolean;
  reason?: boolean;
  fields: string;
  submit: string;
  submitClass?: string;
  cancelHref?: string;
  cancelAttr?: string;
  hidden?: boolean;
  heading?: string;
  effect?: string;
  warnCard?: boolean;
  extraButtons?: string;
}): string {
  const method = options.method ?? "POST";
  const confirmAttr = options.confirm ? ` data-confirm="${esc(options.confirm)}"` : "";
  const undoAttr = options.undoAction ? ` data-undo-action="${esc(options.undoAction)}" data-undo-label="${esc(options.undoLabel ?? "Undo")}"` : "";
  const cls = `adm-card${options.warnCard ? " warn-card" : ""}`;
  return `<form id="${esc(options.id)}" class="${cls}" data-admin-write data-method="${esc(method)}" action="${esc(options.action)}"${confirmAttr}${undoAttr}${options.hidden ? " hidden" : ""}>
    ${options.heading ? `<h2 class="adm-h2">${esc(options.heading)}</h2>` : ""}
    ${options.effect ? `<p class="adm-lbl" style="margin-top:8px;line-height:1.5">${esc(options.effect)}</p>` : ""}
    <div data-form-alert class="adm-alert err" role="alert" hidden></div>
    ${options.fields}
    ${options.reason === false ? "" : reasonControl(options.id)}
    ${options.stepUp ? stepUpControl(options.id) : ""}
    <div class="adm-actions">
      <button class="adm-btn ${options.submitClass ?? "pri"}" type="submit">${esc(options.submit)}</button>
      ${options.extraButtons ?? ""}
      ${options.cancelHref ? `<a class="adm-btn" href="${esc(options.cancelHref)}">Cancel</a>` : options.cancelAttr ? `<button type="button" class="adm-btn" ${options.cancelAttr}>Cancel</button>` : ""}
    </div>
  </form>`;
}

function emptyCard(heading: string, copy: string, boxLabel: string): string {
  return `<section class="adm-card"><h2 class="adm-h2">${esc(heading)}</h2><p class="adm-lbl" style="margin-top:8px;line-height:1.5">${esc(copy)}</p><div style="margin-top:20px;padding:22px;border:1px dashed var(--line);border-radius:12px;text-align:center;color:var(--adm-eyebrow);font-size:14px">${esc(boxLabel)}</div></section>`;
}

function degradedBlock(title: string, section: string, detail?: string): string {
  return `<section class="adm-card" data-admin-degraded="1">
    <div class="adm-alert warn" role="status"><span class="adm-chip warn">Delayed</span> ${esc(title)} is temporarily unavailable. Anything already on the page is unchanged.${detail ? ` ${esc(detail)}` : ""}</div>
    <p><a class="adm-btn" href="${sectionHref(section)}" data-admin-section="${esc(section)}">Try again</a></p>
  </section>`;
}

function dialogs(): string {
  return `<dialog id="admin-confirm" aria-labelledby="admin-confirm-title"><h2 id="admin-confirm-title" class="adm-h2">Confirm this change</h2><p id="admin-confirm-text" class="adm-lbl" style="margin:10px 0 18px;line-height:1.5"></p><div class="adm-actions"><button type="button" class="adm-btn pri" id="admin-confirm-yes">Confirm</button><button type="button" class="adm-btn" id="admin-confirm-no">Cancel</button></div></dialog>
<dialog id="admin-step-up" aria-labelledby="admin-step-up-title"><h2 id="admin-step-up-title" class="adm-h2">Verify it's you</h2><p class="adm-lbl" style="margin:8px 0 14px;line-height:1.5">Enter the 6-digit code from your authenticator app. Asked once every 5 minutes for changes like this.</p><form id="admin-step-up-form"><label class="adm-fl" for="admin-step-up-code">Authenticator code</label><input id="admin-step-up-code" class="adm-code-fld" name="code" required autocomplete="one-time-code" inputmode="numeric" maxlength="6" placeholder="••••••"><p id="admin-step-up-status" class="adm-hint" role="alert"></p><div class="adm-actions"><button type="submit" class="adm-btn pri">Continue</button><button type="button" class="adm-btn" data-step-up-cancel>Cancel</button></div></form></dialog>`;
}

function deadlines(session: AdminSession): string {
  return `<p data-admin-deadlines hidden data-idle="${esc(session.idleExpiresAt ?? "")}" data-expires="${esc(session.expiresAt ?? "")}"></p>`;
}

function expiryCopy(kind: AdminExpiry): string {
  return kind === "absolute"
    ? "Admin mode ended after 8 hours. Enter a fresh authenticator code to continue."
    : "You were away for 15 minutes. This page stays where it was; enter a code to carry on.";
}

function pager(section: string, value: unknown, query: URLSearchParams, label = "Next"): string {
  if (!isRecord(value) || typeof value.next !== "string") return "";
  const cursor = value.next;
  if (!/^[A-Za-z0-9_~.=-]{1,200}$/.test(cursor)) return "";
  const params = new URLSearchParams();
  for (const [key, item] of query.entries()) {
    if (key !== "cursor" && item.length > 0 && item.length <= 200) params.set(key, item);
  }
  params.set("cursor", cursor);
  const qs = params.toString();
  return `<p style="margin-top:14px"><a class="adm-btn" href="${sectionHref(section, qs)}" data-admin-section="${esc(section)}" data-admin-query="${esc(qs)}">${esc(label)}</a></p>`;
}

function listRows(slot: Slot | undefined): Record<string, unknown>[] | null {
  if (!slot?.ok || !isRecord(slot.value) || !Array.isArray(slot.value.items)) return null;
  return slot.value.items.filter(isRecord).slice(0, 100);
}

function recordRows(value: unknown): Record<string, unknown>[] {
  return Array.isArray(value) ? value.filter(isRecord).slice(0, 50) : [];
}

function cell(value: unknown): string {
  const text = clip(value, 180);
  return text === null ? "—" : esc(text);
}

function stateChip(raw: unknown): string {
  const s = clip(raw, 40) ?? "";
  switch (s) {
    case "visible":
    case "active":
    case "ok":
    case "done":
    case "published":
    case "enrolled":
    case "approved":
    case "fulfilled":
    case "accepted":
    case "resolved":
      return `<span class="adm-chip ok">${esc(({
        visible: "Published", active: "Active", ok: "Done", done: "Done",
        published: "Live", enrolled: "Enrolled", approved: "Approved", fulfilled: "Done",
        accepted: "Accepted", resolved: "Resolved",
      } as Record<string, string>)[s] ?? s)}</span>`;
    case "hidden":
    case "unpublished":
    case "disabled":
    case "expired":
    case "ended":
    case "cancelled":
    case "draft":
    case "staged":
    case "dismissed":
    case "other":
      return `<span class="adm-chip">${esc(({
        hidden: "Hidden", unpublished: "Unpublished", disabled: "Disabled", expired: "Expired", ended: "Ended",
        cancelled: "Cancelled", draft: "Draft", staged: "Draft", dismissed: "Dismissed", other: "Other",
      } as Record<string, string>)[s] ?? s)}</span>`;
    case "quarantined":
    case "needs_review":
    case "pending":
    case "submitted":
    case "broken_link":
    case "denied":
    case "claimed":
    case "partial":
    case "received":
      return `<span class="adm-chip warn">${esc(({
        quarantined: "Quarantined", needs_review: "Needs review", pending: "Waiting",
        submitted: "Waiting approval", broken_link: "Broken link", denied: "Refused",
        claimed: "Running", partial: "Partial", received: "Waiting",
      } as Record<string, string>)[s] ?? s)}</span>`;
    case "scam":
    case "failed":
    case "rejected":
      return `<span class="adm-chip err">${esc(({ scam: "Scam", failed: "Failed", rejected: "Rejected" } as Record<string, string>)[s] ?? s)}</span>`;
    case "duplicate":
    case "queued":
      return `<span class="adm-chip info">${esc(({ duplicate: "Duplicate", queued: "Waiting" } as Record<string, string>)[s] ?? s)}</span>`;
    default:
      return `<span class="adm-chip">${esc(s || "—")}</span>`;
  }
}

export function renderLocked(session: AdminSession): string {
  const eyebrow = `${session.owner ? "OWNER ACCOUNT · " : ""}ADMIN MODE LOCKED`;
  const backupSwitch = session.owner
    ? `<button type="button" class="adm-linkbtn" style="margin-top:8px" data-unlock-mode-toggle>Use a backup code instead</button>`
    : "";
  const backupFields = session.owner
    ? `<div data-unlock-backup hidden>
        <label class="adm-fl" for="unlock-backup">Backup code</label>
        <p id="unlock-backup-help" class="adm-lbl" style="margin-bottom:12px">One of the 10 codes you saved when admin mode was first opened. Each works once.</p>
        <input id="unlock-backup" class="adm-code-fld backup" name="backupCode" autocomplete="off" maxlength="40" placeholder="xxxx-xxxx" aria-describedby="unlock-backup-help" disabled>
      </div>`
    : "";
  const card = session.twoStepOn
    ? `<form class="adm-card" style="padding:28px;margin-top:24px" data-admin-unlock>
        <div data-unlock-form-fields>
          <div data-unlock-totp>
            <label class="adm-fl" for="unlock-code" style="margin-top:0">Authenticator code</label>
            <p id="unlock-code-help" class="adm-lbl" style="margin-bottom:14px">The 6-digit code from your authenticator app for naukri24x7.</p>
            <input id="unlock-code" class="adm-code-fld" name="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="••••••" aria-describedby="unlock-code-help" required>
          </div>
          ${backupFields}
          <button class="adm-btn pri" style="width:100%;height:50px;margin-top:18px;font-size:16px" type="submit">Unlock</button>
          ${backupSwitch}
        </div>
        <div data-unlock-lockout hidden>
          <h2 class="adm-h2" data-lockout-heading>Unlocking is paused</h2>
          <p class="adm-lbl" style="margin-top:8px;line-height:1.5">5 wrong codes in a row. Every attempt was recorded. If this wasn't you, sign out of every device from Account settings.</p>
          <p class="adm-mono adm-card-warn-num" style="font-size:34px;font-weight:500;margin:18px 0 0" data-lockout-timer>15:00</p>
          <p class="adm-hint">minutes left</p>
        </div>
        <p data-admin-unlock-status class="adm-hint" role="alert" style="margin-top:12px"></p>
      </form>`
    : `<section class="adm-card" style="padding:28px;margin-top:24px">
        <p class="adm-lbl" style="line-height:1.5">Two-step verification is off. Turn it on in Account settings first, then come back here.</p>
        <div class="adm-actions"><a class="adm-btn pri" href="/accounts">Open Account settings</a></div>
      </section>`;
  const ownerRecovery = session.owner
    ? `<p class="adm-hint" style="margin-top:22px;padding-top:18px;border-top:1px solid var(--line);font-size:13px">Lost both your authenticator and your backup codes? Owner recovery is done on the API server, never on the site. See the release runbook.</p>`
    : "";
  const staffMeta = !session.owner && session.roles.length > 0
    ? `<p class="adm-unlock-staff">Signed in with <strong>${esc(roleText(session.roles))}</strong> access · <a href="/jobs">Jobs site</a></p>`
    : "";
  return `<main id="content" class="adm-auth-main" data-admin-suite data-admin-state="locked">
    <div class="adm-auth-narrow">
      <p class="adm-eb">${esc(eyebrow)}</p>
      <h1 class="adm-h1">Unlock admin mode</h1>
      ${staffMeta}
      ${card}
      <ul style="margin:24px 0 0;padding:0 0 0 18px;color:var(--muted);font-size:14px;line-height:1.6">
        <li>Admin mode closes after 15 minutes without activity, and always after 8 hours.</li>
        <li>Signing out of your account closes admin mode too.</li>
        <li>5 wrong codes lock unlocking for 15 minutes. Every attempt is recorded.</li>
      </ul>
      ${ownerRecovery}
    </div>
  </main>`;
}

export function renderInvite(options: { email: string; twoStepOn: boolean }): string {
  const emailDisplay = options.email ? maskEmailAddress(options.email) : "your signed-in account";
  const twoStepBadge = options.twoStepOn
    ? `<li style="display:flex;gap:10px;align-items:flex-start"><span class="adm-chip ok">Done</span><span>Two-step verification is on</span></li>`
    : `<li style="display:flex;gap:10px;align-items:flex-start"><span class="adm-chip warn">Needed</span><span>Two-step verification is off. Turn it on in Account settings first.</span></li>`;
  const setupBtn = options.twoStepOn
    ? ""
    : `<p style="margin:12px 0"><a class="adm-btn" href="/accounts">Open Account settings</a></p>`;
  return `<main id="content" class="adm-auth-main" data-admin-invite>
    <div style="max-width:520px;margin:0 auto">
      <p class="adm-eb">STAFF INVITE</p>
      <h1 class="adm-h1">Join the naukri24x7 team</h1>
      <p class="adm-lead">The owner invited you to help run naukri24x7. Invites expire 7 days after they are sent.</p>
      <form class="adm-card" style="padding:24px" data-admin-accept>
        <ul style="list-style:none;padding:0;margin:0 0 10px;display:flex;flex-direction:column;gap:12px;font-size:14px">
          <li style="display:flex;gap:10px;align-items:flex-start"><span class="adm-chip ok">Done</span><span>Signed in as ${esc(emailDisplay)}, the address the invite was sent to</span></li>
          ${twoStepBadge}
        </ul>
        ${setupBtn}
        <div data-invite-token-wrap hidden>
          <label class="adm-fl" for="iv-token">Invite token</label>
          <input id="iv-token" class="adm-fld adm-mono" name="token" maxlength="200" autocomplete="off">
          <p class="adm-hint">Paste the invite token from your invite email if it wasn't opened from the link.</p>
        </div>
        <label class="adm-fl" for="iv-code">Authenticator code</label>
        <input id="iv-code" class="adm-fld adm-mono" style="height:56px;font-size:24px;letter-spacing:.35em" name="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="••••••"${options.twoStepOn ? " required" : " disabled"}>
        <button type="submit" class="adm-btn pri" style="width:100%;height:50px;margin-top:16px;font-size:16px"${options.twoStepOn ? "" : " disabled"}>Accept invite</button>
        <button type="button" class="adm-linkbtn" style="width:100%;text-align:center;margin-top:6px" data-invite-decline>Decline</button>
        <p data-admin-accept-status class="adm-hint" role="status" style="margin-top:10px"></p>
      </form>
      <p class="adm-hint" style="margin-top:16px;font-size:13px">As staff you never see résumés, profiles, saved searches or applications. Everything you do in admin is recorded with your name.</p>
    </div>
  </main>`;
}

export function renderDenied(session?: AdminSession | null, requiredRole?: string): string {
  const roles = session && session.roles.length > 0 ? roleText(session.roles) : "";
  const firstId = session ? (visibleNav(session)[0]?.id ?? "") : "";
  const headingHtml = requiredRole ? `This needs ${esc(requiredRole)}` : "This page isn't available";
  const bodyHtml = requiredRole && roles
    ? `Your roles: ${esc(roles)}. Ask the owner if you need this; the attempt was recorded.`
    : "This page isn't available for this account.";
  const action = firstId
    ? `<p><a class="adm-btn" href="${sectionHref(firstId)}">Back to ${esc(ADMIN_SECTIONS.find((s) => s.id === firstId)?.label ?? "Admin")}</a></p>`
    : session?.owner
      ? `<p><a class="adm-btn" href="/admin">Back to Dashboard</a></p>`
      : "";
  return `<section class="adm-card" style="max-width:600px;margin:24px auto">
    <p class="adm-eb">ACCESS</p>
    <h1 class="adm-h1">${headingHtml}</h1>
    <p class="adm-lead">${bodyHtml}</p>
    ${action}
  </section>`;
}

export function renderSuiteUnavailable(): string {
  return `<main id="content" class="adm-auth-main" data-admin-suite data-admin-state="unavailable">
    <section class="adm-card">
      <div class="adm-alert warn" role="status"><span class="adm-chip warn">Delayed</span> The admin suite is temporarily unavailable. Nothing on your account was changed.</div>
      <h1 class="adm-h1" style="font-size:28px">Try again in a moment</h1>
      <div class="adm-actions"><a class="adm-btn pri" href="/admin">Try again</a></div>
    </section>
  </main>`;
}

function renderToast(): string {
  return `<div id="admin-toast" class="adm-toast" role="status" hidden><span data-toast-text></span><button type="button" class="adm-rowbtn" data-toast-undo hidden>Undo</button></div>
<p id="admin-status" class="adm-lbl" role="status" style="margin-bottom:14px"></p>`;
}

export function renderOpen(session: AdminSession, current: string, panel: string, now: number, summary: AdminSummary | null = null): string {
  const expiry = adminExpiry(session, now);
  const locked = expiry === null ? "" : ' data-admin-locked="1"';
  const nav = expiry === null ? `<nav class="adm-nav" aria-label="Admin sections">${navLinksHtml(session, current, summary)}</nav>` : "";
  const body = expiry === null
    ? `${staffBanner(session, current)}${renderToast()}<div id="admin-panel">${deadlines(session)}${panel}</div>${dialogs()}`
    : `<section class="adm-card" style="max-width:480px;margin:24px auto"><h1 class="adm-h2">Admin mode locked</h1><p class="adm-lbl" style="margin-top:8px;line-height:1.5">${esc(expiryCopy(expiry))}</p><form data-admin-unlock><label class="adm-fl" for="admin-relock-code">Authenticator code</label><input id="admin-relock-code" class="adm-fld adm-mono" style="letter-spacing:.3em" name="code" inputmode="numeric" autocomplete="one-time-code" maxlength="40" required placeholder="••••••"><button class="adm-btn pri" style="margin-top:14px" type="submit">Unlock</button><p data-admin-unlock-status class="adm-hint" role="alert" style="margin-top:8px"></p></form></section>`;
  if (expiry !== null) {
    return `<main id="content" class="adm-auth-main" data-admin-suite data-admin-state="open" data-idle="${esc(session.idleExpiresAt ?? "")}" data-expires="${esc(session.expiresAt ?? "")}"${locked}>${deadlines(session)}${body}</main>`;
  }
  return `<div class="adm-shell">${nav}<main id="content" class="adm-main" data-admin-suite data-admin-state="open" data-idle="${esc(session.idleExpiresAt ?? "")}" data-expires="${esc(session.expiresAt ?? "")}">${body}</main></div>`;
}

interface Slot { ok: boolean; status?: number; value: unknown }

function nextScheduledCrawlIst(schedule: readonly string[] | undefined, now: number): string | null {
  if (!schedule || schedule.length === 0) return null;
  const nowIst = formatIstTime(new Date(now).toISOString());
  if (!nowIst) return schedule[0] ?? null;
  return schedule.find((t) => t > nowIst) ?? schedule[0] ?? null;
}

function humanAuditAction(raw: unknown): string {
  const action = clip(raw, 80) ?? "";
  return ({
    "admin.session.open": "Opened admin mode",
    "admin.session.close": "Locked admin mode",
    "admin.step_up": "Confirmed code",
    "admin.sessions.revoke": "Ended admin session",
    "admin.backup_codes.regenerate": "Made new backup codes",
    "staff.invite": "Invited staff",
    "staff.invite.cancel": "Cancelled invite",
    "staff.invite.accept": "Joined staff",
    "staff.roles": "Changed staff roles",
    "staff.remove": "Removed staff",
    "approvals.approve": "Approved request",
    "approvals.reject": "Rejected request",
    "controls.write": "Changed scheduled work",
    "settings.write": "Changed feature setting",
    "announcements.draft": "Drafted announcement",
    "announcements.submit": "Submitted announcement",
    "announcements.end": "Ended announcement",
    "accounts.lookup": "Looked up account",
    "accounts.verification.resend": "Resent verification email",
    "accounts.sessions.revoke": "Signed out user devices",
    "accounts.suspend": "Suspended account",
    "accounts.restore": "Restored account",
    "invites.pilot.create": "Made pilot invite",
    "invites.pilot.revoke": "Revoked pilot invite",
    "privacy.record": "Recorded privacy request",
    "privacy.fulfil": "Fulfilled privacy request",
    "catalog.jobs.hide": "Hid a job",
    "catalog.job.hide": "Hid a job",
    "catalog.jobs.restore": "Restored a job",
    "catalog.apply_override.set": "Fixed an apply link",
    "catalog.apply_override.remove": "Removed apply-link override",
    "catalog.boards.quarantine": "Quarantined a board",
    "catalog.boards.release": "Released a board",
    "catalog.reports.resolve": "Resolved a job report",
    "catalog.sources.stage": "Staged a new board",
    "catalog.sources.submit": "Submitted staged board",
    "catalog.bulk.propose": "Proposed bulk change",
    "crawl.retry": "Retried a board",
    "crawl.cancel": "Cancelled crawl request",
    "crawl.stop": "Requested crawl stop",
    "audit.export": "Exported audit CSV",
    "profiles.list": "Browsed user profiles list",
    "profiles.view": "Viewed user profile",
  } as Record<string, string>)[action] ?? action;
}

function readCrawlStatus(slot: Slot | undefined) {
  const value = slot?.ok && isRecord(slot.value) ? slot.value : null;
  return typeof value?.running === "boolean" && typeof value.paused === "boolean" ? value : null;
}

function runningCountLabel(status: Record<string, unknown>): string | null {
  const done = numVal(status.currentBoardsDone);
  const total = numVal(status.boardsTotal);
  return done !== null && total !== null && total > 0 && done <= total
    ? `${COUNTS.format(done)} of ${COUNTS.format(total)} boards`
    : null;
}

function runningLabel(status: Record<string, unknown>): string {
  const count = runningCountLabel(status);
  return count !== null ? `Running · ${count}` : "Running";
}

function dashboardHtml(
  overviewSlot: Slot | undefined,
  summarySlot: Slot | undefined,
  runsSlot: Slot | undefined,
  auditSlot: Slot | undefined,
  statusSlot: Slot | undefined,
  now: number,
): string {
  const overview = overviewSlot?.ok ? parseOwnerOverview(overviewSlot.value) : null;
  const summary = parseSummary(summarySlot);
  if (overview === null && summary === null) {
    return degradedBlock("Dashboard figures", "dashboard", "Database reads could not be loaded.");
  }
  const headingDate = formatIstHeadingDate(now);
  const updatedTime = overview?.generatedAt ? formatIstTime(overview.generatedAt) : formatIstTime(new Date(now).toISOString());
  const runs = listRows(runsSlot) ?? [];
  const latestRun = runs.find((run) => instant(run.finishedAt));
  const audits = listRows(auditSlot)?.slice(0, 5) ?? [];
  const crawlStatus = readCrawlStatus(statusSlot);

  const approvalsWaiting = summary?.approvalsWaiting ?? 0;
  const openReports = summary?.openReports ?? 0;
  const openPrivacy = summary?.openPrivacyRequests ?? 0;
  const failedBoards = summary?.lastRunFailedBoards ?? runFailureCount(latestRun);
  const totalBoards = summary?.lastRunTotalBoards ?? (
    latestRun && (numVal(latestRun.boardsOk) !== null || numVal(latestRun.boardsFailed) !== null)
      ? (numVal(latestRun.boardsOk) ?? 0) + (numVal(latestRun.boardsFailed) ?? 0)
      : 0
  );

  const publishedJobs = overview?.catalog && overview.catalog.jobs !== null ? COUNTS.format(overview.catalog.jobs) : "—";
  const verifiedAccts = overview ? COUNTS.format(overview.accounts.verified) : "—";
  const new7 = overview ? overview.accounts.newVerified.days7 : null;
  const nextCrawl = nextScheduledCrawlIst(summary?.crawlScheduleIst, now);
  const paused = crawlStatus?.paused === true;
  const running = crawlStatus?.running === true;
  const runningCount = running && crawlStatus ? runningCountLabel(crawlStatus) : null;
  const thirdCardTitle = running || paused || !crawlStatus ? "Crawl status" : nextCrawl ? "Next scheduled crawl" : "Last crawl ended";
  const thirdCardValue = !crawlStatus ? "Status unavailable"
    : running ? "Running"
    : paused ? "Paused"
    : nextCrawl ?? (summary?.lastRunEndedAt ? formatIstTime(summary.lastRunEndedAt) : shortTime(latestRun?.finishedAt)) ?? "—";
  const thirdCardNote = !crawlStatus ? "Live crawl status could not be loaded"
    : paused ? "Scheduled crawls are paused"
    : running ? (nextCrawl ? `Next scheduled crawl at ${nextCrawl} IST` : "Scheduled crawls are on")
    : nextCrawl ? "IST"
    : (latestRun?.finishedAt ? `${shortDay(latestRun.finishedAt)} IST` : "No completed crawl yet");

  let lastCrawlCard = emptyCard("Last crawl", "Runs appear after the crawler finishes its first run.", "No crawl runs recorded yet");
  if (latestRun) {
    const pub = isRecord(latestRun.published) ? latestRun.published : {};
    const nw = numVal(pub.new) ?? 0;
    const upd = numVal(pub.updated) ?? 0;
    const cls = numVal(pub.closed) ?? 0;
    const failN = summary?.lastRunFailedBoards ?? runFailureCount(latestRun);
    const dur = durationLabel(latestRun.startedAt, latestRun.finishedAt);
    const okBoards = runOkCount(latestRun, totalBoards);
    const runSub = `${dur === "—" ? "Finished" : `Finished in ${dur}`}.${okBoards !== null ? ` ${okBoards} boards OK,` : ""} ${failN} failed.`;
    lastCrawlCard = `<section class="adm-card" style="flex:2 1 420px;min-width:0">
      <div style="display:flex;justify-content:space-between;align-items:baseline;gap:12px;flex-wrap:wrap">
        <h2 class="adm-h2">Last crawl · ${esc(when(latestRun.finishedAt))}</h2>
        <a href="/admin/sections/runs" data-admin-section="runs" style="font-size:14px">All runs →</a>
      </div>
      <p class="adm-lbl" style="margin-top:6px">${esc(runSub)}</p>
      <div class="adm-tiles-3" style="margin-top:18px">
        <div class="adm-subcard"><p class="adm-lbl">New jobs</p><p class="adm-num sm adm-card-ok-num">+${COUNTS.format(nw)}</p></div>
        <div class="adm-subcard"><p class="adm-lbl">Updated</p><p class="adm-num sm">${COUNTS.format(upd)}</p></div>
        <div class="adm-subcard"><p class="adm-lbl">Closed</p><p class="adm-num sm" style="color:var(--muted)">${COUNTS.format(cls)}</p></div>
      </div>
    </section>`;
  }

  const auditList = audits.length === 0
    ? `<div style="margin-top:18px;padding:20px;border:1px dashed var(--line);border-radius:12px;color:var(--muted);font-size:14px;line-height:1.5">No admin actions yet. Every change made here is recorded with who, when and why.</div>`
    : `<ul style="list-style:none;padding:0;margin:14px 0 0;display:flex;flex-direction:column;gap:10px">${audits.map((row) => `<li style="padding-top:10px;border-top:1px solid var(--line);font-size:13px;display:flex;justify-content:space-between;gap:10px;align-items:flex-start">
        <div><strong style="color:var(--text)">${esc(humanAuditAction(row.action))}</strong><span style="display:block;color:var(--muted)">${esc(when(row.at))} · Account ${esc(ident(row.actorAccountId) ?? "system")}</span></div>
        ${stateChip(row.outcome)}
      </li>`).join("")}</ul>`;

  return `<div style="display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:16px;margin-bottom:28px">
      <div>
        <p class="adm-eb">${esc(headingDate)} · UPDATED ${esc(updatedTime ?? "—")} IST</p>
        <h1 class="adm-h1">Dashboard</h1>
        <p class="adm-lead" style="margin-bottom:0">Anything that needs you is at the top. Figures refresh every 5 minutes.</p>
      </div>
      <div class="adm-actions" style="margin-top:0">
        <a class="adm-btn" href="/admin/sections/runs" data-admin-section="runs">Crawl progress</a>
        <a class="adm-btn pri" href="/admin/sections/jobs" data-admin-section="jobs">Open the catalog</a>
      </div>
    </div>
    <h2 class="adm-h2" style="margin-bottom:12px">Needs you</h2>
    <div class="adm-grid-4">
      <a class="adm-card" href="/admin/sections/approvals" data-admin-section="approvals" style="color:inherit;text-decoration:none">
        <p class="adm-lbl">Approvals waiting</p>
        <p class="adm-num">${approvalsWaiting}</p>
        <p class="adm-lbl">${approvalsWaiting > 0 ? "Review queue →" : "Nothing to approve"}</p>
      </a>
      <a class="adm-card" href="/admin/sections/reports" data-admin-section="reports" style="color:inherit;text-decoration:none">
        <p class="adm-lbl">Open job reports</p>
        <p class="adm-num">${openReports}</p>
        <p class="adm-lbl">${openReports > 0 ? "Review reports →" : "No reports from users"}</p>
      </a>
      <a class="adm-card" href="/admin/sections/privacy" data-admin-section="privacy" style="color:inherit;text-decoration:none">
        <p class="adm-lbl">Privacy requests</p>
        <p class="adm-num">${openPrivacy}</p>
        <p class="adm-lbl">${openPrivacy > 0 ? "Open privacy queue →" : "None received"}</p>
      </a>
      <a class="adm-card${failedBoards > 0 ? " warn-card" : ""}" href="/admin/sections/failures" data-admin-section="failures" style="color:inherit;text-decoration:none">
        <p class="adm-lbl">Board failures, last crawl</p>
        <p class="adm-num${failedBoards > 0 ? " adm-card-warn-num" : ""}">${failedBoards}</p>
        <p class="adm-lbl"${failedBoards > 0 ? ' style="color:var(--warn)"' : ""}>${failedBoards > 0 ? `${failedBoards}${totalBoards > 0 ? ` of ${totalBoards}` : ""} boards · Review →` : "All crawled boards OK"}</p>
      </a>
    </div>
    <h2 class="adm-h2" style="margin-bottom:12px">Site</h2>
    <div class="adm-grid-3">
      <div class="adm-card"><p class="adm-lbl">Published jobs</p><p class="adm-num">${esc(publishedJobs)}</p><p class="adm-lbl">Open on the site now</p></div>
      <div class="adm-card"><p class="adm-lbl">Verified accounts</p><p class="adm-num">${esc(verifiedAccts)}</p><p class="adm-lbl">${new7 !== null ? `<span class="adm-card-ok-num">+${new7}</span> in the last 7 days · owner not counted` : "Owner not counted"}</p></div>
      <div class="adm-card adm-crawl-card"><p class="adm-lbl">${esc(thirdCardTitle)}</p><p class="adm-num${!crawlStatus ? " sm" : ""}${runningCount !== null ? " has-count" : ""} adm-crawl-state">${esc(thirdCardValue)}</p>${runningCount !== null ? `<p class="adm-lbl adm-crawl-count">${esc(runningCount)}</p>` : ""}<p class="adm-lbl">${esc(thirdCardNote)}</p></div>
    </div>
    <div style="display:flex;flex-wrap:wrap;gap:16px">
      ${lastCrawlCard}
      <section class="adm-card" style="flex:1 1 300px;min-width:0">
        <div style="display:flex;justify-content:space-between;align-items:baseline;gap:12px"><h2 class="adm-h2">Recent admin actions</h2><a href="/admin/sections/audit" data-admin-section="audit" style="font-size:14px">Audit trail →</a></div>
        ${auditList}
      </section>
    </div>`;
}

function renderStaffSection(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const count = rows ? rows.length : 0;
  const tableRows = (rows ?? []).map((item) => {
    const accountId = ident(item.accountId) ?? "";
    const email = maskedEmail(item.email);
    const rolesArr = Array.isArray(item.roles) ? item.roles.filter((r): r is string => typeof r === "string" && (ROLES as readonly string[]).includes(r)) : [];
    const chips = rolesArr.map((r) => `<span class="adm-chip">${esc(ROLE_DESCRIPTIONS[r]?.label ?? r)}</span>`).join(" ");
    return `<tr>
      <td><strong style="font-weight:500">${esc(email)}</strong><span class="adm-hint" style="display:block">Account ${esc(accountId)}</span></td>
      <td>${chips || '<span class="adm-chip">None</span>'}</td>
      <td style="color:var(--muted)">${esc(shortDay(item.grantedAt))}</td>
      <td class="adm-table-actions">
        <button type="button" class="adm-rowbtn" data-staff-edit-roles data-account-id="${esc(accountId)}" data-email="${esc(email)}" data-roles="${esc(rolesArr.join(","))}">Change roles</button>
        <button type="button" class="adm-rowbtn" data-staff-remove data-account-id="${esc(accountId)}" data-email="${esc(email)}">Remove</button>
      </td>
    </tr>`;
  }).join("");

  const roleCheckboxes = (prefix: string) => `<fieldset style="border:0;padding:0;margin:14px 0 0"><legend class="adm-fl" style="margin:0 0 8px">Roles</legend>${ROLES.map((r) => {
    const d = ROLE_DESCRIPTIONS[r]!;
    return `<label class="adm-check" style="border-top:1px solid var(--line);padding:10px 0"><input type="checkbox" name="roles" value="${esc(r)}"><span><strong style="display:block">${esc(d.label)}</strong><span style="color:var(--muted);font-size:13px">${esc(d.desc)}</span></span></label>`;
  }).join("")}</fieldset>`;

  const editPanel = changeForm({
    id: "staff-roles-form",
    action: "/api/admin/staff/{accountId}/roles",
    method: "PUT",
    confirm: "Save role changes for this staff member?",
    submit: "Save roles",
    stepUp: true,
    hidden: true,
    cancelAttr: "data-close-form=\"staff-roles-form\"",
    heading: "Change staff roles",
    fields: `<p class="adm-lbl" data-staff-edit-target></p><input type="hidden" name="accountId" data-path="1" value="">${roleCheckboxes("edit")}`,
  });

  const removePanel = changeForm({
    id: "staff-remove-form",
    action: "/api/admin/staff/{accountId}",
    method: "DELETE",
    confirm: "Remove this staff member? Their admin sessions end immediately.",
    submit: "Remove staff member",
    submitClass: "danger",
    stepUp: true,
    hidden: true,
    cancelAttr: "data-close-form=\"staff-remove-form\"",
    heading: "Remove staff member",
    effect: "Their admin grants are removed and any open admin sessions lock immediately. Their normal account stays.",
    fields: `<p class="adm-lbl" data-staff-remove-target></p><input type="hidden" name="accountId" data-path="1" value="">`,
  });

  const inviteForm = changeForm({
    id: "staff-invite-form",
    action: "/api/admin/staff/invites",
    confirm: "Send this staff invite?",
    submit: "Send invite",
    stepUp: true,
    heading: "Invite someone",
    effect: "They need a verified naukri24x7 account. The invite email links to the page where they accept it.",
    fields: `<label class="adm-fl" for="inv-email">Their account email</label>
      <input id="inv-email" class="adm-fld" type="email" name="email" required maxlength="320" autocomplete="off" placeholder="name@example.com">
      ${roleCheckboxes("inv")}
      <div id="staff-invite-created" class="adm-subcard" style="margin-top:14px" hidden>
        <p class="adm-lbl">Invite created · copy it now, it is shown once</p>
        <p class="adm-mono" style="margin:8px 0;font-size:13px;word-break:break-all" data-created-link></p>
        <button type="button" class="adm-rowbtn" data-copy-text="staff">Copy invite link</button>
      </div>`,
  });

  return `<p class="adm-eb">OWNER</p>
    <h1 class="adm-h1">Staff and roles</h1>
    <p class="adm-lead">Staff use their own naukri24x7 account with two-step on. You choose what each person can do. They never see résumés, profiles or saved searches.</p>
    <div class="adm-split">
      <section class="adm-split-main">
        <h2 class="adm-h2" style="margin-bottom:12px">Staff · ${count}</h2>
        ${rows === null ? degradedBlock("Staff list", "staff") : `<div class="adm-table-wrap"><table class="adm-table">
          <thead><tr><th scope="col">PERSON</th><th scope="col">ROLES</th><th scope="col">SINCE</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
          <tbody>${tableRows || '<tr><td colspan="4" style="color:var(--muted)">No staff members added yet.</td></tr>'}</tbody>
        </table></div>`}
        <div style="margin-top:18px;display:grid;gap:14px">${editPanel}${removePanel}</div>
      </section>
      <aside class="adm-split-side" aria-label="Invite staff">${inviteForm}</aside>
    </div>`;
}

function renderAuditSection(slot: Slot | undefined, query: URLSearchParams): string {
  const rows = listRows(slot);
  const exportQuery = ["actor", "action", "target", "from", "to"].flatMap((k) => {
    const v = query.get(k);
    return v ? [`${encodeURIComponent(k)}=${encodeURIComponent(v)}`] : [];
  }).join("&");
  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.actorAccountId);
    const rolesArr = Array.isArray(item.actorRoles) ? item.actorRoles.filter((r): r is string => typeof r === "string") : [];
    const who = id ? (rolesArr.includes("owner") ? `Account ${id} (owner)` : `Account ${id}`) : "System";
    const target = shortAuditTargetId(item.targetId);
    const targetCell = target
      ? (target.shown === target.full ? ` #${esc(target.shown)}` : ` <span title="${esc(target.full)}">#${esc(target.shown)}</span>`)
      : "";
    return `<tr>
      <td class="adm-mono" style="white-space:nowrap">${esc(when(item.at))}</td>
      <td>${esc(who)}</td>
      <td>${esc(humanAuditAction(item.action))}</td>
      <td style="color:var(--muted)">${cell(item.targetType)}${targetCell}</td>
      <td>${stateChip(item.outcome)}</td>
      <td style="color:var(--muted);max-width:280px">${esc(noteText(item.reason) || "—")}</td>
    </tr>`;
  }).join("");

  return `<p class="adm-eb">OWNER</p>
    <div style="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:flex-end;gap:16px">
      <div><h1 class="adm-h1">Audit trail</h1><p class="adm-lead" style="margin-bottom:0">Every admin action, allowed or refused, with who, when and why. Nothing here can be edited or deleted.</p></div>
      <button type="button" class="adm-btn" data-admin-export data-admin-query="${esc(exportQuery)}">Export CSV</button>
    </div>
    <form class="adm-filters" style="margin-top:24px" data-admin-filter data-admin-section="audit">
      <div class="adm-filter-item" style="flex:1 1 140px"><label class="adm-fl-sm" for="f-actor">Person (account id)</label><input id="f-actor" class="adm-fld" name="actor" maxlength="40" placeholder="Anyone" value="${esc(query.get("actor") ?? "")}"></div>
      <div class="adm-filter-item" style="flex:1 1 160px"><label class="adm-fl-sm" for="f-action">Action</label><input id="f-action" class="adm-fld" name="action" maxlength="80" placeholder="Any action" value="${esc(query.get("action") ?? "")}"></div>
      <div class="adm-filter-item" style="flex:1 1 140px"><label class="adm-fl-sm" for="f-from">From (IST)</label><input id="f-from" class="adm-fld" name="from" type="date" value="${esc(query.get("from")?.slice(0, 10) ?? "")}"></div>
      <div class="adm-filter-item" style="flex:1 1 140px"><label class="adm-fl-sm" for="f-to">To (IST)</label><input id="f-to" class="adm-fld" name="to" type="date" value="${esc(query.get("to")?.slice(0, 10) ?? "")}"></div>
      <button type="submit" class="adm-btn pri">Show</button>
    </form>
    ${rows === null ? degradedBlock("Audit trail", "audit") : `<div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">WHEN (IST)</th><th scope="col">WHO</th><th scope="col">ACTION</th><th scope="col">TARGET</th><th scope="col">RESULT</th><th scope="col">REASON</th></tr></thead>
      <tbody>${tableRows || '<tr><td colspan="6" style="color:var(--muted)">No matching audit events.</td></tr>'}</tbody>
    </table></div>${pager("audit", slot?.value, query, "Older")}`}`;
}

function approvalKindLabel(raw: unknown): { label: string; cls: string } {
  switch (clip(raw, 40)) {
    case "catalog_bulk_change": return { label: "Bulk change", cls: "adm-chip warn" };
    case "board_enrollment": return { label: "New board", cls: "adm-chip info" };
    case "privacy_request": return { label: "Privacy", cls: "adm-chip" };
    case "announcement": return { label: "Announcement", cls: "adm-chip info" };
    default: return { label: "Request", cls: "adm-chip" };
  }
}

function renderApprovalsSection(list: Slot | undefined, detail: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const rows = listRows(list);
  const currentStatus = query.get("status") ?? "pending";
  const pickedId = ident(query.get("id")) ?? (rows && rows[0] ? ident(rows[0].id) : null);
  const detailItem = pickedId && detail?.ok && isRecord(detail.value) && ident(detail.value.id) === pickedId
    ? detail.value
    : (rows ?? []).find((r) => ident(r.id) === pickedId) ?? null;

  const tabs = ([["pending", "Waiting"], ["approved", "Approved"], ["rejected", "Rejected"], ["expired", "Expired"], ["", "All"]] as const).map(([val, label]) => {
    const selected = currentStatus === val;
    const qs = val === "" ? "" : `status=${encodeURIComponent(val)}`;
    return `<a role="tab" aria-selected="${selected ? "true" : "false"}" class="adm-tab" href="${sectionHref("approvals", qs)}" data-admin-section="approvals" data-admin-query="${esc(qs)}">${esc(label)}${selected && val === "pending" && rows ? ` · ${rows.length}` : ""}</a>`;
  }).join("");

  const proposerText = (item: Record<string, unknown>): string => {
    const masked = approvalText(item.proposedByEmail, 160);
    if (masked) return masked;
    const pid = ident(item.proposedBy);
    return pid ? `Account ${pid}` : "—";
  };

  const cards = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const k = approvalKindLabel(item.type);
    const title = approvalText(item.summary, 180) ?? `${k.label} · #${id.slice(0, 8)}`;
    const qs = `${currentStatus ? `status=${encodeURIComponent(currentStatus)}&` : ""}id=${encodeURIComponent(id)}`;
    const sel = pickedId === id;
    return `<a class="adm-list-item" href="${sectionHref("approvals", qs)}" data-admin-section="approvals" data-admin-query="${esc(qs)}"${sel ? ' data-selected="1" aria-current="true"' : ""}>
      <span class="${k.cls}">${esc(k.label)}</span>
      <span style="display:block;font-weight:600;font-size:15px;margin:10px 0 4px">${esc(title)}</span>
      <span style="display:block;font-size:13px;color:var(--muted)">From ${esc(proposerText(item))} · ${esc(shortDay(item.proposedAt))} · expires ${esc(shortDay(item.expiresAt))}</span>
    </a>`;
  }).join("");

  let detailHtml = emptyCard("No approval selected", "Pick an item on the left to inspect its verification details and decide.", "Nothing queued here");
  if (detailItem) {
    const id = ident(detailItem.id) ?? "";
    const k = approvalKindLabel(detailItem.type);
    const fullSha = clip(detailItem.payloadSha256, 128) ?? "—";
    const summaryTitle = approvalText(detailItem.summary, 200) ?? `${k.label} · #${id.slice(0, 8)}`;
    const reasonText = approvalText(detailItem.reason, 500);
    const changes: Array<{ what: string; effect: string }> = [];
    if (Array.isArray(detailItem.changes)) {
      for (const entry of detailItem.changes) {
        if (!isRecord(entry)) continue;
        const what = approvalText(entry.what, 240);
        const effect = approvalText(entry.effect, 240);
        if (what && effect) changes.push({ what, effect });
      }
    }
    const changesHtml = changes.length > 0
      ? changes.map((row, idx) => `<div style="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:baseline;gap:6px 12px;padding:11px 14px;${idx > 0 ? "border-top:1px solid var(--line);" : ""}font-size:14px"><span style="min-width:0;overflow-wrap:anywhere">${esc(row.what)}</span><span class="adm-mono" style="font-size:12px;color:var(--muted);max-width:100%;overflow-wrap:anywhere">${esc(row.effect)}</span></div>`).join("")
      : `<div style="display:flex;justify-content:space-between;gap:12px;padding:11px 14px;border-bottom:1px solid var(--line);font-size:14px"><span>Request kind</span><span>${esc(k.label)}</span></div>
        <div style="display:flex;justify-content:space-between;gap:12px;padding:11px 14px;border-bottom:1px solid var(--line);font-size:14px"><span>Status</span>${stateChip(detailItem.status)}</div>
        <div style="display:flex;justify-content:space-between;gap:12px;padding:11px 14px;font-size:14px"><span>Proposed by</span><span>${esc(proposerText(detailItem))}</span></div>`;
    const reasonBlock = reasonText
      ? `<h3 class="adm-h3" style="margin:18px 0 8px">Requester's reason</h3><p class="adm-subcard" style="margin:0;padding:12px 14px;font-size:14px;line-height:1.5">${esc(reasonText)}</p>`
      : "";
    const pending = detailItem.status === "pending" && allowed(session, "approvals.decide");
    const decideBlock = pending
      ? `${changeForm({
        id: "approval-decide-form",
        action: `/api/admin/approvals/${id}/approve`,
        confirm: "Approve and execute this request?",
        submit: "Approve and run",
        stepUp: true,
        fields: "",
        extraButtons: `<button type="button" class="adm-btn" data-alt-action="/api/admin/approvals/${esc(id)}/reject" data-alt-confirm="Reject this approval request?">Reject</button>`,
      })}`
      : `<p class="adm-lbl" style="margin-top:16px">Decision recorded${detailItem.decidedBy ? ` by Account ${esc(ident(detailItem.decidedBy) ?? "—")}` : ""}.</p>`;
    detailHtml = `<section class="adm-card" style="padding:24px">
      <div style="display:flex;flex-wrap:wrap;align-items:center;gap:8px"><span class="${k.cls}">${esc(k.label)}</span>${stateChip(detailItem.status)}</div>
      <h2 class="adm-h1" style="font-size:26px;margin:12px 0 6px">${esc(summaryTitle)}</h2>
      <p class="adm-lbl">From ${esc(proposerText(detailItem))} · Proposed ${esc(when(detailItem.proposedAt))} · Expires ${esc(when(detailItem.expiresAt))}</p>
      <h3 class="adm-h3" style="margin:20px 0 10px">What will change</h3>
      <div style="border:1px solid var(--line);border-radius:12px;overflow:hidden">${changesHtml}</div>
      ${reasonBlock}
      <p class="adm-hint" style="margin-top:10px">Exact request · SHA-256 <span class="adm-mono" title="${esc(fullSha)}">${esc(shortSha(fullSha))}</span></p>
      <div style="margin-top:18px">${decideBlock}</div>
    </section>`;
  }

  return `<p class="adm-eb">OWNER</p>
    <h1 class="adm-h1">Approvals</h1>
    <p class="adm-lead">Changes that need your OK. Approving runs what matches the SHA-256 checksum, nothing else. Requests expire after 7 days.</p>
    <div class="adm-tabs" role="tablist" aria-label="Approval status">${tabs}</div>
    ${rows === null ? degradedBlock("Approvals", "approvals") : `<div class="adm-split">
      <div class="adm-split-form adm-list">${cards || emptyCard("Nothing in this queue", "Requests waiting for review show up here.", "No approvals")}</div>
      <div class="adm-split-main">${detailHtml}</div>
    </div>${pager("approvals", list?.value, query)}`}`;
}

function renderControlsSection(slot: Slot | undefined, auditSlot: Slot | undefined, summary: AdminSummary | null): string {
  const rows = listRows(slot);
  const map = new Map<string, boolean>();
  for (const r of rows ?? []) {
    if (typeof r.key === "string" && typeof r.paused === "boolean") map.set(r.key, r.paused);
  }
  const crawlPaused = map.get("crawl_scheduled");
  const digestPaused = map.get("digest_scheduled");
  const schedule = summary?.crawlScheduleIst && summary.crawlScheduleIst.length > 0
    ? `Runs at ${summary.crawlScheduleIst.join(", ")} IST. `
    : "Runs on the server schedule. ";
  const historyRows = listRows(auditSlot)?.slice(0, 8) ?? [];

  const editPanel = changeForm({
    id: "control-toggle-form",
    action: "/api/admin/controls/{key}",
    method: "PUT",
    confirm: "Apply this schedule change?",
    undoLabel: "Undo",
    stepUp: true,
    warnCard: true,
    hidden: true,
    cancelAttr: "data-close-form=\"control-toggle-form\"",
    heading: "Change scheduled work",
    fields: `<p class="adm-lbl" data-control-effect></p><input type="hidden" name="key" data-path="1" value=""><input type="hidden" name="paused" data-json="boolean" value="true">`,
    submit: "Save change",
  });

  return `<p class="adm-eb">OWNER</p>
    <h1 class="adm-h1">Pause and resume</h1>
    <p class="adm-lead">Stop scheduled work without touching the servers. Pausing never cuts off a run that has already started; it finishes first.</p>
    ${rows === null ? degradedBlock("Pause and resume", "controls") : `<div class="adm-grid-2">
      <section class="adm-card" style="padding:22px">
        <div style="display:flex;justify-content:space-between;align-items:flex-start;gap:12px"><h2 class="adm-h2">Scheduled crawls</h2><span class="adm-chip ${crawlPaused ? "warn" : "ok"}">${crawlPaused ? "Paused" : "Running"}</span></div>
        <p class="adm-lbl" style="margin-top:8px;line-height:1.5">${esc(schedule)}While paused, scheduled runs and board retries wait.</p>
        <button type="button" class="adm-btn" style="margin-top:16px" data-control-pick="crawl_scheduled" data-next-paused="${crawlPaused ? "false" : "true"}">${crawlPaused ? "Resume scheduled crawls" : "Pause scheduled crawls"}</button>
      </section>
      <section class="adm-card" style="padding:22px">
        <div style="display:flex;justify-content:space-between;align-items:flex-start;gap:12px"><h2 class="adm-h2">Email digests</h2><span class="adm-chip ${digestPaused ? "warn" : "ok"}">${digestPaused ? "Paused" : "Sending"}</span></div>
        <p class="adm-lbl" style="margin-top:8px;line-height:1.5">Job alert emails go out in batches. While paused, no batch starts; nothing already sent changes.</p>
        <button type="button" class="adm-btn" style="margin-top:16px" data-control-pick="digest_scheduled" data-next-paused="${digestPaused ? "false" : "true"}">${digestPaused ? "Resume email digests" : "Pause email digests"}</button>
      </section>
    </div>
    <div style="max-width:640px">${editPanel}</div>
    <h2 class="adm-h2" style="margin:28px 0 12px">History</h2>
    ${historyRows.length === 0 ? `<div class="adm-card" style="border-style:dashed;color:var(--muted);font-size:14px">Nothing has been paused yet.</div>` : `<div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">WHEN (IST)</th><th scope="col">CONTROL</th><th scope="col">RESULT</th><th scope="col">REASON</th></tr></thead>
      <tbody>${historyRows.map((h) => `<tr><td class="adm-mono">${esc(when(h.at))}</td><td>${h.targetId === "crawl_scheduled" ? "Scheduled crawls" : "Email digests"}</td><td>${stateChip(h.outcome)}</td><td style="color:var(--muted)">${esc(noteText(h.reason) || "—")}</td></tr>`).join("")}</tbody>
    </table></div>`}`}`;
}

function renderSettingsSection(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const values = new Map<string, boolean>();
  for (const r of rows ?? []) {
    if (typeof r.key === "string" && typeof r.value === "boolean") values.set(r.key, r.value);
  }
  const listHtml = SETTING_KEYS.map((key) => {
    const meta = SETTING_META[key]!;
    const on = values.get(key) === true;
    const actionLabel = on ? "Turn off" : "Turn on";
    return `<div style="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:center;gap:16px;padding:18px 22px;border-bottom:1px solid var(--line)">
      <div style="flex:1 1 360px;min-width:0"><p style="margin:0;font-weight:600">${esc(meta.label)}</p><p class="adm-lbl" style="margin-top:4px;line-height:1.5">${esc(meta.desc)}</p></div>
      <div style="display:flex;align-items:center;gap:12px"><span class="adm-chip ${on ? "ok" : ""}">${on ? "On" : "Off"}</span><button type="button" class="adm-btn" data-setting-pick="${esc(meta.uiKey)}" data-setting-next="${on ? "false" : "true"}" data-setting-label="${esc(`${actionLabel}: ${meta.label}`)}" data-setting-effect="${esc(on ? meta.whenOff : meta.whenOn)}">${esc(actionLabel)}</button></div>
    </div>`;
  }).join("");

  const editPanel = changeForm({
    id: "setting-toggle-form",
    action: "/api/admin/settings/{key}",
    method: "PUT",
    confirm: "Save this feature setting?",
    stepUp: true,
    hidden: true,
    cancelAttr: "data-close-form=\"setting-toggle-form\"",
    heading: "Change setting",
    fields: `<p class="adm-lbl" data-setting-effect-text></p><input type="hidden" name="key" data-path="1" value=""><input type="hidden" name="value" data-json="boolean" value="true">`,
    submit: "Save",
  });

  return `<p class="adm-eb">OWNER</p>
    <h1 class="adm-h1">Feature settings</h1>
    <p class="adm-lead">A short, fixed list of switches. Each change needs a reason and a code, and shows in the audit trail. No passwords or keys are ever stored here.</p>
    ${rows === null ? degradedBlock("Feature settings", "settings") : `<div class="adm-card" style="padding:0;max-width:860px">${listHtml}</div><div style="margin-top:20px;max-width:640px">${editPanel}</div>`}`;
}

function renderAnnouncementsSection(slot: Slot | undefined, session: AdminSession): string {
  const rows = listRows(slot);
  const canDraft = allowed(session, "announcements.draft") || allowed(session, "announcements.approve");
  const canEnd = allowed(session, "announcements.approve");
  const listHtml = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const status = clip(item.status, 30) ?? "";
    const windowText = item.startsAt || item.endsAt ? `${shortDay(item.startsAt)} – ${shortDay(item.endsAt)}` : "Unscheduled";
    const actionBtn = status === "draft" && canDraft
      ? `<button type="button" class="adm-rowbtn" data-ann-submit-pick="${esc(id)}">Submit</button>`
      : status === "published" && canEnd
        ? `<button type="button" class="adm-rowbtn" data-ann-end-pick="${esc(id)}">End now</button>`
        : "";
    return `<div style="display:flex;justify-content:space-between;align-items:center;gap:12px;padding:14px 18px;border-bottom:1px solid var(--line)">
      <div style="min-width:0"><p style="margin:0;font-weight:500">${esc(clip(item.text, 280) ?? "—")}</p><p class="adm-lbl" style="margin-top:4px">${esc(windowText)}${sitePath(item.link) ? ` · ${esc(sitePath(item.link)!)}` : ""}</p></div>
      <div style="display:flex;gap:8px;align-items:center;flex:none">${stateChip(status)}${actionBtn}</div>
    </div>`;
  }).join("");

  const draftForm = canDraft ? changeForm({
    id: "announcement-form",
    action: "/api/admin/announcements",
    submit: "Submit for approval",
    heading: "New announcement",
    extraButtons: `<button type="button" class="adm-btn" data-ann-save-draft>Save draft</button>`,
    fields: `<label class="adm-fl" for="an-text">Message</label>
      <textarea id="an-text" class="adm-fld" name="text" required maxlength="280" rows="3" data-char-count="an-text-count" data-ann-preview-input placeholder="Short notice for visitors (up to 280 characters)"></textarea>
      <p id="an-text-count" class="adm-char-count">0 / 280</p>
      <label class="adm-fl" for="an-link">Link (optional, a page on naukri24x7)</label>
      <input id="an-link" class="adm-fld" name="link" maxlength="200" data-optional="1" placeholder="/privacy">
      <div class="adm-grid-2" style="margin-bottom:0;gap:10px">
        <div><label class="adm-fl" for="an-from">Show from</label><input id="an-from" class="adm-fld" name="startsAt" type="datetime-local" data-optional="1" data-iso-local="1"></div>
        <div><label class="adm-fl" for="an-to">Until</label><input id="an-to" class="adm-fld" name="endsAt" type="datetime-local" data-optional="1" data-iso-local="1"></div>
      </div>`,
  }) : "";

  const endPanel = canEnd ? changeForm({
    id: "announcement-end-form",
    action: "/api/admin/announcements/{id}/end",
    confirm: "End this live announcement right now?",
    submit: "End announcement",
    stepUp: true,
    hidden: true,
    cancelAttr: "data-close-form=\"announcement-end-form\"",
    heading: "End announcement",
    fields: `<input type="hidden" name="id" data-path="1" value="">`,
  }) : "";

  const submitPanel = canDraft ? changeForm({
    id: "announcement-submit-form",
    action: "/api/admin/announcements/{id}/submit",
    confirm: "Submit this draft for owner approval?",
    submit: "Submit for approval",
    hidden: true,
    cancelAttr: "data-close-form=\"announcement-submit-form\"",
    heading: "Submit draft for approval",
    fields: `<input type="hidden" name="id" data-path="1" value="">`,
  }) : "";

  return `<p class="adm-eb">${session.owner ? "OWNER" : "SUPPORT"}</p>
    <h1 class="adm-h1">Announcements</h1>
    <p class="adm-lead">One short banner across the site, for planned work or news. Support can draft; the owner approves before it goes live.</p>
    <div class="adm-split">
      <section class="adm-split-form">${draftForm}</section>
      <section class="adm-split-main">
        <h2 class="adm-h2" style="margin-bottom:12px">Preview on the site</h2>
        <div style="border:1px solid var(--line);border-radius:16px;overflow:hidden">
          <div class="adm-banner-preview" data-ann-preview-banner>Your announcement text appears here when live on the site.</div>
          <div style="padding:16px 18px;background:var(--bg)"><span class="adm-wordmark" style="font-size:18px">naukri<span>24x7</span></span><div class="adm-skeleton-row" style="width:60%;margin-top:14px"></div><div class="adm-skeleton-row" style="width:40%"></div></div>
        </div>
        <h2 class="adm-h2" style="margin:28px 0 12px">All announcements</h2>
        ${rows === null ? degradedBlock("Announcements", "announcements") : `<div class="adm-card" style="padding:0">${listHtml || '<div style="padding:18px;color:var(--muted)">No announcements yet.</div>'}</div>`}
        <div style="margin-top:18px;display:grid;gap:14px">${endPanel}${submitPanel}</div>
      </section>
    </div>`;
}

function renderSessionsSection(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const others = (rows ?? []).filter((r) => r.current !== true).map((r) => ident(r.id)).filter((id): id is string => id !== null);
  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const cur = item.current === true;
    const idleMs = Date.parse(String(item.idleExpiresAt ?? ""));
    const absMs = Date.parse(String(item.expiresAt ?? ""));
    const idleFirst = Number.isFinite(idleMs) && (!Number.isFinite(absMs) || idleMs < absMs);
    const locksAt = idleFirst ? `${shortTime(item.idleExpiresAt)} <span class="adm-chip warn">idle</span>` : esc(shortTime(item.expiresAt));
    return `<tr${cur ? ' data-selected="1"' : ""}>
      <td><strong style="font-weight:500">${cur ? "You" : `Account ${esc(ident(item.accountId) ?? "—")}`}</strong> ${cur ? '<span class="adm-chip info">This device</span>' : ""}</td>
      <td>${esc(clip(item.device, 80) ?? "Unknown")}</td>
      <td class="adm-mono">${esc(shortTime(item.createdAt))}</td>
      <td class="adm-mono">${esc(shortTime(item.lastSeenAt))}</td>
      <td class="adm-mono">${locksAt}</td>
      <td class="adm-table-actions">${cur ? '<button type="button" class="adm-rowbtn" data-admin-lock-now>Lock now</button>' : `<button type="button" class="adm-rowbtn" data-session-revoke-pick="${esc(id)}">End session</button>`}</td>
    </tr>`;
  }).join("");

  const revokeOne = changeForm({
    id: "session-revoke-one",
    action: "/api/admin/sessions/{id}",
    method: "DELETE",
    confirm: "End this admin session?",
    submit: "End session",
    hidden: true,
    cancelAttr: "data-close-form=\"session-revoke-one\"",
    heading: "End admin session",
    fields: `<input type="hidden" name="id" data-path="1" value="">`,
  });

  const revokeOthers = others.length > 0 ? `<form id="sessions-end-others" class="adm-card" style="margin-top:24px;max-width:640px;padding:22px" data-end-other-sessions="${esc(others.join(","))}">
      <h2 class="adm-h2">End every other admin session</h2>
      <p class="adm-lbl" style="margin-top:8px;line-height:1.5">Use this if a device was lost or someone left the team. Yours stays open.</p>
      <div data-form-alert class="adm-alert err" role="alert" hidden></div>
      ${reasonControl("sessions-others")}
      <div class="adm-actions"><button type="submit" class="adm-btn pri">End other sessions (${others.length})</button></div>
    </form>` : "";

  return `<p class="adm-eb">OWNER</p>
    <h1 class="adm-h1">Admin sessions</h1>
    <p class="adm-lead">Who has admin mode open right now. Ending a session locks admin mode for that person at once; their normal sign-in stays.</p>
    ${rows === null ? degradedBlock("Admin sessions", "sessions") : `<div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">PERSON</th><th scope="col">DEVICE</th><th scope="col">OPENED</th><th scope="col">LAST ACTIVE</th><th scope="col">LOCKS AT</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
      <tbody>${tableRows || '<tr><td colspan="6" style="color:var(--muted)">No open admin sessions found.</td></tr>'}</tbody>
    </table></div>
    <p class="adm-hint" style="margin-top:12px">Admin mode closes after 15 idle minutes and always after 8 hours. Signing out of the account closes it too.</p>
    <div style="margin-top:16px;max-width:640px">${revokeOne}</div>
    ${revokeOthers}`}`;
}

function renderBackupSection(): string {
  return `<p class="adm-eb">OWNER</p>
    <h1 class="adm-h1">Backup codes</h1>
    <p class="adm-lead">Use one if your authenticator is not at hand. Each works once. If you lose both your authenticator and these codes, recovery happens on the API server, not on the site.</p>
    <div class="adm-split">
      <section class="adm-split-form">
        ${changeForm({
          id: "backup-codes-form",
          action: "/api/admin/backup-codes",
          confirm: "Replace your current backup codes? Old unused codes stop working immediately.",
          submit: "Make 10 new codes",
          reason: false,
          stepUp: true,
          heading: "Make new codes",
          effect: "Your old codes stop working the moment new ones are made.",
          fields: "",
        })}
      </section>
      <section id="admin-codes" class="adm-split-main adm-card" style="border-color:var(--accent);padding:22px" aria-label="New backup codes" hidden>
        <p class="adm-eb" style="color:var(--accent)">SHOWN ONCE</p>
        <h2 class="adm-h1" style="font-size:26px">Save these 10 codes now</h2>
        <p class="adm-lbl" style="margin-top:8px;line-height:1.5">Put them in your password manager. We only keep a scrambled copy, so we can never show them again.</p>
        <div id="admin-codes-list" class="adm-codes-grid"></div>
        <div class="adm-actions">
          <button type="button" class="adm-btn" data-backup-copy>Copy all</button>
          <button type="button" class="adm-btn" data-backup-download>Download as text</button>
        </div>
        <label class="adm-check" style="margin-top:14px"><input type="checkbox" id="backup-saved-check"> <span>I saved these codes somewhere safe</span></label>
        <button type="button" class="adm-btn pri" style="margin-top:10px" id="backup-done-btn" disabled>Done</button>
      </section>
    </div>`;
}

function renderLookupSection(accountSlot: Slot | undefined, eventsSlot: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const searched = query.get("email") || query.get("id") || "";
  const searchForm = `<form class="adm-filters" style="max-width:720px;margin-bottom:24px" data-admin-lookup data-admin-section="lookup">
    <div class="adm-filter-item adm-filter-grow"><label class="adm-fl-sm" for="lk-term">Exact email or account id</label><input id="lk-term" class="adm-fld" name="term" maxlength="320" placeholder="Exact email or account id" value="${esc(searched)}" autocomplete="off"></div>
    <button type="submit" class="adm-btn pri">Look up</button>
  </form>`;

  let content = emptyCard("Enter an exact email or account id", "There is no list and no partial search, on purpose. You never see résumés, profiles, saved searches or applications.", "Nothing loaded yet");
  if (searched) {
    if (!accountSlot?.ok || !isRecord(accountSlot.value)) {
      content = degradedBlock("Account lookup", "lookup", "No matching non-staff account was found, or the lookup could not be loaded.");
    } else {
      const item = accountSlot.value;
      const acctId = ident(item.accountId) ?? "";
      const email = maskedEmail(item.email);
      const susp = isRecord(item.suspension) ? item.suspension : null;
      const isSuspended = susp?.active === true;
      const evRows = listRows(eventsSlot);
      const tiles = [
        ["Created", shortDay(item.created)],
        ["Email verified", item.verified === true ? "Yes" : "No"],
        ["Two-step", item.twoStep === true ? "On" : "Off"],
        ["Last sign-in", shortDay(item.lastSignIn)],
        ["Signed-in devices", typeof item.activeSessions === "number" ? String(item.activeSessions) : "—"],
        ["Pilot invite", clip(item.pilotInvite, 40) ?? "—"],
      ].map(([k, v]) => `<div class="adm-subcard"><p class="adm-lbl">${esc(k!)}</p><p style="margin:6px 0 0;font-weight:500">${esc(v!)}</p></div>`).join("");

      const eventsHtml = evRows === null
        ? `<p class="adm-hint">Delivery events could not be loaded.</p>`
        : `<div class="adm-table-wrap"><table class="adm-table">
          <thead><tr><th scope="col">WHEN (IST)</th><th scope="col">TYPE</th><th scope="col">RESULT</th></tr></thead>
          <tbody>${evRows.map((ev) => `<tr><td class="adm-mono">${esc(when(ev.at))}</td><td>${cell(ev.type)}</td><td>${stateChip(ev.status)}</td></tr>`).join("") || '<tr><td colspan="3" style="color:var(--muted)">No emails recorded.</td></tr>'}</tbody>
        </table></div>`;

      const resendBtn = allowed(session, "accounts.verification.resend")
        ? `<button type="button" class="adm-btn" style="justify-content:flex-start"${item.verified === true ? ' disabled' : ""} data-lookup-form="lookup-resend">${item.verified === true ? "Resend verification email · already verified" : "Resend verification email"}</button>`
        : "";
      const revokeBtn = allowed(session, "accounts.sessions.revoke")
        ? `<button type="button" class="adm-btn" style="justify-content:flex-start" data-lookup-form="lookup-revoke">Sign out of every device</button>`
        : "";
      const suspBtn = allowed(session, "accounts.suspend")
        ? (isSuspended
          ? `<button type="button" class="adm-btn" style="justify-content:flex-start" data-lookup-form="lookup-restore">Restore account</button>`
          : `<button type="button" class="adm-btn" style="justify-content:flex-start" data-lookup-form="lookup-suspend">Suspend account</button>`)
        : "";

      const formsHtml = `<div style="margin-top:16px;padding-top:16px;border-top:1px solid var(--line);display:grid;gap:12px">
        ${allowed(session, "accounts.verification.resend") ? changeForm({
          id: "lookup-resend", action: `/api/admin/accounts/${acctId}/verification/resend`,
          submit: "Resend verification", hidden: true, cancelAttr: 'data-close-form="lookup-resend"',
          heading: `Resend verification · ${email}`, fields: "",
        }) : ""}
        ${allowed(session, "accounts.sessions.revoke") ? changeForm({
          id: "lookup-revoke", action: `/api/admin/accounts/${acctId}/sessions/revoke`,
          confirm: "Sign this account out of every device?", submit: "Revoke sessions", hidden: true,
          cancelAttr: 'data-close-form="lookup-revoke"', heading: `Sign out ${email}`,
          effect: "All active sessions are ended. They can sign in again.", fields: "",
        }) : ""}
        ${allowed(session, "accounts.suspend") ? `${changeForm({
          id: "lookup-suspend", action: `/api/admin/accounts/${acctId}/suspend`,
          confirm: "Suspend this account? They are signed out and cannot sign in.",
          submit: "Suspend", hidden: !isSuspended && true, cancelAttr: 'data-close-form="lookup-suspend"',
          heading: `Suspend ${email}`, effect: "They are signed out and cannot sign in. Their public data does not change.",
          fields: `<label class="adm-fl" for="sus-until">Until (optional)</label><input id="sus-until" class="adm-fld" name="until" type="date" data-optional="1" data-iso-date="1">`,
        })}${changeForm({
          id: "lookup-restore", action: `/api/admin/accounts/${acctId}/restore`,
          confirm: "Restore this suspended account?", submit: "Restore account", hidden: true,
          cancelAttr: 'data-close-form="lookup-restore"', heading: `Restore ${email}`, fields: "",
        })}` : ""}
      </div>`;

      content = `<div class="adm-split">
        <section class="adm-card adm-split-main" style="padding:24px">
          <div style="display:flex;flex-wrap:wrap;justify-content:space-between;gap:12px;align-items:flex-start">
            <div><p class="adm-lbl">Account ${esc(acctId)}</p><h2 class="adm-h1" style="font-size:26px;margin:6px 0 0">${esc(email)}</h2></div>
            <span class="adm-chip ${isSuspended ? "warn" : "ok"}">${isSuspended ? "Suspended" : "Active"}</span>
          </div>
          ${isSuspended && susp?.until ? `<p class="adm-hint" style="margin-top:8px">Suspended until ${esc(when(susp.until))}</p>` : ""}
          <div class="adm-facts-grid" style="margin-top:20px">${tiles}</div>
          <h3 class="adm-h3" style="margin:24px 0 10px">Emails we sent · last 20</h3>
          ${eventsHtml}
          <p class="adm-hint" style="margin-top:8px">We keep whether an email was accepted, never its text or the address.</p>
        </section>
        <aside class="adm-card adm-split-side" aria-label="Account actions" style="padding:22px">
          <h2 class="adm-h2">Actions</h2>
          <div style="display:flex;flex-direction:column;gap:8px;margin:14px 0 6px">${resendBtn}${revokeBtn}${suspBtn}</div>
          ${formsHtml}
        </aside>
      </div>`;
    }
  }
  return `<p class="adm-eb">SUPPORT</p>
    <h1 class="adm-h1">Account lookup</h1>
    <p class="adm-lead">Find one account by its exact email or account id. There is no list and no partial search, on purpose. You never see résumés, profiles, saved searches or applications.</p>
    ${searchForm}${content}`;
}

function isProfileViewOff(slot: Slot | undefined): boolean {
  return slot?.status === 409 || (isRecord(slot?.value) && slot.value.code === "profile_view_off");
}

function isValidProfileReason(raw: string | null): boolean {
  if (!raw) return false;
  const s = raw.trim();
  if (s === "support" || s === "safety" || s === "matching") return true;
  if (s.startsWith("other:")) {
    const detail = s.slice(6).trim();
    return detail.length >= 10 && detail.length <= 200 && !/[<>]/.test(detail);
  }
  return false;
}

function profileLinkUrl(value: unknown): string | null {
  const text = clip(value, 2048);
  if (text === null) return null;
  try {
    const url = new URL(text);
    if ((url.protocol !== "https:" && url.protocol !== "http:") || url.username !== "" || url.password !== "") return null;
    return url.href;
  } catch {
    return null;
  }
}

function humanChoice(raw: unknown): string {
  const s = clip(raw, 80);
  if (!s) return "";
  return ({
    full_time: "Full-time",
    part_time: "Part-time",
    internship: "Internship",
    contract: "Contract",
    freelance: "Freelance",
    remote: "Remote",
    hybrid: "Hybrid",
    onsite: "Onsite",
    product: "Product",
    services: "Services",
    gcc: "GCC",
    startup: "Startup",
    consulting: "Consulting",
    languages: "Languages",
    frameworks: "Frameworks",
    databases: "Databases",
    cloud_devops: "Cloud & DevOps",
    ml_ai: "ML & AI",
    tools: "Tools",
    concepts: "Concepts",
    electronics: "Electronics",
    certifications: "Certifications",
    other: "Other",
  } as Record<string, string>)[s] ?? s.replaceAll("_", " ");
}

function humanProfileReason(raw: string): string {
  const s = raw.trim();
  if (s === "support") return "Support request";
  if (s === "safety") return "Safety and abuse check";
  if (s === "matching") return "Checking job matches";
  if (s.startsWith("other:")) return `Other — ${s.slice(6).trim()}`;
  return s;
}

function formatPeriod(start: unknown, end: unknown, ongoing?: unknown): string {
  const s = clip(start, 20);
  const e = clip(end, 20);
  if (!s && !e && ongoing !== true) return "";
  if (ongoing === true) return `${s ?? "Started"} – Present`;
  if (s && e) return `${s} – ${e}`;
  return s ?? e ?? "";
}

function formatInr(value: unknown): string | null {
  if (typeof value !== "number" || !Number.isFinite(value)) return null;
  return `INR ${Math.round(value).toLocaleString("en-IN")}`;
}

function profileSectionHead(title: string, updatedDay: unknown): string {
  const day = typeof updatedDay === "string" && updatedDay ? shortDay(updatedDay) : "";
  return `<div class="adm-profile-head"><h3 class="adm-h3">${esc(title)}</h3>${day ? `<span class="adm-hint" style="margin:0">Updated ${esc(day)}</span>` : ""}</div>`;
}

function profileSkillChips(skills: unknown, max = 50): string {
  const rows = Array.isArray(skills) ? skills.slice(0, max) : [];
  if (rows.length === 0) return "";
  const items = rows.flatMap((entry) => {
    if (typeof entry === "string") {
      const name = clip(entry, 80);
      return name ? [`<span class="adm-chip adm-skill-chip">${esc(name)}</span>`] : [];
    }
    if (!isRecord(entry)) return [];
    const name = clip(entry.name, 80);
    if (!name) return [];
    const extra = [clip(entry.level, 30), typeof entry.years === "number" ? `${entry.years}y` : null].filter(Boolean).join(" · ");
    return [`<span class="adm-chip adm-skill-chip">${esc(extra ? `${name} (${extra})` : name)}</span>`];
  });
  return items.length > 0 ? `<div class="adm-skill-row" style="margin-top:8px">${items.join("")}</div>` : "";
}

function profileBullets(items: unknown): string {
  const lines = Array.isArray(items) ? items.map((v) => clip(v, 1000)).filter((v): v is string => v !== null) : [];
  return lines.length > 0 ? `<ul>${lines.map((line) => `<li>${esc(line)}</li>`).join("")}</ul>` : "";
}

function profileLinksHtml(links: unknown): string {
  const items = Array.isArray(links) ? links.filter(isRecord) : [];
  const tags = items.flatMap((l) => {
    const href = profileLinkUrl(l.url);
    const label = clip(l.label, 80) ?? href;
    if (!label) return [];
    return [href ? `<a class="adm-chip adm-skill-chip" href="${esc(href)}" target="_blank" rel="noopener noreferrer">${esc(label)}</a>` : `<span class="adm-chip adm-skill-chip">${esc(label)}</span>`];
  });
  return tags.length > 0 ? `<div class="adm-skill-row" style="margin-top:8px">${tags.join("")}</div>` : "";
}

function renderProfileDetailCard(detail: Record<string, unknown>, closeQs: string, reasonUsed: string): string {
  const name = clip(detail.name, 160) || clip(detail.username, 80) || `Account #${ident(detail.accountId) ?? ""}`;
  const username = clip(detail.username, 80) ?? "";
  const contact = isRecord(detail.contact) ? detail.contact : {};
  const email = clip(contact.email, 320) ?? "—";
  const contactEmail = clip(contact.contactEmail, 320);
  const phone = clip(contact.phone, 60);
  const comp = isRecord(detail.completeness) ? detail.completeness : {};
  const filled = typeof comp.filled === "number" ? comp.filled : 0;
  const total = typeof comp.total === "number" ? comp.total : 11;
  const days = isRecord(detail.sectionUpdatedDays) ? detail.sectionUpdatedDays : {};
  const profile = isRecord(detail.profile) ? detail.profile : {};
  const basics = isRecord(profile.basics) ? profile.basics : {};
  const summary = clip(profile.summary, 5000);
  const education = Array.isArray(profile.education) ? profile.education.filter(isRecord) : [];
  const experience = Array.isArray(profile.experience) ? profile.experience.filter(isRecord) : [];
  const projects = Array.isArray(profile.projects) ? profile.projects.filter(isRecord) : [];
  const skills = Array.isArray(profile.skills) ? profile.skills.filter(isRecord) : [];
  const achievements = Array.isArray(profile.achievements) ? profile.achievements.filter(isRecord) : [];
  const certifications = Array.isArray(profile.certifications) ? profile.certifications.filter(isRecord) : [];
  const publications = Array.isArray(profile.publications) ? profile.publications.filter(isRecord) : [];
  const availability = isRecord(profile.availability) ? profile.availability : {};
  const pref = isRecord(profile.preferences) ? profile.preferences : {};

  const headline = clip(basics.headline, 160);
  const city = clip(basics.city, 160);
  const metaLine = [username ? `@${username}` : "", city ?? ""].filter(Boolean).join(" · ");

  const contactRows: [string, string][] = [
    ["Account email", email],
    ...(contactEmail && contactEmail !== email ? [["Profile email", contactEmail] as [string, string]] : []),
    ["Phone", phone || "Not provided"],
    ["Joined", shortDay(detail.created)],
    ["Verified", detail.verified === true ? "Yes" : "No"],
    ["Completeness", `${filled} / ${total} sections`],
    ["Last saved", typeof detail.updatedDay === "string" && detail.updatedDay ? shortDay(detail.updatedDay) : "Not saved yet"],
  ];

  const blocks: string[] = [];
  if (summary) {
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Summary", days.summary)}<p style="margin:0;font-size:14px;line-height:1.55;white-space:pre-wrap">${esc(summary)}</p></section>`);
  }
  if (experience.length > 0) {
    const cards = experience.map((e) => {
      const sub = [clip(e.role, 160), humanChoice(e.type)].filter(Boolean).join(" · ");
      const meta = [formatPeriod(e.start, e.end, e.ongoing), clip(e.location, 160), humanChoice(e.workMode)].filter(Boolean).join(" · ");
      return `<div class="adm-profile-entry">
        <p style="margin:0;font-weight:600;font-size:14px">${esc(clip(e.company, 160) || clip(e.role, 160) || "Role")}</p>
        ${sub ? `<p class="adm-lbl" style="margin-top:2px">${esc(sub)}</p>` : ""}
        ${meta ? `<p class="adm-hint">${esc(meta)}</p>` : ""}
        ${profileSkillChips(e.skills)}
        ${profileBullets(e.bullets)}
      </div>`;
    }).join("");
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Work experience", days.experience)}${cards}</section>`);
  }
  if (education.length > 0) {
    const cards = education.map((e) => {
      const deg = [clip(e.degree, 160), clip(e.branch, 160)].filter(Boolean).join(" · ");
      const period = formatPeriod(e.start, e.end);
      const meta = [period ? `${e.expectedGraduation === true ? "Expected " : ""}${period}` : "", clip(e.grade, 80)].filter(Boolean).join(" · ");
      const courses = Array.isArray(e.coursework) ? e.coursework.map((c) => clip(c, 160)).filter((c): c is string => c !== null) : [];
      return `<div class="adm-profile-entry">
        <p style="margin:0;font-weight:600;font-size:14px">${esc(clip(e.institute, 160) || "Education")}</p>
        ${deg ? `<p class="adm-lbl" style="margin-top:2px">${esc(deg)}</p>` : ""}
        ${meta ? `<p class="adm-hint">${esc(meta)}</p>` : ""}
        ${courses.length > 0 ? `<p class="adm-hint">Coursework: ${esc(courses.join(", "))}</p>` : ""}
      </div>`;
    }).join("");
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Education", days.education)}${cards}</section>`);
  }
  if (projects.length > 0) {
    const cards = projects.map((p) => {
      const size = typeof p.teamSize === "number" ? (p.teamSize === 1 ? "Solo" : `Team of ${p.teamSize}`) : "";
      const meta = [clip(p.role, 160), size, formatPeriod(p.start, p.end)].filter(Boolean).join(" · ");
      return `<div class="adm-profile-entry">
        <p style="margin:0;font-weight:600;font-size:14px">${esc(clip(p.title, 160) || "Project")}</p>
        ${clip(p.oneLiner, 1000) ? `<p class="adm-lbl" style="margin-top:2px">${esc(clip(p.oneLiner, 1000)!)}</p>` : ""}
        ${meta ? `<p class="adm-hint">${esc(meta)}</p>` : ""}
        ${profileLinksHtml(p.links)}
        ${profileSkillChips(p.skills)}
        ${profileBullets(p.bullets)}
      </div>`;
    }).join("");
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Projects", days.projects)}${cards}</section>`);
  }
  if (skills.length > 0) {
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Skills", days.skills)}${profileSkillChips(skills, 200)}</section>`);
  }
  if (achievements.length > 0) {
    const cards = achievements.map((a) => {
      const meta = [clip(a.issuer, 160), clip(a.date, 40)].filter(Boolean).join(" · ");
      const href = profileLinkUrl(a.link);
      return `<div class="adm-profile-entry">
        <p style="margin:0;font-weight:600;font-size:14px">${esc(clip(a.title, 160) || "Achievement")}</p>
        ${meta ? `<p class="adm-hint">${esc(meta)}</p>` : ""}
        ${clip(a.description, 3000) ? `<p class="adm-lbl" style="margin-top:6px;line-height:1.45">${esc(clip(a.description, 3000)!)}</p>` : ""}
        ${href ? `<p class="adm-hint"><a href="${esc(href)}" target="_blank" rel="noopener noreferrer">${esc(href)}</a></p>` : ""}
      </div>`;
    }).join("");
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Achievements", days.achievements)}${cards}</section>`);
  }
  if (certifications.length > 0) {
    const cards = certifications.map((c) => {
      const meta = [clip(c.issuer, 160), clip(c.date, 40), clip(c.expiry, 40) ? `Expires ${clip(c.expiry, 40)}` : "", clip(c.credentialId, 80) ? `ID ${clip(c.credentialId, 80)}` : ""].filter(Boolean).join(" · ");
      const href = profileLinkUrl(c.link);
      return `<div class="adm-profile-entry">
        <p style="margin:0;font-weight:600;font-size:14px">${esc(clip(c.title, 160) || "Certification")}</p>
        ${meta ? `<p class="adm-hint">${esc(meta)}</p>` : ""}
        ${clip(c.description, 3000) ? `<p class="adm-lbl" style="margin-top:6px;line-height:1.45">${esc(clip(c.description, 3000)!)}</p>` : ""}
        ${href ? `<p class="adm-hint"><a href="${esc(href)}" target="_blank" rel="noopener noreferrer">${esc(href)}</a></p>` : ""}
      </div>`;
    }).join("");
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Certifications", days.certifications)}${cards}</section>`);
  }
  if (publications.length > 0) {
    const cards = publications.map((p) => {
      const meta = [clip(p.publisher, 160), clip(p.authors, 300), clip(p.date, 40)].filter(Boolean).join(" · ");
      const href = profileLinkUrl(p.link);
      return `<div class="adm-profile-entry">
        <p style="margin:0;font-weight:600;font-size:14px">${esc(clip(p.title, 160) || "Publication")}</p>
        ${meta ? `<p class="adm-hint">${esc(meta)}</p>` : ""}
        ${clip(p.description, 3000) ? `<p class="adm-lbl" style="margin-top:6px;line-height:1.45">${esc(clip(p.description, 3000)!)}</p>` : ""}
        ${href ? `<p class="adm-hint"><a href="${esc(href)}" target="_blank" rel="noopener noreferrer">${esc(href)}</a></p>` : ""}
      </div>`;
    }).join("");
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Publications", days.publications)}${cards}</section>`);
  }

  const prefArr = (k: string, map = true) =>
    Array.isArray(pref[k]) ? pref[k].map((v) => map ? humanChoice(v) : (clip(v, 100) ?? "")).filter(Boolean).join(", ") : "";
  const salaryMin = formatInr(pref.salaryMin);
  const salaryMax = formatInr(pref.salaryMax);
  const salaryText = salaryMin || salaryMax ? `${salaryMin ?? "Any"} – ${salaryMax ?? "Any"}` : "";
  const stipendText = formatInr(pref.stipendMin);
  const prefPairs: [string, string][] = ([
    ["Target roles", prefArr("roles")],
    ["Job types", prefArr("jobTypes")],
    ["Work modes", prefArr("workModes")],
    ["Locations", [prefArr("locations", false), pref.remoteIndia === true ? "Remote in India" : "", pref.relocate === true ? "Open to relocate" : ""].filter(Boolean).join(" · ")],
    ["Company types", prefArr("companyTypes")],
    ["Expected salary", salaryText],
    ["Min stipend", stipendText ?? ""],
    ["Experience override", typeof profile.experienceOverride === "number" ? `${profile.experienceOverride} years` : ""],
  ] as [string, string][]).filter(([, v]) => v !== "");
  if (prefPairs.length > 0) {
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Profile preferences", days.preferences)}<div class="adm-profile-entry">${prefPairs.map(([k, v]) => `<div style="display:flex;flex-wrap:wrap;justify-content:space-between;gap:4px 12px;padding:4px 0;font-size:13px"><span class="adm-lbl">${esc(k)}</span><span style="min-width:0;max-width:100%;text-align:right;overflow-wrap:anywhere">${esc(v)}</span></div>`).join("")}</div></section>`);
  }

  const availPairs: [string, string][] = ([
    ["Notice period", typeof availability.noticeDays === "number" ? `${availability.noticeDays} days` : ""],
    ["Earliest joining", clip(availability.earliestJoining, 40) ?? ""],
    ["Graduation", clip(availability.graduation, 40) ?? ""],
  ] as [string, string][]).filter(([, v]) => v !== "");
  if (availPairs.length > 0) {
    blocks.push(`<section class="adm-profile-sec">${profileSectionHead("Availability", days.availability)}<div class="adm-profile-entry">${availPairs.map(([k, v]) => `<div style="display:flex;flex-wrap:wrap;justify-content:space-between;gap:4px 12px;padding:4px 0;font-size:13px"><span class="adm-lbl">${esc(k)}</span><span style="min-width:0;max-width:100%;overflow-wrap:anywhere">${esc(v)}</span></div>`).join("")}</div></section>`);
  }

  const basicsLinks = profileLinksHtml(basics.links);
  const basicsHead = days.basics ? `<p class="adm-hint" style="margin-top:8px">Basics updated ${esc(shortDay(days.basics))}</p>` : "";

  return `<section class="adm-card" style="padding:22px" data-profile-detail>
    <div style="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:flex-start;gap:12px">
      <div style="min-width:0">
        <p class="adm-eb" style="margin-bottom:6px">SAVED PROFILE · READ ONLY</p>
        <h2 class="adm-h1" style="font-size:24px;line-height:1.15">${esc(name)}</h2>
        ${metaLine ? `<p class="adm-lbl" style="margin-top:4px">${esc(metaLine)}</p>` : ""}
        ${headline ? `<p style="margin:6px 0 0;font-size:14px">${esc(headline)}</p>` : ""}
      </div>
      <a class="adm-rowbtn" href="${sectionHref("profiles", closeQs)}" data-admin-section="profiles" data-admin-query="${esc(closeQs)}">Close detail</a>
    </div>
    <p class="adm-hint" style="margin-top:10px">Logged reason: ${esc(humanProfileReason(reasonUsed))}</p>
    <div class="adm-subcard" style="margin-top:14px">
      ${contactRows.map(([k, v]) => `<div style="display:flex;flex-wrap:wrap;justify-content:space-between;gap:4px 12px;padding:5px 0;font-size:13px"><span class="adm-lbl">${esc(k)}</span><span class="adm-mono" style="overflow-wrap:anywhere">${esc(v)}</span></div>`).join("")}
      ${basicsLinks}${basicsHead}
    </div>
    ${blocks.length > 0 ? blocks.join("") : `<p class="adm-lbl" style="margin-top:16px">No profile sections have been saved yet. Account contact details are shown above.</p>`}
  </section>`;
}

function renderProfilesSection(list: Slot | undefined, detail: Slot | undefined, query: URLSearchParams): string {
  const header = `<p class="adm-eb">OWNER</p>
    <h1 class="adm-h1">User profiles</h1>
    <p class="adm-lead">Read-only view of users' saved profiles for support, safety and abuse checks, or checking job matches. Staff never see this section, and every list page and view is logged.</p>`;

  if (isProfileViewOff(list) || isProfileViewOff(detail)) {
    return `${header}<section class="adm-card" style="max-width:720px;padding:24px">
      <div class="adm-alert warn" role="status"><span class="adm-chip warn">Off</span> Owner profile view is turned off.</div>
      <h2 class="adm-h2" style="margin-top:4px">Turn on Owner profile view in Feature settings</h2>
      <p class="adm-lbl" style="margin-top:8px;line-height:1.55">Profile reads are refused until you turn on Owner profile view. Turning it on asks for a reason and your authenticator code.</p>
      <div class="adm-actions"><a class="adm-btn pri" href="/admin/sections/settings" data-admin-section="settings">Open Feature settings</a></div>
    </section>`;
  }

  const qVal = query.get("q") ?? "";
  const cursorVal = query.get("cursor") ?? "";
  const pickedId = ident(query.get("id"));
  const rawReason = clip(query.get("reason"), 220) ?? "";

  const baseFilterParams = new URLSearchParams();
  if (qVal.trim().length >= 2) baseFilterParams.set("q", qVal.trim());
  const pagerQuery = new URLSearchParams(baseFilterParams);
  if (cursorVal) baseFilterParams.set("cursor", cursorVal);
  const closeDetailQs = baseFilterParams.toString();

  const listBadQuery = list?.status === 422;
  const rows = listRows(list);
  const filterForm = `<form class="adm-filters" data-admin-filter data-admin-section="profiles">
      <div class="adm-filter-item adm-filter-grow"><label class="adm-fl-sm" for="pf-q">Search username, name, or skill</label><input id="pf-q" class="adm-fld" name="q" maxlength="100" placeholder="Username, name or skill (2+ chars)" value="${esc(qVal)}" autocomplete="off" aria-describedby="pf-filter-err"></div>
      <button type="submit" class="adm-btn pri">Show</button>
      ${qVal ? `<a class="adm-btn" href="${sectionHref("profiles")}" data-admin-section="profiles">Clear</a>` : ""}
    </form>
    <div id="pf-filter-err" data-profile-filter-error class="adm-alert err" role="alert"${listBadQuery ? "" : " hidden"}>${listBadQuery ? "Enter at least 2 characters to search by username, name, or skill." : ""}</div>`;

  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.accountId) ?? "";
    const username = clip(item.username, 80) ?? "—";
    const first = clip(item.firstName, 80) || username;
    const email = maskedEmail(item.email);
    const verified = item.verified === true;
    const comp = isRecord(item.completeness) ? item.completeness : {};
    const filled = typeof comp.filled === "number" ? comp.filled : 0;
    const total = typeof comp.total === "number" ? comp.total : 11;
    const skills = Array.isArray(item.skills) ? item.skills.slice(0, 5).map((s) => clip(s, 60)).filter((s): s is string => s !== null) : [];
    const skillHtml = skills.length > 0
      ? `<div class="adm-skill-row">${skills.map((sk) => `<span class="adm-chip adm-skill-chip">${esc(sk)}</span>`).join("")}</div>`
      : `<span class="adm-lbl">No skills yet</span>`;
    const rowParams = new URLSearchParams(baseFilterParams);
    rowParams.set("id", id);
    const rowQs = rowParams.toString();
    const sel = pickedId === id;
    return `<tr${sel ? ' data-selected="1"' : ""}>
      <td>
        <a class="adm-row-pick" href="${sectionHref("profiles", rowQs)}" data-admin-section="profiles" data-admin-query="${esc(rowQs)}">${esc(first)}</a>
        <p class="adm-hint" style="margin:0">@${esc(username)} · <span class="adm-mono">${esc(email)}</span></p>
      </td>
      <td><span class="adm-cell-label">Joined</span><span class="adm-mono">${esc(shortDay(item.created))}</span><div style="margin-top:4px"><span class="adm-chip ${verified ? "ok" : ""}">${verified ? "Verified" : "Unverified"}</span></div></td>
      <td class="adm-mono" style="white-space:nowrap"><span class="adm-cell-label">Profile</span>${filled} / ${total}</td>
      <td>${skillHtml}</td>
      <td class="adm-table-actions"><a class="adm-rowbtn" href="${sectionHref("profiles", rowQs)}" data-admin-section="profiles" data-admin-query="${esc(rowQs)}">View profile</a></td>
    </tr>`;
  }).join("");

  let sideHtml = emptyCard("Select a user profile", "Pick an account from the list, then give a reason to view their saved profile. No export or bulk copy exists.", "No profile selected");
  if (pickedId) {
    if (detail?.ok && isRecord(detail.value) && isValidProfileReason(rawReason)) {
      sideHtml = renderProfileDetailCard(detail.value, closeDetailQs, rawReason);
    } else if (detail && !detail.ok && detail.status === 403) {
      sideHtml = `<section class="adm-card" style="padding:22px"><div class="adm-alert err" role="alert">Owner and staff profiles cannot be viewed here.</div><p><a class="adm-btn" href="${sectionHref("profiles", closeDetailQs)}" data-admin-section="profiles" data-admin-query="${esc(closeDetailQs)}">Back to list</a></p></section>`;
    } else if (detail && !detail.ok && detail.status === 404) {
      sideHtml = `<section class="adm-card" style="padding:22px"><div class="adm-alert err" role="alert">Account not found.</div><p><a class="adm-btn" href="${sectionHref("profiles", closeDetailQs)}" data-admin-section="profiles" data-admin-query="${esc(closeDetailQs)}">Back to list</a></p></section>`;
    } else if (detail && !detail.ok && detail.status !== 422) {
      sideHtml = degradedBlock("Profile details", "profiles");
    } else {
      const pickedRow = (rows ?? []).find((r) => ident(r.accountId) === pickedId) ?? null;
      const pickedName = pickedRow ? (clip(pickedRow.firstName, 80) || clip(pickedRow.username, 80) || `Account #${pickedId}`) : `Account #${pickedId}`;
      const pickedUser = pickedRow && clip(pickedRow.username, 80) ? `@${clip(pickedRow.username, 80)}` : "";
      const initialKind = rawReason === "support" || rawReason === "safety" || rawReason === "matching"
        ? rawReason
        : rawReason.startsWith("other:") ? "other" : "";
      const initialOther = rawReason.startsWith("other:") ? rawReason.slice(6).trim().slice(0, 200) : "";
      const badReason = rawReason !== "" && (!isValidProfileReason(rawReason) || detail?.status === 422);
      sideHtml = `<form class="adm-card" style="padding:22px" data-profile-reason-form data-admin-section="profiles">
        <p class="adm-eb" style="margin-bottom:8px">REASON REQUIRED</p>
        <h2 class="adm-h2">Why are you viewing ${esc(pickedName)}?</h2>
        ${pickedUser ? `<p class="adm-lbl" style="margin-top:4px">${esc(pickedUser)} · Account #${esc(pickedId)}</p>` : `<p class="adm-lbl" style="margin-top:4px">Account #${esc(pickedId)}</p>`}
        <p class="adm-lbl" style="margin-top:10px;line-height:1.5">Full contact details are shown read-only once opened. Your reason is recorded in the audit trail.</p>
        <div data-form-alert class="adm-alert err" role="alert"${badReason ? " style=\"margin-top:12px;margin-bottom:0\"" : " hidden style=\"margin-top:12px;margin-bottom:0\""}>${badReason ? "Choose a reason, or enter 10–200 characters for Other." : ""}</div>
        <input type="hidden" name="id" value="${esc(pickedId)}">
        <input type="hidden" name="q" value="${esc(qVal)}">
        <input type="hidden" name="cursor" value="${esc(cursorVal)}">
        <label class="adm-fl" for="pf-reason-kind">Reason</label>
        <select id="pf-reason-kind" class="adm-fld" name="kind" data-profile-reason-kind required>
          <option value=""${initialKind === "" ? " selected" : ""}>Choose a reason…</option>
          <option value="support"${initialKind === "support" ? " selected" : ""}>Support request</option>
          <option value="safety"${initialKind === "safety" ? " selected" : ""}>Safety and abuse check</option>
          <option value="matching"${initialKind === "matching" ? " selected" : ""}>Checking job matches</option>
          <option value="other"${initialKind === "other" ? " selected" : ""}>Other</option>
        </select>
        <div data-profile-other-wrap${initialKind === "other" ? "" : " hidden"}>
          <label class="adm-fl" for="pf-other-text">Details (10–200 characters)</label>
          <textarea id="pf-other-text" class="adm-fld" name="otherText" maxlength="200" rows="3" data-char-count="pf-other-count" placeholder="Explain why you need to open this profile"${initialKind === "other" ? " required" : " disabled"}>${esc(initialOther)}</textarea>
          <p id="pf-other-count" class="adm-char-count">${initialOther.length} / 200</p>
        </div>
        <div class="adm-actions">
          <button type="submit" class="adm-btn pri">View profile</button>
          <a class="adm-btn" href="${sectionHref("profiles", closeDetailQs)}" data-admin-section="profiles" data-admin-query="${esc(closeDetailQs)}">Cancel</a>
        </div>
      </form>`;
    }
  }

  return `${header}
    <div class="adm-split">
      <section class="adm-split-main">
        ${filterForm}
        ${rows === null && !listBadQuery ? degradedBlock("User profiles", "profiles") : `<div class="adm-table-wrap"><table class="adm-table">
          <thead><tr><th scope="col">USER</th><th scope="col">JOINED</th><th scope="col">PROFILE</th><th scope="col">SKILLS</th><th scope="col"><span class="adm-sr">Action</span></th></tr></thead>
          <tbody>${tableRows || `<tr><td colspan="5" style="color:var(--muted)">${listBadQuery ? "Enter at least 2 characters to search." : "No matching user profiles."}</td></tr>`}</tbody>
        </table></div>
        <p class="adm-hint" style="margin-top:12px">Showing ${rows?.length ?? 0} accounts · newest first · read-only, no export.</p>
        ${pager("profiles", list?.value, pagerQuery, "Next 25")}`}
      </section>
      <aside class="adm-split-side" aria-label="User profile detail">${sideHtml}</aside>
    </div>`;
}

function renderPilotSection(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const status = item.revoked === true ? "Revoked" : item.used === true ? "Used" : (Date.parse(String(item.expiresAt ?? "")) <= Date.now() ? "Expired" : "Unused");
    const chipCls = status === "Unused" ? "adm-chip info" : status === "Used" ? "adm-chip ok" : "adm-chip";
    return `<tr>
      <td class="adm-mono">${esc(id.slice(0, 8))}…</td>
      <td>${item.email === null ? "Anyone" : esc(maskedEmail(item.email))}</td>
      <td style="color:var(--muted)">${esc(shortDay(item.expiresAt))}</td>
      <td><span class="${chipCls}">${status}</span></td>
      <td class="adm-table-actions">${status === "Unused" ? `<button type="button" class="adm-rowbtn" data-pilot-revoke-pick="${esc(id)}">Revoke</button>` : ""}</td>
    </tr>`;
  }).join("");

  const createForm = changeForm({
    id: "pilot-create-form",
    action: "/api/admin/invites",
    submit: "Make invite",
    heading: "New invite",
    fields: `<label class="adm-fl" for="pi-mail">Only for this email (optional)</label>
      <input id="pi-mail" class="adm-fld" name="email" type="email" maxlength="320" data-optional="1" autocomplete="off" placeholder="Anyone with the link">
      <label class="adm-fl" for="pi-exp">Expires after</label>
      <select id="pi-exp" class="adm-fld" name="expiresInDays" data-json="number"><option value="7">7 days</option><option value="3">3 days</option><option value="1">1 day</option></select>
      <div id="pilot-invite-created" class="adm-subcard" style="margin-top:16px" hidden>
        <p class="adm-lbl">Made just now · copy it now, it is shown once</p>
        <p class="adm-mono" style="margin:8px 0;font-size:13px;word-break:break-all" data-created-link></p>
        <button type="button" class="adm-rowbtn" data-copy-text="pilot">Copy link</button>
      </div>`,
  });

  const revokePanel = changeForm({
    id: "pilot-revoke-form",
    action: "/api/admin/invites/{id}",
    method: "DELETE",
    confirm: "Revoke this pilot invite?",
    submit: "Revoke invite",
    hidden: true,
    cancelAttr: 'data-close-form="pilot-revoke-form"',
    heading: "Revoke pilot invite",
    fields: `<input type="hidden" name="id" data-path="1" value="">`,
  });

  return `<p class="adm-eb">SUPPORT</p>
    <h1 class="adm-h1">Pilot invites</h1>
    <p class="adm-lead">Single-use invites for the pilot. They matter only while Sign-up by invite only is turned on.</p>
    <div class="adm-split">
      <section class="adm-split-main">
        ${rows === null ? degradedBlock("Pilot invites", "pilot") : `<div class="adm-table-wrap"><table class="adm-table">
          <thead><tr><th scope="col">INVITE</th><th scope="col">FOR</th><th scope="col">EXPIRES</th><th scope="col">STATUS</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
          <tbody>${tableRows || '<tr><td colspan="5" style="color:var(--muted)">No pilot invites made yet.</td></tr>'}</tbody>
        </table></div>`}
        <div style="margin-top:16px">${revokePanel}</div>
      </section>
      <aside class="adm-split-side" aria-label="New pilot invite">${createForm}</aside>
    </div>`;
}

function renderPrivacySection(slot: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const rows = listRows(slot);
  const pickedId = ident(query.get("id")) ?? (rows && rows[0] ? ident(rows[0].id) : null);
  const picked = (rows ?? []).find((r) => ident(r.id) === pickedId) ?? null;

  const cards = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const sel = pickedId === id;
    const typeLabel = ({ export: "Export", erasure: "Erasure", correction: "Correction", other: "Other" } as Record<string, string>)[String(item.type)] ?? "Request";
    return `<a class="adm-list-item" href="${sectionHref("privacy", `id=${encodeURIComponent(id)}`)}" data-admin-section="privacy" data-admin-query="id=${esc(id)}"${sel ? ' data-selected="1" aria-current="true"' : ""}>
      <span style="display:flex;justify-content:space-between;gap:10px;align-items:center"><strong style="font-weight:600">${esc(typeLabel)} · Account ${esc(ident(item.accountId) ?? "—")}</strong>${stateChip(item.status)}</span>
      <span style="display:block;font-size:13px;color:var(--muted);margin-top:6px">By ${cell(item.channel)} · ${esc(shortDay(item.recordedAt))}</span>
    </a>`;
  }).join("");

  let detailHtml = emptyCard("No privacy requests", "Requests logged by Support show here.", "Nothing recorded yet");
  if (picked) {
    const id = ident(picked.id) ?? "";
    const reqType = String(picked.type ?? "");
    const typeLabel = ({ export: "Export", erasure: "Erasure", correction: "Correction", other: "Other" } as Record<string, string>)[reqType] ?? "Request";
    const status = String(picked.status ?? "");
    const needsApproval = reqType === "export" || reqType === "erasure";
    const s1 = "done";
    const s2 = !needsApproval ? "done" : status === "approved" || status === "fulfilled" ? "done" : status === "received" ? "now" : "todo";
    const s3 = status === "fulfilled" ? "done" : (status === "approved" || (!needsApproval && status === "received")) ? "now" : "todo";
    const readyFulfil = (status === "approved" || (!needsApproval && status === "received")) && allowed(session, "privacy.fulfil");

    let nextHtml = `<p class="adm-lbl" style="margin-top:14px">${status === "fulfilled" ? "Closed — request completed." : status === "rejected" ? "Closed — approval rejected." : ""}</p>`;
    if (needsApproval && status === "received") {
      nextHtml = `<div style="border-top:1px solid var(--line);margin-top:20px;padding-top:14px">
        <p style="font-weight:600;margin:0 0 4px">${session.owner ? "Waiting for your approval" : "Waiting for owner approval"}</p>
        <p class="adm-lbl">Export and erasure requests need owner approval before fulfilment.</p>
        ${session.owner ? `<div class="adm-actions"><a class="adm-btn pri" href="/admin/sections/approvals" data-admin-section="approvals">Open in Approvals</a></div>` : ""}
      </div>`;
    } else if (readyFulfil) {
      nextHtml = `<div style="border-top:1px solid var(--line);margin-top:20px;padding-top:14px">
        ${changeForm({
          id: "privacy-fulfil-form",
          action: `/api/admin/privacy-requests/${id}/fulfil`,
          confirm: "Fulfil this privacy request? Export and erasure run through the existing account paths.",
          submit: "Fulfil request",
          stepUp: true,
          heading: reqType === "export" ? "Prepare and send export" : reqType === "erasure" ? "Complete account erasure" : "Fulfil request",
          effect: "Runs the account's standard privacy action and marks this request fulfilled.",
          fields: "",
        })}
      </div>`;
    }

    detailHtml = `<section class="adm-card" style="padding:24px">
      <h2 class="adm-h1" style="font-size:26px">${esc(typeLabel)} · Account ${esc(ident(picked.accountId) ?? "—")}</h2>
      <p class="adm-lbl" style="margin-top:6px">By ${cell(picked.channel)} · ${esc(shortDay(picked.recordedAt))}</p>
      <ol class="adm-steps" aria-label="Progress">
        <li data-step="${s1}"><span class="adm-mono" style="font-size:12px">1</span><strong style="display:block;margin-top:4px">Received</strong><span style="display:block;font-size:12px">${esc(shortDay(picked.recordedAt))}</span></li>
        <li data-step="${s2}"><span class="adm-mono" style="font-size:12px">2</span><strong style="display:block;margin-top:4px">Approved</strong><span style="display:block;font-size:12px">${!needsApproval ? "Not needed" : status === "approved" || status === "fulfilled" ? "Approved" : "Waiting"}</span></li>
        <li data-step="${s3}"><span class="adm-mono" style="font-size:12px">3</span><strong style="display:block;margin-top:4px">Done</strong><span style="display:block;font-size:12px">${status === "fulfilled" ? "Completed" : status === "rejected" ? "Rejected" : "Pending"}</span></li>
      </ol>
      ${nextHtml}
    </section>`;
  }

  const recordForm = allowed(session, "privacy.record") ? changeForm({
    id: "privacy-record-form",
    action: "/api/admin/privacy-requests",
    submit: "Record request",
    hidden: true,
    cancelAttr: 'data-close-form="privacy-record-form"',
    heading: "Record a new request",
    fields: `<label class="adm-fl" for="pv-acct">Account id</label><input id="pv-acct" class="adm-fld" name="accountId" required maxlength="40" inputmode="numeric">
      <label class="adm-fl" for="pv-type">Type</label><select id="pv-type" class="adm-fld" name="type"><option value="export">Export</option><option value="erasure">Erasure</option><option value="correction">Correction</option><option value="other">Other</option></select>
      <label class="adm-fl" for="pv-ch">Channel</label><input id="pv-ch" class="adm-fld" name="channel" required maxlength="40" placeholder="email">
      <label class="adm-fl" for="pv-note">Note</label><textarea id="pv-note" class="adm-fld" name="note" maxlength="500" rows="3"></textarea>`,
  }) : "";

  return `<p class="adm-eb">PRIVACY</p>
    <h1 class="adm-h1">Privacy requests</h1>
    <p class="adm-lead">Requests that arrive by email or the privacy form. Support records them, exports and erasures need owner approval, and the Privacy role completes them.</p>
    ${rows === null ? degradedBlock("Privacy requests", "privacy") : `<div class="adm-split">
      <section class="adm-split-form adm-list">
        ${cards}
        ${allowed(session, "privacy.record") ? '<button type="button" class="adm-btn" data-open-form="privacy-record-form">Record a new request</button>' : ""}
        ${recordForm}
      </section>
      <section class="adm-split-main">${detailHtml}</section>
    </div>`}`;
}

function renderApplyLinkSection(detail: Slot | undefined, jobId: string): string {
  if (!detail?.ok || !isRecord(detail.value)) {
    return `<p class="adm-eb"><a href="/admin/sections/jobs" data-admin-section="jobs">CATALOG · JOBS</a> / APPLY LINK</p><h1 class="adm-h1">Fix an apply link</h1>${degradedBlock("Job details", "jobs")}`;
  }
  const job = detail.value;
  const ov = isRecord(job.override) ? job.override : null;
  const evidArr = Array.isArray(job.evidence) ? job.evidence.filter(isRecord) : [];
  const sourceUrl = (ov ? httpsUrl(ov.sourceApplyUrl) : null) ?? (evidArr[0] ? httpsUrl(evidArr[0].url) : null);

  const removeForm = ov ? `<div style="margin-top:16px">${changeForm({
    id: "apply-override-remove",
    action: `/api/admin/catalog/jobs/${jobId}/apply-override`,
    method: "DELETE",
    confirm: "Remove this apply-link override and fall back to the source link?",
    submit: "Remove override",
    heading: "Current override",
    effect: ov.needsReview === true ? "Marked Needs review because the source changed." : "Replaces the source link on the site.",
    fields: `<p class="adm-mono" style="font-size:12px;word-break:break-all;margin:8px 0">${esc(httpsUrl(ov.url) ?? "—")}</p>`,
  })}</div>` : "";

  return `<p class="adm-eb"><a href="/admin/sections/jobs" data-admin-section="jobs">CATALOG · JOBS</a> / APPLY LINK</p>
    <h1 class="adm-h1">Fix an apply link</h1>
    <p class="adm-lead">Point a job's Apply button at the right page when the source link is broken or wrong. The new link must be on the employer's own site or the same hiring-system board.</p>
    <div class="adm-split">
      <section class="adm-card adm-split-form" style="padding:22px">
        <p class="adm-lbl">Job #${esc(jobId)}</p>
        <h2 class="adm-h1" style="font-size:24px;margin:6px 0 6px">${cell(job.title)}</h2>
        <div style="display:flex;gap:8px;align-items:center;margin-bottom:14px"><span class="adm-lbl">${cell(job.company)}</span>${stateChip(job.state)}</div>
        <p class="adm-fl">Apply link from the source</p>
        <p class="adm-subcard adm-mono" style="font-size:13px;word-break:break-all">${esc(sourceUrl ?? "Not stored")}</p>
        ${removeForm}
      </section>
      <section class="adm-split-main">
        ${changeForm({
          id: "apply-override-form",
          action: `/api/admin/catalog/jobs/${jobId}/apply-override`,
          method: "PUT",
          confirm: "Replace the apply link for this job?",
          submit: "Use this link",
          cancelHref: sectionHref("jobs", `id=${encodeURIComponent(jobId)}`),
          heading: "New apply link",
          fields: `<label class="adm-fl" for="al-url">Apply link</label>
            <input id="al-url" class="adm-fld" name="url" type="url" required maxlength="2000" placeholder="https://company.com/careers/role" value="${esc(ov ? (httpsUrl(ov.url) ?? "") : "")}" data-apply-check-url>
            <label class="adm-fl" for="al-ev">Evidence: page where you found it</label>
            <input id="al-ev" class="adm-fld" name="evidenceUrl" type="url" required maxlength="2000" placeholder="https://company.com/careers" value="${esc(ov ? (httpsUrl(ov.evidenceUrl) ?? "") : "")}" data-apply-check-ev>
            <ul style="list-style:none;padding:0;margin:14px 0 0;display:flex;flex-direction:column;gap:8px;font-size:14px" data-apply-checks>
              <li style="display:flex;gap:10px;align-items:center"><span class="adm-chip" data-apply-host-chip>Check</span><span>Both links must be https URLs (12–2000 chars) on the employer site or board host</span></li>
              <li style="display:flex;gap:10px;align-items:center"><span class="adm-chip warn">Note</span><span>If the source link changes later, we keep your link and mark it "Needs review"</span></li>
            </ul>`,
        })}
      </section>
    </div>`;
}

function renderJobsSection(list: Slot | undefined, detail: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  if (query.get("panel") === "apply-link") {
    const jobId = ident(query.get("job")) ?? ident(query.get("id")) ?? "";
    if (jobId) return renderApplyLinkSection(detail, jobId);
  }
  const rows = listRows(list);
  const pickedId = ident(query.get("id")) ?? (rows && rows[0] ? ident(rows[0].id) : null);
  const detailItem = pickedId && detail?.ok && isRecord(detail.value) && ident(detail.value.id) === pickedId
    ? detail.value
    : (rows ?? []).find((r) => ident(r.id) === pickedId) ?? null;

  const currentQueryBase = ["q", "state"].flatMap((k) => {
    const v = query.get(k);
    return v ? [`${encodeURIComponent(k)}=${encodeURIComponent(v)}`] : [];
  });

  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const qs = [...currentQueryBase, `id=${encodeURIComponent(id)}`].join("&");
    const isHidden = item.state === "hidden";
    const selected = pickedId === id;
    return `<tr${selected ? ' data-selected="1"' : ""}>
      <td><input type="checkbox" name="bulkPick" value="${esc(id)}" aria-label="Select ${cell(item.title)}" data-bulk-pick></td>
      <td><a href="${sectionHref("jobs", qs)}" data-admin-section="jobs" data-admin-query="${esc(qs)}" style="color:var(--text);font-weight:500">${cell(item.title)}</a></td>
      <td style="color:var(--muted)">${cell(item.company)}</td>
      <td>${stateChip(item.state)}</td>
      <td class="adm-table-actions">
        <a class="adm-rowbtn" href="${sectionHref("jobs", qs)}" data-admin-section="jobs" data-admin-query="${esc(qs)}">${isHidden ? "Restore" : "Hide"}</a>
        ${allowed(session, "catalog.apply_override") ? `<a class="adm-rowbtn" href="${sectionHref("jobs", `job=${encodeURIComponent(id)}&panel=apply-link`)}" data-admin-section="jobs" data-admin-query="${esc(`job=${id}&panel=apply-link`)}">Apply link</a>` : ""}
      </td>
    </tr>`;
  }).join("");

  let sideHtml = emptyCard("Select a job", "Pick a row to hide or restore it, or inspect reports and apply links.", "No job picked");
  if (detailItem) {
    const id = ident(detailItem.id) ?? "";
    const isHidden = detailItem.state === "hidden";
    const mod = isRecord(detailItem.moderation) ? detailItem.moderation : null;
    const publication = detailItem.publicationReason === "role_table"
      ? `Published by the role table · ${cell(detailItem.publicationRoles)} · lead ${cell(String(detailItem.publicationLead ?? ""))}`
      : detailItem.publicationReason === "rules" ? "Published by the classification rules"
      : detailItem.publicationReason === "unpublished" ? "This job is currently unpublished." : "";
    const hint = publication ? `<p class="adm-hint">${publication}</p>` : "";
    sideHtml = allowed(session, "catalog.jobs.hide")
      ? changeForm({
        id: "job-mod-form",
        action: `/api/admin/catalog/jobs/${id}/${isHidden ? "restore" : "hide"}`,
        confirm: isHidden ? "Restore this job to the public site?" : "Hide this job from the public site?",
        undoAction: `/api/admin/catalog/jobs/${id}/${isHidden ? "hide" : "restore"}`,
        undoLabel: "Undo",
        submit: isHidden ? "Restore job" : "Hide job",
        fields: `<p class="adm-eb" style="margin-bottom:8px">${isHidden ? "RESTORE JOB" : "HIDE JOB"}</p>
          <h2 class="adm-h1" style="font-size:22px;line-height:1.2">${cell(detailItem.title)}</h2>
          <p class="adm-lbl" style="margin:6px 0 14px">${cell(detailItem.company)}</p>${hint}
          <p class="adm-subcard" style="font-size:14px;line-height:1.5">${isHidden ? "It returns to Browse, For you, its job page and alerts if the job is still open." : "It leaves Browse, For you, its job page, alerts and the outage copy. Trackers keep their saved snapshot. You can restore it any time."}</p>
          ${mod?.reason ? `<p class="adm-hint" style="margin-top:8px">Last reason: ${esc(noteText(mod.reason) || "Recorded")}</p>` : ""}`,
        extraButtons: allowed(session, "catalog.apply_override")
          ? `<a class="adm-btn" href="${sectionHref("jobs", `job=${encodeURIComponent(id)}&panel=apply-link`)}" data-admin-section="jobs" data-admin-query="${esc(`job=${id}&panel=apply-link`)}">Apply link</a>`
          : "",
      })
      : `<section class="adm-card"><h2 class="adm-h1" style="font-size:22px">${cell(detailItem.title)}</h2><p class="adm-lbl" style="margin-top:6px">${cell(detailItem.company)}</p>${hint}</section>`;

  }

  return `<p class="adm-eb">CATALOG</p>
    <h1 class="adm-h1">Jobs</h1>
    <p class="adm-lead">Hide a job, restore it, or point its Apply button at the right page.</p>
    <div class="adm-split">
      <section class="adm-split-main">
        <form class="adm-filters" data-admin-filter data-admin-section="jobs">
          <div class="adm-filter-item adm-filter-grow"><label class="adm-fl-sm" for="jq">Search jobs</label><input id="jq" class="adm-fld" name="q" maxlength="80" placeholder="Search by title or company" value="${esc(query.get("q") ?? "")}"></div>
          <div class="adm-filter-item"><label class="adm-fl-sm" for="jst">Status</label><select id="jst" class="adm-fld" name="state">${[["", "All statuses"], ["visible", "Published"], ["unpublished", "Unpublished"], ["hidden", "Hidden"], ["quarantined", "Quarantined"], ["needs_review", "Needs review"]].map(([v, l]) => `<option value="${v}"${(query.get("state") ?? "") === v ? " selected" : ""}>${l}</option>`).join("")}</select></div>
          <button type="submit" class="adm-btn pri">Show</button>
        </form>
        ${rows === null ? degradedBlock("Jobs", "jobs") : `<div class="adm-table-wrap"><table class="adm-table">
          <thead><tr><th scope="col"><span class="adm-sr">Select</span></th><th scope="col">JOB</th><th scope="col">COMPANY</th><th scope="col">STATUS</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
          <tbody>${tableRows || '<tr><td colspan="5" style="color:var(--muted)">No matching jobs.</td></tr>'}</tbody>
        </table></div>
        <div class="adm-actions" style="justify-content:space-between;margin-top:12px">
          <p class="adm-hint" style="margin:0">Showing ${rows.length} jobs · tick rows to propose a bulk change.</p>
          ${allowed(session, "catalog.bulk.propose") ? '<button type="button" class="adm-btn" data-bulk-send hidden>Use in Bulk changes</button>' : ""}
        </div>${pager("jobs", list?.value, query)}`}
      </section>
      <aside class="adm-split-side" aria-label="Hide or restore job">${sideHtml}</aside>
    </div>`;
}

function renderBoardsSection(list: Slot | undefined, detail: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const rows = listRows(list);
  const pickedId = ident(query.get("id")) ?? (rows && rows[0] ? ident(rows[0].id) : null);
  const detailItem = pickedId && detail?.ok && isRecord(detail.value) && ident(detail.value.id) === pickedId ? detail.value : null;
  const listRow = (rows ?? []).find((r) => ident(r.id) === pickedId) ?? null;

  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const qs = `${query.get("state") ? `state=${encodeURIComponent(query.get("state")!)}&` : ""}id=${encodeURIComponent(id)}`;
    const sel = pickedId === id;
    return `<tr${sel ? ' data-selected="1"' : ""} data-board-filter-row="${esc(`${String(item.company ?? "")} ${String(item.name ?? "")} ${String(item.platform ?? "")}`.toLowerCase())}">
      <td><a href="${sectionHref("boards", qs)}" data-admin-section="boards" data-admin-query="${esc(qs)}" style="color:var(--text);font-weight:500">${cell(item.company)}</a><span class="adm-hint" style="display:block">${cell(item.name)}</span></td>
      <td style="color:var(--muted)">${cell(item.platform)}</td>
      <td>${stateChip(item.state)}</td>
    </tr>`;
  }).join("");

  let sideHtml = emptyCard("Select a board", "Pick a board on the left to inspect its last runs or quarantine state.", "No board selected");
  if (listRow || detailItem) {
    const src = detailItem ?? listRow!;
    const id = ident(src.id) ?? "";
    const isQuarantined = src.state === "quarantined";
    const runsArr = recordRows(detailItem?.recentRuns).slice(0, 6).reverse();
    const bars = runsArr.length > 0
      ? runsArr.map((r) => `<span class="adm-run-dot ${r.outcome === "failed" ? "bad" : "ok"}" title="Run ${esc(ident(r.id) ?? "")}: ${esc(String(r.outcome ?? ""))}"></span>`).join("")
      : `<span class="adm-lbl">No recent runs stored for this board yet.</span>`;
    const verify = recordRows(detailItem?.verification);
    const verifyUrl = verify[0] ? httpsUrl(verify[0].url) : null;
    const boardLink = verifyUrl ? `<a class="adm-btn" href="${esc(verifyUrl)}" rel="noopener noreferrer">Open the board's site</a>` : "";
    const quarAction = allowed(session, "catalog.boards.quarantine")
      ? `<button type="button" class="adm-btn" data-open-form="board-quar-form">${isQuarantined ? "Release from quarantine" : "Quarantine board…"}</button>
         ${changeForm({
           id: "board-quar-form",
           action: `/api/admin/catalog/boards/${id}/${isQuarantined ? "release" : "quarantine"}`,
           confirm: isQuarantined ? "Release this board from quarantine?" : "Quarantine this board? Its jobs leave the site.",
           undoAction: `/api/admin/catalog/boards/${id}/${isQuarantined ? "quarantine" : "release"}`,
           submit: isQuarantined ? "Release board" : "Quarantine board",
           hidden: true,
           cancelAttr: 'data-close-form="board-quar-form"',
           fields: "",
         })}`
      : "";
    sideHtml = `<section class="adm-card" style="padding:22px">
      <p class="adm-lbl">${cell(src.platform)}</p>
      <h2 class="adm-h1" style="font-size:24px;margin:6px 0 6px">${cell(src.company)}</h2>
      ${stateChip(src.state)}
      <p class="adm-fl">Last 6 runs</p>
      <div class="adm-run-dots">${bars}</div>
      <p class="adm-hint">Oldest to newest · orange = failed</p>
      <div style="display:flex;flex-direction:column;gap:8px;margin-top:18px">
        ${allowed(session, "crawl.retry") ? `<a class="adm-btn" href="/admin/sections/requests?boardId=${esc(id)}" data-admin-section="requests" data-admin-query="boardId=${esc(id)}">Retry this board</a>` : ""}
        ${quarAction}
        ${boardLink}
      </div>
    </section>`;
  }

  return `<p class="adm-eb">CATALOG</p>
    <h1 class="adm-h1">Boards</h1>
    <p class="adm-lead">Every hiring-system board we crawl. Pick one to see its recent runs or quarantine it.</p>
    <div class="adm-filters">
      <div class="adm-filter-item adm-filter-grow"><label class="adm-fl-sm" for="bq">Search loaded boards</label><input id="bq" class="adm-fld" data-board-client-filter placeholder="Filter by company or board name"></div>
      <form class="adm-filters" style="margin:0" data-admin-filter data-admin-section="boards">
        <div class="adm-filter-item"><label class="adm-fl-sm" for="bst">Status</label><select id="bst" class="adm-fld" name="state">${[["", "Any status"], ["active", "Active"], ["disabled", "Disabled"], ["quarantined", "Quarantined"]].map(([v, l]) => `<option value="${v}"${(query.get("state") ?? "") === v ? " selected" : ""}>${l}</option>`).join("")}</select></div>
        <button type="submit" class="adm-btn pri">Show</button>
      </form>
    </div>
    ${rows === null ? degradedBlock("Boards", "boards") : `<div class="adm-split">
      <section class="adm-split-main"><div class="adm-table-wrap"><table class="adm-table">
        <thead><tr><th scope="col">COMPANY</th><th scope="col">HIRING SYSTEM</th><th scope="col">STATUS</th></tr></thead>
        <tbody>${tableRows || '<tr><td colspan="3" style="color:var(--muted)">No matching boards.</td></tr>'}</tbody>
      </table></div>${pager("boards", list?.value, query)}</section>
      <aside class="adm-split-side" aria-label="Board detail">${sideHtml}</aside>
    </div>`}`;
}

function renderReportsSection(list: Slot | undefined, jobDetail: Slot | undefined, query: URLSearchParams): string {
  const rows = listRows(list);
  const pickedId = ident(query.get("id")) ?? (rows && rows[0] ? ident(rows[0].id) : null);
  const picked = (rows ?? []).find((r) => ident(r.id) === pickedId) ?? null;
  const jobInfo = jobDetail?.ok && isRecord(jobDetail.value) ? jobDetail.value : null;

  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const jobId = ident(item.jobId) ?? "—";
    const qs = `${query.get("status") ? `status=${encodeURIComponent(query.get("status")!)}&` : ""}id=${encodeURIComponent(id)}`;
    return `<tr${pickedId === id ? ' data-selected="1"' : ""}>
      <td>${stateChip(item.reason)}</td>
      <td><a href="${sectionHref("reports", qs)}" data-admin-section="reports" data-admin-query="${esc(qs)}" style="color:var(--text);font-weight:500">Job #${esc(jobId)}</a></td>
      <td>${stateChip(item.status)}</td>
    </tr>`;
  }).join("");

  let sideHtml = emptyCard("No open reports", "When a user reports a job, it shows here with their reason. You get a count in the menu.", "Nothing to review");
  if (picked) {
    const id = ident(picked.id) ?? "";
    const jobId = ident(picked.jobId) ?? "";
    const note = noteText(picked.note);
    const title = jobInfo && ident(jobInfo.id) === jobId ? cell(jobInfo.title) : `Job #${jobId}`;
    const company = jobInfo && ident(jobInfo.id) === jobId ? cell(jobInfo.company) : "Catalog job";
    const outcomes = [
      ["hidden", "Hide the job", "It leaves the site; trackers keep their snapshot."],
      ["override_applied", "Fix the apply link", "Use after updating the apply link override."],
      ["duplicate_hidden", "Hide as a duplicate", "Hides this duplicate copy."],
      ["dismissed", "Dismiss", "Nothing changes on the site."],
    ].map(([val, t, d], idx) => `<label class="adm-radio-card"><input type="radio" name="resolution" value="${val}"${idx === 0 ? " checked" : ""}><span><strong style="display:block">${t}</strong><span style="color:var(--muted);font-size:13px">${d}</span></span></label>`).join("");

    sideHtml = `<section class="adm-card" style="padding:22px">
      ${stateChip(picked.reason)}
      <h2 class="adm-h1" style="font-size:22px;margin:10px 0 4px">${esc(title)}</h2>
      <p class="adm-lbl">${esc(company)} · <a href="/admin/sections/jobs?id=${esc(jobId)}" data-admin-section="jobs" data-admin-query="id=${esc(jobId)}">Open in Jobs</a>${jobId ? ` · <a href="/admin/sections/jobs?job=${esc(jobId)}&panel=apply-link" data-admin-section="jobs" data-admin-query="job=${esc(jobId)}&panel=apply-link">Apply link</a>` : ""}</p>
      ${note ? `<p class="adm-subcard" style="margin-top:14px;font-size:14px">“${esc(note)}”</p>` : ""}
      ${picked.status === "open" ? `<div style="margin-top:14px">${changeForm({
        id: "report-resolve-form",
        action: `/api/admin/catalog/reports/${id}/resolve`,
        confirm: "Resolve this report with the chosen outcome?",
        submit: "Resolve",
        fields: `<fieldset style="border:0;padding:0;margin:0"><legend class="adm-fl" style="margin:0 0 8px">Outcome</legend>${outcomes}</fieldset>`,
      })}</div>` : `<p class="adm-lbl" style="margin-top:14px">Resolved as ${cell(picked.resolution)}</p>`}
    </section>`;
  }

  return `<p class="adm-eb">CATALOG</p>
    <h1 class="adm-h1">Reports</h1>
    <p class="adm-lead">Jobs that users flagged. Pick one, check the job, and resolve it. The user is not told who resolved it.</p>
    <form class="adm-filters" data-admin-filter data-admin-section="reports">
      <div class="adm-filter-item"><label class="adm-fl-sm" for="rep-st">Status</label><select id="rep-st" class="adm-fld" name="status">${[["", "Any status"], ["open", "Open"], ["resolved", "Resolved"]].map(([v, l]) => `<option value="${v}"${(query.get("status") ?? "") === v ? " selected" : ""}>${l}</option>`).join("")}</select></div>
      <button type="submit" class="adm-btn pri">Show</button>
    </form>
    ${rows === null ? degradedBlock("Reports", "reports") : `<div class="adm-split">
      <section class="adm-split-main"><div class="adm-table-wrap"><table class="adm-table">
        <thead><tr><th scope="col">REASON</th><th scope="col">JOB</th><th scope="col">STATUS</th></tr></thead>
        <tbody>${tableRows || '<tr><td colspan="3" style="color:var(--muted)">No reports in this queue.</td></tr>'}</tbody>
      </table></div>${pager("reports", list?.value, query)}</section>
      <aside class="adm-split-side" aria-label="Resolve report">${sideHtml}</aside>
    </div>`}`;
}

function renderQuarantineSection(list: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const rows = listRows(list);
  const pickedId = ident(query.get("id")) ?? (rows && rows[0] ? ident(rows[0].id) : null);
  const picked = (rows ?? []).find((r) => ident(r.id) === pickedId) ?? null;

  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const qs = `id=${encodeURIComponent(id)}`;
    return `<tr${pickedId === id ? ' data-selected="1"' : ""}>
      <td><strong style="font-weight:500">${cell(item.company)}</strong><span class="adm-hint" style="display:block">${cell(item.platform)} · ${cell(item.name)}</span></td>
      <td>${stateChip(item.state)}</td>
      <td class="adm-table-actions">${allowed(session, "catalog.boards.quarantine") ? `<a class="adm-rowbtn" href="${sectionHref("quarantine", qs)}" data-admin-section="quarantine" data-admin-query="${esc(qs)}">Release</a>` : ""}</td>
    </tr>`;
  }).join("");

  const releasePanel = picked && allowed(session, "catalog.boards.quarantine")
    ? changeForm({
      id: "quarantine-release-form",
      action: `/api/admin/catalog/boards/${ident(picked.id) ?? ""}/release`,
      confirm: "Release this board from quarantine?",
      undoAction: `/api/admin/catalog/boards/${ident(picked.id) ?? ""}/quarantine`,
      submit: "Release board",
      heading: `Release ${cell(picked.company)} · ${cell(picked.platform)}?`,
      effect: "The next crawl reads this board again. Its held-back jobs return only if they are still open and pass the usual checks.",
      fields: "",
    })
    : "";

  return `<p class="adm-eb">CATALOG</p>
    <h1 class="adm-h1">Quarantine</h1>
    <p class="adm-lead">Boards we skip on purpose. The crawler leaves them alone and their jobs stay off the site until you release them.</p>
    ${rows === null ? degradedBlock("Quarantine", "quarantine") : rows.length === 0 ? emptyCard("No quarantined boards", "All active boards are being crawled normally.", "Nothing in quarantine") : `<div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">BOARD</th><th scope="col">STATUS</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
      <tbody>${tableRows}</tbody>
    </table></div>${pager("quarantine", list?.value, query)}<div style="margin-top:20px;max-width:640px">${releasePanel}</div>`}`;
}

function renderStagedSection(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const status = String(item.status ?? "");
    const boardHref = httpsUrl(item.url);
    const boardCell = boardHref === null
      ? cell(item.platform)
      : `<a href="${esc(boardHref)}" rel="noopener noreferrer">${cell(item.platform)}</a>`;
    const statusHtml = status === "submitted"
      ? `<a href="/admin/sections/approvals" data-admin-section="approvals" class="adm-chip warn">Waiting approval</a>`
      : stateChip(status);
    return `<tr>
      <td style="font-weight:500">${cell(item.company)}</td>
      <td style="color:var(--muted)">${boardCell}</td>
      <td>${statusHtml}</td>
      <td class="adm-table-actions">${status === "staged" ? `<button type="button" class="adm-rowbtn" data-staged-submit-pick="${esc(id)}">Send for approval</button>` : ""}</td>
    </tr>`;
  }).join("");

  const proposeForm = changeForm({
    id: "staged-create-form",
    action: "/api/admin/catalog/staged-sources",
    submit: "Send for approval",
    heading: "Propose a board",
    extraButtons: `<button type="button" class="adm-btn" data-staged-save-draft>Save draft</button>`,
    fields: `<label class="adm-fl" for="sg-co">Company</label><input id="sg-co" class="adm-fld" name="company" required maxlength="200">
      <label class="adm-fl" for="sg-sys">Hiring system</label><select id="sg-sys" class="adm-fld" name="platform" data-staged-platform>${STAGED_PLATFORMS.map((p) => `<option value="${p}">${p}</option>`).join("")}</select>
      <label class="adm-fl" for="sg-board">Board address</label><input id="sg-board" class="adm-fld" name="url" type="url" maxlength="2000" data-optional="1" placeholder="https://boards.greenhouse.io/company">
      <label class="adm-fl" for="sg-ev">Evidence: the company's careers page that links to it</label><input id="sg-ev" class="adm-fld" name="evidenceUrl" type="url" required maxlength="2000" placeholder="https://company.com/careers">
      <details style="margin-top:12px"><summary class="adm-linkbtn" style="display:inline-flex;align-items:center">Extra board fields (when needed)</summary>
        <label class="adm-fl" for="sg-tok">Board id</label><input id="sg-tok" class="adm-fld" name="token" maxlength="200" data-optional="1">
        <label class="adm-fl" for="sg-dom">Employer domain (optional)</label><input id="sg-dom" class="adm-fld" name="domain" maxlength="200" data-optional="1">
        <label class="adm-fl" for="sg-ten">Workday tenant</label><input id="sg-ten" class="adm-fld" name="tenant" maxlength="80" data-optional="1">
        <label class="adm-fl" for="sg-site">Workday site</label><input id="sg-site" class="adm-fld" name="site" maxlength="120" data-optional="1">
        <label class="adm-fl" for="sg-wd">Workday cluster</label><input id="sg-wd" class="adm-fld" name="wd" maxlength="16" data-optional="1" placeholder="wd5">
      </details>`,
  });

  const submitExistingPanel = changeForm({
    id: "staged-submit-form",
    action: "/api/admin/catalog/staged-sources/{id}/submit",
    confirm: "Send this staged source to Approvals for owner review?",
    submit: "Send for approval",
    hidden: true,
    cancelAttr: 'data-close-form="staged-submit-form"',
    heading: "Submit draft board for approval",
    fields: `<input type="hidden" name="id" data-path="1" value="">`,
  });

  return `<p class="adm-eb">CATALOG</p>
    <h1 class="adm-h1">Staged sources</h1>
    <p class="adm-lead">Propose a new hiring-system board for a company we miss. The crawler never touches it until the owner approves it.</p>
    <div class="adm-split">
      <section class="adm-split-form">${proposeForm}</section>
      <section class="adm-split-main">
        <h2 class="adm-h2" style="margin-bottom:12px">Proposed boards</h2>
        ${rows === null ? degradedBlock("Staged sources", "staged") : `<div class="adm-table-wrap"><table class="adm-table">
          <thead><tr><th scope="col">COMPANY</th><th scope="col">BOARD</th><th scope="col">STATUS</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
          <tbody>${tableRows || '<tr><td colspan="4" style="color:var(--muted)">No staged sources yet.</td></tr>'}</tbody>
        </table></div>`}
        <div style="margin-top:16px">${submitExistingPanel}</div>
      </section>
    </div>`;
}

type BulkKnownEntry = { label: string; state: string };

function buildBulkKnownMap(slots: Record<string, Slot>): Record<string, BulkKnownEntry> {
  const known: Record<string, BulkKnownEntry> = {};
  const addJob = (row: Record<string, unknown>) => {
    const id = ident(row.id);
    if (!id) return;
    const title = clip(row.title, 140);
    const company = clip(row.company, 120);
    const label = title ? (company ? `${title} · ${company}` : title) : `Job #${id}`;
    const rawState = clip(row.state, 40);
    const state = rawState === "hidden" || row.hidden === true
      ? "Hidden"
      : rawState === "quarantined"
        ? "Quarantined"
        : (rawState === "visible" || rawState === "needs_review" || row.hidden === false)
          ? "Live"
          : "";
    known[`job:${id}`] = { label, state };
  };
  const addBoard = (row: Record<string, unknown>) => {
    const id = ident(row.id);
    if (!id) return;
    const company = clip(row.company, 120);
    const platform = clip(row.platform, 40);
    const label = company ? (platform ? `${company} · ${platform}` : company) : `Board #${id}`;
    const rawState = clip(row.state, 40);
    const state = rawState === "quarantined" || row.quarantined === true
      ? "Quarantined"
      : rawState === "disabled"
        ? "Disabled"
        : (rawState === "active" || row.quarantined === false)
          ? "Active"
          : "";
    known[`board:${id}`] = { label, state };
  };
  for (const row of listRows(slots.jobs) ?? []) addJob(row);
  for (const row of listRows(slots.boards) ?? []) addBoard(row);
  for (const [k, slot] of Object.entries(slots)) {
    if (!slot?.ok || !isRecord(slot.value)) continue;
    if (k.startsWith("job:")) addJob(slot.value);
    else if (k.startsWith("board:")) addBoard(slot.value);
  }
  return known;
}

function bulkTargetOutcome(
  action: string,
  state: string,
  fallbackBefore: string,
  targetState: string,
): { effect: string; noOp: boolean; noOpKind: string } {
  if (action === "hide" && state === "Hidden") {
    return { effect: "Already hidden · no change", noOp: true, noOpKind: "already hidden" };
  }
  if (action === "restore" && (state === "Live" || state === "Quarantined")) {
    return state === "Quarantined"
      ? { effect: "Not hidden · no change", noOp: true, noOpKind: "not hidden" }
      : { effect: "Already live · no change", noOp: true, noOpKind: "already live" };
  }
  if (action === "quarantine" && state === "Quarantined") {
    return { effect: "Already quarantined · no change", noOp: true, noOpKind: "already quarantined" };
  }
  if (action === "release" && (state === "Active" || state === "Disabled")) {
    return state === "Disabled"
      ? { effect: "Not quarantined · no change", noOp: true, noOpKind: "not quarantined" }
      : { effect: "Already active · no change", noOp: true, noOpKind: "already active" };
  }
  return { effect: `${state || fallbackBefore} → ${targetState}`, noOp: false, noOpKind: "" };
}

function renderBulkSection(query: URLSearchParams, slots: Record<string, Slot> = {}): string {
  const preTargets = query.get("targets") ?? "";
  const preAction = query.get("action") ?? "hide";
  const known = buildBulkKnownMap(slots);
  const acts = [
    ["hide", "Hide jobs"],
    ["restore", "Restore hidden jobs"],
    ["quarantine", "Quarantine boards"],
    ["release", "Release boards"],
  ].map(([val, label]) => `<label class="adm-check"><input type="radio" name="action" value="${val}"${preAction === val ? " checked" : ""}><span>${label}</span></label>`).join("");

  const rawLines = preTargets.split(/[\s,]+/).map((s) => s.trim()).filter(Boolean);
  const seen = new Set<string>();
  const validIds: string[] = [];
  let dupCount = 0;
  let badCount = 0;
  for (const line of rawLines) {
    const m = /(?:^|\/)(\d+)(?:[/?#].*)?$/.exec(line);
    const tid = m?.[1];
    if (!tid) { badCount++; continue; }
    if (seen.has(tid)) { dupCount++; continue; }
    seen.add(tid);
    validIds.push(tid);
  }
  const isBoardAction = preAction === "quarantine" || preAction === "release";
  const targetState = preAction === "hide" ? "Hidden" : preAction === "restore" ? "Live" : preAction === "quarantine" ? "Quarantined" : "Active";
  const fallbackBefore = preAction === "hide" ? "Live" : preAction === "restore" ? "Hidden" : preAction === "quarantine" ? "Active" : "Quarantined";
  let noOpCount = 0;
  let remainingNoOp = 0;
  const noOpKinds = new Set<string>();
  const previewRows: string[] = [];
  validIds.forEach((tid, idx) => {
    const entry = known[`${isBoardAction ? "board" : "job"}:${tid}`];
    const outcome = bulkTargetOutcome(preAction, entry?.state ?? "", fallbackBefore, targetState);
    if (outcome.noOp) {
      noOpCount++;
      noOpKinds.add(outcome.noOpKind);
      if (idx >= 10) remainingNoOp++;
    }
    if (idx < 10) {
      const left = entry?.label ?? `${isBoardAction ? "Board" : "Job"} #${tid}`;
      previewRows.push(`<div style="display:flex;flex-wrap:wrap;justify-content:space-between;gap:6px 12px;padding:11px 14px;${idx > 0 ? "border-top:1px solid var(--line);" : ""}font-size:14px"><span>${esc(left)}</span><span class="adm-mono" style="font-size:12px;color:var(--muted)">${esc(outcome.effect)}</span></div>`);
    }
  });
  const changeCount = validIds.length - noOpCount;
  const remaining = validIds.length > 10 ? validIds.length - 10 : 0;
  const remainingChanged = remaining - remainingNoOp;
  const moreLine = remaining > 0
    ? `<div style="padding:11px 14px;border-top:1px solid var(--line);color:var(--muted);font-size:13px">${remaining} more queued targets${remainingNoOp > 0 ? (remainingChanged === 0 ? " (no change)" : ` (${remainingChanged} will change, ${remainingNoOp} no change)`) : ""}</div>`
    : "";
  const initialPreview = validIds.length > 0
    ? `${previewRows.join("")}${moreLine}`
    : `<div style="padding:12px 14px;color:var(--muted)">Paste links or ids on the left to preview the request.</div>`;
  const submitLabel = validIds.length === 0
    ? "Send changes for approval"
    : changeCount === 0
      ? "Send request (no changes)"
      : `Send ${changeCount} ${changeCount === 1 ? "change" : "changes"} for approval`;
  const noOpPhrase = noOpKinds.size === 1 ? [...noOpKinds][0]! : "no change";
  const summaryHint = validIds.length > 0 && noOpCount > 0
    ? `${changeCount} will change · ${noOpCount} ${noOpPhrase}. The owner sees this exact list in Approvals.`
    : "The owner sees this exact list in Approvals.";

  return `<p class="adm-eb">CATALOG</p>
    <h1 class="adm-h1">Bulk changes</h1>
    <p class="adm-lead">Change up to 500 jobs or boards at once. You see what will be queued first; the owner approves before anything runs.</p>
    <form id="bulk-form" class="adm-split" data-admin-write data-method="POST" action="/api/admin/catalog/bulk" data-confirm="Send these changes to Approvals for owner review?" data-bulk-known="${esc(JSON.stringify(known))}">
      <section class="adm-card adm-split-form" style="padding:22px">
        <div data-form-alert class="adm-alert err" role="alert" hidden></div>
        <fieldset style="border:0;padding:0;margin:0"><legend class="adm-h2" style="font-size:15px;margin-bottom:6px">1 · What to do</legend>${acts}</fieldset>
        <label class="adm-fl" for="bk-list" style="font-size:15px;margin-top:18px">2 · Which jobs or boards</label>
        <textarea id="bk-list" class="adm-fld adm-mono" style="min-height:120px;font-size:13px" name="targets" required maxlength="20000" placeholder="Paste job URLs or numeric ids, one per line" data-bulk-input>${esc(preTargets)}</textarea>
        <p class="adm-hint">One link or numeric id per line, or <a href="/admin/sections/jobs" data-admin-section="jobs">pick rows in Jobs</a>.</p>
        ${reasonControl("bk")}
      </section>
      <section class="adm-card adm-split-main" style="padding:24px">
        <h2 class="adm-h2">3 · Check before sending</h2>
        <div class="adm-tiles-3" style="margin:16px 0">
          <div class="adm-subcard"><p class="adm-lbl">Valid targets</p><p class="adm-num sm" data-bulk-valid>${validIds.length}</p></div>
          <div class="adm-subcard"><p class="adm-lbl">Duplicates skipped</p><p class="adm-num sm" style="color:var(--muted)" data-bulk-dup>${dupCount}</p></div>
          <div class="adm-subcard"><p class="adm-lbl">Unrecognized</p><p class="adm-num sm adm-card-warn-num" data-bulk-bad>${badCount}</p></div>
        </div>
        <div style="border:1px solid var(--line);border-radius:12px;overflow:hidden;font-size:14px" data-bulk-preview>
          ${initialPreview}
        </div>
        <button type="submit" class="adm-btn pri" style="margin-top:18px" data-bulk-submit>${esc(submitLabel)}</button>
        <p class="adm-hint" style="margin-top:8px" data-bulk-summary>${esc(summaryHint)}</p>
      </section>
    </form>`;
}

function runFailureCount(run: Record<string, unknown> | undefined): number {
  if (!run) return 0;
  const listCount = Array.isArray(run.failures) ? run.failures.length : 0;
  const boardCount = recordRows(run.boards).filter((b) => b.outcome === "failed").length;
  const recorded = numVal(run.boardsFailed);
  return Math.max(recorded ?? 0, listCount, boardCount);
}

function runOkCount(run: Record<string, unknown> | undefined, summaryTotal = 0): number | null {
  if (!run) return null;
  const failN = runFailureCount(run);
  if (summaryTotal > 0) return Math.max(0, summaryTotal - failN);
  const directOk = numVal(run.boardsOk);
  if (directOk !== null) return directOk;
  const boards = recordRows(run.boards);
  return boards.length > 0 ? boards.filter((b) => b.outcome !== "failed").length : null;
}

function unrecordedFailureMessage(run: Record<string, unknown>, count: number): string {
  const label = when(run.startedAt);
  const prefix = label !== "—" ? `The ${label} run` : `Run #${ident(run.id) ?? "—"}`;
  return `${prefix} had ${count} ${count === 1 ? "failed board" : "failed boards"}; this crawler version didn't record which ${count === 1 ? "one" : "ones"}.`;
}

function renderRunDetail(runSlot: Slot | undefined, runId: string): string {
  if (!runSlot?.ok || !isRecord(runSlot.value)) {
    return `<p class="adm-eb"><a href="/admin/sections/runs" data-admin-section="runs">PROGRESS AND RUNS</a> / RUN ${esc(runId)}</p><h1 class="adm-h1">Run ${esc(runId)}</h1>${degradedBlock(`Run ${runId}`, "runs")}`;
  }
  const run = runSlot.value;
  const pub = isRecord(run.published) ? run.published : {};
  const nw = numVal(pub.new) ?? 0;
  const upd = numVal(pub.updated) ?? 0;
  const cls = numVal(pub.closed) ?? 0;
  const boards = recordRows(run.boards);
  const failuresMeta = recordRows(run.failures);
  const failByName = new Map<string, string>();
  for (const f of failuresMeta) {
    const id = ident(f.boardId);
    const name = clip(f.boardName, 160);
    if (id && name) failByName.set(name.toLowerCase(), id);
  }
  const failedBoards = boards.filter((b) => b.outcome === "failed");
  const failCount = runFailureCount(run);
  const okBoards = runOkCount(run) ?? 0;
  const dur = durationLabel(run.startedAt, run.finishedAt);

  const failRows = failedBoards.map((b) => {
    const label = `${String(b.company ?? "")} ${String(b.board ?? "")}`.trim().toLowerCase();
    const bid = failByName.get(label) ?? "";
    const retryCell = bid
      ? `<a class="adm-rowbtn" href="/admin/sections/requests?boardId=${esc(bid)}" data-admin-section="requests" data-admin-query="boardId=${esc(bid)}">Retry</a>`
      : `<a class="adm-rowbtn" href="/admin/sections/requests" data-admin-section="requests">Retry</a>`;
    return `<tr>
      <td><strong style="font-weight:500">${cell(b.company || b.board)}</strong><span class="adm-hint" style="display:block">${cell(b.platform)}</span></td>
      <td style="max-width:420px">${esc(noteText(b.reason) || "No error text recorded.")}</td>
      <td class="adm-table-actions">${retryCell}</td>
    </tr>`;
  }).join("");
  const emptyFailRow = failCount > 0
    ? `<tr><td colspan="3" style="color:var(--muted)">${esc(unrecordedFailureMessage(run, failCount))}</td></tr>`
    : '<tr><td colspan="3" style="color:var(--muted)">No failed boards in this run.</td></tr>';

  return `<p class="adm-eb"><a href="/admin/sections/runs" data-admin-section="runs">PROGRESS AND RUNS</a> / RUN ${esc(runId)}</p>
    <h1 class="adm-h1">Run ${esc(runId)} · ${esc(when(run.startedAt))}</h1>
    <p class="adm-lead">Finished ${esc(when(run.finishedAt))}${dur !== "—" ? ` after ${dur}` : ""}. Status: ${cell(run.status)}.</p>
    <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,140px),1fr));gap:12px;margin-bottom:24px">
      <div class="adm-subcard"><p class="adm-lbl">Boards OK</p><p class="adm-num sm">${okBoards}</p></div>
      <div class="adm-subcard"><p class="adm-lbl">Failed</p><p class="adm-num sm${failCount > 0 ? " adm-card-warn-num" : ""}">${failCount}</p></div>
      <div class="adm-subcard"><p class="adm-lbl">New jobs</p><p class="adm-num sm adm-card-ok-num">+${nw}</p></div>
      <div class="adm-subcard"><p class="adm-lbl">Updated</p><p class="adm-num sm">${upd}</p></div>
      <div class="adm-subcard"><p class="adm-lbl">Closed</p><p class="adm-num sm" style="color:var(--muted)">${cls}</p></div>
      <div class="adm-subcard"><p class="adm-lbl">Took</p><p class="adm-num sm">${esc(dur)}</p></div>
    </div>
    <div class="adm-tabs" role="tablist" aria-label="Run details">
      <button type="button" role="tab" aria-selected="true" class="adm-tab">Failed boards · ${failCount}</button>
      <a role="tab" aria-selected="false" class="adm-tab" href="/admin/sections/changes?run=${esc(runId)}&tab=new" data-admin-section="changes" data-admin-query="run=${esc(runId)}&tab=new">New · ${nw}</a>
      <a role="tab" aria-selected="false" class="adm-tab" href="/admin/sections/changes?run=${esc(runId)}&tab=updated" data-admin-section="changes" data-admin-query="run=${esc(runId)}&tab=updated">Updated · ${upd}</a>
      <a role="tab" aria-selected="false" class="adm-tab" href="/admin/sections/changes?run=${esc(runId)}&tab=closed" data-admin-section="changes" data-admin-query="run=${esc(runId)}&tab=closed">Closed · ${cls}</a>
    </div>
    <div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">BOARD</th><th scope="col">WHAT WENT WRONG</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
      <tbody>${failRows || emptyFailRow}</tbody>
    </table></div>
    <p class="adm-hint" style="margin-top:12px">A failed board never removes its jobs. Jobs close only when a good run no longer lists them.</p>`;
}

function renderRunsSection(statusSlot: Slot | undefined, runsSlot: Slot | undefined, summary: AdminSummary | null, session: AdminSession, query: URLSearchParams, runDetail: Slot | undefined, now: number): string {
  const requestedRun = ident(query.get("run"));
  if (requestedRun) return renderRunDetail(runDetail, requestedRun);

  const st = readCrawlStatus(statusSlot);
  const runs = listRows(runsSlot);
  const running = st?.running === true;
  const paused = st?.paused === true;
  const scheduleLine = summary?.crawlScheduleIst && summary.crawlScheduleIst.length > 0
    ? `Crawls run at ${summary.crawlScheduleIst.join(", ")} IST on the crawl server. `
    : "The crawler runs on schedule on the crawl server. ";
  const next = nextScheduledCrawlIst(summary?.crawlScheduleIst, now);
  const stateHeading = running && st
    ? runningLabel(st)
    : paused
      ? "Paused · scheduled crawls are off"
      : next
        ? `Idle · next crawl at ${next} IST`
        : "Idle";
  const finished = instant(st && "lastFinishedAt" in st ? st.lastFinishedAt : st?.updatedAt);
  const saved = numVal(st?.boardsDone);
  const lastEnd = finished && saved !== null
    ? `Last finished run · ${COUNTS.format(saved)} ${saved === 1 ? "board" : "boards"} · ${when(finished)}`
    : "";

  const tableRows = (runs ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const pub = isRecord(item.published) ? item.published : {};
    const nw = numVal(pub.new) ?? 0;
    const upd = numVal(pub.updated) ?? 0;
    const cls = numVal(pub.closed) ?? 0;
    const fails = runFailureCount(item);
    return `<tr>
      <td><a href="/admin/sections/runs?run=${esc(id)}" data-admin-section="runs" data-admin-query="run=${esc(id)}" class="adm-mono">#${esc(id)}</a></td>
      <td>${esc(when(item.startedAt))}</td>
      <td class="adm-mono"><span class="adm-cell-label">Took</span>${esc(durationLabel(item.startedAt, item.finishedAt))}</td>
      <td class="adm-mono${fails > 0 ? " adm-card-warn-num" : ""}" style="${fails > 0 ? "font-weight:600" : "color:var(--muted)"}"><span class="adm-cell-label">Failed</span>${fails}</td>
      <td class="adm-mono adm-card-ok-num"><span class="adm-cell-label">New</span>+${COUNTS.format(nw)}</td>
      <td class="adm-mono"><span class="adm-cell-label">Updated</span>${COUNTS.format(upd)}</td>
      <td class="adm-mono" style="color:var(--muted)"><span class="adm-cell-label">Closed</span>${COUNTS.format(cls)}</td>
      <td>${stateChip(item.status)}</td>
    </tr>`;
  }).join("");

  return `<p class="adm-eb">CRAWL</p>
    <h1 class="adm-h1">Progress and runs</h1>
    <p class="adm-lead">${esc(scheduleLine)}Requests you make here wait for the crawler to pick them up.</p>
    ${st === null ? `<div style="margin-bottom:28px">${degradedBlock("Live crawl status", "runs")}</div>` : `<section class="adm-card" style="display:flex;flex-wrap:wrap;gap:20px;align-items:center;justify-content:space-between;padding:22px 24px;margin-bottom:28px">
      <div>
        <p class="adm-h2">${esc(stateHeading)}</p>
        <p class="adm-lbl" style="margin-top:4px">${paused ? "Scheduled crawls are paused" : "Scheduled crawls are on"}</p>
        ${lastEnd ? `<p class="adm-lbl" style="margin-top:12px">${esc(lastEnd)}</p>` : ""}
      </div>
      <div class="adm-actions" style="margin-top:0">
        ${allowed(session, "crawl.retry") ? '<a class="adm-btn" href="/admin/sections/requests" data-admin-section="requests">Retry one board</a>' : ""}
        ${allowed(session, "crawl.stop") ? (running ? '<a class="adm-btn" href="/admin/sections/requests?type=graceful_stop" data-admin-section="requests" data-admin-query="type=graceful_stop">Stop gracefully</a>' : '<button type="button" class="adm-btn" disabled>Stop gracefully</button>') : ""}
        ${allowed(session, "controls.write") ? `<a class="adm-btn" href="/admin/sections/controls" data-admin-section="controls">${paused ? "Resume scheduled crawls" : "Pause scheduled crawls"}</a>` : ""}
      </div>
    </section>`}
    <div style="display:flex;justify-content:space-between;align-items:baseline;gap:12px;margin-bottom:12px"><h2 class="adm-h2">Recent runs</h2><span class="adm-hint">Times in IST</span></div>
    ${runs === null ? degradedBlock("Crawl runs", "runs") : `<div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">RUN</th><th scope="col">STARTED</th><th scope="col">TOOK</th><th scope="col">FAILED</th><th scope="col">NEW</th><th scope="col">UPDATED</th><th scope="col">CLOSED</th><th scope="col">STATUS</th></tr></thead>
      <tbody>${tableRows || '<tr><td colspan="8" style="color:var(--muted)">No crawl runs recorded yet.</td></tr>'}</tbody>
    </table></div>
    <p class="adm-hint" style="margin-top:12px">Open a run to see each failed board, its error and a Retry button. Retries: 3 per board per day.</p>
    ${pager("runs", runsSlot?.value, query)}`}`;
}

function renderFailuresSection(runsSlot: Slot | undefined, session: AdminSession): string {
  const runs = (listRows(runsSlot) ?? []).slice(0, 6);
  const byBoard = new Map<string, { boardId: string; boardName: string; reason: string; dots: boolean[]; count: number }>();
  const chronological = [...runs].reverse();
  const unrecordedRuns: Array<{ id: string; message: string; count: number }> = [];
  const unrecordedIdx = new Set<number>();
  for (let i = 0; i < chronological.length; i++) {
    const run = chronological[i]!;
    const fails = recordRows(run.failures);
    const totalFail = runFailureCount(run);
    if (fails.length === 0 && totalFail > 0) {
      unrecordedIdx.add(i);
      unrecordedRuns.push({
        id: ident(run.id) ?? "",
        message: unrecordedFailureMessage(run, totalFail),
        count: totalFail,
      });
    }
    for (const f of fails) {
      const id = ident(f.boardId) ?? "";
      const name = clip(f.boardName, 160) ?? (id ? `Board #${id}` : "Unknown board");
      const key = id || name;
      let entry = byBoard.get(key);
      if (!entry) {
        entry = { boardId: id, boardName: name, reason: noteText(f.reason) || "Timed out or failed", dots: chronological.map(() => false), count: 0 };
        byBoard.set(key, entry);
      }
      entry.dots[i] = true;
      entry.count++;
      entry.reason = noteText(f.reason) || entry.reason;
    }
  }
  const sorted = [...byBoard.values()].sort((a, b) => b.count - a.count);
  const rowsHtml = sorted.map((b) => `<tr>
    <td style="font-weight:500">${esc(b.boardName)}</td>
    <td><div class="adm-run-dots">${b.dots.map((failed, i) => failed ? '<span class="adm-run-dot bad" title="Failed"></span>' : unrecordedIdx.has(i) ? '<span class="adm-run-dot" title="Per-board details not recorded"></span>' : '<span class="adm-run-dot ok" title="OK"></span>').join("")}</div></td>
    <td style="max-width:360px;color:var(--muted)">${esc(b.reason)}</td>
    <td class="adm-table-actions">
      ${allowed(session, "crawl.retry") && b.boardId ? `<a class="adm-rowbtn" href="/admin/sections/requests?boardId=${esc(b.boardId)}" data-admin-section="requests" data-admin-query="boardId=${esc(b.boardId)}">Retry</a>` : ""}
      ${allowed(session, "catalog.boards.quarantine") && b.boardId ? `<a class="adm-rowbtn" href="/admin/sections/quarantine?id=${esc(b.boardId)}" data-admin-section="quarantine" data-admin-query="id=${esc(b.boardId)}">Quarantine</a>` : ""}
    </td>
  </tr>`).join("");

  const totalUnrecorded = unrecordedRuns.reduce((sum, item) => sum + item.count, 0);
  const unrecordedItemsHtml = [...unrecordedRuns].reverse().map((item) => {
    const link = item.id ? ` <a href="/admin/sections/runs?run=${esc(item.id)}" data-admin-section="runs" data-admin-query="run=${esc(item.id)}">Open run #${esc(item.id)} →</a>` : "";
    return `<li style="margin-top:6px">${esc(item.message)}${link}</li>`;
  }).join("");
  const unrecordedCard = `<section class="adm-card warn-card">
    <div style="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:center;gap:8px">
      <h2 class="adm-h2">Per-board failure details unavailable</h2>
      <span class="adm-chip warn">${totalUnrecorded} ${totalUnrecorded === 1 ? "failure" : "failures"}</span>
    </div>
    <ul style="margin:10px 0 0;padding-left:18px;color:var(--muted);font-size:14px;line-height:1.5">${unrecordedItemsHtml}</ul>
    <p class="adm-actions"><a class="adm-btn" href="/admin/sections/runs" data-admin-section="runs">View all runs</a></p>
  </section>`;
  const unrecordedNotice = unrecordedRuns.length > 0
    ? `<div class="adm-alert warn" role="status"><ul style="margin:0;padding-left:18px;line-height:1.5">${unrecordedItemsHtml}</ul></div>`
    : "";

  return `<p class="adm-eb">CRAWL</p>
    <h1 class="adm-h1">Board failures</h1>
    <p class="adm-lead">Boards that failed in any of the last ${Math.max(1, runs.length)} runs, worst first. One bad run is normal; a board failing again and again needs a look.</p>
    ${runsSlot === undefined || !runsSlot.ok ? degradedBlock("Board failures", "failures") : sorted.length === 0 ? (unrecordedRuns.length > 0 ? unrecordedCard : emptyCard("No recent board failures", "All boards in recent crawl runs finished cleanly.", "Zero failures")) : `${unrecordedNotice}<div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">BOARD</th><th scope="col">LAST ${runs.length} RUNS</th><th scope="col">LAST ERROR</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
      <tbody>${rowsHtml}</tbody>
    </table></div>
    <p class="adm-hint" style="margin-top:12px">Orange = failed in that run, green = OK, oldest on the left. Retries: 3 per board per day, 10 waiting at most.</p>`}`;
}

function renderChangesSection(runsSlot: Slot | undefined, runDetail: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const runs = listRows(runsSlot);
  const selectedId = ident(query.get("run")) ?? (runs && runs[0] ? ident(runs[0].id) : null);
  const activeRun = runDetail?.ok && isRecord(runDetail.value) ? runDetail.value : (runs ?? []).find((r) => ident(r.id) === selectedId) ?? null;
  const tab = query.get("tab") === "updated" ? "updated" : query.get("tab") === "closed" ? "closed" : "new";

  const pub = activeRun && isRecord(activeRun.published) ? activeRun.published : {};
  const nw = numVal(pub.new) ?? 0;
  const upd = numVal(pub.updated) ?? 0;
  const cls = numVal(pub.closed) ?? 0;
  const boards = recordRows(activeRun?.boards).filter((b) => {
    const val = tab === "new" ? numVal(b.jobsNew) : tab === "updated" ? numVal(b.jobsUpdated) : numVal(b.jobsClosed);
    return (val ?? 0) > 0;
  });

  const optionsHtml = (runs ?? []).map((r) => {
    const id = ident(r.id) ?? "";
    return `<option value="${esc(id)}"${selectedId === id ? " selected" : ""}>Run #${esc(id)} · ${esc(when(r.startedAt))}</option>`;
  }).join("");

  const tabsHtml = ([["new", `New · ${nw}`], ["updated", `Updated · ${upd}`], ["closed", `Closed · ${cls}`]] as const).map(([k, l]) => {
    const sel = tab === k;
    const qs = `run=${encodeURIComponent(selectedId ?? "")}&tab=${k}`;
    return `<a role="tab" aria-selected="${sel ? "true" : "false"}" class="adm-tab" href="${sectionHref("changes", qs)}" data-admin-section="changes" data-admin-query="${esc(qs)}">${esc(l)}</a>`;
  }).join("");

  const boardRows = boards.map((b) => {
    const count = tab === "new" ? numVal(b.jobsNew) : tab === "updated" ? numVal(b.jobsUpdated) : numVal(b.jobsClosed);
    return `<tr><td style="font-weight:500">${cell(b.company || b.board)}</td><td style="color:var(--muted)">${cell(b.platform)}</td><td class="adm-mono">${count ?? 0}</td></tr>`;
  }).join("");

  return `<p class="adm-eb">CRAWL</p>
    <h1 class="adm-h1">Published changes</h1>
    <p class="adm-lead">What each run changed on the site: jobs that appeared, changed, or closed. Per-run individual job rows are not stored.</p>
    ${runs === null ? degradedBlock("Published changes", "changes") : `<div class="adm-filters" style="align-items:center">
      <form class="adm-filters" style="margin:0" data-admin-filter data-admin-section="changes">
        <div class="adm-filter-item"><label class="adm-fl-sm" for="ch-run">Run</label><select id="ch-run" class="adm-fld" name="run">${optionsHtml || '<option value="">No runs</option>'}</select></div>
        <input type="hidden" name="tab" value="${esc(tab)}">
        <button type="submit" class="adm-btn">Load run</button>
      </form>
      <div class="adm-tabs" style="margin:0" role="tablist" aria-label="Change type">${tabsHtml}</div>
    </div>
    <div class="adm-table-wrap"><table class="adm-table">
      <thead><tr><th scope="col">COMPANY / BOARD</th><th scope="col">HIRING SYSTEM</th><th scope="col">${tab === "new" ? "NEW" : tab === "updated" ? "UPDATED" : "CLOSED"}</th></tr></thead>
      <tbody>${boardRows || `<tr><td colspan="3" style="color:var(--muted)">Totals for Run #${esc(selectedId ?? "—")}: ${nw} new · ${upd} updated · ${cls} closed.</td></tr>`}</tbody>
    </table></div>
    ${allowed(session, "catalog.read") ? `<p style="margin-top:14px"><a class="adm-btn" href="/admin/sections/jobs" data-admin-section="jobs">Browse published jobs</a></p>` : ""}`}`;
}

function renderRequestsSection(slot: Slot | undefined, runsSlot: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const rows = listRows(slot);
  const runs = listRows(runsSlot) ?? [];
  const preBoardId = ident(query.get("boardId")) ?? "";
  const preType = query.get("type") === "graceful_stop" ? "graceful_stop" : "retry_board";

  const seenBoards = new Map<string, string>();
  for (const r of runs) {
    for (const f of recordRows(r.failures)) {
      const id = ident(f.boardId);
      const name = clip(f.boardName, 160);
      if (id && !seenBoards.has(id)) seenBoards.set(id, `${name ?? `Board #${id}`} (failed in run #${ident(r.id) ?? ""})`);
    }
  }
  if (preBoardId && !seenBoards.has(preBoardId)) seenBoards.set(preBoardId, `Board #${preBoardId}`);

  const tableRows = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const status = String(item.status ?? "");
    const what = item.type === "graceful_stop"
      ? "Stop crawl gracefully"
      : `Retry board #${esc(ident(item.boardId) ?? "—")}`;
    return `<tr>
      <td style="font-weight:500">${what}</td>
      <td class="adm-mono" style="color:var(--muted)">${esc(when(item.at))}</td>
      <td>${stateChip(status)}</td>
      <td class="adm-table-actions">${status === "queued" && allowed(session, "crawl.cancel") ? `<button type="button" class="adm-rowbtn" data-req-cancel-pick="${esc(id)}">Cancel</button>` : ""}</td>
    </tr>`;
  }).join("");

  const cancelPanel = allowed(session, "crawl.cancel") ? changeForm({
    id: "crawl-cancel-form",
    action: "/api/admin/crawl/requests/{id}/cancel",
    confirm: "Cancel this queued crawl request?",
    submit: "Cancel request",
    hidden: true,
    cancelAttr: 'data-close-form="crawl-cancel-form"',
    heading: "Cancel queued request",
    fields: `<input type="hidden" name="id" data-path="1" value="">`,
  }) : "";

  const newReqForm = allowed(session, "crawl.retry") || allowed(session, "crawl.stop") ? changeForm({
    id: "crawl-request-form",
    action: "/api/admin/crawl/requests",
    submit: "Send to the crawler",
    heading: "New request",
    fields: `<fieldset style="border:0;padding:0;margin:10px 0 0"><legend class="adm-sr">Request type</legend>
        ${allowed(session, "crawl.retry") ? `<label class="adm-check"><input type="radio" name="type" value="retry_board"${preType === "retry_board" ? " checked" : ""} data-crawl-req-type>Retry one board</label>` : ""}
        ${allowed(session, "crawl.stop") ? `<label class="adm-check"><input type="radio" name="type" value="graceful_stop"${preType === "graceful_stop" ? " checked" : ""} data-crawl-req-type>Stop the running crawl gracefully</label>` : ""}
      </fieldset>
      <div data-crawl-board-wrap${preType === "graceful_stop" ? " hidden" : ""}>
        ${seenBoards.size > 0 ? `<label class="adm-fl" for="rq-board-pick">Recent failed boards</label><select id="rq-board-pick" class="adm-fld" data-crawl-board-pick><option value="">Enter board id below…</option>${[...seenBoards.entries()].map(([bid, label]) => `<option value="${esc(bid)}"${bid === preBoardId ? " selected" : ""}>${esc(label)}</option>`).join("")}</select>` : ""}
        <label class="adm-fl" for="rq-board-id">Board id</label>
        <input id="rq-board-id" class="adm-fld adm-mono" name="boardId" maxlength="40" inputmode="numeric" value="${esc(preBoardId)}" data-optional="1" placeholder="Numeric board id">
      </div>`,
  }) : "";

  return `<p class="adm-eb">CRAWL</p>
    <h1 class="adm-h1">Control requests</h1>
    <p class="adm-lead">Ask the crawler to retry a board or stop gracefully. The crawler picks requests up itself; the website never reaches the crawl server. Unclaimed requests expire after 2 hours.</p>
    <div class="adm-split">
      <section class="adm-split-main">
        ${rows === null ? degradedBlock("Control requests", "requests") : `<div class="adm-table-wrap"><table class="adm-table">
          <thead><tr><th scope="col">REQUEST</th><th scope="col">ASKED</th><th scope="col">STATUS</th><th scope="col"><span class="adm-sr">Actions</span></th></tr></thead>
          <tbody>${tableRows || '<tr><td colspan="4" style="color:var(--muted)">No control requests yet.</td></tr>'}</tbody>
        </table></div>
        <p class="adm-hint" style="margin-top:12px">Limits: 3 counted retries per board per Asia/Kolkata day, 10 queued requests in total. A retry is refused for a minute after hitting a limit, or while scheduled crawls are paused.</p>
        <div style="margin-top:16px">${cancelPanel}</div>`}
      </section>
      <aside class="adm-split-side" aria-label="New request">${newReqForm}</aside>
    </div>`;
}

function renderSection(id: string, slots: Record<string, Slot>, session: AdminSession, query: URLSearchParams, summary: AdminSummary | null, now: number): string {
  if (id === "dashboard") return dashboardHtml(slots.overview, slots.summary, slots.runs, slots.audit, slots.status, now);
  if (id === "staff") return renderStaffSection(slots.list);
  if (id === "audit") return renderAuditSection(slots.list, query);
  if (id === "approvals") return renderApprovalsSection(slots.list, slots.detail, session, query);
  if (id === "profiles") return renderProfilesSection(slots.list, slots.detail, query);
  if (id === "controls") return renderControlsSection(slots.list, slots.audit, summary);
  if (id === "settings") return renderSettingsSection(slots.list);
  if (id === "announcements") return renderAnnouncementsSection(slots.list, session);
  if (id === "sessions") return renderSessionsSection(slots.list);
  if (id === "backup-codes") return renderBackupSection();
  if (id === "lookup") return renderLookupSection(slots.account, slots.events, session, query);
  if (id === "pilot") return renderPilotSection(slots.list);
  if (id === "privacy") return renderPrivacySection(slots.list, session, query);
  if (id === "jobs") return renderJobsSection(slots.list, slots.detail, session, query);
  if (id === "boards") return renderBoardsSection(slots.list, slots.detail, session, query);
  if (id === "reports") return renderReportsSection(slots.list, slots.detail, query);
  if (id === "quarantine") return renderQuarantineSection(slots.list, session, query);
  if (id === "staged") return renderStagedSection(slots.list);
  if (id === "bulk") return renderBulkSection(query, slots);
  if (id === "runs") return renderRunsSection(slots.status, slots.list, summary, session, query, slots.detail, now);
  if (id === "failures") return renderFailuresSection(slots.list, session);
  if (id === "changes") return renderChangesSection(slots.list, slots.detail, session, query);
  if (id === "requests") return renderRequestsSection(slots.list, slots.runs, session, query);
  return degradedBlock("This section", "dashboard");
}

function withQuery(path: string, query: URLSearchParams, keys: readonly string[]): string {
  const params = new URLSearchParams();
  for (const key of keys) {
    const value = query.get(key);
    if (value) params.set(key, value);
  }
  const search = params.toString();
  const built = search === "" ? path : `${path}?${search}`;
  return adminGetAllowed(built) ? built : path;
}

async function take(response: Response | null): Promise<{ status: number; value: unknown }> {
  if (response === null) return { status: 0, value: null };
  let text = "";
  try {
    text = await response.text();
  } catch {
    return { status: response.status, value: null };
  }
  if (text.length > 500_000) return { status: response.status, value: null };
  if (!response.ok) {
    try {
      const parsed: unknown = JSON.parse(text);
      if (isRecord(parsed) && typeof parsed.code === "string") return { status: response.status, value: { code: parsed.code.slice(0, 80) } };
    } catch { /* ignore */ }
    return { status: response.status, value: null };
  }
  try {
    return { status: response.status, value: JSON.parse(text) as unknown };
  } catch {
    return { status: response.status, value: null };
  }
}

async function readJson(read: AdminRead, path: string): Promise<Slot> {
  if (!adminGetAllowed(path)) return { ok: false, value: null };
  const got = await take(await read(path));
  return { ok: got.status >= 200 && got.status < 300 && got.value !== null, status: got.status, value: got.value };
}

async function loadSlots(id: string, query: URLSearchParams, read: AdminRead): Promise<Record<string, Slot>> {
  const slots: Record<string, Slot> = {};
  const reads: { name: string; path: string }[] = [{ name: "summary", path: "/api/admin/summary" }];
  const detailId = ident(query.get("id"));
  const jobParam = ident(query.get("job"));
  const runParam = ident(query.get("run"));

  if (id === "dashboard") {
    reads.push({ name: "overview", path: "/api/admin/overview" });
    reads.push({ name: "runs", path: "/api/admin/crawl/runs" });
    reads.push({ name: "audit", path: "/api/admin/audit" });
    reads.push({ name: "status", path: "/api/admin/crawl/status" });
  } else if (id === "staff") reads.push({ name: "list", path: "/api/admin/staff" });
  else if (id === "audit") reads.push({ name: "list", path: withQuery("/api/admin/audit", query, ["actor", "action", "target", "from", "to", "cursor"]) });
  else if (id === "approvals") {
    const q = new URLSearchParams(query);
    if (!q.has("status")) q.set("status", "pending");
    reads.push({ name: "list", path: withQuery("/api/admin/approvals", q, ["status", "cursor"]) });
    if (detailId) reads.push({ name: "detail", path: `/api/admin/approvals/${detailId}` });
  } else if (id === "profiles") {
    reads.push({ name: "list", path: withQuery("/api/admin/profiles", query, ["q", "cursor"]) });
    const rawReason = clip(query.get("reason"), 220);
    if (detailId && isValidProfileReason(rawReason)) {
      reads.push({ name: "detail", path: `/api/admin/profiles/${detailId}?reason=${encodeURIComponent(rawReason!.trim())}` });
    }
  } else if (id === "controls") {
    reads.push({ name: "list", path: "/api/admin/controls" });
    reads.push({ name: "audit", path: "/api/admin/audit?action=controls.write" });
  } else if (id === "settings") reads.push({ name: "list", path: "/api/admin/settings" });
  else if (id === "announcements") reads.push({ name: "list", path: "/api/admin/announcements" });
  else if (id === "sessions") reads.push({ name: "list", path: "/api/admin/sessions" });
  else if (id === "pilot") reads.push({ name: "list", path: "/api/admin/invites" });
  else if (id === "privacy") reads.push({ name: "list", path: "/api/admin/privacy-requests" });
  else if (id === "jobs") {
    reads.push({ name: "list", path: withQuery("/api/admin/catalog/jobs", query, ["q", "company", "board", "state", "cursor"]) });
    if (query.get("panel") === "apply-link" && (jobParam || detailId)) {
      reads.push({ name: "detail", path: `/api/admin/catalog/jobs/${jobParam ?? detailId}` });
    } else if (detailId) {
      reads.push({ name: "detail", path: `/api/admin/catalog/jobs/${detailId}` });
    }
  } else if (id === "boards" || id === "quarantine") {
    const bq = new URLSearchParams(query);
    if (id === "quarantine" && !bq.get("state")) bq.set("state", "quarantined");
    reads.push({ name: "list", path: withQuery("/api/admin/catalog/boards", bq, ["state", "cursor"]) });
    if (detailId) reads.push({ name: "detail", path: `/api/admin/catalog/boards/${detailId}` });
  } else if (id === "reports") {
    const rq = new URLSearchParams(query);
    if (!rq.has("status")) rq.set("status", "open");
    reads.push({ name: "list", path: withQuery("/api/admin/catalog/reports", rq, ["status", "cursor"]) });
  } else if (id === "staged") reads.push({ name: "list", path: withQuery("/api/admin/catalog/staged-sources", query, ["cursor"]) });
  else if (id === "bulk") {
    reads.push({ name: "jobs", path: "/api/admin/catalog/jobs" });
    reads.push({ name: "boards", path: "/api/admin/catalog/boards" });
  } else if (id === "runs") {
    if (runParam) reads.push({ name: "detail", path: `/api/admin/crawl/runs/${runParam}` });
    else {
      reads.push({ name: "status", path: "/api/admin/crawl/status" });
      reads.push({ name: "list", path: withQuery("/api/admin/crawl/runs", query, ["cursor"]) });
    }
  } else if (id === "failures") reads.push({ name: "list", path: withQuery("/api/admin/crawl/runs", query, ["cursor"]) });
  else if (id === "changes") {
    reads.push({ name: "list", path: withQuery("/api/admin/crawl/runs", query, ["cursor"]) });
    if (runParam) reads.push({ name: "detail", path: `/api/admin/crawl/runs/${runParam}` });
  } else if (id === "requests") {
    reads.push({ name: "list", path: "/api/admin/crawl/requests" });
    reads.push({ name: "runs", path: "/api/admin/crawl/runs" });
  } else if (id === "lookup") {
    const lp = new URLSearchParams();
    const acctId = ident(query.get("id"), 40);
    const email = clip(query.get("email"), 320);
    if (acctId) lp.set("id", acctId);
    else if (email) lp.set("email", email);
    if ([...lp.keys()].length > 0) {
      const accountSlot = await readJson(read, `/api/admin/accounts/lookup?${lp.toString()}`);
      slots.account = accountSlot;
      if (accountSlot.ok && isRecord(accountSlot.value)) {
        const found = ident(accountSlot.value.accountId, 40);
        if (found) slots.events = await readJson(read, `/api/admin/accounts/${found}/email-events`);
      }
    }
  }

  await Promise.all(reads.map(async (entry) => { slots[entry.name] = await readJson(read, entry.path); }));

  // Auto-load first item detail when list returned rows and no explicit detail was requested yet.
  if (!slots.detail && !detailId && slots.list?.ok) {
    const rows = listRows(slots.list);
    const first = rows?.[0];
    if (first) {
      if (id === "jobs" && ident(first.id)) slots.detail = await readJson(read, `/api/admin/catalog/jobs/${ident(first.id)!}`);
      else if (id === "boards" && ident(first.id)) slots.detail = await readJson(read, `/api/admin/catalog/boards/${ident(first.id)!}`);
      else if (id === "approvals" && ident(first.id)) slots.detail = await readJson(read, `/api/admin/approvals/${ident(first.id)!}`);
      else if (id === "changes" && !runParam && ident(first.id)) slots.detail = await readJson(read, `/api/admin/crawl/runs/${ident(first.id)!}`);
    }
  }
  if (id === "reports" && slots.list?.ok) {
    const rows = listRows(slots.list);
    const picked = (detailId ? rows?.find((r) => ident(r.id) === detailId) : rows?.[0]) ?? null;
    const jid = picked ? ident(picked.jobId) : null;
    if (jid) slots.detail = await readJson(read, `/api/admin/catalog/jobs/${jid}`);
  }
  if (id === "bulk") {
    const preTargets = query.get("targets") ?? "";
    const preAction = query.get("action") ?? "hide";
    const isBoard = preAction === "quarantine" || preAction === "release";
    const kind = isBoard ? "board" : "job";
    const knownIds = new Set(
      (listRows(isBoard ? slots.boards : slots.jobs) ?? [])
        .map((r) => ident(r.id))
        .filter((v): v is string => v !== null),
    );
    const missing: string[] = [];
    for (const token of preTargets.split(/[\s,]+/)) {
      const m = /(?:^|\/)(\d+)(?:[/?#].*)?$/.exec(token.trim());
      const tid = m?.[1];
      if (tid && !knownIds.has(tid) && !missing.includes(tid)) missing.push(tid);
    }
    await Promise.all(missing.slice(0, 10).map(async (tid) => {
      slots[`${kind}:${tid}`] = await readJson(read, `/api/admin/catalog/${kind}s/${tid}`);
    }));
  }
  return slots;
}

function sectionFailed(id: string, slots: Record<string, Slot>, query: URLSearchParams): boolean {
  if (id === "backup-codes" || id === "bulk") return false;
  if (id === "profiles") {
    if (isProfileViewOff(slots.list) || isProfileViewOff(slots.detail)) return false;
    if (slots.list?.status === 422) return false;
    if (slots.list?.ok !== true) return true;
    if (slots.detail && !slots.detail.ok && (slots.detail.status === 422 || slots.detail.status === 403 || slots.detail.status === 404)) return false;
    return slots.detail ? slots.detail.ok !== true : false;
  }
  if (id === "lookup") return (query.get("email") !== null || query.get("id") !== null) && slots.account?.ok !== true;
  if (id === "dashboard") return slots.overview?.ok !== true && slots.summary?.ok !== true;
  if (id === "runs" && query.get("run")) return slots.detail?.ok !== true;
  if (id === "jobs" && query.get("panel") === "apply-link") return slots.detail?.ok !== true;
  return slots.list?.ok !== true;
}

function headerForOpen(session: AdminSession, section: string, summary: AdminSummary | null, now: number): AdminHeaderMeta {
  const expired = adminExpiry(session, now) !== null;
  const locksAt = session.expiresAt ? formatIstTime(session.expiresAt) : null;
  return {
    mode: expired ? "locked" : "open",
    owner: session.owner,
    roles: session.roles,
    locksAt,
    showMenu: !expired && (session.owner || visibleNav(session).length > 0),
    drawerHtml: expired ? "" : navLinksHtml(session, section, summary),
  };
}

export async function decideAdmin(input: {
  section: string;
  fragment: boolean;
  query: URLSearchParams;
  now: number;
  read: AdminRead;
  account?: { email?: string; totpEnabled?: boolean; adminOnly?: boolean };
}): Promise<AdminDecision> {
  const sessionGot = await take(await input.read("/api/admin/session"));
  if (sessionGot.status === 404) {
    return input.section === "" ? { kind: "legacy" } : { kind: "redirect", location: "/admin" };
  }
  const lockedHeader: AdminHeaderMeta = {
    mode: "locked",
    owner: input.account?.adminOnly === true,
    roles: [],
  };
  if (sessionGot.status === 0) {
    return input.fragment
      ? { kind: "fragment", status: 503, html: renderSuiteUnavailable() }
      : { kind: "page", status: 503, title: "Admin suite unavailable", main: renderSuiteUnavailable(), header: lockedHeader };
  }
  const code = isRecord(sessionGot.value) && typeof sessionGot.value.code === "string" ? sessionGot.value.code : "";
  if (input.section === "invite") {
    const email = input.account?.email ?? "";
    const twoStepOn = input.account?.totpEnabled === true;
    return {
      kind: "page",
      status: 200,
      title: "Accept a staff invite",
      main: renderInvite({ email, twoStepOn }),
      header: lockedHeader,
    };
  }
  if (sessionGot.status === 401 && code === "admin_mode_required") {
    const sess: AdminSession = {
      mode: "locked",
      owner: input.account?.adminOnly === true,
      roles: [],
      permissions: [],
      twoStepOn: input.account?.totpEnabled ?? true,
      idleExpiresAt: null,
      expiresAt: null,
      stepUpUntil: null,
    };
    const main = renderLocked(sess);
    return input.fragment
      ? { kind: "fragment", status: 401, html: main }
      : { kind: "page", status: 200, title: "Unlock admin mode", main, header: lockedHeader };
  }
  const signInNext = input.section === "invite"
    ? "/admin/invite"
    : /^[a-z0-9-]{1,40}$/.test(input.section)
      ? `/admin/sections/${input.section === "roles" ? "staff" : input.section}`
      : "/admin";
  if (sessionGot.status === 401) return { kind: "redirect", location: `/signin?next=${encodeURIComponent(signInNext)}` };
  if (code === "account_unavailable") return { kind: "redirect", location: `/signin?next=${encodeURIComponent(signInNext)}&notice=account_unavailable` };
  if (sessionGot.status === 403) {
    const denied = `<main id="content" class="adm-auth-main" data-admin-suite>${renderDenied(null)}</main>`;
    return input.fragment
      ? { kind: "fragment", status: 403, html: renderDenied(null) }
      : { kind: "page", status: 403, title: "This page isn't available", main: denied, header: lockedHeader };
  }
  const session = sessionGot.status === 200 ? parseAdminSession(sessionGot.value) : null;
  if (session === null) {
    return input.fragment
      ? { kind: "fragment", status: 503, html: renderSuiteUnavailable() }
      : { kind: "page", status: 503, title: "Admin suite unavailable", main: renderSuiteUnavailable(), header: lockedHeader };
  }
  if (session.mode === "locked") {
    const hdr: AdminHeaderMeta = { mode: "locked", owner: session.owner, roles: session.roles };
    const main = renderLocked(session);
    return input.fragment
      ? { kind: "fragment", status: 401, html: main }
      : { kind: "page", status: 200, title: "Unlock admin mode", main, header: hdr };
  }
  const nav = visibleNav(session);
  if (!session.owner && nav.length === 0) {
    const denied = `<main id="content" class="adm-auth-main" data-admin-suite>${renderDenied(session)}</main>`;
    return input.fragment
      ? { kind: "fragment", status: 403, html: renderDenied(session) }
      : { kind: "page", status: 403, title: "This page isn't available", main: denied, header: { mode: "open", owner: false, roles: [] } };
  }
  const canonicalSection = input.section === "crawl" ? "runs" : input.section === "invites" ? "pilot" : input.section === "roles" ? "staff" : input.section;
  const requested = canonicalSection === "" ? (nav.find((item) => item.id === "dashboard")?.id ?? nav[0]?.id ?? "") : canonicalSection;
  if (requested === "" || !canSee(session, requested)) {
    const item = ADMIN_SECTIONS.find((s) => s.id === requested);
    const reqRole = item?.id === "announcements" ? "Support or Owner access" : item?.group === "OWNER" ? "Owner access" : item?.group === "CRAWL" ? "Crawl operations" : item?.group === "CATALOG" ? "Catalog and moderation" : item?.group === "SUPPORT" ? "Support" : "another role";
    const hdr = headerForOpen(session, nav[0]?.id ?? "", null, input.now);
    if (input.fragment) return { kind: "fragment", status: 403, html: renderDenied(session, reqRole) };
    return { kind: "page", status: 403, title: "This page isn't available", main: renderOpen(session, nav[0]?.id ?? "", renderDenied(session, reqRole), input.now), header: hdr };
  }
  const expiry = adminExpiry(session, input.now);
  if (expiry !== null) {
    const hdr = headerForOpen(session, requested, null, input.now);
    const main = renderOpen(session, requested, "", input.now);
    return input.fragment
      ? { kind: "fragment", status: 401, html: `<h2>Admin mode locked</h2><p>${esc(expiryCopy(expiry))}</p>` }
      : { kind: "page", status: 200, title: "Admin mode locked", main, header: hdr };
  }
  const slots = await loadSlots(requested, input.query, input.read);
  const summary = parseSummary(slots.summary);
  if (input.fragment && sectionFailed(requested, slots, input.query)) {
    return { kind: "fragment", status: 503, html: degradedBlock("This section", requested) };
  }
  const panel = renderSection(requested, slots, session, input.query, summary, input.now);
  const sectionTitle = ADMIN_SECTIONS.find((s) => s.id === requested)?.label ?? "Admin";
  if (input.fragment) return { kind: "fragment", status: 200, html: `${deadlines(session)}${panel}` };
  return {
    kind: "page",
    status: 200,
    title: sectionTitle,
    main: renderOpen(session, requested, panel, input.now, summary),
    header: headerForOpen(session, requested, summary, input.now),
  };
}
