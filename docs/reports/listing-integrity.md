# Listing integrity

## Progress

### Career forms round 2

The owner reported that round 1 recovered 11 of 16 missing sites but lost five other sites in a saved 776-site comparison. The owner’s trial on `d70b4aa4` disabled the listing UI cleanup and retained the older optional detail handling. The saved pages are outside this worktree. This branch uses synthetic regressions and the existing Actions suites. The saved-site comparison remains with the owner.

- Tests first in `b4d4ff14`, reader changes in `1257bdf7`. The earlier form classifier, nested-form rewriting and field removal from `c9003a44` are gone. Against `d70b4aa4`, `visible` and `sections` walk forms, `ignored` uses its older exclusions, and the parser calls only the existing story pass. Removing the call to the trial’s no-op `stripUI` accounts for the one-line difference in `stories.go`. The trial’s always-false `isUIChrome` and the unused helpers and patterns are gone.
- `optional.go` is identical to `d70b4aa4`. **Optional details inside a page form are not read**, as before this branch. The older `removeForms(root)` runs before fingerprinting and proof. The inline job keeps its ID, place and shared page address when the detail cannot be proved. Required links can still prove a detail inside a page form.
- Form prompts, widget text and controls can appear in descriptions. Visitor questions still go through `dutyText` and `StripQuestions` for duty decisions. Story logic, enterprise delivery rules, place and date handling, identity, decision signatures and RulesVersion 9 are unchanged. SPEC has no UI removal requirement.
- `TestFormJobLists` pins IDs from the `25c87cb8` title, place and experience digest for page, filter and scripted title forms. `TestListingsWithPageControls` checks two same-title jobs with distinct cities, duties and IDs inside search results, beside plain Cookie Policy text, with a footer, under an address and search header, and on their own.
- Local checks used `gofmt -w` on edited Go files and `git diff --check`. Push the task branch with crawler changes to run `crawler (task)`. The `other` job runs the reader regressions and saved layouts under the race detector. The `samples` job runs the classifier, extraction and calibration checks. Builds and tests run only in Actions.

#### Removed and changed cleanup tests

| Test | Change and reason |
|---|---|
| `TestCollectionForms` | Removed round-one application, choices, search, newsletter, login, chat and dialog cases. These required the retired classifier to hide prompts and isolate nested forms. |
| `TestFormEvidenceBoundaries` | Removed round-one application link and prompt exclusion and exact field-free description assertions. These depended on the retired form and dialog removal. The historical optional proof cases in `TestRejectNonDetails` and `apply_card_test.go` remain unchanged. |
| `TestFormJobLists` | Removed only the assertion that the filter labels, hints, options and buttons disappeared from visible text. Job count, IDs, titles, places, dates and script destination checks remain. |
| `TestFormDetails/page` | Changed only the optional path to require the historical inline fallback, including the original ID and place, shared address and no enriched duties. The links assertions remain unchanged. |
| `TestUIChromeExcludedFromDescriptions` | Renamed the retained checks to `TestApplicationRoutesAndVisitorQuestions`. Removed page, detail and links equality comparisons for each of the 17 cases below because widget text may remain. Removed text exclusion clauses for the application and file upload forms while preserving job and application checks. Removed the Apply search rejection because the trial reads buttons inside forms. The question-only detail checks and real assistant job classification remain. |
| `TestBrandAssistantPanel` | Removed page, detail and links equality comparisons for each of the five panels below because there is no structural assistant panel deletion. Preserved the application, duty accordion and clean job controls. |

The 17 UI cases were `chat widget class`, `chatbot id`, `assistant aria-label`, `assistant labelledby`, `unmarked assistant`, `suggested class`, `unmarked suggested list`, `inline suggested line`, `search element`, `search role`, `search box class`, `unmarked search box`, `non-apply form`, `cookies class`, `cookie camel id`, `cookie aria-label` and `unmarked cookie notice`.

The five brand panel cases were `textarea and hidden verify`, `input and aria-hidden`, `form input and displaynone`, `without verify block` and `three role buttons`.

The earlier reports below describe historical revisions. Round 2 supersedes their UI removal claims and limitations.

### Follow-up from 6843c726

