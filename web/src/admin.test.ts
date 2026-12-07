import assert from "node:assert/strict";
import test from "node:test";
import { parseOwnerOverview, ownerDashboardMain } from "./admin.ts";
import type { OwnerOverview } from "./admin.ts";

function sample(): OwnerOverview {
  const signupsByDay = Array.from({ length: 30 }, (_, index) => {
    const date = new Date(Date.UTC(2026, 10, 8 + index)).toISOString().slice(0, 10);
    return { date, count: index === 29 ? 2 : 0 };
  });
  return {
    generatedAt: "2026-12-07T12:00:00Z",
    windows: {
      days7: { start: "2026-12-01", end: "2026-12-07" },
      days30: { start: "2026-11-08", end: "2026-12-07" },
    },
    accounts: {
      verified: 5,
      newVerified: { days7: 2, days30: 2 },
      signInActivity: { days7: 1, days30: 3 },
      signupsByDay,
    },
    catalog: {
      jobs: 24,
      companies: 6,
      trackedCompanies: 7,
      fullTime: 20,
      internships: 4,
      updatedAt: "2026-12-07T08:15:00Z",
      boards: 9,
      systems: [
        { platform: "greenhouse", boards: 4 },
        { platform: "phenom", boards: 1 },
        { platform: "freshteam", boards: 1 },
        { platform: "lever", boards: 1 },
        { platform: "ashby", boards: 1 },
        { platform: "workable", boards: 1 },
      ],
    },
  };
}

function payload(overview: OwnerOverview, extra: Record<string, unknown> = {}): unknown {
  return {
    generatedAt: overview.generatedAt,
    timezone: "Asia/Kolkata",
    windows: overview.windows,
    accounts: overview.accounts,
    catalog: overview.catalog,
    ...extra,
  };
}

test("owner overview accepts the aggregate contract and rejects extra or shifted data", () => {
  const overview = sample();
  assert.deepEqual(parseOwnerOverview(payload(overview)), overview);
  assert.equal(parseOwnerOverview(payload(overview, { email: "secret@example.test" })), null);
  const shifted = structuredClone(overview);
  shifted.accounts.signupsByDay[0].date = "2026-11-09";
  assert.equal(parseOwnerOverview(payload(shifted)), null);
  const over = structuredClone(overview);
  over.accounts.signInActivity.days30 = 9;
  assert.equal(parseOwnerOverview(payload(over)), null);
  const leaked = structuredClone(overview);
  leaked.catalog = { email: "secret@example.test" } as unknown as OwnerOverview["catalog"];
  const dropped = parseOwnerOverview(payload(leaked));
  assert.equal(dropped?.catalog, null);
  assert.equal(dropped?.accounts.verified, 5);
  const empty = structuredClone(overview);
  empty.accounts.verified = 0;
  empty.accounts.newVerified = { days7: 0, days30: 0 };
  empty.accounts.signInActivity = { days7: 0, days30: 0 };
  empty.accounts.signupsByDay = empty.accounts.signupsByDay.map((row) => ({ ...row, count: 0 }));
  empty.catalog = { ...empty.catalog!, boards: 0, trackedCompanies: 0, systems: [] };
  assert.deepEqual(parseOwnerOverview(payload(empty))?.catalog?.systems, []);
});

test("dashboard states keep exact counts and omit personal data", () => {
  const ready = ownerDashboardMain({ kind: "ready", overview: sample() });
  assert.match(ready, /data-owner-state="ready"/);
  assert.match(ready, /Owner dashboard/);
  assert.match(ready, /Sign-in activity, 7 days/);
  assert.match(ready, /1 Dec 2026 – 7 Dec 2026 IST/);
  assert.match(ready, /8 Nov 2026 – 7 Dec 2026 IST/);
  assert.equal(ready.match(/<time /g)?.length, 30);
  assert.equal(ready.match(/class="signup-count"/g)?.length, 30);
  assert.match(ready, /class="signup-full sr-only">7 Dec 2026/);
  assert.match(ready, /class="kpi-value kpi-text">2026-12-07 13:45 IST/);
  assert.match(ready, /data-signup-days="30"/);
  assert.equal(ready.includes("No new verified accounts"), false);
  assert.match(ready, /Published jobs/);
  assert.match(ready, /Greenhouse/);
  assert.match(ready, /data-board-total="9"/);
  const counts = [...ready.matchAll(/data-boards="(\d+)"/g)].map((match) => Number(match[1]));
  assert.equal(counts.reduce((sum, count) => sum + count, 0), 9);
  assert.equal(ready.includes("@"), false);
  assert.equal(ready.includes("secret@example.test"), false);
  const zero = structuredClone(sample());
  zero.accounts.newVerified = { days7: 0, days30: 0 };
  zero.accounts.signupsByDay = zero.accounts.signupsByDay.map((row) => ({ ...row, count: 0 }));
  assert.match(ownerDashboardMain({ kind: "ready", overview: zero }), /No new verified accounts in these 30 IST days/);
  const missingFreshness = structuredClone(sample());
  if (missingFreshness.catalog) missingFreshness.catalog.updatedAt = null;
  assert.match(ownerDashboardMain({ kind: "ready", overview: missingFreshness }), /class="kpi-value kpi-text">Unavailable/);
  const bare = structuredClone(sample());
  bare.catalog = null;
  const unavailableCatalog = ownerDashboardMain({ kind: "ready", overview: bare });
  assert.match(unavailableCatalog, /Verified accounts/);
  assert.match(unavailableCatalog, /Published catalog is temporarily unavailable/);
  assert.equal(unavailableCatalog.includes("data-board-total"), false);
  const denied = ownerDashboardMain({ kind: "denied" });
  assert.match(denied, /data-owner-state="denied"/);
  assert.match(denied, /This page isn't available for this account/);
  assert.equal(denied.includes("Sign-in activity"), false);
  assert.equal(denied.includes("Published jobs"), false);
  assert.equal(denied.includes("Owner"), false);
  const unavailable = ownerDashboardMain({ kind: "unavailable" });
  assert.match(unavailable, /The owner dashboard is temporarily unavailable/);
});
