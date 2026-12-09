# Catalog relevance repair — Stage 1

Progress: the audit follow-up is on `task/catalog-relevance-repair` at `feccc8bf25dbb67bdd2ac475509f42be5cf5e1ad`. Production holds, migrations, backfills, merges, and deploys are not done. A later docs-only commit records the run links and does not start the path-filtered workflows.

## Result

Stage 1 keeps reversible publication holds at `jobs.published_jobs` and adds a relabel that leaves a corrected in-scope job published. Scope is recorded per source. The outage file is served during a jobs-database read failure only when a durable fence names that exact payload. Stage 2 still owns personalized scoring. No production data was read or written. Exercises use synthetic fixtures and the CI database.

Web files are unchanged. The outage envelope stays schema version 1, so the web workflow is not applicable. Crawler, API, and ops workflows apply. The API workflow also runs the connected Worker checks.

## Finding coverage

| Finding | What changed | Proof |
|---|---|---|
| Outage contract | `publication-fence` stores the revision and the payload digest. A jobs read failure serves that pair after the session check. A mixed pair, an interrupted fence, or a restart withholds the file. A crawler eligibility change bumps the same revision, so a stalled crawl timestamp cannot keep a stale export eligible. | `JobsIntegrationTest.outageFallbackServesAFenceBoundExportWhenJobsReadsFail`, `publicationHoldHidesEverySurfaceUntilACleanExport` |
| Deduped outcomes | A source rejection is stored on that source. Canonical labels are chosen from the eligible live sources. An identical repeat and HTTP 304 do not rewrite labels or bump the revision. The last source still expires. A remaining rejection unpublishes the job and leaves the row. | `TestDedupedScopeAndRepeatDoNotChurn`, `TestLastSourceDisappearanceStillExpires`, `TestPresentSourceDoesNotAccrueAbsence`, `TestScopeUpdateUnpublishesWithoutDeleting` |
| Hold and relabel | `hold` unpublishes. `relabel` stays published under the reviewed labels and typed evidence. Apply rejects a stale basis before writing. An exact retry does not bump the revision. | `TestRelabelStaysPublishedAndRejectsAStaleBasis`, `TestPublicationHoldPlanApplyRollback`, API-role allowlist, `ops/verify-api-role.sql` |
| Incident evidence | The 13 fixtures use the reviewed titles and production-shaped duties. Neighbors are a separate contrast set. The holdout is not used as real-job generalization. | `TestCatalogIncidentFixtures`, `TestCatalogNeighbors`, `TestCatalogHoldout` |

## Incident results

The live titles and full descriptions were not stored in this repo. The bodies are production-shaped reconstructions. All 13 were published as `software_it` on `e646dd8`. The three clinical titles do not contain a clinical or medical token: a literal token would already have been a title-stage drop, and those rows were published through the platform department. Baseline below is that publication fact plus the old first-positive department rule. Candidate is this branch.

| ID | Title | Baseline | Candidate |
|---|---|---|---|
| 20008 | Consultant | Published `software_it`. Platform department kept. | Drop. Clinical consultation and bedside care. |
| 20189 | Healthcare Specialist | Published `software_it`. Platform department kept. | Drop. Bedside nursing and clinical consultation. |
| 20325 | Care Associate | Published `software_it`. Platform department kept. | Drop. Clinical practice and patient care. |
| 18342 | Industrial Insulation Fitter | Published `software_it`. ENGINEERING kept. | Drop. The title is undecided. Insulation duties do not keep it. |
| 19323 | Aerodynamics AI Training | Published `software_it` / `ai_ml` via the AI department. | Drop. Requirements list Python, NumPy, pandas, Matplotlib, and SciPy. Preferred PyTorch is ignored. The duties are aerodynamic annotation. |
| 18321 | Settlement Operations Associate | Published `software_it` / `it_systems` via helpdesk. | Drop. Operations and merchant settlement. Python, NumPy, and pandas in the requirements do not keep it. |
| 18324 | Merchant Risk Operations Associate | Published `software_it` / `it_systems` via helpdesk. | Drop. Payment operations. Python and SQL do not keep it. |
| 17364 | Physical Security Analyst | Published `software_it` / `security`. | Drop. Physical security, badge access, CCTV, and GSOC. |
| 17949 | Strategy and Operations Lead | Published `software_it` / `data_analytics` via Analytics. | Drop. Collections consulting. Preferred Python and SQL do not keep it. |
| 10964 | SOC Functional Validation | Published `software_it` / `software_general`. | Keep `hardware_electronics` / `post_silicon_validation`, strength strong. |
| 11650 | Optical Engineering Co-op | Published `software_it`. Stored job type was full-time. Location was inferred as India. | Drop. The structured label "India" has no city and would keep. The description's on-site Wilton, CT, United States overturns it. The co-op title is an internship. |
| 20176 | Spanish Technical Support | Published `software_it` / `it_systems`. | Keep `software_it` / `it_systems`. Product troubleshooting stays eligible. |
| 20024 | Risk Analyst | Published `software_it` / `software_general`. Platform department. | Keep `software_it` / `data_analytics`, strength corroborated. Credit-risk scorecards and probability of default are the duties. Python and SQL do not decide it. |

## Neighbors and holdout

`neighbors.jsonl` is a synthetic contrast set, separate from the 13 incidents and from the holdout. It keeps a clinical scheduling application with Java, Go, and Kubernetes; a machine-learning engineer whose duties are model training; and a credit-risk analyst. It drops a collections-shaped risk role and a settlement role whose requirements list Python, NumPy, and pandas.