- Pushed failing synthetic tests first in `a54dccd32fc9ac97fb3c408b25425b03525e95ac`. [Run 52639943034](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52639943034), [job 162898963616](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52639943034/job/162898963616) (`crawler / other`) failed in `TestStripQuestionsPreservesUnpunctuatedText` (including all three ambiguous-title real roles turning unsure) and all 15 `TestBrandAssistantPanel` subtests. Per D-266, cancelled the watch after capturing the `other` failure and `samples` baseline (`162898963357`).
- Pushed `ae6c92f343576b48a2dbbe9c5ba057af2e388f33` (`filter/questions.go`: isolate only clearly bounded questions via inline delimiters, short FAQ endings, or right-to-left capitalized starters, keeping unpunctuated text when start is unclear; `RulesVersion` unchanged at `"7"`) and `bfcc941767a0dcf8ba99c876d29c1f44ca2aa2aa` (`careerpage/ui_chrome.go`: `stripBrandAssistantPanels` removes panels outside any application form that contain a text box, a short question heading, and two or more non-accordion question buttons while keeping real application forms and duty accordions intact).
- [Run 52640985126](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640985126) **passed all six jobs** on final code SHA `bfcc941767a0dcf8ba99c876d29c1f44ca2aa2aa`:
  - `crawler / lint` (`162902575267`) — 2m11s (`vet`, `staticcheck`, `gosec`, `govulncheck`)
  - `crawler / build` (`162902575718`) — 34s (`linux/amd64`, `linux/arm64`)
  - `crawler / samples` (`162902575762`) — 1m58s
  - `crawler / crawl` (`162902575808`) — 4m8s
  - `crawler / other` (`162902575648`) — 4m15s (`-race`, including `filter` and `careerpage`)
  - `crawler / store` (`162902575672`) — 8m53s (`-race`, full `store` suite)
- Exact `samples` metrics in `162902575762` match `162898963357` and `162890348049` unchanged:
  - `benchmark precision=0.960 recall=0.988 domain=0.988 subdomain_f1=0.954 keep_tp=168 keep_fp=7 keep_fn=2 sub_tp=199 sub_fp=5 sub_fn=14`
  - `holdout provenance=synthetic-author-split precision=1.000 recall=1.000 domain=1.000 subdomain_f1=1.000 keep_tp=9 keep_fp=0 keep_fn=0`
  - `audit_regressions round=round1 cases=39 gold_keep=27 gold_drop=12 before_correct_keep=0 before_correct_drop=0 after_correct_keep=27 after_correct_drop=12 after_unsure_keep=4`
  - `audit_regressions round=round2 cases=28 gold_keep=23 gold_drop=5 before_correct_keep=0 before_correct_drop=0 after_correct_keep=23 after_correct_drop=5 after_unsure_keep=1`
  - `incidents provenance=production-shaped-synthetic rows=13 baseline_published=13`
  - `experience-context2 already right, keep 42/42`; `TestPublicSample` passed (0.04s); `TestCompanyLadderCost` passed (55.47s without `-race`).
- Local checks used only `git diff --check`. All builds, lint and tests ran in GitHub Actions and were watched by numeric run ID (`gh run watch 52639943034`, `52640985126`). Final report/traceability commit is documentation only.

#### Open items

- Changes are prospective only; stored rows and previously saved descriptions refresh on future crawls (`RulesVersion` remains `"7"`).
- Brand-named assistant panels that differ from the text-box + short question heading + two-or-more question-buttons shape (for example, zero or one preset question button) or unmarked non-question visitor prompts remain outside these rules.
- Unpunctuated text ending in `?` whose start cannot be identified is intentionally preserved to avoid deleting duties or skills; a lone bare-verb visitor question with no question starter word and no widget wrapper would also be kept.
- Other platform readers outside `careerpage` and `filter` keep independent HTML/cache handling.
- No live career pages, database or server were accessed in this task.

### Follow-up from 0fb91a93

