import { ownerDashboardMain, parseOwnerOverview } from "./admin.ts";
import { formatIst } from "./time.ts";

/**
 * Web contract for AS-8. List responses are `{ items, next }`.
 * Where AS-8 names a route but not the JSON fields, the parsers below keep only
 * the fields these screens show and drop everything else.
 */

const PERMISSIONS = [
  "staff.manage", "audit.read", "approvals.decide", "controls.write", "settings.write",
  "privacy.approve", "announcements.approve", "dashboard.read", "admin_sessions.manage",
  "accounts.lookup", "accounts.verification.resend", "accounts.sessions.revoke", "accounts.suspend",
  "invites.pilot", "privacy.record", "announcements.draft", "privacy.fulfil",
  "catalog.read", "catalog.jobs.hide", "catalog.apply_override", "catalog.reports.resolve",
  "catalog.boards.quarantine", "catalog.sources.stage", "catalog.bulk.propose",
  "crawl.read", "crawl.retry", "crawl.cancel", "crawl.stop",
] as const;

const ROLES = ["support", "privacy", "catalog", "crawl_ops"] as const;

export const SETTING_KEYS = [
  "jobs_activity.enabled", "digest.enabled", "pilot.invite_only_signup", "announcements.enabled",
] as const;

export const CONTROL_KEYS = ["crawl_scheduled", "digest_scheduled"] as const;

export const ROLE_PERMISSIONS: Record<string, readonly string[]> = {
  support: ["accounts.lookup", "accounts.verification.resend", "accounts.sessions.revoke", "accounts.suspend", "invites.pilot", "privacy.record", "announcements.draft"],
  privacy: ["privacy.fulfil"],
  catalog: ["catalog.read", "catalog.jobs.hide", "catalog.apply_override", "catalog.reports.resolve", "catalog.boards.quarantine", "catalog.sources.stage", "catalog.bulk.propose"],
  crawl_ops: ["crawl.read", "crawl.retry", "crawl.cancel", "crawl.stop"],
};

export interface NavItem {
  id: string;
  label: string;
  group: string;
  anyOf: readonly string[];
  ownerOnly?: boolean;
}

