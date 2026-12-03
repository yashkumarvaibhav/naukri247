# 02f Workday politeness and stale seeds

2026-12-03 · `task/02f-workday-politeness` · D-087

## Progress

- Workday list, detail and robots requests now share one HTTP slot and one request-start gap across
  the family. Robots policies persist across invocations. The summary records every failed board.
- The public-source review confirmed an Ashby replacement for Thoughtworks, preserved seven
  responsive Ashby boards, and retired three legacy rows. No schema migration is required.
- Build and test evidence is in GitHub Actions. Use the exact-SHA command below. Timing and
  recovery on the scheduled helper are still to be measured by the orchestrator.

## Implementation

The 2026-12-03 05:30 IST receipt shows 45 boards OK, 40 HTTP 304 and 53 failures. It records 44
Workday robots 429 responses and 69 Workday 429 responses across all request paths. The source is
`../logs/evidence-crawl-failures-2026-12-03/summary.txt` in the orchestration workspace.

The HTTP transport holds the Workday family slot until response close, including each redirect hop.
`WORKDAY_MIN_GAP_MILLIS` defaults to 1000 and the CLI clamps smaller values to 1000. The global
and ordinary per-host limits still apply. Workday waits for its family slot before taking a global
slot. One Workday board worker runs alongside the other platform workers. Wire timeouts start
when the request can be sent. The existing user agent is sent on every request.

HTTP 429 and 503 receive up to three retries. The wait is the greater of the exponential backoff
(1, 2, 4 seconds for the retries) and the server's `Retry-After` seconds or date. A wait above
`RETRY_AFTER_MAX_SECONDS` (120 by default) aborts the retry. Workday applies the cooldown to other
tenants too, including when the last attempt is exhausted. A tenant declined during another tenant's
over-cap cooldown gets `workday_cooldown` in the failure list. A jobs 403 stops the board.
Robots requests may retry robots only. Jobs require a usable robots result.

