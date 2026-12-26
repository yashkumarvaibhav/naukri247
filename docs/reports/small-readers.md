# Small readers

## Progress

- 2026-12-26. Last code commit `c55f41345270160f53b83241d6843052fd76add7` passed [crawler (task) 51828154662](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51828154662). Verified the run SHA with `gh run view 51828154662 --json headSha,workflowName,conclusion,url`. Subsequent commits change documentation only.

- 2026-12-25. Reviewed the supplied capture formats and existing enterprise and careerpage readers. Added invented fixtures before implementing the readers.
- The first test push was superseded. Crawler [run 51826527710](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51826527710) failed in vet at `small_test.go:20` with `undefined: rippleList` before the parser was added.
- Added the shared transport selection, migration 046, reader registration, detail queue integration, four readers and offline inspection. Commit `9c7c31d` passed [crawler run 51826914894](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51826914894).
- Rechecked the three complete Kula HTML lists and the indexed detail shapes. Added a TLS connection counter for careerpage, a cut-off HTML check, one-sided experience bounds, verification routing and additional detail and identity tests.

## Reader behavior

All paths below are relative to `crawler/`.

| Area | Source | Behavior |
|---|---|---|
| Seeds and migration | `internal/platform/types.go:194`, `internal/seed/seed.go:110`, `internal/store/migrations/046_small_readers.sql:1` | Validate host, site and unused fields. Extend the installed board constraint. The only existing test edit adds 046 to the version list at `internal/store/extraction_migrate_test.go:12`. |
| RippleHire | `internal/platform/enterprise/source.go:30`, `internal/platform/enterprise/ripple.go:20` | Send the indexed form with JSON Accept. Measure the first page width, reconcile distinct job numbers against a stable total and reject XML. Detail decoding projects only jobVO. Preserve the public fragment and set SharedApply so the shared landing URL cannot merge jobs. |
| BambooHR | `internal/platform/enterprise/boards.go:45` | Accept an explicit empty array. Check the reported count if present, both location objects and the matching public detail address. |
| Breezy and Kula | `internal/platform/enterprise/boards.go:122`, `internal/platform/enterprise/kula.go:16` | Keep multiple Breezy locations. Read both Kula card layouts and structured listings. Use JobPosting details while retaining the public list URL and source ID. Kula refuses redirects and never uses the API. |
| Network | `internal/httpclient/public.go:11`, `internal/httpclient/transport.go:67,208`, `internal/platform/careerpage/reader.go:27` | The separate dialer checks the resolved peer before connect, including robots. The existing HTTP loopback test override remains available. Serialize RippleHire across hosts and Kula on its one host. Use the normal signer and refusal handling. |
| Crawl and verification | `internal/platform/enterprise/source.go:210`, `internal/crawl/enterprise.go:14`, `internal/crawl/run.go:624,772,856,1395` | Reuse daily cohorts, list signatures, title and location checks, per-board waiting order and the company limit of 300 attempts. Verification has no stored history. A capped count is incomplete. |

## Operator commands

On an authorized machine with the binaries installed, pass one directory containing the recorder's index and files. No network client or database is needed for inspection.

```sh
naukri247-inspect ripplehire --folder "$RIPPLE_CAPTURE"
naukri247-inspect bamboohr --folder "$BAMBOO_CAPTURE"
naukri247-inspect breezy --folder "$BREEZY_CAPTURE"
naukri247-inspect kula --folder "$KULA_CAPTURE"
```

`cmd/naukri247-inspect/main.go:29` dispatches to `internal/platform/enterprise/small_inspect.go:21`. Standard output has one JSON line per distinct listed job, including jobs without a saved detail. Standard error ends with the list receipt. The inspector counts coverage separately from missing descriptions. Sparse RippleHire captures include the final saved page even when intermediate pages are missing.

For separately authorized online verification, use `naukri247 seeds verify --seed "$SEEDS" --count-tech`. Seed formats are in SPEC CR-1. No employers were enrolled.

## Verification

- Inspected supplied answers and the recording script read-only. No capture, identifier from the captures or company settings were added to fixtures. Only invented boards and generated rows were used in tests.
- Used file inspection, `gofmt -w` on edited Go files, `git diff --check`, small commits, `git push`, `gh run list`, `gh run view` and `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160225295289/logs`. Watched the first successful implementation with `gh run watch 51826914894 --interval 30 --exit-status`.
- The paging fixture requests 50 and receives ten per full page. The live path always requests ten. The backlog fixture reverses publisher order and expects 300, 300, 300, 300 and 238 detail attempts, then zero on a sixth unchanged run. Other fixtures cover changing counts, refusal, XML, India, unstated experience, excluded company fields, sparse replay, dual-country jobs, empty lists and private peers.
- No laptop build, test, database, live job request, real capture replay or live verification. No API, web, workflow, scoring or skills changes. No dependency change, PR, merge or release.
- Watched `gh run watch 51828154662 --interval 30 --exit-status`. Vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier benchmark, extraction sample, publication preview, company calibration and Linux amd64 and arm64 builds all passed.
- Migration commit `b8a9fa2` also triggered [api (task) 51826527653](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51826527653). It passed. Watched with `gh run watch 51826527653 --interval 15 --exit-status`. Actions reported existing runtime deprecation warnings. Workflows were left untouched.

## Open questions

No reader decision is pending. At integration, reconcile the migration version expectation with parallel branches that own 043 and 045. The installed constraint is extended dynamically. Sparse captures cannot establish complete coverage or validate live access.
