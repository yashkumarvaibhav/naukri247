# Card information

## Progress

Complete on `task/card-information`. Last code commit `a3b00a6a282634b1e787f2e96cc3e000dc4bf135`.
[API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51774473250) and
[web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51774473265) both passed on this SHA.
The first API run was superseded. Later commits only update documentation.

## Changes

Ranked cards and personal Browse scores carry one additional field, `cardInformation`.
The API reads both skill lists from the opening even when the profile has no skills.
Unusable employer years take priority. The website keeps suggestions and level reasons,
omits duplicate years copy and uses the mock's text colour. Older responses give years
feedback only. Admin Jobs shows publication immediately below the company for both
moderators and read-only viewers.

## Verification

Push with `git push origin task/card-information` to run the existing API and web workflows.
The fixed-search comparison removes only the new field in addition to the existing
variable times and cursors. The digest comparison and recordings are unchanged.
The web browser fixture renders synthetic jobs with the Jobs renderer and panel script.
Look for `card-information-*.png` in the web preview browser artifact.
No local builds, tests, databases or live data.


Used `gh run view 51774473250` and `gh run view 51774473265` to check Actions.
Both scoring paths, recorded search and digest comparisons, connected browser checks
and the production Worker checks passed. Compatibility uses additive fields and
old-response fixtures. No archived website was deployed.

Downloaded the [web browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51774473265/artifacts/17843409879)
with `gh api repos/yashkumarvaibhav/naukri247/actions/artifacts/17843409879/zip`.
Confirmed 18 card PNGs (three cases × 320, 390 and 1440 px × dark and light) and
`card-information-admin-jobs.png`. Visually checked one of each case and the admin screenshot.
The workflow retains evidence for seven days. No open questions.