export const ADMIN_SECTIONS: readonly NavItem[] = [
  { id: "dashboard", label: "Dashboard", group: "Overview", anyOf: ["dashboard.read"] },
  { id: "staff", label: "Staff and invites", group: "Owner", anyOf: ["staff.manage"] },
  { id: "roles", label: "Roles", group: "Owner", anyOf: ["staff.manage"] },
  { id: "audit", label: "Audit trail", group: "Owner", anyOf: ["audit.read"] },
  { id: "approvals", label: "Approvals", group: "Owner", anyOf: ["approvals.decide", "catalog.bulk.propose", "catalog.sources.stage", "privacy.record", "announcements.draft", "privacy.approve"] },
  { id: "controls", label: "Pause and resume", group: "Owner", anyOf: ["controls.write"] },
  { id: "settings", label: "Feature settings", group: "Owner", anyOf: ["settings.write"] },
  { id: "announcements", label: "Announcements", group: "Owner", anyOf: ["announcements.approve", "announcements.draft"] },
  { id: "sessions", label: "Admin sessions", group: "Owner", anyOf: ["admin_sessions.manage"] },
  { id: "backup-codes", label: "Backup codes", group: "Owner", anyOf: [], ownerOnly: true },
  { id: "lookup", label: "Account lookup", group: "Support", anyOf: ["accounts.lookup"] },
  { id: "invites", label: "Pilot invites", group: "Support", anyOf: ["invites.pilot"] },
  { id: "privacy", label: "Privacy requests", group: "Privacy", anyOf: ["privacy.record", "privacy.fulfil", "privacy.approve"] },
  { id: "jobs", label: "Jobs", group: "Catalog", anyOf: ["catalog.read"] },
  { id: "boards", label: "Boards", group: "Catalog", anyOf: ["catalog.read"] },
  { id: "reports", label: "Reports", group: "Catalog", anyOf: ["catalog.reports.resolve"] },
  { id: "quarantine", label: "Quarantine", group: "Catalog", anyOf: ["catalog.boards.quarantine", "catalog.read"] },
  { id: "staged", label: "Staged sources", group: "Catalog", anyOf: ["catalog.sources.stage"] },
  { id: "bulk", label: "Bulk proposals", group: "Catalog", anyOf: ["catalog.bulk.propose"] },
  { id: "crawl", label: "Live progress", group: "Crawl", anyOf: ["crawl.read"] },
  { id: "runs", label: "Runs", group: "Crawl", anyOf: ["crawl.read"] },
  { id: "failures", label: "Board failures", group: "Crawl", anyOf: ["crawl.read"] },
  { id: "changes", label: "Published changes", group: "Crawl", anyOf: ["crawl.read"] },
  { id: "requests", label: "Control requests", group: "Crawl", anyOf: ["crawl.read", "crawl.retry", "crawl.cancel", "crawl.stop"] },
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

export type AdminExpiry = "idle" | "absolute";

export interface AdminRead {
  (pathAndQuery: string): Promise<Response | null>;
}

export type AdminDecision =
  | { kind: "legacy" }
  | { kind: "redirect"; location: string }
  | { kind: "page"; status: number; title: string; main: string }
  | { kind: "fragment"; status: number; html: string };

const GET_RULES: { pattern: RegExp; keys: readonly string[] }[] = [
  { pattern: /^\/api\/admin\/session$/, keys: [] },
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
  { pattern: /^\/api\/admin\/settings\/(?:jobs_activity\.enabled|digest\.enabled|pilot\.invite_only_signup|announcements\.enabled)$/, methods: ["PUT"] },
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

function when(value: unknown): string {
  const text = clip(value, 40);
  if (text === null) return "Not available";
  if (/^\d{4}-\d{2}-\d{2}$/.test(text)) return text;
  return formatIst(text) ?? "Not available";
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

function linkHtml(value: unknown, label: string): string {
  const href = httpsUrl(value);
  return href === null ? esc(label) : `<a href="${esc(href)}" rel="noopener noreferrer">${esc(label)}</a>`;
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
    const limit = key === "email" ? 320 : 200;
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
  return {
    mode: value.mode,
    owner: value.owner,
    roles,
    permissions,
    twoStepOn: value.twoStepOn,
    idleExpiresAt: idle,
    expiresAt: expires,
    stepUpUntil: step,
  };
}

export function announcementFrom(value: unknown): { text: string; href: string | null } | null {
  const source = isRecord(value) && "announcement" in value ? value.announcement : value;
  if (source === null || source === undefined) return null;
  if (!isRecord(source)) return null;
  const text = clip(source.text, 280);
  if (text === null) return null;
  return { text, href: sitePath(source.link) ?? sitePath(source.href) };
}

export function jobReportForm(jobId: string): string {
  if (!/^[1-9][0-9]{0,17}$/.test(jobId)) return "";
  return `<section class="job-report" aria-labelledby="report-job"><h2 id="report-job">Report this job</h2><p class="meta">Signed-in reports help us check a listing. Choose a reason. A note is optional.</p><form data-report-job data-job-id="${esc(jobId)}"><div class="admin-field"><label for="report-reason">What's wrong</label><select id="report-reason" name="reason" required><option value="scam">Scam</option><option value="duplicate">Duplicate</option><option value="broken_link">Broken link</option><option value="other">Other</option></select></div><div class="admin-field"><label for="report-note">Note, optional</label><textarea id="report-note" name="note" maxlength="500" rows="3"></textarea></div><button class="btn" type="submit">Send report</button><p data-report-status role="status"></p></form></section>`;
}

function reasonField(id: string): string {
  return `<div class="admin-field"><label for="${id}-reason">Reason</label><textarea id="${id}-reason" name="reason" required minlength="10" maxlength="500" rows="3" aria-describedby="${id}-reason-hint"></textarea><p id="${id}-reason-hint" class="owner-note">Use 10–500 characters. This is stored in the audit trail.</p></div>`;
}

function form(options: { id: string; action: string; method?: string; confirm?: string; fields: string; submit: string; reason?: boolean }): string {
  const method = options.method ?? "POST";
  const confirm = options.confirm ? ` data-confirm="${esc(options.confirm)}"` : "";
  const reason = options.reason === false ? "" : reasonField(options.id);
  return `<form class="admin-form" data-admin-write data-method="${esc(method)}" action="${esc(options.action)}"${confirm}>${options.fields}${reason}<button class="btn primary" type="submit">${esc(options.submit)}</button></form>`;
}

function field(id: string, label: string, control: string): string {
  return `<div class="admin-field"><label for="${id}">${esc(label)}</label>${control}</div>`;
}

function input(id: string, name: string, extras = ""): string {
  return `<input id="${id}" name="${esc(name)}" ${extras}>`;
}

function degraded(title: string, section: string): string {
  return `<p class="owner-empty" data-admin-degraded="1">${esc(title)} is temporarily unavailable. Anything already on the page is unchanged.</p><p><a class="btn" href="/admin#${esc(section)}" data-admin-section="${esc(section)}">Try again</a></p>`;
}

function table(caption: string, headers: string[], rows: string[][]): string {
  const head = headers.map((header) => `<th scope="col">${esc(header)}</th>`).join("");
  const body = rows.length === 0
    ? `<tr><td colspan="${headers.length}">Nothing to show.</td></tr>`
    : rows.map((row) => `<tr>${row.map((cell, index) => index === 0 ? `<th scope="row">${cell}</th>` : `<td>${cell}</td>`).join("")}</tr>`).join("");
  return `<table class="admin-table"><caption>${esc(caption)}</caption><thead><tr>${head}</tr></thead><tbody>${body}</tbody></table>`;
}

function itemsOf(value: unknown): Record<string, unknown>[] | null {
  if (!isRecord(value) || !Array.isArray(value.items)) return null;
  return value.items.filter(isRecord).slice(0, 100);
}

function cursorOf(value: unknown): string | null {
  if (!isRecord(value) || typeof value.next !== "string") return null;
  return /^[A-Za-z0-9_~.=-]{1,200}$/.test(value.next) ? value.next : null;
}

function nextLink(section: string, value: unknown, query: URLSearchParams): string {
  const cursor = cursorOf(value);
  if (cursor === null) return "";
  const params = new URLSearchParams();
  for (const [key, item] of query.entries()) {
    if (key !== "cursor" && item.length > 0 && item.length <= 200) params.set(key, item);
  }
  params.set("cursor", cursor);
  return `<p><a href="/admin#${esc(section)}" data-admin-section="${esc(section)}" data-admin-query="${esc(params.toString())}">Next</a></p>`;
}

function deadlines(session: AdminSession): string {
  return `<p data-admin-deadlines hidden data-idle="${esc(session.idleExpiresAt ?? "")}" data-expires="${esc(session.expiresAt ?? "")}"></p>`;
}

function roleBoxes(id: string): string {
  const boxes = ROLES.map((role) => `<label class="admin-check"><input type="checkbox" name="roles" value="${role}"> ${role}</label>`).join("");
  return `<fieldset class="admin-field"><legend id="${id}-roles">Roles</legend><div aria-labelledby="${id}-roles">${boxes}</div></fieldset>`;
}

const SECRET_KEY = /password|secret|token|code|cookie|email|authorization/i;

function redact(value: unknown, depth = 0): unknown {
  if (depth > 6) return "hidden";
  if (Array.isArray(value)) return value.slice(0, 40).map((item) => redact(item, depth + 1));
  if (!isRecord(value)) {
    if (typeof value === "string") {
      if (value.includes("@") && !value.includes("*")) return "hidden";
      return value.length > 1000 ? `${value.slice(0, 1000)}…` : value;
    }
    if (typeof value === "number" || typeof value === "boolean" || value === null) return value;
    return "hidden";
  }
  const out: Record<string, unknown> = {};
  for (const [key, item] of Object.entries(value).slice(0, 40)) out[key] = SECRET_KEY.test(key) ? "hidden" : redact(item, depth + 1);
  return out;
}

function payloadBlock(value: unknown): string {
  let text = "";
  try {
    text = JSON.stringify(redact(value), null, 2) ?? "";
  } catch {
    text = "";
  }
  if (text.length > 12_000) text = text.slice(0, 12_000);
  return `<pre class="admin-payload" tabindex="0">${esc(text)}</pre>`;
}

function navHtml(session: AdminSession, current: string): string {
  const groups: { label: string; items: NavItem[] }[] = [];
  for (const item of visibleNav(session)) {
    const last = groups.at(-1);
    if (last === undefined || last.label !== item.group) groups.push({ label: item.group, items: [item] });
    else last.items.push(item);
  }
  const blocks = groups.map((group, index) => {
    const labelId = `admin-nav-${index}`;
    const links = group.items.map((item) => `<li><a href="/admin#${item.id}" data-admin-section="${item.id}"${item.id === current ? ' aria-current="page"' : ""}>${esc(item.label)}</a></li>`).join("");
    return `<div class="admin-nav-group"><p class="admin-nav-label" id="${labelId}">${esc(group.label)}</p><ul aria-labelledby="${labelId}">${links}</ul></div>`;
  }).join("");
  return `<nav class="admin-nav" aria-label="Admin sections">${blocks}</nav>`;
}

function dialogs(): string {
  return `<dialog id="admin-step-up" aria-labelledby="admin-step-up-title"><h2 id="admin-step-up-title">Verify it's you</h2><p>Enter a current authenticator code or one unused recovery code.</p><form id="admin-step-up-form">${field("admin-step-up-code", "Authenticator or recovery code", input("admin-step-up-code", "code", 'autocomplete="one-time-code" required maxlength="80"'))}<button class="btn primary" type="submit">Continue</button><button class="btn" type="button" data-step-up-cancel>Cancel</button></form><p id="admin-step-up-status" role="status"></p></dialog><dialog id="admin-confirm" aria-labelledby="admin-confirm-title"><h2 id="admin-confirm-title">Confirm this action</h2><p id="admin-confirm-text"></p><button class="btn primary" type="button" id="admin-confirm-yes">Confirm</button><button class="btn" type="button" id="admin-confirm-no">Cancel</button></dialog><div id="admin-codes" hidden><h2>Save these backup codes</h2><p>These are shown once. Each code works a single time. Store them somewhere private.</p><ul id="admin-codes-list"></ul></div>`;
}

function inviteForm(): string {
  return `<section class="owner-panel" aria-labelledby="admin-invite"><h2 id="admin-invite">Accept a staff invite</h2><p class="owner-note">Invites expire after 7 days. Two-step verification has to be on before an invite can be accepted. Paste the token from the invite email.</p><form data-admin-accept>${field("admin-invite-token", "Invite token", input("admin-invite-token", "token", 'autocomplete="off" required maxlength="200"'))}<button class="btn" type="submit">Accept invite</button><p data-admin-accept-status role="status"></p></form></section>`;
}

function unlockForm(): string {
  return `<form data-admin-unlock>${field("admin-unlock-code", "Authenticator or recovery code", input("admin-unlock-code", "code", 'autocomplete="one-time-code" required maxlength="80"'))}<button class="btn primary" type="submit">Unlock admin mode</button><p data-admin-unlock-status role="status"></p></form>`;
}

export function renderLocked(session: AdminSession): string {
  const setup = session.twoStepOn
    ? `<p>Enter a current authenticator code or one unused recovery code. Admin mode stays open for 8 hours and pauses after 15 minutes without activity.</p>${unlockForm()}`
    : `<p>Admin mode needs two-step verification. Turn it on in Account settings. We email you a code, then you confirm an authenticator and save ten recovery codes. Come back here and enter a fresh code.</p><p><a class="btn primary" href="/accounts">Open Account settings</a></p>`;
  return `<section class="admin-suite" data-admin-suite data-admin-state="locked"><p class="kicker">Private</p><h1 class="page-title">Admin mode is locked</h1>${setup}${inviteForm()}</section>`;
}

export function renderDenied(): string {
  return `<section class="admin-suite" data-admin-suite data-admin-state="denied"><h1 class="page-title">This page isn't available</h1><p>This page isn't available for this account.</p><p><a class="btn" href="/jobs">Browse jobs</a></p>${inviteForm()}</section>`;
}

export function renderSuiteUnavailable(): string {
  return `<section class="owner-dashboard" data-admin-state="unavailable"><h1 class="page-title">Admin suite unavailable</h1><p>The admin suite is temporarily unavailable.</p><p><a class="btn" href="/admin">Try again</a></p></section>`;
}

function expiryCopy(kind: AdminExpiry): string {
  return kind === "absolute"
    ? "Admin mode ended after 8 hours. Enter a fresh authenticator code to continue."
    : "Admin mode paused after 15 minutes without activity. Enter a fresh authenticator code to continue.";
}

export function renderOpen(session: AdminSession, current: string, panel: string, now: number): string {
  const expiry = adminExpiry(session, now);
  const locked = expiry === null ? "" : ' data-admin-locked="1"';
  const body = expiry === null ? panel : `<h1 class="page-title">Admin mode is locked</h1><p>${esc(expiryCopy(expiry))}</p>${unlockForm()}`;
  const until = session.stepUpUntil === null ? "" : `<p class="owner-note">A fresh confirmation is saved until ${esc(when(session.stepUpUntil))}.</p>`;
  return `<section class="admin-suite" data-admin-suite data-admin-state="open" data-idle="${esc(session.idleExpiresAt ?? "")}" data-expires="${esc(session.expiresAt ?? "")}"${locked}><p class="kicker">Private</p><p class="admin-label">Admin suite</p>${until}${navHtml(session, expiry === null ? current : "")}<p id="admin-status" role="status"></p><div id="admin-panel">${deadlines(session)}${body}</div>${dialogs()}</section>`;
}

interface Slot { ok: boolean; value: unknown }

function listRows(slot: Slot | undefined): Record<string, unknown>[] | null {
  if (slot === undefined || !slot.ok) return null;
  return itemsOf(slot.value);
}

function cell(value: unknown): string {
  const text = clip(value, 180);
  return text === null ? "Not available" : esc(text);
}

function boolCell(value: unknown): string {
  return value === true ? "Yes" : value === false ? "No" : "Not available";
}

function countCell(value: unknown): string {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0 && value <= 1_000_000_000 ? String(value) : "Not available";
}

function renderStaff(slot: Slot | undefined, session: AdminSession): string {
  const rows = listRows(slot);
  const note = rows === null ? degraded("Staff", "staff") : "";
  const body = (rows ?? []).map((item) => {
    const id = ident(item.accountId) ?? "";
    const roles = Array.isArray(item.roles) ? item.roles.filter((role): role is string => typeof role === "string" && (ROLES as readonly string[]).includes(role)).join(", ") : "";
    return [esc(id || "Hidden"), esc(maskedEmail(item.email)), esc(roles || "None"), esc(when(item.grantedAt))];
  });
  const invite = form({
    id: "staff-invite",
    action: "/api/admin/staff/invites",
    confirm: "Send this staff invite?",
    submit: "Send invite",
    fields: `${field("staff-email", "Email of an existing verified account", input("staff-email", "email", 'type="email" required maxlength="320" autocomplete="off"'))}${roleBoxes("staff-invite")}`,
  });
  const remove = allowed(session, "staff.manage") ? form({
    id: "staff-remove",
    action: "/api/admin/staff/{accountId}",
    method: "DELETE",
    confirm: "Remove this staff member? Their admin sessions end immediately.",
    submit: "Remove staff",
    fields: field("staff-remove-id", "Account id", input("staff-remove-id", "accountId", 'required maxlength="40" data-path="1"')),
  }) : "";
  const cancel = form({
    id: "invite-cancel",
    action: "/api/admin/staff/invites/{inviteId}",
    method: "DELETE",
    confirm: "Cancel this invite?",
    submit: "Cancel invite",
    fields: field("invite-cancel-id", "Invite id", input("invite-cancel-id", "inviteId", 'required maxlength="80" data-path="1"')),
  });
  return `<h1 class="page-title">Staff and invites</h1><p class="owner-note">The list is current grants. An invite goes to an existing verified account, lasts 7 days, and is accepted on this page after two-step verification is on. The invite token is shown once.</p>${note}${table("Staff", ["Account", "Email", "Roles", "Granted"], body)}${invite}${cancel}${remove}`;
}

function renderRoles(slot: Slot | undefined): string {
  const matrix = Object.entries(ROLE_PERMISSIONS).map(([role, permissions]) => [esc(role), esc(permissions.join(", "))]);
  const rows = listRows(slot);
  const people = (rows ?? []).map((item) => {
    const id = ident(item.accountId) ?? "";
    const roles = Array.isArray(item.roles) ? item.roles.filter((role): role is string => typeof role === "string").join(", ") : "";
    return [esc(id || "Hidden"), esc(maskedEmail(item.email)), esc(roles || "None")];
  });
  const change = form({
    id: "roles-change",
    action: "/api/admin/staff/{accountId}/roles",
    method: "PUT",
    confirm: "Change roles for this account?",
    submit: "Save roles",
    fields: `${field("roles-account", "Account id", input("roles-account", "accountId", 'required maxlength="40" data-path="1"'))}${roleBoxes("roles-change")}`,
  });
  return `<h1 class="page-title">Roles</h1><p class="owner-note">Roles are fixed. The database stores only grants. A staff member cannot change their own grants.</p>${rows === null ? degraded("Current grants", "roles") : ""}${table("Fixed roles", ["Role", "Permissions"], matrix)}${table("Current grants", ["Account", "Email", "Roles"], people)}${change}`;
}

function renderAudit(slot: Slot | undefined, query: URLSearchParams): string {
  const rows = listRows(slot);
  const filters = `<form class="admin-form" data-admin-filter data-admin-section="audit">${field("audit-actor", "Actor", input("audit-actor", "actor", `maxlength="40" value="${esc(query.get("actor") ?? "")}"`))}${field("audit-action", "Action", input("audit-action", "action", `maxlength="80" value="${esc(query.get("action") ?? "")}"`))}${field("audit-target", "Target", input("audit-target", "target", `maxlength="80" value="${esc(query.get("target") ?? "")}"`))}${field("audit-from", "From (ISO time)", input("audit-from", "from", `maxlength="40" value="${esc(query.get("from") ?? "")}"`))}${field("audit-to", "To (ISO time)", input("audit-to", "to", `maxlength="40" value="${esc(query.get("to") ?? "")}"`))}<button class="btn" type="submit">Apply filters</button></form>`;
  const body = (rows ?? []).map((item) => {
    const roles = Array.isArray(item.actorRoles) ? item.actorRoles.filter((role): role is string => typeof role === "string" && role !== "owner" && (ROLES as readonly string[]).includes(role)).join(", ") : "";
    return [
      esc(when(item.at)),
      esc(ident(item.actorAccountId) ?? "Hidden"),
      esc(roles || (Array.isArray(item.actorRoles) && item.actorRoles.includes("owner") ? "owner" : "None")),
      cell(item.action),
      cell(item.targetType),
      cell(item.targetId),
      cell(item.outcome),
      esc(noteText(item.reason) || "Hidden"),
    ];
  });
  const exportQuery = ["actor", "action", "target", "from", "to"].flatMap((key) => {
    const value = query.get(key);
    return value ? [`${encodeURIComponent(key)}=${encodeURIComponent(value)}`] : [];
  }).join("&");
  return `<h1 class="page-title">Audit trail</h1><p class="owner-note">Newest first, 50 at a time. The export needs a fresh confirmation. Full email addresses are not shown.</p>${filters}${rows === null ? degraded("Audit trail", "audit") : table("Audit events", ["When", "Actor", "Roles", "Action", "Target type", "Target", "Outcome", "Reason"], body)}${nextLink("audit", slot?.value, query)}<p><button class="btn" type="button" data-admin-export data-admin-query="${esc(exportQuery)}">Download CSV</button></p>`;
}

function renderApprovals(list: Slot | undefined, detail: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const rows = listRows(list);
  const filters = `<form class="admin-form" data-admin-filter data-admin-section="approvals">${field("approval-status", "Status", `<select id="approval-status" name="status"><option value="">Any</option>${["pending", "approved", "rejected", "expired"].map((status) => `<option value="${status}"${query.get("status") === status ? " selected" : ""}>${status}</option>`).join("")}</select>`)}<button class="btn" type="submit">Apply filters</button></form>`;
  const body = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const link = id === "" ? "Hidden" : `<a href="/admin#approvals" data-admin-section="approvals" data-admin-query="id=${esc(id)}">${esc(id)}</a>`;
    return [link, cell(item.type), cell(item.status), esc(when(item.proposedAt)), esc(when(item.expiresAt)), cell(item.payloadSha256)];
  });
  const chosen = ident(query.get("id"));
  let payload = "";
  if (chosen !== null) {
    const item = detail !== undefined && detail.ok && isRecord(detail.value) ? detail.value : null;
    payload = item === null
      ? degraded("Approval", "approvals")
      : `<h2>Approval</h2><p class="owner-note">The payload stays on the server. This page shows the hash only.</p>${table("Selected approval", ["Field", "Value"], [
        ["Id", esc(ident(item.id) ?? "Hidden")],
        ["Type", cell(item.type)],
        ["Status", cell(item.status)],
        ["SHA-256", cell(item.payloadSha256)],
        ["Proposed by", esc(ident(item.proposedBy) ?? "Hidden")],
        ["Proposed", esc(when(item.proposedAt))],
        ["Expires", esc(when(item.expiresAt))],
        ["Decided by", esc(item.decidedBy === null ? "Not yet" : ident(item.decidedBy) ?? "Hidden")],
      ])}`;
  }
  const decide = allowed(session, "approvals.decide") ? `${form({
    id: "approval-approve",
    action: "/api/admin/approvals/{id}/approve",
    confirm: "Approve this request and apply its payload?",
    submit: "Approve",
    fields: field("approval-approve-id", "Approval id", input("approval-approve-id", "id", 'required maxlength="80" data-path="1"')),
  })}${form({
    id: "approval-reject",
    action: "/api/admin/approvals/{id}/reject",
    confirm: "Reject this approval?",
    submit: "Reject",
    fields: field("approval-reject-id", "Approval id", input("approval-reject-id", "id", 'required maxlength="80" data-path="1"')),
  })}` : `<p class="owner-note">You can read approvals you proposed. Decisions stay with the owner.</p>`;
  return `<h1 class="page-title">Approvals</h1><p class="owner-note">Pending approvals expire after 7 days. Approve and reject need a fresh confirmation. The payload is not shown.</p>${filters}${rows === null ? degraded("Approvals", "approvals") : table("Approval queue", ["Id", "Type", "Status", "Proposed", "Expires", "SHA-256"], body)}${payload}${decide}`;
}

function renderControls(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const known = new Map<string, boolean>();
  for (const item of rows ?? []) {
    if (typeof item.key === "string" && (CONTROL_KEYS as readonly string[]).includes(item.key) && typeof item.paused === "boolean") known.set(item.key, item.paused);
  }
  const summary = CONTROL_KEYS.map((key) => {
    const row = (rows ?? []).find((item) => item.key === key);
    const paused = known.get(key);
    return [esc(key), paused === undefined ? "Not available" : paused ? "Paused" : "Running", esc(noteText(row?.reason) || "None"), esc(row ? when(row.changedAt) : "Not available")];
  });
  const forms = CONTROL_KEYS.map((key) => form({
    id: `control-${key}`,
    action: `/api/admin/controls/${key}`,
    method: "PUT",
    confirm: key === "crawl_scheduled" ? "Change scheduled crawls?" : "Change the scheduled digest?",
    submit: "Save",
    fields: field(`control-${key}-paused`, `${key} paused`, `<select id="control-${key}-paused" name="paused" data-json="boolean" required><option value="true">Paused</option><option value="false">Running</option></select>`),
  })).join("");
  return `<h1 class="page-title">Pause and resume</h1><p class="owner-note">Pausing scheduled crawls blocks scheduled runs and retries. Pausing the digest stops the next batch. Both need a fresh confirmation.</p>${rows === null ? degraded("Pause and resume", "controls") : table("Controls", ["Control", "State", "Reason", "Changed"], summary)}${forms}`;
}

function renderSettings(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const known = new Map<string, boolean>();
  for (const item of rows ?? []) {
    if (typeof item.key === "string" && (SETTING_KEYS as readonly string[]).includes(item.key) && typeof item.value === "boolean") known.set(item.key, item.value);
  }
  const summary = SETTING_KEYS.map((key) => [esc(key), known.has(key) ? (known.get(key) ? "On" : "Off") : "Not available"]);
  const forms = SETTING_KEYS.map((key) => form({
    id: `setting-${key.replaceAll(".", "-")}`,
    action: `/api/admin/settings/${key}`,
    method: "PUT",
    confirm: `Change ${key}?`,
    submit: "Save setting",
    fields: field(`setting-${key.replaceAll(".", "-")}-value`, key, `<select id="setting-${key.replaceAll(".", "-")}-value" name="value" data-json="boolean" required><option value="true">On</option><option value="false">Off</option></select>`),
  })).join("");
  return `<h1 class="page-title">Feature settings</h1><p class="owner-note">Only these keys can be changed. Unknown keys are refused. Nothing here is a secret.</p>${rows === null ? degraded("Feature settings", "settings") : table("Settings", ["Key", "Value"], summary)}${forms}`;
}

function renderAnnouncements(slot: Slot | undefined, session: AdminSession): string {
  const rows = listRows(slot);
  const body = (rows ?? []).map((item) => [esc(ident(item.id) ?? "Hidden"), esc(clip(item.text, 280) ?? "Hidden"), esc(sitePath(item.link) ?? "None"), cell(item.status), esc(when(item.startsAt)), esc(when(item.endsAt))]);
  const draft = allowed(session, "announcements.draft") || allowed(session, "announcements.approve") ? form({
    id: "announcement-draft",
    action: "/api/admin/announcements",
    submit: "Save draft",
    fields: `${field("announcement-text", "Banner text", `<textarea id="announcement-text" name="text" required maxlength="280" rows="3"></textarea>`)}${field("announcement-link", "Optional naukri247 path", input("announcement-link", "link", 'maxlength="200" data-optional="1" placeholder="/jobs"'))}${field("announcement-start", "Starts (ISO time, optional)", input("announcement-start", "startsAt", 'maxlength="40" data-optional="1"'))}${field("announcement-end", "Ends (ISO time, optional)", input("announcement-end", "endsAt", 'maxlength="40" data-optional="1"'))}`,
  }) : "";
  const submit = form({
    id: "announcement-submit",
    action: "/api/admin/announcements/{id}/submit",
    submit: "Submit for approval",
    fields: field("announcement-submit-id", "Announcement id", input("announcement-submit-id", "id", 'required maxlength="80" data-path="1"')),
  });
  const end = allowed(session, "announcements.approve") ? form({
    id: "announcement-end",
    action: "/api/admin/announcements/{id}/end",
    confirm: "End this announcement now?",
    submit: "End announcement",
    fields: field("announcement-end-id", "Announcement id", input("announcement-end-id", "id", 'required maxlength="80" data-path="1"')),
  }) : "";
  return `<h1 class="page-title">Announcements</h1><p class="owner-note">Text only, up to 280 characters, with an optional link to a path on this site. Owner approval publishes it. The public site shows at most one.</p>${rows === null ? degraded("Announcements", "announcements") : table("Announcements", ["Id", "Text", "Link", "Status", "Starts", "Ends"], body)}${draft}${submit}${end}`;
}

function renderSessions(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const body = (rows ?? []).map((item) => [esc(ident(item.id) ?? "Hidden"), esc(ident(item.accountId) ?? "Hidden"), item.current === true ? "Yes" : "No", esc(when(item.createdAt)), esc(when(item.lastSeenAt)), esc(when(item.idleExpiresAt)), esc(when(item.expiresAt))]);
  const revoke = form({
    id: "session-revoke",
    action: "/api/admin/sessions/{id}",
    method: "DELETE",
    confirm: "Revoke this admin session?",
    submit: "Revoke session",
    fields: field("session-revoke-id", "Admin session id", input("session-revoke-id", "id", 'required maxlength="80" data-path="1"')),
  });
  return `<h1 class="page-title">Admin sessions</h1><p class="owner-note">Idle timeout is 15 minutes. Absolute timeout is 8 hours. Ending the regular session ends admin mode.</p>${rows === null ? degraded("Admin sessions", "sessions") : table("Admin sessions", ["Session", "Account", "Current", "Created", "Last seen", "Idle until", "Ends"], body)}${revoke}`;
}

function renderBackup(): string {
  return `<h1 class="page-title">Backup codes</h1><p class="owner-note">The first unlock issues 10 single-use codes. Regenerating replaces them and needs a fresh confirmation. The new codes are shown once on this page.</p>${form({
    id: "backup-codes",
    action: "/api/admin/backup-codes",
    confirm: "Replace the current backup codes? The old codes stop working.",
    submit: "Regenerate backup codes",
    reason: false,
    fields: "",
  })}`;
}

function renderLookup(account: Slot | undefined, events: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const search = `<form class="admin-form" data-admin-filter data-admin-section="lookup">${field("lookup-email", "Exact email", input("lookup-email", "email", `type="email" maxlength="320" autocomplete="off" value="${esc(query.get("email") ?? "")}"`))}${field("lookup-id", "Exact account id", input("lookup-id", "id", `maxlength="40" value="${esc(query.get("id") ?? "")}"`))}<button class="btn" type="submit">Look up</button></form>`;
  let result = `<p class="owner-note">Lookup is an exact email or an exact account id. There is no list and no partial search.</p>`;
  if (query.get("email") || query.get("id")) {
    if (account === undefined || !account.ok || !isRecord(account.value)) result += degraded("Account lookup", "lookup");
    else {
      const item = account.value;
      const suspension = isRecord(item.suspension) ? item.suspension : null;
      const suspended = suspension === null ? "Not available" : suspension.active === true ? `Yes${suspension.until === null ? "" : `, until ${when(suspension.until)}`}` : suspension.active === false ? "No" : "Not available";
      const pilot = item.pilotInvite === "none" || item.pilotInvite === "open" || item.pilotInvite === "used" || item.pilotInvite === "revoked" || item.pilotInvite === "expired" ? item.pilotInvite : "Not available";
      result += table("Account", ["Field", "Value"], [
        ["Account id", esc(ident(item.accountId) ?? "Hidden")],
        ["Email", esc(maskedEmail(item.email))],
        ["Created", esc(when(item.created))],
        ["Verified", boolCell(item.verified)],
        ["Two-step", boolCell(item.twoStep)],
        ["Last sign-in", esc(when(item.lastSignIn))],
        ["Active sessions", esc(typeof item.activeSessions === "number" ? String(item.activeSessions) : "Not available")],
        ["Suspended", esc(suspended)],
        ["Pilot invite", esc(pilot)],
      ].map(([label, value]) => [esc(label ?? ""), value ?? ""]));
    }
  }
  const eventRows = listRows(events);
  const eventTable = query.get("email") || query.get("id")
    ? (eventRows === null ? degraded("Email events", "lookup") : table("Email events", ["When", "Type", "Status", "Provider id"], eventRows.map((item) => [esc(when(item.at)), cell(item.type), cell(item.status), cell(item.providerMessageId)])))
    : "";
  const accountField = (id: string) => field(id, "Account id", input(id, "accountId", 'required maxlength="40" data-path="1"'));
  const actions = [
    allowed(session, "accounts.verification.resend") ? form({ id: "lookup-resend", action: "/api/admin/accounts/{accountId}/verification/resend", submit: "Resend verification", fields: accountField("lookup-resend-account") }) : "",
    allowed(session, "accounts.sessions.revoke") ? form({ id: "lookup-revoke", action: "/api/admin/accounts/{accountId}/sessions/revoke", confirm: "Sign this account out of every device?", submit: "Revoke sessions", fields: accountField("lookup-revoke-account") }) : "",
    allowed(session, "accounts.suspend") ? form({ id: "lookup-suspend", action: "/api/admin/accounts/{accountId}/suspend", confirm: "Suspend this account? They will be signed out.", submit: "Suspend", fields: `${accountField("lookup-suspend-account")}${field("lookup-until", "Optional end (ISO time)", input("lookup-until", "until", 'maxlength="40" data-optional="1"'))}` }) : "",
    allowed(session, "accounts.suspend") ? form({ id: "lookup-restore", action: "/api/admin/accounts/{accountId}/restore", submit: "Restore", fields: accountField("lookup-restore-account") }) : "",
  ].join("");
  return `<h1 class="page-title">Account lookup</h1>${search}${result}<h2>Email events</h2><p class="owner-note">The last deliveries. The address and the message body are not stored here.</p>${eventTable}${actions}`;
}

function renderInvites(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const body = (rows ?? []).map((item) => [esc(ident(item.id) ?? "Hidden"), item.email === null ? "None" : esc(maskedEmail(item.email)), esc(when(item.expiresAt)), boolCell(item.used), boolCell(item.revoked)]);
  const create = form({
    id: "pilot-create",
    action: "/api/admin/invites",
    submit: "Create pilot invite",
    fields: `${field("pilot-email", "Optional email binding", input("pilot-email", "email", 'type="email" maxlength="320" data-optional="1" autocomplete="off"'))}${field("pilot-days", "Expires in days (1–7)", input("pilot-days", "expiresInDays", 'type="number" required min="1" max="7" data-json="number" value="7"'))}`,
  });
  const revoke = form({
    id: "pilot-revoke",
    action: "/api/admin/invites/{id}",
    method: "DELETE",
    confirm: "Revoke this pilot invite?",
    submit: "Revoke invite",
    fields: field("pilot-revoke-id", "Invite id", input("pilot-revoke-id", "id", 'required maxlength="80" data-path="1"')),
  });
  return `<h1 class="page-title">Pilot invites</h1><p class="owner-note">Single use, 1 to 7 days, optionally bound to one email. The token is shown once. Signup asks for one only when pilot invite-only signup is on.</p>${rows === null ? degraded("Pilot invites", "invites") : table("Pilot invites", ["Id", "Email", "Expires", "Used", "Revoked"], body)}${create}${revoke}`;
}

function renderPrivacy(slot: Slot | undefined, session: AdminSession): string {
  const rows = listRows(slot);
  const body = (rows ?? []).map((item) => [esc(ident(item.id) ?? "Hidden"), esc(ident(item.accountId) ?? "Hidden"), cell(item.type), cell(item.channel), cell(item.status), esc(when(item.recordedAt))]);
  const record = allowed(session, "privacy.record") ? form({
    id: "privacy-record",
    action: "/api/admin/privacy-requests",
    submit: "Record request",
    fields: `${field("privacy-account", "Account id", input("privacy-account", "accountId", 'required maxlength="40"'))}${field("privacy-type", "Type", `<select id="privacy-type" name="type" required><option value="export">export</option><option value="erasure">erasure</option><option value="correction">correction</option><option value="other">other</option></select>`)}${field("privacy-channel", "Channel", input("privacy-channel", "channel", 'required maxlength="40"'))}${field("privacy-note", "Note", `<textarea id="privacy-note" name="note" maxlength="500" rows="3"></textarea>`)}`,
  }) : "";
  const fulfil = allowed(session, "privacy.fulfil") ? form({
    id: "privacy-fulfil",
    action: "/api/admin/privacy-requests/{id}/fulfil",
    confirm: "Fulfil this privacy request? Export and erasure run through the existing account paths.",
    submit: "Fulfil",
    fields: field("privacy-fulfil-id", "Request id", input("privacy-fulfil-id", "id", 'required maxlength="80" data-path="1"')),
  }) : "";
  return `<h1 class="page-title">Privacy requests</h1><p class="owner-note">Export and erasure wait for owner approval. Fulfilment needs a fresh confirmation and uses the existing export and deletion paths. Notes stay on the server.</p>${rows === null ? degraded("Privacy requests", "privacy") : table("Privacy requests", ["Id", "Account", "Type", "Channel", "Status", "Recorded"], body)}${record}${fulfil}`;
}

function recordRows(value: unknown): Record<string, unknown>[] {
  if (!Array.isArray(value)) return [];
  return value.filter(isRecord).slice(0, 50);
}

function jobRows(rows: Record<string, unknown>[]): string[][] {
  return rows.map((item) => {
    const id = ident(item.id) ?? "";
    const link = id === "" ? "Hidden" : `<a href="/admin#jobs" data-admin-section="jobs" data-admin-query="${esc(`id=${id}`)}">${esc(id)}</a>`;
    return [link, cell(item.title), cell(item.company), cell(item.board), cell(item.state)];
  });
}

function renderJobs(list: Slot | undefined, detail: Slot | undefined, session: AdminSession, query: URLSearchParams): string {
  const rows = listRows(list);
  const filters = `<form class="admin-form" data-admin-filter data-admin-section="jobs">${field("jobs-q", "Search", input("jobs-q", "q", `maxlength="80" value="${esc(query.get("q") ?? "")}"`))}${field("jobs-company", "Company", input("jobs-company", "company", `maxlength="80" value="${esc(query.get("company") ?? "")}"`))}${field("jobs-board", "Board", input("jobs-board", "board", `maxlength="80" value="${esc(query.get("board") ?? "")}"`))}${field("jobs-state", "State", input("jobs-state", "state", `maxlength="40" value="${esc(query.get("state") ?? "")}"`))}<button class="btn" type="submit">Apply filters</button></form>`;
  let extra = "";
  if (ident(query.get("id")) !== null) {
    if (detail === undefined || !detail.ok || !isRecord(detail.value)) extra = degraded("Job detail", "jobs");
    else {
      const item = detail.value;
      const evidence = Array.isArray(item.evidence) ? item.evidence.filter(isRecord).slice(0, 20).map((row) => `<li>${linkHtml(row.url, clip(row.label, 80) ?? "Evidence")}</li>`).join("") : "";
      const override = isRecord(item.override)
        ? `<p>Apply link override ${linkHtml(item.override.url, "replacement")}. Evidence ${linkHtml(item.override.evidenceUrl, "evidence")}. Previous apply link ${linkHtml(item.override.sourceApplyUrl, "previous")}. ${item.override.needsReview === true ? "Needs review." : "Review is clear."}</p>`
        : `<p>No apply-link override.</p>`;
      const moderation = isRecord(item.moderation) ? `<p>Hidden: ${boolCell(item.moderation.hidden)}. ${esc(noteText(item.moderation.reason) || "No reason stored.")} ${esc(when(item.moderation.changedAt))}</p>` : `<p>No moderation row.</p>`;
      const reports = recordRows(item.reports).map((row) => [esc(ident(row.id) ?? "Hidden"), esc(ident(row.jobId) ?? "Hidden"), cell(row.reason), cell(row.status), cell(row.resolution), esc(noteText(row.note) || "")]);
      extra = `<h2>Job detail</h2><p>${cell(item.title)} · ${cell(item.company)} · ${cell(item.state)}</p>${moderation}${override}${evidence ? `<ul>${evidence}</ul>` : `<p>No verification evidence on this job.</p>`}${table("Reports on this job", ["Id", "Job", "Reason", "Status", "Resolution", "Note"], reports)}`;
    }
  }
  const hide = allowed(session, "catalog.jobs.hide") ? `${form({
    id: "job-hide", action: "/api/admin/catalog/jobs/{id}/hide", confirm: "Hide this job from the public site?", submit: "Hide job",
    fields: field("job-hide-id", "Job id", input("job-hide-id", "id", 'required maxlength="80" data-path="1"')),
  })}${form({
    id: "job-restore", action: "/api/admin/catalog/jobs/{id}/restore", submit: "Restore job",
    fields: field("job-restore-id", "Job id", input("job-restore-id", "id", 'required maxlength="80" data-path="1"')),
  })}` : "";
  const override = allowed(session, "catalog.apply_override") ? `${form({
    id: "job-override", action: "/api/admin/catalog/jobs/{id}/apply-override", method: "PUT", confirm: "Replace the apply link for this job?", submit: "Save apply-link override",
    fields: `${field("job-override-id", "Job id", input("job-override-id", "id", 'required maxlength="80" data-path="1"'))}${field("job-override-url", "Replacement URL", input("job-override-url", "url", 'type="url" required maxlength="2000"'))}${field("job-override-evidence", "Evidence URL", input("job-override-evidence", "evidenceUrl", 'type="url" required maxlength="2000"'))}`,
  })}${form({
    id: "job-override-delete", action: "/api/admin/catalog/jobs/{id}/apply-override", method: "DELETE", confirm: "Remove this apply-link override?", submit: "Remove override",
    fields: field("job-override-delete-id", "Job id", input("job-override-delete-id", "id", 'required maxlength="80" data-path="1"')),
  })}` : "";
  return `<h1 class="page-title">Jobs</h1><p class="owner-note">States are visible, hidden, quarantined or needs review. Fifty jobs at a time. An apply-link override needs two https URLs, 12 to 2000 characters, on the employer domain or that board's hiring-system host. Any other URL is refused and the job stays as it is.</p>${filters}${rows === null ? degraded("Jobs", "jobs") : table("Jobs", ["Id", "Title", "Company", "Hiring system", "State"], jobRows(rows))}${nextLink("jobs", list?.value, query)}${extra}${hide}${override}`;
}

function renderBoards(list: Slot | undefined, detail: Slot | undefined, session: AdminSession, query: URLSearchParams, section: string): string {
  const rows = listRows(list);
  const title = section === "quarantine" ? "Quarantine" : "Boards";
  const filters = `<form class="admin-form" data-admin-filter data-admin-section="${esc(section)}">${field(`${section}-state`, "State", input(`${section}-state`, "state", `maxlength="40" value="${esc(query.get("state") ?? (section === "quarantine" ? "quarantined" : ""))}"`))}<button class="btn" type="submit">Apply filters</button></form>`;
  const body = (rows ?? []).map((item) => {
    const id = ident(item.id) ?? "";
    const link = id === "" ? "Hidden" : `<a href="/admin#${esc(section)}" data-admin-section="${esc(section)}" data-admin-query="${esc(`id=${id}`)}">${esc(id)}</a>`;
    return [link, cell(item.name), cell(item.company), cell(item.platform), cell(item.state)];
  });
  let extra = "";
  if (ident(query.get("id")) !== null) {
    if (detail === undefined || !detail.ok || !isRecord(detail.value)) extra = degraded("Board detail", section);
    else {
      const item = detail.value;
      const evidence = Array.isArray(item.verification) ? item.verification.filter(isRecord).slice(0, 20).map((row) => `<li>${linkHtml(row.url, clip(row.label, 80) ?? "Evidence")}</li>`).join("") : "";
      const runs = recordRows(item.recentRuns).map((row) => [esc(ident(row.id) ?? "Hidden"), esc(when(row.at)), cell(row.outcome), countCell(row.jobsNew), countCell(row.jobsUpdated), countCell(row.jobsClosed)]);
      const failures = recordRows(item.failures).map((row) => [cell(row.boardName), cell(row.outcome), esc(noteText(row.reason) || "Not available")]);
      extra = `<h2>Verification evidence</h2>${evidence ? `<ul>${evidence}</ul>` : `<p>No verification evidence stored on this board.</p>`}<h2>Recent runs</h2>${table("Recent runs", ["Run", "When", "Outcome", "New", "Updated", "Closed"], runs)}<h2>Failures</h2>${table("Failures", ["Board", "Outcome", "Reason"], failures)}`;
    }
  }
  const actions = allowed(session, "catalog.boards.quarantine") ? `${form({
    id: `${section}-quarantine`, action: "/api/admin/catalog/boards/{id}/quarantine", confirm: "Quarantine this board? Its jobs leave the public site.", submit: "Quarantine board",
    fields: field(`${section}-quarantine-id`, "Board id", input(`${section}-quarantine-id`, "id", 'required maxlength="80" data-path="1"')),
  })}${form({
    id: `${section}-release`, action: "/api/admin/catalog/boards/{id}/release", confirm: "Release this board from quarantine?", submit: "Release board",
    fields: field(`${section}-release-id`, "Board id", input(`${section}-release-id`, "id", 'required maxlength="80" data-path="1"')),
  })}` : "";
  return `<h1 class="page-title">${esc(title)}</h1><p class="owner-note">${section === "quarantine" ? "A quarantined board is skipped by the crawler and its jobs stay off the public site until release." : "Board detail includes verification evidence, recent runs and failures."}</p>${filters}${rows === null ? degraded(title, section) : table(title, ["Id", "Name", "Company", "Hiring system", "State"], body)}${nextLink(section, list?.value, query)}${extra}${actions}`;
}

function renderReports(slot: Slot | undefined, query: URLSearchParams): string {
  const rows = listRows(slot);
  const filters = `<form class="admin-form" data-admin-filter data-admin-section="reports">${field("reports-status", "Status", `<select id="reports-status" name="status"><option value="">Any</option>${["open", "resolved"].map((status) => `<option value="${status}"${query.get("status") === status ? " selected" : ""}>${status}</option>`).join("")}</select>`)}<button class="btn" type="submit">Apply filters</button></form>`;
  const body = (rows ?? []).map((item) => [esc(ident(item.id) ?? "Hidden"), esc(ident(item.jobId) ?? "Hidden"), cell(item.reason), cell(item.status), cell(item.resolution), esc(noteText(item.note) || "")]);
  const resolve = form({
    id: "report-resolve",
    action: "/api/admin/catalog/reports/{id}/resolve",
    confirm: "Resolve this report?",
    submit: "Resolve report",
    fields: `${field("report-resolve-id", "Report id", input("report-resolve-id", "id", 'required maxlength="80" data-path="1"'))}${field("report-resolution", "Resolution", `<select id="report-resolution" name="resolution" required><option value="hidden">hidden</option><option value="override_applied">override_applied</option><option value="duplicate_hidden">duplicate_hidden</option><option value="dismissed">dismissed</option></select>`)}`,
  });
  return `<h1 class="page-title">Reports</h1><p class="owner-note">Resolving uses hidden, override applied, duplicate hidden, or dismissed. A note that contains an email address is not shown. Fifty reports at a time.</p>${filters}${rows === null ? degraded("Reports", "reports") : table("Reports", ["Id", "Job", "Reason", "Status", "Resolution", "Note"], body)}${nextLink("reports", slot?.value, query)}${resolve}`;
}

function renderStaged(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const body = (rows ?? []).map((item) => [esc(ident(item.id) ?? "Hidden"), cell(item.company), cell(item.platform), linkHtml(item.url, "Source"), linkHtml(item.evidenceUrl, "Evidence"), cell(item.status)]);
  const create = form({
    id: "staged-create",
    action: "/api/admin/catalog/staged-sources",
    submit: "Stage source",
    fields: `${field("staged-company", "Company", input("staged-company", "company", 'required maxlength="200"'))}${field("staged-platform", "Hiring system", input("staged-platform", "platform", 'required maxlength="40"'))}${field("staged-domain", "Employer domain", input("staged-domain", "domain", 'maxlength="200" data-optional="1"'))}${field("staged-url", "Board URL", input("staged-url", "url", 'type="url" maxlength="2000" data-optional="1"'))}${field("staged-token", "Token", input("staged-token", "token", 'maxlength="200" data-optional="1"'))}${field("staged-tenant", "Workday tenant", input("staged-tenant", "tenant", 'maxlength="80" data-optional="1"'))}${field("staged-site", "Workday site", input("staged-site", "site", 'maxlength="120" data-optional="1"'))}${field("staged-wd", "Workday cluster", input("staged-wd", "wd", 'maxlength="16" data-optional="1"'))}${field("staged-evidence", "Evidence URL", input("staged-evidence", "evidenceUrl", 'type="url" required maxlength="2000"'))}`,
  });
  const submit = form({
    id: "staged-submit",
    action: "/api/admin/catalog/staged-sources/{id}/submit",
    confirm: "Submit this source for owner approval?",
    submit: "Submit for enrollment",
    fields: field("staged-submit-id", "Staged source id", input("staged-submit-id", "id", 'required maxlength="80" data-path="1"')),
  });
  return `<h1 class="page-title">Staged sources</h1><p class="owner-note">Give the company, hiring system and an https evidence URL, plus a board URL or a token. Workday also needs the tenant and cluster, such as wd5. The employer domain defaults to the evidence host. Submitting a staged row creates an enrollment approval. The crawler creates the board when a crawl reaches that identity. Fifty at a time.</p>${rows === null ? degraded("Staged sources", "staged") : table("Staged sources", ["Id", "Company", "Hiring system", "URL", "Evidence", "Status"], body)}${nextLink("staged", slot?.value, new URLSearchParams())}${create}${submit}`;
}

function renderBulk(): string {
  return `<h1 class="page-title">Bulk proposals</h1><p class="owner-note">Hide, restore, quarantine or release up to 500 targets. This creates an approval. It does not change the catalog by itself.</p>${form({
    id: "bulk",
    action: "/api/admin/catalog/bulk",
    confirm: "Submit this bulk change for owner approval?",
    submit: "Propose bulk change",
    fields: `${field("bulk-action", "Action", `<select id="bulk-action" name="action" required><option value="hide">hide</option><option value="restore">restore</option><option value="quarantine">quarantine</option><option value="release">release</option></select>`)}${field("bulk-targets", "Targets, one id per line", `<textarea id="bulk-targets" name="targets" required rows="6" maxlength="20000" aria-describedby="bulk-targets-hint"></textarea><p id="bulk-targets-hint" class="owner-note">Up to 500 ids.</p>`)}`,
  })}`;
}

function renderCrawl(slot: Slot | undefined): string {
  if (slot === undefined || !slot.ok || !isRecord(slot.value)) {
    return `<h1 class="page-title">Live progress</h1>${degraded("Live progress", "crawl")}`;
  }
  const item = slot.value;
  const rows = [
    ["Running", boolCell(item.running)],
    ["Paused", boolCell(item.paused)],
    ["Boards done", esc(typeof item.boardsDone === "number" ? String(item.boardsDone) : "Not available")],
    ["Boards total", esc(typeof item.boardsTotal === "number" ? String(item.boardsTotal) : "Not available")],
    ["Activity", esc(item.activity == null ? "Not available" : when(item.activity))],
    ["Updated", esc(when(item.updatedAt))],
  ];
  return `<h1 class="page-title">Live progress</h1><p class="owner-note">This is the catalog lease and current activity. The admin site never contacts the crawl host.</p>${table("Live progress", ["Field", "Value"], rows.map(([label, value]) => [esc(label ?? ""), value ?? ""]))}`;
}

function runRows(rows: Record<string, unknown>[]): string[][] {
  return rows.map((item) => {
    const id = ident(item.id) ?? "";
    const published = isRecord(item.published)
      ? `${countCell(item.published.new)} new · ${countCell(item.published.updated)} updated · ${countCell(item.published.closed)} closed`
      : "Not available";
    const failures = Array.isArray(item.failures) ? String(item.failures.length) : "Not available";
    const link = id === "" ? "Hidden" : esc(id);
    return [link, esc(when(item.startedAt)), esc(when(item.finishedAt)), cell(item.status), esc(published), esc(failures)];
  });
}

function renderRuns(slot: Slot | undefined, query: URLSearchParams): string {
  const rows = listRows(slot);
  return `<h1 class="page-title">Runs</h1><p class="owner-note">Each run records published changes and board failures.</p>${rows === null ? degraded("Runs", "runs") : table("Crawl runs", ["Id", "Started", "Finished", "Status", "Published", "Failures"], runRows(rows))}${nextLink("runs", slot?.value, query)}`;
}

function renderFailures(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const flat: string[][] = [];
  for (const run of rows ?? []) {
    const failures = Array.isArray(run.failures) ? run.failures.filter(isRecord) : [];
    for (const failure of failures.slice(0, 50)) {
      flat.push([esc(ident(run.id) ?? "Hidden"), esc(failure.boardId == null ? "Not available" : ident(failure.boardId) ?? "Hidden"), cell(failure.boardName), esc(noteText(failure.reason) || "Not available")]);
    }
  }
  return `<h1 class="page-title">Board failures</h1><p class="owner-note">Failures recorded on the latest runs. A missing list is not a run with zero failures.</p>${rows === null ? degraded("Board failures", "failures") : table("Board failures", ["Run", "Board", "Name", "Reason"], flat)}`;
}

function renderChanges(slot: Slot | undefined): string {
  const rows = listRows(slot);
  const body = (rows ?? []).map((item) => {
    const published = isRecord(item.published) ? item.published : {};
    return [esc(ident(item.id) ?? "Hidden"), esc(countCell(published.new)), esc(countCell(published.updated)), esc(countCell(published.closed))];
  });
  return `<h1 class="page-title">Published changes</h1><p class="owner-note">New, updated and closed jobs recorded for each run.</p>${rows === null ? degraded("Published changes", "changes") : table("Published changes", ["Run", "New", "Updated", "Closed"], body)}`;
}

function renderRequests(slot: Slot | undefined, session: AdminSession): string {
  const rows = listRows(slot);
  const body = (rows ?? []).map((item) => [esc(ident(item.id) ?? "Hidden"), cell(item.type), esc(ident(item.boardId) ?? ""), cell(item.status), esc(noteText(item.reason)), esc(when(item.at))]);
  const retry = allowed(session, "crawl.retry") ? form({
    id: "crawl-retry",
    action: "/api/admin/crawl/requests",
    confirm: "Queue a retry for this board?",
    submit: "Queue retry",
    fields: `${field("crawl-retry-type", "Type", `<input id="crawl-retry-type" name="type" value="retry_board" readonly>`)}${field("crawl-retry-board", "Board id", input("crawl-retry-board", "boardId", 'required maxlength="80"'))}`,
  }) : "";
  const stop = allowed(session, "crawl.stop") ? form({
    id: "crawl-stop",
    action: "/api/admin/crawl/requests",
    confirm: "Ask the crawler to stop after the boards already in flight?",
    submit: "Request graceful stop",
    fields: field("crawl-stop-type", "Type", `<input id="crawl-stop-type" name="type" value="graceful_stop" readonly>`),
  }) : "";
  const cancel = allowed(session, "crawl.cancel") ? form({
    id: "crawl-cancel",
    action: "/api/admin/crawl/requests/{id}/cancel",
    confirm: "Cancel this queued request?",
    submit: "Cancel request",
    fields: field("crawl-cancel-id", "Request id", input("crawl-cancel-id", "id", 'required maxlength="80" data-path="1"')),
  }) : "";
  return `<h1 class="page-title">Control requests</h1><p class="owner-note">A retry names one enabled, unquarantined board that is not still waiting to be enrolled. Three counted retries are allowed for a board on one Asia/Kolkata day, and at most 10 requests can be queued. A further retry or queued request is refused for a minute. A retry is refused while scheduled crawls are paused. A graceful stop can still be queued. Cancel applies only while the request is still queued.</p>${rows === null ? degraded("Control requests", "requests") : table("Control requests", ["Id", "Type", "Board", "Status", "Reason", "When"], body)}${retry}${stop}${cancel}`;
}

function renderSection(id: string, slots: Record<string, Slot>, session: AdminSession, query: URLSearchParams): string {
  const slot = slots.list;
  if (id === "staff") return renderStaff(slot, session);
  if (id === "roles") return renderRoles(slot);
  if (id === "audit") return renderAudit(slot, query);
  if (id === "approvals") return renderApprovals(slot, slots.detail, session, query);
  if (id === "controls") return renderControls(slot);
  if (id === "settings") return renderSettings(slot);
  if (id === "announcements") return renderAnnouncements(slot, session);
  if (id === "sessions") return renderSessions(slot);
  if (id === "backup-codes") return renderBackup();
  if (id === "lookup") return renderLookup(slots.account, slots.events, session, query);
  if (id === "invites") return renderInvites(slot);
  if (id === "privacy") return renderPrivacy(slot, session);
  if (id === "jobs") return renderJobs(slot, slots.detail, session, query);
  if (id === "boards" || id === "quarantine") return renderBoards(slot, slots.detail, session, query, id);
  if (id === "reports") return renderReports(slot, query);
  if (id === "staged") return renderStaged(slot);
  if (id === "bulk") return renderBulk();
  if (id === "crawl") return renderCrawl(slots.status);
  if (id === "runs") return renderRuns(slot, query);
  if (id === "failures") return renderFailures(slot);
  if (id === "changes") return renderChanges(slot);
  if (id === "requests") return renderRequests(slot, session);
  return degraded("This section", "dashboard");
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
    } catch { /* an error body is never rendered */ }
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
  return { ok: got.status >= 200 && got.status < 300 && got.value !== null, value: got.value };
}