- Pushed failing synthetic tests first in `67f0aaf995aa21daaea8125f29f164c3e9216762`. [Run 52634638982](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52634638982), [job 162881260322](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52634638982/job/162881260322) (`crawler / other`) failed in `TestEnterpriseSystemsCombinationDuties`, `TestQuestionsNeverCountAsDuties`, `TestUIChromeExcludedFromDescriptions` and `TestQuoteFirstAndGroupedStories`. Per D-266, stopped watching after capturing the `other` failure and baseline `samples` metrics (`162881260335`).
- Pushed `2b2767d5f128ad99ad8dc5877d62290a76475caa` (`filter/`: `StripQuestions`, orthogonal enterprise delivery combination scoring, `RulesVersion = "7"`) and `e4136fb81bae06b113d21bd8c79c1ba202600ba5` (`careerpage/`: `ui_chrome.go` widget/search/cookie/form stripping, question-free duty checks, expanded first-person openings and quote-first/grouped story removal). [Run 52636083961](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52636083961) passed `lint`, `build`, `crawl`, `samples` and `store`, failing only in [job 162886063536](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52636083961/job/162886063536) (`crawler / other`) because `Ask our assistant` matched `role` (`assistant`) in `stripUnmarkedUI` and the sole-link question test expected an empty slice instead of `platform.ErrInvalidPortal`.
- Pushed `6c5de5bb89481341066ea016602122187c5f99c8` to keep assistant/search headings from setting `hasRole` and assert both sole-link `ErrInvalidPortal` and mixed-list `Truncated`. [Run 52637369884](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52637369884) **passed all six jobs** on the final code SHA:
  - `crawler / lint` (`162890348146`) — 2m8s (`vet`, `staticcheck`, `gosec`, `govulncheck`)
  - `crawler / build` (`162890348083`) — 34s (`linux/amd64`, `linux/arm64`)
  - `crawler / samples` (`162890348049`) — 2m6s
  - `crawler / crawl` (`162890348161`) — 3m49s
  - `crawler / other` (`162890348110`) — 4m30s (`-race`, including `filter` and `careerpage`)
  - `crawler / store` (`162890347789`) — 9m25s (`-race`, full `store` suite)
- Exact `samples` metrics in `162890348049` match `162881260335` (`67f0aaf9`) unchanged:
  - `benchmark precision=0.960 recall=0.988 domain=0.988 subdomain_f1=0.954 keep_tp=168 keep_fp=7 keep_fn=2 sub_tp=199 sub_fp=5 sub_fn=14`
  - `holdout provenance=synthetic-author-split precision=1.000 recall=1.000 domain=1.000 subdomain_f1=1.000 keep_tp=9 keep_fp=0 keep_fn=0`
  - `audit_regressions round=round1 cases=39 gold_keep=27 gold_drop=12 before_correct_keep=0 before_correct_drop=0 after_correct_keep=27 after_correct_drop=12 after_unsure_keep=4`
  - `audit_regressions round=round2 cases=28 gold_keep=23 gold_drop=5 before_correct_keep=0 before_correct_drop=0 after_correct_keep=23 after_correct_drop=5 after_unsure_keep=1`
  - `incidents provenance=production-shaped-synthetic rows=13 baseline_published=13`
  - `experience-context2 already right, keep 42/42`; `TestPublicSample` passed (0.04s); `TestCompanyLadderCost` passed (67.25s without `-race`).
- Local checks used only `git diff --check`. All builds, lint and tests ran in GitHub Actions and were watched by numeric run ID (`gh run watch 52634638982`, `52636083961`, `52637369884`). Final report/traceability commit is documentation only and does not trigger `crawler-task.yml`.

#### Open items

- Changes are prospective only: stored descriptions, exclusions and old dates refresh on future crawls once `RulesVersion = "7"` invalidates v6 conditional boards and HTML careerpage decision signatures.
- Unmarked site-assistant prompts or visitor questions that lack recognizable widget markup/headings and do not end in `?` remain outside these rules.
- Other platform readers outside `careerpage` and `filter` keep independent HTML/cache handling.
- The prior `TestCompanyLadderCost` race timeout in `52625273213` did not recur in `52636083961` or `52637369884`, though its earlier cause was not separately investigated.
- No live career pages, database or server were accessed in this task.

### Follow-up from cbe65c7d

