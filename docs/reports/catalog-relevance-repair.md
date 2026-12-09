# Catalog relevance repair — Stage 1

Progress: implementation is on `task/catalog-relevance-repair`. Production holds, migrations, backfills, merges, and deploys are not done. The measured runs are recorded below.

## Result

Stage 1 adds reversible per-job publication holds at `jobs.published_jobs` and tightens per-posting scope. Stage 2 still owns personalized scoring. No production data was read or written. Exercises use synthetic fixtures and the CI database.

Web files are unchanged. The outage envelope stays schema version 1, so the web workflow is not applicable. Crawler and API workflows apply.

## Incident results

These rows are synthetic reconstructions from the reviewed production facts. They are development evidence, not the holdout.

| ID | Employer | Result | Why |
|---|---|---|---|
| 20008 | Weekday | Drop | Ambiguous consultant title. "platform" does not keep it. Duties are clinical consultation and bedside care. |
| 20189 | Weekday | Drop | Same scope exclusion for a healthcare specialist title and bedside nursing duties. |
| 20325 | Weekday | Drop | Same scope exclusion for a care associate and clinical practice duties. |
| 18342 | Hudson | Drop | "Industrial Insulation Fitter" is excluded at the title. The ENGINEERING label cannot keep it. |
| 19323 | Weekday | Drop | "AI Training" is a weak label. Aerodynamic CFD annotation duties do not corroborate a tech role. |
| 18321 | Paytm | Drop | Merchant helpdesk is not IT support. Operations is a non-tech department. Preferred Python/SQL is ignored because the requirements are settlement operations. |
| 18324 | Paytm | Drop | Same operations exclusion for merchant payment operations. |
| 17364 | Vultr | Drop | "Physical Security Analyst" is excluded before the cybersecurity analyst rule. GSOC, badge, and CCTV duties are physical security. |
| 17949 | Prodigal | Drop | Analytics is a weak label. Collections consulting and debt collection are the duties. Preferred Python/SQL does not keep the posting. |
| 10964 | Intel | Keep `hardware_electronics` / `post_silicon_validation` | "SOC Functional Validation" is a chip-validation title. Evidence strength is strong and the primary label provenance is the title. |
| 11650 | ASML | Unpublished | On-site Wilton, CT, United States is overseas-only even for an India company. The co-op title is an internship when employment says full-time. |
| 20176 | HotelKey | Keep `software_it` / `it_systems` | Spanish technical support whose duties are product troubleshooting stays IT support. |
| 20024 | Weekday | Keep `software_it` / `data_analytics` | Boundary, reported rather than forced to a drop. Mandatory qualifications are credit-risk scorecards, probability of default, Python, and SQL. Evidence strength is corroborated and the primary provenance is duties. "Weekday's Client via platform" is supporting only. A collections-shaped risk role remains excluded. |

## Holdout

`crawler/internal/filter/testdata/catalog_relevance/holdout.jsonl` is separate from the 13 incidents. It contains software roles in healthcare and finance, application security, a junior software role, technical support, machine-learning training, a hardware role, an embedded hybrid, a reporting analyst that depends on Power BI / Tableau / SQL / Python duties, and seven scope drops. Each row records employer, dedup group, and whether the text is synthetic. `TestCatalogHoldout` uses the same precision, recall, domain accuracy, and subdomain micro-F1 definition as CR-6 and fails under 95% / 95% / 95% / 0.90.

Measured on commit `26eb4c7`: precision 1.000, recall 1.000, domain accuracy 1.000, subdomain micro-F1 1.000 (9 true keeps, 0 false keeps, 0 missed keeps). The labelled 240-row benchmark on the same run is precision 1.000, recall 0.993, domain accuracy 0.993, subdomain micro-F1 0.953.

## Role evidence contract for Stage 2

`details.role_evidence` is a JSON object written when a posting's description is fetched. Version is 1.

| Field | Meaning |
|---|---|
| `version` | `1` |
| `decision` | `keep` or `drop` |
| `reason` | Stage reason, `needs_description`, or `contrary_duties` |
| `evidence_strength` | `strong`, `corroborated`, `supporting`, `weak`, `contrary`, or `legacy` |
| `primary` | The deciding role. One label, or empty on a drop. |
| `co_primary` | Another role of the same strength, including a hybrid title. |
| `secondary` | A later refinement, or every label when the evidence is legacy. |
| `legacy_flat` | `true` when the tags were synthesized from an older flat `subdomains[]`. |

