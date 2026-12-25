# Match judge · MA-15

## Progress

Design pushed first at f60b3b1 on task/match-judge. API, migrations, command, web and synthetic tests implemented. All three task workflows passed on code commit 325ff5b. No pull request, merge, live data or rollout.

## Design

Keep scoring 2 and its filters. At ranking, use answers for the current random key, job text version and judge version. Only a Strong result below 2 (tolerance 1e-9) moves to Good. Keep the percentage and the existing within-band comparison. Share this decision across lists, detail and the digest. Show the mock sentence only on moved jobs.

Build the four lines from registry values and bounded search fields only. Keep relocation in the identity because the training prompt has no relocation line. Keep the account mapping in app. Serialize key rotation and erase both jobs tables on rotation or deletion. Bound outstanding work to 60 per account, highest percentage first. Queue writes run separately from requests. Sweep active and opted-in accounts on catalog refresh. Persist a single two-hour digest deadline for missing answers after a recent run.

Use a single advisory-locked crawler with bounded batches and a durable daily count. Pass only facts and posting fields to a separate offline model over pipes. Validate pins at startup and reject malformed results. Consume a still-current request and write its answer atomically. Test with synthetic data and a fake process in Actions. Default off. Roll out to owner first and disable by restarting with the switch off.

## Data and execution

* The only source of output skill names is the profile registry. Look up the scorer’s canonical keys, skip unknowns and sort by Unicode code point. Use the supplied 31 role labels, the crawler’s exact city aliases and the validated work-mode vocabulary. The training names take precedence over different editor labels. Nationwide or no recognized city gives “any in India”. An upper bound alone starts at zero. Relocation changes the fingerprint but has no line in facts-1.
* The API reads grades for one keyed digest of these facts and relocation. Jobs holds a random UUID, a public job ID, two versions, the four lines and queue time. Answers replace the lines with a grade. A single background writer has space for 64 pending tasks. Under the user lock it checks both profile and default search revisions before replacing a key. The INSERT counts outstanding requests and excludes current answers at one database snapshot. Repeat visits work through any backlog. No queued task retains a profile or contact fields. Missing reads fall back to ordinary bands. A failed enqueue retries on a later rank.
* Every minute a separate worker checks the latest qualifying catalog timestamp. It walks accounts in groups of 32, one ranking at a time, using alert enrollment, last login or session last-seen within 30 days. It reuses the normal default, filters and 20,000-candidate limit. A private refresh marker prevents a restart from refilling the same pass twice. Normal visits can refill immediately.
* API migration V013 deletes old work on profile/default changes and account deletion, even with the switch off. The request goes first. A racing inference must delete that same row before inserting an answer. It either finishes before cleanup sees its answer or loses the row and cannot publish. The API can read request predicate columns but never the facts column. Crawler migration 041 reserves answer contents for API reads. The jobs table owner retains catalog reset rights, job ID reads and delete privileges required for PostgreSQL foreign-key cascades. The API cannot write grades or run state.
* The crawler holds session advisory lock (247, 41) and no transaction across inference. Only public posting fields and facts go down stdin. Private loopback is available to local vLLM components in an isolated Linux network namespace. The process receives no database configuration. Model and interpreter files are local, no prompts or answers are exchanged through files. Stderr is discarded. The only accepted replies are a matching startup version followed by bounded, numbered batches of finite grades in [0,3]. Missing, oversized, mistimed or malformed replies stop the run and leave that batch pending.
* Chosen limits are 180 seconds for startup, 60 seconds per 32 postings, 8 KiB per reply, 30 minutes per run and 10,000 committed answers per UTC day. The counter and the answers commit together. A successful empty poll records health without starting Python. Failed starts do not renew it. A digest with missing answers and health less than 24 hours old keeps its checkpoint and budget and releases its claim until two hours later. A new scan omits moved jobs and accepts missing grades as before. Existing owner exclusions and delivery limits still apply.
* The same test on band, key, text and version governs ranked positions, current cards, Browse and alert eligibility. The only new response field is an optional true flag. The client owns the exact sentence from the mock. No score, grade, account identifier or model detail is embedded in that sentence.

## Release and way back

