# Phenom display and file evidence

## Progress

Invitation replay follow-up. Synthetic display controls first. The supplied prior replay recognized 65 of 151 clear invitations with published cities unchanged. Repeat measurement pending with the replay team.

2027-01-01 audit follow-up. Added baseline title and labelled city regressions first. Private measurements pending.

2027-01-01. Base 19e716f4ca32930b8869d5cfa1056cc72befc8b3. Added synthetic canonical and JSONL regressions first. Confirmed red in Actions.

## Change and limits

- Kept JSONL adds SeedCompany, DisplayLocations, DisplayOrigin and LocationReview. The preview uses full Plain with line boundaries. No usable body means unavailable. It predicts a fresh insert, not a historical merge, reprocessing of stored descriptions or a backfill. The raw Locations array remains separate. Source disagreement, incomplete locality coverage and unclear evidence are review signals, not corrections.
- Insert and update use the existing board platform. Filling an empty description during attachment passes that platform too. Only Phenom checks the recruitment sentence, complete region and country against a limited city vocabulary. Generic benefits alone do not determine remote mode. Named places elsewhere may conservatively veto a candidate. The check cannot recognize every locality, area or prose conflict. Existing labelled fields still handle the Mumbai control independently.
- Phenom JSONL adds EmployerReview and, when available, HiringOrganization, CompanyName and DetailLocalities. Only a matching requisition supplies hiring evidence. Public open embedded data can corroborate independently. Missing or disagreeing names on matched nodes stay unresolved. Differences from the seed or between fields require a hold, including Niveus against NTT DATA. A match is a name comparison only. No company mapping or admission decision. E098 remains held.
- No eligibility, work mode, hash, source identity, date, deduplication, database schema or seed changes. No production measurements. Only synthetic fixtures. No external collector changes. Review and server run remain separate.

## Verification

Use the crawler task workflow on a branch push. Relevant tests are TestPhenomDisplay, TestFileDisplayParity, TestMatchedEmployer, TestPhenomFileEvidence and TestPhenomReviewOnly. Local operations were file inspection, editing, gofmt, Git and GitHub Actions inspection only. No local builds or test execution.

Tests-first a035c5aaff74b9a52675d99e16f75cc2de2de1cf, Actions 53125947103, crawler / crawl job 164511498165. TestPhenomFileEvidence failed at phenom_file_test.go:45. Synthetic J1/R1 kept its title and empty raw cities but lacked display cities, origin, seed, hiring name, corroboration and review flag. Retrieved via gh api actions/jobs/164511498165/logs while the workflow was active. Pushed fixes without waiting for remaining jobs. Watch command used for each run was `gh run watch <run-id> --interval 60 --exit-status`.

## Audit follow-up

- `crawler/internal/store/phenom_city_test.go` compares the generic baseline with canonical Phenom display and file preview. Unrecognized invitation prose must retain title and labelled cities. Agreement must retain title origin.
- `crawler/internal/filter/phenom_city.go` preserves the independent inference when invitation parsing fails. Without a baseline the same failures still return unclear. Recognized conflicting cities still veto inference. The invitation vocabulary and eligibility rules are unchanged.
- `crawler/internal/crawl/phenom_file_test.go` uses synthetic list and detail responses through the reader, Run and JSONL. Checks cover India and raw locations, mode and scope, publication instant and evidence, and fresh canonical display via the shared store preview. Disney remains the seed with a different matched legal name and separate Disney corroboration. Niveus is held independently against NTT DATA. Corroboration alone remains unresolved.
- Traceability updated in `docs/TRACEABILITY.md`. Historical reprocessing needs a new rules version. Version 13 stays unchanged. Private measurements and replay remain pending for others. No historical or production results inferred.

Tests-first f527e1e251c2b583687b0736749fe513e3987d50, Actions 53131955271, crawler / store-2 job 164530285098. TestPhenomPreservesExistingCity failed at phenom_city_test.go:127. Both canonical and preview returned []/unclear instead of [Pune]/title and [Pune]/text for generic prose. An agreeing invitation changed [Pune]/title to [Pune]/text. Verified with `gh api repos/{owner}/{repo}/actions/jobs/164530285098/logs`. Watched using `gh run watch 53131955271 --interval 60 --exit-status`.

## Invitation state validation

- Synthetic cases in `crawler/internal/store/phenom_city_test.go` exercise both canonical display and file preview. They cover Bangalore and Bengaluru, Mumbai, Chennai, Pune, Coimbatore and both Hyderabad codes, mixed case, composed and decomposed marks, damaged labels, wrong codes, lists, remote and foreign evidence and India suffixes.
- In `crawler/internal/filter/phenom_city.go`, a single subdivision code must match the allowed city and requires the India (IN) suffix. The state spelling does not determine a coded match. Without a code, Unicode decomposition and removal of nonspacing marks must produce the expected state exactly. Question marks and replacement characters remain unmatched without a code.
- The city allowlist, independent title and labelled inference, source locations, eligibility, mode, dates, seed brand and other platforms are unchanged. No private material used. Repeat replay and coverage measurement remain pending with others. Historical reprocessing needs a new rules version. Version 13 remains unchanged.

Tests-first aa5c42e8dd3b78d5fe919286c744a92aecef141e, Actions 53136016107, crawler / store-2 job 164542907939. TestPhenomDisplay failed at phenom_city_test.go:79 with 19 unexpected []/unclear results, including Bangalore with Karn?taka (IN-KA), both damaged Hyderabad labels, marked Mumbai and decomposed Chennai. Evidence from `gh api repos/{owner}/{repo}/actions/jobs/164542907939/logs`. Actions watch command for each push was `gh run watch <run-id> --interval 60 --exit-status`.
