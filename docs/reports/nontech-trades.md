# CR-6 trade titles · 2026-12-26

## Progress

[Run 52041871397](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52041871397) passed on 13a9114a39765315f9da913bd9f5482c7e07c1b3. Job 160912245720 passed vet, staticcheck, gosec, govulncheck, the race suite, classifier benchmark, extraction sample, preview and calibration and both Linux builds. No store timeout or retry. GitHub reported a Node 20 actions warning. No release.

2026-12-27 work-object follow-up from b041b23. The first push added 48 technical and 48 exclusion examples before rule edits. [Run 52040129523](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52040129523) on 5fa475e failed both new tests. The observed classifier missed 39 confident technical keeps and retained 37 exclusions. These are invented examples, separate from the owner's stored comparison and unseen set.

2026-12-27 stored-job follow-up from 8210012. Added technology pairs across trade groups and role, requirement and duty regressions before implementation. Run 52028544483 failed all three new test groups. Expanded the table and corrected a land surveying fixture. Run 52029599756 on 535334a caught training, building services, administrator and physical test overlaps. Narrowed the interpretation of those roles and checked physical tests before tool evidence. [Run 52030582421](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52030582421) passed on 8353103. No release.

2026-12-27 follow-up. Added synthetic title, duty and technical-domain regressions before changing the filter. Run 52023642813 failed at the race test step. Added further action-object checks and a stored-text parity test. Run 52024827053 on 3472652 exposed physical testing and billing-domain regressions. Added synthetic coverage and narrowed both rules. [Run 52025764045](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52025764045) passed on 93e7e52. No release.

Original work on 2026-12-26. Synthetic regressions and benchmark rows pushed first. Rules and stored-job preview passed CI on 567700a. No release.

## Work-object follow-up · 2026-12-27

- `crawler/internal/filter/trade_objects_test.go` checks that technical titles survive listing and receive confident observed keeps. The exclusions count unsure and pending decisions as failures. Commit 4392906 adds boundary tests and seven fresh versus compressed stored comparisons in `internal/store/mixed_duties_test.go`. Commit ec2adde adds 14 industrial, device and production cases.
- `crawler/internal/filter/trades.go` and `tech.go` separate production team names from production occupations. They recognize software diagnostics, business system data design, board or component debugging and computer hardware lifecycle evidence. For bare testing, mandatory software work can outweigh factory duties. Preference and familiarity controls protect the boundary.
- Building services and plant controls need an independent technical object when the title is mixed. The rules recognize control programming, robotics, embedded devices, board work and IP networks. Drawing tools and physical networks do not qualify. Management of territories, regions and process improvement is excluded without technical evidence.
- [Run 52041028462](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52041028462) on c9a42b6 retained two physical platform engineers as cloud roles and missed the precision bar at 0.949. Job 160909539112 reported 169 true positives, 9 false positives and 3 false negatives. The frozen benchmark includes an excluded electrical leadership row whose duties describe board and component debugging. The requested rule keeps that work. The label and bar are unchanged.
- 6b67887 adds purchasing, platform and control security cases. 13a9114 checks a platform role's physical qualifiers and distinguishes electronics buying from engineering. Industrial cybersecurity qualifies as security. The benchmark does not print per-row differences in the default workflow.
- Final benchmark precision 0.955, recall 0.988, domain accuracy 0.988 and subdomain micro-F1 0.955. There were 170 true positives, 8 false positives and 2 false negatives. The repository synthetic catalog holdout scored 1.000 on all four metrics. All 48 original technical examples and all 48 exclusions passed, along with the additional boundary, industrial and stored parity tests.
- The existing classifier consumes the same observed text for crawl and stored preview. No new request path, version bump, reclassification or change to detail reuse. Titles newly allowed to reach the description stage follow normal detail scheduling. A warm crawl can reuse prior stored decisions without a fresh description.
- No live catalog, external project files or independent holdout were inspected. The 26,684-row comparison and independent zero-loss and 87% targets remain for the owner's separate review. No changes to incomplete lists, benchmarks, thresholds or workflow.

Local commands included `gofmt -w` on changed Go files, `git diff --check b041b23`, `git commit`, `git push`, `gh run list -b task/nontech-trades-main`, `gh run view` with numbered runs and `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160906663744/logs` for the failing tests. Used the same GitHub Actions job endpoint for 160909539112 and 160912245720. Only GitHub Actions ran builds and tests.

```sh
gh run watch 52040129523 --interval 30 --exit-status
gh run watch 52041028462 --interval 30 --exit-status
gh run watch 52041871397 --interval 30 --exit-status
```

