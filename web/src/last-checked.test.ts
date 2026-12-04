import assert from "node:assert/strict";
import test from "node:test";
import { checkedAge, checkedLabel } from "./time.ts";
import { visibleSavedJobs } from "./snapshot.ts";
import type { PreviewJob, PreviewSnapshot } from "./types.ts";

const beforeMidnight = Date.parse("2026-12-08T18:29:59Z");
const midnight = Date.parse("2026-12-08T18:30:00Z");

test("the note starts at four IST days and runs to the 14-day Workday window", () => {
  const checked = "2026-12-05T18:00:00Z";
  assert.equal(checkedLabel(checkedAge(checked, beforeMidnight)), "");
  assert.equal(checkedLabel(checkedAge(checked, midnight)), "Last checked 4 days ago");
  assert.equal(checkedLabel(checkedAge("2026-12-02T18:00:00Z", midnight)), "Last checked 7 days ago");
  // Only Workday jobs reach the page after day seven (the API hides the rest).
  assert.equal(checkedLabel(checkedAge("2026-12-01T18:00:00Z", midnight)), "Last checked 8 days ago");
  assert.equal(checkedLabel(checkedAge("2026-11-26T18:00:00Z", midnight)), "Last checked 13 days ago");
  assert.equal(checkedLabel(checkedAge("2026-11-25T18:00:00Z", midnight)), "Last checked 14 days ago");
  assert.equal(checkedLabel(checkedAge("2026-11-24T18:00:00Z", midnight)), "");
});

test("saved jobs age out from reads without new crawl data; missing evidence stays hidden", () => {
  const job: PreviewJob = {
    id: "old", title: "Engineer", company: "Acme", domains: ["software_it"],
    applyUrl: "https://example.com/job", postedAt: null, locations: [], experienceMin: null, experienceMax: null,
  };
  const snapshot: PreviewSnapshot = {
    schemaVersion: 1, exportedAt: "2026-12-02T00:00:00Z",
    lastFullCrawl: { finishedAt: "2026-12-02T00:00:00Z", boardsOk: 1, boardsFailed: 0, boardsNotModified: 0 },
    jobs: [job, { ...job, id: "confirmed", lastCheckedAt: "2026-12-01T18:29:59Z" }],
  };
  assert.deepEqual(visibleSavedJobs(snapshot, beforeMidnight).map(({ id }) => id), ["confirmed"]);
  assert.deepEqual(visibleSavedJobs(snapshot, midnight), []);
});
