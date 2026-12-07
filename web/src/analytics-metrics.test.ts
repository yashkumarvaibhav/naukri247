import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import {
  ACTIVITY_METRIC_DEFINITIONS,
  ActivityInputError,
  addIstDays,
  computeActivityMetrics,
  istDayFromInstant,
  type ActivityReport,
  type RetentionMetric,
} from "./analytics-metrics.ts";

const example = JSON.parse(readFileSync(new URL("../fixtures/analytics/example-activity.json", import.meta.url), "utf8")) as unknown;
const proposal = readFileSync(new URL("../../docs/analytics-collection-proposal.md", import.meta.url), "utf8");
const reportDoc = readFileSync(new URL("../../docs/reports/admin-analytics-metrics.md", import.meta.url), "utf8");
const workerEntry = readFileSync(new URL("./index.ts", import.meta.url), "utf8");
const privacyNotice = readFileSync(new URL("./render.ts", import.meta.url), "utf8");

function daysInclusive(start: string, end: string): string[] {
  const days: string[] = [];
  for (let day = start; day <= end; day = addIstDays(day, 1)) days.push(day);
  return days;
}

function input(partial: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    reportDay: "2026-12-07",
    observedDays: daysInclusive("2026-11-08", "2026-12-07"),
    signupObservedDays: daysInclusive("2026-11-08", "2026-12-07"),
    events: [],
    signups: [],
    ...partial,
  };
}

function retention(rows: RetentionMetric[], day: string, horizon: "D1" | "D7"): RetentionMetric {
  const found = rows.find((row) => row.cohortDay === day && row.horizon === horizon);
  assert.ok(found, `${day} ${horizon}`);
  return found;
}

function dayTotals(report: ActivityReport, day: string): ActivityReport["dailyEvents"][number] {
  const found = report.dailyEvents.find((row) => row.day === day);
  assert.ok(found, day);
  return found;
}

test("IST calendar days change at 00:00 IST, including month boundaries", () => {
  assert.equal(istDayFromInstant("2026-11-07T18:29:59.999Z"), "2026-11-07");
  assert.equal(istDayFromInstant("2026-11-07T18:30:00.000Z"), "2026-11-08");
  assert.equal(istDayFromInstant("2026-12-07T18:29:59.999Z"), "2026-12-07");
  assert.equal(istDayFromInstant("2026-12-07T18:30:00.000Z"), "2026-12-08");
  assert.equal(istDayFromInstant("2026-02-28T18:29:59.999Z"), "2026-02-28");
  assert.equal(istDayFromInstant("2026-02-28T18:30:00.000Z"), "2026-03-01");
  assert.equal(addIstDays("2026-03-01", -1), "2026-02-28");
  assert.equal(addIstDays("2024-02-28", 1), "2024-02-29");
  assert.equal(addIstDays("2026-12-07", -29), "2026-11-08");
  assert.equal(addIstDays("2026-12-07", -6), "2026-12-01");
});

