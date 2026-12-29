# Job dates and elapsed age

## Progress

### Saved list order

2026-12-29 IST · Started clean on `task/posting-dates-age` at
`a192f708115b944b0eff1f29d6e585484b99e651`. Pushed tests first at
`a55b9f5364d2a53a73d9dcecc72a974e76f20636`.
[Web 52544608789](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52544608789)
failed four ordering assertions in 197 tests. The Worker returned raw-only
IDs 2 and 9001 ahead of ID 1, which had explicit legacy evidence. IDs 9001
and 1 shared the same clock down to the microsecond. The first page lost
a confirmed employer day and a discovery date.
[API 52544608773](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52544608773)
was cancelled by branch concurrency when the fix was pushed.

At `1ae85ab0b73f0b24e721dd195c7fa7855327cb20`, `queryJobs` computes one
key per matching row using the same timestamp and publication checks as
the label. Confirmed postings sort by descending UTC instant with the
original fraction. Remaining valid facts sort by descending calendar value,
so a day leads its month and a month leads its year. Missing or unusable
evidence sorts last. Ties still use descending numeric IDs and the existing
lexical fallback for preview IDs. Pagination returns the original objects.

The fixture sends a jobs 503 through `handleRequest` with successful session
and hidden-ID reads. A digest-checked file mixes ten-field and extended
rows. Tests check two pages and a detail side list. The original precision
tests now supply matching facts for their confirmed timestamps. Old files
retain their clocks but cannot establish publication on their own. A strict
catalog read still rejects malformed extended rows. This change cannot
recover evidence or jobs omitted from a bounded export.

[Web 52544851947](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52544851947)
passed on the fix. All 197 unit tests passed, including the Worker outage
test. Typecheck, build and private-output checks passed. The browser fixture
step had 89 passes and 253 skips. Production fallback had four passes and
the landing step had one.

[API 52544851975](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52544851975)
failed on the same fix. Of 376 tests, one failed with zero errors and zero
skips. `MatchingJobsIntegrationTest.meaningStaysWithinItsLimitsForTwentyThousandJobs`
failed in `measureCombinedPages` at line 3577 against the +40 ms limit.
Actions reported the following measurements.

```text
SCORING 2 For you 20000 ms off [843, 810, 804, 1009, 879, 869] on [878, 859, 902, 881, 900, 877] extra 55
org.opentest4j.AssertionFailedError: extra 55 ms ==> expected: <true> but was: <false>
```

The connected browser, catalog refresh, jobs-only outage and stopped-API
steps were skipped. No workflow or job was rerun for the saved-order work.
No API or timing threshold changed. Only Actions ran tests and builds.
Pushed with `git push origin HEAD:refs/heads/task/posting-dates-age`.
Used `gh run list`, `gh run view`, Actions job results via `gh api` and
the following watches. The final docs-only push is outside both task
workflows' path filters.

```sh
gh run watch 52544608789 --interval 10 --exit-status
gh run watch 52544851947 --interval 30 --exit-status
gh run watch 52544851975 --interval 90 --exit-status
```

### Earlier display fix

2026-12-29 IST · Resumed at `99b6e147cee2984e49b15e3550ce39fcd90b5046`.
Web 52520477470 and API accounts 52520477481 passed on that base only.
Kept the interrupted browser changes and pushed the new tests before the fix.
[Web 52533709190](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52533709190)
at `b97eba10` reproduced three false labels on live and saved rows.
[Web 52534118901](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52534118901)
at `69832e35` also caught the false claim in server HTML before JavaScript.
The same raw clock appeared as **Posted 2026-12-15 · 14 days ago** beside
**Last checked 5 days ago**. Removed the inferred fact from the shared formatter.

[Web 52534279727](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52534279727)
passed at `6301ad5e76088633f57d97c223e3b544ec612759`. The 194 unit tests,
typecheck, build, private-output checks and browser steps passed. The Web
fixture run had 89 passes and 253 skips, including tests reserved for
connected jobs. The separate production fallback and landing steps passed
four and one respectively.

[API 52534279547, attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52534279547/attempts/1)
had one failure in 376 tests. The 20,000-job combined-page timing in
`MatchingJobsIntegrationTest.meaningStaysWithinItsLimitsForTwentyThousandJobs`
measured +55 ms (923 minus 868 ms, limit +40 ms). The connected browser
steps did not run on this attempt. Used `gh run rerun 52534279547 --failed`
on the same commit without changing the API or its thresholds.

