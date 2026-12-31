# Empty career-page texts · 2026-12-31

## Progress

Branch `task/empty-texts` starts at `a0ea8d43`. The post-audit revision removes
the external hiring-system route, corrects partial confirmation for identified
JSON listings, reads a single job-owned description and revisits empty HTML
page hits. The shared connector is identical to `origin/main`. No replacement
route, production write, migration, classifier change or deployment.

## What changes on the next crawl

**PhonePe needs one successful list read and zero detail requests** for the
47 clear technical titles in this replay. Its off-origin application links are
kept for applicants. The reader makes no requests to those hosts. The other
67 candidates require more evidence. The earlier estimate based on detail
batches no longer applies.

The owner's live audit counted 121 clear titles at 11 employers. The following
is a separate offline measurement on the seven supplied lists and permitted
saved details. The export has 204 stored empty jobs, three already shown. It
does not carry source IDs or locations. An employer's current rows can differ
from its export and two cities can have the same title. The export column is
context only. No database IDs were matched by title.

| Employer | Export empty | Accepted list rows | Pass initial place and title checks | Get text among candidates | Shown with text | Shown without text | Stay hidden among candidates |
|---|---:|---:|---:|---:|---:|---:|---:|
| PhonePe | 109 | 162 | 114 | 0 | 0 | 47 | 67 |
| Korcomptenz Consultancy | 51 | 71 | 56 | 0 | 0 | 29 | 27 |
| Terralogic Software Solutions | 21 | 23 | 22 | 17 | 16 | 4 | 2 |
| Gnani Innovations | 8 | 5 | 1 | 1 | 0 | 0 | 1 |
| Kalpita Technologies | 6 | 6 | 6 | 6 | 6 | 0 | 0 |
| Teqfocus | 5 | 12 | 6 | 5 | 5 | 0 | 1 |
| Auzmor | 4 | 10 | 4 | 4 | 4 | 0 | 0 |
| **Total** | **204** | **289** | **209** | **33** | **31** | **80** | **98** |

“Shown” estimates eligibility from the saved rows under the existing place,
internal-only and technical checks, including boilerplate observed in the
replay. It assumes a successful list observation and normal publication.
The last three columns partition the 209 candidates. Of 98 hidden candidates,
96 lack decisive evidence without a body and two have text but no clear keep.
Another 80 rows fail initial triage. The reader alone recovered 35 bodies,
including two outside triage. Missing sample files are unknown outcomes.
Existing decisions, other sources, the live resolver, expiry, publication holds
and current employer boilerplate can affect actual visibility. These counts
cannot establish the number of newly visible database rows.

- Terralogic supplied 21 description messages in 26 raw rows. Eighteen belong
  to accepted rows and 17 pass initial triage. Settings remain excluded.
- Kalpita has empty responsibilities beside long skills prose. All six accepted
  rows have text. No employer name or misspelled field name is a rule.
- Teqfocus returned five matching slug details. Auzmor returned all four
  Hyderabad UUIDs and one exploratory sample outside triage. The existing
  grouped reader still selects the largest job array.
- Gnani's code page supplied a local responsibility panel after title and place
  proof. Seven exported titles were absent from the saved list.
- Korcomptenz has no verified detail mapping. The portal uses a separate
  product code. No substitution or workaround was attempted. The generic
  collection route remains subject to robots, proof and the employer budget.

## Confirmation and expiry

CR-17 formerly required text even for an otherwise complete row on a partial
list. A stored empty row also took an early return before the final decision.
Both paths now recognize a current `careerpage` JSON job with source identity,
title, eligible place and a decisive technical title. The initial decision must
be a strong title keep. New rows must also pass the final decision. Stored
empty rows can receive confirmation without rewriting the body or changing
the decision, including when an optional request is refused. A weak title,
department alone, geography rejection or internal-only job cannot use this
exception. An unreadable list never reaches apply.

Keep duplicate and rejected rows as partial evidence. An exact duplicate or
obvious menu item does not itself imply another job is missing. But the
current reader also sees conflicting duplicate IDs, unparseable vacancies
and counts that include unknown rows. Treating all such lists as complete
could close jobs after two observations. The individual confirmation fixes
freshness without claiming coverage. Only observed eligible IDs enter
`ConfirmedPartialIDs`. A missing job receives neither confirmation nor a miss
on a partial list. Complete-list expiry stays unchanged.

