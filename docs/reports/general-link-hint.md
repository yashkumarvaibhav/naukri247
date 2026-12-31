# General Apply links

## Progress

Tests first in c0e94b95. Implementation pushed. Actions verification in progress.

## CI diagnostics

- 21e26c46b23eadbc1cf093a741bb2cc1e62fdee1, web run 52985640044, web / preview job 164055349564.
  The mixed openings assertion at facts.test.ts line 451 counted both aria-label and visible link text.
  Count visible labels independently and assert the accessible label separately.
- Same SHA, API run 52985639955, core job 164055350656. The formatted-source artifact
  wrapped one assertion at MatchingJobsIntegrationTest.java line 164. Applied the CI version
  before the final format gate. Strengthened the benchmark to require every measured link to qualify.

## Design and rights

The crawler already clears the CR-8 identity for shared links in `crawl/convert.go`.
Migration 053 checks the source rows still attached to each published job. One careerpage
row must match the nonempty published Apply URL. Every normalized address must be empty.
RippleHire keeps the job in a fragment, so either that platform or a RippleHire fragment URL
vetoes the hint. An unrelated override or a source with no target cannot establish the fact.

The security-barrier view `jobs.published_careers_pages` grants only
`SELECT (id, apply_url)` to `naukri247_api` if present. Both values are already public
to that role through `published_jobs`. Membership supplies the fact. The URL lets the API
discard a result if a crawl or staff edit changed the target between reads. No table grant,
source access, new function, backfill, index or list query change is required.

`Jobs.job` batches the selected ID and up to ten displayed opening IDs, deduplicated.
The lateral query uses the ID and existing job_sources_job index. A failed optional
read discards the batch. Only literal `careersPage: true` survives the detail parser.
The main link describes itself through the small note. Each affected opening carries
“· Careers page” in the visible and accessible link text, even when the selected job is
direct. Show more appends these rows without repeating the sentence. The note wraps
and the header can scroll at 60% of viewport height to keep the body reachable.

## Rollout and way back

Apply 053 with the existing migration runner. A missing API role at migration time
requires the same column grant when provisioned. The old site ignores the field.
The old API, a saved copy without the field, a missing grant or a missing view leaves
the page unchanged. Reinstating the grant or view works on the next detail read.
To disable only the hint, revoke the column grant. For full rollback as the jobs owner
use the following transaction after stopping concurrent migrations.

```sql
BEGIN;
DROP VIEW IF EXISTS jobs.published_careers_pages;
DELETE FROM jobs.schema_migrations WHERE version='053';
COMMIT;
```

The next normal migration run would recreate the view if 053 remains in the release.
No job data needs restoration. An unverified direct address cannot be recovered from
a shared application page by this change. No live catalog counts were checked.

## Timing correction

91d075e365c0a594dfd2e8a96ebc9be538c2a02d, API run 52985920438, api / core job
164058906598, MatchingJobsIntegrationTest.broadReadyPublicationBudget. The view query
measured 3,003,434 ns median for one positive destination, exceeding 2,000,000 ns.
Moved the same publication check behind a boolean function with a reusable generic
plan and a single EXECUTE grant. The original timing assertion remains in force.
