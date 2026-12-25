# Hidden tech jobs

## Progress

2026-12-25 · `task/hidden-tech` from `bbb0666`. The database switch defaults **off**. No merge, release, live data, real model execution or mail delivery.

- `27f789d` retains the rollback checks and verifies two predictions with only one shown job in both safety records.
- `3f88c44` restricts the saved copy to ordinary jobs. `5831ed4` filters unsure jobs at the canonical scan. `0b84def` pins JIT off and measures staff reads.
- `a318449` installs the supplied fit and parity sets. `2342eb6` scales only the enabled search baseline. `29a37ce` checks that the staff catalog shows both picked roles and their lead.

## Final Actions measurements

Last code commit `29a37cef37d9b5be151b1abbe93e3b1a6069ff73`. Local work was limited to source and fixture inspection, editing, Git and collecting CI evidence. The following checks ran on GitHub Actions.

- [Crawler 51769758992](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51769758992) passed static checks, `go test -race ./...`, the verbose cost suite and Linux amd64 and arm64 builds. Both parity suites passed all 3,840 score comparisons, 120 ordered picks and published labels, 60 leads and 60 exact threshold decisions. The two-core role and level refresh at 20,000 jobs took **2.055746 s** for 20,000 writes and **1.430840 s** for zero writes, each below 10 s.
- [API 51769758955](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51769758955) passed Maven verification with 335 tests plus 2 verification tests, no failures, errors or skips. This includes 42 matching, 28 jobs and 19 alert integration tests. The two main connected browser invocations reported 276 passed / 52 skipped and 230 passed / 12 skipped. The jobs-only outage step and the Java formatting comparison passed.
- [Web 51769758973](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51769758973) passed all 175 unit tests, including the two-role staff display. Its main browser run reported 78 passes and 250 skips. The follow-up browser checks passed 4 and 1.

The verbose `TestCompanyLadderCost/RoleRefresh/HiddenTech` run reported JIT off. All four public comparisons matched main while off. Their canonical scans each removed all 2,900 unsure jobs and returned 20,000 rows. The enabled count was 20,500. **All seven readers passed both budgets.** Times are milliseconds.

| Reader | Main | Off | Off ceiling | On | On ceiling |
|---|---:|---:|---:|---:|---:|
| Public counts | 142.486 | 143.369 | 162.486 | 148.815 | 162.486 |
| Field-filtered list | 156.881 | 157.381 | 176.881 | 159.440 | 176.881 |
| Search candidates | 362.939 | 359.933 | 382.939 | 367.863 | 392.012 |
| Alert candidates | 283.837 | 280.138 | 303.837 | 281.205 | 303.837 |
| Staff list | 169.863 | 339.861 | 469.863 | 343.950 | 469.863 |
| Staff total | 11.312 | 160.332 | 311.312 | 165.091 | 311.312 |
| Staff Published count | 42.650 | 160.371 | 342.650 | 166.136 | 342.650 |

Enabled search used a scaled baseline of 372.012 ms and finished 24.149 ms under its ceiling. The largest staff increase was 174.087 ms on the enabled list, so the staff view retains the publication reason. These synthetic measurements do not estimate the number or accuracy of live returns.

## Final role table

The supplied fit includes 500 additional hidden training examples. The binary embeds only the fit. Both parity files remain under `crawler/internal/roles/testdata`. The role order, 384-vector inputs, 0.15 second-label gap and 0.2 publication threshold stay unchanged.

| Input | SHA-256 |
|---|---|
| role-table.json | `897feebc12d202edba61862be3c96b4836f69d89564f9ec54a70d03693eab9c6` |
| role-parity.json | `984892f3d0aa9ae6bb2de335f607910b5b9487b9c0e36730237c369d3ab85cc1` |
| lead-parity.json | `9049c074201eaf9fc3414dcc68d3c9a37ce8c0324a56dd689c9209c9e5d2ea56` |

