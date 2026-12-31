# Second judge

## Progress

GitHub Actions run [53030614891](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53030614891) passed all seven jobs on `49cbca3b`.

2027-01-01 · Both previews materialize publication sets and buffer TSV until reads
finish. `TestJudgePreviewReadFailure` interrupts after three large rows and expects
zero bytes. No live timing or production data was used.

Migration 055 and the packed fit are on `task/second-judge` from `88454c3b`.
The switch defaults off. No production change, live preview or retraining in this review.

## Labels and checks

The first reading used title and duties for 630 ordinary jobs. Each annotation recorded
a main role or `none`, optional other roles, confidence and a supporting quote.
The importer checks the quote against nonempty text and requires disjoint, one-to-one
job, label and vector IDs. The main label supplies the target. A blind second pass
on 120 reordered cases agreed on the main role in 112 (93.3%) and on technical
versus none in 118 (98.3%). These are repeat readings, not independent ground truth.
Totals were counted from the two annotation streams using the saved repeat indices.

## Company-held-out results

Seed 3, five folds by normalized company, 954 companies and 4,150 jobs including
3,520 prior examples. Prior companies keep their fold. The final log reports the
following out-of-fold counts for the 630 additions. The last column counts technical
jobs among those that would be hidden. Disabled reasons contribute zero by design.

| Rule evidence | Read | Labelled none | Hidden | Technical hidden |
|---|---:|---:|---:|---:|
| jd_role | 348 | 148 | 96 | 0 |
| title_role strong | 235 | 54 | 12 | 0 |
| title_role supporting | 13 | 4 | 0 | 0 |
| department_role | 4 | 2 | 0 | 0 |
| Missing | 30 | 7 | 0 | 0 |
| Total | 630 | 215 | 108 | 0 |

The Hidden and Technical hidden columns use grid description limits −0.05 and +0.05. The shipped limits below add
0.01. For jd_role the next logged point (0.00) hides 101 including four technical,
so the grid alone cannot establish the exact count at −0.04. For strong titles
+0.10 gives the same 12 as +0.05. These are calibration results. The owner's separate
check of 261 live jobs outside training found about 1% technical among hidden jobs.
No exact denominator for that subset was supplied.

## Decision

Only ordinary jobs where `none` wins can enter. Lead is best real role score minus
`none`. Both lead and description limits are inclusive. The description fit uses the
vector and words from the first 6,000 characters. Its stored lead is 0.01 + logit/10.

| Reason | Enter ≤ | Retain ≤ | Description ≤ |
|---|---:|---:|---:|
| jd_role | −0.40 | −0.39 | −0.04 |
| title_role strong | −0.50 | −0.49 | +0.06 |

Without corroboration the jd_role line alone hid 116 including 11 technical.
At −0.40 with the +0.05 grid guard, strong titles lost two technical jobs out of 31.
The stricter title line avoids those losses in this sample. Other reasons have little
evidence or visible false positives. The 0.01 retention band prevents toggling on small
changes. Losing the qualifying evidence, verdict, body support or current vector releases
the hold. A different eligible reason must satisfy its own constraints.

Require a current BAAI/bge-small-en-v1.5 r1 vector, matching text hash, ≥200 text
characters and usable decoded description. Only changed ordinary predictions at or
below −0.39 with winner none need a second description read. Held jobs remain in
refresh. Lines match only SHA-256
`f6d330ad299076ff7e0e8fe7860b63929944239f1bdc673ab33ce0d952f0aecd`
(921,140 bytes). An uncalibrated replacement gets no holds on refresh.

Unsure jobs use the prior training population and separate weights in the shared
vocabulary. The 60 invented cases retain all baseline picks and entry decisions.
Packing changes some floating-point scores. The baseline checks pin entry and
retention decisions independently of regenerated values. They cannot prove equality
on every unseen input arbitrarily close to a cutoff.

## Operation and rollback

After migration and a successful vector and role refresh with the packed table,
review the read-only TSV locally before any separately authorized activation.

```sh
naukri247 second-judge preview > second-judge.tsv
naukri247 second-judge enable
naukri247 second-judge disable
```

Preview lists newly affected public jobs only (ID, title, employer, reason, lead).
It omits existing holds. Each switch reconciles in one transaction and reports the
changed count. Disable before reverting the binary. Disable releases only
`automatic-judge`, preserving age and reviewer holds and owner saves and applications.
It leaves the fitted ordinary predictions in place. To revert those too, restore
the prior compatible writer and refresh. Keep the additive schema and hold history.

## Verification

Actions samples job 164110304653 on `88454c3b` took 6.254 s to fill 40,000 rows
and 4.044 s to repeat. On `076721b1` (crawler 53005502555, samples 164122187295,
API 53005502415), the same two-core test took 5.005 s and 3.215 s with 40,000
and zero writes. The 20,000-row refresh took 2.751 s and 1.592 s. Runner timing
varies. The synthetic fixture does not measure production candidate volume.

The intermediate samples job 164137535555 at `1aa020ae` took 6.551 s and
4.307 s before the subsequent push superseded the runs. At `e9648843`,
[samples 164139450198](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53010641513/job/164139450198)
took 4.923 s and 3.219 s for 40,000 rows (40,000 and zero writes).
The final run was faster than the base on both passes. There is no consistent
slowdown across the runs or evidence of guaranteed speedup.

Reviewed with `git diff 88454c3b` scoped to source, aggregate-only annotation and
synthetic parity comparisons, `git diff --check`, and filtered Actions job logs.
All builds and tests ran in Actions. The store test uses the loaded table version,
checks both boundaries, unknown versions, invalid text, missing vectors, preview,
switching, verdict and reason changes, and simultaneous age and reviewer holds.
The account integration test checks saved and applied entries through tracker cleanup.

Final code `e9648843a8ead68cb6bd8a1d39f86f8ce63af08b` passed
[crawler 53010641513](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53010641513)
(7/7) and [API 53010641733](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53010641733)
(6/6). Verified with `gh run watch 53010641513 --interval 30 --exit-status`,
`gh run watch 53010641733 --interval 30 --exit-status` and `gh run list --commit`
using the full code SHA. Store job 164139450157 passed TestSecondJudge.

## Actions diagnostics

On 31b273e677491d72b0be090ce3c114052f1f2c59, [crawler 53003235987, store-2 job 164114425382](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53003235987/job/164114425382)
failed the fresh, 003 and 016 migration ledger comparisons at extraction_migrate_test.go
lines 43, 161 and 216. The expected version list ended at 053. TestMatchingLookupUpgrade
and TestCutoverReaders included the new private judge_candidates view when comparing
the 047 view set. Added 055 to the exact list and excluded only the new view from that
historical comparison. TestSecondJudge passed in this run.
