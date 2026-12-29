# Publication date visibility cost

## Progress

- Started from `b07923ef481cfdff8c72e792e8d6ae5b2c306265` on `task/posting-dates-view-cost`.
  [API 52431574484](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484)
  and [artifact 18107082686](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484/artifacts/18107082686)
  show the broad ready failure at 2,248 ms and 100,001 lateral source lookups.
- Tests first. Compare ordered bags against Browse, simulate an IST rollover without
  writing data between reads and probe missing and incomplete ready views. After
  the unchanged ready measurements, compare ordinary rankings, every candidate
  and keyed plans on the same data.
- Tests `923a60660bbe8042050fb682ca772ed0c579b753`. [API 52437594321](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594321)
  failed only the 1,500 ms assertion. [Artifact 18109617679](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594321/artifacts/18109617679)
  shows 1,718.5 ms. The 20-ID range repeated all 100,001 board probes.
  Round one extends the single-ID plan guard to that range and takes the ID
  from the facts side of the equality so both filters can reach the barrier.
  Applied the Java line wrap shown by the CI formatter.
  [Crawler 52437594194](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594194) passed.
- Round one `100cfee30177d1c99ab963a6c049831a4e7441a7`.
  [API 52439035430](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035430)
  [artifact 18109224000](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035430/artifacts/18109224000)
  shows one board scan, but three source scans, three full job scans for
  visibility and evidence and a 2,173.5 ms median. Ready order passed.
  The ordinary statement was canceled before the final ready assertion.
  The role comparison missed by 8 ms. Combined and judge comparisons were
  not reached.
  [Crawler 52439035415](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035415) passed.
- Round two folds 032 and 040 membership into one job scan inside the
  companion. It precomputes the two cutoffs per statement. Keyed plans
  are saved separately even if ordinary measurement fails.

## Why this preserves visibility

Only the companion's ID input changes. Its security barrier encloses the
company join and the same domain, location and moderation predicates as
032. Write Q for the existence of an actively quarantined source, U for
an unquarantined source. The 032 condition is no sources or U, equivalent
to (not Q) or U. With no sources both accept. With just quarantined
sources both reject. With any unquarantined source both accept.
Testing Q first avoids building two full sets when quarantine is empty.
The same job supplies the `tech_unsure` tested by 040.
An active hold excludes the ID, and an unsure job still needs both the switch
and 040's hidden-tech pick, including its apply-by check. Matching projections
exclude ordinary jobs past apply-by too, so even a complete matching projection
alone cannot represent Browse. No branch depends on 043, its health flag or a
new grant. The ordinary reader remains usable when ready reads are unavailable.

Before backfill, no confirmation is required. After backfill the old lateral
query picks the latest timestamp passing the per-board cutoff and tests that
it is non-null. A null timestamp cannot satisfy that comparison. Therefore
the test succeeds exactly when at least one joined source and board passes
the same comparison. EXISTS can hash the IDs or probe by job ID. It cannot
multiply rows. Quarantine remains independent of which source confirms.
Both gates read the same statement snapshot and IST day. There is no timestamp
cache. The companion still joins the same date basis and creation groups and
retains all date expressions, column permissions and the outer barrier.
Future changes to 032 or 040 publication gates must keep 048 in sync.

## Synthetic checks

`TestPublicationVisibility` compares each sorted ID list, including duplicates,
to Browse and explicit expectations. It covers pre-backfill missing and null
sources, late postings, ordinary apply-by, two confirmations, split quarantine
and confirmation, all quarantined, moderation, holds, hidden tech, invalidation,
absent ready views, domain and location changes, expired resolved jobs,
vector invalidation and rollback. In a disposable transaction it substitutes a
session clock for statement time in the installed definitions. Only that clock
moves between three reads spanning IST day seven for an ordinary source and
day fourteen for an older Workday source. The test rolls back all DDL.
This is simulated midnight, not a real overnight run.

The API checks a fresh candidate statement per call and compares the first
two pages and every ordinary candidate to the ready sequence checked against
canonical membership and LJ-14 order. The extra ordinary calls follow the
existing ready verification and use a warmed fixture. They are diagnostic.
The one-ID and 20-ID plans use the API projection with default join settings.
The plan guard rejects a sequential source scan on this analyzed fixture.