Each scheme and host, including its port when present, has its own robots policy. Concurrent
callers share one refresh. Reusable records are written atomically and expire no later than 24 h
after fetch, with shorter freshness from `Cache-Control` or `Age`. After expiry a fresh policy is
required. A cache write failure appears in the robots finding and the current run uses its
in-memory policy. A failed refresh blocks jobs for that origin and writes no reusable policy.
[RFC 9309 §2.4](https://www.rfc-editor.org/rfc/rfc9309.html#section-2.4)

Stdout prints a `failed` row per failed board. The optional report JSON includes `Failures`, with
`Company`, `Platform`, `Board` and `Reason`. Workday failures identify tenant and site. Examples
include `robots_429`, `robots_503`, `robots_timeout`, `http_401`, `http_404`, `http_410`,
`http_429`, `http_503` and `timeout`. Existing successful partial observations continue to use the
truncation counter. Failed or unfinished observations cannot advance job expiry.

## Timing against the five-hour limit

The committed 02a host receipt contains 6,912 HTTP attempts on 52 Workday hosts, including robots,
list pages, detail calls and retries. At a 1 s mean interval that request volume takes about
**1 h 55 min**. At 1.5 s it takes **2 h 53 min**, and at 2 s it takes **3 h 50 min**, leaving about
55 min before the crawler's 4 h 45 min deadline. These are throughput estimates. Slow responses,
connection setup, backoff, changed job volume and database work affect elapsed time. The other
platforms run concurrently. A warm cache can remove up to 52 Workday robots fetches at this host
count. [02a host receipt](../../data/research/02a/live-host-results.csv)

The CLI stops scheduling requests at 4 h 45 min and cancels outstanding work. It records every
unfinished board as `timeout` and returns a failing exit status after writing the report. This
reserves 15 min before cron's outer timeout. The three cron slots start from different thirds of
the Workday list, so persistently slow runs give each cohort an early slot. The same seed list
remains eligible at every scheduled run.

## Seed review

Three legacy rows now have an `inactive_reason`. This skips them in both crawl and seed verification.
The resulting seed contains 136 active rows and three inactive rows. Existing database postings
from inactive seeds may still be present until their lifecycle is resolved through another source.

- **Thoughtworks.** The Greenhouse-hosted board and its public jobs endpoint both returned 404.
  It was the only hosted-board 404 in the 57 current Greenhouse seed URLs checked. Thoughtworks'
  own India posting embeds `jobs.ashbyhq.com/thoughtworks/embed`. The supported posting API for
  that token returned HTTP 200 and 35 postings. The Greenhouse row is inactive and the Ashby row
  is active. [Employer posting](https://www.thoughtworks.com/en-in/careers/jobs/62de561f-b140-49df-97ff-33c488077598) ·
  [Old board API](https://boards-api.greenhouse.io/v1/boards/thoughtworks/jobs) ·
  [Public Ashby board](https://jobs.ashbyhq.com/thoughtworks)
- **Adobe.** The scheduled 410 was associated with the legacy JSON-LD source. Adobe's official
  search results send applicants to the existing `adobe/external_experienced` Workday board.
  That seed remains active. [Adobe job search](https://careers.adobe.com/us/en/search-results) ·
  [Workday board](https://adobe.wd5.myworkdayjobs.com/external_experienced)
- **Teradata.** The official careers page links to the jobs portal, whose HTML loads GR8 People
  assets and exposes no `JobPosting` JSON-LD on the checked listing page. GR8 People is outside
  the supported connector set. The old JSON-LD seed is inactive with the observed 404 as its reason.
  [Teradata careers](https://www.teradata.com/about-us/careers) ·
  [Engineering listings](https://careers.teradata.com/jobs?page=1&jobCategory=3)

The scheduled receipt aggregates Ashby HTTP statuses by host. The seven seeded posting endpoints
each returned HTTP 200 during single-request public verification using the same user agent and
documented endpoint. Ashby's robots endpoint itself returned HTTP 401. The archived 02a run records
seven successful boards alongside five host-level 401 responses. The prior code could fetch
robots concurrently before caching a result, so the latest 401 aggregate alone cannot identify
seven posting failures. All seven current boards remain active. The helper's next scheduled
report will distinguish a posting `http_401` from a no-rules robots 401.
[Ashby posting API](https://developers.ashbyhq.com/docs/public-job-posting-api) ·
[02a board receipt](../../data/research/02a/live-board-results.csv)

- **AiPrise** `aiprise` returned 19 postings. The employer page references this Ashby board.
  [AiPrise careers](https://www.aiprise.com/careers)
- **Atlan** `atlan` returned 8 postings. The first-party careers page has its own openings view.
  [Atlan careers](https://atlan.com/careers/) · [Atlan's public board](https://jobs.ashbyhq.com/atlan)
- **Avoca** `avoca` returned 11 postings. The employer careers page has Ashby job links.
  [Avoca careers](https://www.avoca.ai/careers?ashby_jid=6276d034-6c08-4d8b-8b1a-95a8c002c6dc) ·
  [Avoca's public board](https://jobs.ashbyhq.com/avoca)
- **Better** `better-mortgage` returned 2 postings. The employer page links to this board.
  [Better careers](https://better.com/about-us/careers) · [Better's public board](https://jobs.ashbyhq.com/better-mortgage)
- **kAIgentic** `kaigentic` returned 6 postings. The employer page links to this board.
  [kAIgentic careers](https://kaigentic.com/careers/) · [kAIgentic's public board](https://jobs.ashbyhq.com/kaigentic)
- **Meraki Labs** `Meraki-Labs` returned 9 postings. The employer careers page exposed no alternate
  supported board. Employer-published job pages are on the same Ashby token.
  [Meraki Labs careers](https://merakilabs.com/careers) · [Meraki Labs' public board](https://jobs.ashbyhq.com/Meraki-Labs)
- **Sarvam AI** `sarvam` returned 41 postings. The employer page links applications to this token.
  [Sarvam careers](https://www.sarvam.ai/careers)

## Operation and checks

The existing scheduled crawl can use its normal arguments. Set `ROBOTS_CACHE_DIR` to a stable
directory such as `$N247_HOME/out/robots-cache` if `N247_HOME` is unavailable in the cron environment
or the working directory varies. The cache contains public robots text. Add `--report PATH` to retain
the JSON summary if it is absent from the existing command.

GitHub Actions runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`,
`go test -race ./...`, the classifier and extraction gates, and both Linux architecture builds.
The API and web suites run at the same candidate SHA. Local commands were limited to Git,
source inspection and edits, `gofmt`, `git diff --check`, and public career-source verification
with the declared user agent. There was no local build or test suite, SSH, live database access,
deployment, or merge.

The task workflows filter pushes by changed paths. A temporary marker triggered the API and web
checks when it was removed on the report commit. The marker is absent from the delivered tree.
Retrieve the report commit's exact check results from the task branch.

```bash
gh run list --branch task/02f-workday-politeness --event push \
  --commit "$(git log -1 --format=%H -- docs/reports/02f-workday-politeness.md)" \
  --json headSha,workflowName,status,conclusion,url
```