## Stored-job follow-up · 2026-12-27

The owner reported that about nine of the 32 previously shown jobs disappearing under 065a88f were technical. Those counts describe the earlier version. This change uses synthetic tests and does not access the catalog.

- `filter/trades.go` separates role and domain, recognizes architecture and engineering leadership, and pairs enterprise systems with technical roles in either order. A user of a business application does not qualify on that basis. Ambiguous resident and document administration roles use network, access configuration, construction and paperwork evidence.
- Bare test engineering considers mandatory qualifications as well as duties, after checking for physical test work. The evidence includes web and mobile applications, Python and containers, automated test equipment and hardware in the loop. Preferred sections and employer introductions are excluded.
- `filter/tech.go` and the mixed-title path share evidence for production cutover and recovery leadership and for computer and network hardware. The version, request policy and stored preview are unchanged.
- `filter/trades_test.go` pairs technology titles across all trade groups and exercises additional variants with the role on either side. Tests require a viable listing decision and a confident observed keep. Negative controls include supplier quality, stores, inventory, accounts, assistants, reception, transmission lines and towers, building supervision and power plants.
- 8d31507 introduced the initial failing tests. Run 52028544483 failed `TestTechnologyAcrossTradeGroups`, `TestTradeRoleAndObject` and `TestSharedRoleDuties`. The first test also found a fixture that did not exercise its intended surveying expression. a70e763 corrected it and added variant and boundary coverage. f14bc20 added reverse-order and equipment coverage before the implementation commit.
- 535334a failed run 52029599756. The new rules treated training as configuration, interpreted building services as a product, let an IT label settle ambiguous administration, and accepted test tools despite mechanical duties. 58625fb added training controls. 8353103 corrected precedence and evidence handling.
- 52030582421 passed on 83531035b346a6deb11de6266dfb79701411932b. Job 160875821910 passed vet, staticcheck, gosec, govulncheck, the race suite, classifier benchmark, extraction sample, publication preview and calibration, and both Linux builds. The two technology tables exercise 40 pairs and two title orders for 110 variants, or 300 synthetic cases. No store timeout occurred.

Used `git push`, `gh run list -b task/nontech-trades-main`, `gh run view` with each run number and the failed test output from GitHub Actions jobs 160869318305 and 160872600936. Local checks included `gofmt` and `git diff --check 8210012`. Builds and tests ran on GitHub Actions only.

```sh
gh run watch 52028544483 --interval 30 --exit-status
gh run watch 52029599756 --interval 30 --exit-status
gh run watch 52030582421 --interval 30 --exit-status
```

The new results do not measure the real stored-job delta or the independent holdout. Both remain for the independent review. No store tests, timeouts, workflows, readers or publication logic changed.

## Follow-up · 2026-12-27

The earlier trade gate decided from a single match in either direction. It could reject a trading application because of its business area or keep an unrelated role because the title mentioned software. Bare testing could also depend on a department or a count of tools.

- `crawler/internal/filter/trades.go` recognizes construction and utility disciplines, office operations, field sales, billing and clerical occupations, workshop and factory quality, purchasing and stock handling. A named technical role can establish scope independently of the trade. An environment suffix alone no longer names an occupation.
- `tech.go` and `occupations.go` route ambiguous listings to duties. The observed path removes employer boilerplate and uses the JD splitter. It checks the object of testing, configuration, support, UI design, coding and automation. Seniority alone cannot turn bare testing into software QA. A bare test role without enough evidence remains unsure.
- `trades_test.go` uses invented descriptions and titles. `internal/store/mixed_duties_test.go` compares complete fresh and stored decisions through the existing compressed-text preview helper, including drops. No changes to preview, incomplete-list handling, migrations, thresholds or benchmark fixtures.

### GitHub Actions evidence

Used `git push`, `gh run list -b task/nontech-trades-main`, `gh run view` with the numbered runs, and these watches.

```sh
gh run watch 52023642813 --interval 30 --exit-status
gh run watch 52024827053 --interval 30 --exit-status
gh run watch 52025764045 --interval 30 --exit-status
```

- fe3887e introduced failing synthetic tests before any rule edits. The test step failed on 52023642813.
- af41800 added the parity and action tests before 3472652. The two commits went up together. Failed test output for job 160857295928 showed that physical testing could reach analytics and a billing product could mask technical leadership.
- 93e7e52 limits billing to occupational phrases and removes physical testing as a standalone technical hint. Job 160860246572 passed vet, staticcheck, gosec, govulncheck, the race suite, classifier benchmark, extraction sample, publication preview and company calibration, and linux/amd64 and linux/arm64 builds. GitHub warned about Node 20 actions. Workflow edits are outside scope.

