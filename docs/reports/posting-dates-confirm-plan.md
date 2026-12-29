# Ordinary date search and source confirmation

## Progress

Started on `task/posting-dates-confirm-plan` from `d9387efb4d6285f01716f9c38035ca650cadc770`.
First change pins the existing 040 semantics in `ordinaryConfirmationParity`.
The fixture rolls back. It tests both sides of backfill, both IST midnights
and one microsecond earlier, null and missing sources, two qualifying sources,
a newer stale source, mixed and fully quarantined boards, moderation, unsure
tech, a hold and the matching-only application deadline.

## Regression

[API 52561422785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52561422785)
failed `meaningStaysWithinItsLimitsForTwentyThousandJobs` (extra 41 ms).
Artifact 18162112813 recorded ordinary [4171, 4205, 4231, 4201] ms,
median 4203, and ready [1782, 1387, 1307, 1381] ms, median 1384.
Ordinary candidate execution took 2803.681 ms. The 040 lateral lookup scanned
17 boards 100001 times. The independent 048 confirmation scanned them once.