test("example fixture reports distinct accounts, click counts, and retention states", () => {
  const report = computeActivityMetrics(example);
  assert.deepEqual(report.windows, {
    dau: { start: "2026-12-07", end: "2026-12-07", days: 1 },
    wau: { start: "2026-12-01", end: "2026-12-07", days: 7 },
    mau: { start: "2026-11-08", end: "2026-12-07", days: 30 },
  });
  assert.deepEqual(report.activeAccounts, {
    dau: { status: "measured", count: 5 },
    wau: { status: "measured", count: 7 },
    mau: { status: "measured", count: 9 },
    dauOverMau: { status: "measured", numerator: 5, denominator: 9 },
  });
  assert.equal(report.dailyEvents.length, 30);
  assert.deepEqual(dayTotals(report, "2026-12-07"), {
    day: "2026-12-07",
    observation: "measured",
    pageViews: 2,
    submittedSearches: 1,
    jobOpens: 0,
    applyClicks: 3,
    saves: 1,
    trackerActions: 1,
  });
  assert.deepEqual(dayTotals(report, "2026-12-05"), {
    day: "2026-12-05",
    observation: "measured",
    pageViews: 0,
    submittedSearches: 0,
    jobOpens: 0,
    applyClicks: 0,
    saves: 0,
    trackerActions: 0,
  });
  assert.equal(dayTotals(report, "2026-11-08").observation, "measured");
  assert.equal(report.dailyEvents.some((row) => row.day === "2026-11-07"), false);

  const repeat = report.retention.repeatActivity;
  assert.deepEqual(retention(repeat, "2026-11-30", "D1").rate, { status: "measured", numerator: 2, denominator: 3 });
  assert.deepEqual(retention(repeat, "2026-11-30", "D7").rate, { status: "measured", numerator: 1, denominator: 3 });
  assert.deepEqual(retention(repeat, "2026-11-08", "D1").rate, { status: "measured", numerator: 0, denominator: 2 });
  assert.deepEqual(retention(repeat, "2026-12-06", "D1").rate, { status: "measured", numerator: 1, denominator: 1 });
  assert.equal(retention(repeat, "2026-12-07", "D1").rate.status, "immature");
  assert.equal(retention(repeat, "2026-12-06", "D7").rate.status, "immature");
  assert.deepEqual(retention(repeat, "2026-12-05", "D1").rate, { status: "undefined", reason: "zero_denominator" });

  const signup = report.retention.signupCohort;
  assert.deepEqual(retention(signup, "2026-11-30", "D1").rate, { status: "measured", numerator: 1, denominator: 2 });
  assert.deepEqual(retention(signup, "2026-11-30", "D7").rate, { status: "measured", numerator: 1, denominator: 2 });
  assert.deepEqual(retention(signup, "2026-11-08", "D1").rate, { status: "undefined", reason: "zero_denominator" });
  assert.deepEqual(retention(signup, "2026-12-06", "D1").rate, { status: "measured", numerator: 1, denominator: 1 });
  assert.equal(retention(signup, "2026-12-07", "D7").retained.status, "immature");
  assert.deepEqual(retention(signup, "2026-12-05", "D1"), {
    kind: "signup_cohort",
    cohortDay: "2026-12-05",
    horizon: "D1",
    returnDay: "2026-12-06",
    denominator: { status: "measured", count: 0 },
    retained: { status: "measured", count: 0 },
    rate: { status: "undefined", reason: "zero_denominator" },
  });

  const encoded = JSON.stringify(report);
  for (const token of ["acct-", "evt-", "dev-", "search text", "password", "applications"]) {
    assert.equal(encoded.includes(token), false, token);
  }
});

test("a missing activity day is not a measured zero, and it withholds partial windows", () => {
  const source = example as { observedDays: string[]; events: unknown[] };
  const sparse = {
    ...(example as object),
    observedDays: source.observedDays.filter((day) => day !== "2026-12-05"),
  };
  const report = computeActivityMetrics(sparse);
  assert.deepEqual(report.activeAccounts.dau, { status: "measured", count: 5 });
  assert.deepEqual(report.activeAccounts.wau, { status: "missing" });
  assert.deepEqual(report.activeAccounts.mau, { status: "missing" });
  assert.deepEqual(report.activeAccounts.dauOverMau, { status: "missing" });
  assert.deepEqual(dayTotals(report, "2026-12-05"), {
    day: "2026-12-05",
    observation: "missing",
    pageViews: null,
    submittedSearches: null,
    jobOpens: null,
    applyClicks: null,
    saves: null,
    trackerActions: null,
  });
  assert.equal(dayTotals(report, "2026-12-04").observation, "measured");
  const repeatGap = retention(report.retention.repeatActivity, "2026-12-05", "D1");
  assert.deepEqual(repeatGap.denominator, { status: "missing" });
  assert.deepEqual(repeatGap.rate, { status: "missing" });
  const returnGap = retention(report.retention.repeatActivity, "2026-12-04", "D1");
  assert.deepEqual(returnGap.denominator, { status: "measured", count: 0 });
  assert.deepEqual(returnGap.retained, { status: "missing" });
  assert.deepEqual(returnGap.rate, { status: "missing" });
});