The same text gate matters for other readers capable of returning partial
lists with empty bodies, including Keka, Recruitee and Workable. Workday,
Eightfold, Phenom, Freshteam, Oracle, SuccessFactors and Zoho Recruit also
use partial or detail paths where missing text and required-detail failure
must be distinguished. Teamtailor rejects a missing description at parse
time. Generic JSON-LD discovery has separate membership constraints.
No other reader gained the exception.

## Text recovery and page reuse

Choose and identify the list first. Preserve its employer, source ID, place,
apply link and dates. Accept one unambiguous description value, one distinctive
long job-related field, or one known body field inside a single role-owned
object such as `career.content`. Ignore employer, department, form, page and
settings objects. Reject competing bodies or conflicting nested identities.
Do not infer a posting date from recovered text. Classification, extraction,
source updates and expiry fingerprints retain the existing rules.

Only a seeded origin can supply an optional detail. Use the existing robots
and host checks, 40-slot shared employer budget and deferred queue. The
100-link regression makes zero off-origin reads and stops after the first
robots refusal on an eligible origin. A matching ID or title and place proves
a detail. Verified empty JSON answers are cached separately in the existing
board exclusions. Failed, ambiguous and deferred reads remain retryable.
An unchanged list cannot reveal a detail-only edit after a verified empty
JSON response.

For the three HTML employers raised in the audit, inline sections are read
again on every successful list read. Previously a matching stored signature
could suppress the linked page even when the stored text was empty. Both
`page` and `links` now re-read that detail when a slot is available. An
accessible, proved body can fill the job on the next crawl. A populated hit
continues to reuse its signature. This was checked with synthetic repeated
crawls. No additional live employer pages were requested.

## Comparison and checks

The single external program in `/tmp/naukri247-empty` imports the current
reader and a copy of the base careerpage package from
`git archive a0ea8d43 crawler/internal/platform/careerpage`. From that temporary
directory I used `go build -p 2 -o readinput .` and
`./readinput "$R" "$D"` with R the checkout and D the supplied input directory.
The loader used the seven lists and permitted saved employer responses only.
No external hiring-system answers were read in the revised replay.
Results are in `comparison-v2.txt` outside git.

All 289 accepted JSON postings retained their order and all compared fields
outside body, scoped-date flag and detail signature. Six lists remained
partial. Auzmor stayed complete. The base reader supplied zero bodies.
All 12 saved HTML lists and available companion pages under
`crawler/internal/platform/careerpage/testdata/layouts` returned deeply equal
results and equal errors. The 155 postings comprise accordion 7, categories
10, entries 12, featured 26, overlay 1, panels 11, posting 7, query 24,
repeats 2, slides 19, tabs 23 and tiles 13. Embedded sections were reinserted
and there was no live fallback.

Cumulative live research remains 25 requests including robots files.
Counts were careers.gnani.ai 6, careers.teqfocus.com 6, hire.api.auzmor.com 6,
hire.auzmor.com 2, www.korcomptenz.com 2 and korcomptenz.tallite.com 3.
The employer host stopped at a challenge indicator. No additional requests
were made for this revision. Responses stayed outside git.

I ran `gofmt` on edited Go files and `git diff --check`. Builds and test suites
for the repository run only in Actions. Check the final pushed SHA using
`gh run view <numeric-run-id> --json headSha,conclusion,jobs`. The workflow
covers lint, both store partitions, crawl, remaining tests, samples and build.

### Failure evidence

- `18dbeaa0f40961bd8653e87eaea543b2ba7d9585`, run 52973065545, crawl job
  164013524276. The new assertion referenced undefined `store.Posting.Text`
  at careerpage_test.go line 360. Corrected to `Plain` in `9e15139d`.
- `7082f20a20e4b785d951079ba8dd9e3e90593c3c`, run 52973518451, other job
  164015162821. `TestJSONMissingBody` unexpectedly requested items 2, 3 and 4,
  and row 1 returned 0 instead of 407 bytes because its prose also appeared in a
  different row's notes. `fc5d7eb7` isolated the list-only examples with nonroute
  IDs and distinct notes. The repeated company paragraph remains in every row.
  Logs were saved outside the checkout with `gh api repos/{owner}/{repo}/actions/jobs/<job-id>/logs`.
