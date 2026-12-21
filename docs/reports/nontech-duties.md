# CR-5 and CR-6 duty review

## Progress

2026-12-21 · Follow-up from `b5a2762` on the same branch. The independent
preview reported both intended drops, an unresolved Pega hold, 17 extra holds
and 31 new hidden unsure outcomes. Trace synthetic equivalents through listing,
full JD and compressed preview before narrowing v4 against `1a93aa6`.

2026-12-21 · Traced v3 at `1a93aa6`, added diagnostics at `6b4e018`, then implemented
v4 at `1a5d51a`. Revision `bdccf34` restored the two analytics cases and added
mixed-duty and worksite controls. The final pass narrows routine platform use
to a single clause after a second audit. No live evaluation.

## Decision path

`crawl/run.go` checks `DecidePosting`, then `ClassifyListing` on the space-joined
department and team. Only a final listing drop stops role review. With a description,
worksite checks precede `ClassifyWithBoilerplate`, using refreshed department and
team. `store.classifyStored` decompresses the JD, checks stored geography and calls
the same observed classifier. A drop generates a hold proposal. Changed labels,
including hidden unsure, generate a relabel proposal. Prior evidence is not a veto.

[Baseline Actions run 50720918388](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50720918388)
logged `needs_description` on all three synthetic listings. It reproduced a
confident `jd_role` for outreach and a `non_tech_department` drop for case design.
The first trainee reproduction with QA, Excel, SQL and Python was already hidden
unsure. SQL and Python supply only two recognized signals in the frozen classifier.
The paired fixture adds Power BI, which supplies the third signal for the old
fallback by code inspection. The reported live `jd_role` was not independently
replayed. No production JD or prior role evidence was fetched.

## Rules version 4

The old general JD fallback could keep three distinct signals even when the work
was commercial or procedural. The contrary-work list missed outreach paired with
partner list or funnel management. A bare engineer title also bypassed the generic
contrary check. CRM record maintenance could look like technical delivery.
Case design and configuration had no positive systems rule, so the non-tech
department decision survived. Listing already deferred the disputed analyst title.

For ambiguous roles, use responsibilities (or unheaded role text) after employer
boilerplate removal. Require partner context, prospecting and tracking together,
or corrective work plus a quality procedure or process compliance. Preserve
engineering, board design, implementation and analytics evidence. Root cause
analysis during corrective work requires another analytics deliverable to justify
an analytics label. Routine record keeping leaves a negative department in
force where present. Generic tools or named platforms alone no longer reach the distinct
signal threshold. Explicit case type configuration with lifecycle design or
data object configuration, and enterprise system implementation, establish
`it_systems` without requiring a vendor name.

Version 4 invalidates list ETag reuse until a complete apply. An unchanged,
detail-only source may still reuse its stored body and labels. This change does
not refresh all stored descriptions or apply preview decisions.

## Synthetic coverage

| Listing or work | Expected observed and stored decision |
| --- | --- |
| Channel alliances associate building lists, contacting partners and tracking the funnel | Drop, `contrary_duties` |
| Same title implementing partner API integrations under Sales | Confident `software_general` |
| Graduate engineer trainee handling healthcare process compliance and corrective actions | Drop, `contrary_duties` |
| Same title automating healthcare regression tests with Selenium and pytest | Confident `qa_test` |
| Pega business analyst designing case lifecycles and configuring case types and data objects in App Studio | Confident `it_systems` even with Operations on the team |
| Enterprise application implementation and ERP workflow configuration under Finance | Confident `it_systems` |
| Same analyst doing CRM record maintenance under Operations | Drop, `non_tech_department` |
| Platform familiarity alone under a weak engineering department | Unsure, retained but hidden |
| Technical pre-sales deployment and API work | Confident `software_general` |
| Statistical analysis and BI dashboard construction with required SQL and Python | Confident `data_analytics` |

`TestStoredDutyDecisions` requests the JD for each listing and compares the complete
observed decision to `classifyStored` with a gzip body, India city and country,
and legacy software labels. The analyst receives a corroborated primary role
from duties. This avoids a hold. Old labels can still require a relabel.
`TestConflictingDepartmentReachesDetail` exercises a synthetic Greenhouse listing
and HTML detail with a changed, still conflicting department. The filter checks
also cover unheaded, flattened, preferred, employer and repeated text.
`TestStoredImplementationWorksite` requires the confirmed foreign worksite to
prevail even with qualifying implementation duties. `TestElectronicsProductDuties`
contrasts product benchmarking with explicit board design.

## Hardware review

The reviewed consumer electronics NPD internship combines product comparisons,
specifications and sample validation with pricing research, documentation and
coordination. Physical samples make hardware involvement plausible. The excerpt
does not establish ownership of circuit design, board bring-up, measurements or
failure analysis. The product management title currently supplies the confident
`product_management` label. Hardware fit remains ambiguous. Preserve the existing
keep and flag the domain for review without forcing an exclusion or a board label.