test("an empty observed window is measured zero, and DAU/MAU is undefined when MAU is zero", () => {
  const report = computeActivityMetrics(input());
  assert.deepEqual(report.activeAccounts.dau, { status: "measured", count: 0 });
  assert.deepEqual(report.activeAccounts.wau, { status: "measured", count: 0 });
  assert.deepEqual(report.activeAccounts.mau, { status: "measured", count: 0 });
  assert.deepEqual(report.activeAccounts.dauOverMau, { status: "undefined", reason: "zero_denominator" });
  assert.equal(dayTotals(report, "2026-12-07").pageViews, 0);
});

test("zero DAU over a positive MAU is a measured ratio", () => {
  const report = computeActivityMetrics(input({
    events: [{ eventId: "evt-only-dec1", accountId: "acct-early", kind: "page_view", occurredAt: "2026-12-01T04:30:00.000Z" }],
  }));
  assert.deepEqual(report.activeAccounts.dau, { status: "measured", count: 0 });
  assert.deepEqual(report.activeAccounts.mau, { status: "measured", count: 1 });
  assert.deepEqual(report.activeAccounts.dauOverMau, { status: "measured", numerator: 0, denominator: 1 });
});

test("two devices and one account are one active user, and duplicate event ids count once", () => {
  const report = computeActivityMetrics(input({
    events: [
      { eventId: "evt-phone", accountId: "acct-one", kind: "apply_click", occurredAt: "2026-12-07T07:00:00.000Z", deviceId: "dev-phone" },
      { eventId: "evt-laptop", accountId: "acct-one", kind: "page_view", occurredAt: "2026-12-07T07:05:00.000Z", deviceId: "dev-laptop" },
      { eventId: "evt-laptop", accountId: "acct-one", kind: "page_view", occurredAt: "2026-12-07T07:05:00.000Z", deviceId: "dev-laptop" },
    ],
  }));
  assert.deepEqual(report.activeAccounts.dau, { status: "measured", count: 1 });
  const today = dayTotals(report, "2026-12-07");
  assert.equal(today.observation, "measured");
  if (today.observation === "measured") {
    assert.equal(today.applyClicks, 1);
    assert.equal(today.pageViews, 1);
    assert.equal(today.trackerActions, 0);
  }
});

test("activity outside the rolling windows is excluded, including the next IST midnight", () => {
  const report = computeActivityMetrics(input({
    observedDays: daysInclusive("2026-11-07", "2026-12-08"),
    events: [
      { eventId: "evt-before-mau", accountId: "acct-before", kind: "page_view", occurredAt: "2026-11-07T18:29:59.999Z" },
      { eventId: "evt-mau-start", accountId: "acct-edge", kind: "save", occurredAt: "2026-11-07T18:30:00.000Z" },
      { eventId: "evt-before-wau", accountId: "acct-prewau", kind: "job_open", occurredAt: "2026-11-30T18:29:59.999Z" },
      { eventId: "evt-wau-start", accountId: "acct-wau", kind: "job_open", occurredAt: "2026-11-30T18:30:00.000Z" },
      { eventId: "evt-dau-end", accountId: "acct-late", kind: "tracker_action", occurredAt: "2026-12-07T18:29:59.999Z" },
      { eventId: "evt-next-day", accountId: "acct-next", kind: "page_view", occurredAt: "2026-12-07T18:30:00.000Z" },
    ],
  }));
  assert.deepEqual(report.activeAccounts.dau, { status: "measured", count: 1 });
  assert.deepEqual(report.activeAccounts.wau, { status: "measured", count: 2 });
  assert.deepEqual(report.activeAccounts.mau, { status: "measured", count: 4 });
  assert.equal(report.dailyEvents.at(-1)?.day, "2026-12-07");
  assert.equal(report.dailyEvents.some((row) => row.day === "2026-12-08"), false);
});

