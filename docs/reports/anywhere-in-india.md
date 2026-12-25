# Anywhere in India

## Progress

Complete on `task/anywhere-in-india`. Last code and test commit `84c2176b438b6d7f370f2f0741bbb260765fe577`.
[API run 51786895251](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51786895251) passed. Later changes are docs only.

One shared whole-entry check gives stated cities named-city credit and skips SQL city comparisons.
Named cities keep their reason. Cityless jobs retain the existing remote and unknown-place rules.
As agreed, each phrase stays one entry with existing normalization and chip formatting.

Run with `git push origin task/anywhere-in-india`. No local builds, tests, databases or live data.
Verified with `gh run watch 51786895251 --interval 60 --exit-status` and `gh run view 51786895251`.
Both scoring paths, SQL parity, paging, alerts and unchanged recorded comparisons passed.
SQL shape is asserted directly. No separate latency benchmark. No open questions.
