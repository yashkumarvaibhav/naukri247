/**
 * Signed-in activity metrics for a later admin view.
 * This module is not imported by the Worker. It reads no network, database, cookie, or production store.
 * Inputs are synthetic fixtures. Outputs are aggregate counts and metric states.
 */

export const ACTIVITY_TIMEZONE = "Asia/Kolkata" as const;

/** India has no daylight-saving time. Same offset as `checkedAge` in time.ts. */
const IST_OFFSET_MS = (5 * 60 + 30) * 60 * 1000;
const DAY_MS = 86_400_000;

export const ACTIVE_EVENT_KINDS = [
  "page_view",
  "search_submit",
  "job_open",
  "apply_click",
  "save",
  "tracker_action",
] as const;

export type ActiveEventKind = (typeof ACTIVE_EVENT_KINDS)[number];

export const WINDOW_DAYS = { dau: 1, wau: 7, mau: 30 } as const;

/**
 * Normative definitions for the calculator and the task report.
 * A signup does not make an account active. An Apply click is a click, not a submitted application.
 * The identity is the test account id. A device id does not split or merge accounts.
 * One event id is one event. Windows are inclusive IST calendar days ending on the report day.
 * A missing observation day is not zero. A ratio whose denominator was observed as zero is undefined, not zero.
 * Retention whose return day is after the report day is immature, not zero.
 */
export const ACTIVITY_METRIC_DEFINITIONS = {
  timezone: ACTIVITY_TIMEZONE,
  utcOffset: "+05:30",
  activeEvents: ACTIVE_EVENT_KINDS,
  windows: {
    dau: "The report day, one IST calendar day.",
    wau: "The report day and the six preceding IST calendar days.",
    mau: "The report day and the twenty-nine preceding IST calendar days.",
  },
  dauOverMau: "Numerator is DAU and denominator is MAU. Measured only when both windows are fully observed and MAU is greater than zero.",
  repeatActivity: "Denominator: distinct accounts active on the cohort IST day. Numerator: those also active on cohort+1 (D1) or cohort+7 (D7).",
  signupCohort: "Denominator: distinct accounts with a signup on the cohort IST day. Numerator: those active on the return day. The signup itself is not activity.",
  measuredZero: "Every required day was observed and the count is zero.",
  missing: "A required observation day is absent, so the metric is not reported as zero.",
  undefinedRatio: "The required days were observed and the denominator count is zero, so the ratio is not zero.",
  immature: "The retention return day is after the report day, so the rate is not reported as zero.",
} as const;

export class ActivityInputError extends Error {
  readonly code: string;

  constructor(code: string) {
    super(code);
    this.name = "ActivityInputError";
    this.code = code;
  }
}

export type CountMetric =
  | { status: "measured"; count: number }
  | { status: "missing" }
  | { status: "immature" };

export type RatioMetric =
  | { status: "measured"; numerator: number; denominator: number }
  | { status: "undefined"; reason: "zero_denominator" }
  | { status: "missing" }
  | { status: "immature" };

export type DailyEventTotals =
  | {
      day: string;
      observation: "measured";
      pageViews: number;
      submittedSearches: number;
      jobOpens: number;
      applyClicks: number;
      saves: number;
      trackerActions: number;
    }
  | {
      day: string;
      observation: "missing";
      pageViews: null;
      submittedSearches: null;
      jobOpens: null;
      applyClicks: null;
      saves: null;
      trackerActions: null;
    };

export interface RetentionMetric {
  kind: "repeat_activity" | "signup_cohort";
  cohortDay: string;
  horizon: "D1" | "D7";
  returnDay: string;
  denominator: CountMetric;
  retained: CountMetric;
  rate: RatioMetric;
}

export interface ActivityReport {
  reportDay: string;
  timezone: typeof ACTIVITY_TIMEZONE;
  windows: {
    dau: { start: string; end: string; days: 1 };
    wau: { start: string; end: string; days: 7 };
    mau: { start: string; end: string; days: 30 };
  };
  activeAccounts: {
    dau: CountMetric;
    wau: CountMetric;
    mau: CountMetric;
    dauOverMau: RatioMetric;
  };
  dailyEvents: DailyEventTotals[];
  retention: {
    repeatActivity: RetentionMetric[];
    signupCohort: RetentionMetric[];
  };
}

interface ActivityEvent {
  eventId: string;
  accountId: string;
  kind: ActiveEventKind;
  occurredAt: string;
  deviceId: string | null;
}

interface SignupRecord {
  accountId: string;
  signedUpAt: string;
}

