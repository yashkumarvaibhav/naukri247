# CR-5 and CR-6 duty review

## Progress

2026-12-23 · Reproduced both primary-role errors at `ac29707` with the
`95d987c` classifier, then added focused rules and assertions. RulesVersion
remains 4.

2026-12-22 · Reproduced the remaining failures in `5621f24` using `4717129`
rules. Added paired assertions and narrowed changes to observed duties.
RulesVersion stays 4.

2026-12-22 · Reproduced mixed-duty failures at `3dca82c` with `0dcc1c4` rules
before changing the classifier. Added paired assertions for the primary role as
well as visibility. RulesVersion remains 4.

2026-12-21 · Follow-up from `b5a2762` on the same branch. The independent
preview reported both intended drops, an unresolved Pega hold, 17 extra holds
and 31 new hidden unsure outcomes. Traced synthetic equivalents in `eb26297`
before narrowing v4 against `1a93aa6`. No new rules version or live run.

2026-12-21 · Traced v3 at `1a93aa6`, added diagnostics at `6b4e018`, then implemented
v4 at `1a5d51a`. Revision `bdccf34` restored the two analytics cases and added
mixed-duty and worksite controls. Revision `b5a2762` narrowed routine platform use
to a single clause after a second audit. No live evaluation.

## Coordinated duties

[Pre-fix Actions run 51136801854](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51136801854)
used the same classifier as [starting tip 95d987c](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51133335845).
`crawler/internal/store/mixed_duties_test.go` preserves both supplied excerpts
as raw strings, including their distinct bullet characters, line breaks,
parentheses and punctuation. The test checks the listing path, compares the
full direct and observed JD decisions with the compressed preview, and logs
the primary role and confidence in the verbose store step.

| Synthetic case | Listing | Before | Required result |
| --- | --- | --- | --- |
| Quality Engineer, empty department | Request JD | Confident `software_general` | Confident `qa_test` |
| Lifecycle and delivery quality indicators | Request JD | Hidden unsure | Confident `qa_test` |
| Junior Growth PM, Monetization in Product | Department keep | `data_analytics` | Confident `product_management` |
| Create features and release them, own flows | Department keep | `data_analytics` | Confident `product_management` |

**Quality path.** The prior lifecycle rule expected the measurement noun
directly after SDLC or its quality modifier. The software-development context
could still support a generic JD keep. The revised rule allows lifecycle and
another quality dimension to share a measurement noun within the same duty.
Independent release-quality or traceability work is still required. Moving
metrics into qualifications leaves the audit example hidden unsure. A
non-software procedural audit remains excluded, as do both healthcare trainee
cases. The earlier generic audit and CMMI checks remain in place.

**Product path.** The Product department passed the listing. During JD review,
SQL and experiment results established analytics and the old shipping test
missed the pronoun after the implementation note. The additional path pairs
building features with shipping or releasing them in the same clause and still
requires direct feature ownership. The noun may be followed by a short
parenthetical. Shipping reports on features, owning analytics for a surface
or shipping a separate object later leaves the three analyst controls in
`data_analytics`. The implementation-only control remains `frontend` through
its existing HTML and CSS family evidence. All six new controls already passed
before the fix and have explicit assertions.

**Verification and limits.** The diagnostic and starting runs matched at every
one of 336 spot positions, with 286 confident, 13 hidden unsure and 37 dropped.
The pre-fix labeled metrics were 0.960 precision, 0.988 recall, 0.988 domain
accuracy and 0.954 subdomain micro-F1. See the handoff for the exact-tip
comparison and the full before/after Actions links. The feature check handles
local coordination rather than arbitrary references across sentences.
Repeated employer text, missing duties and novel wording may alter results.
No live preview was performed. Compare primary roles as well as visibility
when independently reviewing the published snapshot.

## Release quality, growth and sprint delivery

[Actions run 51131405545](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51131405545)
captured the pre-fix decisions before any classifier edit. The synthetic JD,
observed classification and compressed preview agreed in each case.

| Synthetic case | Listing | Before | Regression assertion |
| --- | --- | --- | --- |
| Quality Engineer with SDLC metrics and release-quality planning | Needs JD | Hidden unsure | Confident `qa_test` |
| Generic audits with CMMI and employer-only software work | Needs JD | Drop | Drop |
| Growth PM shipping checkout variants and owning in-app surfaces | Department keep | `data_analytics` | Confident `product_management` |
| Analyst measuring the same surfaces and interpreting tests | Department keep | `data_analytics` | Confident `data_analytics` |
| Coding and configuring programs, delivering functionality and changing existing code | Needs JD | Hidden unsure | Confident `software_general` |
| Same development plus collaboration with the product owner | Needs JD | `product_management` | Confident `software_general` |
| Same development plus building reusable frontend components | Needs JD | `frontend` | Confident `frontend` |
| Same development plus building web test automation frameworks | Needs JD | `qa_test` | Confident `qa_test` |

**Causes and scope.** The old rules missed the combination of lifecycle metrics
and release-quality planning. Work on the software lifecycle now requires both
measurement duties and release-quality or traceability evidence. Employer
introductions, preferred skills and CMMI alone cannot satisfy these checks.
The procedural healthcare trainee controls still require explicit exclusion.

