# Match judge · MA-15

## Progress

### Remote judge on task/judge-remote

The remote judge runs at Modal in the European Union. In the owner's 2026-12-31
measurements, neither India nor the broader Asia region had a GPU available within
ten minutes. The EU provided one within one minute. Of 389 synthetic matches, 388
stayed on the same side of the Strong-to-Good threshold as before. These figures
measure agreement with the previous decisions, not accuracy against human labels.

Based on 25c87cb8. Tests first, then the HTTPS backend and command selection. Push together with
`git push -u origin task/judge-remote`. Check the exact pushed commit with
`gh run list --commit "$(git rev-parse HEAD)"` and `gh run view RUN_ID`. Actions results follow
in the handoff so that the verified commit remains the tip. No local builds, tests, database or live inference.

On the crawler with its normal database environment, set NAUKRI247_JUDGE_MODAL_KEY and
NAUKRI247_JUDGE_MODAL_SECRET through the private environment. Set JUDGE_BASE_URL to the
EU deployment’s HTTPS base without /grade. Run

```sh
naukri247 match-judge --url "$JUDGE_BASE_URL" --state "$HOME/.local/state/naukri247-judge" --daily-runs 12
```

Use one persistent directory across invocations. Under the existing advisory lock the first
batch reserves one UTC start before network I/O. No remote signal distinguishes a warm instance
from a new one. Failed calls count. Empty queues, retries and additional batches cost no extra
starts. The file naukri247-judge.state contains only date, count, pause deadline and checksum.
On corruption stop scheduling and restore trusted state or wait past both the UTC rollover and
an hour since the last attempt before replacing it. Do not reset the file to bypass limits.

The seven Input fields go to Modal. The random queue key stays in the crawler. Each validated
batch still commits independently. A failed batch remains pending and prior commits stand.
The TLS fixtures cover exact JSON and headers, slow and malformed replies, redirects, repeated
503s and persisted limits. The store fixture simulates account cleanup while grading.
Local GPU operation below remains available. No switch, scheduling, migration or release change.

Consent.pending checks only terms_version. Existing users are not prompted again for a privacy
date change. Consent.complete checks both dates for a new signup, so a flow spanning the change
may need restarting. The provisional 2027-01-01 date is shared by the web notice and API consent
record. Reconcile both and the fixtures if release moves. Operator verification of the endpoint,
retention, credentials and live behavior remains open. No real requests sent.

### Original implementation

The initial design was pushed at f60b3b1. Follow-up work began with a normal merge of origin/main at 14b16c1 into task/match-judge (cffa837). All 61 added boards are retained. Both tips have the same data/seed_boards.csv blob, 349c93250e378f177804932ffc379d16e585ba7b. No merge into main, live data, deployment or release. Follow-up verification in progress.

## Design

Keep scoring 2 and its filters. At ranking, use answers for the current random key, job text version and judge version. Only a Strong result below 2 (tolerance 1e-9) moves to Good. Keep the percentage and the existing within-band comparison. Share this decision across lists, detail and the digest. Show the mock sentence only on moved jobs.

Build the four lines from registry values and bounded search fields only. Keep relocation in the identity because the training prompt has no relocation line. Keep the account mapping in app. Preserve the five most recently used fact sets. Erase requests and answers for an evicted key and for all keys on a profile edit, saved-default change or account deletion. Bound outstanding work to 60 per account, highest percentage first. Queue writes run separately from requests. Sweep active and opted-in accounts on catalog refresh. Persist a single two-hour digest deadline for missing answers after a recent run.

Use a single advisory-locked crawler with bounded batches and a durable daily count. Pass only facts and posting fields to a separate offline model over pipes. Validate pins at startup and reject malformed results. Consume a still-current request and write its answer atomically. Test with synthetic data and a fake process in Actions. Default off. Pilot with ordinary job-seeker accounts first. Disable by restarting with the switch off.

## Data and execution

* `NAUKRI247_JUDGE` accepts off, pilot and on. Any other value disables judging. Pilot validates the entire `NAUKRI247_JUDGE_ACCOUNTS` setting before accepting any account. It accepts comma-separated positive decimal IDs up to signed 64-bit maximum. A blank entry, whitespace, sign, leading zero, overflow or other malformed item disables the entire pilot. Duplicates are harmless. The allowlist is used in app only and never logged. The admin-only owner setting and AS-1b are independent.
* A composite key on (user_id, fingerprint) in app owns a random token for each retained set. The app-only sequence records usage, including returns to fully answered searches. Under the account lock the writer evicts the oldest entry beyond five, prunes obsolete work and counts outstanding requests across every retained key. Jobs gets no shared account grouping, fingerprint or recency counter. The 60 slots are shared. A new search can retain its own key while waiting for a slot.