interface ActivityInput {
  reportDay: string;
  observedDays: string[];
  signupObservedDays: string[];
  events: ActivityEvent[];
  signups: SignupRecord[];
}

const EVENT_KEYS = new Set(["eventId", "accountId", "kind", "occurredAt", "deviceId"]);
const SIGNUP_KEYS = new Set(["accountId", "signedUpAt"]);
const ROOT_KEYS = new Set(["reportDay", "observedDays", "signupObservedDays", "events", "signups"]);
const ACCOUNT_ID = /^acct-[a-z0-9-]{1,64}$/;
const EVENT_ID = /^evt-[a-z0-9-]{1,80}$/;
const DEVICE_ID = /^dev-[a-z0-9-]{1,64}$/;
const INSTANT = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,3})?(?:Z|[+-]\d{2}:\d{2})$/;
const KIND_SET = new Set<string>(ACTIVE_EVENT_KINDS);
const MAX_ROWS = 10_000;

const COUNT_FIELDS = {
  page_view: "pageViews",
  search_submit: "submittedSearches",
  job_open: "jobOpens",
  apply_click: "applyClicks",
  save: "saves",
  tracker_action: "trackerActions",
} as const;

type CountField = (typeof COUNT_FIELDS)[ActiveEventKind];

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function rejectUnknownKeys(value: Record<string, unknown>, allowed: Set<string>): void {
  for (const key of Object.keys(value)) {
    if (!allowed.has(key)) throw new ActivityInputError("forbidden_field");
  }
}

function requireString(value: unknown, code: string): string {
  if (typeof value !== "string" || value.length === 0) throw new ActivityInputError(code);
  return value;
}

export function isIstDay(day: string): boolean {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day);
  if (match === null) return false;
  const yearText = match[1];
  const monthText = match[2];
  const dayText = match[3];
  if (yearText === undefined || monthText === undefined || dayText === undefined) return false;
  const year = Number(yearText);
  const month = Number(monthText);
  const dayOfMonth = Number(dayText);
  const utc = new Date(Date.UTC(year, month - 1, dayOfMonth));
  return utc.getUTCFullYear() === year && utc.getUTCMonth() === month - 1 && utc.getUTCDate() === dayOfMonth;
}

export function addIstDays(day: string, delta: number): string {
  if (!isIstDay(day) || !Number.isInteger(delta)) throw new ActivityInputError("invalid_day");
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day);
  const yearText = match?.[1];
  const monthText = match?.[2];
  const dayText = match?.[3];
  if (yearText === undefined || monthText === undefined || dayText === undefined) throw new ActivityInputError("invalid_day");
  const utc = new Date(Date.UTC(Number(yearText), Number(monthText) - 1, Number(dayText) + delta));
  const month = String(utc.getUTCMonth() + 1).padStart(2, "0");
  const dayOfMonth = String(utc.getUTCDate()).padStart(2, "0");
  return `${utc.getUTCFullYear()}-${month}-${dayOfMonth}`;
}

/** IST calendar date for an absolute instant. */
export function istDayFromInstant(occurredAt: string): string {
  if (!INSTANT.test(occurredAt)) throw new ActivityInputError("invalid_instant");
  const ms = Date.parse(occurredAt);
  if (!Number.isFinite(ms)) throw new ActivityInputError("invalid_instant");
  const shifted = new Date(ms + IST_OFFSET_MS);
  const month = String(shifted.getUTCMonth() + 1).padStart(2, "0");
  const day = String(shifted.getUTCDate()).padStart(2, "0");
  return `${shifted.getUTCFullYear()}-${month}-${day}`;
}

function dayList(days: unknown, code: string): string[] {
  if (!Array.isArray(days)) throw new ActivityInputError(code);
  if (days.length > MAX_ROWS) throw new ActivityInputError("too_many_rows");
  const seen = new Set<string>();
  for (const day of days) {
    if (typeof day !== "string" || !isIstDay(day)) throw new ActivityInputError("invalid_day");
    if (seen.has(day)) throw new ActivityInputError("duplicate_day");
    seen.add(day);
  }
  return [...seen];
}

function parseEvent(value: unknown): ActivityEvent {
  if (!isRecord(value)) throw new ActivityInputError("invalid_event");
  rejectUnknownKeys(value, EVENT_KEYS);
  const eventId = requireString(value.eventId, "invalid_event");
  const accountId = requireString(value.accountId, "invalid_event");
  const kind = requireString(value.kind, "invalid_event");
  const occurredAt = requireString(value.occurredAt, "invalid_event");
  if (!EVENT_ID.test(eventId) || !ACCOUNT_ID.test(accountId) || !KIND_SET.has(kind)) {
    throw new ActivityInputError(EVENT_ID.test(eventId) && ACCOUNT_ID.test(accountId) ? "unknown_event_kind" : "invalid_event");
  }
  let deviceId: string | null = null;
  if (Object.hasOwn(value, "deviceId")) {
    deviceId = requireString(value.deviceId, "invalid_event");
    if (!DEVICE_ID.test(deviceId)) throw new ActivityInputError("invalid_event");
  }
  istDayFromInstant(occurredAt);
  return { eventId, accountId, kind: kind as ActiveEventKind, occurredAt, deviceId };
}

