# 02e — job-detail evidence

Date: 2026-12-01. Branch `task/02e-job-detail-evidence`, starting at main `7ae00af`. This does not change extraction rules, migrations, seeds, schedules, or stored jobs, and it does not crawl.

## Progress

- Frozen role labels are in `crawler/internal/extract/testdata/02e/labels.json`. Each stated value cites a quote that the test finds in the role text before it calls the extractor.
- Scorer: `crawler/internal/extract/job_detail_evidence_test.go` `TestJobDetailEvidence`. The existing crawler workflow runs it in the extraction-sample step and in `go test -race`.
- Curated excerpts, classifier-benchmark rows, and authored sentences are scored as three corpora. A structured-employment replay of the benchmark rows is a fourth view and is not mixed into the saved-text score.
- `b269d45` failed `go vet` because a census counter hid the intern pattern ([crawler run 46697471151](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46697471151)). `3a1eb09` is the scoring commit. Its crawler log is the source of the numbers below.
- The 95% gate stays closed. No live-readiness claim.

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

Source: crawler run [46698201540](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46698201540) on `3a1eb099044f8204e98609574fac0366c15c5a1f`. `TestJobDetailEvidence` passed. The lines below are copied from that log.

```text
02e baseline=7ae00af frozen_on=2026-12-01 min_class=30 verified_roles=66
02e job_type corpus=curated_public view=saved_text n=30 full_time=0 internship=1 not_stated=29 unknowns=29 pred_full_time=0 pred_internship=1 pred_contract=0 ft_precision=na ft_recall=na intern_precision=1.000 intern_recall=1.000 accuracy_stated=1.000 accuracy_all=1.000 coverage_stated=1.000 supports_95=false
02e job_type corpus=independent_public view=saved_text n=27 full_time=16 internship=0 not_stated=11 unknowns=26 pred_full_time=0 pred_internship=0 pred_contract=1 ft_precision=na ft_recall=0.000 intern_precision=na intern_recall=na accuracy_stated=0.000 accuracy_all=0.370 coverage_stated=0.000 supports_95=false
02e job_type corpus=independent_public view=structured_replay n=16 full_time=16 internship=0 not_stated=0 unknowns=0 pred_full_time=16 pred_internship=0 pred_contract=0 ft_precision=1.000 ft_recall=1.000 intern_precision=na intern_recall=na accuracy_stated=1.000 accuracy_all=1.000 coverage_stated=1.000 supports_95=false
02e job_type corpus=synthetic view=saved_text n=9 full_time=2 internship=1 not_stated=4 unknowns=4 pred_full_time=2 pred_internship=1 pred_contract=1 ft_precision=1.000 ft_recall=1.000 intern_precision=1.000 intern_recall=1.000 accuracy_stated=1.000 accuracy_all=1.000 coverage_stated=1.000 supports_95=false
02e field=experience corpus=curated_public labelled=30 stated=6 emitted=7 correct=5 precision=0.714 recall=0.833
02e field=work_mode corpus=curated_public labelled=30 stated=9 emitted=9 correct=9 precision=1.000 recall=1.000
02e field=salary corpus=curated_public labelled=30 stated=0 emitted=0 correct=0 precision=na recall=na
02e field=stipend corpus=curated_public labelled=30 stated=0 emitted=0 correct=0 precision=na recall=na
02e field=batch_years corpus=curated_public labelled=30 stated=1 emitted=1 correct=1 precision=1.000 recall=1.000
02e field=experience corpus=independent_public labelled=27 stated=9 emitted=10 correct=9 precision=0.900 recall=1.000
02e field=work_mode corpus=independent_public labelled=14 stated=0 emitted=0 correct=0 precision=na recall=na
02e field=experience corpus=synthetic labelled=9 stated=2 emitted=4 correct=2 precision=0.500 recall=1.000
02e field=work_mode corpus=synthetic labelled=9 stated=1 emitted=1 correct=1 precision=1.000 recall=1.000
02e field=salary corpus=synthetic labelled=9 stated=1 emitted=1 correct=1 precision=1.000 recall=1.000
02e field=stipend corpus=synthetic labelled=9 stated=1 emitted=1 correct=1 precision=1.000 recall=1.000
02e field=batch_years corpus=synthetic labelled=9 stated=1 emitted=1 correct=1 precision=1.000 recall=1.000
02e census file=labeled_titles.csv rows=240 schedule_full_time=16 pay_cues=0 batch_cues=0 intern_word=0 internships_word=1
```

The same run still printed the unchanged classifier and curated-excerpt lines:

```text
benchmark precision=1.000 recall=0.993 domain=0.993 subdomain_f1=0.953 keep_tp=133 keep_fp=0 keep_fn=1 sub_tp=163 sub_fp=5 sub_fn=11
public sample jobs=30 emitted=46 correct=46 precision=1.000 misses=0 false_pos=0
```

### Full-time and internship

| Corpus / view | Full-time gold | Internship gold | Full-time precision | Full-time recall | Internship precision | Internship recall | Accuracy on stated rows | Accuracy including abstentions | Unknown predictions | Stated coverage | Supports 95% |
|---|---:|---:|---|---|---|---|---|---|---:|---|---|
| Curated excerpts, title + text | 0 | 1 | n/a | n/a | 1.000 | 1.000 | 1.000 | 1.000 | 29 | 1.000 | no |
| Independent rows, title + text | 16 | 0 | n/a | 0.000 | n/a | n/a | 0.000 | 0.370 | 26 | 0.000 | no |
| Independent rows, "Full time" replayed as employment | 16 | 0 | 1.000 | 1.000 | n/a | n/a | 1.000 | 1.000 | 0 | 1.000 | no |
| Synthetic sentences | 2 | 1 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 4 | 1.000 | no |