async function loadSlots(id: string, query: URLSearchParams, read: AdminRead): Promise<Record<string, Slot>> {
  if (id === "backup-codes" || id === "bulk") return {};
  if (id === "lookup") {
    const params = new URLSearchParams();
    const accountId = ident(query.get("id"), 40);
    const email = clip(query.get("email"), 320);
    if (accountId) params.set("id", accountId);
    else if (email) params.set("email", email);
    if ([...params.keys()].length === 0) return {};
    const path = `/api/admin/accounts/lookup?${params.toString()}`;
    const account = await readJson(read, path);
    let events: Slot = { ok: false, value: null };
    if (account.ok && isRecord(account.value)) {
      const found = ident(account.value.accountId, 40);
      if (found) events = await readJson(read, `/api/admin/accounts/${found}/email-events`);
    }
    return { account, events };
  }
  const jobs: { name: string; path: string }[] = [];
  const detailId = ident(query.get("id"));
  if (id === "dashboard") jobs.push({ name: "overview", path: "/api/admin/overview" });
  if (id === "staff" || id === "roles") jobs.push({ name: "list", path: "/api/admin/staff" });
  if (id === "audit") jobs.push({ name: "list", path: withQuery("/api/admin/audit", query, ["actor", "action", "target", "from", "to", "cursor"]) });
  if (id === "approvals") {
    jobs.push({ name: "list", path: withQuery("/api/admin/approvals", query, ["status", "cursor"]) });
    if (detailId) jobs.push({ name: "detail", path: `/api/admin/approvals/${detailId}` });
  }
  if (id === "controls") jobs.push({ name: "list", path: "/api/admin/controls" });
  if (id === "settings") jobs.push({ name: "list", path: "/api/admin/settings" });
  if (id === "announcements") jobs.push({ name: "list", path: "/api/admin/announcements" });
  if (id === "sessions") jobs.push({ name: "list", path: "/api/admin/sessions" });
  if (id === "invites") jobs.push({ name: "list", path: "/api/admin/invites" });
  if (id === "privacy") jobs.push({ name: "list", path: "/api/admin/privacy-requests" });
  if (id === "jobs") {
    jobs.push({ name: "list", path: withQuery("/api/admin/catalog/jobs", query, ["q", "company", "board", "state", "cursor"]) });
    if (detailId) jobs.push({ name: "detail", path: `/api/admin/catalog/jobs/${detailId}` });
  }
  if (id === "boards" || id === "quarantine") {
    const boardQuery = new URLSearchParams(query);
    if (id === "quarantine" && boardQuery.get("state") === null) boardQuery.set("state", "quarantined");
    jobs.push({ name: "list", path: withQuery("/api/admin/catalog/boards", boardQuery, ["state", "cursor"]) });
    if (detailId) jobs.push({ name: "detail", path: `/api/admin/catalog/boards/${detailId}` });
  }
  if (id === "reports") jobs.push({ name: "list", path: withQuery("/api/admin/catalog/reports", query, ["status", "cursor"]) });
  if (id === "staged") jobs.push({ name: "list", path: withQuery("/api/admin/catalog/staged-sources", query, ["cursor"]) });
  if (id === "crawl") jobs.push({ name: "status", path: "/api/admin/crawl/status" });
  if (id === "runs" || id === "failures" || id === "changes") jobs.push({ name: "list", path: withQuery("/api/admin/crawl/runs", query, ["cursor"]) });
  if (id === "requests") jobs.push({ name: "list", path: "/api/admin/crawl/requests" });
  const slots: Record<string, Slot> = {};
  await Promise.all(jobs.map(async (job) => { slots[job.name] = await readJson(read, job.path); }));
  return slots;
}

