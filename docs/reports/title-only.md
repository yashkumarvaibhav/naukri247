# Technical titles without descriptions

## Progress

GitHub Actions run [53030614891](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53030614891) passed all seven jobs on `49cbca3b`.

2027-01-01 · `TestEmptyDescription` covers 25 placeholders and 25 substantive texts.
Observed jobs and `reclassify --title-only` share the check. The job page still
renders stored placeholders in `web/src/render.ts`, outside this crawler change.

Tests first in `05248b1b`, classifier in `16580286`, scoped reclassification in
`de5a4310`, partial JSON confirmation in `2fc7a672` and review cases in `51e959ca`.
The second pass adds paired family tests in `003ab852` and `4cd88d51`, a public
sample replay in `81c0bb48` and family rules in `c058015a` and `941a9801`.
No production reads, writes or deployment.

## Decision

CR-6 runs unchanged first. Only a completed observation with empty, title-only or placeholder
plain text and a kept but unsure result can receive strong title evidence. The
classifier normalizes grade separators, common misspellings of technical and
trailing contract labels. Security, data, software, testing, enterprise packages,
electronics, AI research and systems administration each have compatible grades.
A product with a technical designation such as JDE Technical still qualifies.

A manager must name a data, cloud, platform or software engineering line. Project,
program and delivery roles remain excluded. A language or software can qualify an
intern, trainee or fresher. An engineering department can corroborate a senior
engineer in a named software area such as Search. Staff Engineer alone stays
unsure. The classifier never looks up an employer name. Existing
exclusions and required detail reads remain in force. The partial JSON presence
check accepts the same decision for new and stored empty postings.

A substantive description, including generic prose, immediately uses the ordinary
rules. No skills are inserted. The missing-description note and For you handling
are unchanged. No dictionary, taxonomy data or API catalog changed.

## Public review sample

The Actions replay uses `crawler/internal/filter/testdata/title_only.tsv`.
The fixture preserves the order, title, department and opening count of each
public row and omits employers. Its first column records the expected outcome
for comparison only. The classifier receives just the title, department and
blank text. Row numbers start at 1 after the original header.

| Public sample | Title rows | Openings |
|---|---:|---:|
| Previously qualifying | 42 | 87 |
| Newly qualifying | 17 | 22 |
| Total qualifying | 59 | 109 |
| Still hidden by this rule | 485 | 622 |
| Total | 544 | 731 |

There are 58 distinct qualifying title strings. Both .NET Architect rows count.
The newly included titles are listed below.

| Row | Employer wording | Openings |
|---:|---|---:|
| 24 | Engineer - Product and Platform Engineering | 2 |
| 43 | Cyber Threat Analyst | 1 |
| 47 | Software Testing | 1 |
| 54 | Cloud EPM Technical -4C | 1 |
| 60 | GEN AI Lead | 1 |
| 62 | JDE CNC Security Consultant | 1 |
| 65 | Manager-Cloud & Infra Engg | 1 |
| 67 | MES Technical Consultant | 1 |
| 72 | Oracle- Security Administration-5A | 1 |
| 88 | Sr Lead - Informatica IDMC with MDM | 3 |
| 109 | Associate Manager - Data Engineering | 1 |
| 174 | GBM - Private Dept-Bengaluru-Associate-Software Engineering | 1 |
| 440 | UI Architect | 1 |
| 477 | Senior Systems and Storage Engineer | 1 |
| 485 | Senior Engineer, Search | 1 |
| 488 | Remote, chennai,MumbaiMachine Learning Engineer | 1 |
| 489 | Manager Data Engineering | 3 |

The most uncertain additions are MES Technical Consultant (the explicit package
and technical function qualify), UI Architect, and Senior Engineer, Search
(the Engineering department supplies context). The joined location and area in
row 488 are separated at the capitalized technical phrase. Generic Test Lead,
Integration Engineer, Oracle Delivery Leader and Manager Technology / Python
remain outside the rule. Tool-only titles and functional-only consultants also
remain out. Publication still depends on location, expiry, holds and deduplication.

The owner measured 28/67 technical and 0/380 nontechnical admissions before the
expansion. The private evaluation remains unseen. A pass at 85% requires at
least 57/67 technical admissions. Counts on this public sample cannot establish
that result.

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

The expanded tests cover 130 positive and 153 negative cases plus seven department pairs.
Local work was limited to inspection, editing, gofmt, git diff --check and Git/GitHub
operations. Builds, race tests, lint and samples run in the existing crawler task
workflow. The database test covers preview, apply, unchanged ambiguous and described
rows, and a second apply. Existing benchmarks and title tests were left intact.

[Expanded rule run 53013848255](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53013848255)
passed all seven jobs at `941a98019d908b25a7f3cdace0fd9df7c35ed4c5`.
I ran `gh run watch 53013848255 --exit-status --interval 20` and verified
`gh run view 53013848255 --json headSha,conclusion,jobs`. Job 164150157927
passed the filter package, including the per-row comparison and all four
aggregate assertions (59 rows, 17 new, 109 openings, 22 new). The earlier
expansion run 53013558102 was superseded and cancelled.

### Original implementation

[Actions run 53011227243](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53011227243)
passed on `51e959ca716aa48749a92775f79390c5d78b781e`. All seven jobs passed
(build, lint, samples, crawl, other, store-1 and store-2). Store job 164141429060
explicitly reported `PASS: TestReclassifyTitleOnly`. I used
`gh run watch 53011227243 --exit-status --interval 15` and checked the SHA and
job conclusions with `gh run view 53011227243 --json headSha,conclusion,jobs`.
Run 53010998133 was superseded and cancelled. The final documentation commit
leaves the tested crawler tree unchanged.
