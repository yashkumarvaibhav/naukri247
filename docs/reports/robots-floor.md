# CR-2 robots cache floor

## Progress

Tests first in 28967c7. GitHub Actions 51833132556 reproduced 20 robots starts,
100 redirects and 20 job calls. All four refresh cases fetched early at 59 minutes.
The same run failed the unrelated seed display-name check for onsemi.com.

## Change and verification

The one-hour memory floor is bounded by the original fetch plus 24 hours. Disk
records still use HTTP freshness. A transient transport or 5xx refresh failure
retains the parsed policy to that deadline and records the reason in Finding.Error.
New disallows and challenges take effect immediately. CR-2 currently classifies
every robots 429 as a challenge, pending clarification.

No existing test expected one robots fetch per request. TestRobotsCacheReuseAndExpiry
uses a new client after disk expiry. TestRobotsChallengeSkipsHost covers initial
403 and 429 responses. Both remain unchanged.

Push to task/robots-floor triggers the crawler workflow. It runs go test -race ./...
from crawler. The new tests use fake transports and testing/synctest. No local
tests or live crawls. Used gh run watch 51833132556 --interval 15 --exit-status
and gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160246359779/logs.

## Implementation run

Code 068997f, watched with `gh run watch 51834407890 --exit-status --interval 20`.
The race suite passed internal/httpclient in 46.199 seconds. Only internal/seed
failed, at company_names_test.go:73 for onsemi.com. The same failure is present
in base 57b4ed1 run 51833001776. Verified with `gh run view` and
`gh api repos/yashkumarvaibhav/naukri247/actions/jobs/{id}/logs` for jobs
160250413497 and 160246359779 and the base run's test job. No green workflow
run yet. Seed data and validation are outside this change.
