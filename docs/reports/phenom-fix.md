# Phenom recovery

## Progress

- 2026-12-26 · `task/phenom-fix` · Synthetic regression tests pushed first in
  `f262df1`. Detail handling in `9b7c9d5`, sample and HTTP checks in `2057e4d`,
  bounded offset recovery in `f716261` and staticcheck correction in `4535706`.
  CI passed. No changes to existing Phenom tests.

## Findings and implementation

A string-valued analytics mapping named `jobDetail` can precede the object with
the same key. Decoding that string as a struct caused the malformed embedded
data error. The reader now looks for an object-valued field. It also accepts
`Internal/External` alongside `External`, while rejecting internal-only rows.

The shared JSON-LD parser already visits all blocks. Phenom now looks through
its usable results for the requested requisition. An unrelated malformed block
no longer vetoes a match. One anonymous JobPosting can use a matching embedded
job and an exact job or sequence segment in a same-origin, same-locale canonical
link. A conflicting identifier cannot use that fallback. Without JobPosting,
the existing explicit open, public and matching identity requirements remain.

Only unusable content after a successful GET enters the existing detail queue.
The list still records presence. A partial list preserves unseen queued IDs.
Witness verification continues and admission counts the remaining jobs while
flagging an incomplete sample. Transport errors, HTTP errors and bot checks
stop the board.

Phenom advances by the observed row count. The enterprise pager uses fixed
widths and can revisit the whole list, so its code stays unchanged. Phenom
revisits offsets with duplicate IDs first, then their original offsets, each
at most once. A 30-page pass allows seven extra reads within the overall
page cap. Recovery stops on reaching the total. A changed total, conflicting
signature or remaining gap cannot establish completeness.

## Verification

All fixtures are invented. No saved employer files entered Git or CI. No live
career requests, local tests, deployment, schema changes or workflow edits.

- `gh run watch 51830347073 --exit-status --interval 10` —
  [tests first](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51830347073)
  failed in TestDetailEvidence, TestBoundedPageRepair and TestPhenomWaitsForOneDetail.
  The old pager made 11 requests for eight pages. The ten-job fixture retained zero jobs.
- `gh run watch 51831272302 --exit-status --interval 10` —
  [implementation](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51831272302)
  stopped at staticcheck ST1005 for a capitalized error message.
- `gh run watch 51831530639 --exit-status --interval 10` —
  [final code](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51831530639)
  passed for `45357062cc342af9657585740a52a30234331c1b`. Vet, staticcheck, gosec,
  govulncheck, `go test -race ./...`, classifier and extraction checks, publication
  preview and calibration, and Linux amd64 and arm64 builds passed.
- Local edits used `gofmt -w` on changed Go files and `git diff --check f451bb0`.
  Push crawler changes on a task branch to run the suite in Actions.

## Open questions

The unchanged TestOverlappingPagesRecoverUnstableBoundaries requires three
requests for two pages. The existing midpoint request is retained for a
two-page shortfall with a duplicate and width above one. This is a 50% increase
for that case. A strict floor of 25% would require changing the test.
Live recovery rates remain unmeasured. Pages with empty JSON-LD and no explicit
open status remain deferred.
