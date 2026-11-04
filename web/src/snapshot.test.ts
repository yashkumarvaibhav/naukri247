import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { employerApplyUrl } from "./apply.ts";
import { REVIEW_SNAPSHOT_JOBS, REVIEW_SNAPSHOT_SCHEMA, REVIEW_SNAPSHOT_SHA256 } from "./review.ts";
import { SnapshotError, loadPreview, parseSnapshot } from "./snapshot.ts";
import { formatIst } from "./time.ts";

const raw = JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8")) as {
  jobs: unknown[];
  schemaVersion: number;
};

test("the review allowlist is the 2026-11-04 snapshot", () => {
  assert.equal(REVIEW_SNAPSHOT_SHA256, "51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2");
  assert.equal(REVIEW_SNAPSHOT_JOBS, 3494);
  assert.equal(REVIEW_SNAPSHOT_SCHEMA, 1);
});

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