### Reproduction and limits

Use the existing crawler task workflow on a crawler push. The race suite runs `go test -race ./...` in `crawler/`, followed by the existing benchmark, extraction, preview and calibration steps and both Linux builds. Local checks were source review, formatting and `git diff --check`. The only external project input examined was the permitted titles CSV. No external workspace logs or independent audit inputs were used. Failed test diagnostics came from this branch’s GitHub Actions job.

Both paths classify the same text with the same rules. The preview remains read-only. Version 6 is unchanged on this unreleased branch. A new version would invalidate board ETags. Existing excluded signatures and stored detail-only postings can skip a new decision in `crawl/run.go` when no description is read. No page re-request or stored-label rewrite was added. Re-evaluating every such row during a warm crawl would require work outside this change.

The independent unseen set was unavailable within scope. Its 87% exclusion and zero technical loss targets still require independent verification. The synthetic regressions and existing benchmark cannot measure those rates. Live catalog impact remains unmeasured.

## Why the eight examples could appear

Source trace at a81f63a with a neutral department. Only titles were supplied. The historical descriptions, department evidence and resolver results are unknown. A software mention alone does not guarantee acceptance.

| Example by discipline | Original route |
|---|---|
| Roads engineering | No matching discipline exclusion. Description decides, otherwise unsure. |
| Principal engineering for bridges | Principal engineering supplied a weak software label. Duties could corroborate it or leave it unsure. |
| Plumbing and fire protection | Neither specialty matched. Description decides, otherwise unsure. |
| Structures associate | Only narrower structural engineering wording matched. Description decides, otherwise unsure. |
| BIM technician | No BIM rule. Description decides, otherwise unsure. |
| Field sales executive | The sales executive occupation requested duties before commercial exclusion. More technical than business clauses produced a JD keep, otherwise a drop. |
| Lease administration | No lease rule. Office exclusions covered other titles. Description decides, otherwise unsure. |
| Vigilance and security | Guard and physical security wording missed vigilance. Bare security supplied no conclusive title role. Description decides, otherwise unsure. |

See the original filter/tech.go lines 281–296, 339–378, 381–419, 531–567 and filter/occupations.go lines 39–59. Unsure rows require separate resolution for publication. None of these eight was a strong title keep.

## Changes and review

The trade gate runs before occupation scoring and description refinement. Explicit technical work wins. Bare test engineering previously matched QA immediately and now needs evidence. GIS and Oracle modules map to IT systems. Rules 6 invalidates the board ETag for the next complete list. A decisive title drop happens before normal detail scheduling (crawl/run.go lines 734, 1058–1068, 1090). No new page fetch or backfill was added. Existing reuse at lines 1255–1268 may retain old labels for kept detail-only jobs without fresh text. A version bump is not a bulk rewrite.

Before rollout, run `naukri247 publication-preview > preview.jsonl` with a configured database and check the exit status before reviewing the file. It streams one row per jobs.jobs ID, including hidden and unchanged rows. Compare old and new decision (keep, unsure or drop), reason, domains and subdomains. Published is current visibility. Old comes from stored labels and uncertainty, with legacy for missing reasons. New uses stored text, worksite checks and the same published employer cohorts as reclassify dry-run. Previously discarded listings absent from jobs.jobs cannot be compared. No live database, site, or employer requests were made.

## Original verification · 2026-12-26

Only GitHub Actions ran tests. Used `git push` and `gh run watch RUN_ID --interval 30 --exit-status` (20 seconds for the first run), with job logs from `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/JOB_ID/logs`. Locally used `git diff --check`.

- c29b81b / 51903267294 failed the new trade, technical and generic title tests and extended benchmark before implementation.
- 52ddc29 / 51904231994 exposed a physical security overlap and a 12.53 s role refresh against a 10 s limit. The fix removes guarding phrases before checking independent technical work. The timing test is unchanged.
- 567700a / [51905270461](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51905270461) passed lint, race tests, classifier benchmark, extraction, preview and calibration, and Linux amd64 and arm64 builds. Benchmark precision 0.960, recall 0.988, domain accuracy 0.988, subdomain micro-F1 0.955. Role refresh took 4.04 s for 20,000 writes in calibration.

Open questions are limited to the actual catalog impact and historical decision evidence. No private material was added to fixtures or the benchmark.
