# Ordinary date search and source confirmation

## Progress

Started on `task/posting-dates-confirm-plan` from `d9387efb4d6285f01716f9c38035ca650cadc770`.
First change pins the existing 040 semantics in `ordinaryConfirmationParity`.
The fixture rolls back. It tests both sides of backfill, both IST midnights
and one microsecond earlier, null and missing sources, two qualifying sources,
a newer stale source, mixed and fully quarantined boards, moderation, unsure
tech, a hold and the matching-only application deadline.

API 52565033735 passed the Java, role and connected checks. Step 50
failed on the line wrap in the moderation fixture. Applied the line wrap
from formatted artifact 18162033338 with the paired comparison. No rerun.

## Regression

[API 52561422785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52561422785)
failed `meaningStaysWithinItsLimitsForTwentyThousandJobs` (extra 41 ms).
Artifact 18162112813 recorded ordinary [4171, 4205, 4231, 4201] ms,
median 4203, and ready [1782, 1387, 1307, 1381] ms, median 1384.
Ordinary candidate execution took 2803.681 ms. The 040 lateral lookup scanned
17 boards 100001 times. The independent 048 confirmation scanned them once.

## Comparison design

The parity commit `cd0d8f7fd060c698ed185820f339474e6efaf8b2` ran
[API 52565033735](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52565033735).
[All 377 Java tests](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52565033735/artifacts/18164485711)
passed, including the new expectation test. The ordinary median was 2906 ms
([3039, 3043, 2772, 2773], sample SD 155.03), ready 900.5 ms
([1238, 930, 871, 837], SD 183.40). Ordinary SQL took 1861.617 ms
with the same 100001 board scans. The service median moved by 1297 ms
before the experiment. The regression is a reference point only.

`ConfirmationProbe` extracts the private candidates view from the repository's
040 SQL and substitutes a left join to a grouped maximum of qualifying stamps.
The original cutoff expression runs before the maximum. The marker gates
the join, so absent backfill gives null even when sources exist. Quarantine
is still a separate visibility decision. No changes to the 048 check, security
barriers, grants, ready projection, scoring or application SQL.

The small transaction checks the expected results against each lookup and
rolls back. The broad test runs the original measurements first. In the
disposable Actions database the fixture owner switches only the private view
body so ordinary requests still use the API login and real action filter.
These switches must be visible across connections. The fixture checks the
view identity, grants and denied API access, restores in close and compares
the installed definition. The ready median assertion and probe both run
under JUnit assertAll, so either failure still fails the test.

Read `publication-room.txt`, `publication-room-plans.txt`,
`publication-ordinary.txt`, `publication-confirmation.txt` and
`publication-keyed.txt` for the original series. The original one and twenty
ID plans read only 048. In `publication-probe.txt`, the candidate query uses
the captured ordinary SQL with the same user, cap plus one and transaction-local
join settings. The one-ID and twenty-ID range reads include both 040 and 048
with default planner settings. A separate twenty-ID lateral probe exercises
changing card keys in 040 alone. The extra public-view plan enables node
timers separately from the repeated samples. EXPLAIN times exclude Java
and must not be added to service times.

Both series alternate current/grouped, grouped/current, current/grouped,
grouped/current. Four first-page samples per lookup include fetching,
scoring and rendering cards in the service. The second page is checked
outside the timer. View changes and plan collection are outside the service
timer. The ordered comparison covers every candidate before scoring.
