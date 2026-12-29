# Listing integrity

## Progress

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

## Stored rows and limits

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
