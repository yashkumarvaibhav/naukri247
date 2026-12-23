# Experience reading · 2026-12-24

## Progress

- Third round from `16883cb`. Added 168 contextual minimum labels, education-path regressions, and per-row preservation against the prior Actions results for dev and dev2 and the supplied trial for dev3.
- Bound education labels on either side of the duration. Kept independent overall minima, handled ordinary and fallback paths separately, and accepted tilde ranges and possessive activity wording.
- Extended required and optional headings, qualification wording, parenthesized skill lists, and explicit graduate-to-years ranges. Added evidence and scope tests.
- [Red run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51441878620) reproduced 124 correct text-only minimums on the unchanged parser. Added an independent guard for this baseline as well as the 128 trial controls, and excluded employer-scale statistics adjacent to company tenure.

- Corrected the longer alternative after a bachelor requirement when the employer omits the word “equivalent”. Added regression tests and the three-sample results.

## Third-round evidence

The owner reported that a second read-only trial on `16883cb` gained 846 jobs with years, cleared the campus and company-claim failures, scored 52/60 on a fresh blind sample and lowered about nine valid live values. This round has no new catalog-wide measurements. The supplied “blind label” rows are now development data. Performance on them cannot establish 95% on a new blind sample.

### Evaluation method

- Added `crawler/internal/extract/testdata/experience-context3.jsonl` in the order of `dev3.jsonl`. It includes heading context, duration sentences and their neighbors. Source URLs and email addresses were redacted. The tests use title and contextual text, without job IDs, stored values or expected years as parser inputs. A question mark represents no stated numeric minimum. The first two samples still require both endpoints to match. The third scores only the minimum.
- `TestAuditHoldoutYears/Context` reads one prior parser decision per row from the adjacent `.baseline` files. The first two files use the previous exact-tip [Actions log](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51439299149/job/158952169260). The new file uses the [test-only run on 17e0bb4](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51441878620/job/158961029423). A regression on any correct baseline row fails CI independently of aggregate accuracy. The third sample also checks the 128 correct trial values. For pre-existing differences, only the supplied label or the unchanged baseline output is permitted. Every difference from the label is still a miss.
- The minimum gates are 160/168 overall and 133/140 in the blind-label group. The unchanged parser failed the new education tests and scored 124/168 (73.8%) on the contextual fixtures. The supplied trial had 128/168 (76.2%) correct. Of those, 123 also matched on the unchanged text-only run. One more text-only prediction was correct where the supplied trial was wrong.
- Reproduction in the existing GitHub Actions crawler checkout uses `go test -race ./...` and the workflow’s verbose extraction step. The focused command is `go test -count=1 -v -run '^TestAuditHoldoutYears$/^Context$' ./internal/extract` from `crawler/`. No builds, tests, live queries or database work ran locally. I inspected the supplied files, prepared fixtures, used `gofmt -w` on edits, ran `git diff --check`, pushed only this task branch and read the run metadata and test logs with `gh`.

### Six differences between the supplied trial and the unchanged text parser

| Dev3 row | Job | Trial | Text before | Label | Evidence |
|---:|---:|---:|---:|---:|---|
| 28 | 13529 | 2 | 13 | 2 | A company introduction combines tenure and headcount before a two-year requirement. |
| 33 | 14174 | 6 | 5 | 6 | The description gives 5–10 years. Six is absent from the title and duration text. |
| 124 | 13110 | 5 | 7 | 7 | The header specifies seven total, five relevant. |
| 126 | 16609 | 0 | 2 | 0 | The lower endpoint is written as “Fresher”. |
| 152 | 13527 | 3 | unknown | 3 | An employer tenure claim conflicts with the 3–5 role band. |
| 153 | 13692 | 2 | 4 | 2 | The 4–8 header and the two-year SAP minimum have different scopes. |

No raw structured experience fields were provided. Structured precedence is unchanged. Stored output cannot safely be used to reconstruct the source field.

### Changes since 16883cb

