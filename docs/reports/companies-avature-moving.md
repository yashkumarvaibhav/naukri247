# Avature pagination

## Progress
Tests first on 61f438113f76ba4364a9435b3e39466be60db691.
[Run 53288523796, crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53288523796/job/165027376268)
failed TestAvatureMoving at avature_test.go:321 with
`truncated=false error=invalid careers portal` after two requests for higher,
lower and moved, and three for short and long last pages. TestAvaturePaging
also failed for repeated, changed and empty pages.

The fix advances by page width independently of retained IDs, records the first
anomaly and preserves partial results. First-page validation, unsafe link
rejection and request errors remain strict. The Siemens incident cause remains
unconfirmed. No live reads or board changes.

Local commands from crawler/internal/platform/careerpage were
`gofmt -w avature_test.go` and `gofmt -w avature.go`, plus `git diff --check`.
Push the branch to run crawler (task) in Actions. See the final SHA's
crawler / other job for the fixture rerun.

## Unreadable cards

Test commit 211229cc17b8430b3d1da1ad5dfc8b12f95ae2c4 failed in
[run 53291760320, crawler / other, job 165037567223](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53291760320/job/165037567223).
TestAvatureUnreadableCard middle and all returned
`calls=2 jobs=0 truncated=false error=invalid careers portal`.
All three cases including first logged nothing. Both unsafe paging cases failed.

Keep rejecting invalid links. On later pages count skipped cards toward the
range, keep valid cards and stop if none remain. Page one still fails.
The first anomaly logs only board, page and reason. The fixture checks also
verify offsets, request counts and six occupied slots without a range error.
Same local formatting and whitespace checks as above. Actions runs the tests.
