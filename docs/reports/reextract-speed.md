# Stored job refresh speed

## Progress

- Started from origin/main 526fc87. Added TestSkillFactLabels before changing the metadata heading rule. Short facts no longer change the surrounding section. Flattened text stays available for skill extraction.
- Tests and builds run only in crawler (task) on GitHub Actions.
- Added regression tests before the remaining fixes, including a cold-connection read/write counter and an HTTP fixture through crawl.Run and the CI database.
- Fixed robots retry suppression and parsed month-to-year bounds in descriptions and dashed structured fields. Kept the existing structured alternative and compound-duration rules.
- Queued coverage, skill and suggestion writes in one pgx batch per locked transaction. A missing search row aborts the batch.
- Compare reconstructed inputs with the previous source and job hash before refreshing either. Added rollback and mismatched-location coverage. Cold and warm counters run under the existing verbose company ladder cost test.
- Batched the conservative rewrite path for sources whose stored hash cannot be proven. Resolve known cities in the canonical read and preserve normal creation of new cities.
- Baseline CI run #262 (51623739825, a2c8b95) failed as expected with 89 trips per 20 jobs, one unnecessary update on replay and an incorrect two-year minimum. Strengthened the robots fixture to force a decision before the retry and check the final attempt.
