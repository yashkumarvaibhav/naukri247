# Card information

## Progress

Implementation and browser fixtures pushed to `task/card-information`. Actions verification pending.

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