On the independent saved-text view the extractor emitted no full-time label. All 16 schedule lines ("Job Schedule: Full time" or "Time Type: Full time") stayed unknown, so stated coverage is 0 and full-time recall is 0. It emitted one contract label. That is the only non-unknown prediction in the 27 (`unknowns=26`, `pred_contract=1`), and the only labelled title containing "contract" is Citi "Contractor Conversion", which was labelled `not_stated` because the saved excerpt has no time type. The log prints the first eight full-time misses and says nine more errors remain.

The structured replay passes that same "Full time" phrase in as the employment input. All 16 become full-time. That is how `JobType` treats a Workday `timeType` once the connector has copied it. This file does not contain that field as its own column, so the replay is not a check of stored production rows. Internship gold on this view is still zero, and the rows are the classifier benchmark, so `supports_95` stays false.

The curated set has one internship ("AI Engineer Intern") and no full-time statement. The synthetic set matches full-time, internship, contract, and part-time, including a full-time "Internship Program Manager". Those are authored sentences.

`accuracy_all` of 0.370 on the independent saved-text view is 10 correct abstentions out of 27. It is not class accuracy.

Definitions printed by the test:

- `full_time` and `internship` are gold counts. `pred_*` are extractor outputs. `not_stated` is gold abstention. `unknowns` are extractor abstentions.
- Precision is tp / (tp + fp). Recall is tp / (tp + fn). `na` means the denominator is zero.
- `accuracy_stated` ignores gold `not_stated` rows. A miss or a wrong class counts against it.
- `accuracy_all` also counts a gold `not_stated` row whose prediction is unknown as correct. That number is not the 95% target.
- `coverage_stated` is stated gold rows for which the extractor emitted a class, including a wrong class.
- Field precision is correct stated values / emitted values. Field recall is correct stated values / stated gold. An intern title that emits 0–1 years against an unstated years label counts as a false emission.

## What this sample can support

The evidence does not support the at least 95% full-time vs internship target. Every frozen corpus is marked selected, internship gold in the independent file is zero, and the saved-text full-time recall on the 16 schedule lines is 0.

### Experience

On the nine independent rows whose excerpt states a numeric range, the emitted range matched (recall 1.000). One extra emission makes precision 0.900: "Junior Buyer" has no years phrase and was labelled not stated, and the extractor still emitted a range. The curated set stated six experience values and matched five. The miss is AiPrise "4-7+ years", labelled open-ended because the plus is on the upper number; the extractor emitted a closed range. Meraki "AI Engineer Intern" was labelled as not a years statement; the extractor emitted a range from the intern title. The same title rule emitted a range for the synthetic "Backend Intern" and for "Internship Program Manager" even though that row's employment is full-time. Those disagreements are real. Nine selected ranges, plus a curated excerpt set, do not support the Tier B 95% bar.

### Work mode

The curated excerpts matched all nine stated modes, including the judgement that Elastic's "working remotely or on-site" is hybrid, and they did not emit a mode for hybrid-cloud, remote-support, or the BrowserStack company sentence. That repeats the 01g regression. It is not a new sample. Fourteen independent Hitachi excerpts say "Remote: No". That denies remote and does not state onsite or hybrid, so the label is not stated. The extractor emitted nothing on those fourteen. No independent row in this label file states onsite, hybrid, or remote as the role's mode. Work-mode accuracy against the Tier C bar is not supported.

### Pay

The 240-row file has no LPA, CTC, stipend, salary, or ₹ cue. The curated excerpts have no stated salary or stipend. The CRED "₹5 Lakh" loan was not emitted as salary. The synthetic stipend and "18-24 LPA" lines matched. That shows the scorer and the authored patterns. It does not support a 95% pay claim.

### Batch years

The 240-row file has no batch-year cue. The one curated statement is Meesho "2025/2026 batch", and it matched. The synthetic "2025/2026 graduates" line matched. Two sentences do not support a 95% batch-year claim.

The 2026-11-06 stored counts in the 02a report (full-time 4,276, internship 11, other 2, not stated 468, of 4,757) are the crawler's own labels after a live crawl. This task did not read the database and does not treat those counts as accuracy.

## Commands

No local `go test`, lint, browser, crawl, or database command. GitHub Actions is the run.

The workflow step is:

```bash
go test -count=1 -v -run '^(TestFixedSample|TestPublicSample|TestClassifierCatalogFrozen|TestExtractionVocabulary|TestJobDetailEvidence)$' ./internal/extract ./internal/skills
```

`go test -race ./...` in the same crawler job also runs the scorer.

## CI

Measurement commit `3a1eb099044f8204e98609574fac0366c15c5a1f`:

| Workflow | Run | Result |
|---|---|---|
| crawler | [46698201540](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46698201540) | success. vet, staticcheck, gosec, govulncheck, `go test -race`, classifier benchmark, extraction sample, linux/amd64 and linux/arm64 builds |
| web | [46698201576](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46698201576) | success |
| api | [46698201461](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46698201461) | see the latest status in the handoff if this table was written while it was still running |

Earlier push `b269d458a1a17100874bdc833264aa003164a3c4` failed in crawler `go vet` before the scorer ran: [46697471151](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46697471151).

No laptop test, lint, browser, crawl, or database command was run. `.cursor/cli.json` is not in the commits.

## Open

- A job-type sample that is not the classifier benchmark, with both classes large enough for the gate, and with the structured employment field saved beside the excerpt.
- Independent stated pay and batch-year postings. The saved 240 excerpts have neither.
- Whether "4-7+" should stay open-ended. The label says it is. The score line shows if the current rule keeps a closed 4–7.
- Intern titles currently feed the 0–1 experience rule even when the excerpt does not state years. That shows up as a field error where the label says years were not stated. The rule was not changed.
