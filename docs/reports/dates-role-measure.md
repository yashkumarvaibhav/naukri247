# MA-13 role timing and MA-9 ordinary search

## MA-9 ordinary search fallback

Follow-up from `bfc79cf974277a5a9e01be4765f0904e8821272d`. The owner approved
a 3,600 ms base for the two ordinary search checks when
`NAUKRI247_READY_MATCHING` is off. Both compare the four-page median
strictly below the base times the existing machine factor. The active ready
path retains its separate ≤2,000 ms and <3,000 ms checks before scaling.
No change to the 20k budget, MA-13 or migration 048.

The ten API job logs below cover the candidate and its successors through
`bfc79cf9`. Times are medians in ms for 100,000 candidates. Ordinary uses
17 boards and mixed uses 2,065. Each column has its own measured factor,
rounded here to six decimals. Misses refer only to these two checks at the
former 3,000 ms base.

| API job link | SHA | Ordinary ms | Factor | Mixed ms | Factor | Missed |
|---|---|---:|---:|---:|---:|---|
| [52658674185](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52658674185/job/162961378326) | `2a2138cd` | 3086.5 | 1.0 | 3327 | 1.0 | Both |
| [52660247559](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52660247559/job/162966490215) | `a803e32c` | 3137 | 1.279020 | 3434 | 1.278864 | Neither |
| [52668540671](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52668540671/job/162993887042) | `8d74c76f` | 2562 | 1.0 | 2688.5 | 1.0 | Neither |
| [52669855018](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52669855018/job/162998222207) | `83675f09` | 2859 | 1.023448 | 3034 | 1.027523 | Neither |
| [52672521139](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163006959786) | `d915112c` | 2991 | 1.168780 | 3210.5 | 1.154439 | Neither |
| [52675094152](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/job/163015383541) | `0a564b6d` | 2938.5 | 1.155799 | 3203 | 1.147581 | Neither |
| [52677637755](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52677637755/job/163023746205) | `c0e903b0` | 3018.5 | 1.174401 | 3206.5 | 1.160410 | Neither |
| [52704888975](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52704888975/job/163112857999) | `c2aa406e` | 3041 | 1.195373 | 3304.5 | 1.183687 | Neither |
| [52776370901](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52776370901/job/163353817006) | `6d11dfd4` | 1810 | 1.0 | 1916 | 1.0 | Neither |
| [52778375885](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778375885/job/163362018950) | `bfc79cf9` | 2909.5 | 1.011260 | 3133.5 | 1.0 | Mixed |