test("a signup alone is not activity, and D7 stays immature until the return day", () => {
  const report = computeActivityMetrics(input({
    signups: [
      { accountId: "acct-new", signedUpAt: "2026-12-07T04:00:00.000Z" },
      { accountId: "acct-week", signedUpAt: "2026-11-30T04:00:00.000Z" },
    ],
    events: [
      { eventId: "evt-week-return", accountId: "acct-week", kind: "page_view", occurredAt: "2026-12-07T04:30:00.000Z" },
    ],
  }));
  assert.deepEqual(report.activeAccounts.dau, { status: "measured", count: 1 });
  const bornToday = retention(report.retention.signupCohort, "2026-12-07", "D7");
  assert.equal(bornToday.returnDay, "2026-12-14");
  assert.deepEqual(bornToday.denominator, { status: "measured", count: 1 });
  assert.deepEqual(bornToday.retained, { status: "immature" });
  assert.deepEqual(bornToday.rate, { status: "immature" });
  assert.deepEqual(retention(report.retention.signupCohort, "2026-11-30", "D7").rate, { status: "measured", numerator: 1, denominator: 1 });
  assert.deepEqual(retention(report.retention.repeatActivity, "2026-12-07", "D1").denominator, { status: "measured", count: 1 });
});

test("conflicting duplicates, unknown kinds, and forbidden fields produce no aggregate", () => {
  assert.throws(
    () => computeActivityMetrics(input({
      events: [
        { eventId: "evt-same", accountId: "acct-one", kind: "save", occurredAt: "2026-12-07T04:30:00.000Z" },
        { eventId: "evt-same", accountId: "acct-two", kind: "save", occurredAt: "2026-12-07T04:30:00.000Z" },
      ],
    })),
    (error: unknown) => error instanceof ActivityInputError && error.code === "duplicate_event" && error.message === "duplicate_event",
  );
  assert.throws(
    () => computeActivityMetrics(input({
      events: [{ eventId: "evt-bad", accountId: "acct-one", kind: "application_submitted", occurredAt: "2026-12-07T04:30:00.000Z" }],
    })),
    (error: unknown) => error instanceof ActivityInputError && error.code === "unknown_event_kind",
  );
  const leaked = "secret search text";
  assert.throws(
    () => computeActivityMetrics(input({
      events: [{ eventId: "evt-query", accountId: "acct-one", kind: "search_submit", occurredAt: "2026-12-07T04:30:00.000Z", searchText: leaked }],
    })),
    (error: unknown) => error instanceof ActivityInputError && error.code === "forbidden_field" && !error.message.includes(leaked),
  );
  assert.throws(
    () => computeActivityMetrics(input({
      events: [{ eventId: "evt-mail", accountId: "person@example.com", kind: "page_view", occurredAt: "2026-12-07T04:30:00.000Z" }],
    })),
    (error: unknown) => error instanceof ActivityInputError && error.code === "invalid_event",
  );
  assert.throws(
    () => computeActivityMetrics(input({
      observedDays: daysInclusive("2026-11-08", "2026-12-06"),
      events: [{ eventId: "evt-gap", accountId: "acct-one", kind: "page_view", occurredAt: "2026-12-07T04:30:00.000Z" }],
    })),
    (error: unknown) => error instanceof ActivityInputError && error.code === "unobserved_event",
  );
});

test("definitions name the active events, windows, and denominators", () => {
  assert.deepEqual(ACTIVITY_METRIC_DEFINITIONS.activeEvents, [
    "page_view",
    "search_submit",
    "job_open",
    "apply_click",
    "save",
    "tracker_action",
  ]);
  assert.match(ACTIVITY_METRIC_DEFINITIONS.windows.mau, /twenty-nine preceding/);
  assert.match(ACTIVITY_METRIC_DEFINITIONS.signupCohort, /signup itself is not activity/);
  assert.match(proposal, /allowlisted/);
  assert.match(proposal, /cookieless/);
  assert.match(proposal, /withdrawal/);
  assert.match(proposal, /no advertising or analytics trackers/);
  assert.match(proposal, /search text/);
  assert.match(proposal, /password/);
  assert.match(reportDoc, /DAU\/MAU/);
  assert.match(reportDoc, /5\/9/);
  assert.equal(workerEntry.includes("analytics-metrics"), false);
  assert.equal(privacyNotice.includes("This site uses no advertising or analytics trackers."), false);
  assert.match(privacyNotice, /Jobs activity is off by default/);
  assert.match(privacyNotice, /We do not add an analytics cookie/);
  assert.match(privacyNotice, /We do not use advertising trackers or third-party analytics\./);
});
