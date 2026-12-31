# General Apply links

## Progress

Complete on task/general-link-hint from 71b148ff. Tests first in c0e94b95. All four applicable Actions workflows passed on the revisions below. No deployment.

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

Migration 053 revokes PUBLIC access and grants only
`EXECUTE ON FUNCTION jobs.careers_page(bigint,text)` to `naukri247_api` if present.
This stable, owner-executed function fixes the search path to pg_catalog, qualifies
all relations and uses static SQL with a reusable plan. It returns only a boolean.
The supplied ID and URL must still match `jobs.published_jobs`, so hidden jobs and
changed targets cannot supply a positive result. No source access, table grant,
backfill, index or list query change is required. The two role verifiers allow
only this additional signature and reject PUBLIC or grant-option access.

`Jobs.job` batches the selected ID and up to ten displayed opening IDs, deduplicated.
One query passes paired IDs and URLs for indexed checks. A failed optional
read discards the batch. Only literal `careersPage: true` survives the detail parser.
The main link describes itself through the small note. Each affected opening carries
“· Careers page” in the visible and accessible link text, even when the selected job is
direct. Show more appends these rows without repeating the sentence. The note wraps
and the header can scroll at 60% of viewport height to keep the body reachable.

## Rollout and way back

Apply 053 with the existing migration runner. A missing API role at migration time
requires the same EXECUTE grant when provisioned. The old site ignores the field.
The old API, a saved copy without the field, a missing grant or a missing function leaves
the page unchanged. Reinstating the grant or function works on the next detail read.
To disable only the hint, revoke that EXECUTE grant. For full rollback as the jobs owner
use the following transaction after stopping concurrent migrations.

```sql
BEGIN;
DROP FUNCTION IF EXISTS jobs.careers_page(bigint,text);
DELETE FROM jobs.schema_migrations WHERE version='053';
COMMIT;
```

The next normal migration run would recreate the function if 053 remains in the release.
No job data needs restoration. An unverified direct address cannot be recovered from
a shared application page by this change. No live catalog counts were checked.

## Timing correction

91d075e365c0a594dfd2e8a96ebc9be538c2a02d, API run 52985920438, api / core job
164058906598, MatchingJobsIntegrationTest.broadReadyPublicationBudget. The view query
measured 3,003,434 ns median for one positive destination, exceeding 2,000,000 ns.
Moved the same publication check behind a boolean function with a reusable generic
plan and a single EXECUTE grant. The original timing assertion remains in force.

## Verification

Builds, tests, database fixtures and browser captures run only on GitHub Actions.
Push the changes together on a task branch to exercise the existing path filters.
The web workflow runs unit tests, type checking, the build and Playwright. The API
workflow runs Maven verify against isolated roles and synthetic data, plus the
connected browser checks. Crawler covers migration order and existing behavior.
The ops workflow checks the existing role and backup tooling. No live service or
personal data was used.

The benchmark isolates the added detail call, including JDBC, result handling and
marking the returned maps. It uses the existing 100,000-job fixture after the original
list and detail timings. For one and eleven distinct positive links it discards five
warmups, checks every result and requires the upper median of 30 samples to be at most
2,000,000 ns. This measures warm Actions database calls. It cannot guarantee every
individual request or the production network latency.

1f7910ba8ee7ae2459eaed1aa614e43c339846ba, API run 52988581828, api / core job
164065830471. The benchmark passed at 325,187 ns for one and 1,073,744 ns for eleven.
JobsIntegrationTest.apiLoginReadsOnlyTheJobsViewsAndCannotWrite line 1871 rejected
the newly granted function. Updated its exact signature list and added positive
EXECUTE, negative grant-option, PUBLIC and nonexistent-job checks.

## Actions evidence

The last implementation SHA is `1f7910ba8ee7ae2459eaed1aa614e43c339846ba`.
The follow-up `abbff98da624b002e9bf50385c82376c4b67497f` changed only
`JobsIntegrationTest.java`, SPEC and this report. Only API CI matched that push.
The website, migration, production Java and both role verifiers stayed byte-identical.

| Scope | Run | Evidence |
|---|---|---|
| Web | [52988581869](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52988581869) | Passed unit, type, build and browser checks. Apply URL, accessible description, fit and long title in both states. |
| Crawler | [52988581855](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52988581855) | Passed all seven jobs, including both store partitions. |
| Ops | [52988581858](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52988581858) | Passed. |
| API | [52990213131](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52990213131) | All six jobs passed, including the five browser jobs. Core covered role isolation, CI formatting and 71 matching jobs plus 32 jobs integration tests, no failures or skips in either class. |

The [Surefire artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52990213131/artifacts/18340273630)
records 324,450 ns for one destination and 1,266,887 ns for eleven in the
MatchingJobsIntegrationTest XML. Both pass the unchanged 2 ms threshold.

[Browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52988581869/artifacts/18340056530)
`naukri247-preview-browser-1f7910ba8ee7ae2459eaed1aa614e43c339846ba`
contains all twelve `apply-{general,direct}-{360,768,1280}-{light,dark}.png`
captures. Verified the files against the earlier gallery and inspected examples at
each width. The standard retention period is seven days.

Local work used Git, file inspection and editing, and GitHub CLI for CI evidence.
No local tests or builds. Commands for the final runs included

```sh
git diff --check 71b148ff
git push origin task/general-link-hint
gh run watch 52988581869 --interval 40 --exit-status
gh run watch 52988581855 --interval 40 --exit-status
gh run watch 52988581858 --interval 40 --exit-status
gh run watch 52990213131 --interval 45 --exit-status
gh api repos/{owner}/{repo}/actions/artifacts/18340056530/zip > gallery.zip
gh api repos/{owner}/{repo}/actions/artifacts/18340273630/zip > test.zip
```
