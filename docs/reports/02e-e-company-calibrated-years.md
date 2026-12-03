# 02e-e company-calibrated suggested years

Date 2026-12-04. Branch `task/02e-e-company-calibrated-years`, based on `6e84ee7`.

## Progress

- The crawler loads the company ladder once per database-backed crawl or re-extraction. The dry-run report uses the same read-only snapshot for evidence and archive preview.
- Crawler CI passed on `4e7f6f645c0d4aeef2190383deb9fd84798fecf2`. The live dry run belongs to the operator. [Crawler Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47188176794)

## What changed

Each canonical open job with the boolean `employer_numeric_experience` marker and a stored minimum year
contributes one observation if the title identifies an unambiguous cohort. The ladder groups minima by
`jobs.jobs.company_id` and title cohort, so multiple sources for a canonical posting contribute once.
The stored minimum is the extractor's integer year value, including its existing conversion of stated months.

At five posts, the band uses one-based ranks `ceil(0.25 × N)` and `ceil(0.75 × N)`. A new or revised company
receipt carries `Naukri24x7 suggested`, source `title`, confidence `medium`, method
`company ladder nearest-rank middle half`, one employer, the sample size and the UTC run date.
A receipt with the same bounds, cohort and evidence count retains its date to avoid a daily rewrite.
A small sample falls back to the original dated global receipt for senior, lead/staff or principal.
Other cohorts can show a band when their company sample qualifies.

Suggestion eligibility uses the same employer-evidence and conflict rules as the global bands.
The suggestion stays in `details.suggested_experience`. The current-version archive path writes only
`details`; existing versioned extraction of older rows still runs the 02e-d coverage rules.
No schema migration is required. The existing job detail accepts the same label and shape.
The matching API's receipt validation continues to accept the fixed global receipts for scoring.

A crawl applies its snapshot to postings in successful list responses, using stored descriptions when needed.
Boards returning HTTP 304 are refreshed by re-extraction. Minimum statements learned during a crawl or a
legacy re-extraction become company evidence at the next run.

## Calibration report

`reextract --dry-run --calibration-report` prints the established coverage counters and a calibration block.
`stated` is the number of usable minima in each observed title cohort. Each job is held out before the company
sample is checked, so a five-post group produces a live band and needs a sixth post to score a held-out band.
The coverage denominator is the number of predictions. Coverage includes both band endpoints and mean width
is the mean of max minus min, in years. `global_on_company` measures the global band on the same held-out jobs
as the company band where both are available. `NA` accompanies zero predictions.
`suggestions_changed` counts additions, removals and revised receipts across the open archive.
`ladder_ms` measures the additional query and the in-memory build.

The synthetic senior fixture has six comparable posts with minima of 2, 3, 3, 3, 3 and 4.
The company bands cover 4 of 6 held-out minima with mean width 0 years. The fixed 5–7 global band
covers 0 of those 6 with mean width 2 years. A separate four-post senior cohort uses the unchanged
global receipt, and an entry cohort's fifth post enables a company band without a global fallback.

## Cost and CI

The ladder streams one query and keeps 61 integer counts per observed company/title cohort. It retains no
per-posting bodies, titles or IDs. Memory is proportional to the number of observed groups, with at most one
group per evidence row. On amd64, the counters and total take 496 bytes per group, or at most about 2.0 MiB
at 4,200 groups and 3.8 MiB at 8,000 groups, plus map overhead. The existing re-extraction batches bound
the number of candidate descriptions read together.

The crawler workflow measured query plus build and leave-one-out separately against its ephemeral PostgreSQL
18 service. The figures are means of seven executions per synthetic catalogue and exclude the full archive
preview. The live `ladder_ms` output will measure the real catalogue and connection. [Timing step](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47188176794/job/144546007865#step:13:1)

- 4,200 jobs — **62.30 ms** query and build, **0.070 ms** leave-one-out.
- 8,000 jobs — **114.84 ms** query and build, **0.073 ms** leave-one-out.

GitHub Actions passed `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`,
`go test -race ./...`, the classifier benchmark, the extraction sample, the calibration timings and the
Linux amd64 and arm64 builds. CI used `go test -count=1 -v -run '^TestCompanyLadderCost$' ./internal/store`
for the timings. The laptop was used for edits, Git and reading Actions results. [Crawler Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47188176794)

## Operator release steps

1. Update the crawler binary on the approved runner using the normal release process. This task uses the existing
   extraction schema from migration 015.
2. Run the read-only preview on the live catalogue using the runner's existing environment. Review both the paired
   coverage and the number of jobs with company evidence before proceeding.

   ```bash
   GOMAXPROCS=2 GOMEMLIMIT=1536MiB nice -n 19 ./naukri247 reextract --dry-run --calibration-report --batch-size 100
   ```

3. After the preview is accepted, apply the refresh. Each batch commits independently. Running the same command
   again skips unchanged receipts and already-current coverage facts.

   ```bash
   GOMAXPROCS=2 GOMEMLIMIT=1536MiB nice -n 19 ./naukri247 reextract --batch-size 100
   ```

4. Repeat the read-only preview to confirm the result. Changes to the evidence between runs can affect the
   comparison, including numeric facts populated by the pre-existing legacy refresh.
