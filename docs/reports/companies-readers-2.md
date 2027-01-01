# Six offline reader checks

## Progress

Base b67d91658c9f9ad5fedd60f1c85a63b9ae2c2a9e on task/companies-readers-2.
Compared with 5fb47228 first. At base, Freshteam code was unchanged and the newer date assertion was retained.
Offline evidence and synthetic regression cases only. No enrollment.
Tests d029e82b9bfd26e28637059a825933dce01c9c91 failed in
[53195960907, crawler / other, job 164731890493](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53195960907/job/164731890493).
TestFreshteamRequiresPublisherIdentity accepted empty, #here and ?source=other.
TestSmartXPublicRoutes and TestSmartXBoundaries returned invalid Freshteam host.
TestColruytPublicRoutes returned invalid zohorecruit board.

Code c9a9ea63de4d3ee38b10ab5939665cd62fcd2716 passed
[Actions 53196550444](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53196550444).
Verified seven successful check runs on the code SHA (other, crawl, store-1,
store-2, samples, lint and build for linux/amd64 and linux/arm64). The earlier
crawl and store-2 jobs were cancelled after the targeted failure was saved.
Final report-only update does not trigger crawler-task.yml.

## Access evidence

Only the six specified Dot rows (layout hints only), corresponding unclear-causes rows,
and the five batch-02 triples were consulted outside the repo. No matching Colruyt
cause row or saved custom-host response. No detail HTML or per-path HTTP trace.
The guarded client checks policy on path plus query before fetching. Its
robots_cache.go DisallowAll finding tests "/" alone. Each Freshteam tenant
returned robots 200 with that root flag. Successful lists and decisions establish
/jobs. Aggregate HTTP 200 counts include robots and list. Additional requests
are consistent with detail reads but cannot establish an individual allowed ID.
No challenge recorded in these five runs.

| Lead | Batch | Listed | no_description decisions | HTTP 200 | Finding |
|---|---|---:|---:|---:|---|
| L014 10times | 531 | 3 | 1 | 4 | partial, earlier missing JobPosting |
| L020 log9materials-talent | 533 | 21 | 13 | 20 | partial, earlier missing JobPosting |
| L025 payatu | 536 | 10 | 7 | 11 | partial, earlier identity mismatch |
| L159 SmartX tenant only | 546 | 14 | 7 | 16 | partial, earlier mismatch, separate host |
| L150 Vicharak | 565 | 0 | 0 | 2 | also one HTTP 307, board failed |

All four tenant decision sets have list links within the current slug grammar.
A decision URL is not proof of a request. The old error strings predate
18e2f1a9, which replaced the single-record requirement with selection of one
matching job. The current reader already compares origin and case-sensitive
ID independently of encoded canonical title. No evidence to repair a specific
tenant payload, accept malformed scripts or add DOM extraction.

Vicharak links already resolve through careerpage.resolve against the absolute
list URL. The links reader checks host and passes the absolute ApplyURL through
loadDetail to Fetch. In Go a refused redirect can report the relative Location
in the Get error. The 307 supports that explanation but the saved report lacks
hop headers. Keep the links reader's no-redirect policy. No Vicharak change.

Claude's 2027-01-02 02:01 IST observations cover /jobs on Payatu and the
SmartX custom host, /jobs/Careers and job pages on Colruyt, and / on Vicharak
with search=yes, ai-train=no, use=reference. No named refusal for this crawler
reported. No permission transferred from other hosts. Hold unknown routes,
skip forbidden ones. No API, feed, alternate tenant or closed cohort retries.

## Reader changes and limits

* Freshteam now opts into a JSON-LD parser mode requiring a publisher-supplied
  rooted URL path. Previously the generic fallback could give a missing,
  fragment-only or query-only reference the requested ID. The generic mode
  remains unchanged. Require one matching tenant and ID with nonblank plain
  text. Keep the validated list Apply link, places, date merging and partial
  handling. Updated the synthetic crawl cache fixture to identify its job.
  This closes a false acceptance. It does not establish the cause of any of
  the three old failures. URL-less records may now cause additional partials.
* Only jobs.smartxtech.co can use the custom Freshteam branch. No additional
  pages beyond /jobs (mark partial if next exists). Require linked same-host
  /jobs/ID/slug. No query stripping on this host. No redirects.
* Only careers.in.colruytgroup.com can use the custom Zoho branch. Default
  or explicit Careers, numeric IDs and the existing hidden list and detail
  payloads. Keep adjacent separators for AS400---RPGLE-Developer. Both
  detail and Apply use ?source=CareerSite. Reject mismatched Apply before
  requesting. Both custom readers use the career challenge and no-redirect
  guard including robots. No shared transport modifications.
* Synthetic cases model vendor templates. Neither custom template has been
  captured here. Colruyt title-to-slug mapping beyond the supplied example
  is an assumption. Claude should verify current robots for each actual URL,
  signed-out markup and ID, title, place, date and Apply parity on the server
  before considering admission. Verify partial counts, blank text and script
  diagnostics for the three tenants. Check the Vicharak 307 Location without
  following unreviewed hops. Stop on refusals or challenges. Review rules
  version and reread effects separately before rollout. No live checks,
  version changes, migration, seed change or release in this task.

## Verification

Push changes under crawler/ on the task branch to run the GitHub Actions
crawler workflow. The reader tests run in crawler / other with
`go test -timeout=25m -race $(cat "$RUNNER_TEMP/packages")`. No local builds,
tests, browser, database or server work. Used git fetch, rev-parse, diff,
log, show, status, ls-remote, commit and push, read-only file searches and
CSV/JSON summaries, gh run list and the following checks.

```
git diff --stat 5fb47228 b67d9165 -- crawler/internal/platform/freshteam
git diff --cached --check
gh run watch 53195960907 --interval 60 --exit-status
gh run view 53195960907 --json headSha,jobs
gh api repos/yashkumarvaibhav/naukri247/actions/jobs/164731890493/logs
gh run watch 53196550444 --interval 60 --exit-status
gh run view 53196550444 --json headSha,jobs
gh api repos/yashkumarvaibhav/naukri247/commits/c9a9ea63de4d3ee38b10ab5939665cd62fcd2716/check-runs
git diff --check b67d9165 HEAD
```
