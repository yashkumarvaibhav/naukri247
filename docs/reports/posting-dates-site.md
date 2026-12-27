# Posting dates on the site

## Progress

Complete on the task branch. [API run 52086991516](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52086991516)
passed at `cb66998`. [Web run 52084857402](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52084857402)
passed at `eb04449` with identical web sources. The final report is documentation only.
No PR, merge, deployment, live traffic or live privilege change.

Started on `task/posting-dates-site` at `303aee7`. The first push `b33185d` added
synthetic regressions. Web run 52083122278 failed at test. The JUnit report from
API run 52083122259 identified the missing publication object on the discovery detail.
The first implementation at `9fe638a` passed web run 52083762746. API run
52083762572 exposed an independent tracker test context, the existing judge_state
column grant, an old digest fixture, recorded responses and SQL probes tied to the
old projection, and two failures on 20,005 rows. The next push at `4151e97`
materialized narrow publication keys once per candidate query, bounded the first
page seek on both paths, and added timing, rollback and screenshot coverage.

Web run 52084304592 passed. API run 52084304546 still failed two large
catalog cases. Run 52084857364 completed both raw candidate reads with the
transaction-local planner change but still failed the complete requests.
At `c7e11f5` a bounded ID restriction inside the card date projection removed
both failures. Run 52085493352 passed all 364 Java tests and the role proof
before a later push superseded its connected steps. Run 52086372310 at
`9969dba` removed the planner setting as a comparison and returned both 503s.
`cb66998` restored the same application source as `c7e11f5` and retained the
new timing checks.

## Measured checks

All builds, database fixtures, tests and browser work ran on Actions. Local
work used repository reads and edits, Git, numbered watches and in-memory
inspection of Actions test reports, formatted Java source and artifact entries.
The commands included `git diff --check 303aee7`, `git push origin HEAD:task/posting-dates-site`,
`gh run watch 52084857402 --exit-status --interval 35` and
`gh run watch 52086991516 --exit-status --interval 35`.

[Web run 52084857402](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52084857402)
passed at `eb04449`. The [browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52084857402/artifacts/17966505693)
contains 324 publication PNGs. Open
`test-results/publication-publication-gallery-{dark,light}-{desktop-1280,mobile-360}/index.html`
in the extracted archive. Each index covers eleven fixtures on All jobs, For you,
outage list, saved tracker cards, tracked detail, direct link and outage detail,
plus both views loading and open on a clustered creation date. These are
loopback fixtures rendered with the site templates. The artifact inventory
and Playwright assertions were checked. No local browser was used.

API Actions passed 364 Java tests, fresh schema setup, the API role proof,
connected mobile and desktop flows, production Worker connected checks,
two saved-copy refreshes followed by a jobs-only outage, and Java formatting.
The [test artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52086991516/artifacts/17967546141)
records synthetic elapsed milliseconds in
`publication-cost.txt` alongside the JUnit reports. The fixture has
20,005 candidates and a 20,000 test cap. The full application cap remains
100,000. The tiny and large tests cover different things. `ReadyLimitsTest`
exercises the 100,000-ID snapshot size and eviction budget in memory. No
100,000-row database latency claim follows from this measurement.

| Actions API run | Visible rows | Companion | Ordinary scan | Ready scan | Page seek | Ordinary first page | Ready first page | Browse |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 52085493352 | 20,029 | 277 | 927 | 410 | 192 | 1,242 | — | 705 |
| 52086372310, planner comparison | 20,029 | 258 | 966 | 423 | 193 | HTTP 503 | — | — |
| 52086991516 | 20,005 | 98 | 413 | 205 | 61 | 586 | 285 | 254 |

The latest ordinary and ready first pages met the 800 ms target. An earlier
ordinary page with the same application source exceeded it. These are single
CI samples with different fixture counts. Runner load was not measured. They establish no
percentile or production guarantee. Neither the three-second statement timeout
nor the candidate ceiling was relaxed. The broad query materializes only the
ID, posting and order key for the visible catalog, with a transaction-local
preference against nested loops. Small reads bind their ID arrays separately
inside the date query. No cross-request evidence cache is needed.

## API contract

Signed-in cards, detail, matching cards and extended outage rows add this object.
The same object accompanies a public job in tracker summaries and entries.

```json
{
  "postedAt": null,
  "publication": {
    "kind": "posted",
    "source": "relative",
    "value": "2026-11",
    "precision": "month",
    "approximate": true
  }
}
```

- Read the effective kind and source from 048. Preserve its UTC absolute display
  day, India-relative day, week, month or year. A partial period has no day.
  Keep job-specific heading and metadata dates, Lever and employer creation dates
  and legacy timestamps selected by the writer. A null fact with a timestamp has
  source `legacy.posted_at`. A missing timestamp and fact yields discovery.
  A late date falls back to original discovery. Modification and confirmation
  timestamps play no role. The browser never derives a relative date again.
