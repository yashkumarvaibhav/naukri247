# Missing job location

## Progress
Tests first on task/no-place-note from 4aac3820. Actions run 53151103447,
web / preview job 164590241498, test step on 42652f37ce9c101914f7b795ff5fd1de40679b3c
failed with actual '' and expected 'Location not stated' for ?layout=job.
The fix shares the card fallback with the page, loaded panel and tracker editor.
Pending details copy the card label when present. No card leaves the shell blank.

## History and verification
Both guards came from ab772b76 (responsive panes). 57a4ed1e asserted the blank
outage detail. Neither the panel report nor UX §5 gives a reason to omit it.
UX §5 specifies the card fallback. No change to the tracker board or job data.

Push web changes to run web (task) and api (task). Inspect the accounts browser
artifact under test-results/{jobs-down,production-jobs-down} for no-place-*.png.
Only Actions runs builds and tests. Final run results are in the handoff.

On 415cd3ac2873ffdb6e1166adf1a597c4549edaa9, run 53151392672, browser-dev-mobile
164592458019, browser-dev-desktop 164592458224, browser-prod-mobile 164592457769
and browser-prod-desktop 164592458092 failed at panel-interaction.spec.ts:615
with "route.continue: Route is already handled!" and one pending panel remaining.
Read pending text synchronously during the click instead of holding a browser route.
