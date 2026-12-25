# Hidden tech jobs

## Progress

2026-12-25 · Initial design on task/hidden-tech from bbb0666. The supplied directory currently contains only RECIPE.md. Start with main's fit. Default off. No live work.

## Design

1. Extend uninstalled 040 alongside the role table and matching projection. Share the ordinary publication checks with a private candidate read. Keep the existing apply-by behavior for ordinary jobs and enforce it for every returning job. Resolve only tech_unsure with 200 or more characters, a current vector, picked labels and best real score minus none at least 0.2. Derive fields from the union of those labels. Preserve rule data and all dates.
2. Fill shown vectors first, then eligible hidden ones. Score from rule inputs under the existing revision and job-write guards. Measure coverage only over published jobs. Expose read-only preview and status plus transactional switch changes. Use the same decision in preview, admin and publication.
3. Invalidate predictions with the vector and advance the publication fence on visibility changes. Require a verifiable current fence for saved copies with resolved jobs. Preserve ordinary outage fallback. Check all readers including counts, filters and alerts.
4. Use the existing Actions suites for synthetic lifecycle, concurrent writes, recorded answers and 20,000-job comparisons. Record measurements, release order and rollback here before handoff.

## Implementation

The initial design went up first in `c380447`. The branch extends uninstalled migration 040 because it already creates the per-vector prediction and replaces the matching view. That avoids another full replacement of that view and keeps the eligibility certificate beside the prediction. Apply through the standard transactional migrator. Do not replay 040 against a database with a previous 040 recorded.

### Selection and timing

- The private candidate view factors out 037's common checks. It inherits the facts view's domain, India, remote, unknown location, moderation and board quarantine policy. It retains the confirmation backfill gate and the normal seven or Workday fourteen IST days, then excludes active holds. A closed canonical job disappears. The vector queue and matching require an unexpired or absent apply-by date. The ordinary Browse projection retains main's behavior for that date. The resolver applies it to **every** return.
- Vector batches count Unicode code points of the decoded description, excluding the title. The role pass uses the stored rule labels, even after a return. It stores the best real score minus the score for `none` without rounding, separately from the top-two gap. This also gives a nonpositive lead when `none` wins. The 0.2 cutoff is inclusive. A near second role is retained by the existing MA-13 rule. Both fields apply to embedded firmware and to a mixed pair.
- The prediction trigger checks model, recipe, text hash, bytes and length on write. Both the foreign key and the invalidation triggers are important. A vector deletion cascades. Replacing any checked input deletes the prediction. The 039 title/hash trigger clears the vector first in the same transaction. No search, digest or Browse query needs a lock on the embedding table. These readers must still finish while the background reader is blocked.
- The two completion records are snapshots of shown matching jobs at their respective completion times. Filling a hidden vector cannot inflate their numerator or denominator. A returned job participates after publication. A limited pass retains MA-12's previous finished timestamp. As on main, a failed role pass leaves the committed vector run and previous level measurement in place.
- A switch change takes the same (247, 13) transaction lock as a crawl and reissues revisions for candidate vectors, so the background reader sees the change. The normal incremental refresh can take about a minute. Prediction writes use job xmin and vector revision to reject stale work. A changed unsure prediction with the switch on also announces a vector revision and advances the publication fence. An identical switch command is a no-op.
- Published domains and matching subdomains change only for a returned row. CR-6 columns, source information, first-seen, posted, listed and updated timestamps do not change. A returned job can have a higher ID than the last published ID even when old. Exclude resolved rows from the new-jobs banner and digest scan, including that case. Keep the original listing order, score, alert checkpoint policy and templates. Homepage activity receives no new timestamp from a switch or prediction. Public aggregate caches retain their existing expiry windows.

### Saved copies and permissions

The publication revision advances in the same transaction as a switch, an enabled unsure prediction change, removal of a qualifying prediction or an existing hold operation. The private file fence also includes a digest of the ordered resolved IDs and their fields when any are shown. This covers changes without a crawl, including deadline and confirmation expiry. The exported payload itself keeps its original schema.

The repeatable-read export binds the fence to the payload digest. Every read, including after restart, verifies the file digest and the current database fence. A mismatch withholds the old file and allows the next export without waiting for a newer qualifying crawl timestamp. If the revision lookup itself fails, a copy with resolved jobs is withheld. Ordinary copies keep the existing fallback for simultaneous jobs and fence read failures. The Worker fetches a saved copy per request. A previously delivered page is outside the server's ability to retract.

The API still sees only the granted projections. Prediction data on the staff view is limited to the reason, roles and lead for published returns. The catalog distinguishes unpublished jobs from explicit staff hides, which have a separate restore action. Neither the candidate view nor the switch is granted to the API.

## Operator guide for a later approved release

1. Keep the switch off. Confirm that 039 and 040 are absent. Outside a crawl run `naukri247 migrate` through the normal crawler login. The two-second migration lock timeout leaves no partial 040. Verify `naukri247 hidden-tech status`.
2. Install the corresponding crawler, API and Worker while off. Keep all existing mail and scoring settings. Run the unrestricted `naukri247 job-vectors --python <interpreter>`, then `naukri247 job-vectors --check`. Check both safety records. Repeat the unrestricted pass on stable inputs and check for zero changed role rows.
3. Run `naukri247 hidden-tech preview --out <new-private-file.json>`. Review the counts and the UTF-8 JSON array of IDs, titles, companies, roles, fields and leads. The file is created mode 0600 and the command refuses to overwrite it. It always describes the full qualifying set regardless of current setting. Jobs can count in multiple groups. Keep the file outside Git.
4. Only after separate approval run `naukri247 hidden-tech on`. Recheck status, coverage, software and hardware filters, the staff reason, dates and the next private export. Allow existing homepage and coverage caches to expire. Recheck vector and level coverage at the next unrestricted pass. Verify live latency separately.
5. For an immediate rollback run `naukri247 hidden-tech off` and verify status. This withdraws the rows in the committed views and invalidates the old saved copy. Check a replacement export before rolling back the API. Leave the additive schema and predictions in place. No rescoring switch or mail setting needs to change.
