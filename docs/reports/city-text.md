# City evidence from the posting · 2026-12-31

## Progress

Branch `task/city-text` starts at `19ef7368`. Synthetic tests came first in
`26c26cd1`. The parser, canonical writes, stored-job pass and counters follow.
Final push checks are tracked by SHA in the handoff. No live reads, production writes,
reruns, PR, merge or release.

## Manual review

I read the public development file read-only. I grouped title endings and lines by
their wording, inspected values on following lines and surrounding headings, and
assigned one outcome per row. The initial search found 293 likely titles, 260 rows
with possible field lines and 118 in both. A second pass included less common
suffixes and map-pin labels. The table counts jobs once even for a multi-city list.
Line numbers below are one-based in the supplied file.

| Decision | Jobs |
|---|---:|
| Take text, including agreement with title | 142 |
| Take title | 163 |
| Take neither | 867 |
| Total | 1,172 |

| Primary reason to leave out | Jobs |
|---|---:|
| No qualifying field or isolated title in the review | 728 |
| Source already suggests a city or office, defer to the source pass | 21 |
| Remote, virtual or mixed remote wording | 31 |
| Disagreement across openings or between field and title | 2 |
| Ambiguous title context, misspelling or trailing non-place text | 13 |
| Experience range occupying the location field | 10 |
| Remaining country/state-only, empty, form, office, preference or unresolved fields | 62 |

I found no definite foreign job label among these candidates. The two disagreements
are lines 494 and 744. The first contains several descriptions. A protective section
boundary can suppress the fields before comparison. These are manual review decisions.
The file lacks structured country, eligibility and per-source city arrays. It stayed
outside Git and Actions, so these are neither a binary replay nor a measured live yield.
The 98% precision target needs independently adjudicated results on unseen employers.

### Review index

**Text**  9–10, 50, 55, 69–70, 76, 84, 156, 194, 197, 202, 207, 213, 219, 221–222, 230, 245, 275, 292, 295–296, 298, 301–302, 305–306, 310–313, 315–322, 326–333, 338, 341, 343–344, 359, 369–370, 372, 385, 392–396, 398, 412–414, 416–418, 420, 422–424, 426–430, 433–436, 439–444, 450, 459, 512–513, 633, 643, 652, 695, 700–705, 707, 709–710, 723–726, 739–742, 745, 747–748, 750–751, 759–760, 762–763, 767, 769, 778, 795, 798, 865, 902, 911–918, 920–921, 966, 1012, 1136.

**Title**  54, 60, 78, 82, 85–86, 88, 90, 108, 112–113, 204, 246, 265–267, 269, 278, 282, 290–291, 293, 314, 324, 335–336, 339, 342, 345–347, 349–355, 357, 361, 363–365, 368, 371, 373, 375–380, 382–384, 387, 390, 397, 405–407, 409–411, 415, 419, 421, 425, 432, 437, 445–447, 449, 451–452, 454–458, 461, 628, 678, 693–694, 696, 698–699, 715–722, 729, 732–734, 736–737, 752, 755, 758, 764–766, 768, 770–771, 773–774, 777, 779–792, 794, 797, 801, 808–811, 816–820, 822, 824–827, 830–832, 835–838, 840–841, 849, 851–852, 854, 861–862, 864, 1170.

### Ten deliberate omissions

1. A country-only location has no city.
2. A remote role with a preferred city gives no required worksite.
3. An Indian and foreign city together leave the assignment unresolved.
4. Two distinct workplace fields disagree.
5. A city appears only in the company facts.
6. A client address gives no employee base.
7. A title names a project or team after a city.
8. A surname or ordinary word resembles a place.
9. A page includes a second opening.
10. A city is part of a university name.

## How it works and what must run once

The store runs the parser after crawl acceptance, on canonical inserts and changes.
The source hash, source locations, geography checks, folded-job comparisons and
stored scope decisions exclude inferences. Search IDs and canonical city names
change together. A later source city replaces inferred names, including on a
presence-only enterprise update. A new source can still contribute its own cities
through the existing union. The normal board log counts foreign and conflicting
decisions on actual evaluations. The parser scans up to 200,000 bytes and abstains
on larger input. An unrecognized value blocks title fallback. Short forms apply
only to complete place components.

RulesVersion stays at 9. No change to list eligibility, rejection marks or detail
selection needs an ETag reset. A new binary alone leaves unchanged rows alone.
After release, the operator can preview with `naukri247 backfill-cities`, then run
`naukri247 backfill-cities --apply` once. Each batch covers at most 100 published
cityless rows. The command uses the current stored title and compressed description,
including accepted India-employer unknowns, without a board read. A title can
suffice with an empty body. It skips remote work and known source cities. Raw
labels now recognized as cities or pointing to other scope are deferred to normal
source processing. No legacy source evidence is fabricated. Previously populated
rows can lack the new key until rewritten. Missing or ambiguous archived text
needs better evidence on a later observation. The command was tested only with
synthetic database fixtures in Actions.

## Verification

Used `git diff --check`, `git push origin task/city-text`, `gh run list --branch task/city-text`,
`gh run view <numeric-id> --json jobs` and the GitHub job logs. All builds, lint and
test execution belong to Actions. The existing samples job runs
`TestLabeledBenchmark/city_cost` with 2,000 synthetic descriptions of roughly
8 KiB each. It times the added parser alone, excluding database and network I/O.

On `ad18430277a5ef4d3792319f669cc03725f54fab`, run
[52949451949](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52949451949)
was superseded. Job [163935285652](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52949451949/job/163935285652)
logged a timing assertion at 18.065292 ms/job with the race detector.
The same SHA measured 299.793 µs/job in samples job 163935285621. Commit
`4ec81e5b` confines the timing assertion to the verbose sample benchmark.
Correctness remains covered by the race suite. Job 163935285508 passed both
storage and backfill tests before cancellation.

On `4514732dbc4495a3d95fe5bf922543d9c722f2c4`, [crawler 52950200062, store-2 job 163937822386](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52950200062/job/163937822386)
failed `TestPresenceCityPreservesPublication` at `location_crawl_test.go:216`.
An existing remote row gained a details key on a source-only city repair.
Keep remote evidence in the existing source array and avoid the new details key
for remote rows. The original assertion is unchanged. All four new storage tests
passed, and samples job 163937822235 measured 107.385 µs/job.
