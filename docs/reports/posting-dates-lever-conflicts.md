# Conflicting Lever sources at the 048 cutover

## Progress

- Started on `task/posting-dates-lever-conflicts` at `d9387efb4d6285f01716f9c38035ca650cadc770`.
- Pushed the dedicated store test first at `1a46b55785441063ce72df2cabc76625736236bb`. [Crawler run 52605135204](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52605135204) failed in [store setup](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52605135204/job/162780794168) before the new assertions. PostgreSQL reported SQLSTATE 42702 because both `id` and `id::text` were named `id` in the result. The other five jobs passed.
- Pushed `b64a98c85dd3b8b9dbc480ac19764a3be12f46dc` with the fixture order qualified as `j.id`. No expectations changed. [Crawler run 52606712236](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606712236) passed all six jobs. The [store package](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606712236/job/162786183017) passed under the race detector in 472.463 seconds. Crawl, remaining packages, samples, lint and both Linux builds passed.
- Only the test, this report and traceability are in scope. Product code and migrations are unchanged.

## Result

**No false vote reproduced.** Across all seven conflicts, the good source retained its private creation proof. The shared job kept an eligible legacy date and contributed zero votes. Four verified neighbours stayed Posted. Five verified neighbours clustered without the disputed job. Both the stored projection and one-row previews agreed on membership.

The previous `TestLegacyBeforeFetchAnd304` covered a mismatched stamp, mixed readers and a concordant duplicate in an already qualifying group. That left a gap at four votes with one good and one conflicting Lever link. The new test checks this boundary directly and also tests the reverse risk of counting links twice.

## Contract and cases

Under [SPEC §4](../SPEC.md#4-crawler-milestone-m1) and [the cutover rules](posting-dates-all.md#historical-cutover), every link must support a canonical Lever creation. A good link can retain its own proof even when its sibling disagrees. The job must then contribute zero votes. A retained, timely `legacy.posted_at` with unknown precision can still qualify for posting filters. Treating eligibility as a vote would incorrectly suppress the four verified neighbours.

[The test](../../crawler/internal/store/lever_conflicts_test.go) uses `migrateDateFixture` to populate 047 before running the real 048 migration. One invented employer has two Lever boards, 18 separate India days, 96 canonical jobs and 114 source links. Each day has one two-link job and single-link peers. The shared job is stamped at 19:00 UTC and its peers at 01:00 UTC the next day. They belong to the same India day. The UTC search day must survive unchanged.

| Scenario | Days | Expected votes and effect |
|---|---:|---|
| Three peers plus a concordant pair of links | 1 | Four votes across five links. All four jobs remain Posted. |
| Four peers plus a concordant pair | 1 | Five votes. All five become Online since at least. |
| Four peers plus concordant stamps exactly at discovery | 1 | Five votes. Equality qualifies. |
| Four peers plus concordant stamps 1 ms after discovery | 1 | Four votes. The late stamp stays raw, with no effective posting and all three flags false. |
| Four peers plus a conflicting pair | 7 | Four votes. No cluster. The disputed job keeps its timely legacy date. |
| Five peers plus a conflicting pair | 7 | Five votes. Only the five verified peers cluster. The disputed job remains eligible as legacy. |

The seven variations change the second source's apply URL, content hash, timestamp, each pair of those fields, and all three. The URL changes path in both raw and normalized fields. The timestamp moves forward by 1 ms within the same India day and stays before discovery. Title, employer and primary evidence stay fixed.

## Checks and limits

- Query `jobs.creation_day_counts` directly. Check both source proofs and the canonical proof through the store, including the original timestamps and null live facts. Check every job in `jobs.published_job_dates` against the expected kind, provenance, precision, day, raw and effective timestamps, publication instant, cluster and three eligibility flags.
- Compare both boards through `StoredPublication(..., false)`. Independently reassess an exact synthetic creation repeat for one peer and the shared job in separate one-row windows using `PublicationWindow`, `Assess` and `PlanPublication`. Shared rows require review and cannot authorize a write. Preview write eligibility is separate from the three posting flags.
- The day flag `after_first_seen` stays false for a same-day late clock. The store can retain kind `posted` and the preview can report that kind even when the effective timestamp is null. LJ-14 requires the reader to show discovery in this case. This store suite does not exercise API or Worker rendering.
- Scope is the historical cutover and read-only preview. There is no live prevalence estimate, network reader, recovery apply, expiry, undo or later source mutation in the new test. It varies neither title nor source key and does not isolate raw URL changes from normalization.

## Actions evidence

The existing task workflow selects the crawler on a test-file push. The final documentation-only change falls outside its path filters. Its store job uses disposable PostgreSQL 18 and runs `go test -timeout=25m -race ./internal/store` from `crawler/`. For a focused check in the same Actions environment, select `-run '^TestLegacyLeverConflicts$' -count=1 -v` in the store command. The workflow runs the full package without verbose subtest logs.

Local checks were limited to file inspection, formatting with `gofmt -w crawler/internal/store/lever_conflicts_test.go`, Git checks and Actions monitoring. No local build, test suite, database or crawler ran. Both workflows came from separate pushes. Neither was rerun.

The monitoring commands below used numeric IDs from `gh run list --branch task/posting-dates-lever-conflicts`. The job log supplied the fixture error.

```sh
gh run watch 52605135204 --interval 15 --exit-status
gh run view 52605135204 --json headSha,conclusion,jobs
gh api repos/yashkumarvaibhav/naukri247/actions/jobs/162780794168/logs
gh run watch 52606712236 --interval 20 --exit-status
gh run view 52606712236 --json headSha,conclusion,jobs
gh api repos/yashkumarvaibhav/naukri247/actions/jobs/162786183017/logs
```
