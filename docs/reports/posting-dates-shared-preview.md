# Shared career JSON preview across migration 048

## Progress

**Passed.** The real 048 upgrade withheld all eleven raw stamps. The reviewed
window produced seven existence bounds and no freshness credit. Four controls
stayed unverified, including the hidden job. Undo restored the original state
and review token. No production defect surfaced in this fixture.

2026-12-30 · Started on `task/posting-dates-shared-preview` from
`925a62b827d73ebac98e2437d7754e9e5ca9dac1`. Pushed tests first at
`8610e10a672716c2f210eb9f83681d05e829f48e`.
[Crawler 52613991987](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52613991987)
failed before the [store test](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52613991987/job/162811185054)
could run. The new fixture supplied four arguments for five format verbs. Store,
samples and lint reported this error. Build, crawl and other passed.

Pushed `896b47eb6fac38c41a952edb383406a5b1b825fc` with the missing slug argument,
the writer's empty-array handling and a one-microsecond replay check.
[Crawler 52614841369](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52614841369)
failed only in [store](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52614841369/job/162814114114).
The aggregate 047 visibility assertion failed before 048. That assertion did
not identify the missing row. The generic Mobile Engineer control could fall
through to uncertain classification.

Pushed `e649b5306bb3d243aa74c2dfbd935d213445592e` with React Engineer for
that control, per-job diagnostics and separate counts for all three 047 views.
The expected ten visible jobs and one stale job are unchanged.
[Crawler 52616375505](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52616375505)
passed all six jobs. The [store job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52616375505/job/162819354926)
reported `ok` in 576.240 seconds for the full race-enabled store package.
The workflow does not print individual passing test names. Lint, crawl, samples,
other packages and the Linux amd64 and arm64 builds passed. These were three
distinct push runs. The subsequent report and traceability commit changes only
documentation, outside the task workflow's path filters.

## Test design

[SharedPreview047 and InsertShared047](../../crawler/internal/store/shared_preview_fixture_test.go)
reuse the Actions-only PostgreSQL 18 cutover fixture. The test installs migrations through
047, keeps source confirmation enabled and replaces the harness's example jobs.
The Quill HTTP test server supplies synthetic career JSON. A test applier captures the
ordinary reader's converted postings before the current writer. The fixture writes
representative predecessor columns, compressed descriptions, computed content hashes,
skill links and search rows. It checks the version and absence of both history tables
before calling `Store.Migrate` as the crawler role. Only 048 creates and fills the histories.

[TestSharedPreviewCutover](../../crawler/internal/store/shared_preview_test.go) gives
eleven distinct jobs one landing address, empty normalized URLs and requisitions,
and the same creation instant of `2024-02-01T18:30:00.123456Z`. Source IDs 101–111
and job IDs 11–21 are deliberately different. The response declares 99 jobs and
returns nine, with the seven qualifying rows in reverse order.

| Job IDs | Evidence in the reviewed response | Expected result |
|---|---|---|
| 11–17 | Seven direct UUIDs and independently matching jobs | Seven votes and seven `verify_legacy` bounds on 2024-02-02 in India |
| 18 | Description changed from Python to Java | `shared_review`, first seen |
| 19 | Extra null member | `shared_review`, first seen |
| 20 | Absent, existing confirmation current | `missing`, first seen |
| 21 | Absent, existing confirmation stale | `missing`, still hidden |

The ordinary incomplete-list path cannot apply. The opt-in preview must leave raw
storage, confirmation, both histories, all public projections and the undo ledger
unchanged. Replaying the token after a change to a qualifying job's description
or creation instant, or to a refused control's description, must fail with
`publication review changed` and write nothing.

With the original response, a single reviewed batch must record exactly seven
before-images and store matching `online_since` creation facts. The test compares
all predecessor job, source, board, skill and search rows and all three old public
views with their 047 values. The UTC search day stays 2024-02-01. Every visible
companion row must have null publication and effective instants and false posting
window, freshness and newness flags. Undo must restore seven pairs of null facts,
empty the ledger, leave zero creation votes or expiry credit, and reproduce the
original preview token.

## Verification and limits

The task push selects `.github/workflows/crawler-task.yml`. Its store job runs
`go test -timeout=25m -race ./internal/store` from `crawler/`. I monitored each push with
`gh run watch 52613991987 --interval 20 --exit-status`,
`gh run watch 52614841369 --interval 20 --exit-status` and
`gh run watch 52616375505 --interval 20 --exit-status`.
Local work was limited to reading, editing, formatting, Git and Actions inspection.

This is a synthetic upgrade and store recovery test. It uses current conversion
and representative 047 inserts. It does not replay a historical binary or establish
live publisher identity, catalogue coverage or rollout readiness. Undo compares
logical values and the review basis. It does not rewind the batch sequence.
