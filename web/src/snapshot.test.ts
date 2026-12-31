import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { employerApplyUrl } from "./apply.ts";
import { SnapshotError, loadPreview, parseSnapshot, parseOutageCatalog } from "./snapshot.ts";
import { postedLabel } from "./labels.ts";
import { formatIst } from "./time.ts";

const raw = JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8")) as {
  jobs: unknown[];
  schemaVersion: number;
};

test("snapshot and crawl times stay distinct in IST", () => {
  assert.equal(formatIst("2026-11-04T01:01:53.92181+00:00"), "2026-11-04 06:31 IST");
  assert.equal(formatIst("2026-11-03T02:56:21.941665+00:00"), "2026-11-03 08:26 IST");
});

test("apply links must be https without embedded credentials", () => {
  assert.equal(employerApplyUrl("https://example.com/jobs/1"), "https://example.com/jobs/1");
  assert.equal(employerApplyUrl("javascript:alert(1)"), null);
  assert.equal(employerApplyUrl("http://example.com/jobs/1"), null);
  assert.equal(employerApplyUrl("https://user:pass@example.com/job"), null);
  assert.equal(employerApplyUrl("https://localhost/job"), null);
});

test("the fixture is small and rejects fields this preview does not show", () => {
  const snapshot = parseSnapshot(raw);
  assert.ok(snapshot.jobs.length <= 40);
  assert.equal(snapshot.jobs.length, raw.jobs.length);
  const withSalary = structuredClone(raw) as { jobs: Record<string, unknown>[] };
  const first = withSalary.jobs[0];
  assert.ok(first);
  first.salary = "hidden";
  assert.throws(() => parseSnapshot(withSalary), SnapshotError);
  const withMode = structuredClone(raw) as { jobs: Record<string, unknown>[] };
  const second = withMode.jobs[0];
  assert.ok(second);
  second.workMode = "remote";
  assert.throws(() => parseSnapshot(withMode), SnapshotError);
});

test("duplicate ids and a mismatched meta count fail closed", () => {
  const cloned = structuredClone(raw) as { jobs: { id: string }[] };
  const first = cloned.jobs[0];
  const second = cloned.jobs[1];
  assert.ok(first && second);
  second.id = first.id;
  assert.throws(() => parseSnapshot(cloned), SnapshotError);
  const snapshot = parseSnapshot(raw);
  const loaded = loadPreview(raw, {
    sha256: "ab".repeat(32),
    jobCount: snapshot.jobs.length + 1,
    schemaVersion: 1,
    sourceName: "preview-snapshot.json",
  });
  assert.equal(loaded.ok, false);
});

test("old and extended saved copies survive rollback without inventing dates", () => {
  const stamp = "2026-12-26T12:00:00Z";
  const base = { ...(raw.jobs[0] as object), id: "1", postedAt: null, lastCheckedAt: stamp };
  const publication = { kind: "posted", source: "relative", precision: "month", value: "2025-10", approximate: true };
  const read = (job: unknown) => parseOutageCatalog({
    schemaVersion: 1, exportedAt: stamp, refreshedAt: stamp, jobCount: 1, jobs: [job],
  }, Date.parse(stamp)).jobs[0]!;
  assert.equal(read(base).publication, undefined);
  assert.deepEqual(read({ ...base, publication }).publication, publication);
  assert.equal(read(base).postedAt, null);
  for (const [precision, value] of [["month", "2025-10"], ["year", "2025"]]) {
    const literal = { ...publication, source: "datePosted", approximate: false, precision, value };
    assert.deepEqual(read({ ...base, publication: literal }).publication, literal);
    assert.throws(() => read({ ...base, publication: literal, postedAt: stamp }), SnapshotError);
  }
  for (const change of [{ value: "2025-13" }, { value: "2025-10-01" }, { value: "0000-10" }, { extra: true }])
    assert.throws(() => read({ ...base, publication: { ...publication, ...change } }), SnapshotError);
  assert.throws(() => read({ ...base, publication, postedAt: stamp }), SnapshotError);
});