- Pushed tests first in `69ab3f91ca9034419d7a74a3da18830f50ae6883`. [Run 52623425901](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623425901), [job 162843454863](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623425901/job/162843454863) failed in both packages. The two-opening fixture produced three or four rows and one extra detail request on adjacent linked cards. All five old cache cases made zero requests. Implementation duties were rejected, while ERP report filters were promoted.
- The new synthetic fixtures pair a purchasing and inventory configuration duty with ledger integration or interface repair. They also cover the same business vocabulary in routine operations, preferred or qualification sections, and repeated prose.
- The reader tests compare real openings with and without adjacent personal accounts and exercise prior successful summaries, exclusions and inline fallbacks across two reads.
- Per D-266, pushed the ready changes through `9b8d2e02650586df78039f4a3057c23715ce65c1` after capturing the failing job. Run 52623425901 ended cancelled. [Run 52623920525](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623920525) passed both packages under the race detector, lint, builds, samples and crawl. Store was cancelled by the next test push.
- Added a separate check in `92f9801bf16c109cd3b811fe0cc4844253b418f3` for real cards that have independent detail links and share a container with story navigation. [Run 52624645003](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52624645003), [job 162847701696](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52624645003/job/162847701696) failed with zero rows and an invalid portal in all six cases. A linked card that passes its own checks now protects the parent from a neighboring story label.
- Pushed `af76a90e1d71988c649709cf8725fe6dc1035b7e` immediately after capturing that failure. Run 52624645003 was cancelled. [Final code run 52625273213](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625273213) **failed overall**. Five jobs passed including crawl, lint, both builds, samples and [remaining race tests](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625273213/job/162849823618) with filter and careerpage. The final report update changes only this document.

#### Follow-up verification

[Store job 162849823470](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625273213/job/162849823470) hit the 25-minute race-suite timeout. `TestCompanyLadderCost` had run for 24m57s. The stack shows `ReextractWithVectors` seeding its synthetic board in `vectorBoard` at `job_vectors_test.go:42`, through `ApplyBoard` to `insertSource` at `apply.go:653`. The same test passed in 44.78 seconds without the race detector in [samples job 162849823888](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625273213/job/162849823888). The cause is unconfirmed and the store suite remains unverified. No rerun or store or workflow changes.

Compared the printed precision and holdout lines in samples jobs 162843455054 and 162849823888. They match, including labeled precision 0.960, recall 0.988, domain accuracy 0.988, micro-F1 0.954, holdout 1.000 throughout and the extraction scores below. Local checks used `gofmt -w` and `git diff --check`. Only Actions ran tests and builds. Watched each push using the numeric run ID.

```sh
gh run watch 52623425901 --exit-status --interval 15
gh run watch 52623920525 --exit-status --interval 15
gh run watch 52624645003 --exit-status --interval 15
gh run watch 52625273213 --exit-status --interval 15
```

### Initial changes through cbe65c7d

2026-12-30. Started on `task/listing-integrity` at `d9387efb4d6285f01716f9c38035ca650cadc770`.
Offline synthetic tests were pushed before the implementation. No live data was accessed.

- `9a30f57670a8e31779a99b3c314944ee01f8d954` — [52610428842](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52610428842) failed in `other`. The story consumed a detail request, masked a missing opening and supplied a false date. The functional consultant lost to `contrary_duties`. The filter also promoted report configuration in an existing ERP.
- `c37452283c89c76ffec4b6a566ffe658421057f9` — [52612114043](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612114043) was cancelled during the store job. The completed `other` job had already reproduced additional failures. Added tests for a mixed story section, personal quotes, required links, the list gate, module delivery, qualification-only evidence and repeated employer prose before changing the reader or filter.
- `142edb93` implemented local story filtering for both HTML list modes and their details. Added a control for a vacancy containing a quote and a final-slot check with a remembered ID and a second read.
- `0c83c18fe8b828a359836f17d4821b30b918c5c4` added the duty changes. [52615918236](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615918236) tested both commits together. All six jobs passed, including the two changed packages under the race detector, crawl, store, samples, lint and both Linux builds (amd64 and arm64). The final evidence update is documentation only.

## Career pages

The reader removes marked employee and career story blocks before card discovery, panel joining, grouping and publication extraction. A role with a personal career account or story caption can also identify an editorial card. A local job description or hiring heading protects genuine openings. Generic Read more links, a developer title and a city are valid on either kind of card.

The mixed list is compared with the clean list, including source IDs, signatures, dates, links and full description text. A story cannot take the last available detail request. A failed optional proof keeps the original list card. A failed required proof leaves the list incomplete. The existing total check still detects a missing vacancy. No changes to request policy, grouping keys, URL handling or publication rules.

