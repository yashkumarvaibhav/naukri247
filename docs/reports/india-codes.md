# India country codes · CR-5

## Progress

Tests first on `task/india-codes` from `5281450f`. GitHub Actions only. No employer, database or server access outside CI.

## Diagnosis and changes

* Workable passes each country separately. Breezy sends a country ID or name. The example strings are flattened audit labels. Both readers already pass India correctly. Stored body reuse could replace the list countries with an empty set, and Breezy could skip reuse entirely on a matching signature. Keep the union for an India list and pass missing Breezy countries through without fetching details.
* Workday can supply only an office label. Recognise the uppercase country and subdivision before the building name. A preposition or Indiana postal suffix supplies no India evidence.
* Source cities and Kerala already give India on a fresh read. A stored rejection can clear geography, a matching hash could leave canonical countries empty, and cached rows could lose countries while keeping cities. Restore missing countries from accepted observations. Keep shared-city foreign evidence local. Title and description city inference stays display-only.
* SuccessFactors fed region metadata into the country parser. Keep state fields with India, and remove a stale country on refresh only with subdivision evidence and no competing country source. Preserve independent Togo offices.

## Operation

Rules v11 requests a fresh list on the next scheduled pass. Complete accepted observations repair rows. Cached rejections, partial lists and bounded SuccessFactors detail rechecks can take more passes. An ambiguous old pair alone cannot justify removal. No manual reclassification is needed.

Run `naukri247 backfill-cities --preview-countries` for read-only, overlapping job counts. Missing India includes candidate raw labels. Missing source country compares source and canonical codes. Possible state includes genuine country collisions. Flattened labels cannot predict exact publication changes. The flag rejects `--apply`. Ordinary city backfill and reclassification do not repair country codes.

## Verification

Red `6972bd4e6f77364e7a7c61b9aa360f495a749cd2`, run 53041272878, crawler / other 164241191526. `TestFableMillStateFields` returned [IN TG], [IN MH], [IN UP], [IN KA], [GJ IN] and labelled Fort Wayne as India. Retrieved the completed job log with `gh api repos/{owner}/{repo}/actions/jobs/164241191526/logs`. Pushed without waiting for unrelated jobs.

Green `83003d1dab1fab4238afc1adc4fc45ae9225b6e1`, [run 53041845182](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041845182). Ran `gh run watch 53041845182 --interval 30 --exit-status` and verified the SHA with `gh run view 53041845182 --json headSha,conclusion,jobs`. All seven passed, including race tests, both store jobs, samples, lint and Linux amd64/arm64 builds. Local checks used `gofmt` and `git diff 5281450f --check`.