test("v1 outage rows retain the same raw timestamp with or without legacy evidence", t => {
  const exportedAt = "2026-12-29T00:00:00Z";
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse(exportedAt) });
  const postedAt = "2026-12-05T18:30:00Z";
  const row = { ...(raw.jobs[0] as object), id: "1", postedAt, lastCheckedAt: exportedAt };
  const publication = { kind: "posted", source: "legacy.posted_at", precision: "unknown", value: "2026-12-06", approximate: false };
  const read = (job: object) => parseOutageCatalog({
    schemaVersion: 1, exportedAt, refreshedAt: exportedAt, jobCount: 1, jobs: [job],
  }, Date.parse(exportedAt)).jobs[0]!;
  const old = read(row);
  assert.equal(old.id, row.id);
  assert.equal(old.postedAt, postedAt);
  assert.equal(old.publication, undefined);
  assert.equal(postedLabel(read({ ...row, publication })), "Posted 2026-12-06 · 23 days ago");
  assert.equal(postedLabel(old), "Date unavailable");
});

test("catalog honors IST instants, literal employer days and strict evidence shapes", () => {
  const exportedAt = "2026-12-26T12:00:00Z";
  const base = { ...(raw.jobs[0] as object), id: "1", lastCheckedAt: exportedAt };
  const read = (postedAt: string | null, publication?: unknown) => parseOutageCatalog({
    schemaVersion: 1, exportedAt, refreshedAt: exportedAt, jobCount: 1,
    jobs: [{ ...base, postedAt, ...(publication ? { publication } : {}) }],
  }, Date.parse(exportedAt)).jobs[0]!;
  const before = "2026-11-30T18:29:59Z", after = "2026-11-30T18:30:00Z";
  for (const precision of ["instant", "unknown", "day"]) {
    const first = { kind: "posted", precision, value: "2026-11-30", approximate: false,
      source: precision === "unknown" ? "legacy.posted_at" : "datePosted" };
    const next = { ...first, value: "2026-12-01" };
    assert.deepEqual(read(before, first).publication, first);
    assert.throws(() => read(before, next), SnapshotError);
    const expected = precision === "day" ? first : next;
    assert.deepEqual(read(after, expected).publication, expected);
    assert.throws(() => read(after, precision === "day" ? next : first), SnapshotError);
    assert.throws(() => read(null, expected), SnapshotError);
    for (const source of ["legacy.greenhouse.updated_at", "dateUpdated", "lastEditedAt", "wordpress.modified_gmt"])
      assert.throws(() => read(after, { ...expected, source }), SnapshotError, source);
  }
  assert.equal(read(after).postedAt, after);
  const week = { kind: "posted", source: "relative", precision: "week", value: "2026-12-01", approximate: true };
  assert.deepEqual(read(null, week).publication, week);
  assert.throws(() => read(after, { ...week, approximate: false }), SnapshotError);
  assert.throws(() => read(null, { ...week, precision: "unknown" }), SnapshotError);
  assert.throws(() => read(null, { ...week, precision: "instant" }), SnapshotError);
});

test("only the private catalog accepts complete sibling metadata, including a partial group", () => {
  const exportedAt = "2026-12-26T12:00:00Z";
  const row = { ...(raw.jobs[0] as object), id: "108", lastCheckedAt: exportedAt, postedAt: null,
    publication: { kind: "first_seen", source: "first_seen_at", precision: "instant", value: "2026-12-25", approximate: false } };
  const read = (extra: object) => parseOutageCatalog({
    schemaVersion: 1, exportedAt, refreshedAt: exportedAt, partial: true, jobCount: 1, jobs: [{ ...row, ...extra }],
  }, Date.parse(exportedAt));
  const fields = { group: "8", openingRank: 15 };
  assert.equal(read(fields).jobs[0]?.openingRank, 15);
  assert.throws(() => parseSnapshot({ ...raw, jobs: [{ ...row, ...fields }] }), SnapshotError);
  for (const patch of [{ group: "8" }, { openingRank: 1 }, { ...fields, openingRank: 0 },
    { ...fields, openingRank: 3.5 }, { ...fields, group: "not-an-id" }, { ...fields, tracked: true }])
    assert.throws(() => read(patch), SnapshotError);
});