Mixed medians ranged from 1,916 to 3,434 ms. Two runs missed at factor
1.0. The first was a [calibration run](posting-dates-candidate.md#calibration)
that used its measured reference as normal before the fixed baseline was
enabled. The other used today's baseline. All ten observed medians for
each layout fall below 3,600 ms even before scaling.

At `bfc79cf9`, API 52778375885 core 163362018950 failed only
`MatchingJobsIntegrationTest.broadReadyPublicationBudget` in 389 tests.
Mixed samples were 3128, 3158, 3139 and 3109 ms. The median of 3133.5 ms
exceeded the former strict 3000 ms limit. The reference was 43.894233 ms
against normal 43.969765 ms. MA-13 passed at +8 ms against 25 ms.
The follow-up changes only the two fallback base arguments in that test
class. Verification uses the existing push-triggered API workflow.

## MA-13 measurement at bfc79cf9

**No demonstrated regression.** On `task/dates-role-measure` from `efc3a4959d4f79a219da68d8b32192945d129a96`.
The new view changed the median paired cost by **−0.5 ms** (95% interval
**−7.0 to +5.5 ms**). It failed both criteria for a product fix. Leave 048,
the MA-13 gate and its sample count unchanged. The diagnostic was removed in
`bfc79cf9`. The push triggered API only under the existing path filters.
The MA-9 section above records that run and its result.

[API 52704888975, core 163112857999](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52704888975/job/163112857999)
at `c2aa406e8acae45a896b60f6f2da2f9a8bf1d527` failed MA-13. Off times were
497, 496, 525, 488, 475, 485 ms. On times were 516, 529, 529, 568, 529, 505 ms.
The gate saw 505 − 475 = 30 ms against 25 × 1.186692401016926 = 29.66731002542315 ms.

The diagnostic compares the median within-round extra cost (on minus off)
under each view. Subtract old from new. Require more than 5 ms and a 95%
interval excluding zero before changing 048. Also report the difference of
page medians. Keep the gate's difference of minima separate.

## Design and reproduction

The temporary `compareRoleDateViews` test in `MatchingJobsIntegrationTest`
at `6d11dfd4fe26866031518cf6225f2e62efd4f52f` ran in
[API 52776370901, core 163353817006](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52776370901/job/163353817006).
The existing Actions job uses
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
The synthetic fixture, database, Java process, user, filters, 20,000 cap and
ordinary ranking path are common to all four conditions. The separate test
loads the same 20,005 synthetic jobs, vectors and full-stack labels once,
with meaning disabled. It checks the snapshot count and the expected 10-point
change on all 20 scores on every request. It advances the test clock by
61 seconds per request. The timer covers the same page call as MA-13,
in whole milliseconds. The existing budget test runs independently.

A and B are labels off and on for `c0e903b089596c43ccdbe086807676805c8458e8`.
C and D are off and on for `efc3a495`. The old definitions are extracted
verbatim into the temporary `api/src/test/resources/ma13-c0e903b0.sql`.
The new definitions come from 048 in the checkout. Both
`jobs.creation_day_counts` and `jobs.published_job_dates` are replaced
before **every** request outside the timer to balance plan invalidation.
The intermediate `creation_clusters` is identical. No writer trigger changes
between requests. A finally block restores the checkout definitions.

The order cycles through ABCD, DCBA, CDAB and BADC. Each condition appears
once in each position per cycle. Rounds −4 through −1 warm up each mode
four times. The next 56 rounds form 14 complete cycles. The percentile
bootstrap uses 20,000 draws with Java Random seed 24713. Each draw samples
14 whole rows with replacement from each of the four orders. It recomputes
median(D − C) − median(B − A) and, separately, the difference between the
two on/off gaps in column medians. Endpoints use sorted ranks 500 and
19,500 (one-based). This measures within-run variability, conditional on
this runner and data. It cannot measure variation between machines.

## Results

The diagnostic took 76.070 s. All 390 API tests passed, including 65
matching integration tests, with zero errors or skips. The independent
six-pair check on this SHA recorded off [297, 273, 290, 263, 286, 275]
and on [294, 276, 271, 295, 279, 335]. Its 271 − 263 = 8 ms passed
at reference 32.263696 ms, factor 1, limit 25 ms. That pass does not
determine the decision.

| View | Median off (ms) | Median on (ms) | Median paired extra (ms) | On median − off median (ms) |
|---|---:|---:|---:|---:|
| Old | 277.5 | 282.5 | 7.0 | 5.0 |
| New | 277.0 | 286.0 | 6.5 | 9.0 |
| New − old | −0.5 | +3.5 | **−0.5** | **+4.0** |

The paired interval includes zero and extends just above +5 ms, so the
experiment does not rule out every increase above 5 ms. The alternative
comparison of page medians gives +4.0 ms with a 95% interval of −5.0 to
+9.0 ms. Neither comparison meets the decision rule.

### Six-pair risk

Diagnostic reference totals in ms were 32.283539, 32.813402, 32.091953,
33.351477 and 33.974781. Median 32.813402, normal 43.969765, factor 1.0,
limit 25 ms. Using this runner's 56 new-view pairs, the estimated chance
of exceeding the gate with six pairs is **0.000232%**. Six already clears
the 1% target here. The first count below 1% in this empirical model is
two. This is no basis for shortening the test.

For each sample size k, draw k whole (off, on) pairs independently with
replacement. The current statistic fails when min(on) − min(off) > L.
The table sums the exact resampling probabilities, avoiding Monte Carlo
noise in a rare tail. For each distinct observed off time t, take

```text
a(t) = fraction with off >= t and on > t + L
b(t) = fraction with off >  t and on > t + L
P(fail) = sum over t of [a(t)^k - b(t)^k]
```

The difference counts only draws whose off minimum is exactly t, including
ties. All percentages below are conditional on the observed timing pairs.

| Pairs | New view | Old view |
|---:|---:|---:|
| 1 | 3.57143% | 3.57143% |
| 2 | 0.57398% | 2.29592% |
| 3 | 0.08314% | 1.64108% |
| 4 | 0.01190% | 1.16114% |
| 5 | 0.00168% | 0.78692% |
| 6 | 0.000232% | 0.51404% |
| 8 | 0.00000423% | 0.20347% |

The diagnostic balances order. Restricting C/D to the 28 off-first
rounds that match the gate gives zero observed pairs with D − C > 25,
hence zero empirical failures at any count. The two individual overruns
were both on-first (rounds 9 and 29). None of the 51 overlapping windows
of six successive new-view pairs fails. As a sensitivity check, drawing
off and on independently from all 56 rows gives 0.00926% for six and
first falls below 1% at three. This breaks the observed pairing.

**No fleet-wide pair count is established.** The faster runner cannot
reproduce unobserved tails, slow phases or a different reference factor.
For contrast, using only the six pairs from the original failed run at
its own limit gives 68.07% at six and 77.13% at eight. In that tiny,
failure-selected sample the gap between the two minima is already over
the limit, so the resampled probability tends to one as k increases.
That is a sensitivity example, not an estimate of typical CI behavior.
More pairs alone need not stabilize a difference of minima.

## Saved plans

[Surefire artifact 18252003270](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52776370901/artifacts/18252003270)
contains `ma13-0.txt` through `ma13-3.txt` in A to D order. The links
below preserve the SQL and full `EXPLAIN (ANALYZE, BUFFERS)` outputs.
Each replays the captured candidate statement after measurement with
the same filter arguments, cap plus one and transaction-local planner
settings. These are single instrumented SQL executions.

| Plan | SQL execution (ms) | Shared hits | Temp read / written | Publication keys (ms, end) |
|---|---:|---:|---:|---:|
| [A old off](dates-role-measure/old-off.txt) | 259.761 | 6461 | 437 / 438 | 61.721 |
| [B old on](dates-role-measure/old-on.txt) | 260.045 | 6703 | 437 / 438 | 60.989 |
| [C new off](dates-role-measure/new-off.txt) | 259.099 | 6456 | 437 / 438 | 60.941 |
| [D new on](dates-role-measure/new-on.txt) | 272.137 | 6703 | 437 / 438 | 62.747 |

All four produce 20,029 publication keys with 1,695 shared hits and
20,001 candidate rows including lookahead. Both new plans include the
discovery checks on the creation count and join. The grouped creation
scan returns zero rows in every plan. Both on plans scan 20,005 role rows
once. The fixture does not measure a catalogue rich in creation clusters.
The 13.038 ms SQL gap in C/D is a single observation and cannot replace
the repeated page measurements.

## Raw page times

Milliseconds in fixed column order. Negative rounds are warm-ups.

```text
  r    A    B    C    D
 -4  307  320  290  291
 -3  304  327  291  294
 -2  293  324  290  296
 -1  291  303  289  299
  0  274  295  292  292
  1  287  299  318  309
  2  295  303  286  293
  3  284  295  267  291
  4  280  301  290  289
  5  294  299  299  293
  6  279  287  317  291
  7  277  290  291  279
  8  270  276  293  289
  9  281  299  275  305
 10  274  325  276  284
 11  268  278  282  278
 12  276  299  279  290
 13  278  269  290  279
 14  271  289  288  287
 15  280  289  273  278
 16  281  298  281  292
 17  284  302  313  288
 18  290  283  268  279
 19  264  270  327  339
 20  292  290  278  285
 21  263  275  266  286
 22  281  267  293  277
 23  276  291  276  279
 24  271  286  269  281
 25  280  278  311  333
 26  283  302  266  286
 27  282  277  276  296
 28  272  279  269  281
 29  269  282  296  332
 30  275  282  285  274
 31  283  286  288  280
 32  291  283  281  299
 33  292  281  290  287
 34  268  279  273  289
 35  287  276  280  287
 36  288  281  276  290
 37  256  324  279  285
 38  284  290  273  274
 39  295  297  294  317
 40  272  271  275  276
 41  258  267  276  276
 42  274  266  276  261
 43  267  268  269  280
 44  269  280  271  276
 45  275  274  271  277
 46  274  269  266  263
 47  274  265  269  290
 48  269  282  291  277
 49  273  279  269  265
 50  278  278  276  299
 51  281  278  270  284
 52  271  283  269  277
 53  281  275  284  301
 54  316  300  273  288
 55  275  288  269  272
```

## Verification boundary

Only repository inspection, Git, Actions monitoring, artifact extraction
and arithmetic on synthetic results were used. No local build, test,
database or crawler. No live data, workflow, dependency or product edit.
The temporary Java addition and SQL resource were removed together. The
original timed loops, warm-ups, fixtures, limits and machine factor are
unchanged. No rerun, PR, merge or release. The historical failure remains
recorded in [the writer report](dates-legacy-guard.md).
