# admin-live-dau-mau — Jobs activity

## Progress

- Branch `task/admin-live-dau-mau`, started from `18e59d2`.
- The scheduled canary stores a probe id and is acknowledged only when the collector commits that request. An ordinary heartbeat cannot certify a failed route. A committed canary still counts when the HTTP response is lost. The tested code is `2ec6f8b7a296ce56796d459d56e75f95f0a06054`.
- Collection stays off unless `NAUKRI247_USAGE_ACTIVITY_COLLECTION` is true.
- Verification is synthetic data in GitHub Actions. This handoff does not turn the flag on, does not deploy, and does not merge.

## What changed

Opted-in accounts can be counted once per IST day when they open the Jobs workspace (`/jobs`) or a signed-in job page (`/jobs/<id>`). The row is only the account key and that day. The server chooses both. A second device or a retry on the same day does not add a row.

The account turns this on in Account settings. The choice is off until then, including when the server flag is already true. The flag is read on each request and on the collector. Unset or false means nothing is recorded. While the flag is false, turning the choice on stores only the opt-in.

Prefetch and prerender requests are ignored. The page script does not run for a background list refresh. It reads the account choice first and sends the activity request only when that choice is on and the server flag is on. A failed check or a failed write does not change the Jobs page.

Turning the choice off deletes that account's days. Deleting the account deletes them too. The existing cleanup drops a day older than 45 IST days and keeps the day that is exactly 45 days ago. Consent changes and writes lock the account row. Each opt-in stores the current recording generation. The generation row is omitted from the logical backup. After that restore the application mints a newer generation, the restored choice does not match, and counting stays off until the account opts in again.

The encrypted app backup keeps the opt-in, the collection-start marker and the synthetic witness marker. It omits activity days, observation, intake gaps, heartbeats and the recording generation on every dump, including when those tables appear during the dump. The tables are still in the dump, so a restore creates the excluded ones empty. A dump from before those tables exist still restores. The witness account is excluded from DAU, WAU, MAU and the owner account totals.

`GET /api/admin/overview` adds `usageActivity` for the owner only when the request carries `X-Naukri247-Overview: 2`. The Worker sets that header. Without it the previous JSON shape is unchanged, and the current Worker still shows the account figures with the usage section unavailable. The dashboard section sits outside the account KPI grid. It names the opt-in population and the stable collection start. A day the server did not fully observe makes its window "Not measured". A fully observed count of zero stays zero. DAU/MAU is "Undefined" when the monthly count is zero. The observed days and the three counts come from one repeatable-read snapshot.

There is no analytics cookie, no third-party tracker, and no stored search text or profile field. The existing sign-in session is the account.

## Windows

Dates are Asia/Kolkata calendar dates. The report day is the latest IST day that has already ended. The current day is open and is never shown as zero.

- DAU is the report day.
- WAU is the report day and the six IST days before it.
- MAU is the report day and the twenty-nine IST days before it.

A window is measured only when every day in it has an observation row. While the flag is true, about every 10 minutes the API runs the activity insert. That insert, including one for an account with no matching consent, does not write a heartbeat. When `NAUKRI247_USAGE_ACTIVITY_ROUTE` is set, the API stores a probe id on the synthetic witness and posts one authenticated opt-in request, carrying that id, through that Worker origin. The collector acknowledges the id only when this witness's request commits. Another account's heartbeat does not. A committed acknowledgement still counts when the HTTP response is lost. If this request never commits, the check records an intake gap. A heartbeat is written only when the collector receives a request for an account whose opt-in matches the current generation. The synthetic witness is excluded from the usage counts and the owner account totals. A finished day is observed when those heartbeats cover its start through its end, no two consecutive beats are more than 25 minutes apart, and no intake gap falls inside the day. One missed 10-minute tick still covers the day. A larger hole, a failed insert, or a broken activity route does not. A healthy database probe cannot close the day as a measured zero. A covered day with no real opted-in activity stays zero. The flag being false does not insert heartbeats. Expiry still runs. The collection-start value is written on the first successful intake and is not moved when older beats expire.

The audited fixture, read on 2026-12-07 as a completed report day, is DAU 5, WAU 7, MAU 9 and DAU/MAU 5/9. Sign-ups that never open Jobs are not active. Two devices on the same day are one account.

## Production activation

Do these steps only after this branch is reviewed. This handoff does not do them.

1. Deploy with `NAUKRI247_USAGE_ACTIVITY_COLLECTION` unset or `false`. The privacy notice and Account settings go out with that deploy. The owner dashboard says collection has not started, and the windows say Not measured.
2. On a test account, turn Jobs activity on and off. The choice is stored. No activity row is written while the flag is false.
3. Before reactivation, leave `NAUKRI247_USAGE_ACTIVITY_COLLECTION` false and leave `NAUKRI247_USAGE_ACTIVITY_ROUTE` unset. Do this check first, including after a restore, and do not turn collection on until it passes.
   - Azure point-in-time recovery restores consent, activity and the generation row together, so a withdrawn choice can match again. Bump the generation (`UPDATE app.usage_recording_generation SET generation = generation + 1 WHERE id`) so a withdrawn choice cannot resume, or confirm each account has opted in again. Confirm the route you will set is the public origin and has no path, query, or userinfo.
   - A logical restore does not need that bump. The generation rows were omitted, the application mints a newer generation, and the restored opt-in does not record until that account opts in again. Activity rows were omitted, so historical DAU does not come back.