[API 52534279547, attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52534279547/attempts/2)
passed on the same `6301ad5e` SHA. All 376 JUnit tests passed. The same
timing measured +21 ms (689 minus 668 ms). This shows variation between
runs and does not establish a performance improvement. Connected Worker
checks passed (278), as did the production connected suite (232), tracker,
catalog refresh, jobs-only outage and stopped-API checks. The final report
commit changes documentation only and does not trigger the Web or API
task workflows.

### Earlier work

2026-12-29 IST · Started from `20165cf52b091785cb65d8ef29a0f73ee1629ad0`
on `task/posting-dates-age`. Tests first. Run the existing Web and API task
workflows by pushing the web changes. The Web preview artifact contains
the publication gallery. Only repository fixtures are used.

[c2c54cd7, Web 52519914818](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52519914818)
failed at all six intended age assertions. [API 52519915066](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52519915066)
was superseded. [db61b5aa, Web 52520312918](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52520312918)
passed the unit tests, then typecheck rejected two element appends in
`publication.ts`. Switched those to `appendChild` for compatibility with
the shared Worker and DOM declarations.

## Display contract and mixed releases

Keep the job and its original valid `postedAt` when an older response or a
ten-field v1 saved row omits `publication`. The formatter now shows **Date
unavailable** without an age. A timestamp could record an edit, and these
readers cannot recover its origin. A supplied, valid `legacy.posted_at` fact
with unknown precision still uses its matching India day. At 18:30 UTC on
December 14 that day is December 15. On December 29 the age is 14 days.

The existing validators still reject edits and contradictions. A malformed
extended saved row still fails strict catalog validation. A tracker can carry
a valid display fact without the compatibility field. Original discovery,
rough ages, lower bounds and literal periods keep their own wording. Closure,
retention, last check and saved-copy age are independent of publication.

Follow SPEC §4 for migration 048 and reader permissions, then LJ-14 for the
API, Worker and writer sequence. The updated reader already requests version
2 in the v1 envelope. Older APIs and old saved exports may have no evidence
until a compatible read or the next successful export. The site cannot
distinguish a genuine posting from an edit in those rows. Old Workers and
already loaded pages can still display the previous inference. The earlier display fix
does not update them, repair data or change ordering, matching, filters,
eligibility, permissions or requests. Without JavaScript the server supplies
the age at render time. A new page load is needed to update it. Ranked and
tracker views and pending panels require JavaScript.

## Verification and gallery

Pushed with `git push origin HEAD:refs/heads/task/posting-dates-age`. Used
`gh run list`, `gh run view` and the Actions jobs and artifacts API. Watched
`gh run watch 52533709190`, `gh run watch 52534118901`,
`gh run watch 52534279727` and `gh run watch 52534279547` with
`--exit-status` and polling intervals of 15, 10, 20 and 90 seconds respectively. Web changes trigger both task workflows. The two
test-only API runs 52533709194 and 52534118819 were superseded. No local
builds, test runs, external jobs or deployed environments were used.

Download the [Web preview artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52534279727/artifacts/18151106171)
and extract it with its directory structure intact. Open
`test-results/publication-publication-gallery-{light,dark}-{desktop-1280,mobile-360}/index.html`
for the desired theme and viewport. Actions lists expiry on 2027-01-05.

The HTTP fixture compares live and v1 outage HTML from the Worker before
scripts run. Chromium also reads rendered lists, direct opens and standalone
pages with JavaScript disabled. The interactive fixture uses Los Angeles
browser time and a fixed India day. It checks midnight, returning to a tab,
a detached list, a restored tracker entry and a panel resolving after the
date changed. The saved list and its panel advance without a request.

For each layout and theme the gallery pairs 17 cases with 16 surfaces.
These include All jobs, For you, outage and tracker cards, tracker detail,
direct and standalone details with and without the saved copy, a detail
without a side list, and pending and mounted panels from each of the three
job lists. Compare case 3 (explicit legacy), 11 (missing) and 17 (raw clock
only on job responses). The tracker receives display facts only. The missing
cases also show closure and retention text. Each index links to the original
screenshots. The preview artifact has seven-day retention.

Inspected the uploaded archive. Each of the four indexes linked to 272 distinct
nonempty PNGs, 1,088 in total. The browser tests checked accessible card names,
detail terms and values, date wrapping, the text bounds and hidden ancestors.
Visually sampled six captures spanning both themes and layouts. The raw-only
card showed **Date unavailable** above **Last checked 5 days ago**. The explicit
legacy date in the standalone outage detail, the rounded lower bound in the
ranked pending and saved mounted panels, and both closed tracker views were
readable. These are Chromium fixtures, without a physical device or screen
reader pass.
