import assert from "node:assert/strict";
import { test } from "node:test";
import { forwardAccount } from "./accounts.ts";
import { formatTrackerDate, groupTrackerEntries, trackerLink, trackerTimeline } from "./tracker.ts";

test("tracker groups applications by workflow status and preserves their within-status order", () => {
  const rows = [
    { id: "third", status: "interview" }, { id: "first", status: "saved" },
    { id: "second", status: "interview" }, { id: "last", status: "no_reply" },
  ];
  const groups = groupTrackerEntries(rows);
  assert.deepEqual(groups.map(group => group.status), [
    "saved", "applied", "assessment", "interview", "offer", "rejected", "withdrawn", "no_reply",
  ]);
  assert.deepEqual(groups[3]?.entries.map(entry => entry.id), ["third", "second"]);
  assert.deepEqual(groups[7]?.entries, [rows[3]]);
});

test("tracker links accept HTTP and HTTPS host URLs without credentials", () => {
  assert.equal(trackerLink("https://example.test/role"), "https://example.test/role");
  assert.equal(trackerLink("http://example.test/"), "http://example.test/");
  for (const value of [null, "", "/role", "//example.test", "javascript:alert(1)", "https://fake@example.test"]) {
    assert.equal(trackerLink(value), null, String(value));
  }
});

test("tracker timeline sorts by display date and preserves recording order for ties", () => {
  const timeline = [
    { status: "saved", changedOn: "2026-12-05" },
    { status: "applied", changedOn: "2026-12-05" },
    { status: "rejected", changedOn: "2026-12-05" },
  ];
  const display = (appliedOn: string | null) => trackerTimeline({ appliedOn, timeline })
    .map(({ status, date }) => status + " · " + formatTrackerDate(date));
  assert.deepEqual(display("2026-11-09"), ["rejected · 5 Dec 2026", "saved · 5 Dec 2026", "applied · 9 Nov 2026"]);
  assert.deepEqual(display(null), ["rejected · 5 Dec 2026", "applied · 5 Dec 2026", "saved · 5 Dec 2026"]);
  assert.deepEqual(timeline.map(({ status, changedOn }) => [status, changedOn]), [
    ["saved", "2026-12-05"], ["applied", "2026-12-05"], ["rejected", "2026-12-05"],
  ]);
});

test("tracker private routes reject query parameters and cross-origin writes before forwarding", async () => {
  const origin = "https://naukri247.tech";
  const env = { NAUKRI247_PUBLIC_ORIGIN: origin, NAUKRI247_API_ORIGIN: "https://api.example.test" };
  const upstream = async () => { throw new Error("Unexpected upstream"); };
  const endpoint = origin + "/api/tracker/jobs/9001";
  const write = new Request(endpoint, { method: "PUT", headers: { origin: "https://other.example.test" } });
  assert.equal((await forwardAccount(write, env, upstream)).status, 403);
  assert.equal((await forwardAccount(new Request(endpoint + "?notes=fixture"), env, upstream)).status, 400);
  assert.equal((await forwardAccount(new Request(endpoint, { method: "POST", headers: { origin } }), env, upstream)).status, 404);
});
