# Older postings · 2026-12-31

## Progress

Implemented on `task/old-jobs` from `f2b85c26`. Migration 052 starts disabled.
No production access, deployment, live count or activation. The owner's starting figures
were 1,834 of 27,455 visible jobs over a year old (6.68%), including 753 over two years.
Removing exactly those would leave 25,621 openings before grouping. Compare the preview
because evidence, eligibility and the India day can change.

## Audit follow-up to 749cc141

- F1. When publication is null and no closing is recorded, both the tracker card and
  editor say “Not listed here any more. One possible reason: it was posted more than a year ago.”
  A scope review and an age hold produce the same API response. No extra query runs.
  A real closing keeps the original closure and retention dates without this note.
  AccountIntegrationTest covers a non-technical hold and both age-held statuses.
  The publication gallery checks closed cards and editors. The tracker captures below
  use the revised copy on the follow-up SHA.
- F2. Run freezes duration, decisions, HTTP metrics, board results and catalog eligibility
  before the sweep. A failed sweep still reaches SaveRun and the usual CLI report path.
  The output identifies the failed posting age sweep, suggests checking 052 and database
  availability and explains that the next crawl retries. Exit 1 prevents a success ping.
  The JSON schema and board outcomes remain unchanged. A separate database failure can
  still prevent run persistence, and a filesystem error can prevent writing the file.
  TestAgeSweepPreservesCrawlAndRetries simulates a missing database function followed
  by success. TestSweepFailureKeepsReportAndFinalLines checks identical JSON, summary,
  failures, truncations, robots, drops and exit codes 1 and 0.

## Operator sequence

After normal migration through 052, use the crawler login and the new binary.
The following previews start a read-only transaction and run a single query.
They print TSV ordered by canonical ID with id, day, precision and reason. Day is the
latest defensible day for the decision, never a new display date. Discard output on failure.

```sh
naukri247 old-jobs preview > naukri247-old-jobs.tsv
naukri247 old-jobs preview-disable > naukri247-age-returns.tsv
```

The first compares current holds with enabled policy. The second shows the result of
switching off. Both report public changes per opening. A job already suppressed by
another reason stays out of the output. Release preview checks pre-hold facts, reviewer
holds, confirmation and tech eligibility. Keep those gates aligned with 040 and 049.
After review, the activation command is `naukri247 old-jobs enable`. It sweeps immediately.
The single rollback command is **`naukri247 old-jobs disable`**. This releases only age
holds, persists across restarts and leaves other exclusions intact. The changed count
includes internal hold transitions even on jobs hidden for other reasons. Both commands
roll back on error. Run the appropriate preview again to confirm convergence.

## Why 052

029 allowed a single active hold. Releasing a manual hold could have exposed an old job,
and a sweep alone would leak new arrivals until crawl completion. A partial unique index
now permits one reviewer hold and one reserved automatic-age hold independently.
A pre-existing batch with that name stops first installation. Reviewer plan/apply and
rollback reserve the name. Installation can resume after interrupted version recording.

The age calculation reads 048 job_date_basis even when the public date row is absent.
Edits, discovery, unknown days and evidence rejected by the display guards cannot hide
a job. A retained eligible legacy instant with unknown precision still has an India day.
A creation cluster changes the label to a lower bound but preserves that day. Month and
year end are inclusive. observed.go subtracts complete days or seven-day units at observation,
so its stored relative anchor is already the latest possible day. Only age greater than
365 India calendar days qualifies.

Job and legacy evidence triggers run in the writer transaction. A stopped crawl cannot
leave a committed new old job visible. The clock sweep runs even on unchanged and
gracefully stopped board passes before SaveRun and the scheduled matching check.
Cancellation before that step leaves clock-only changes for the next pass. The sweep
takes the same process mutex and (247,13) lock as board writes. Triggers leave (247,43)
to 043/050 matching maintenance. The two hold writes are set operations. A change
advances the outage hold revision, an identical pass leaves it alone. No public view,
grant, scoring, date selection, alert code, source or discovery stamp changes.

040/049, 048 and 051 already exclude active holds from cards, matching, dates and
group membership. Coverage job totals read published_jobs. The employer roster is
independent. Date-check joins visible cards to visible dates, so both disappear together.
Existing cache lifetimes and outage fallback during simultaneous revision and data
failure still apply. Refresh the normal outage export as part of rollout.

## Verification

All builds, database tests and browser captures run in GitHub Actions. Local checks
were source inspection, git diff --check and GitHub run and artifact inspection.
The three [crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52973477588),
[API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52973477446) and
[web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52973477417) runs
passed on b033c465. The crawler samples job runs TestCompanyLadderCost/PostingDateUpgrade
on synthetic PostgreSQL. Each size includes four additional compatibility inserts
before the age pass. These are timings of the added sweep, excluding employer I/O.

| Fixture | Age holds | Enable | Unchanged | Disable |
|---|---:|---:|---:|---:|
| 30,000 | 7,501 | 342 ms | 104 ms | 230 ms |
| 100,000 | 25,001 | 1,153 ms | 349 ms | 793 ms |

The follow-up fixture also compares 21 keyed card, date and ready matching reads per
state, checking the median delta against 5 ms. This samples the database path, not
every page or cache condition. The per-pass limit is 60 seconds. No existing limit changed.
TestCutoverReaders uses the older API role and projections. AccountIntegrationTest
exercises Saved and Applied with real hold rows and later deletion. The browser uses
connected synthetic entries with their publication field set to null, as returned
for hidden jobs. The production tracker artifact is **naukri247-tracker-${GITHUB_SHA}**
in the API task run. Look for tracker-older-{saved,applied,coverage}-{light,dark}-{360,768,1280}.png.
The [earlier verified artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52973477446/artifacts/18333498163)
uses the full b033c465 SHA. Final run IDs and measurements accompany the handoff.

## Open cases

- Tracker returns null publication for all hidden entries and no reason. The website
  identifies age as one possible explanation without asserting a cause or closure.
  An older website retains the snapshot without the new copy. No reader changed.
- A newly accepted day, including an original publication replacing an old creation
  fallback, releases the hold automatically. Existing chooseDate preserves a verified
  earlier posting against a later same-ID repost claim. A rejected timestamp cannot
  reopen that listing. A separately identified opening is evaluated independently.
- The policy creates no alert event. Existing alert eligibility, timestamps, public
  caches and previously downloaded copies retain their ordinary behavior. No historical
  client or live environment was deployed or exercised.