* The only source of output skill names is the profile registry. Look up the scorer’s canonical keys, skip unknowns and sort by Unicode code point. Use the supplied 31 role labels, the crawler’s exact city aliases and the validated work-mode vocabulary. The training names take precedence over different editor labels. Nationwide or no recognized city gives “any in India”. An upper bound alone starts at zero. Relocation changes the fingerprint but has no line in facts-1.
* The API reads grades for one keyed digest of these facts and relocation. Jobs holds a random UUID, a public job ID, two versions, the four lines and queue time. Answers replace the lines with a grade. A single background writer has space for 64 pending tasks. Under the user lock it checks both profile and default search revisions before updating usage or allocating a key. The INSERT counts outstanding requests and excludes current answers at one database snapshot. Repeat visits work through any backlog. No queued task retains a profile or contact fields. Missing reads fall back to ordinary bands. A failed enqueue retries on a later rank.
* Every minute a separate worker checks the latest qualifying catalog timestamp. It walks accounts in groups of 32, one ranking at a time, using alert enrollment, last login or session last-seen within 30 days. It reuses the normal default, filters and 20,000-candidate limit. A private refresh marker prevents a restart from refilling the same pass twice. Normal visits can refill immediately.
* API migration V013 deletes old work on profile/default changes and account deletion, even with the switch off. The request goes first. A racing inference must delete that same row before inserting an answer. It either finishes before cleanup sees its answer or loses the row and cannot publish. The API can read request predicate columns but never the facts column. Crawler migration 041 reserves answer contents for API reads. The jobs table owner retains catalog reset rights, job ID reads and delete privileges required for PostgreSQL foreign-key cascades. The API cannot write grades or run state.
* The crawler holds session advisory lock (247, 41) and no transaction across inference. Only public posting fields and facts go down stdin. Private loopback is available to local vLLM components in an isolated Linux network namespace. The process receives no database configuration. Model and interpreter files are local, no prompts or answers are exchanged through files. Stderr is discarded. The only accepted replies are a matching startup version followed by bounded, numbered batches of finite grades in [0,3]. Missing, oversized, mistimed or malformed replies stop the run and leave that batch pending.
* Chosen limits are 180 seconds for startup, 60 seconds per 32 postings, 8 KiB per reply, 10 minutes per run including database setup and 10,000 committed answers per UTC day. The counter and the answers commit together. A successful empty poll records health without probing the GPU or starting Python. With pending work, the crawler reads `nvidia-smi --id=0 --query-gpu=memory.used --format=csv,noheader,nounits` with a five-second deadline. Exactly 15,000 MiB is allowed. Higher use or a failed, missing or malformed reading prints only `judge waits: GPU busy` and exits successfully before any queue mutation or heartbeat. Failed starts do not renew it. A digest with missing answers and health less than 24 hours old keeps its checkpoint and budget and releases its claim until two hours later. A new scan omits moved jobs and accepts missing grades as before. Existing owner exclusions and delivery limits still apply.
* The same test on band, key, text and version governs ranked positions, current cards, Browse and alert eligibility. The only new response field is an optional true flag. The client owns the exact sentence from the mock. No score, grade, account identifier or model detail is embedded in that sentence.

## Release and way back

1. Keep the switch off. Exclude judge requests and answers from public jobs dumps. Apply crawler migration 041 as the jobs owner outside an active crawl, then install the API so Flyway applies the revised V013. This branch assumes the earlier, unreleased V013 was never installed on the target. Do not apply a changed Flyway migration over a previously installed copy. Check the API isolation proof. Deploy compatible web assets. Earlier clients can ignore the optional field.
2. For a later operator-approved run, check GPU 0 capacity, user and network namespace support and the local vLLM 0.11 environment. Keep the source, caches and adapter under the authorised server directory. The pinned base is Qwen/Qwen3-8B-AWQ snapshot `4da05a8edb55c6046cce958586c33b61da07bb79`. All seven SHA-256 pins are in `crawler/tools/judge/model.py`. Do not fetch models during a run. Verify model startup with synthetic inputs before enabling real requests.
3. Once MA-14 is ready, put the chosen **ordinary job-seeker** account IDs in the private API environment as `NAUKRI247_JUDGE_ACCOUNTS`, comma-separated without spaces. Set `NAUKRI247_JUDGE=pilot` and restart the API. Leave the admin ID and access rules alone. From the installed crawler directory after sourcing the server environment, run `naukri247 match-judge --python PATH --adapter DIR` on a recurring schedule. Check aggregate queue counts, GPU deferrals, last successful run and answer counts. Verify one included and one excluded ordinary account, switching between searches, unchanged percentages, the Good explanation and digest behavior. Use `on` only after review. No scheduler or switch was changed here.
4. Stop scheduling the command, set `NAUKRI247_JUDGE=off` and restart the API. This drops in-memory lists. Existing delayed digests retain their due time. Keep both migrations for deletion support. To remove derived data, the API owner can delete app.judge_keys and app.judge_refresh with the worker stopped. Do this before any schema downgrade. Leave MA-14 as it was.