- A confirmed `posted` row requires a non-null effective time, no approximation,
  no cluster and no late day. The SQL projection also requires posted-within
  eligibility to populate `postedAt` and the opening. Freshness eligibility gates
  primary order. Both notification paths also require newness eligibility.
  Clustered creation produces `online_since` even with a populated raw timestamp.
  Original `first_seen` displays in India. A closed or unavailable tracker job
  has null evidence. Old missing dates stay unavailable. A title/company-only
  signed-out preview remains private by design. No structured datePosted is emitted.
- Confirmed order uses epoch microseconds plus 2 × 10^16. Remaining evidence uses
  a calendar prefix plus 10^16, with omitted units padded with zeros for
  comparisons only. These are numeric sort keys only. Both break ties by descending
  numeric ID. Older unshifted browse cursors restart. Browser page numbers follow
  the returned previous cursor. Profile snapshots still pin IDs, scores, search day,
  sort and filters. Pages reread visible evidence. Replacing a list or switching
  views clears prefetched details. The next full ranking reflects corrections.
- SF-4 retains the inclusive UTC midnight boundary N days before the search date
  and excludes later days. It runs before candidate and digest limits. Ranking
  keeps match bands and the existing Best match percentage. The refresh prompt
  requires an ID above the snapshot watermark with discovery and posting after
  the snapshot. Digest candidates require discovery and posting after consent
  and an ID inside the uncovered interval. The checkpoint covers ineligible
  IDs too. Reclassification cannot reopen a completed window.
- The new Worker requests `X-Naukri247-Publication: 1` for the authenticated outage
  catalog. The API validates the fenced bytes before deriving a strict ten-field
  legacy representation and its own SHA-256 for earlier Workers. An existing
  old file can be re-exported at the same qualifying refresh. The 20,000-row
  and 8 MiB bounds still include JSON overhead. More bytes per job can reduce
  the number saved. Health, last checked, age cutoffs and hold revisions remain
  independent. No per-job network reads were added.

## Rollout and rollback

These are instructions for a separately authorized release. No live grants were made.

1. Confirm the final 048 definition, including date_period, and complete the
   original closed-role proof before expanding access. Leave recovery and
   cluster-producing writer changes off. Use the existing API login and the
   jobs owner. Keep the original API available until the new reader is verified.
2. Stage the dual-reading Worker first. Prepare the API policy in
   `api/verify-publication-role.sql`. The existing `ops/verify-api-role.sql`
   rejects any second jobs function. Use it in the original privilege state
   only. The active 048 state requires the expanded proof. Do not rerun old
   provisioning against that state.
3. As the jobs owner apply the following in one transaction. No table-wide
   SELECT, raw timestamp, private relation, cluster view or undo access is needed.

```sql
BEGIN;
GRANT EXECUTE ON FUNCTION jobs.creation_day_threshold() TO naukri247_api;
GRANT SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
  first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
  posted_within_eligible,freshness_eligible,newness_eligible,date_period)
  ON jobs.published_job_dates TO naukri247_api;
COMMIT;
```

4. As the API login run the publication verifier with stop-on-error. If it fails,
   stop the cutover and remove the grants below. Confirm both ordinary and ready
   reads on the new binary. Drain old API processes and digest publishers before
   enabling new evidence. Restart to discard old rankings. Replace the saved copy
   successfully before relying on the new dates offline. Check a fresh page,
   forward and backward paging, tracker, both outage representations, filters
   and the alert checkpoint before authorizing recovery.
5. For a web rollback, the previous Worker can still request the legacy copy.
   For a writer rollback retain the effective API and additive schema. After
   cluster classification, keep a date-aware reader and pause deliveries if
   it is unavailable. An old API can show raw clustered dates and cannot read
   extended files. Only return to it after restoring a compatible data state
   and a separately validated matching old catalog and fence, or regenerating
   a compatible copy under the same visibility controls. Never restore a stale
   hold revision. Drain every reader of 048 before removing privileges.
6. As the jobs owner revoke in reverse order. Verify the original role as the
   API login, including denial of both new accesses. Leave migration 048 installed.

```sql
BEGIN;
REVOKE SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
  first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
  posted_within_eligible,freshness_eligible,newness_eligible,date_period)
  ON jobs.published_job_dates FROM naukri247_api;
REVOKE EXECUTE ON FUNCTION jobs.creation_day_threshold() FROM naukri247_api;
COMMIT;
```

## Limits

There is no historical publication column on the retained tracker snapshot.
Keeping a publication label after withdrawal would need a separate storage
decision. No schema change is needed for current public openings. This work
does not recover source data, establish live coverage or validate production
latency. It leaves the writer and all baseline reader fixtures untouched.