`TestContract` was the only test with an old fit constant. The ordered vocabulary grew from 1,021 to 1,233 title features and from 909 to 935 skills. Its pinned digest changed from `603f00df…` to `0a576b8eb6a8a85d3e06a17620053a7df0df8bd2a5066c3c8c222cbd64d7db18`. No expected scores or decisions were derived from the implementation.

`TestParity` and `TestLeadParity` each compare 60 jobs × 32 outcomes within absolute tolerance 0.0005. They check ordered picks before removing `none` and the resulting published labels. The second fixture also checks 60 leads within 0.0005 and all 60 `lead_reaches` flags exactly, using unrounded predictions. The supplied flags split 31 at or above 0.2 and 29 below. This measures agreement with the supplied table. Publication still depends on the other gates.

## Measurement method

Use the existing Actions PostgreSQL fixture with 20,000 shown jobs and 2,900 synthetic unsure jobs. Exactly 500 qualify. Reconstruct main's Browse and matching projections from 037, 039 and the original 040 join, plus 033 for staff. Run `SET LOCAL jit = off` and assert `SHOW jit` in one transaction for all comparisons, then roll it back.

Compare ordered public answers while off. Alternate the three modes after a warm-up and take the minimum of five planning plus execution times from `EXPLAIN (ANALYZE, TIMING OFF, FORMAT JSON)`. The list reads 21 rows, alerts read 200 and staff reads 51 with lookahead. Search sorts all matching rows before its 20,001-row result limit.

| Reader | Off ceiling | On ceiling |
|---|---|---|
| Search | M + max(20 ms, 5% × M) | S + max(20 ms, 5% × S) |
| Other public readers | M + max(20 ms, 5% × M) | M + max(20 ms, 5% × M) |
| Staff list and counts | M + 300 ms | M + 300 ms |

M is the matching main measurement for that reader. Only enabled search uses S = M × 20,500 / 20,000. The change accounts for the extra 500 candidates. Staff Published counts now check actual publication. Main only checked staff hides and quarantine.

## Search plan comparison

These diagnostic captures came from [run 51768275216](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51768275216) after its samples. Their times are separate from the final benchmark minima. The enabled plan hashes the qualifying IDs once. The role lookup runs only for returned jobs. Search does not request domains.

| Plan | Canonical rows read | Removed | Passed to sort | Hold / source checks each | Label lookups | Output rows | Planning + execution |
|---|---:|---:|---:|---:|---:|---:|---:|
| Main | 22,900 | 2,900 | 20,000 | 20,000 | 0 | 20,000 | 2.138 + 423.876 ms |
| Enabled | 22,900 | 2,400 | 20,500 | 20,500 | 500 | 20,001 | 2.685 + 430.928 ms |

```text
Main     Seq Scan on jobs j_1 (actual rows=20000.00 loops=1)
Enabled  Filter: ((NOT tech_unsure) OR (ANY (id = (hashed SubPlan 6).col1)))
         Seq Scan on job_roles r (actual rows=500.00 loops=1)
         Index Scan using job_roles_pkey on job_roles h_1 (actual rows=1.00 loops=500)
```

## Implementation

The initial design went up first in `c380447`. The branch extends uninstalled migration 040 because it already creates the per-vector prediction and replaces the matching view. That avoids another full replacement of that view and keeps the eligibility certificate beside the prediction. Apply through the standard transactional migrator. Do not replay 040 against a database with a previous 040 recorded.

### Selection and timing

