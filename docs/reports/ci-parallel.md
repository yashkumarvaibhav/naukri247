# Parallel CI

## Progress

All workflow changes are complete, pushed on `task/ci-parallel`, and verified green in GitHub Actions with no local builds or tests. Final code SHA: `b30a6a3463bc879cce5adbcea6aa4cb60141d799` (for `crawler.yml`; `api.yml` unchanged since `c7fc9fc743366c16e0259f8e37e5413251b7d25b`, `web.yml` unchanged since `24826cb882ef0a231412c3672060fc3daf603fd2`; base `main` `b41b77d89dafe61025e639f6472a2f1a36ad611a`).

- `api`: 6/6 jobs (`core`, `browser-dev-mobile`, `browser-dev-desktop`, `browser-prod-mobile`, `browser-prod-desktop`, `browser-ordered`). Wall-clock dropped from `1852s` (`30m52s`) to `756s` (`12m36s`).
- `crawler`: 7/8 jobs (`store` split into `store-1` via `-run '^TestCompanyLadderCost$'` and `store-2` via `-skip '^TestCompanyLadderCost$'`, with no hand-kept test list and a check that `TestCompanyLadderCost` exists). Wall-clock dropped from `264s` (`4m24s` longest job) to `217s` (`3m37s` longest job; `3m46s` run duration on `b30a6a34`; `3m28s` on `5e432a76`).
- `web`: 2/3 jobs (unchanged job layout). `preview` was **not** split because on `b41b77d8` `browser checks and screenshots` took `99.4s` (`80.0s` on `24826cb8`), so splitting cannot save two minutes. Added Playwright Chromium caching via `actions/cache@v4` (`playwright-<os>-<version>`).

## Changes

