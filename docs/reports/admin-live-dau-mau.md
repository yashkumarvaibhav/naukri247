# admin-live-dau-mau — Jobs activity

## Progress

- Branch `task/admin-live-dau-mau`, started from `18e59d2`.
- Tested code is `954562d8f1b7f233a173f0183260667354d7f1d8`.
- Collection stays off unless `NAUKRI247_USAGE_ACTIVITY_COLLECTION` is true.
- Verification is synthetic data in GitHub Actions. This handoff does not turn the flag on and does not deploy.

## What changed

Opted-in accounts can be counted once per IST day when they open the Jobs workspace (`/jobs`) or a signed-in job page (`/jobs/<id>`). The row is only the account key and that day. The server chooses both. A second device or a retry on the same day does not add a row.

The account turns this on in Account settings. The choice is off until then, including when the server flag is already true. The flag is read on each request and on the collector. Unset or false means nothing is recorded. While the flag is false, turning the choice on stores only the opt-in.

Prefetch and prerender requests are ignored. The page script does not run for a background list refresh. A failed write does not change the Jobs page.

Turning the choice off deletes that account's days. Deleting the account deletes them too. The existing cleanup drops a day older than 45 IST days and keeps the day that is exactly 45 days ago. Consent changes and writes lock the account row.

The encrypted app backup keeps the opt-in and omits the day, observation and heartbeat rows. The tables are still in the dump, so a restore creates them empty. A dump from before those tables exist still restores.

`GET /api/admin/overview` adds `usageActivity` for the owner only. The dashboard section sits outside the account KPI grid. It names the opt-in population and whether collection has started. A day the server did not fully observe makes its window "Not measured". A fully observed count of zero stays zero. DAU/MAU is "Undefined" when the monthly count is zero.

There is no analytics cookie, no third-party tracker, and no stored search text or profile field. The existing sign-in session is the account.

## Windows

Dates are Asia/Kolkata calendar dates. The report day is the latest IST day that has already ended. The current day is open and is never shown as zero.

- DAU is the report day.
- WAU is the report day and the six IST days before it.
- MAU is the report day and the twenty-nine IST days before it.

A window is measured only when every day in it has an observation row. Heartbeats run about every 10 minutes while the flag is true. A finished day is observed when beats cover its start through its end and no two consecutive beats are more than 25 minutes apart. One missed 10-minute tick still covers the day. A larger hole does not. The flag being false does not insert heartbeats. Expiry still runs.

The audited fixture, read on 2026-12-07 as a completed report day, is DAU 5, WAU 7, MAU 9 and DAU/MAU 5/9. Sign-ups that never open Jobs are not active. Two devices on the same day are one account.

## Production activation

Do these steps only after this branch is reviewed. This handoff does not do them.

1. Deploy with `NAUKRI247_USAGE_ACTIVITY_COLLECTION` unset or `false`. The privacy notice and Account settings go out with that deploy. The owner dashboard says collection has not started, and the windows say Not measured.
2. On a test account, turn Jobs activity on and off. The choice is stored. No activity row is written while the flag is false.
3. When the owner approves recording, set `NAUKRI247_USAGE_ACTIVITY_COLLECTION=true` only in the private API environment and restart the API. Do not set it on the crawler host.
4. The API then writes a heartbeat about every 10 minutes. A day becomes observed only after it has ended and the heartbeats covered it with gaps of at most 25 minutes. Until the first such day, the dashboard stays Not measured. That is not a measured zero.
5. On the next IST morning, the report day is yesterday and the open day is today. Yesterday can be measured, including a measured zero when nobody who opted in opened Jobs. A gap keeps every window that includes that day as Not measured.
6. An opted-in open of `/jobs` or a signed-in `/jobs/<id>` writes one row for that IST day. Another device or a retry does not. Prefetch and list refresh do not. Turning the choice off deletes that account's rows. Deleting the account deletes them. The existing cleanup deletes rows older than 45 IST days.
7. The next encrypted app backup keeps the opt-in and omits activity, observation and heartbeat rows. Run the restore drill. The restored tables are empty, so historical DAU does not survive a restore. Consent does.
8. Leave the flag false until that approval. Do not deploy it from this task.

## Coverage verification

Run these reads only after activation, with the API database role, and do not print account ids. A missing day is a gap. A present day with a count of zero is a measured zero.

```sql
SELECT min(beat_at) AS collection_started_at FROM app.usage_collection_beats;
SELECT activity_day FROM app.usage_observed_days ORDER BY activity_day;
SELECT activity_day, count(*) AS accounts
FROM app.usage_activity_days
GROUP BY activity_day
ORDER BY activity_day;
```

Compare the observed days with the report day, the six days before it, and the twenty-nine days before it. If any of those days is absent, the matching window on `/admin` says Not measured. If they are all present, the counts are measured. The open IST day is not in that check.

## Tests

`UsageActivityIntegrationTest` covers the flag defaulting off, opt-in with no row until the flag is on, one row across two sessions and a retry, rejected prefetch, prerender, extra JSON fields, a missing CSRF header and a foreign origin, withdrawal waiting out an open write, account deletion, the 45-day cutoff, a two-hour hole versus a covered zero, the IST instant on either side of midnight, the audited 5/7/9 counts, ordinary access, a client owner header, a query string, and a usage read failure that leaves the account and catalog blocks in place.

`ops/tests/test-backup-roundtrip.sh` creates the four tables after the older scenarios have already restored a dump that does not have them. The new backup keeps one consent row, copies no activity, observation or heartbeat rows, and the restore drill matches those counts.

The website tests cover the strict overview parser, the section outside the account KPI grid, "Not measured", "0", "5/9" and "Undefined", the privacy sentences, forwarding of the purpose headers, and the owner dashboard at 360 px.

## CI

`task/admin-live-dau-mau` at `954562d8f1b7f233a173f0183260667354d7f1d8`.

- API, including the usage tests, formatting, and the connected privacy and account browser checks: [run 47759971704](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47759971704) on that commit. Passed.
- Web, including the dashboard section and the privacy page: [run 47759559073](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47759559073) on `3c88e4dea5db3ecb739891ed2ed26960e118e021`. Passed. The later commit changes only the API test, so the web workflow did not run again.
- Backup round trip, including the excluded Jobs activity rows: [run 47758476940](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47758476940) on `540e951b26c8b2e82de33ec7f07f8240c7d83ae6`. Passed. Later commits do not change `ops/` or `docs/BACKUP.md`.
