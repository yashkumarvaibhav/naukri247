# Match judge · MA-15

## Progress

Design on task/match-judge. Implementation and synthetic Actions verification follow. No rollout.

## Design

Keep scoring 2 and its filters. At ranking, use answers for the current random key, job text version and judge version. Only a Strong result below 2 (tolerance 1e-9) moves to Good. Keep the percentage and the existing within-band comparison. Share this decision across lists, detail and the digest. Show the mock sentence only on moved jobs.

Build the four lines from registry values and bounded search fields only. Keep relocation in the identity because the training prompt has no relocation line. Keep the account mapping in app. Serialize key rotation and erase both jobs tables on rotation or deletion. Bound outstanding work to 60 per account, highest percentage first. Queue writes run separately from requests. Sweep active and opted-in accounts on catalog refresh. Persist a single two-hour digest deadline for missing answers after a recent run.

Use a single advisory-locked crawler with bounded batches and a durable daily count. Pass only facts and posting fields to a separate offline model over pipes. Validate pins at startup and reject malformed results. Consume a still-current request and write its answer atomically. Test with synthetic data and a fake process in Actions. Default off. Roll out to owner first and disable by restarting with the switch off.