- Detect degree labels on either side of a duration, including abbreviated and bracketed forms. Resolve bachelor, ordinary, advanced-degree and fallback paths before applying independent requirements. Repeated requirements for the same degree use the stronger minimum. A separate role floor can exceed a degree range.
- Read tilde ranges, possessive activities, post-qualification durations, headings such as “Experience required” and “Education & Experience”, and skill amounts in parentheses under experience lists. Distinguish an additional ideal-candidate section from the required list.
- Recognize ranges starting at fresher or new-graduate eligibility. Exclude a company tenure claim that introduces headcount or customer counts. No ID or employer exceptions. No changes to the API, screens, database schema, schedules, workflow, classifier or rule versions.

### Third-round scores and misses

The [first implementation run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51443105124/job/158965300938) scored 165/168 and failed the preservation check. Row 70 (17056) changed from 12 to 14. An unlabelled longer alternative in parentheses after the bachelor amount was treated as a separate floor. The correction keeps the bachelor amount for this kind of alternative and adds two regression examples.

| Sample | Scored field | Before, same text | After | Previously correct text retained |
|---|---|---:|---:|---:|
| dev | Both endpoints | 90/98 | 90/98 | 90/90 |
| dev2 | Both endpoints | 97/100 | 97/100 | 97/97 |
| dev3 | Minimum | 124/168 | 166/168 | 124/124 |

