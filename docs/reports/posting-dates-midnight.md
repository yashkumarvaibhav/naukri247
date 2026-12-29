# LJ-11 connected confirmation ages · 2026-12-30

## Progress

- Started at `7cb23cc21dabb72da4a3ffae06eb5f3427b58ae0` on `task/posting-dates-midnight`.
- Wrote browser regressions first in `d740afe1`. Added seed evidence in `09faf2d9`.
  Pushed the two commits together. No standalone red run.
- `09faf2d935a6fe231e8b6d984a95249a919ad240` passed
  [API 52592170329](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52592170329)
  and [web 52592170299](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52592170299).
  Connected development had 278 passes and 64 skips. Production had 232 passes
  and 12 skips. All API workflow steps passed.
- `85951607444e03cb2223f1f399bc4305c1e217eb` adds the deterministic card and
  detail replay and both themes on each For you read.
  [Web 52596891969](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52596891969)
  passed typechecking, 197 unit tests, 89 standalone browser checks (253 skipped),
  four fallback checks and one performance check. Both web runs skipped the
  branch-specific landing-before and landing-v2-gallery jobs.
- [API 52596891949](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52596891949/job/162752483658)
  passed every workflow step on the same revision. Java reported 377 passes,
  zero skipped. Cold homepage passed 1 and tracker passed 14. The development
  connected suite passed 278 and skipped 64. Production passed 232 and skipped 12
  despite its step name. Both target cases ran on both projects in each suite.
  Admin gallery passed 1, the two jobs-down suites each passed 10 and skipped 2.
  The remaining session and stopped-API groups passed 1, 1, 4 and 6. Catalog
  refresh, artifact uploads and Java formatting all succeeded.

## Logged boundary

Job 162752483658 recorded setup at `2026-12-29T19:36:51.255290Z`.
Each of the four project and Worker combinations logged the following pair
after checking both themes. The instants are one millisecond apart.

| Job | Source UTC | 2026-12-30 23:59:59.999 IST | 2026-12-31 00:00:00.000 IST |
|---|---|---|---|
| 9001 | 2026-12-27T18:30:00Z | 2, no note | 3, no note |
| 9002 | 2026-12-25T18:30:00Z | Last checked 4 days ago | Last checked 5 days ago |
| 9027 | 2026-12-21T18:30:00Z | 8, excluded | 9, excluded |

The ages for 9027 come from the seed. Exclusion uses real API results on both
browser reads. There was no forced database day change. All jobs uses 360 and
1440 px for captures. The ranked test uses the 360 and 1280 px project defaults.

## Incident

[API run 52583243464](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52583243464/job/162705362062)
seeded before 18:30 UTC on December 29. The production connected step started after
18:30 UTC. Both projects failed at the All jobs card and For you note for job 9002.
Each expected “Last checked 4 days ago” and received “Last checked 5 days ago”.
The card failure prevented the subsequent detail assertion. The original log
did not record the source timestamps. The failures fit LJ-11 calendar aging.
The admin gallery, catalog refresh and outage, stopped API and final formatting
checks were skipped.

## Evidence and reproduction

Push the browser and fixture changes together to the task branch. The API workflow
runs JobSeed against the synthetic browser database. PostgreSQL returns the seed
statement's transaction time and actual last_seen_at values for 9001, 9002 and
9027. JobSeed writes only those four timestamps to `api/target/confirmation-seed.json`.
The connected tests read that file from the web working directory. No additional
database access, HTTP endpoint or production label calculation supplies expectations.

The fixture compares calendar dates in Asia/Kolkata. At setup and one millisecond
before the following midnight the ages must be 2, 4 and 8. At midnight they must
be 3, 5 and 9. For you reads both themes at each fixed browser time, verifies
both returned timestamps against the seed, requires the exact four then five day
strings and retains the fresh, hidden and count checks. All jobs and standalone
detail use the Worker's own clock. The tests use each document response's HTTP Date independently,
falling back to its commit time if absent. Both themes, both widths, signed-out previews and signed-in
visibility checks remain in place.

The fixed-time comparison also feeds the same connected matching rows into the
card and panel renderers. The test sets Date.now only for that synchronous render,
restores it in finally and checks the resulting HTML in Chromium. No requests
are intercepted for the replay. This exercises the renderers separately from
the normal Worker navigations. The actual PostgreSQL and Worker clocks run freely.
A real midnight between server rendering and response dating can still fall
on opposite sides of a document read.

## Commands and scope

Used `gh run view 52583243464` and the Actions job log for 162705362062.
Pushed with `git push origin HEAD:task/posting-dates-midnight`. Watched with
`gh run watch 52592170329 --interval 30 --exit-status`,
`gh run watch 52592170299 --interval 30 --exit-status`,
`gh run watch 52596891949 --interval 45 --exit-status` and
`gh run watch 52596891969 --interval 45 --exit-status`.
Checked step conclusions with `gh run view` and counts with
`gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<id>/logs`.
Only Actions built or tested the changes. No reruns. Documentation-only pushes
do not select the task API or web workflows.
