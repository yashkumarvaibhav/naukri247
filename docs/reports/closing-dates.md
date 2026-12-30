# Closing dates

## Progress

Branch `task/closing-dates`, base `d70b4aa4`. Synthetic tests came first in
`6e86b4bc`. Extraction moved once from 8 to 9. The existing Actions checks
run on pushes touching crawler and API. No production backfill or release.

## What changed

A job's JSON-LD `validThrough` now travels with the posting and is stored with
source `jsonld.validThrough`. A timestamp uses its calendar day in India. A
malformed or inconsistent validity makes the JSON-LD observation incomplete.
A truncated board cannot introduce a closing date from an incomplete description.
Stored rows retain structured dates and dates of unknown origin. The versioned
refresh updates rules evidence, both apply_by columns and reproducible hashes
within the existing transaction. Corrupt compressed descriptions abort the batch.

The reader accepts apply by, apply before, last date, last date to apply,
last date for applications, applications close (on), closes on, closing date,
application deadline, deadline for applications and valid through. Examples
include `11/28/2026`, `17-Nov-2026`, `9th June 26`, `28.11.2026`,
`November 28, 2026` and ISO dates. Short years mean 20xx.
Use the latest job-specific day. Exclude dates before the known posting day
and reject impossible dates and dates beyond two calendar years from today in India.

For `05/06/2026`, another valid `18/04/2026` in the description establishes
5 June. A witness of `04/18/2026` instead establishes 6 May. Require the same
separator and year width. Missing or conflicting evidence leaves the date
empty, including when an unresolved extension could supersede an earlier date.
Identical numbers yield the same day either way.

## Checks and cost

Use the existing Actions crawler and API task workflows. The store race suite
covers re-extraction, the corresponding search row, partial reads and matching
visibility. The API integration test checks today, yesterday and a missing
deadline through the API role. The crawler samples job runs
`TestCompanyLadderCost/ReextractBatchTrips` and `ReextractWithVectors` on
disposable PostgreSQL. Compare the same non-race step across pushes.

| Actions samples job | Cold / warm trips per 20 jobs | Warm rewrite trips | 400 jobs without / with vector trigger |
| --- | --- | --- | --- |
| [Base d70b4aa4](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52799440636/job/163433018945) | 9 / 6 | 2 | 241 / 249 ms |
| [First v9 push 7a417272](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52804467499/job/163450052435) | 9 / 6 | 2 | 373 / 375 ms |

These are whole-update timings on separate runners. They do not isolate parser
CPU cost or predict a production run. The final push's run IDs and costs are
reported in the handoff so the tested SHA stays unchanged.

## Limits

No inference from relative dates, yearless dates, distant labels, attachment
contents, non-English month names or a shared application form. Context checks
use nearby wording. A job-specific qualifier can distinguish a role from a
general recruitment drive, but arbitrary multi-job prose cannot be reliably
attributed. Descriptions with over 32 candidate labels are skipped.
Historical structured values never stored cannot be recovered from the database.
Only the existing published matching view guarantees the inclusive India cutoff
for ordinary jobs. Ordinary Browse can retain expired rows. No view changed.
