import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { employerApplyUrl } from "./apply.ts";
import { SnapshotError, loadPreview, parseSnapshot, parseOutageCatalog } from "./snapshot.ts";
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
  for (const change of [{ value: "2025-13" }, { value: "2025-10-01" }, { approximate: false }, { extra: true }])
    assert.throws(() => read({ ...base, publication: { ...publication, ...change } }), SnapshotError);
  assert.throws(() => read({ ...base, publication, postedAt: stamp }), SnapshotError);
});