Each label is `{ "id", "provenance", "strength" }`. `id` is a stable taxonomy subdomain. `provenance` is `title`, `department`, `duties`, `qualifications`, or `legacy`.

Strength: a clear title role is `strong`. A description keep is `corroborated`. A department keep, or a title that only matched an add-on, is `supporting` and weak enough for contrary duties to overturn. A missing description is `weak` / `needs_description`. An overturned keep is `contrary` / `contrary_duties`.

If `role_evidence` is absent, Stage 2 calls `LegacyFlatEvidence(subdomains)`: every tag is secondary, strength `legacy`, provenance `legacy`. That is lower confidence than `strong` or `corroborated`. This rollout does not backfill old rows. New crawls write evidence only when details are refetched. An unchanged list signature or HTTP 304 reuses the stored labels.

## Holds and cutover

Migration `crawler/internal/store/migrations/029_publication_holds.sql` adds `jobs.publication_holds`, the singleton `jobs.publication_hold_state`, and `jobs.published_hold_revision`. `jobs.published_jobs` excludes a job with an active hold. Browse, both For you sorts, detail, signed-out previews, alerts, and the outage export read that view, so they agree. Canonical ids, source rows, and tracker snapshots stay. A hold does not create a closure and does not expire a source that is still present.

The outage JSON envelope is unchanged. `hold-revision` is a mode-0600 sidecar beside the catalog file. Export and revision are read in one repeatable-read transaction. The catalog file is replaced first, then the sidecar. A missing sidecar is the pre-hold file and may be served only while the revision is 0. Any other mismatch withholds the file, including an older copy written back over a newer one. A new export omits held jobs. Rollback releases the batch, restores the labels captured at apply, bumps the revision, and needs its own clean export before the sidecar can match.

`naukri247 publication-holds plan --manifest PATH` is read-only and bounded to 500 jobs. It prints source ids, before/after labels, reasons, and counts of jobs, holds, relabels, sources, and missing ids. `apply` writes a hold only for action `hold` and changes labels only when the reviewed manifest includes `after`. The same batch applied again is a no-op. `rollback --batch ID` restores that batch.

Grants already on `jobs.published_jobs` stay. The API may select `jobs.published_hold_revision` and may not select the hold table or its identity sequence.

## Rollout and rollback

These steps need a separate owner approval. This branch does not run them.

1. Apply crawler migration 029 before deploying an API that reads `published_hold_revision`. Until both are in place, a missing view fails closed and the outage file is withheld.
2. Run `publication-holds plan` on the reviewed manifest. Check before/after labels, reasons, source ids, and counts.
3. Apply only that reviewed manifest. Confirm Browse, detail, preview, both For you sorts, and alerts hide the held ids, and that a clean outage export no longer contains them.
4. Rollback with the same batch id. Confirm the captured labels and publication return, then refresh the outage file so its sidecar matches the new revision.

Do not use `reclassify` for this rollout. It deletes canonical jobs.

## Tests and CI

- Crawler: `TestCatalogIncidentFixtures`, `TestCatalogHoldout`, `TestLabeledBenchmark`, `TestScopeExclusionsAndEvidence`, `TestLocationTable`, `TestPresentSourceDoesNotAccrueAbsence`, `TestScopeUpdateUnpublishesWithoutDeleting`, `TestPublicationHoldPlanApplyRollback`.
- API: `JobsIntegrationTest.publicationHoldHidesEverySurfaceUntilACleanExport` and the API-role allowlist, which now includes `published_hold_revision`.
- Web: no source change. Not applicable.

Verified runs, all on `task/catalog-relevance-repair`:

- Crawler, including the holdout score line: commit `26eb4c77924ec897fd16de5ff8d20fa42c0e2f37`, [run 48194606556](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48194606556).
- API, including the publication-hold integration test and the API-role check inside the suite: commit `31311a43fb28a4f6202b84b5d3eeef5ae9816525`, [run 48191099261](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48191099261). Commit `26eb4c7` does not change `api/`.
- Ops role script: commit `65fc010ca43af78b32d44fdcbeb9f437b3124cd1`, [run 48184069197](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48184069197). `ops/verify-api-role.sql` is unchanged after that commit.
- Web: not applicable.

Laptop checks were edits and git only. The IIITD VPN was left disconnected. No local database, crawler, or test suite was run.