## Classification

- Added duty rules in `filter/implementation.go`. Direct setup of enterprise software or ERP modules establishes `software_it / it_systems`. When the product family is unclear, require paired implementation and configuration or module setup alongside active integration work. Both paths use the existing duties split and boilerplate removal.
- The same ambiguous title can describe ordinary accounting. Invoice processing, ledger maintenance and policy or report setup can trigger broad technology patterns when a platform is mentioned nearby. Keep the checks for separate engineering work and technical roles. Tool use, familiarity and a preferred implementation skill alone cannot establish the new delivery evidence.
- No company, exact title, source ID or product-specific exception was added. The taxonomy, frozen dictionaries, benchmarks and thresholds are unchanged.

## Stored rows at cbe65c7d (superseded below)

The changes affect newly read HTML and duties that reach classification. The board rules version and signature format are unchanged. No stored data was reclassified or cleaned up. `crawl/run.go` loads list exclusions independently of the board validator. Its `ownPage` callback can reuse a detail or exclusion on an unchanged signature. A previously excluded consultant may remain excluded, and an old story detail on a real card can remain cached. A 304 on a conditional source also supplies no fresh duties. A board rules version bump alone would not clear those exclusions.

When a story is absent from a newly parsed list, normal CR-9 expiry needs two eligible complete misses. An unreadable or partial list cannot establish absence. A story-only page without explicit empty evidence remains invalid. No live prevalence or repair was verified. Unmarked content indistinguishable from a genuine job card or duties with no implementation evidence remain ambiguous.

## Verification

Push the task branch with crawler changes to run the existing crawler task workflow. The synthetic inputs use the offline loader with no network fallback. Only Actions ran builds, lint and tests. The `other` job ran `go test -timeout=25m -race` on the remaining packages including filter and careerpage. The dedicated crawl and store jobs run the same flags on their respective packages. The samples job includes the classifier, frozen catalog, extraction, publication preview and company calibration tests.

| Metric | Before, 52610428842 | After, 52615918236 |
|---|---|---|
| Labeled precision / recall | 0.960 / 0.988 | 0.960 / 0.988 |
| Domain accuracy / subdomain micro-F1 | 0.988 / 0.954 | 0.988 / 0.954 |
| Keeps TP / FP / FN | 168 / 7 / 2 | 168 / 7 / 2 |
| Subdomain TP / FP / FN | 199 / 5 / 14 | 199 / 5 / 14 |
| Catalog holdout, all four metrics | 1.000 | 1.000 |
| Public extraction sample | 42/42 correct | 42/42 correct |

Local checks used `gofmt -w` on edited Go files and `git diff --check`. Actions checks used `gh run watch 52610428842 --exit-status --interval 15`, `gh run watch 52612114043 --exit-status --interval 15` and `gh run watch 52615918236 --exit-status --interval 15`. Verified commit IDs and job conclusions with `gh run view` and inspected the relevant Actions job logs with `gh api`. No reruns or workflow changes.

## Follow-up behavior and remaining cache limits

The filter requires independent duties. It accepts configuration of purchasing or inventory with integration, ledger flow design or testing, or interface troubleshooting. Designing or testing integrated ledger flows together with interface repair also qualifies. Report filters, routine purchasing, reconciliation, logging a failure and sending it to support do not establish this work.

The HTML reader checks individual stories in shared containers and recognizes personal career accounts in summary headings and quotations. An opening can contain a quotation. The controlled fixtures compare the entire postings, including the original order, dates, links, ID and description.

Rules version 6 prevents conditional board reuse under version 5 until a complete list commits. Both HTML modes include the rules version in the decision signature. This invalidates old successful and excluded signatures together, including derived fallback signatures. It leaves job IDs, URL normalization and publication evidence unchanged. A current hit still reuses its detail. Reproof uses the existing shared 40-request cap and ordinary failure and deferral rules. Under load, reproof may require several crawls. A required detail that cannot be proved leaves the list incomplete.

This is prospective code only. It does not directly change existing stored jobs or undo old dates. A previously proved detail can still survive a transient failure. Unchanged current signatures can still hide detail-only changes. Other readers have independent caches outside this task. Only eligible complete absences count for CR-9 expiry. No live data or private records were used.