## Changing the model

| Change | Locations |
|---|---|
| Version string | Change `MatchJudge.VERSION` in `api/src/main/java/tech/naukri247/accounts/MatchJudge.java`, `Version` in `crawler/internal/judge/model.go` and `VERSION` in `crawler/tools/judge/model.py` together. Java compares against Python. The Go pipe test uses the Python version for the fake handshake. Store tests take the Go constant. Current version is `qwen3-8b-awq/facts-1`. |
| Decision line | `MatchJudge.LINE` is the only runtime threshold. It is currently 2.0 with a 1e-9 tolerance in `Decision.moved`. Recheck boundary expectations in `JudgeFactsTest.onlyStrongBelowTheLine`, grades in `MatchingJobsIntegrationTest` (privacy, eviction, drain and benchmark fixtures), and the grade in `AlertPublisherIntegrationTest.judgeWaitsOnceThenOmitsMovedAndSendsUnanswered` if the line changes. |
| Weight or tokenizer pins | Change `PINS` and, for a new base snapshot, `REVISION` at the top of `crawler/tools/judge/model.py`. Supply the new adapter directory to the command. If the base family changes, update the cache directory and inference configuration in `run`. A change in file count also needs the count checks in `verify` and `parity_test.py`. |
| Prompt or facts | Update `JudgeFacts.java`, `model.py` and `crawler/tools/judge/parity.json` as applicable. Check both parity suites and the synthetic request expectations. Update SPEC MA-15 and this report with the new contract. |

For changed weights, tokenizer, prompt or grade semantics, bump the version. Stop the previous worker, keep review disabled during installation, deploy compatible components and repeat the pilot. Prior-version grades cannot affect the new decision. The next refill drops obsolete requests across the retained keys. The two adapter pins were swapped in the first version and corrected on 2026-12-25 after the real model refused to start.

## Evidence

The supplied blind evaluation covered 30 new people and reported 63% to 96.5% good among Strong jobs, with 22 clearly wrong jobs falling to zero. The supplied GPU observation was about 40 seconds to start, 5–6 pairs per second and about 17 GB. Those figures are input evidence. This branch uses only invented fixtures and a fake process. It does not measure relevance or GPU performance.

The first API integration run at f7b13f5 exposed over-restrictive owner privileges on cascade delete and truncate. The migration was corrected before installation anywhere outside CI. Java formatting is taken from Actions' formatted-source artifact. The laptop was used for source edits, Git and Actions evidence only.

## Pilot and multi-search verification

The timed comparison extends `MatchingJobsIntegrationTest.measureCombinedPages`. Both arms keep scoring 2 and the same synthetic account, filters, 20,000 candidates, 400 current answers and 100 below the line. Only the judge switch changes. An initial untimed rank creates the key. Fixture setup and vector refresh finish before measurement. After one warm-up per mode, six samples per mode alternate in the same JVM. Each sample starts a new HTTP search and then follows the returned cursors. Time page 1 and page 16 separately. The intervening pages do not contribute to the page 16 time.

The first and later page assertions check job identities, preserved percentages and bands. With review on, page 16 starts the 100 Good jobs after 300 Strong jobs. With review off, page 16 is still Strong. The existing benchmark compares fastest times. Both differences (on minus off) must be at most 20 ms. Negative observations can reflect runner variance. They do not establish a speedup.

| Commit and page | Off, six samples in ms | On, six samples in ms | Fastest off → on | Extra |
|---|---|---|---|---|
| **f1eddee, page 1** | 530, 546, 557, 543, 531, 538 | 534, 538, 533, 521, 530, 525 | **530 → 521** | **−9 ms** |
| **f1eddee, page 16** | 151, 158, 147, 133, 142, 134 | 149, 151, 140, 138, 141, 138 | **133 → 138** | **+5 ms** |
| 038fd12, page 1 | 526, 527, 527, 521, 532, 517 | 514, 522, 501, 503, 502, 511 | 517 → 501 | −16 ms |
| 038fd12, page 16 | 132, 137, 129, 132, 133, 126 | 135, 129, 128, 121, 125, 129 | 126 → 121 | −5 ms |