The old analytics branch required a roadmap, backlog or strategy phrase to
recognize competing product ownership. It now also checks for shipping features
or variants and owning a product surface. SQL and A/B testing alone do not
establish product ownership. The reporting control owns analytics for a surface
and delivers reports about variants without shipping them.

The general product-owner fallback could capture a developer working with the
product owner. Coding programs or software components plus modifying existing
code or delivering working functionality in sprints now establishes development
before that fallback. Specific frontend and automation work retains priority.
The new checks use responsibilities, with no employer, product name or posting
identifier conditions.

**Verification.** `TestReclassifyPreviewAndPlan/mixed_duties` logs listing,
full JD and stored outcomes, including primary provenance and confidence.
Positive cases require a single corroborated duty label. `TestAmbiguousDuties`
covers sparse audit and preferred-only inputs. The starting tip and pre-fix
trace both produced 286 confident, 13 hidden unsure and 37 dropped in the
same 336 positions. Labeled precision, recall, domain accuracy and micro-F1
were 0.960, 0.988, 0.988 and 0.954. The handoff compares the exact pushed tip
against these logs. A matching visibility vector cannot rule out other changes
in role labels. Review primary roles separately in the read-only preview.

**Remaining gaps.** The fixtures use synthetic role text and no live employer
cohort. Nonstandard wording, missing duties or repeated prose removed as
boilerplate may alter results. No live preview, publication change or new
version-triggered refresh occurred.

## Punctuation and competing duties

[Pre-fix Actions run 51126297193](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51126297193)
logged synthetic listings, full decisions and gzip preview results. It used no
production data. Full and stored decisions agreed. The first six examples below
requested a JD. Pipeline and PM listings passed through their departments.
Both paths review the observed JD after worksite checks.

| Synthetic responsibilities | Observed before the fix | Required by the regression |
| --- | --- | --- |
| Graduate trainee, no department, Roles and Responsibilities, quality programs, policies, and procedures, non-conformances, CAPA and quality management system procedures | Hidden unsure, `software_general` | Drop |
| Same duties plus SQL, Python and Power BI for audit summaries | Confident `software_general` | Drop |
| System interfaces across hardware, firmware, and software, validation plans and functional, performance, and reliability tests alongside corrective actions | Drop, `contrary_duties` | Confident `it_systems` |
| Leading a named WMS rollout including design, configuration, testing, go-live and ERP integration | Confident `software_general` | Confident `it_systems` |
| Building reusable web components while following automation practices | `qa_test` | `frontend` |
| Coding application integrations while following automation practices | `qa_test` | `software_general` |
| Building ELT workflows and maintaining pipelines alongside exploratory analysis | `data_analytics` | `data_engineering` |
| Owning a monetization roadmap and backlog alongside experiment reporting | `data_analytics` | `product_management` |

The exact trainee excerpt reproduced a missed exclusion. Only the second
synthetic variant reproduced a confident keep. The added reporting tools
demonstrate a route through the distinct-signal fallback. They are not evidence
of what the live posting contained.

- The old QA procedure pattern missed enumerated program duties and the word
  “System” in quality management system procedures. The extended pattern still
  requires corrective work plus procedural or compliance evidence.
- The prior systems rule required a contiguous phrase such as “validation tests”.
  Interface design can now pair with a validation plan and actual test execution,
  even when a list of test types intervenes. These duties take precedence over
  routine quality language.
- Product words separated rollout leadership from the system family. This path
  also requires delivery steps such as configuration and testing. No product,
  employer or posting identifier is used to grant an exception.
- The old QA pattern could extend from an unrelated build verb into a testing
  practice. The revision ties automation to test artifacts and checks for
  component development using the existing skill dictionary or integration
  coding. The analytics path checks for ownership of a pipeline or product
  roadmap before assigning an analysis role.
- `TestReclassifyPreviewAndPlan/mixed_duties` runs `checkMixedDuties` before
  the existing store checks. It compares listing, direct JD, observed JD and
  compressed-body decisions. Positive cases require a single corroborated
  primary label from duties and no hidden unsure flag. Controls include building
  tests for components, analyzing data from existing pipelines and coordinating
  rollout communications. Run the existing verbose store check in crawler
  Actions to inspect the per-case log lines.

The [starting tip](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50726603672)
and the diagnostic run have the same 336 ordered visibility states and gold
metrics recorded below. The final handoff compares the corrected tip with both
the starting and original baseline states. A stable visibility vector cannot
detect a role swap. The synthetic controls test primary labels separately.

Limitations include bounded word order and spacing, role ambiguity when two
deliverables are genuinely co-primary, and differences in stored text or
boilerplate. No live preview was run. The read-only review must inspect the
primary labels of retained jobs as well as holds and hidden results.

## Independent preview follow-up

[Actions trace 50725888563](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50725888563)
used the unchanged `b5a2762` classifier. Every example below reached
`needs_description`. The full JD and compressed preview decisions matched for
all eight synthetic examples, including seven failures.

