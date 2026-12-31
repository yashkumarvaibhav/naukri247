# Post-crawl date check

## Progress

F1 and F2 follow-up from `9e1dafce`. Regression tests in `597fe5b9`,
console prioritization in `9f06c18b` and deferred comparisons in `dfc394c7`.
The Actions store suite exercises overflow, JSON preservation, repeated
unread runs, restored dates, closure and corrupt pending dates.

2026-12-31 · Tests in `fc290f54`, comparisons in `b0fbabe3`, CLI and storage in
`c1861fc9`. Run 52948547481 started on that stack. Additional boundary and
process checks in `d3e96796`. No scheduler or deployment changes.

## Operator guide

After each completed crawl, use the same state path on persistent local storage
and a separate report path. Use the crawler's existing DATABASE_URL and a private
directory that already exists.

```sh
naukri247 date-check --state out/date-check.gz --report out/date-check.json
```

The first successful call creates a baseline and explicitly says so. It does
no alerting. Later calls print one summary even when clean. Exit 0 means
baseline or clean, 3 means investigate findings, and 1 means the check
failed. On 1, check stderr and retry after correcting the problem. Keep the
last good state. Restore a corrupt file from backup or use a compatible binary
for a newer version. Starting over loses one comparison interval.

| Category | What it means | What a person should do |
|---|---|---|
| missing | A shown card lacks a recognized label or usable day or period. | Check visibility and the companion row for the sample IDs. |
| lost | A previously verified day disappeared after this system confirmed the job again. | Compare the latest source fields and reader mapping with prior evidence. |
| later | The verified posting day moved forward. | Check for an edit stamp or genuine republication. |
| invalid_eligibility | Freshness or posted-within accepts a job without a verified day. | Check the flags, precision and effective timestamp before trusting ranking or filters. |
| future | The displayed day is after today in India. | Check the source calendar, time zone and clock. |
| concentration | An employer-day newly reaches 20 jobs and at least half the employer's visible jobs. | Look for a bulk import or a creation date used as publication. |
| coverage_drop | Verified share fell by more than ten percentage points with at least 50 jobs in each sample. | Compare system totals and inspect unverified examples for changed fields or a changed job mix. |

Counts are distinct jobs except coverage_drop, which counts systems. Details
group the affected jobs by employer and system, with separate days for
concentrations. A cross-post can appear in several groups. Coverage groups
list all currently unverified jobs in affected systems. Console output reserves
one of 40 detail slots for each nonempty category. Remaining slots go to
earlier categories first. Priority is missing, lost, invalid_eligibility,
future, later, concentration, coverage_drop. Within each category the largest
counts come first, followed by employer name and system in ascending order.
Ordinary lines include up to three IDs. Each affected system gets a single
coverage line showing the unverified count, verified percentages before and
now, and number of employers with unverified jobs. The final `omitted=N`
line counts skipped console lines after consolidation. The summary's
`groups` count still refers to all JSON groups. The JSON includes every group and ID, timestamps
and both sets of system numerators and denominators.

## Safety and interpretation

The check uses one repeatable-read, read-only transaction with a 50-second
statement timeout and a one-minute CLI context. A left join preserves cards
with no date row. The check trusts the effective date policy in 048, including
legacy exclusions and the five-vote creation rule. Month and year labels are
valid periods. Partial, text-only and approximate evidence cannot verify a day.

The versioned gzip file keeps a database timestamp and ordered job ID,
employer ID, system, kind and optional verified day. Each job appears once per
distinct linked platform. A missing link uses `unknown`. A positive
`job_sources.last_seen_at` after the prior snapshot identifies a reread.
A board attempt alone cannot prove one. The comparison follows canonical
IDs across source changes. When a verified day disappears without a reread,
version 1 stores it separately as `p` across any number of checks. It contributes
nothing to current coverage or concentration. The first confirmation from
any linked system clears it for all links. If still absent, the day is reported
lost once against confirming systems. If restored, only a later day alerts.
A malformed pending date or inconsistent copies across systems fail the check.
Closed jobs leave the baseline along with their pending dates. New jobs contribute
to current checks and totals. A concentration that persists does not alert again.

A nonblocking directory lock serializes checks sharing a state directory.
Outputs use adjacent private temporary files, sync, close and rename.
The report is installed first. A failure installing state can therefore leave
a newer report. Use the exit status before consuming it. Both clean and flagged
comparisons advance state. No repair is performed.

## Verification

The existing Actions store job runs
`go test -timeout=25m -race -v -skip '^TestCompanyLadderCost$' ./internal/store`.
TestDateCheckCost builds a separate CLI with
`go build -o <temporary-binary> ../../cmd/naukri247` and runs it twice per
size against synthetic PostgreSQL data with 300 employers, two platforms,
one link per job and varied dates. The second pass compares equal-sized
snapshots. Linux child peak RSS and elapsed time include process startup,
database reads, report and state writes. Fixture setup, compilation and the
PostgreSQL server are excluded. Compression varies with IDs and date distribution.

### CI diagnostic

Commit `665d5934f7b930d8f91dd478c0c17f75463659a3`, [run 52948979770,
crawler / store-2, job 163933696566](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52948979770/job/163933696566)
failed TestDateCheckFiles at line 83 with future=0 instead of 1. Changing
posted_at alone unbound the old fact under 048, allowing the Greenhouse
legacy fallback. Supply the synthetic fact explicitly on the stamp update.
TestDateCheckCost at line 191 observed 195396 KiB (200085504 bytes),
2.511284318 s and 202567 state bytes on the 30000-job baseline. A fork
from the race-enabled test process can carry its resident footprint into
the child's high-water mark. Use GNU time as a small intermediate parent
and measure its CLI child with %M, preserving the decimal 200 MB gate.
The command also sets a 120 MiB Go runtime soft limit to encourage earlier
collection of unused snapshot buffers.