1. Keep the switch off. Exclude judge requests and answers from public jobs dumps. Apply crawler migration 041 as the jobs owner outside an active crawl, then install the API so Flyway applies V013. Check the API isolation proof. Deploy compatible web assets. Earlier clients can ignore the optional field.
2. For a later operator-approved run, check GPU 0 capacity, user and network namespace support and the local vLLM 0.11 environment. Keep the source, caches and adapter under the authorised server directory. The pinned base is Qwen/Qwen3-8B-AWQ snapshot `4da05a8edb55c6046cce958586c33b61da07bb79`. All seven SHA-256 pins are in `crawler/tools/judge/model.py`. Do not fetch models during a run. Verify model startup with synthetic inputs before enabling real requests.
3. With MA-14 ready, set `NAUKRI247_JUDGE=owner` and the existing owner ID, then restart. From the installed crawler directory after sourcing the server environment, run `naukri247 match-judge --python PATH --adapter DIR` on a recurring schedule. Check queue counts, last run and current answer counts. AS-1b makes the configured owner admin-only. This setting limits processing to that ID, including a qualifying default sweep if a ready profile already exists. It cannot unlock job-seeker routes or opt the owner into alerts. Check grade boundaries, percentages, ordering and digests on synthetic ordinary accounts with `on` before considering a production rollout. A browser pilot for the configured owner would require a separate access decision. No scheduler or live switch changed here.
4. Stop scheduling the command, set `NAUKRI247_JUDGE=off` and restart the API. This drops in-memory lists. Existing delayed digests retain their due time. Keep both migrations for deletion support. To remove derived data, the API owner can delete app.judge_keys and app.judge_refresh with the worker stopped. Do this before any schema downgrade. Leave MA-14 as it was.

## Evidence

The supplied blind evaluation covered 30 new people and reported 63% to 96.5% good among Strong jobs, with 22 clearly wrong jobs falling to zero. The supplied GPU observation was about 40 seconds to start, 5–6 pairs per second and about 17 GB. Those figures are input evidence. This branch uses only invented fixtures and a fake process. It does not measure relevance or GPU performance.

The first API integration run at f7b13f5 exposed over-restrictive owner privileges on cascade delete and truncate. The migration was corrected before installation anywhere outside CI. Java formatting is taken from Actions' formatted-source artifact. The laptop was used for source edits, Git and Actions evidence only.

## Verification on 325ff5b6334450ffb89c3f7f3c3b9ded5dc514e8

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

Times above include synthetic setup and assertions. The 387-job test uses SQL stand-in answers, not model throughput. The prior web panel fixture omitted the toolbar needed for navigation. The final check renders the complete panel. The prior queue fixture needed real synthetic source links for all 387 postings. AS-1b returned 403 to the configured owner as designed. Tests now check that refusal, owner eligibility for internal work and ordinary authenticated HTTP behavior separately.

### Reproduction

* API Actions ran `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` with PostgreSQL 18. The Java tests use the same generated role credentials as the existing fixtures. The SQL privilege assertion is `psql "$CI_API_URL" -v ON_ERROR_STOP=1 -f ops/verify-api-role.sql`.
* Crawler Actions runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, the existing benchmark and extraction commands and both Linux builds from `crawler/`. The judge package invokes `python3 -B ../../tools/judge/parity_test.py` from its package directory. The tests use a standard-library tokenizer double for the supplied text, a separate 2,100-token cut case and a fake model over real pipes. No downloads of model weights or real inference.
* Web Actions runs `npm test` and `npm run test:browser` from `web/`, with separate production fallback and paint checks. The connected browser suites run in API Actions. Evidence came from `gh run list`, `gh run watch`, `gh run view`, `gh run download` and `gh api` for the job logs. Local edits included Go formatting and the Java source returned by CI.

### Limits and open decisions

* The caller's blind-test numbers were not re-measured. No real weights, GPU, server namespaces, production timeouts or production job distribution were exercised. Python tests cover text and protocol with doubles. The actual interpreter needs the pinned local files, Python 3.11+ for file hashing, vLLM 0.11 and working unprivileged user and network namespaces. Startup fails closed if unavailable.
* Owner mode deliberately does not override AS-1b. A personal owner browser pilot remains an access decision. No account or admin rules changed.
* The 387-item case covers a catalog pass and subsequent fresh rankings. A frozen cursor keeps its original positions. The UI gets no numeric grade, raw facts or opaque key. API reads current grades with a one-second statement timeout outside existing transaction timeouts. Writes use a separate background queue.
