# Refit the role table

The [second judge](../../../docs/reports/second-judge.md) used seed 3 and
`--labels PATH` with `known-jobs.jsonl.gz`, `known-vectors.npz`, `new-jobs.jsonl.gz`
and `new-vectors.json.gz`. The packed output separates the original unsure fit from
the expanded ordinary fit. Migration 055 binds the lines to its SHA-256. Keep labels,
quotes, vectors and row-level outputs outside Git. The earlier single-fit recipe below
cannot reproduce this packed release.

Run from the repository root with Python 3.12, NumPy 1.26.4 and SciPy 1.11.4.
Use an approved read-only public export with `jobs.jsonl.gz` and `vectors.npz`.
Each job needs id, company, source, main, sure, title, roles, required, preferred,
used_in_work and text. Text is the decoded description. The NPZ arrays are id and
vec (384 signed bytes per job). Export only current vectors. Keep inputs and
`cv.csv` outside Git.

```bash
export OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1 MKL_NUM_THREADS=1
export PYTHONDONTWRITEBYTECODE=1 TMPDIR="$PWD"
ulimit -v 1850000
python3 -u crawler/tools/roles/fit.py "$D/input" out/release --shuffles
```

For the 2026-12-31 refit omit `--shuffles` and use the seed 3 table at 0.20.
The summaries include shown, hidden-b1, hidden-b2, hidden-b3, hidden-new and
the combined hidden set. Each company stays in one fold across sources.

With `--shuffles`, fit five company folds for each of seeds 3, 13, 23 and 33.
Compare several role cutoffs, including the former 0.46, for reporting only.
The owner fixed the role cutoff at 0.20 to retain more technical jobs after
reviewing the live snapshot. The technical cutoff stays at 1.90. Without
`--shuffles`, run only seed 3. Both modes export seed 3 predictions and
refit the table on all jobs. Optional `--baseline` also fits
the original ridge recipe on seed 3.

- Predict the single main label by centered ridge regression with penalty 1.
  Scale the unit vector by 2 for fitting. Keep distinct title words and adjacent
  pairs seen in ≥3 training jobs, skills in ≥4, and the full rule vocabulary.
  The exported signed int16 weights absorb the vector multiplier. Keep the
  previous title, skill and rule weights, 0.15 gap and tie order in Go.
- For unsure jobs only, estimate whether main differs from none by L2 logistic
  regression. Use the unit vector and distinct lowercase `[a-z]+` words from
  the first 6,000 Unicode characters, seen in ≥5 training jobs. Normalize
  log((N+1)/(df+1)) weights to unit length then multiply by 1.5. Train with
  weight 0.25 for ordinary jobs, 1 for hidden, times 0.1 for low confidence.
  Use penalty 0.15 on all coefficients including the intercept. The file folds
  the word multiplier into the coefficients. Title and body token keys are
  the first eight SHA-256 bytes as lowercase hex.
- On unsure jobs let raw be the best real score minus the role model's own
  none score. Use `role = raw` and
  `technical = 0.2 + (logit - 1.90) / 10`. Take the maximum, then set none
  to best real score minus that lead. Return the lead directly so an exact
  boundary is inclusive. Empty or undecodable descriptions force a lead of
  −1. Shown jobs keep the role model's original scores and raw lead.

The seed 3 `cv.csv` has `id,lead,decision,technical,role`. Both component columns
use the database scale for unsure jobs. On shown jobs `role` and `lead` are
the raw role margin and `technical` is a diagnostic value only. Decision is 1
when lead ≥ 0.2. This score comparison does not replace publication checks.
The CSV has no prior state. Only the refresh writer retains an unsure job
with a stored lead ≥ 0.20 and a new lead in [0.15, 0.20) by storing 0.20.
It uses this value on the next refresh, even across table versions.
Missing or corrupt text still scores −1. See the [API contract](../../../api/README.md#role-table-compatibility-ma-13--ma-14)
for how readers use the single lead.

The final model is refitted on all rows. Copy `out/release/role-table.json` to
`crawler/internal/roles/` and both `out/release/*-parity.json` files to its
`testdata/`. Review the vocabulary digest in `TestContract` on each change.
Fixtures are generated independently from invented inputs and the reloaded
JSON. Run builds and tests only in Actions. See the
[results and rollback](../../../docs/reports/role-table.md).

The 727,693-byte fit has 9,344 description keys. To identify a stored version,
compare `jobs.job_roles.table_version` with the SHA-256 of the exact JSON bytes,
including whitespace. Restore the matching binary when reverting the fit.

The role order comes from the unchanged taxonomy, whose file digest is also pinned by the API catalog.
