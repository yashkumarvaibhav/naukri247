# 05c — For you

Branch `task/05c-for-you`, based on `50715da` on 2026-12-03.

## Progress

- Merged the audited private matching API `031d303`, fresher filter `826c8bf`, Workday pacing
  `bf77444`, and catalog freshness `e03be89`, in that order. The integration merge is `867f10b`.
- Reconciled the crawler's migration assertion through 016 and combined the three read-only views
  in the API-role checks. Web, crawler and ops passed on the merge.
- The first API run returned 503 on five matching fixture cases. The 03i card mapper expected the
  fresher reason, which was absent from the 014 matching projection. `7ecbc4e` reads that reason from
  the existing 016 view when building the ranked page. The migration files retain their audited contents.

## Integration evidence

- [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508699)
- [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508650)
- [Ops](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508616)
- [Initial API failure](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508623)
- [API rerun with the projection fix](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036950671)

## Release order

During an authorised release, apply crawler migrations 013, 014 and 016 before starting the API jar.
Run the normal migration sequence, including 015 where needed. Confirm the API can read the three
published views, install the jar and check its health and candidate SHA, then release the Worker
from that same candidate. Use the crawler build with 02f Workday pacing and the 02d freshness writer
on Mudit's server once 013 is present. The catalog age advances after a qualifying crawler pass.

All validation runs in GitHub Actions. This task uses the branch CI fixtures.
