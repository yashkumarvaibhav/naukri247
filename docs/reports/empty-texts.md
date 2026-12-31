# Empty career-page texts · 2026-12-31

## Progress

Branch `task/empty-texts` starts at `a0ea8d43`. Regression tests preceded the reader
changes. Saved-input comparison completed against the base. The [branch workflow](https://github.com/yashkumarvaibhav/naukri247/actions/workflows/crawler-task.yml?query=branch%3Atask%2Fempty-texts)
runs the crawler checks on the push containing this report. No deployment, migration,
database access, classifier change or production backfill.

## What the samples prove

The owner counted 244 empty jobs across 16 employers, 11 shown. The supplied export
contains 204 from seven employers, three shown. Each original reader result had zero
texts. “Accepted” counts rows after the existing list selection, validation and
deduplication, before India and title checks. “Eligible” applies those two checks.
“Overlap” counts case-insensitive title matches with the export, consuming each
export row once. The export has internal IDs but no source keys or locations.
Overlap cannot prove which database rows would change.

| Employer | Export empty | Accepted before and after | Eligible | Texts recovered | Eligible with text | Overlap |
|---|---:|---:|---:|---:|---:|---:|
| PhonePe | 109 | 162 | 114 | 1 | 1 | 1 |
| Korcomptenz Consultancy | 51 | 71 | 56 | 0 | 0 | 0 |
| Terralogic Software Solutions | 21 | 23 | 22 | 18 | 17 | 16 |
| Gnani Innovations | 8 | 5 | 1 | 1 | 1 | 1 |
| Kalpita Technologies | 6 | 6 | 6 | 6 | 6 | 6 |
| Teqfocus | 5 | 12 | 6 | 5 | 5 | 5 |
| Auzmor | 4 | 10 | 4 | 5 | 4 | 4 |
| **Total** | **204** | **289** | **209** | **36** | **34** | **33** |

- **Terralogic** has 21 message objects among 26 raw rows. Five lack a description.
  The existing list accepts 23, including 18 with recoverable messages. Nested
  application settings supply no text.
- **Kalpita** has an empty responsibilities field beside long skills prose. The
  fallback looks for a single job-related value of at least 200 bytes and 20 words,
  with duty or skills evidence. It excludes metadata, repeated copy and settings.
  Neither this field's spelling nor the employer is a rule.
- **PhonePe** links to SmartRecruiters. Both supplied answers occur beyond the first
  40 requests. A second offline pass rotated the full list by 150 raw rows and
  matched results back by unchanged source ID. The technical ad gave 4,646 plain
  characters after HTML conversion and omission of the company section. The other
  ad gave zero. One positive example cannot estimate the other jobs' coverage.
- **Teqfocus** supplied five matching detail IDs at the jobs collection plus slug.
  **Auzmor** supplied five matching UUIDs via the grouped careers API, including all
  four Hyderabad roles. The fifth was an exploratory sample outside triage. Identical
  titles also occur in another country. The existing grouped reader selects the
  largest array. This task leaves that selection unchanged.
- **Gnani** uses an application page keyed by code. The matching title, place and
  local responsibilities panel produced 2,643 characters for the eligible row.
  Seven exported titles were absent from this saved list.
- **Korcomptenz** remains unverified. Its list has a job ID, an empty job code
  and no body. The linked portal's script uses a separate product code and a POST.
  No matching detail was available to prove the mapping. The generic collection
  reader may try one same-origin item GET per eligible row under budget. There is
  no portal-specific POST, code substitution or challenge workaround.

## Next crawl and decision

The reader binds recovery to the winning array after identity, place and date
extraction. Recovered prose is excluded from the later date-label fallback. The
source ID, apply URL, employer, posting evidence and locations stay with the list.
The normal source update and 90-day expiry fingerprint checks still apply.

List text needs no requests. For missing text the reader uses a unique linked ad,
same-origin detail, or a single route derived from the collection and a safe key.
A matching job identifier or matching title and place is required. A slug alone
cannot prove identity. The shared SmartRecruiters decoder checks the linked ID,
ignores company-only copy and returns only text to this reader.

An old empty row has no completed empty-response marker. Even a matching stored
signature only suppresses a successful read when the stored body is populated.
The next eligible run therefore reads the detail. A proved empty answer writes
a separate `json-empty:` signature in the existing board exclusions. A changed
row, target or rules version invalidates it. A completed filtered decision can
also be reused. A detail-only edit invisible on the list will not refresh a
cached empty answer. Unproved replies and failures remain retryable.

The queue puts deferred IDs first. With 40 slots per employer, **three successful
crawls** cover 109 distinct targets (40 + 40 + 29), or the 114 eligible saved
rows (40 + 40 + 34) if all are routable. Refusals, timeouts, retries, competing
boards and changes can extend that schedule. Existing host pacing, public-peer
checks and stops still apply. A failed read keeps list presence, bypasses a
stored row rewrite and cannot supply a negative classification. Partial lists
retain their existing confirmation restrictions.

A proved body goes through the normal place checks, employer boilerplate removal,
classification and extraction. All 34 eligible positive samples passed individual
offline classification. Live decisions depend on employer boilerplate and other
source evidence. A keep updates the existing source. A rejection records a scope
decision for an existing source without inserting a job or replacing its stored
body. A sibling's stronger keep can still prevail. Visibility is not guaranteed.

## Comparison and checks

The single external input reader in `/tmp/naukri247-empty` imports the current
reader and a copy of the base careerpage package from
`git archive a0ea8d43 crawler/internal/platform/careerpage`. From that temporary
directory I used `go build -p 2 -o readinput .` and
`./readinput "$R" "$D"` with R the checkout and D the supplied input directory.
The loader only reads saved files. The output is in `compare.txt` there.

All 289 JSON postings retained their order and all compared fields outside body,
scoped-date flag and detail signature. Six lists remained partial. Auzmor stayed
complete under the previous selection logic. All 12 saved HTML lists and their
available companion pages under `crawler/internal/platform/careerpage/testdata/layouts`
returned deeply equal results and equal errors. The 155 postings comprise
accordion 7, categories 10, entries 12, featured 26, overlay 1, panels 11,
posting 7, query 24, repeats 2, slides 19, tabs 23 and tiles 13. This comparison
used saved page content, with embedded sections reinserted, and no live fallback.

The 25 research requests include robots files and the earlier session's 17 reads.
Counts were careers.gnani.ai 6, careers.teqfocus.com 6, hire.api.auzmor.com 6,
hire.auzmor.com 2, www.korcomptenz.com 2 and korcomptenz.tallite.com 3. The
employer host stopped at a challenge indicator. No automatic redirect following.
Saved responses stayed outside git. No requests to the other nine employers.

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
