import assert from "node:assert/strict";
import { test } from "node:test";
import { forwardAccount } from "./accounts.ts";
import { formatTrackerDate, groupTrackerEntries, localTrackerDate, trackerLink } from "./tracker.ts";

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

test("tracker formats stored days and reads today from the browser calendar", () => {
  assert.equal(formatTrackerDate("2026-11-09"), "9 Nov 2026");
  assert.equal(formatTrackerDate("2026-11-20"), "20 Nov 2026");
  assert.equal(localTrackerDate(new Date(2026, 10, 9, 23, 45)), "2026-11-09");
  assert.equal(localTrackerDate(new Date(2026, 11, 1, 0, 5)), "2026-12-01");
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
  for (const suffix of ["/timeline/3", "/no-reply-dismissal"]) {
    const mutation = origin + "/api/tracker/00000000-0000-0000-0000-000000000001" + suffix;
    assert.equal((await forwardAccount(new Request(mutation), env, upstream)).status, 404);
    assert.equal((await forwardAccount(new Request(mutation, { method: "PUT" }), env, upstream)).status, 403);
    const result = await forwardAccount(new Request(mutation, {
      method: "PUT", headers: { origin, "x-csrf-token": "fixture-csrf" },
    }), env, async (url, options) => {
      assert.equal(String(url), "https://api.example.test" + new URL(mutation).pathname);
      assert.equal(new Headers(options?.headers).get("x-csrf-token"), "fixture-csrf");
      return Response.json({ version: 4 });
    });
    assert.equal(result.status, 200);
    assert.equal(result.headers.get("cache-control"), "private, no-store");
  }
});
