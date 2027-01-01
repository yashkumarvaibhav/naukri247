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
