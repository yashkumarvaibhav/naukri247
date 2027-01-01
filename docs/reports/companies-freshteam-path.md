# Freshteam reader repair

## Progress

Base origin/main 19e716f4ca32930b8869d5cfa1056cc72befc8b3.
Tests 356e63fbc21a7c771268381d6dc72f7c0411b603 failed in Actions
[53131353055, crawler / other, 164528362751](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53131353055/job/164528362751).
TestFreshteamCard28 and TestFreshteamPartialPages returned zero with
"invalid careers portal: malformed Freshteam job card". TestFreshteamNoUsableCards
got nil error for an empty list with no-jobs-found.

Code c2a4a8de79f9d6e10fcf9b05c478c1421c389e92 passed
[Actions 53131855501](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53131855501).
All seven check runs succeeded (other, crawl, store-1, store-2, samples, lint,
build including linux/amd64 and linux/arm64). Workflow action runtime
deprecation warnings were nonblocking.

## Behavior and limits

The slash after the existing 1–64 character ID remains mandatory. The slug
is optional. Detail JSON-LD still allows encoded titles. The validated card
route stays the request and apply URL. The reader skips unusable titled cards
and ORs page truncation into the board result. Every page must contribute a
usable card within the list envelope, even with an empty-state marker.
Origin, redirect, pagination, duplicate ID and detail matching checks remain
in place. The existing public list test covers the encoded canonical title.

Synthetic fixtures only. No live board verification or production changes.
This reader change **needs a new rules version** before rollout. Versioning,
fresh review and branch reread remain outside this task.

## Verification

Push the task branch with crawler changes to run crawler (task). The relevant
Actions command is `go test -timeout=25m -race $(cat "$RUNNER_TEMP/packages")`
in crawler / other. No local builds or tests. Used git diff --check,
gh run list, gh run view and the Actions job logs API for diagnostics,
then the commit check-runs API for final verification. Watch commands used

```
gh run watch 53131353055 --interval 60 --exit-status
gh run watch 53131855501 --interval 60 --exit-status
```