- `.github/workflows/api.yml`:
  - `core` runs `actionlint`, profile catalog parity + artifact, Java formatting + artifact, full DB role-refusal checks, crawler `migrate`, `api-catalog-grants.sql`, `mvn verify` (including speed tests with no browsers on the runner), `verify-api-role.sql`, release jar + checksum + `naukri247-api-release-<sha>`, fake-provider exclusion, Surefire artifact, and `git diff --exit-code -- api/src`.
  - `browser-dev-mobile`, `browser-dev-desktop`, `browser-prod-mobile`, and `browser-prod-desktop` each start their own PostgreSQL 18, apply roles/migrations/seed, run `mvn -B -f api/pom.xml -Drelease.sha="$GITHUB_SHA" -Dtest=BrandedMailsTest test dependency:build-classpath -Dmdep.outputFile=target/ci-classpath` (so `api/target/mails/` exists for `browser/branded-emails.spec.ts` without waiting for `core`), start `CiServer`, cache Playwright Chromium (`actions/cache@v4`), run one Playwright project with `workers: 1` and `retries: 0`, and upload `part-accounts-browser-<job>-<sha>` (`retention-days: 1`) containing `web/test-results/` and its per-project `web/playwright-report/<suite>-<project>/`.
  - `browser-ordered` runs with `needs:` on the four split browser jobs and `if: always()`, executes the fixture-retry unit test, cold homepage, tracker (+ `naukri247-tracker-<sha>`), admin gallery (+ `naukri247-admin-gallery-<sha>`), catalog outage + jobs-down dev/prod, and stopped API dev/prod in their original order, downloads the four part artifacts (failing if any succeeded job's part is missing), merges them into `web/`, and uploads all 14 remaining original artifact names.
  - Because `browser-ordered` uses `if: always()`, the 12 success-only `production-connected` PNG artifacts are gated on `success() && needs.browser-dev-mobile.result == 'success' && needs.browser-dev-desktop.result == 'success' && needs.browser-prod-mobile.result == 'success' && needs.browser-prod-desktop.result == 'success'`, matching the original workflow. Workflow name, push triggers, permissions, timeouts, versions, and runner type are unchanged.
- `.github/workflows/crawler.yml`:
  - Split `store` into `store-1` (`-run '^TestCompanyLadderCost$'`, `143.276s` test time under `-race` on `b30a6a34`) and `store-2` (`-skip '^TestCompanyLadderCost$'`, `134.651s` test time under `-race` on `b30a6a34`). A 3-way split could not finish faster than `TestCompanyLadderCost` alone (`103s`–`143s` across runs).
  - Removed the 117-name shard lists and diff check so branches that add or remove store tests never need to edit the workflow. `store-1` keeps a single `go test -list '^(Test|Example|Fuzz)' ./internal/store` check that `TestCompanyLadderCost` still exists and logs the listed test count. `-race`, `-timeout=25m`, and all other settings are preserved.
  - Audited `api.yml` and `web.yml` diffs against `b41b77d8`: no new hand-kept test or class lists were added. The 28-spec `production-connected` list in `api.yml` was pre-existing and left unchanged; `browser-dev-*` runs `npm run test:browser -- --project=<project>` and `core` runs `mvn verify`.
- `.github/workflows/web.yml`:
  - Kept the single `preview` job (`release-gate-probe` unchanged). Added `actions/cache@v4` for `~/.cache/ms-playwright` keyed on `runner.os` and `@playwright/test` version (`1.64.1`), running `npx playwright install-deps chromium` on hit and `--with-deps` on miss.
- No product code, tests, migrations, or fixtures were changed (`git diff --stat b41b77d8..c7fc9fc7` touches only `.github/workflows/{api,crawler,web}.yml`).

## Failure recorded (D-266)

- Commit `24826cb882ef0a231412c3672060fc3daf603fd2`, run `52663252270` (`api (task)`): `core` (`325s`) and `browser-ordered` (`368s`) passed. All four split browser jobs (`browser-dev-mobile` `427s`, `browser-dev-desktop` `442s`, `browser-prod-mobile` `333s`, `browser-prod-desktop` `364s`) failed solely on `browser/branded-emails.spec.ts:8:1` (`Expected length: 16, Received length: 0`) because `api/target/mails/` is written by `BrandedMailsTest`. Fixed in `5e432a76` by running `-Dtest=BrandedMailsTest test` in `&compile-api-classpath` (0.4s, no DB/network/env required).
- Commit `5e432a76d8f4b27fb1ca874661062d3866e82fda`, run `52665309867` (`api (task)`): passed, but ZIP central-directory comparison showed `naukri247-accounts-browser` had `4,071` files vs `4,114` on `b41b77d8` because `browser/legal.spec.ts:29` writes 44 PNGs to `test-results/naukri247-legal-pages-gallery-${GITHUB_SHA}/` outside `test-results/connected/`. Fixed in `c7fc9fc7` by uploading `web/test-results/` in all four part artifacts.

## Job timings (baseline and two pushes)

### `api` (baseline `b41b77d8` run `52660577143`: `1852s`)

| Job | Push `5e432a76` (run `52665309867`) | Push `c7fc9fc7` (run `52667516219`) |
|---|---:|---:|
| `core` | 309s | 298s |
| `browser-dev-mobile` | 405s | 414s |
| `browser-dev-desktop` | 490s | 357s |
| `browser-prod-mobile` | 362s | 411s |
| `browser-prod-desktop` | 346s | 376s |
| `browser-ordered` | 378s | 332s |
| **Workflow wall-clock** | **882s (14m42s)** | **756s (12m36s)** |

Cache hits on both `5e432a76` and `c7fc9fc7`: **22/22** (4/4 in each of the 5 browser jobs: Maven, Go, npm, `playwright-Linux-1.64.1`; 2/2 in `core`: Maven, Go).

### `crawler` (baseline `b41b77d8` run `52660577087`: `store` 264s, longest job 264s)

| Job | Push `24826cb8` (`52663252203`, 42/75) | Push `5e432a76` (`52665309856`, 1/116 list) | Push `b30a6a34` (`52669858835`, `-run`/`-skip`) |
|---|---:|---:|---:|
| `lint` | 131s | 130s | 90s |
| `store-1` | 273s (`196.918s` test) | 168s (`103.005s` test) | 217s (`143.276s` test) |
| `store-2` | 153s (`89.611s` test) | 196s (`133.499s` test) | 176s (`134.651s` test) |
| `crawl` | 186s | 184s | 196s |
| `other` | 124s | 137s | 130s |
| `samples` | 117s | 129s | 122s |
| `build` | 32s | 36s | 39s |
| **Workflow wall-clock** | **272s (4m32s)** | **208s (3m28s)** | **226s (3m46s)** |

### `web` (baseline `b41b77d8` run `52660577155`: `preview` 177s, `release-gate-probe` 5s)

| Job | Push `24826cb8` (run `52663252232`, cold PW cache) | Second push |
|---|---:|---|
| `preview` | 163s (`browser checks and screenshots` `80.0s`) | Not triggered (`paths:` did not match) |
| `release-gate-probe` | 5s | Not triggered |

## Parity proof (before `b41b77d8` vs after `c7fc9fc7` / `5e432a76` / `24826cb8`)

### Maven tests per class (`38` classes, `364` tests: `362` Surefire + `2` Failsafe)

| Class | Before (`52660577143`) | After (`52667516219`) |
|---|---:|---:|
| `tech.naukri247.accounts.AccountIntegrationTest` | 69 | 69 |
| `tech.naukri247.accounts.AdminOnlyOwnerIntegrationTest` | 4 | 4 |
| `tech.naukri247.accounts.AdminOverviewIntegrationTest` | 5 | 5 |
| `tech.naukri247.accounts.AdminSuiteIntegrationTest` | 14 | 14 |
| `tech.naukri247.accounts.AlertLinkIntegrationTest` | 4 | 4 |
| `tech.naukri247.accounts.AlertLinksTest` | 3 | 3 |
| `tech.naukri247.accounts.AlertPublisherIntegrationTest` | 24 | 24 |
| `tech.naukri247.accounts.BlindPoolTest` | 3 | 3 |
| `tech.naukri247.accounts.BoundedCatalogTest` | 1 | 1 |
| `tech.naukri247.accounts.BrandedMailsTest` | 16 | 16 |
| `tech.naukri247.accounts.DisplayNameTest` | 2 | 2 |
| `tech.naukri247.accounts.GatewaySecurityTest` | 5 | 5 |
| `tech.naukri247.accounts.JobVectorsTest` | 5 | 5 |
| `tech.naukri247.accounts.JobsIntegrationTest` | 28 | 28 |
| `tech.naukri247.accounts.JobsPreviewLimitTest` | 2 | 2 |
| `tech.naukri247.accounts.JudgeFactsTest` | 4 | 4 |
| `tech.naukri247.accounts.MailRequestsIntegrationTest` | 2 | 2 |
| `tech.naukri247.accounts.MatchingJobsIntegrationTest` | 51 | 51 |
| `tech.naukri247.accounts.MatchingRankingTest` | 2 | 2 |
| `tech.naukri247.accounts.MatchingSnapshotsTest` | 2 | 2 |
| `tech.naukri247.accounts.MatchingTest` | 28 | 28 |
| `tech.naukri247.accounts.MeaningTest` | 9 | 9 |
| `tech.naukri247.accounts.ProfileCatalogTest` | 5 | 5 |
| `tech.naukri247.accounts.ReadyAccessTest` | 1 | 1 |
| `tech.naukri247.accounts.ReadyLimitsTest` | 2 | 2 |
| `tech.naukri247.accounts.ResumeAccuracyTest` | 2 | 2 |
| `tech.naukri247.accounts.ResumeBoundaryTest` | 7 | 7 |
| `tech.naukri247.accounts.ResumeExtractionTest` | 7 | 7 |
| `tech.naukri247.accounts.ResumePackagedIT` | 2 | 2 |
| `tech.naukri247.accounts.ResumeParserTest` | 4 | 4 |
| `tech.naukri247.accounts.ResumeRulesTest` | 3 | 3 |
| `tech.naukri247.accounts.ResumeStorageTest` | 3 | 3 |
| `tech.naukri247.accounts.RoleLabelsTest` | 2 | 2 |
| `tech.naukri247.accounts.ScoringComparisonTest` | 12 | 12 |
| `tech.naukri247.accounts.ScoringFTest` | 5 | 5 |
| `tech.naukri247.accounts.SkillMarksTest` | 2 | 2 |
| `tech.naukri247.accounts.StructuredScoringTest` | 9 | 9 |
| `tech.naukri247.accounts.UsageActivityIntegrationTest` | 15 | 15 |
| **Total** | **364** | **364** |

### Playwright tests per Worker, file, and screen size (`158` tuples, `630` tests)

Summary of pass/skip counts (all `0` failed): `dev-connected` `278` passed / `56` skipped (`135/32` mobile + `143/24` desktop); `prod-connected` `232` passed / `12` skipped (`114/8` mobile + `118/4` desktop); `prod-cold-home` `1`; `prod-tracker` `14`; `prod-admin-gallery` `1`; `dev-jobs-down` `10/2`; `prod-jobs-down` `10/2`; `dev-outage-setup` `1`; `prod-outage-setup` `1`; `dev-outage` `4`; `prod-outage` `6`. Exact match with `b41b77d8`.

| Suite (Worker) | File | `mobile-360` before | `mobile-360` after | `desktop-1280` before | `desktop-1280` after |
|---|---|---:|---:|---:|---:|
| `dev-connected` | `browser/account-unavailable.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-connected` | `browser/accounts.spec.ts` | 8 | 8 | 8 | 8 |
| `dev-connected` | `browser/admin-dashboard.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/admin-gallery.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/alerts-off.spec.ts` | 4 | 4 | 4 | 4 |
| `dev-connected` | `browser/branded-emails.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/card-information.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-connected` | `browser/coverage.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/crawl-history-panel.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/for-you.spec.ts` | 12 | 12 | 12 | 12 |
| `dev-connected` | `browser/fresher-filter.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/job-facts.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/jobs-fallback.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/landing-performance.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/landing-v2-gallery.spec.ts` | 7 | 7 | 7 | 7 |
| `dev-connected` | `browser/landing-walkthrough.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/landing.spec.ts` | 12 | 12 | 12 | 12 |
| `dev-connected` | `browser/last-checked.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-connected` | `browser/legal.spec.ts` | 5 | 5 | 5 | 5 |
| `dev-connected` | `browser/live-jobs.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/origin-alias.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/outage-session.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/owner-admin-only.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-connected` | `browser/owner-walkthrough.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/panel-interaction.spec.ts` | 8 | 8 | 8 | 8 |
| `dev-connected` | `browser/polish.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-connected` | `browser/preview.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/privacy.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-connected` | `browser/private-jobs.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/profile-view.spec.ts` | 5 | 5 | 5 | 5 |
| `dev-connected` | `browser/profile.spec.ts` | 7 | 7 | 7 | 7 |
| `dev-connected` | `browser/resume.spec.ts` | 7 | 7 | 7 | 7 |
| `dev-connected` | `browser/shared-preview.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/stats-home.spec.ts` | 7 | 7 | 7 | 7 |
| `dev-connected` | `browser/terms-invite.spec.ts` | 8 | 8 | 8 | 8 |
| `dev-connected` | `browser/theme-palette.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-connected` | `browser/tracker.spec.ts` | 7 | 7 | 7 | 7 |
| `dev-connected` | `browser/usage-intake.spec.ts` | 1 | 1 | 1 | 1 |
| `dev-connected` | `browser/username-feedback.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-connected` | `browser/waiting.spec.ts` | 5 | 5 | 5 | 5 |
| `dev-connected` | `browser/workspace.spec.ts` | 12 | 12 | 12 | 12 |
| `dev-jobs-down` | `browser/jobs-fallback.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-jobs-down` | `browser/theme-palette.spec.ts` | 3 | 3 | 3 | 3 |
| `dev-outage` | `browser/account-unavailable.spec.ts` | 2 | 2 | 2 | 2 |
| `dev-outage-setup` | `browser/outage-session.spec.ts` | 0 | 0 | 1 | 1 |
| `prod-admin-gallery` | `browser/admin-gallery.spec.ts` | 0 | 0 | 1 | 1 |
| `prod-cold-home` | `browser/stats-home.spec.ts` | 0 | 0 | 1 | 1 |
| `prod-connected` | `browser/accounts.spec.ts` | 8 | 8 | 8 | 8 |
| `prod-connected` | `browser/admin-dashboard.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-connected` | `browser/alerts-off.spec.ts` | 4 | 4 | 4 | 4 |
| `prod-connected` | `browser/branded-emails.spec.ts` | 1 | 1 | 1 | 1 |
| `prod-connected` | `browser/coverage.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-connected` | `browser/for-you.spec.ts` | 12 | 12 | 12 | 12 |
| `prod-connected` | `browser/fresher-filter.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-connected` | `browser/job-facts.spec.ts` | 1 | 1 | 1 | 1 |
| `prod-connected` | `browser/landing.spec.ts` | 12 | 12 | 12 | 12 |
| `prod-connected` | `browser/last-checked.spec.ts` | 2 | 2 | 2 | 2 |
| `prod-connected` | `browser/live-jobs.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-connected` | `browser/origin-alias.spec.ts` | 1 | 1 | 1 | 1 |
| `prod-connected` | `browser/owner-admin-only.spec.ts` | 2 | 2 | 2 | 2 |
| `prod-connected` | `browser/owner-walkthrough.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-connected` | `browser/panel-interaction.spec.ts` | 8 | 8 | 8 | 8 |
| `prod-connected` | `browser/polish.spec.ts` | 2 | 2 | 2 | 2 |
| `prod-connected` | `browser/preview.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-connected` | `browser/privacy.spec.ts` | 2 | 2 | 2 | 2 |
| `prod-connected` | `browser/private-jobs.spec.ts` | 1 | 1 | 1 | 1 |
| `prod-connected` | `browser/profile-view.spec.ts` | 5 | 5 | 5 | 5 |
| `prod-connected` | `browser/profile.spec.ts` | 7 | 7 | 7 | 7 |
| `prod-connected` | `browser/resume.spec.ts` | 7 | 7 | 7 | 7 |
| `prod-connected` | `browser/shared-preview.spec.ts` | 1 | 1 | 1 | 1 |
| `prod-connected` | `browser/stats-home.spec.ts` | 7 | 7 | 7 | 7 |
| `prod-connected` | `browser/theme-palette.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-connected` | `browser/usage-intake.spec.ts` | 1 | 1 | 1 | 1 |
| `prod-connected` | `browser/waiting.spec.ts` | 5 | 5 | 5 | 5 |
| `prod-connected` | `browser/workspace.spec.ts` | 12 | 12 | 12 | 12 |
| `prod-jobs-down` | `browser/jobs-fallback.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-jobs-down` | `browser/theme-palette.spec.ts` | 3 | 3 | 3 | 3 |
| `prod-outage` | `browser/account-unavailable.spec.ts` | 2 | 2 | 2 | 2 |
| `prod-outage` | `browser/privacy.spec.ts` | 1 | 1 | 1 | 1 |
| `prod-outage-setup` | `browser/outage-session.spec.ts` | 0 | 0 | 1 | 1 |
| `prod-tracker` | `browser/tracker.spec.ts` | 7 | 7 | 7 | 7 |

### Go `internal/store` top-level tests (`117` tests)

| Run | `store-1` | `store-2` | Total (unique) | `go test -list` | Match vs `b41b77d8` |
|---|---:|---:|---:|---:|---|
| Before (`52660577087`) | — | — | 117 | — | baseline |
| After (`52665309856`, `5e432a76`) | 1 (`TestCompanyLadderCost`) | 116 | 117 (117) | — | YES (`0` missing, `0` duplicates) |
| After (`52669858835`, `b30a6a34`, `-run`/`-skip`) | 1 (`TestCompanyLadderCost`) | 116 | 117 (117) | 117 | YES (`0` missing, `0` overlap) |

### Artifacts and file counts

| Workflow | Artifact (suffix `-<sha>`) | Before (`b41b77d8`) | After |
|---|---|---:|---:|
| `api` | `naukri247-account-settings` | 18 | 18 |
| `api` | `naukri247-accounts-browser` | 4,114 | 4,115 (see note) |
| `api` | `naukri247-admin-dashboard` | 8 | 8 |
| `api` | `naukri247-admin-gallery` | 345 | 345 |
| `api` | `naukri247-api` | 89 | 89 |
| `api` | `naukri247-api-release` | 3 | 3 |
| `api` | `naukri247-branded-emails` | 82 | 82 |
| `api` | `naukri247-coverage` | 4 | 4 |
| `api` | `naukri247-for-you` | 128 | 128 |
| `api` | `naukri247-formatted-source` | 135 | 135 |
| `api` | `naukri247-fresher-filter` | 40 | 40 |
| `api` | `naukri247-job-facts` | 44 | 44 |
| `api` | `naukri247-landing` | 8 | 8 |
| `api` | `naukri247-last-checked` | 12 | 12 |
| `api` | `naukri247-owner-walkthrough` | 30 | 30 |
| `api` | `naukri247-polish` | 27 | 27 |
| `api` | `naukri247-profile-catalog` | 1 | 1 |
| `api` | `naukri247-release-review` | 329 | 329 |
| `api` | `naukri247-search-preferences` | 40 | 40 |
| `api` | `naukri247-tracker` | 32 | 32 |
| `web` | `naukri247-landing-performance` | 2 | 2 |
| `web` | `naukri247-preview-browser` | 161 | 161 |
| `web` | `naukri247-worker-release` | 7 | 7 |

Note on `naukri247-accounts-browser` (`4,114` vs `4,115`, verified via ZIP central-directory range reads):
- `test-results/`: **2,969 vs 2,969** — exact path-set equality (including all 44 `naukri247-legal-pages-gallery-<sha>` PNGs).
- `playwright-report/`: splitting into two invocations per Worker produces separate `connected-{mobile-360,desktop-1280}` and `production-connected-{mobile-360,desktop-1280}` HTML reports (`+2` `index.html` files so neither overwrites the other; `data/` has `539` vs `541` connected and `518` vs `517` production-connected content-addressed attachment files).
- Temporary 1-day part artifacts uploaded during `api` run `52667516219`: `part-accounts-browser-dev-mobile` (`793`), `part-accounts-browser-dev-desktop` (`1,030`), `part-accounts-browser-prod-mobile` (`759`), `part-accounts-browser-prod-desktop` (`951`).

## Open items

- `web.yml` has only one green push on `task/ci-parallel` (`24826cb8`, run `52663252232`, cold Playwright cache save). Because `web-task.yml` filters on `paths:`, later workflow commits did not re-run it; a warm-cache `web / preview` timing will be recorded on the next ordinary push touching `web/` or `web.yml`. (All five `api` browser jobs already hit the shared `playwright-Linux-1.64.1` cache.)
- `browser/branded-emails.spec.ts` currently relies on `api/target/mails/` generated by `BrandedMailsTest`, so each parallel `api` browser job runs `-Dtest=BrandedMailsTest test` (~0.4s, no DB).
- Existing GitHub Actions deprecation annotations (`Node.js 20` actions and `actions/setup-java@v4`) were left untouched to preserve versions and keep changes minimal.