function parseSignup(value: unknown): SignupRecord {
  if (!isRecord(value)) throw new ActivityInputError("invalid_signup");
  rejectUnknownKeys(value, SIGNUP_KEYS);
  const accountId = requireString(value.accountId, "invalid_signup");
  const signedUpAt = requireString(value.signedUpAt, "invalid_signup");
  if (!ACCOUNT_ID.test(accountId)) throw new ActivityInputError("invalid_signup");
  istDayFromInstant(signedUpAt);
  return { accountId, signedUpAt };
}

function sameEvent(left: ActivityEvent, right: ActivityEvent): boolean {
  return left.accountId === right.accountId
    && left.kind === right.kind
    && left.occurredAt === right.occurredAt
    && left.deviceId === right.deviceId;
}

export function parseActivityInput(value: unknown): ActivityInput {
  if (!isRecord(value)) throw new ActivityInputError("invalid_input");
  rejectUnknownKeys(value, ROOT_KEYS);
  const reportDay = requireString(value.reportDay, "invalid_day");
  if (!isIstDay(reportDay)) throw new ActivityInputError("invalid_day");
  const observedDays = dayList(value.observedDays, "invalid_input");
  const signupObservedDays = dayList(value.signupObservedDays, "invalid_input");
  if (!Array.isArray(value.events) || !Array.isArray(value.signups)) throw new ActivityInputError("invalid_input");
  if (value.events.length > MAX_ROWS || value.signups.length > MAX_ROWS) throw new ActivityInputError("too_many_rows");
  const events = value.events.map(parseEvent);
  const signups = value.signups.map(parseSignup);
  const byId = new Map<string, ActivityEvent>();
  for (const event of events) {
    const prior = byId.get(event.eventId);
    if (prior === undefined) byId.set(event.eventId, event);
    else if (!sameEvent(prior, event)) throw new ActivityInputError("duplicate_event");
  }
  return { reportDay, observedDays, signupObservedDays, events: [...byId.values()], signups };
}

function windowDays(reportDay: string, length: number): string[] {
  const start = addIstDays(reportDay, -(length - 1));
  const days: string[] = [];
  for (let day = start; day <= reportDay; day = addIstDays(day, 1)) days.push(day);
  return days;
}

function measuredCount(count: number): CountMetric {
  return { status: "measured", count };
}

function ratioFromCounts(numerator: number, denominator: number): RatioMetric {
  if (denominator === 0) return { status: "undefined", reason: "zero_denominator" };
  return { status: "measured", numerator, denominator };
}

function emptyMeasuredDay(day: string): DailyEventTotals {
  return {
    day,
    observation: "measured",
    pageViews: 0,
    submittedSearches: 0,
    jobOpens: 0,
    applyClicks: 0,
    saves: 0,
    trackerActions: 0,
  };
}

function missingDay(day: string): DailyEventTotals {
  return {
    day,
    observation: "missing",
    pageViews: null,
    submittedSearches: null,
    jobOpens: null,
    applyClicks: null,
    saves: null,
    trackerActions: null,
  };
}

function countAccounts(days: string[], active: Map<string, Set<string>>): number {
  const ids = new Set<string>();
  for (const day of days) {
    const accounts = active.get(day);
    if (accounts === undefined) continue;
    for (const accountId of accounts) ids.add(accountId);
  }
  return ids.size;
}

function retainedCount(cohort: Set<string>, returned: Set<string> | undefined): number {
  let count = 0;
  for (const accountId of cohort) if (returned?.has(accountId)) count += 1;
  return count;
}