## Read-only preview for a separately authorized operator

Use the reviewed binary in a configured crawler environment with a fresh output
path. Keep both flags together. Running bare `reclassify` can modify data.

```sh
naukri247 reclassify --dry-run --manifest-out out/naukri247-duties-v4.json
```

The command reads published jobs and employer cohorts in a read-only,
repeatable-read transaction and creates local manifest files, including numbered
overflow files if needed. Review every proposed hold and relabel against the
current title, department, team, body and worksite. Count moves to unsure as
visibility losses. Check a blind sample of confident keeps as well. Already
hidden jobs are absent from this preview. No live preview, hold, relabel or
publication change was performed here.

## Limits

These are bounded English patterns. Reordered wording, incomplete descriptions,
unmarked employer text and mixed duties can still cause misses. Platform and tool
lists are weak evidence. A clear technical title or independent mandatory skills
can still decide a role. No live error rate or catalog impact is inferred.

## Actions and regression review

The [v3 diagnostics](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50720918388),
[first v4 checks](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50721577899)
and [analytics correction](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50722439052)
passed. The original gold and spot labels, thresholds and assertions are unchanged.

| Metric | Labeled titles, all three runs | Mixed-board holdout, all three runs |
| --- | ---: | ---: |
| Precision | 0.960 | 1.000 |
| Recall | 0.988 | 1.000 |
| Domain accuracy | 0.988 | 1.000 |
| Subdomain micro-F1 | 0.954 | 1.000 |

The labeled set still has 168 true positives, 7 false positives and 2 false
negatives. The synthetic holdout has 9 true positives and no keep/drop errors.
Audit rounds matched all 39 and 28 labels. These metrics count unsure as retained.
The first two runs had 4 and 1 unsure keeps in rounds 1 and 2. The analytics
revision had 4 and 2. A wider record-keeping rule could join a platform name to
reports or process improvement opportunities in an unrelated sentence, hiding
enterprise delivery. The final pass requires both signals in the same clause,
limits opportunity tracking to sales and logs hidden audit keeps by title.
A synthetic integration role with independent process improvement and reporting
duties checks this boundary.

### Visibility transitions

Compare the per-row C/U/D output from `TestSpotRelevance` in fixture order,
after the existing location check. The 336 excerpts use the India employer
fallback without real feed locations. The 317 asserted cases passed on both
runs. The other 19 are observations. An unsure result is hidden.

| v3 starting state | First v4 confident | First v4 unsure | First v4 dropped |
| --- | ---: | ---: | ---: |
| Confident | 284 | 2 | 0 |
| Unsure | 0 | 13 | 0 |
| Dropped | 0 | 0 | 37 |

The first pass lost visibility for Analytics - Intern (keep) and Associate Energy
Market Analyst (Data) (borderline). Generic tool suppression exposed missing duty
patterns. The final revision recognizes conducting exploratory data analysis
and analyzing or visualizing model, simulation or experiment results with
non-optional analytics tooling. Synthetic controls exercise both with different
titles and departments. No title or row exceptions were added.

The analytics correction restored both rows. The v3 to `bdccf34` comparison
of the Actions state strings gave the following counts. All six off-diagonal
transitions were zero.

| v3 starting state | Corrected confident | Corrected unsure | Corrected dropped |
| --- | ---: | ---: | ---: |
| Confident | 286 | 0 | 0 |
| Unsure | 0 | 13 | 0 |
| Dropped | 0 | 0 | 37 |

The 281 reviewed keeps include 270 confident and 11 hidden unsure. The 19
borderlines include 16 confident, 2 hidden unsure and 1 drop. All 33 non-tech,
2 foreign and 1 dual-label exclusions stayed dropped. Compare the final
clause restriction with the same v3 vector and audit counts at the exact tip.

### Verification commands

The task workflow runs on pushes touching crawler code. It runs `go vet ./...`,
`staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`,
verbose classifier, extraction and store checks, and Linux amd64 and arm64 builds.
All builds and tests ran in GitHub Actions. Local work used file edits, formatting,
Git diff checks and selected Actions logs. For the exact task tip use

```sh
gh run list --workflow crawler-task.yml --branch task/nontech-duties --commit "$(git rev-parse HEAD)"
gh run view RUN_ID --json headSha,conclusion,jobs
gh api repos/yashkumarvaibhav/naukri247/actions/jobs/JOB_ID/logs | grep -E 'spot states|spot outcomes|benchmark precision|holdout provenance|audit_regressions'
```

Use the numeric run and crawler job IDs from the preceding output. The handoff
records the exact final SHA, run and verified transitions.
