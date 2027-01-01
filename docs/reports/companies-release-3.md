# Companies release 3 · 2027-01-02

## Progress
Merged readers 44a0c473 into 6f4ee232 and kept both traceability entries.
Tests first at 5969f5476b5e33092306393ce5e92679cb15f463, Actions 53206536230,
crawler / other (164765434696). TestTenantCooldown reproduced a RippleHire
sibling blocked by HTTP 503. TestRobotsPageEvidence saw zero jobs on Home HTML.
TestRobotsOutageRestart and TestRobotsTransportDiagnostics also failed as expected.
Run 53207210685 at 76575e7e, crawler / build (164767676472), caught a missing
strings import in client.go lines 366–367. Fixed after c0691e46.
Run 53207590363 at 9fd1e661, crawler / other (164768880162), caught a second
read after curl EOF (curl_test.go:283) and a 429 test expecting cooldown
instead of the stronger career host stop (robots_outage_test.go:125).

## Behaviour and scope
- Freshteam, Recruitee, Teamtailor, Kula, Radancy, restricted Zoho routes and
  career pages can read jobs after ordinary HTML. Robots redirects may reach a
  public policy host within five hops. Job redirect limits stay in place.
  Missing 4xx and malformed rules still allow access. Path bans, sign-in gates,
  ambiguous script pages, bot checks and robots 403/429 still stop access.
- All readers using the crawl late pass get one more lookup after network
  errors or 5xx. Existing first-pass 503 retries and wait caps remain.
  A second outage uses the origin's stored rules and delay through 72 hours
  from the first error, even if already stale. With no record, no directory
  or a longer outage, proceed without rules for that run. Success resets
  the clock. Refusals always win, including on Workday redirects.
- RippleHire, Oracle, Keka and Zoho Recruit tenants on separate hosts can
  continue after a sibling's 5xx without Retry-After. Shared hosts still
  pause together. Family pacing, 429 and Retry-After holds, stricter Workday
  and Eightfold cooldowns, Workday page limits and intake holds remain.
  These are code paths, not measured employer recoveries.

## Verification
GitHub Actions runs the crawler race suites, lint, samples and build on push.
Use `gh run watch <run-id> --interval 60 --exit-status` for the final result.
Local checks used gofmt and git diff --check. No employer probes, list changes
or deployment.