The earlier pair of measurements came from [the Surefire artifact for 038fd12](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51812286318). Its Java tests completed before the final code push superseded the workflow. The web source was unchanged in this follow-up.

The retention test uses 15 Strong postings and five fact sets. Only 60 requests fit. It answers all of A and one of B, refills E to reach 59, then revisits A and introduces F. Only B is evicted, its outstanding work and answer are gone, A retains all 15 answers, and the total is 60 again. A saved-default write erases every set. The private profile fixture also goes back to the original search after changing relocation and verifies reuse before changing the profile.

## Earlier verification on 325ff5b6334450ffb89c3f7f3c3b9ded5dc514e8

Triggered by `git push -u origin task/match-judge` for the design, then `git push` for implementation steps. These are existing path-triggered workflows. No workflow, API or web dependencies, scoring formula, vectors, role model or legal pages changed.

| Check | Result |
|---|---|
| [API 51808335812](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51808335812) | 346 Surefire and two verification tests, zero failures, errors or skips. Includes 46 matching tests, 21 alert tests and 2 judge fact and boundary tests. The API isolation script ran under the restricted login. |
| Connected browser suites | 276 passed and 56 skipped in the connected run. The production Worker invocation reported 230 passed and 12 skipped. The outage, admin gallery and final source formatting steps passed. |
| [Crawler 51808335790](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51808335790) | Static checks, race suite, PostgreSQL tests and Linux amd64 and arm64 builds passed. The judge package took 1.562 s and the store package 192.371 s in the race run. |
| Facts and version checks | 40 exact four-line examples in 0.073 s. The private profile fixture checked serialized request rows, owner exclusion, current grades 1.9999 and 2, old text and model versions, relocation rotation and profile invalidation in 0.224 s. |
| Queue and deletion | 387 answers in six groups of 60 and a final 27. The highest score was in the first batch. After the drain, the test requeued one job and deleted the account with both kinds of row present. All three keyed counts reached zero. Whole fixture 0.804 s. |
| Digest | A recent run delayed one digest without spending budget. It was still ineligible at minute 119. At 120 only the unanswered Strong job was sent to the fake sender. The 24-hour cutoff was stale. Whole fixture 0.139 s. |
| Existing MA-14 comparison | With the judge disabled, the fastest of six first pages at 20,000 candidates was 920 ms for ordinary scoring and 534 ms for scoring 2. This does not measure enabled judge overhead. |
| [Web 51808335823](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51808335823) | 177 unit tests passed. Main browser run 81 passed and 251 skipped under the preview configuration. Four cold fallback checks and one release measurement passed. The synthetic moved card and Why this job panel ran on both desktop and mobile. |

Times above include synthetic setup and assertions. The 387-job test uses SQL stand-in answers, not model throughput. The prior web panel fixture omitted the toolbar needed for navigation. The final check renders the complete panel. The prior queue fixture needed real synthetic source links for all 387 postings. AS-1b returned 403 to the configured owner as designed. The follow-up moved the pilot to ordinary accounts and left AS-1b intact.

### Reproduction

* API Actions ran `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` with PostgreSQL 18. The Java tests use the same generated role credentials as the existing fixtures. The SQL privilege assertion is `psql "$CI_API_URL" -v ON_ERROR_STOP=1 -f ops/verify-api-role.sql`.
* Crawler Actions runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, the existing benchmark and extraction commands and both Linux builds from `crawler/`. The judge package invokes `python3 -B ../../tools/judge/parity_test.py` from its package directory. The tests use a standard-library tokenizer double for the supplied text, a separate 2,100-token cut case and a fake model over real pipes. No downloads of model weights or real inference.
* Web Actions runs `npm test` and `npm run test:browser` from `web/`, with separate production fallback and paint checks. The connected browser suites run in API Actions. Evidence came from `gh run list`, `gh run watch`, `gh run view`, `gh run download` and `gh api` for the job logs. Local edits included Go formatting and the Java source returned by CI.

### Limits and open decisions

* The caller's blind-test numbers were not re-measured. No real weights, GPU, server namespaces, production timeouts or production job distribution were exercised. Python tests cover text and protocol with doubles. The actual interpreter needs the pinned local files, Python 3.11+ for file hashing, vLLM 0.11 and working unprivileged user and network namespaces. Startup fails closed if unavailable.
* No admin rule change is needed for this pilot. Pilot selection uses the separate ordinary account list.
* The 387-item case covers a catalog pass and subsequent fresh rankings. A frozen cursor keeps its original positions. The UI gets no numeric grade, raw facts or opaque key. API reads current grades with a one-second statement timeout outside existing transaction timeouts. Writes use a separate background queue.
