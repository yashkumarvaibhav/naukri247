# Experience reading · 2026-12-24

## Progress

- Follow-up from `609913c`. The owner’s read-only trial found 825 gains, 56 losses of valid years and 15 campus jobs assigned 50 years. The previous excerpt results did not establish safety. Added broader context for both samples and a guard for all 43 correct trial decisions.
- Filtered non-applicant and onboarding durations, applied the minimum cutoff to structured fields and text, and separated tool preferences from optional year amounts.
- Separated specialist bands from role ceilings and kept equivalent-experience alternatives local to the linked statements.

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

`parse.ReadExperience` collects numeric evidence before deciding the filter bounds. It keeps pursuing required sections after optional ones, accepts field, role and label wording, and resolves degree and ordinary alternatives before combining independent minima. Role bands constrain the upper end. An incompatible role band blocks both an inferred 0–1 bucket and a suggestion. Title scope, structured precedence and original month units remain separate.

The same coverage path now sends the resolved minimum to seniority, the 24-month veto and fresher eligibility. Losing degree paths and optional amounts cannot supply that veto. Global and company suggestions still require no employer years and no conflict. Version 6 refreshes the same facts on stored jobs, including removal of stale evidence. The array in `details.experience_requirements` has at most eight statements. A selected statement outside the first eight replaces the eighth. Open bounds serialize as null. The selected item identifies the minimum, or the maximum if that is the only bound. The overlap can use another item's upper bound.

Only the crawler reads or writes this new key. The publication projections in migrations 032 and 035 read specific details keys. Neither exposes the array. No API or screen was changed or exercised.

## Verification and reproduction

- Worktree commands included `git status -sb`, `git rev-parse bd1df42`, file inspection, a Python excerpt preparation step on only the supplied JSONL, `gofmt -w` on edited Go files, `git diff --check`, small commits and branch-only pushes. No local builds, tests, database work or live job requests.
- [Initial red run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51429844713) on `ac0d24b` failed in `TestExperienceReading`, `TestExperienceDecisions` and `TestExperienceRequirements`. The first test had 86 differences on the first excerpt cut. Context was subsequently restored to the fixtures, so this count is not a paired comparison.
- The existing crawler task runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...` and `go test -race ./...` in GitHub Actions. Its verbose extraction step includes `TestAuditHoldoutYears/ExperienceReading`. To isolate that score in a CI checkout under `crawler/`, use `go test -count=1 -v -run '^TestAuditHoldoutYears$/^ExperienceReading$' ./internal/extract`.
- `naukri247 reextract --dry-run` retains the repeatable-read, read-only preview. Among published jobs, a gain moves from neither bound to either bound, a loss does the reverse. Raises and drops compare two present minimum filter years, including zero. Changes to a ceiling alone are excluded from rises and falls. Suggestions alone are outside these counts. The actual archive was not accessed.

## Development sample

The 98 rows in `crawler/internal/extract/testdata/experience-reading.tsv` follow the order of `dev.jsonl`. They contain title and short duration excerpts with section context, no whole postings. The second column always holds the original expected pair. The optional fifth column gives a separate regression assertion for a disputed or underspecified row. Only the original pair earns score credit. Stored bounds are historical outputs, never parser inputs. No structured source fields were supplied. A missing side is different from zero. Both sides must match, including unknown. The score describes these excerpts, not a full-description replay, an independent holdout or projected live coverage.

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

## Results on the 98 labels

[Actions sample output](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51431002507/job/158923636036) on `4e733da` gave **88/98 exact bounds (89.8%)**. Every miss is included below.

| Supplied rule | Exact | Missed rows |
|---|---:|---|
| Highest required minimum | 27/30 | 28, 54, 77 |
| Wording | 23/24 | 35 |
| Bachelor path | 18/18 | — |
| Required despite a nice-to-have heading | 8/9 | 11 |
| Control, keep | 4/7 | 63, 84, 85 |
| Preferred only or not a requirement | 4/5 | 48 |
| Overlap of two role ranges | 2/2 | — |
| Contradiction, leave open | 1/1 | — |
| Only degree path given | 0/1 | 58 |
| Lowest of real alternatives | 1/1 | — |

| Row | Job | Label | Read | Assessment |
|---:|---:|---|---|---|
| 11 | 25692 | 0–3 | unknown | Under “Desired Qualifications and Experience”. Rule 5 excludes it. |
| 28 | 17006 | 8–10 | 8+ | Text gives eight years in backend development and five in Node.js. Ten appears only in the stored bounds. |
| 35 | 5511 | 8–12 | unknown | Under “Preferred Education and Experience”. Rule 5 excludes it. |
| 48 | 8046 | unknown | 5+ | “Basic Qualifications” gives the bachelor path five years before the preferred storage section. I disagree with this negative label. |
| 54 | 20265 | 4–9 | unknown | 2–3 years in financial services and 4–9 in SQL and .NET. The parser reads the former as a role cap. These may be independent specialties. The text does not establish that interpretation conclusively. |
| 58 | 17940 | 1–2 | unknown | The master path is under “Desired Skills and Experience”. Rule 5 excludes it. |
| 63 | 16269 | 3–5 | up to 5 | The text states only an upper bound. Three appears only in the stored bounds. |
| 77 | 16565 | 8–9 | 8+ | Cloud operations requires eight or more. Nine appears only in the stored bounds. |
| 84 | 14049 | 6–10 | 6+ | Security requires six or more. The founders' combined tenure cannot supply the missing ceiling. |
| 85 | 14050 | 1–3 | unknown | The duration belongs to the founding team. Neither stored endpoint appears as a role requirement. |

Rows 28, 63, 77, 84 and 85 may depend on source metadata absent from the supplied file. Reusing the stored answers as inputs would hide that limitation. In production a parseable structured field still wins. No raw field was inferred from the stored pair.

The 80-row audit reported precision and recall of 96.10% each. The remaining differences were 8411 (12–12 after intersecting the bachelor and overall bands, label 10–12), 12180 (9–13, label 9+) and 9978 (4–7, label 4+). The latter two ceilings come from the titles. The 122-row fresher audit reported 100% precision and recall. No existing threshold was lowered.
