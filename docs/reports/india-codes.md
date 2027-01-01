# India country codes · CR-5

## Progress

Follow-up on `task/india-codes-2` from `e13c2491`. Tests first, builds and tests in GitHub Actions only. No live sites, external databases, servers or private data used for the correction. Rules stay at v11 because no full crawl has used that version yet.

The first implementation on `task/india-codes` from `5281450f` passed its tests but dropped India from unfamiliar towns during the site trial.

## Diagnosis and changes

* Workable passes each country separately. Breezy sends a country ID or name. The example strings are flattened audit labels. Both readers already pass India correctly. Stored body reuse could replace the list countries with an empty set, and Breezy could skip reuse entirely on a matching signature. Keep the union for an India list and pass missing Breezy countries through without fetching details.
* Workday can supply only an office label. Recognise the uppercase country and subdivision before the building name. A preposition or Indiana postal suffix supplies no India evidence.
* Source cities and Kerala already give India on a fresh read. A stored rejection can clear geography, a matching hash could leave canonical countries empty, and cached rows could lose countries while keeping cities. Restore missing countries from accepted observations. Keep shared-city foreign evidence local. Title and description city inference stays display-only.
* SuccessFactors fed region metadata into the country parser. Keep state fields with India, and remove a stale country on refresh only with subdivision evidence and no competing country source. Preserve independent Togo offices.
* SuccessFactors used recognition of an Indian town or state as a prerequisite for trusting a trailing IN. This dropped Hosakote even with PIN 562122. Treat IN as India by default. Only an adjacent US country marker, a following five-digit ZIP or a listed Indiana city supplies US evidence. A following six-digit PIN keeps India. Check each place before removing postal fields, including comma-separated RippleHire addresses. Preserve separate offices and the state-field handling above.

## Operation

Rules v11 requests a fresh list on the next scheduled pass. Complete accepted observations repair rows. Cached rejections, partial lists and bounded SuccessFactors detail rechecks can take more passes. An ambiguous old pair alone cannot justify removal. No manual reclassification is needed.

Run `naukri247 backfill-cities --preview-countries` for read-only, overlapping job counts. Missing India includes candidate raw labels. Missing source country compares source and canonical codes. Possible state includes genuine country collisions. Flattened labels cannot predict exact publication changes. The flag rejects `--apply`. Ordinary city backfill and reclassification do not repair country codes.

## Verification

The correction uses synthetic reader inputs. `TestSuccessFactorsIN` checks each structured country and the crawl decision for both employer settings. `TestModernINCountries` checks all ten Indiana cities, PIN precedence and HTML breaks. `TestRippleINList` checks mixed offices.

Compared fixture literals with `git grep` at `4dccba1a`. `TestSuccessFactorsFixtureCountries` and `TestEnterpriseFixtureCountries` pin country fields per place. The existing `TestModernPlaces`, `TestSFLayoutPlaces` and `TestOracleOfficeTownScenarios` cover expanded regions, detail fields and office lists. These are checked-in expectations, without a separate build of the old revision.

Red `a169e4c8c8f9f156f5112fe8fccc2eda4550c9fd`, run 53089504622, crawler / other 164397514286. `gh api repos/{owner}/{repo}/actions/jobs/164397514286/logs` showed `TestModernINCountries` returning empty countries for both Fort Wayne, IN and Fort Wayne, IN, 562122. Pushed the correction without waiting for unrelated jobs.

Green `55ab4cae8a6bf8cc328ecdfe4aaca9276d6851b3`, [run 53090043674](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53090043674). All seven jobs passed, including crawl, other, samples, both store jobs, lint and build. Used `gh run watch 53089504622 --interval 60 --exit-status` for the first run, which the fix superseded. Used `gh run watch 53090043674 --interval 60 --exit-status` for the correction and resumed the same watch after interruption. Verified the code SHA and job conclusions with `gh run view 53090043674 --json headSha,conclusion,jobs`. Local formatting and whitespace checks used `gofmt` and `git diff e13c2491 --check`.

## Original verification

Red `6972bd4e6f77364e7a7c61b9aa360f495a749cd2`, run 53041272878, crawler / other 164241191526. `TestFableMillStateFields` returned [IN TG], [IN MH], [IN UP], [IN KA], [GJ IN] and labelled Fort Wayne as India. Retrieved the completed job log with `gh api repos/{owner}/{repo}/actions/jobs/164241191526/logs`. Pushed without waiting for unrelated jobs.

Green `83003d1dab1fab4238afc1adc4fc45ae9225b6e1`, [run 53041845182](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041845182). Ran `gh run watch 53041845182 --interval 30 --exit-status` and verified the SHA with `gh run view 53041845182 --json headSha,conclusion,jobs`. All seven passed, including race tests, both store jobs, samples, lint and Linux amd64/arm64 builds. Local checks used `gofmt` and `git diff 5281450f --check`.
