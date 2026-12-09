# Release K fix — All jobs score after a Profile save

Progress: root cause is fixed on `task/release-k-fix`. No deploy, no push to main, nothing on Mudit's server.

## Root cause

A Profile save in the jobs workspace tells this tab to refresh All jobs, then posts `saved` on `naukri247-profile` so other tabs refresh too. That post uses a second `BroadcastChannel`, so this same tab receives it and refreshes again. The second `updateResults` aborts the first fragment request.

`MatchingJobs.browseMatches` has one browse-score worker and no queue. The aborted request still occupies that worker until its read finishes. The replacement request then gets no scores and the Worker renders the Platform Engineer card without `.match-score`. Closing the profile panel does not start another refresh, so the chip never appears. The 5s assertion is waiting on a page that has already settled.

This shows up on the combined tree because migration 029's `jobs.published_jobs` (publication holds and the last-checked lateral) now reads migration 032's `jobs.published_jobs_facts` (moderation, apply-link override, and quarantine). That read keeps the first score worker busy long enough to overlap the second request. Each parent was fast enough that the overlap did not lose the chip: admin suite `eae6f10` and catalog relevance `f986aad`.

The mobile failure on main `ad05b14` (api run 48362993985, job 148514323360) left a settled All jobs list: "Showing 1–1 of 1", the Platform Engineer card, no `.match-score`, and no "outside your search" note. The profile panel was already closed. The same test passed on desktop in that run in 1.4s; the mobile failure was 5.7s, the assertion timeout. The uploaded artifact has the Playwright error snapshot, not a network trace. The API log stays on the runner and is not in the artifact.

## Fix

`web/src/for-you.ts` treats the same-tab `saved` post as the echo of the event it just handled. Another tab's `saved` still refreshes. The 200ms score budget, the single worker, and the test timeout are unchanged.

`web/browser/for-you.spec.ts` records results-fragment requests around the Profile save and expects exactly one, for `q=Platform Engineer`. The old client sends two, so this fails even when the second response happens to include a score.

## CI

Product commit `aaa67e2f3054450a2bce033b81b20f10559693ef`.

- API workflow, connected Worker step included: [run 48374256526](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48374256526), attempt 1 success, rerun attempt 2 success. Same head SHA both times.
- Web workflow: [run 48374256503](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48374256503), success. Crawler and ops paths were not changed.
