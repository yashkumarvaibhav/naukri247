# 02e — job-detail evidence

Date: 2026-12-01. Branch `task/02e-job-detail-evidence`, starting at main `7ae00af`. This does not change extraction rules, migrations, seeds, schedules, or stored jobs, and it does not crawl.

## Progress

- Frozen role labels are in `crawler/internal/extract/testdata/02e/labels.json`. Each stated value cites a quote that the test finds in the role text before it calls the extractor.
- Scorer: `crawler/internal/extract/job_detail_evidence_test.go` `TestJobDetailEvidence`. The existing crawler workflow runs it in the extraction-sample step and in `go test -race`.
- Curated excerpts, classifier-benchmark rows, and authored sentences are scored as three corpora. A structured-employment replay of the benchmark rows is a fourth view and is not mixed into the saved-text score.
- The 95% gate is implemented and stays closed on this frozen set. Official counts below are the Actions log for the pushed SHA, not a laptop run.

## What changed

- Added the frozen label file and the scorer.
- Added `TestJobDetailEvidence` to the existing extraction-sample step in `.github/workflows/crawler.yml`.
- Updated `docs/TRACEABILITY.md`.
- Did not edit `parse`, `extract` production code, platform connectors, store, seeds, or schedules.

## How a role is labelled

Labels were written from the saved text on 2026-12-01, before this test called `extract.Run`.

- A job type is `full-time`, `internship`, `contract`, `part-time`, or `apprenticeship` only when the title, excerpt, or authored employment string states it. The quote has to occur in that role.
- Otherwise the job type is `not_stated`. A lookalike such as "internal", "internships" as past experience, "Full-Stack", "Contractor Conversion", or "external contractors" keeps `not_stated` and still has to occur in the role.
- Experience, work mode, pay, and batch years use the same rule. "Remote: No" denies remote and does not state onsite or hybrid, so work mode stays `not_stated`.
- "4-7+ years" is labelled 4 and open-ended, because the plus is on the upper number.
- The word "Fresher" has no printed number. Those rows use the spec's 0–1 encoding and the label says so.
- An intern title is a job type. It is not labelled as a years range when the excerpt does not state years.

The test refuses a `not_stated` experience label if the role still contains a numeric years phrase or "fresher". It also refuses the score when a saved "Job Schedule: Full time", "Time Type: Full time", or "This is a Full time role" row is missing from the independent labels.

## Corpora

| Corpus | What it is | Used for the 95% claim |
|---|---|---|
| `curated_public` | The 30 excerpts already in `public_sample_test.go`, copied from saved postings on 2026-11-04 and chosen for workplace, experience, shift, and education cases | No |
| `independent_public` | Rows from `crawler/internal/filter/testdata/labeled_titles.csv` (240 titles from the 2026-11-03 crawl, stratified for the tech classifier). Every saved full-time schedule line is included, plus lookalikes that were read | No. The file is a selected classifier benchmark, and the structured employment column was not saved |
| `synthetic` | Nine sentences written for this scorer | No |
| `structured_replay` | The same independent rows, with the quoted "Full time" phrase also passed as the employment input the Workday connector copies from `timeType` | No. This replays a phrase that is already in the excerpt. It is not a saved API field |

`saved_text` passes title and excerpt only, with an empty employment string, except for synthetic rows whose authored employment string is part of the fixture.

## 95% gate

`supports_95` is true only when all of these hold: the corpus is the independent set, `selection_bias` is false, both full-time and internship have at least 30 stated roles, both classes have precision and recall of at least 0.95, and stated coverage is at least 0.95. Accuracy that counts a correct abstention does not open the gate. The test checks that a made-up unbiased card of 30 and 30 can pass, and that this frozen file cannot.

The target is the roadmap's full-time vs internship bar (at least 95%). Experience, work mode, India pay, stipend, and batch years are reported as separate field lines. Work mode from prose is Tier C in `docs/EXTRACTION.md` (about 85–90%). The others are Tier B (at least 95%) when the posting states them. None of those tier claims is made from this sample.

## Metrics

Filled from the Actions log after the run on this SHA. Until that log is copied here, the numbers are not claimed.

Placeholder for the run id and the `02e` lines:

```text
pending
```

Definitions printed by the test:

- `full_time` and `internship` are gold counts. `pred_*` are extractor outputs. `not_stated` is gold abstention. `unknowns` are extractor abstentions.
- Precision is tp / (tp + fp). Recall is tp / (tp + fn). `na` means the denominator is zero.
- `accuracy_stated` ignores gold `not_stated` rows. A miss or a wrong class counts against it.
- `accuracy_all` also counts a gold `not_stated` row whose prediction is unknown as correct. That number is not the 95% target.
- `coverage_stated` is stated gold rows for which the extractor emitted a class, including a wrong class.
- Field precision is correct stated values / emitted values. Field recall is correct stated values / stated gold. An intern title that emits 0–1 years against an unstated years label counts as a false emission.

## What this sample can support

The independent file's schedule lines are the only saved public full-time statements in that benchmark. There is no standalone "intern" role in those 240 excerpts (`internships` occurs once, as earlier experience on an Intel engineer role). Pay cues (LPA, CTC, stipend, salary, ₹) and batch cues are absent from that file; the test fails if one appears and is unlabelled.

The curated 30 excerpts contain one intern title and no stated full-time employment. They remain the 01g regression set. Five of them state a numeric experience range, one states "4-7+", one states "Fresher", and one intern title does not state years. Work-mode quotes are the 01g policy sentences, including one judgement that "working remotely or on-site" is hybrid. The CRED "₹5 Lakh" line is a loan, labelled as not salary. One Meesho excerpt states batch years 2025 and 2026.

Synthetic rows cover structured full-time, a full-time "Internship Program Manager", an intern title with a stipend, contract, part-time, a 0–2 year range, hybrid with 3 office days, a fresher batch, and an LPA range. They show the scorer can see those patterns. They are not public accuracy.

The 2026-11-06 stored counts in the 02a report (full-time 4,276, internship 11, other 2, not stated 468, of 4,757) are the crawler's own labels after a live crawl. This task did not read the database and does not treat those counts as accuracy.

No live-readiness claim is made. The evidence does not support the at least 95% full-time vs internship target.

## Commands

No local `go test`, lint, browser, crawl, or database command. GitHub Actions is the run.

The workflow step is:

```bash
go test -count=1 -v -run '^(TestFixedSample|TestPublicSample|TestClassifierCatalogFrozen|TestExtractionVocabulary|TestJobDetailEvidence)$' ./internal/extract ./internal/skills
```

`go test -race ./...` in the same crawler job also runs the scorer.

## CI

Pending the push.

## Open

- A job-type sample that is not the classifier benchmark, with both classes large enough for the gate, and with the structured employment field saved beside the excerpt.
- Independent stated pay and batch-year postings. The saved 240 excerpts have neither.
- Whether "4-7+" should stay open-ended. The label says it is. The score line shows if the current rule keeps a closed 4–7.
- Intern titles currently feed the 0–1 experience rule even when the excerpt does not state years. That shows up as a field error where the label says years were not stated. The rule was not changed.
