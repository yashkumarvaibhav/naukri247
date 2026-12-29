# Ordinary matching and source confirmation

## Progress

2026-12-29 · Started clean on `task/posting-dates-broad-fix` at
`d9387efb4d6285f01716f9c38035ca650cadc770`. Regression checks first.
The original ready and ordinary measurements and gates precede the new plan pairs.

## Evidence at the start

API 52561422785 (artifact 18162112813) failed the separate 20k combined
scoring delta at +41 ms against +40. Ordinary 100k took 4171, 4205, 4231,
4201 ms (median 4203). Ready median was 1384 ms. The ordinary plan ran
in 2803.681 ms and scanned 17 boards 100001 times.

Comparison 52570323087 (artifact 18166246684) passed. The paired service
series for 040 and grouped were [3467,3475,3465,3411] and
[2604,2635,2648,2544] ms. Grouping globally reads all sources even for
a 20-ID range. The joined 040/048 range also had an independent repeated
048 scan in both versions. Keep that measurement separate from 040 alone.

## Regression design

Adapted the comparison fixture for pre/post-backfill IDs and exact stamps,
including IST boundaries, stale, missing and null sources, mixed quarantine,
holds, hidden and expired jobs. The disposable Actions fixture compares
040 with the installed private definition and restores it in close. Compare
broad, point, range and changing IDs on the same 100k jobs and again with
2048 additional boards and 98304 additional source rows. Check all positions
and public stamps. Plans go to `publication-comparison.txt` in the API artifact.
