# Workday files-only check

## Progress

Complete on `task/companies-workday-check`. Final code `fd710f99a8584ebb928792959fcd515d2c764207` passed [Actions 53168610899](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53168610899), seven of seven jobs. The follow-up commit only records this evidence.

Base `7321aa23302832c400e461d727274c5c1f032bdd` verified clean. First step tests CLI validation, startup reporting and ordinary scheduled and manual Workday behavior with loopback fixtures.

Red test confirmed on `b773833fe9cedcb22c097b3965e221f2ca8c07c0` in [run 53165154087, crawler / other, job 164634390313](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53165154087/job/164634390313). The job log shows `flag provided but not defined: -workday-check-limit` and `TestWorkdayCheckStartup` failed with `missing seed: want startup error with report, got exit 2`. Pushing the implementation without waiting for unrelated jobs.

## Reviewer contract

Example for the separate test binary, for review only. No live check was run.

```sh
naukri247-check crawl --platform workday --seed boards.csv \
  --jsonl sample.jsonl --decisions sample.csv --report sample.json \
  --workday-check-limit 25
```

- Use a single positive decimal integer within Go's signed int range. The switch selects Workday even without `--platform`. Other platform selections are rejected. `--board` and `--limit` still select boards. `--decisions` is optional. Provide distinct writable regular output paths, separate from the seed and any previous evidence. The ordinary file writers replace existing contents.
- No database startup, catalog writes or healthcheck ping in this mode. The normal signer, honest agent, robots policy/cache, timeout, retry policy for transient errors and system curl apply. One serial worker across hosts. The next hop waits at least 5000 ms from the preceding response headers or transport failure. Stricter configured delays, robots and Retry-After still apply.
- Five logical job details per board, with an additional five-page ceiling for list pagination including the initial unfiltered facet lookup. These counters survive the late pass. A retry or redirect consumes another run attempt. Where the sample cuts off additional work, see `Truncated` and `BoardsTruncated`. A safe next board can run. Every check, even one with short lists, has `Partial: true`. Never use this report for catalog closure, roster coverage or production freshness.
- Read `WorkdayCheck.Limit`, `WorkdayCheck.Attempts` and `WorkdayCheck.StopReason` in the existing summary. Existing `HTTP`, `Robots`, `WorkdayCurl`, signing, effort, deferred, failure and decision evidence stays available as collected. No check object on ordinary runs.
- One attempt means one launch of curl for a request, including DNS or connection failures. The counter advances immediately before launch and rolls back if the process cannot start. The version probe, cache hits, blocked paths and pre-send errors do not count. A launch cannot prove receipt by the remote server. Standard curl uses one literal URL, no curlrc, no internal redirect following or configured retries. Go gates each followed hop including off-origin robots redirects. Fake wires count at RoundTrip.
- Protection detection uses the existing header and bounded 32 KiB challenge signatures, including gzip and pages without HTML content type. Unknown challenge formats can escape signature detection. A plain 403 or 429 always stops the check. Completed jobs on an interrupted detail loop still go through classification and file output.

| StopReason | Meaning | Exit |
|---|---|---|
| `complete` | Selected sample finished, including success on exactly N | 0 |
| `budget` | More work required after N attempts | 1 |
| `bot` | Challenge signature, including HTTP 200 | 1 |
| `http_403`, `http_429` | Plain refusal, including robots | 1 |
| `error` | Startup or output error, no matching boards or unresolved board failure | 1 |
| `cancelled` | Run context interrupted or deadline reached | 1 |

A protection stop remains authoritative on attempt N. Exit 2 rejects invalid invocation before the run. Exit 1 also covers report write failure, which is printed on stderr. Reject missing, stale or malformed reports. A forced kill or unavailable output filesystem cannot produce a reliable report. Daily accounting, locking, cooldown and notifications remain outside this binary.

## Verification

Only GitHub Actions runs tests and builds. Local work used file inspection, gofmt, git diff --check, commits, branch-only pushes and GitHub CI commands. No live employer, database or server operations. The repository workflow runs its existing suites, including disposable CI database jobs. New tests use local fixtures, fake curl and fake transports only.

The intermediate run 53165685736 was superseded. On `0ec78965e60b9d635f188539d8e89065d46fa7a7`, [run 53165895032, crawler / lint, job 164636833755](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53165895032/job/164636833755) reported `internal/crawl/run.go:279:59: error strings should not be capitalized (ST1005)`. Lowercased the error and pushed immediately. The other-packages tests and both builds passed on this intermediate run.

On `2d3d13ce4461afd3b6d52d93f3d4b9572cca0819`, [run 53166641464, crawler / crawl, job 164639189115](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53166641464/job/164639189115) failed `TestWorkdayCheckWire/sample` with two observed sends, two failed boards and zero bytes. The expanded check sniff consumed short curl responses to EOF, then replay read the closed pipe. Preserve the original EOF or transfer error after the buffered prefix. The other six jobs passed.

### Final green run

`gh run watch 53168610899 --interval 60 --exit-status` exited 0. Verified the head SHA and each conclusion with `gh run view 53168610899 --json headSha,conclusion,jobs`.

| Job | ID | Result |
|---|---|---|
| crawl, including the fake-curl matrix and disabled controls | 164645306628 | pass |
| other, including CLI, HTTP client and Workday connector | 164645306634 | pass |
| lint | 164645306643 | pass |
| build linux/amd64 and linux/arm64 | 164645306619 | pass |
| samples | 164645306673 | pass |
| store-1 | 164645306689 | pass |
| store-2 | 164645306465 | pass |

Branch verification used `git diff --check 7321aa23302832c400e461d727274c5c1f032bdd` and `git ls-remote origin refs/heads/task/companies-workday-check`. No release or production validation.