- The private candidate view factors out 037's common checks. It inherits the facts view's domain, India, remote, unknown location, moderation and board quarantine policy. It retains the confirmation backfill gate and the normal seven or Workday fourteen IST days, then excludes active holds. A closed canonical job disappears. The vector queue and matching require an unexpired or absent apply-by date. The ordinary Browse projection retains main's behavior for that date. The resolver applies it to **every** return.
- Vector batches count Unicode code points of the decoded description, excluding the title. The role pass uses the stored rule labels, even after a return. It stores the best real score minus the score for `none` without rounding, separately from the top-two gap. This also gives a nonpositive lead when `none` wins. The 0.2 cutoff is inclusive. A near second role is retained by the existing MA-13 rule. Both fields apply to embedded firmware and to a mixed pair.
- The prediction trigger checks model, recipe, text hash, bytes and length on write. Both the foreign key and the invalidation triggers are important. A vector deletion cascades. Replacing any checked input deletes the prediction. The 039 title/hash trigger clears the vector first in the same transaction. No search, digest or Browse query needs a lock on the embedding table. These readers must still finish while the background reader is blocked.
- The two completion records are snapshots of shown matching jobs at their respective completion times. Filling a hidden vector cannot inflate their numerator or denominator. A returned job participates after publication. A limited pass retains MA-12's previous finished timestamp. As on main, a failed role pass leaves the committed vector run and previous level measurement in place.
- A switch change takes the same (247, 13) transaction lock as a crawl and reissues revisions for candidate vectors, so the background reader sees the change. The normal incremental refresh can take about a minute. Prediction writes use job xmin and vector revision to reject stale work. A changed unsure prediction with the switch on also announces a vector revision. Neither operation advances the hold revision. An identical switch command is a no-op.
- Published domains and matching subdomains change only for a returned row. CR-6 columns, source information, first-seen, posted, listed and updated timestamps do not change. A returned job can have a higher ID than the last published ID even when old. Exclude resolved rows from the new-jobs banner and digest scan, including that case. Keep the listing dates, scoring formula, alert checkpoint policy and templates. Homepage activity receives no new timestamp from a switch or prediction. Public aggregate caches retain their existing expiry windows.

### Saved copies and permissions

The only difference in `OutageCatalog.java` from main is `WHERE NOT resolved_tech` in the export. This keeps returned jobs out of every new file. Switching off, editing the job or losing a prediction cannot leave a previously resolved row in that file. The export schema, payload digest, hold revision and fallback logic remain unchanged. A regular publication hold still invalidates the old copy when the new revision is visible. A switch requires no new export.

The API fixture publishes 24 synthetic jobs including a resolved embedded firmware job. It exports 23, revokes both read grants and reopens the catalog from disk. The saved copy must remain available with an ordinary job and without the resolved one. Revoking the two grants simulates unavailable jobs and revision reads. The test does not shut down PostgreSQL. The existing separate authenticated fallback and ordinary hold tests continue to check session handling, rejection of stale copies and a clean replacement export.

The API still sees only the granted projections. Prediction data on the staff view is limited to the reason, roles and lead for published returns. The catalog distinguishes unpublished jobs from explicit staff hides, which have a separate restore action. Neither the candidate view nor the switch is granted to the API.

## Release and way back

1. Keep the switch off. Confirm that 039 and 040 are absent. Outside a crawl run `naukri247 migrate` through the normal crawler login. The two-second migration lock timeout leaves no partial 040. Verify `naukri247 hidden-tech status`.
2. Install the corresponding crawler, API and Worker while off. Keep all existing mail and scoring settings. Run the unrestricted `naukri247 job-vectors --python <interpreter>`, then `naukri247 job-vectors --check`. Check both safety records for positive denominators, at least 90% coverage and completion within 72 hours. Repeat the unrestricted pass on stable inputs and check for zero changed role rows.
3. Run `naukri247 hidden-tech preview --out <new-private-file.json>`. Review the counts and the UTF-8 JSON array of IDs, titles, companies, roles, fields and leads. The file is created mode 0600 and the command refuses to overwrite it. It always describes the full qualifying set regardless of current setting. Jobs can count in multiple groups. Keep the file outside Git.
4. Only after separate approval run `naukri247 hidden-tech on`. Recheck status, coverage, software and hardware filters, the staff reason, dates and the next private export. Allow existing homepage and coverage caches to expire. Recheck vector and level coverage at the next unrestricted pass. Verify live latency separately.
5. For an immediate rollback run `naukri247 hidden-tech off` and verify status. The committed views immediately withdraw returned jobs. The saved copy already omits them. If reverting binaries, disable the switch before reinstalling an earlier API that lacks the export condition. Leave the additive schema and predictions in place. No rescoring switch or mail setting needs to change.
