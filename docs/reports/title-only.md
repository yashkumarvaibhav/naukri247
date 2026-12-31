# Technical titles without descriptions

## Progress

Tests first in `05248b1b`, classifier in `16580286`, scoped reclassification in
`de5a4310`, partial JSON confirmation in `2fc7a672` and review cases in `51e959ca`.
No production reads, writes or deployment.

## Decision

CR-6 runs unchanged first. Only a completed observation with empty or whitespace-only
plain text and a kept but unsure result can receive strong title evidence. The
classifier pairs named technologies with technical functions, accepts product
shorthand such as JDE Technical, and pairs technical grades with explicit lines
of work. Conflicting duties and functional-only roles veto this fallback. Neither
employer names nor department labels supply the missing title evidence. Existing
exclusions and required detail reads remain in force. The partial JSON presence
check accepts the same decision for new and stored empty postings.

A nonblank description, including generic prose, immediately uses the ordinary
rules. No skills are inserted. The missing-description note and For you handling
are unchanged. No dictionary, taxonomy data or API catalog changed.

## Public review sample

The supplied TSV contained 544 rows and 731 openings. By manual review, 42 rows
(41 distinct titles, 87 openings) qualify and 502 rows (644 openings) stay unsure.
Rows are numbered from 1 after the header. The two .NET Architect rows both count.
The candidate rows were

    23 34 52 53 56 57 63 66 68 75 76 83 85 95 96 97 98 99 100 101 102
    118 119 137 162 163 164 165 435 436 458 471 474 478 479 484 486
    491 492 493 505 522

`TestMissingTitleReview` checks the distinct candidates with their supplied departments
through the observed classifier in Actions. The remainder was reviewed manually.
These are title decisions. Location, publication holds, expiry and duplicate handling
can change actual visible totals. No held-out data was accessed.

Borderline inclusions were BI Architect, MQ Administrator, Engineer - AI and
Technical Lead-service integration SME. Each names a technical area with a specific
grade. I left out MES Technical Consultant (possible plant work), JDE CNC,
Azure Databricks and Oracle SOA -App Development (no clear grade), Test Architect
and Lead Engineer - Product Testing (unclear what is tested), Senior Desktop Engineer
and Associate Backup Engineer (no named platform), and Manager Technology / Python
(management). Tool names alone and ambiguous terms like Go do not suffice.

## Stored jobs

From the crawler directory with the normal database settings, preview with

```sh
go run ./cmd/naukri247 reclassify --title-only --dry-run
```

Apply with

```sh
go run ./cmd/naukri247 reclassify --title-only
```

Neither command was executed against live data. The general manifest preview starts
from published jobs and misses hidden rows. The unscoped apply can delete excluded
jobs. This option reads unsure jobs in a repeatable-read transaction and reports
a promotion count. Preview uses a read-only transaction. Apply recomputes that
selection and updates job and search labels, role evidence and same-title kept
unsure sources. It skips unreadable descriptions and internal-only jobs. There
are no deletions. Concurrent data changes between commands can change the count.
A repeat after a successful apply skips the promoted rows.

## Verification

Local work was limited to inspection, editing, gofmt, git diff --check and Git/GitHub
operations. Builds, race tests, lint and samples run in the existing crawler task
workflow. The database test covers preview, apply, unchanged ambiguous and described
rows, and a second apply. Existing benchmarks and title tests were left intact.

[Actions run 53011227243](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53011227243)
passed on `51e959ca716aa48749a92775f79390c5d78b781e`. All seven jobs passed
(build, lint, samples, crawl, other, store-1 and store-2). Store job 164141429060
explicitly reported `PASS: TestReclassifyTitleOnly`. I used
`gh run watch 53011227243 --exit-status --interval 15` and checked the SHA and
job conclusions with `gh run view 53011227243 --json headSha,conclusion,jobs`.
Run 53010998133 was superseded and cancelled. The final documentation commit
leaves the tested crawler tree unchanged.
