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
