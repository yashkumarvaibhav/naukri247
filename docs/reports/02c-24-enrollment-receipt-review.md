# 02c-24 enrollment receipt review

## Progress

- Branch `task/02c-24-enrollment-receipt-review` starts from `9181a832d782de4b66085eb99b1359ece9425655`.
- Saved qualifying receipts were reconciled offline. The ledger and the checkpoint replay both have 635 unique qualifying keys.
- Reconciler and fixtures are `4887aea91da5e4458d006585847df4ae30c21d18`. Crawler Actions passed on that SHA.
- No seed row, live check, enrollment, or production command was run.
- The detailed shortlist stays in the orchestration workspace. This report has the counts and the short status lists.

## Result

| Status | Boards | Meaning |
|---|---:|---|
| already live | 15 | Canonical key is on the installed roster at `37144ea` |
| staged | 10 | Canonical key is in a staged seed candidate and not on that roster |
| eligible for review | 0 | Verified identity and a clear listing witness |
| held | 610 | Missing identity, a saved hold, pending identity, or location not clear |

Location review, separate from that status:

| Location review | Boards |
|---|---:|
| unresolved, receipt has only counts | 629 |
| clear listing witness | 2 |
| listing text does not show India | 4 |
| ambiguous `TN` / `CT` / `UT` witness | 0 |

The two clear witnesses are `teamtailor:exasol` and `teamtailor:picanova`. Four other redirect inspections (`columbusglobalindia`, `eurofragance`, `staedean`, `vopak`) have saved titles and a blank location field, and those titles do not name an India place. All six identities are still pending, so they are held. The other 629 qualifying receipts are unresolved for location review because the saved receipt has only counts.

The known `Chattanooga, TN` inspection is `greenhouse:comprehensivemobilecare`. The ledger records that board as a completed check with no qualifying tech role, so it is not on this shortlist. No qualifying receipt has a saved listing that the 02c-23 rule reads as an ambiguous US postal witness.

## Already live

These 15 keys are in the installed seed and also have a qualifying receipt. Every one of those receipts has only counts.

`greenhouse:endorlabs`, `greenhouse:project44`, `greenhouse:smartsheet`, `greenhouse:zetaglobal`, `keka:automios`, `keka:metaplore`, `keka:pointo`, `lever:acceldata`, `lever:hevodata`, `lever:portcast`, `lever:safe`, `teamtailor:veoneerin`, `workable:a2mac1`, `workday:aliaxis|aliaxis_indiaashirvad1|wd3`, `workday:alliancedata|breadfinancial_india|wd5`.

## Staged

These 10 keys are staged and are not on the installed roster. Identity files mark them verified. Their receipts have only counts, so location review stays unresolved.

From `wave-03.csv` (the five-row candidate at `9181a83`, of which these three are in the qualifying ledger): `teamtailor:73strings`, `workday:abcfinancial|abcfinancialservices|wd5`, `workday:acronis|acronis_careers|wd502`.

From the wave-04 dry-run manifest: `ashby:g2`, `ashby:gen-digital`, `greenhouse:akuity`, `greenhouse:onetrust`, `greenhouse:quince`, `workday:bdx|external_career_site_india|wd1`, `workday:wri|wri_india|wd501`.

`recruitee:framestore` and `recruitee:tether` are in that same wave-03 candidate and in the `9181a83` seed file. They have no row in this 14,507-key registry ledger, so this shortlist does not classify them. They remain staged candidates outside this receipt set.

## Held

| Held because | Boards |
|---|---:|
| No saved employer identity, and only counts | 561 |
| Identity still pending | 17 |
| Identity verified, and only counts | 11 |
| Saved hold `uncertain_employer` | 9 |
| Saved hold `uncertain_alias` | 6 |
| Saved hold `uncertain_route` | 3 |
| Saved hold without a narrower code | 2 |
| Saved hold `restricted` | 1 |

The 11 verified boards that are neither live nor staged are `ashby:gr8-tech`, `ashby:grvt`, `ashby:hackerone`, `teamtailor:bearingpointindia`, `teamtailor:carcutter`, `workable:anaqua`, `workday:ah|avenhospitalityjobs|wd108`, `workday:albemarle|external|wd5`, `workday:alcon|careers_alcon|wd5`, `zohorecruit:incoresemi.zohorecruit.com/careers`, and `zohorecruit:partner-officehubtech.zohorecruit.com/careers`.

Alias comparison used saved employer names and domains. A ledger label was used only when it was not the board token. ATS hostnames were not treated as employer domains. That comparison added no alias beyond the six receipts already held as `uncertain_alias`.

## Evidence

The row-level shortlist, with one reason and one evidence pointer per key, is in the orchestration workspace at `logs/rolling-onboarding-2026-12-06/02c-24-enrollment-receipt-review/shortlist.csv`. The same folder has `summary.json`, `evidence.md`, and the roster snapshot `live-roster-37144ea.csv`.

Each pointer names the ledger key, the checkpoint source, the location file or `counts-only`, the identity file or `none`, and the roster file. Listing text and page URLs stay in those saved files.

## Code

`crawler/internal/receiptreview` matches canonical keys, applies the location rule, and assigns the four statuses. `crawler/cmd/naukri247-receipt-review` reads the saved files and writes the shortlist. Fixtures cover the 02c-23 place table, roster status, alias matching, checkpoint order, and the saved location JSON shapes. Crawler Actions runs those tests. They were not run on the laptop.

## Verification

The local command was `go run ./cmd/naukri247-receipt-review` against the ledger, the `02c-17` reconciliation CSV, the `37144ea` seed, the checkpoint archive, the 02c-16 checkpoint, the two robots result files, the redirect and sample location files, the saved Recruitee role files, wave-03, the wave-04 manifest, and the identity CSVs. It printed `qualified` 635 and `replay_match` true.

**Crawler passed** on `4887aea91da5e4458d006585847df4ae30c21d18`. `gh run view 47757251531` reports `success`. The job `crawler / test` completed vet, staticcheck, gosec, govulncheck, `go test -race`, and the Linux amd64 and arm64 builds. [Crawler Actions run 47757251531](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47757251531). This report is a later docs commit. `crawler/` is unchanged since that SHA.