function sectionFailed(id: string, slots: Record<string, Slot>, query: URLSearchParams): boolean {
  if (id === "backup-codes" || id === "bulk") return false;
  if (id === "lookup") return (query.get("email") !== null || query.get("id") !== null) && slots.account?.ok !== true;
  if (id === "crawl") return slots.status?.ok !== true;
  if (id === "dashboard") {
    const overview = slots.overview;
    if (overview === undefined || !overview.ok) return true;
    return parseOwnerOverview(overview.value) === null;
  }
  if ((id === "approvals" || id === "jobs" || id === "boards" || id === "quarantine") && query.get("id") !== null && slots.detail?.ok !== true) return true;
  return slots.list?.ok !== true;
}

function dashboardPanel(slot: Slot | undefined): string {
  if (slot === undefined || !slot.ok) return ownerDashboardMain({ kind: "unavailable" });
  const parsed = parseOwnerOverview(slot.value);
  if (parsed === null) return ownerDashboardMain({ kind: "unavailable" });
  return ownerDashboardMain({ kind: "ready", overview: parsed });
}

export async function decideAdmin(input: {
  section: string;
  fragment: boolean;
  query: URLSearchParams;
  now: number;
  read: AdminRead;
}): Promise<AdminDecision> {
  const sessionGot = await take(await input.read("/api/admin/session"));
  if (sessionGot.status === 404) {
    return input.section === "" ? { kind: "legacy" } : { kind: "redirect", location: "/admin" };
  }
  if (sessionGot.status === 0) {
    return input.fragment
      ? { kind: "fragment", status: 503, html: renderSuiteUnavailable() }
      : { kind: "page", status: 503, title: "Admin suite unavailable", main: renderSuiteUnavailable() };
  }
  const code = isRecord(sessionGot.value) && typeof sessionGot.value.code === "string" ? sessionGot.value.code : "";
  if (sessionGot.status === 401 && code === "admin_mode_required") {
    const main = renderLocked({ mode: "locked", owner: false, roles: [], permissions: [], twoStepOn: true, idleExpiresAt: null, expiresAt: null, stepUpUntil: null });
    return input.fragment
      ? { kind: "fragment", status: 401, html: main }
      : { kind: "page", status: 200, title: "Admin mode is locked", main };
  }
  if (sessionGot.status === 401) return { kind: "redirect", location: "/signin?next=%2Fadmin" };
  if (code === "account_unavailable") return { kind: "redirect", location: "/signin?next=%2Fadmin&notice=account_unavailable" };
  if (sessionGot.status === 403) {
    return input.fragment
      ? { kind: "fragment", status: 403, html: renderDenied() }
      : { kind: "page", status: 403, title: "This page isn't available", main: renderDenied() };
  }
  const session = sessionGot.status === 200 ? parseAdminSession(sessionGot.value) : null;
  if (session === null) {
    return input.fragment
      ? { kind: "fragment", status: 503, html: renderSuiteUnavailable() }
      : { kind: "page", status: 503, title: "Admin suite unavailable", main: renderSuiteUnavailable() };
  }
  if (session.mode === "locked") {
    const main = renderLocked(session);
    return input.fragment
      ? { kind: "fragment", status: 401, html: main }
      : { kind: "page", status: 200, title: "Admin mode is locked", main };
  }
  const expiry = adminExpiry(session, input.now);
  if (!session.owner && visibleNav(session).length === 0) {
    const main = renderDenied();
    return input.fragment
      ? { kind: "fragment", status: 403, html: main }
      : { kind: "page", status: 403, title: "This page isn't available", main };
  }
  const nav = visibleNav(session);
  const requested = input.section === "" ? (nav.find((item) => item.id === "dashboard")?.id ?? nav[0]?.id ?? "") : input.section;
  if (requested === "" || !canSee(session, requested)) {
    return input.fragment
      ? { kind: "fragment", status: 403, html: `<p>This section isn't available for this account.</p>` }
      : { kind: "page", status: 403, title: "This page isn't available", main: renderDenied() };
  }
  if (expiry !== null) {
    const main = renderOpen(session, requested, "", input.now);
    return input.fragment
      ? { kind: "fragment", status: 401, html: `<h1>Admin mode is locked</h1><p>${esc(expiryCopy(expiry))}</p>` }
      : { kind: "page", status: 200, title: "Admin mode is locked", main };
  }
  const slots = await loadSlots(requested, input.query, input.read);
  if (input.fragment && sectionFailed(requested, slots, input.query)) {
    return { kind: "fragment", status: 503, html: `<p>This section is temporarily unavailable. What you were looking at is still here.</p>` };
  }
  const panel = requested === "dashboard" ? dashboardPanel(slots.overview) : renderSection(requested, slots, session, input.query);
  const html = `${deadlines(session)}${panel}`;
  if (input.fragment) return { kind: "fragment", status: 200, html };
  return { kind: "page", status: 200, title: "Admin suite", main: renderOpen(session, requested, panel, input.now) };
}
