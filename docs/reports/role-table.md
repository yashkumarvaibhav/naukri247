# Role table · 2026-12-30

## Progress

- Started on `task/role-table-1230` from `cbcfadb1`. Read the MA-12 through MA-14 and CR-6 contracts and the earlier fits. No migration or change to publication settings.
- Added a 40,000-job Actions measurement under the existing verbose store suite. After the previous comparison rolls back, add 20,000 synthetic unsure jobs to the 20,000 ordinary jobs. Measure a complete fill and unchanged repeat, including levels and coverage, with GOMAXPROCS=2. Log cumulative Go allocations and heap at both endpoints, excluding PostgreSQL memory. Endpoint heap is not peak RSS.
- The benchmark landed in `58a6735c`. [Crawler 52652663211](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52652663211) passed on the old fit. Fill took 11.354 s, repeat 2.689 s with zero changes. The final benchmark also decodes synthetic descriptions for unsure jobs.
- Selected a ridge fit for main roles and a separate linear technical decision for unsure jobs. The Go reader still consumes an embedded JSON file. No API code, settings, publication checks, level fit or schema changes.

## Evaluation

Only the two supplied public files went into training. The group key is the case-folded company name with whitespace collapsed. Shuffle the 788 sorted unique keys with NumPy RandomState(3), assign the shuffled ranks modulo five, and hold out all jobs of each selected company together across sources. The fold sizes are 688, 592, 607, 737 and 830. Fit vocabularies, document frequencies, intercepts, coefficients and quantization on the training part only. Keep every doubtful label in the evaluation. No job ID, company, source batch or confidence is an inference feature. The crawler knows whether CR-6 marked a job unsure.

This is model selection on pooled out-of-fold predictions. The data were used to select settings and the cutoff, so these estimates can be optimistic. The three independent owner sets remain unseen. The 475 recent jobs were selected near the old line. Their 275/475 technical share is much higher than the estimated catalog share. Precision on this set cannot be extrapolated directly to the catalog.

The [reproducible recipe](../../crawler/tools/roles/README.md) uses a single logistic score for technical work. On the selected folds the grid chose 1.90. The first pass at that cutoff recovered 139/275 technical hidden-new jobs with 2/200 false returns. Final artifact generation, sensitivity measurements and Go parity are pending.

### Comparison

The old file already saw most of these jobs. Instead of evaluating that file in sample, refit its recipe on exactly the same folds, including the 475 new examples. Use double precision for solving and score after int16 packing. With the earlier training pool (omit hidden-new), the exploratory ridge fit got 1,826 shown main roles right before packing. The all-label baseline got 1,820 after packing. Doubling the unit vector's training weight got **1,840/2,499** after packing. Increasing skill weight and regularization together gave only two additional correct answers before packing. Kept the simpler change. The deployed title, skill and rule multipliers are the same because the vector scale is folded into the weights.

| Source | Previous recipe true returns | False returns | Precision | Main correct |
|---|---:|---:|---:|---:|
| hidden-new | 78/275 | 13/200 | 85.71% | 283/475 |
| hidden-b1 | 55/116 | 5/125 | 91.67% | 184/241 |
| hidden-b2 | 57/102 | 4/137 | 93.44% | 178/239 |
| All hidden | 190/493 | 22/462 | 89.62% | 645/955 |
| shown | — | — | — | 1,820/2,499 |

With only the double-vector ridge change, hidden-new reached 94 true and 15 false returns. A direct technical fit can find related jobs even when the role score is split among several plausible roles. Vector alone, title and skill inputs, raw description counts, a scalar skill count, shorter text and squared hinge loss were explored. Raw repetition overweights boilerplate. For example, with the initial binary weighting and at half recall on hidden-new, the vector alone admitted 12 nontechnical jobs. Adding distinct description words brought this to four. Raw counts in place of distinct words admitted eight. Weighting by inverse document frequency and adjusting training weights helped further. No hand-maintained role vocabulary was added.
