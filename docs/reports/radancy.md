# Radancy

## Progress

### JSON-LD control characters · 2026-12-26

The owner replayed saved pages for 16 employers. All 317 listed jobs matched and all completeness decisions were correct. Five of 75 saved details failed before this fix. Read-only inspection confirmed raw tabs in a supplied description. The real captures were neither committed nor replayed locally by the implementor.

- Test-only commit `7fdc291` failed [crawler run 51884064464](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51884064464) in both readers for tab, line feed, carriage return and a tab following an escaped quote. The existing escaped newline, invalid escape, invalid control between fields and cut-off object cases passed.
- `crawler/internal/platform/jsonld/controls.go:7` escapes only raw bytes below 0x20 inside quoted strings. Existing escape pairs pass through unchanged. The JSON decoder still validates syntax. Only `enterprise/radancy.go:205` and `careerpage/html.go:661` opt in, one JSON-LD script at a time. The HTML parser normalizes raw carriage returns to line feeds before JSON decoding.
- Both readers exercise `TestJobPostingStringControls` in `enterprise/radancy_test.go:140` and `careerpage/reader_test.go:929` under `crawler/internal/platform/`.
- Watched with `gh run watch 51884064464 --interval 30 --exit-status` and `gh run watch 51885052013 --interval 30 --exit-status`. Inspected failing output via `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160410011544/logs`.
- Code commit `95c8d1c159fa19aed37b373d2a06456f936a3386` passed [crawler run 51885052013](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51885052013), including lint and security checks, race-enabled tests, benchmarks and both Linux builds. Verified the SHA with `gh run view 51885052013 --json headSha,conclusion,url`.

### Initial reader

- 2026-12-26. Reviewed the enterprise queue, small readers and supplied captures read-only. Added synthetic cases first. The final numeric job URL component is stable across card layouts. Some cards use an employer number in data-job-id.
- Test-only commit `4a3607a` failed [crawler run 51879823793](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51879823793) in TestRadancyPages, TestRadancyLayout, TestRadancyDetail and TestRadancyRobots with invalid careers portal. Watched via `gh run watch 51879823793 --interval 20 --exit-status` and inspected `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160396331253/logs`.
- Added migration 047, strict seed handling, the reader, sparse offline replay and verification through the enterprise queue. No employer enrollment.
- A cross-check of the indexed list addresses against job hrefs showed that the list site ID often differs from the job organization ID. Adjusted the URL validation and sparse replay fixture to cover this and localized jobs on an unprefixed list.

- Initial reader commit `8dfc3edaa89f12c1f4a9c6d7b058da28c08e8de9` passed [crawler run 51880988615](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51880988615). The migration push at `f1fe9f6` passed [API run 51880869891](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51880869891). Crawler run 51880869961 was superseded by the URL correction.

## Operation

On an authorized machine with installed binaries, inspect a single recorder directory offline.

```sh
naukri247-inspect radancy --folder "$CAPTURE"
```

The inspector derives the optional language and company number from the indexed first list URL. Standard output has one JSON object per distinct listed URL ID with title, address, places, date, requisition number and text_found. Standard error ends with complete, listed, total and details_missing. Missing job files do not change list coverage. A missing intermediate list page leaves later saved rows visible and makes coverage incomplete.

For a separately authorized verification use `naukri247 seeds verify --seed "$SEEDS" --count-tech`. Supply a bare lowercase host and a site such as `77` or `en/77`. Leave tenant and wd empty. Apply migration 047 before storing boards.

## Behavior

The reader fetches only country list pages and their linked job pages on the same host. The seed site number identifies the list. Job paths carry their own numeric organization ID. It uses enterprise robots, public-peer checks, pacing, signing and refusal handling. All redirects are refused to avoid following a same-host redirect into search. A changed count updates pagination while disqualifying the observation for closure. A failed live request aborts the board. Only a recognized zero can establish an empty list.

Title triage precedes detail requests. The list signature covers the title, public address and source ID. Only an explicit India or IN address on the job page establishes eligibility, even for an India-based company. Unchanged signatures reuse the stored result. The scheduled daily slot shares the existing 300-attempt company budget and ordered board queue. Manual verification has no stored history.

## Verification

Used read-only inspection of the supplied recorder and captures, Git inspection, gofmt on edited Go files, git diff --check, git push and GitHub Actions. Only invented fixtures entered Git. No local builds, tests, live job requests, live database, real capture replay or deployment.

Watched the implementation checks with the following commands.

```sh
gh run watch 51880869961 --interval 30 --exit-status
gh run watch 51880869891 --interval 30 --exit-status
gh run watch 51880988615 --interval 30 --exit-status
gh run view 51880988615 --json headSha,workflowName,conclusion,url,jobs
gh run view 51880869891 --json headSha,workflowName,conclusion,url
```

Crawler checks passed vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier benchmark, extraction sample, publication preview, company calibration and Linux amd64 and arm64 builds. The migration-triggered API checks passed including fresh schema and browser flows. No API or workflow files changed.

## Open questions

No reader decision is pending. The post-fix result on the original 75 saved job pages remains unverified. No live access was attempted.