`holdout.jsonl` is an author-split synthetic regression. It was written with the classifier and does not measure generalization to employer-held-out real postings. `TestCatalogHoldout` prints `provenance=synthetic-author-split` and still uses the CR-6 bar. The incident line prints `provenance=production-shaped-synthetic`. The two numbers are reported separately.

On `feccc8b`, the crawler log printed:

`holdout provenance=synthetic-author-split precision=1.000 recall=1.000 domain=1.000 subdomain_f1=1.000 keep_tp=9 keep_fp=0 keep_fn=0`

`incidents provenance=production-shaped-synthetic rows=13 baseline_published=13`

`benchmark precision=1.000 recall=0.993 domain=0.993 subdomain_f1=0.953 keep_tp=133 keep_fp=0 keep_fn=1 sub_tp=163 sub_fp=5 sub_fn=11`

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

`jobs.published_role_evidence` is the read-only projection. When `details.role_evidence.version` is 1, the view returns that object. Otherwise it synthesizes `legacy_flat: true` from `subdomains[]`, with every tag secondary, strength `legacy`, and provenance `legacy`. The API may select this view. It may not select `jobs.jobs`, `jobs.publication_holds`, or the hold identity sequence. This rollout does not backfill old rows and does not use `reclassify`.

## Holds, relabel, and cutover

Migration `029_publication_holds.sql` is still the unapplied migration for this task. It adds `jobs.publication_holds` with `hold` and `relabel` kinds, per-source scope columns, the singleton revision, the `published_jobs` exclusion, and `published_role_evidence`. Existing grants on `published_jobs` stay. The new view is granted SELECT to `naukri247_api` only when that role already exists. Nothing is revoked.

`hold` inserts an active hold, so the job leaves `published_jobs`. `relabel` writes the reviewed labels and typed evidence and does not insert an active hold, so an in-scope correction stays visible. Rollback releases the hold or restores the labels captured at apply. Canonical ids, source rows, and tracker snapshots stay.

The outage JSON envelope is unchanged. `publication-fence` is a mode-0600 file with the revision and the SHA-256 of the payload. The catalog file is replaced and the directory is synced before the fence is written. A reader that sees only one of the two withholds the catalog. If the revision query fails and the fence digest matches the file, that pair is served. Session validation still runs first. A missing fence may be served only while the revision is 0. A crawler change to domains, geography, or the last published source bumps the same revision, so freshness cannot keep a stale file eligible.

`naukri247 publication-holds plan` is read-only and bounded to 500 jobs. It prints source identity and before/after classification, geography, and job type. `apply` uses the reviewed basis, after labels, and evidence. It rejects a stale basis before any mutation. The same batch with the same labels does not bump the revision.

## Rollout and rollback

These steps need a separate owner approval. This branch does not run them.

1. Apply crawler migration 029 before deploying an API that reads `published_hold_revision` or `published_role_evidence`. Until both are in place, a missing view fails closed and the outage file is withheld.
2. Run `publication-holds plan` on the reviewed manifest. Check source identity, before/after classification, geography, job type, and counts.
3. Apply only that reviewed manifest. A hold disappears from Browse, detail, preview, both For you sorts, alerts, and the next clean export. A relabel stays published under the corrected domain.
4. Rollback with the same batch id. Confirm the captured labels return, then refresh the outage file so the fence matches the new revision and digest.

Do not use `reclassify` for this rollout. It deletes canonical jobs. Do not restore an older catalog file under the current fence.

## Tests and CI

- Crawler: `TestCatalogIncidentFixtures`, `TestCatalogNeighbors`, `TestCatalogHoldout`, `TestLabeledBenchmark`, `TestScopeExclusionsAndEvidence`, `TestLocationTable`, `TestPresentSourceDoesNotAccrueAbsence`, `TestScopeUpdateUnpublishesWithoutDeleting`, `TestDedupedScopeAndRepeatDoNotChurn`, `TestLastSourceDisappearanceStillExpires`, `TestPublicationHoldPlanApplyRollback`, `TestRelabelStaysPublishedAndRejectsAStaleBasis`.
- API: `JobsIntegrationTest.outageFallbackServesAFenceBoundExportWhenJobsReadsFail`, `publicationHoldHidesEverySurfaceUntilACleanExport`, and the API-role allowlist, which includes `published_hold_revision` and `published_role_evidence`.
- Ops: `ops/verify-api-role.sql` selects both views and rejects any other jobs relation.
- Web source: unchanged. The connected Worker checks run inside the API workflow. The web-only workflow is not applicable.

Verified follow-up runs on `task/catalog-relevance-repair`:

- Crawler, including the holdout and benchmark lines above: `feccc8bf25dbb67bdd2ac475509f42be5cf5e1ad`, [run 48208052430](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48208052430).
- API, including the outage fallback integration test, the publication-hold test, the API-role allowlist, and the connected Worker checks: `f986aadd51d7e895e2b9d5ef8046b6fb028e5f24`, [run 48207954844](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48207954844). `feccc8b` does not change `api/`, `web/`, or crawler migrations after that commit.
- Ops: `2d9ef08b05f7eaa101cd24b0070b115dac67a396`, [run 48207145678](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48207145678). Later commits do not change `ops/`.
- Web-only workflow: not applicable. Web source is unchanged.

Laptop checks were edits and git only. The IIITD VPN was left disconnected. No local database, crawler, or test suite was run.
