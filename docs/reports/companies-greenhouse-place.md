# Greenhouse posting locations

## Progress

Regression tests first using six trimmed Cloudflare rows and existing reader and admission locations.

The list and detail reader use one place per nonblank string when every mode is recognized and the entire list is valid. Remote or Distributed takes precedence in a combination, followed by Hybrid and then In-Office. Existing office entries remain separate.

From the saved B075-b939c7fa.html JSON, counting each job once by Job Posting Location gives 25 India jobs among 531 (14 In-Office, 10 Hybrid, 1 Distributed). Of these, 20 name Bengaluru and five only name India. One job lists both Bengaluru and India. No live requests.

Local checks: `gofmt -w` on the changed Go files and `git diff --check`. Reproduce in Actions with the crawler task workflow on push. Focused command for CI is `go test ./internal/platform/greenhouse` from crawler/.

Tests-first commit `1774e15b7c4e8af8eb61aa96b5721f0c0a5a22b4`, run 53284323242, [crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53284323242/job/165014050274) failed TestCloudflareLocations at greenhouse_test.go:202 for all six rows. In-Office returned Text:In-Office with a nil remote flag and empty workplace instead of onsite in Bengaluru, India.