4. When the owner approves recording, set `NAUKRI247_USAGE_ACTIVITY_COLLECTION=true` and `NAUKRI247_USAGE_ACTIVITY_ROUTE` to the public origin, only in the private API environment, and restart the API. Do not set either on the crawler host.
5. The API then checks the activity insert about every 10 minutes. It writes a heartbeat only when the collector commits an opted-in request. The scheduled check is acknowledged only for the probe id on that request. Another account's heartbeat does not acknowledge it, and a committed acknowledgement still counts when the response is lost. A database insert that matches no consent does not count as that delivery. A day becomes observed only after it has ended, those heartbeats covered it with gaps of at most 25 minutes, and no intake failure was recorded inside it. Until the first such day, the dashboard stays Not measured. That is not a measured zero. The synthetic witness is not a reported account.
6. On the next IST morning, the report day is yesterday and the open day is today. Yesterday can be measured, including a measured zero when nobody who opted in opened Jobs. A gap, or a day whose Worker route never delivered, keeps every window that includes that day as Not measured.
7. An opted-in open of `/jobs` or a signed-in `/jobs/<id>` writes one row for that IST day. Another device or a retry does not. Prefetch and list refresh do not. Turning the choice off deletes that account's rows. Deleting the account deletes them. The existing cleanup deletes rows older than 45 IST days.
8. The next encrypted app backup keeps the opt-in, the collection-start marker and the witness marker, and omits activity, observation, intake-gap, heartbeat and recording-generation rows. Run the restore drill. The excluded tables are empty. Do not deploy the flag from this task.

## Coverage verification

Run these reads only after activation, with the API database role, and do not print account ids. A missing day is a gap. A present day with a count of zero is a measured zero.

```sql
SELECT started_at AS collection_started_at FROM app.usage_collection_start;
SELECT activity_day FROM app.usage_observed_days ORDER BY activity_day;
SELECT gap_at FROM app.usage_intake_gaps ORDER BY gap_at;
SELECT activity_day, count(*) AS accounts
FROM app.usage_activity_days
WHERE user_id NOT IN (SELECT user_id FROM app.usage_intake_canary)
GROUP BY activity_day
ORDER BY activity_day;
```

Compare the observed days with the report day, the six days before it, and the twenty-nine days before it. If any of those days is absent, or an intake gap falls inside one of them, the matching window on `/admin` says Not measured. If they are all present and none contains a gap, the counts are measured. The open IST day is not in that check. `collection_started_at` stays at the first successful intake after older beats expire.

## Tests

`UsageActivityIntegrationTest` covers the flag defaulting off, opt-in with no row until the flag is on, one row across two sessions and a retry, rejected prefetch, prerender, extra JSON fields, a missing CSRF header and a foreign origin, withdrawal waiting out an open write, withdrawal committed between the coverage read and the 1/7/30 counts, account deletion, the 45-day cutoff, a two-hour hole versus a covered zero, a failed insert that does not become a measured zero, a collection-start value that stays after the beats are deleted, a restored pre-withdrawal opt-in that does not record until a fresh opt-in, a broken activity route that leaves the day unobserved while the database probe succeeds, a failed canary that records a gap while an ordinary opted-in request commits a heartbeat, a committed canary acknowledged after the HTTP response is lost, a delivered quiet day measured as zero with the synthetic witness excluded from the usage counts and the owner sign-in, signup and verified totals, the IST instant on either side of midnight, the audited 5/7/9 counts, ordinary access, a client owner header, the overview version header, a query string, an older response shape with no usage field, and a usage read failure that leaves the account and catalog blocks in place.

`browser/usage-intake.spec.ts` runs in the connected API job, including the production Worker build. The database probe posts to a route that does not forward, and that leaves no heartbeat. The browser then posts the synthetic witness session through the deployed Worker. That delivery writes a heartbeat, and the witness is not in the counted rows.

`ops/tests/test-backup-roundtrip.sh` restores a dump from before the usage tables exist, with the exclude flags already on that dump. The later backup keeps one consent row, the collection-start marker and the witness marker, copies no activity, observation, heartbeat, intake-gap or recording-generation rows, and the restore drill matches those counts.

The website tests cover the strict overview parser, a payload without `usageActivity`, the section outside the account KPI grid, "Not measured", "0", "5/9" and "Undefined", the privacy sentences, forwarding of the purpose headers, the Worker-set overview header, the Jobs request gated on the effective opt-in and server flag, and the owner dashboard at 360 px.

## CI

`task/admin-live-dau-mau`. The tested code is `2ec6f8b7a296ce56796d459d56e75f95f0a06054`. API, including the connected browser checks, ran on that commit. Web ran on `5e724bcb4d22188c687c5f540010127ea769592c`; the only commit after it changes the API test and does not change `web/`. The backup round trip was run on `b4f1dd9db452963c82e938c54263508f37c43b2a`. Later commits do not change `ops/`, `docs/BACKUP.md`, or the ops workflow. This report commit does not change those files.

- API, including the usage tests, formatting, the connected Worker delivery, and the production Worker build: [run 47795479187](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47795479187) on `2ec6f8b7a296ce56796d459d56e75f95f0a06054`. Passed.
- Web, including the dashboard section, the probe header forward, the missing usage field, and the gated Jobs request: [run 47795058945](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47795058945) on `5e724bcb4d22188c687c5f540010127ea769592c`. Passed.
- Backup round trip, including unconditional excludes for activity, observation, heartbeats, intake gaps and the recording generation, and the retained witness marker: [run 47781927186](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47781927186) on `b4f1dd9db452963c82e938c54263508f37c43b2a`. Passed.
