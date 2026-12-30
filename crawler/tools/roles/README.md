# Refit the role table

Run from the repository root with Python 3.12, NumPy 1.26.4 and SciPy 1.11.4.
Use an approved read-only public export with `jobs.jsonl.gz` and `vectors.npz`.
Each job needs id, company, source, main, sure, title, roles, required, preferred,
used_in_work and text. Text is the decoded description. The NPZ arrays are id and
vec (384 signed bytes per job). Export only current vectors. Keep inputs and
`cv.csv` outside Git.

```bash
export OPENBLAS_NUM_THREADS=2 OMP_NUM_THREADS=1 MKL_NUM_THREADS=2
export PYTHONDONTWRITEBYTECODE=1 TMPDIR="$PWD"
ulimit -v 2900000
python3 -u crawler/tools/roles/fit.py "$D/input" out --baseline
```

The optional baseline refits the previous ridge recipe on the same five company
folds. The default reproduces the selected fit and reselects its cutoff. Each
`cv.csv` row is id, unrounded lead, decision (1 for lead ≥ 0.2, 0 otherwise).
This is a score comparison only, including on ordinary jobs. All existing
publication requirements still apply. Inspect the counts before installing.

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
- Pick the smallest 0.05 step with ≤1% false positives and ≥92% precision in
  each hidden source. Set none to best real score minus
  `(0.2 + (logit - cutoff) / 10)`. This keeps SQL's inclusive line and the
  original real-role scores. Missing description gives lead −1.

The final model is refitted on all rows. Copy `out/role-table.json` to
`crawler/internal/roles/` and both `out/*-parity.json` files to its
`testdata/`. Review the vocabulary digest in `TestContract` on each change.
Fixtures are generated independently from invented inputs and the reloaded
JSON. Run builds and tests only in Actions. See the
[results and rollback](../../../docs/reports/role-table.md).

For the 2026-12-30 fit the chosen cutoff is 1.90. The installed artifact is
721,609 bytes and has 9,280 description keys. To identify a stored version,
compare `jobs.job_roles.table_version` with the SHA-256 of the exact JSON bytes,
including whitespace. Restore the matching binary when reverting the fit.

The role order comes from the unchanged taxonomy, whose file digest is also pinned by the API catalog.