Dev and dev2 have unchanged rule scores and miss lists. The detailed tables in [Dev by original rule](#dev-by-original-rule) and [Dev2 by original rule](#dev2-by-original-rule) apply to both rounds. No labels were replaced. The exact-tip Actions link is in the handoff.

| Dev3 rule | Minimum correct | Missed rows |
|---|---:|---|
| Blind label | 138/140 | 33, 153 |
| Bachelor path, years written before the degree | 16/16 | — |
| Bachelor path | 5/5 | — |
| Overall years apply to every degree path | 3/3 | — |
| Equivalent experience replaces a credential, leaving the separate four-year floor | 1/1 | — |
| No-degree path differs from bachelor path | 1/1 | — |
| Possessive activity wording | 1/1 | — |
| Range with a tilde | 1/1 | — |
| **Total** | **166/168 (98.8%)** | **2** |

All 40 rows marked wrong in the supplied second trial now match the minimum label on contextual text. One of these (124) already matched in the pre-change text replay. Of the 128 marked correct in that trial, 126 match here. The other two remain unchanged from the pre-change text replay. The CI guard checks all 128 individually and requires at least 126 exact matches in addition to preserving every correct text result.

| Dev3 row | Job | Trial and expected | Text before and after | Assessment |
|---:|---:|---:|---:|---|
| 33 | 14174 | 6 | 5 | The only applicable stated range is 5–10 years in software development. The source of the six-year minimum is unavailable. I disagree with six as a text-only label. |
| 153 | 13692 | 2 | 4 | The header gives 4–8 years overall. Two years is the narrower SAP requirement. Under the higher overall rule I disagree with two as a text-only label. |

These two jobs could retain different values with structured employer input. There is no evidence here that the stored values came from that source. The text results cannot certify preservation of every live value or resolve the roughly nine reported lowerings without a new read-only trial.

## Second-round history

- Follow-up from `609913c`. The owner’s read-only trial found 825 gains, 56 losses of valid years and 15 campus jobs assigned 50 years. The previous excerpt results did not establish safety. Added broader context for both samples and a guard for all 43 correct trial decisions.
- Filtered non-applicant and onboarding durations, applied the minimum cutoff to structured fields and text, and separated tool preferences from optional year amounts.
- Separated specialist bands from role ceilings and kept equivalent-experience alternatives local to the linked statements.
- Added labelled skill minima and kept optional amounts in the evidence without selecting them.

- Replaced the short TSV and its alternate assertions with two context samples. Full history follows below.
- Preserved overlap and conflicts for ordinary role headers, limited standalone month labels to the following amount, and ensured an upper-only month statement cannot manufacture a minimum. Kept `extract.Version` at 6.

## Correction after the live trial

**The original result was insufficient for merge.** The previous 88/98 came from short excerpts. It missed the effect of distant headings, company claims, biographies and onboarding milestones. It cannot establish that the changes preserve valid live years or campus eligibility. The owner observed 825 gains, 56 losses of good years and 15 campus jobs incorrectly assigned 50 years in a read-only trial on 9,201 jobs. Those are pre-fix observations. The subsequent owner trial is recorded above.

The new samples include heading context and neighboring sentences for durations in both files. They preserve the order of the source jobs. The parser sees title and contextual text only. The expected pair is never replaced by a second assertion value. Both missing bounds, a single missing side and a numeric zero are distinct. A synthetic early-career bucket and a suggestion are excluded from employer numeric scoring. The samples omit unrelated portions of the descriptions, so the evidence applies to these excerpts only. No estimate of catalog-wide accuracy follows from this score.

The second file contains 42 rows literally marked “already right, keep” and one “nice to have only” row with the correct trial output. `TestKeepExperienceDecisions` checks both ends of all 43 against the trial and label, independently of the aggregate scores. The other contextual tests cover applicant and founder wording, maximum allowed minimum, bare month milestones, skill preferences, disjoint overall requirements, and local degree alternatives.

The first test push `d38f7ba` omitted the ignored JSONL fixtures and was cancelled by the next test-only push `4c606c8` that included them. The branch workflow cancels earlier runs, so implementation commits were batched while waiting for the red run.

## Original implementation history

- Started from `bd1df42` on `task/experience-reading`. Added failing decision and evidence tests and 98 short development excerpts in label order. Initial red run confirmed.
- Reviewed older degree expectations. Restored heading and degree context in the excerpts and removed trailing material after the last duration.
- Implemented scoped duration collection, bachelor and alternative selection, highest floor and overlap. The title path keeps its separate scope.
- Wired private evidence into fresh and stored coverage, with structured precedence and version 6.
- Added paired gain, loss, rise and fall counts to the existing read-only published-feed preview.
- Kept the supplied labels in the score and separate rule-based assertions for disputed or incomplete examples. Included the score in the verbose extraction job.
- Extended parser coverage to shared units, trailing preferences, postfixed degree names and maximum-only skills.
- [Implementation run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51431002507) on `4e733da` passed the crawler suite and both Linux builds. Its archived sample exposed an overbroad exclusion of combined applicant experience. Scoped that exclusion to company and founder context and added positive and negative regressions. See the exact-tip run in the handoff.

## Existing expectations

`TestFullDescriptionExperienceContext` now expects 6+ for all three bachelor 6+ / master 4+ cases (possessive degree names, spelled-out science degrees, reversed order across lines). Previously all three were unknown. The separate 4–5 role band still applies when a doctorate or master's path has a lower floor.

`TestAuditHoldoutYears` keeps the same precision and recall gates. These nine old negative labels expressly abstained on education paths. Each now uses the stated bachelor's path per rule 2.

| Old sample | New years | Reason |
|---|---|---|
| 9533 | 10+ | Bachelor's at least 10, master's at least 15 |
| 8531 | 17–18 | Bachelor's band, with a separate two-year management requirement |
| 8490 | 5–8 | Bachelor's band among three paths, Salesforce is preferred |
| 12054 | 8+ | Bachelor's plus eight, advanced degree plus six, design minimum four |
| 11872 | 4+ | Bachelor's four, master's three |
| 2614 | 15+ | Bachelor's 15, master's eight, no amount for equivalent experience |
| 8457 | 6–8 | Bachelor's band, unnumbered doctorate. Joined the fixture break inside “6 t … o 8 years” |
| 2739 | 8+ | Bachelor of Science eight, Master of Science six |
| 12121 | 4–6 | BE/BTech band follows the number, ME/MS/MTech is 2–4 |

## What changed

`parse.ReadExperience` collects numeric evidence before deciding the filter bounds. It keeps pursuing required sections after optional ones, accepts field, role and label wording, and resolves degree and ordinary alternatives before combining independent minima. Role bands constrain the upper end. A conflict about the same overall experience blocks both an inferred 0–1 bucket and a suggestion. Title scope, structured precedence and original month units remain separate. All sources reject minima of 25 years or above. Textual months require experience context. A sole Desired Experience section counts, and preferences on technologies leave the duration required.

The same coverage path now sends the resolved minimum to seniority, the 24-month veto and fresher eligibility. Losing degree paths and optional amounts cannot supply that veto. Global and company suggestions still require no employer years and no conflict. Version 6 refreshes the same facts on stored jobs, including removal of stale evidence. The array in `details.experience_requirements` has at most eight statements. A selected statement outside the first eight replaces the eighth. Open bounds serialize as null. The selected item identifies the minimum, or the maximum if that is the only bound. The overlap can use another item's upper bound.

Only the crawler reads or writes this new key. The publication projections in migrations 032 and 035 read specific details keys. Neither exposes the array. No API or screen was changed or exercised.

## Verification and reproduction

- Worktree commands included `git status -sb`, `git rev-parse bd1df42`, file inspection, Python excerpt preparation on the two supplied JSONL files, `gofmt -w` on edited Go files, `git diff --check`, small commits and branch-only pushes. No local builds, tests, database work or live job requests.
- [Initial red run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51429844713) on `ac0d24b` failed in `TestExperienceReading`, `TestExperienceDecisions` and `TestExperienceRequirements`. The first test had 86 differences on the first excerpt cut. Context was subsequently restored to the fixtures, so this count is not a paired comparison.
- The existing crawler task runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...` and `go test -race ./...` in GitHub Actions. Its verbose extraction step includes `TestAuditHoldoutYears/Context`. To isolate that score in a CI checkout under `crawler/`, use `go test -count=1 -v -run '^TestAuditHoldoutYears$/^Context$' ./internal/extract`.
- `naukri247 reextract --dry-run` retains the repeatable-read, read-only preview. Among published jobs, a gain moves from neither bound to either bound, a loss does the reverse. Raises and drops compare two present minimum filter years, including zero. Changes to a ceiling alone are excluded from rises and falls. Suggestions alone are outside these counts. The actual archive was not accessed.

## Context fixtures

The files are `crawler/internal/extract/testdata/experience-context.jsonl` (dev, 98) and `experience-context2.jsonl` (dev2, 100). The trial column in dev2 is used only for the preservation test. The parser receives no stored years, job ID, company lookup or hidden source fields. Link and email text was redacted and founder names in bios were abbreviated.

## Ten stored-to-excerpt examples

| Job | Stored | New | Deciding evidence |
|---|---|---|---|
| 19208 | unknown | 4–10 | Duration as a developer |
| 16230 | unknown | 5+ | Bachelor's five versus master's three |
| 23388 | unknown | 6–9 | Combined requirements and preferred experience heading |
| 15896 | unknown | 10–20 | Separate decimal minimum and maximum labels |
| 25726 | 3–3 | 5+ | BS at least five, MS three |
| 20182 | unknown | 7+ | Seven overall and two with dbt |
| 11411 | 2+ | 4–7 | Digital adoption band with a two-year tool requirement |
| 8530 | 3+ | 5–8 | Bachelor band and shorter Salesforce requirement |
| 14572 | unknown | 2+ | Four in investigations or two in incident response |
| 1010 | 4+ | 15+ | Fifteen in software development and four in automation |

## Second-round results before the degree-path changes

[Failing tests on 4c606c8](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51436572349/job/158942836792) reproduced 88/98 and 43/100 on the unchanged parser. Comparing the logged outputs against the supplied trial values found **100/100 identical dev2 decisions**. The 57 mismatches against expected years were all present in the baseline. The campus eligibility and applicant-scope tests also failed as intended.

[Actions on 3ddfd53](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51437946362/job/158947534663) passed with **90/98 on dev (91.8%)** and **97/100 on dev2 (97%)**. This corrected 54 of 57 dev2 errors with all 43 correct decisions preserved. The dates, counts and examples in this report refer to the specific runs linked. The handoff identifies the exact final push and its run, which also exercises the additional header and month tests. The current score floors use 90 and 97 original labels respectively. The independent guard fails on any change to a correct dev2 decision.

The 329-row archived years check reported 99.39% precision and recall, the 80-job years audit reported 96.10% for each, and the 122-job fresher audit reported 100% for each. The audit thresholds and original 80-job expectations from `609913c` are unchanged. No production query, backfill, merge or deployment was performed.

### Dev2 by original rule

| Rule | Exact | Missed rows |
|---|---:|---|
| Already right, keep | 42/42 | — |
| Preferred refers to a tool or detail | 14/15 | 27 |
| Narrower range is not a contradiction | 13/13 | — |
| Company or mentor claim | 12/12 | — |
| Desired experience is the only requirement list | 6/7 | 21 |
| Header range stays | 4/4 | — |
| Not a duration of experience | 2/3 | 37 |
| Highest required minimum | 2/2 | — |
| Nice to have only | 1/1 | — |
| Lowest of real alternatives | 1/1 | — |

### Every dev2 miss

| Row | Job | Expected | Read | Assessment |
|---:|---:|---|---|---|
| 21 | 19289 | 7+ | unknown | There is an explicit Requirements list before Desired Experience. I disagree with the “only requirement list” classification under rule 4. |
| 27 | 3390 | 10+ | 6+ | Six years is under Required Qualifications with Python preferred. Ten is under Preferred Qualifications. The written rule excludes ten. |
| 37 | 18503 | unknown | 1–3 | The three onboarding milestones are ignored. A separate Requirements bullet explicitly asks for 1–3 years of robotics or mechatronics experience. I disagree with the unknown label. |

Row 83 (22362) scores as unknown, matching its label, but warrants review. Its milestones are excluded correctly. Minimum qualifications also mentions “3+ years smart-contract engineering” and “2+ years shipping production DeFi”. These bare noun and activity forms are outside the current recognized wording. The matching label therefore does not demonstrate that all real requirements were captured.

### Dev by original rule

| Rule | Exact | Missed rows |
|---|---:|---|
| Highest required minimum | 28/30 | 28, 77 |
| Wording | 23/24 | 35 |
| Bachelor path | 18/18 | — |
| Required despite a nice-to-have heading | 9/9 | — |
| Control, keep | 4/7 | 63, 84, 85 |
| Preferred only or not a requirement | 4/5 | 48 |
| Overlap of two role ranges | 2/2 | — |
| Contradiction, leave open | 0/1 | 56 |
| Only degree path given | 1/1 | — |
| Lowest of real alternatives | 1/1 | — |

### Every dev miss

| Row | Job | Expected | Read | Assessment |
|---:|---:|---|---|---|
| 28 | 17006 | 8–10 | 8+ | Eight years in backend development and five in Node.js. Ten appears only in stored bounds. |
| 35 | 5511 | 8–12 | unknown | Explicit Preferred Education and Experience. I disagree with counting this band as required. |
| 48 | 8046 | unknown | 5+ | The bachelor requirement is in Basic Qualifications, before the preferred storage section. I disagree with omitting it. |
| 56 | 9039 | unknown | 6–9 | Previously correct against this label. The two bands refer to financial services (2–5) and application development (6–9). The revised rule allows separate scopes. This decision is a regression against the original label and deserves review. |
| 63 | 16269 | 3–5 | up to 5 | No stated lower bound in the supplied text. |
| 77 | 16565 | 8–9 | 8+ | Nine appears only in stored bounds. |
| 84 | 14049 | 6–10 | 6+ | Security requires six or more. The founder claim supplies no job ceiling. |
| 85 | 14050 | 1–3 | unknown | The only numeric duration is about founders. Neither stored endpoint is an applicant requirement in the supplied text. |

Dev rows 11 and 58 now count their sole desired lists. Row 54 now keeps the higher technical range alongside the industry band. These three recoveries and the changed decision on row 56 account for the net gain of two. For rows 28, 63, 77, 84 and 85, the missing endpoints may depend on source fields absent from dev. Stored outputs were never reused as input.
