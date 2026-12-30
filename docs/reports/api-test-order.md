# API test order

## Progress
Confirmed eb3d250e589bcb21af57a57eb5b69f15112d377b, run 52804984321, api / core
163455863973, CandidateTransferProbe.measureSize:100 expected 2065, found 2051.
MatchingJobsIntegrationTest ran 11th before JobsIntegrationTest (19th), versus
39th after JobsIntegrationTest (18th) in 52798908544 core 163431007246.

## Fixture and audit

The API test trees match across those runs. AccountIntegrationTest deletes jobs
1930001 and 1930002 but leaves Tracker Fixture Co and Closing Fixture Co boards.
JobsIntegrationTest.seed calls JobSeed.seed, which truncates companies with
CASCADE and replaces those two with 14 distinct companies' CI boards for
9001–9026, the unchecked company's CI board and its paused Workday board.
That is a net 14. AlertPublisher, MailRequests and AdminSuite clean their own
boards. Matching adds one CI board for job 100001's company in either order.

CandidateTransferProbe now counts all boards for that company, including any
unexpected extra. It requires 2,049 then one, retaining global totals in
publication-transfer.txt. ConfirmationProbe still requires exactly 2,048 inserts
and 98,304 sources, with matching delete checks. No changes to 100,000 jobs,
rounds, timed loops or limits.

Other shared database checks reviewed and left unchanged:

- Account truncates account tables with cascades before each test. UsageActivity
  clears observations, beats and gaps and reads the current user population.
- Jobs owns its seeded IDs and 24 published rows. Matching fills from the current
  published count, checks canonical IDs and deadlines, and restores the marker.
  Jobs deletes its temporary vector and AlertPublisher deletes its vector jobs.
- AdminOverview derives catalog and coverage totals from SQL. AdminOnlyOwner
  compares before and after counts and tests access on 9001 without requiring
  that job to exist. AdminSuite uses fixture IDs, domains and audit reasons.
- AlertLink, AlertPublisher and MailRequests use test users. Publisher and mail
  reset the singleton budget and AdminOnlyOwner saves and restores it.

## Actions
Push to task/api-test-order for api (task), including Maven verify in api / core.
Compare the numbered Surefire Running lines in the core job logs.

- 5a1da475, 52809132859 green. Core 163466029361 ran Matching first,
  Jobs 19th. 389 Surefire tests passed. Transfer totals 2,049 → 1.
- a87ac3e6, 52811696724 green. Core 163474836075 ran Matching 40th of 40,
  Jobs 18th. 389 Surefire tests passed. Transfer totals 2,065 → 17.

Both artifacts record three rounds per size. Sources fell from 198,304 to
100,000 first and 198,307 to 100,003 late. Both runs checked 100,000 jobs.
The final push removes the temporary JUnit class orderer and annotation.