| Work in the synthetic JD | Before this follow-up | Required result in the paired test |
| --- | --- | --- |
| Core Operations Technology, case lifecycle design and application configuration | Drop, `non_tech_department` | Confident `it_systems` |
| IOT Team, hardware, firmware and software interfaces plus validation | Drop, `contrary_duties` | Confident `it_systems` |
| Solutions, MES configuration, testing and deployment under GMP | Drop, `contrary_duties` | Confident `it_systems` |
| Building Workday interfaces | Hidden unsure | Confident `it_systems` |
| Designing and configuring SAP SuccessFactors | Hidden unsure | Confident `it_systems` |
| Leading WMS implementation | Hidden unsure | Confident `it_systems` |
| Building automated dashboards with required SQL and Python | Hidden unsure | Confident `data_analytics` |
| Analytics intern, exploratory analysis under What You Will Do and SQL/Python under Requirements | Confident `data_analytics` | Remain confident |

### Causes and narrower changes

- **Case design.** The earlier matcher expected a verb before the lifecycle
  and a short uninterrupted phrase between configure and case types. It missed
  a lifecycle design deliverable with stages and steps followed by a separate
  application requirements list. The new path pairs lifecycle evidence with
  configuration of application requirements containing case types and data
  objects. Routine case entry and platform familiarity do not qualify.
- **Engineering.** Generic process compliance plus corrective action used to
  force a drop ahead of the ordinary weak-title and department checks. Quality
  procedures now need independent support. Interface definition plus validation
  tests and manufacturing software deployment establish systems work. GMP,
  industry and title alone do not establish implementation.
- **Enterprise work.** The old v4 change discarded entire sets of distinct
  signals and removed named products from weak-role corroboration. This affected
  both the department fallback and the ordinary JD path. Restored `signals`
  and `corroboratingWork` to `1a93aa6`. Direct implementation evidence now
  covers enterprise interfaces, configuration and rollout ownership.
  The insufficient-evidence checks focus on routine record entry or text
  made up entirely of a tool list and familiarity language.
- **Analytics.** Creating automated dashboards is a deliverable. The classifier
  pairs it or exploratory analysis with tooling from the role and mandatory
  requirements. Dashboard readers and preferred tools have paired controls.
  The separate-heading intern example already passed at `b5a2762`. The reported
  live loss for that role remains unexplained without its exact stored inputs.

`TestStoredDutyDecisions` checks listing, direct JD, observed JD and compressed
preview on the same synthetic text. The integration and analyst controls also
cover routine platform users and procedural audits under matching titles.
`TestConflictingDepartmentReachesDetail` now fetches the expanded lifecycle
and application requirements description in a fixture with a changed department.

**Scope of evidence.** The original [v3 trace](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50720918388)
and [prior v4 tip](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50723188437)
had identical states for all 336 spot rows. The independent preview still found
additional holds and visibility losses. No live snapshot, cohort or stored job
was accessed here. The examples cannot establish how many of the 17 additional
holds and 31 hidden outcomes will disappear. Review those separately as described
below. Exact-tip metrics and the row-by-row comparison are in the handoff.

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

For ambiguous roles, the classifier uses responsibilities (or unheaded role text)
after employer boilerplate removal. Partner context, prospecting and tracking
together indicate commercial work. The procedural quality test requires corrective
work, a quality procedure or audit, and evidence of carrying it out or checking
compliance. Corrective actions and process compliance alone cannot exclude a role.
Root cause analysis in procedural QA requires a separate analytics duty for
an analytics result. Software test automation, systems delivery, technical
pre-sales and hands-on analytics remain in scope.

The initial bump from v3 to v4 invalidates list ETag reuse until a complete
apply. This follow-up **stays at v4**. Boards already at v4 will not get another
ETag invalidation. Unchanged detail-only sources may reuse stored bodies and
labels. Nothing here refreshes existing descriptions or applies preview results.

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
naukri247 reclassify --dry-run --manifest-out out/naukri247-duties-v4-review.json
```

The command reads published jobs and employer cohorts in a read-only,
repeatable-read transaction and creates local manifest files, including numbered
overflow files if needed. Review every proposed hold and relabel against the
current title, department, team, body and worksite. Count moves to unsure as
visibility losses. Check a blind sample of confident keeps as well. Already
hidden jobs are absent from this preview. Reconcile the two intended drops,
the Pega decision, all 17 additional holds and all 31 additional hidden results
against a baseline from the same snapshot. Record unrelated changes separately. No live preview, hold, relabel or
publication change was performed here.

## Limits

These are bounded English patterns. Reordered wording, incomplete descriptions,
unmarked employer text and mixed duties can still cause misses. Platform and tool
lists are weak evidence. A clear technical title or independent mandatory skills
can still decide a role. No live error rate or catalog impact is inferred.

## Earlier Actions and regression review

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
enterprise delivery. Revision `b5a2762` requires both signals in the same clause,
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
patterns. Revision `bdccf34` recognizes conducting exploratory data analysis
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
2 foreign and 1 dual-label exclusions stayed dropped. Compare the follow-up with the same v3 vector and audit counts at the exact tip.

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
