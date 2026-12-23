# New-board admission quality · D-188

## Progress

- Follow-up from `4df5e33` · Reproduced seven false admissions through both CLI consumers on [fixture-only CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51252647098). Fixed both admission checks and separated unresolved geography from confirmed foreign jobs. See [evidence](#greenhouse-detail-follow-up).

- 2026-12-23 · Started on `task/board-admission-quality` from `0d78c99`. Traced verification, checkpoint replay, candidate exports, discovery proposals and the seed-driven database upsert.
- Added full-count evidence, hold reasons, duplicate checks, eligibility and budget fixtures, and updated CR-11 and CR-12. The branch contains no roster, workflow, classifier, schedule or publication edits.
- [Initial verifier CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51248979606) passed at `5ba47a1`, including race tests and both builds. [Integration CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51249961079) exposed a fixture named `limited` that correctly hit the existing employer-name exclusion before the retry check. Added a separate `ratelimit` case and retained `limited` as an exclusion fixture. The handoff records the exact-tip rerun.

## What qualifies

Automatic proposals need at least five distinct India-eligible postings and more confident technical postings than all other eligible postings combined. Counts apply to one board and one complete verification. No observations from separate passes are pooled.

| Distinct eligible | Confident technical | Unsure | Other eligible | Quality decision |
| ---: | ---: | ---: | ---: | --- |
| 4 | 4 | 0 | 0 | Review, too few eligible |
| 5 | 3 | 1 | 1 | Pass to identity and budget checks |
| 6 | 3 | 3 | 0 | Review, tie |
| 5 | 2 | 3 | 0 | Review, minority |
| 6 | 4 | 2 | 0 | Pass to identity and budget checks |

The sample must be untruncated, successful, complete and current. D-188 does not specify a clock window. This implementation uses **24 hours inclusive** from verification start, at Unix-second resolution, plus the current receipt and filter rules versions. Future and absent timestamps fail. The operator's date labels provenance only. Replaying an old directory with an earlier date cannot restore eligibility.

## Evidence and decisions

1. `crawler/internal/crawl/run.go` keeps the default `Verify` witness path bounded. A positive `Status` and one witness only establish presence. Only `CountTech` starts a versioned `Sample`. The existing request counter and elapsed timer cover the same fetch and required details. `OnVerify` receives the finalized receipt, as does the JSON report.
2. `admission.go` counts each source ID once within the board. Identical repeats are harmless. Conflicting IDs, missing IDs, shared requisitions or normalized apply URLs across eligible IDs, and uncertain location fallbacks hold the sample. Readers that merge rows can flag conflicts during verification. Workable and Keka can combine city rows of the same job. A URL hash alone cannot establish JSON-LD identity. A declared total mismatch and incomplete required details also hold the board.
3. Use the existing location and listing decisions before requesting a detail. A clear title exclusion still contributes to the eligible denominator without a new detail request. Reapply geography after detail and exclude confirmed overseas work. Observe repeated employer prose in memory, then run the existing classifier. Require a resolved keep with strong or corroborated evidence and exclude internal-only jobs from the numerator. Supporting or unsure decisions stay in the denominator. No stored employer history, extra fetch, retry or classifier change is needed.
4. `Total` counts rows returned by the connector after any source-specific merging. On complete evidence, `Total = Distinct + Duplicates`, `Distinct = India + OutsideIndia` and `India = Tech + Unsure + Other`. Job-type counts sum to `Tech`. A failed detail can leave partial diagnostic counts. Missing full evidence, a retry marker, invalid cost or contradictory counts cannot authorize promotion.
5. `crawler/cmd/naukri247-discover/promote.go` reads report arrays and `progress.jsonl`. A repeated copy of the same decoded receipt is harmless. Differing receipts for one board always require review, regardless of file order. Use a separate directory per verification batch. Conflicting rows display the first observation for diagnosis only. Legacy and witness rows retain their original counts and leave new sample columns blank. Unreadable files or malformed JSON stop the command before proposal output.
6. Match the board, company, domain, location flag, case-sensitive identifiers and site. Only discovery provenance may differ. Duplicate candidate keys, inactive candidates, Workday and SmartRecruiters stay out. Existing identities, including inactive ones, and duplicate employers retain their exclusions. Keep the safe employer-name replacement. Reserve the larger of the supplied baseline and 13,824 Workday planning seconds. Add a cold request, respect the platform cadence and observed duration, and reserve 10% overhead. Reaching 17,100 seconds exactly is over budget. Only accepted rows spend budget.

## Greenhouse detail follow-up

[Fixture commit `a451dc1`](https://github.com/yashkumarvaibhav/naukri247/commit/a451dc1d30c18fa9b995e0e474ed986c29e96027) added tests and a progress note over `4df5e33`. Its [failed race tests](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51252647098/job/158315502047) reproduced both bugs. The same 14 fake boards exercise `TestGreenhouseCandidateExport` and `TestGreenhousePromotion`. The latter serializes each actual verification receipt, reads it through offline promotion and checks the proposed CSV and cost ledger. The handoff links the separate final Actions run.

| Fake Greenhouse observation | Before, both outputs | Required after fix | Wire requests per verification |
| --- | --- | --- | ---: |
| India replaced by TBD or unqualified Remote in detail | Passed as complete 3/5, one outside, 8 forecast seconds | Review, one unresolved, zero outside | 6 |
| Initial unqualified Remote | Passed as complete 3/5, 7 seconds | Review, one unresolved, zero outside | 5 |
| Initial TBD | Held but reported outside | Review, one unresolved, zero outside | 5 |
| London, United Kingdom in list or detail | Passed | Pass 3/5, one outside | 5 list or 6 detail |
| Bengaluru or worldwide remote detail | Held | Review, 3/6 tie with one unsure | 6 |
| Two IDs share a detail URL, tracking variant or list-to-detail destination | Passed, 7 seconds | Review, `ambiguous_identity` | 5 |
| List and detail disagree for one ID | Passed, 7 seconds | Review, `conflicting_detail` | 5 |
| Equivalent forms for one ID or distinct valid destinations | Passed | Pass 3/5 | 5 |

The six-job location fixtures use a non-India-based employer, three confident technical roles, two clear exclusions and one coordinator. The verifier checks the list and available detail independently. A drop that would become eligible solely through the India-employer fallback is unresolved. An unresolved row makes the entire sample incomplete, with `ambiguous_location` and a separate `unresolved_location` count. A partial 3/5 cannot qualify.

Only full verification reconciles Greenhouse `absolute_url` with the listed application using the existing CR-8 normalizer. An available detail-only destination participates in cross-ID checks. No application link is visited. The ordinary Greenhouse detail fixture asserts that its original list URL survives a differing detail URL. The evidence format moves to version 2 for all new-board samples. Version 1 remains readable but lacks proof of both checks and requires review. The classifier rules version is unchanged.

The fixtures count the robots request, list and existing technical or unclear detail requests at the fake server and in the receipt. Each review must leave the existing seed row intact, add no board, export no candidate and reserve zero cold requests and zero budget seconds. Verification requests already used remain visible. The checks cannot find a destination hidden on an unfetched detail, follow redirects or establish equivalence outside the existing normalizer. No extra requests or automatic refresh of older receipts were introduced.

## Operator paths and limitations

- `naukri247-discover inventory` writes leads. `links`, `harvest` and `career-leads` prepare discovery data. `crawler/tools/coverage-02b-verify.py` resumes the full verifier using saved board keys. It does not refresh an already checkpointed witness or stale observation. No automatic re-verification was added.
- `naukri247 seeds verify --count-tech --report FILE --checkpoint FILE` describes the evidence-producing mode. The optional `--keep` export requires full counts and screens repeated keys. It has no existing roster or schedule baseline and is a candidate file only. A diagnostic witness cannot produce a kept list.
- Offline usage is `naukri247-discover promote SEEDS CANDIDATES RECEIPT_DIR OUT_DIR YYYY-MM-DD BASELINE_SECONDS`. Use a separate output directory. Review `results.csv` for the outcome, reason, counts and cost. `seed_boards.csv` there is a proposal. Employer identity, permission to collect and approval to enroll still require operator review.
- A direct seed edit, external CSV assembly or copying an export over the roster bypasses discovery. An operator-selected seed file can reach `crawl.Run` and `store.EnsureBoard` directly. The parent workspace's `tools/onboarding-live.py` reports witnesses, and `naukri247-measure` reads attribution data. Neither enforces admission. Manual database writes and external batch tools are outside this code. Existing boards are never requalified.
- Counts depend on what the connector exposes and the current filters can establish. An undeclared upstream omission or unrelated IDs without a common canonical identifier may be undetectable. Receipts are trusted local files without signatures. No live board data or forecasts were measured.

## Verification

Local checks used `gofmt -w` on edited Go files and `git diff --check`. GitHub Actions runs `crawler-task.yml` with the existing reusable `crawler.yml` on crawler changes. Its steps include `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, targeted classifier, extraction and publication checks, and Linux amd64 and arm64 builds. See [traceability](../TRACEABILITY.md) for fixture names. No local build or test, live verification, SSH, database access, enrollment, release or deployment was performed.