function retentionRows(
  kind: RetentionMetric["kind"],
  cohortDays: string[],
  reportDay: string,
  cohortObserved: Set<string>,
  activityObserved: Set<string>,
  cohorts: Map<string, Set<string>>,
  active: Map<string, Set<string>>,
): RetentionMetric[] {
  const rows: RetentionMetric[] = [];
  for (const cohortDay of cohortDays) {
    for (const horizon of [1, 7] as const) {
      const returnDay = addIstDays(cohortDay, horizon);
      const label = horizon === 1 ? "D1" : "D7";
      if (!cohortObserved.has(cohortDay)) {
        rows.push({
          kind,
          cohortDay,
          horizon: label,
          returnDay,
          denominator: { status: "missing" },
          retained: { status: "missing" },
          rate: { status: "missing" },
        });
        continue;
      }
      const denominator = cohorts.get(cohortDay)?.size ?? 0;
      if (returnDay > reportDay) {
        rows.push({
          kind,
          cohortDay,
          horizon: label,
          returnDay,
          denominator: measuredCount(denominator),
          retained: { status: "immature" },
          rate: { status: "immature" },
        });
        continue;
      }
      if (!activityObserved.has(returnDay)) {
        rows.push({
          kind,
          cohortDay,
          horizon: label,
          returnDay,
          denominator: measuredCount(denominator),
          retained: { status: "missing" },
          rate: { status: "missing" },
        });
        continue;
      }
      const retained = retainedCount(cohorts.get(cohortDay) ?? new Set<string>(), active.get(returnDay));
      rows.push({
        kind,
        cohortDay,
        horizon: label,
        returnDay,
        denominator: measuredCount(denominator),
        retained: measuredCount(retained),
        rate: ratioFromCounts(retained, denominator),
      });
    }
  }
  return rows;
}

function windowMetric(days: string[], observed: Set<string>, active: Map<string, Set<string>>): CountMetric {
  if (days.some((day) => !observed.has(day))) return { status: "missing" };
  return measuredCount(countAccounts(days, active));
}

export function computeActivityMetrics(value: unknown): ActivityReport {
  const input = parseActivityInput(value);
  const observed = new Set(input.observedDays);
  const signupObserved = new Set(input.signupObservedDays);
  const active = new Map<string, Set<string>>();
  const totals = new Map<string, Record<CountField, number>>();
  for (const event of input.events) {
    const day = istDayFromInstant(event.occurredAt);
    if (!observed.has(day)) throw new ActivityInputError("unobserved_event");
    let accounts = active.get(day);
    if (accounts === undefined) {
      accounts = new Set<string>();
      active.set(day, accounts);
    }
    accounts.add(event.accountId);
    let counts = totals.get(day);
    if (counts === undefined) {
      counts = { pageViews: 0, submittedSearches: 0, jobOpens: 0, applyClicks: 0, saves: 0, trackerActions: 0 };
      totals.set(day, counts);
    }
    const field = COUNT_FIELDS[event.kind];
    counts[field] += 1;
  }
  const signups = new Map<string, Set<string>>();
  for (const signup of input.signups) {
    const day = istDayFromInstant(signup.signedUpAt);
    if (!signupObserved.has(day)) throw new ActivityInputError("unobserved_signup");
    let accounts = signups.get(day);
    if (accounts === undefined) {
      accounts = new Set<string>();
      signups.set(day, accounts);
    }
    accounts.add(signup.accountId);
  }

  const dauDays = windowDays(input.reportDay, WINDOW_DAYS.dau);
  const wauDays = windowDays(input.reportDay, WINDOW_DAYS.wau);
  const mauDays = windowDays(input.reportDay, WINDOW_DAYS.mau);
  const dau = windowMetric(dauDays, observed, active);
  const wau = windowMetric(wauDays, observed, active);
  const mau = windowMetric(mauDays, observed, active);
  let dauOverMau: RatioMetric;
  if (dau.status !== "measured" || mau.status !== "measured") dauOverMau = { status: "missing" };
  else dauOverMau = ratioFromCounts(dau.count, mau.count);

  const dailyEvents = mauDays.map((day) => {
    if (!observed.has(day)) return missingDay(day);
    const counts = totals.get(day);
    if (counts === undefined) return emptyMeasuredDay(day);
    return { day, observation: "measured" as const, ...counts };
  });

  return {
    reportDay: input.reportDay,
    timezone: ACTIVITY_TIMEZONE,
    windows: {
      dau: { start: dauDays[0] ?? input.reportDay, end: input.reportDay, days: 1 },
      wau: { start: wauDays[0] ?? input.reportDay, end: input.reportDay, days: 7 },
      mau: { start: mauDays[0] ?? input.reportDay, end: input.reportDay, days: 30 },
    },
    activeAccounts: { dau, wau, mau, dauOverMau },
    dailyEvents,
    retention: {
      repeatActivity: retentionRows("repeat_activity", mauDays, input.reportDay, observed, observed, active, active),
      signupCohort: retentionRows("signup_cohort", mauDays, input.reportDay, signupObserved, observed, signups, active),
    },
  };
}
