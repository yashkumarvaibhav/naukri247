# Relevance rules — 2026-12-11

## Plan location fix — 2026-12-11

The live apply incident removed 40 remote listings when the plan tried to infer their location
from the stored text “Remote.” The operator rolled back the batch. The relevance plan now
copies the stored country codes, remote scope, location-unknown flag, work mode and job type.
Apply updates domains, subdomains, unsure status and role evidence, plus the derived search
tags. Location re-derivation belongs to a separate action with the full crawl inputs.

Apply validates every pending row before writing. It rejects any relabel with changed location
or job type and requires every relabel-only job to remain in `jobs.published_jobs`. It checks
the actual view again before committing. Explicit holds still remove their intended jobs.
Rollback restores location metadata for legacy receipts that recorded a metadata change.
Current receipts roll back classification and preserve later location or job-type edits.

`reclassify --dry-run` reports `location_would_change` for each proposed relabel and an
aggregate `relabel_location_changes` count. The Postgres regression covers 20 India-remote
and 20 worldwide-remote jobs with location text “Remote,” one explicit hold, and whole-batch
rejection for blanked location, changed job type or an unpublished domain. The crawler CI
runs the fixture explicitly.

## Catalog follow-up — 2026-12-11

The API parity job on main `774b796` regenerated the profile catalog with
`tools/export-profile-catalog.go` and uploaded it before failing on the committed-file diff.
The follow-up uses that exact GitHub Actions artifact. Its embedded source hashes match the
checkout. Artifact SHA-256 is `84a58fac76bc02b0b8ecbefc6e0a957cd2a9f555ddf5fd0965b4ea6fcc19b1bc`.
[Main run 48699529468](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48699529468)

The catalog has 2,037 canonical skills and 31 roles. It adds `Platform Designer` and removes
`Understand`. The context rules leave every other existing skill row and lookup intact, and
the role IDs and names are unchanged. The API reads saved profiles from the stored document,
so an existing `Understand` value remains readable. Catalog lookup no longer recognizes it.
If a profile save resubmits that name with `custom: false`, the API rejects the save as
`invalid_profile`. This follow-up includes no profile migration or data deletion.

## Fix round 2 — 2026-12-11

The owner’s second blind audit of `3a55d7f` measured 618 proposed hides. Among the sampled clear
cases, 179 of 184 keeps were tech and 57 of 80 hides were non-tech. The latter result was
71.3%, below the 90% live hide-precision target. The `contrary_duties` reason accounted for
16 of the 23 false hides.

- Client and stakeholder relationships no longer count as sales evidence. Deploying, configuring,
  migrating, administering and supporting customer systems count as technical work. A named
  engineering or technical role is protected from the generic contrary-duty rule. In explicitly
  mixed commercial titles, sales duties must outweigh technical delivery to justify a drop.
  Balanced or sparse evidence keeps the posting as `tech_unsure`.
- Commercial, operations, GTM and industry words do not override technical roles. This covers
  software development for insurance or sales tooling, technical program operations, and enterprise
  systems engineering with a commercial remit. Semiconductor metrology process development maps to
  `semiconductor_process`. Cleanroom alignment and production support can still establish a drop.
- D-169 exclusions target AI training and evaluation tasks, data labelling and transcription/dubbing
  gigs. Freelance or contract status supplies no reason to discard an engineering job.
- Added scoped exclusions for utility power application engineering, industrial plant and conveyor
  projects, bid/proposal management, HVAC manufacturing QA/QC, and supplier quality in pharmaceutical
  manufacturing. Software development and board design retain their existing scope.

### Fix-round 2 results

Before is the audited `3a55d7f` run. The 354 benchmark rows and their labels are unchanged.

- Keep precision **98.2% → 96.0%**, with **3 → 7** false keeps.
- Keep recall **98.8% → 98.8%**, with **2 → 2** false drops.
- Domain accuracy **98.8% → 98.8%**.
- Sub-domain micro-F1 **0.954 → 0.954**.

All four D-033 bars passed. The four additional benchmark keeps are Manager, Renewals, Solutions Engineer
(Security, GSSO), Escalations Management Team, and Senior Applied Value Engineer. The stricter evidence
requirement retains these cases on the saved excerpts.

- First audit regressions **39/39 → 39/39**. All 27 tech and 12 non-tech decisions pass, with four unsure keeps.
- Second audit regressions **0/28 → 28/28**. All 23 tech and 5 non-tech decisions pass, with one unsure keep.
  The starting results come from the recorded branch decisions in the second audit file.

The second fixture set uses the saved descriptions with contact email addresses redacted, alongside the
first set. Both sets were selected from prior misses. The owner’s third blind sample is the next live
measurement. CI runs both fixture sets and the read-only publication preview fixture. The temporary
focused workflow was removed after its verification run.
[Focused CI run 48696903868](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48696903868)

## Fix round — 2026-12-11

The owner’s live audit of `ce264fa` identified 791 proposed hides out of 10,101 published jobs. The blind sample
found 27 real tech jobs among 83 clear hide cases. The fix round prioritizes retaining those jobs while still
requiring affirmative evidence before a hide.

- A posting with an observed JD that supplies too little role evidence now stays visible with `tech_unsure`
  and a general domain label. This includes empty descriptions, employer boilerplate, and weak titles.
  A clear excluded occupation, gig, non-tech duty, or a non-tech department without technical duties can
  support a drop. Technical work found in the JD can establish relevance in a non-tech department.
- Added title families for threat research and hunting, incident response, SOC/MDR, vulnerability
  management, security risk and GRC, network administration, cloud and platform architecture,
  database and storage engineering, and agent/LLM runtime work. Computing research and technology
  internships can qualify from their actual discipline and duties.
- Added affirmative exclusions for teaching and training, learning-experience design, content creation,
  proposal writing, admissions, unpaid volunteering, biostatistics, mechanical testing, channel sales,
  and power-equipment testing and projects. Technical role and duty evidence preserves cases such as
  an engineer developing ERP systems for a manufacturing team. A mixed commercial SDE title with
  sparse duties also remains unsure. An unsure listing alone does not confirm a tech witness for seed
  verification.
- `TestReclassifyPreviewAndPlan` covers both a proposed hold with positive non-tech duties and a
  relabel-only proposal for an empty JD. The fixture compares the stored catalog before and after
  preview and planning. The full workflow runs the audit regressions and this fixture explicitly as
  well as running the race suite.

### Fix-round results

The 354 D-033 benchmark rows and labels were kept unchanged. Before is the audited `ce264fa` run.

- Precision 100.0% → 98.2% (0 → 3 false keeps).
- Recall 98.2% → 98.8% (3 → 2 false drops).
- Domain accuracy 98.2% → 98.8%.
- Sub-domain micro-F1 0.952 → 0.954.

All four D-033 bars passed. The three gold drops retained in the benchmark are Business Analytics
Int Analyst, Senior Specialist, Implementation, and Ops Sup Sr Supervisor. The benchmark code now scores
an observed listing even where the saved excerpt is empty, matching the publication preview path.

The former hidden misses are now 39 visible regression fixtures. They use the full saved descriptions with
contact email addresses redacted. The before result uses the live branch decisions stored in the audit
file. The after result replays the fixtures offline. All 27 gold keeps are retained, including 6 unsure keeps,
and all 12 gold drops are rejected. The input was selected for prior misses, so the 0/39 → 39/39 result
measures correction of those cases. The owner’s new blind sample will measure live performance separately.
No fresh live catalog totals are available from this round. The temporary focused workflow used
to inspect the before/after cases was removed after verification.
[Focused CI run 48693731118](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48693731118)

## Progress

- Started `task/relevance-rules` in its own worktree at `origin/main` commit `8fd08ae`.
- Implemented the rules-only filter, contextual skill extraction, and read-only operator previews.
- Resynced the benchmark to the owner's corrected 114 rows. The original 240 rows are unchanged.
- Verified the benchmark and both preview paths in GitHub Actions with its Postgres fixture.
- Added the owner-reported pre-sales/SDE regression with a synthetic Workday detail response.

## Decision rules and examples

- **Employer introductions.** When headings are absent, company introductions are removed from the fallback role text.
  The classifier also ignores normalized prose paragraphs repeated in three distinct postings from the same employer.
  A repeated paragraph inside one JD counts once toward that threshold. The crawler combines refreshed bodies with
  archived bodies from the same company, replacing the archive copy for each refreshed source. A Genpact introduction
  about agentic AI cannot make an accounts-payable posting technical. The full description is still stored.
- **Distinct specialty evidence.** Each phrase family contributes at most one hit. An exact dictionary match and
  the same phrase count once together. Repeating “microservices” in a general software JD cannot create a backend tag.
- **Weak titles and departments.** Engineering, Technology and R&D need duty evidence, and Non IT supplies no IT signal.
  A bare Systems Engineer title cannot outrank power-quality and turbine duties. A technical finance-systems title can
  still establish `it_systems`.
- **Exclusion families.** Added coverage for F&A, AP, I2C, underwriting, actuarial and credit operations,
  strategy, SEO, sourcing, growth, manufacturing-related titles, optics, metrology, power and training.
  Explicit roles survive ambiguous context words. Examples include IT Operations Lead, Security Compliance Operations
  Lead, Clinical Data Engineer and ASIC Power and Thermal Engineer.
- **Electrical and thermal boundaries.** Design and testing of boards, schematics and PCB layouts establish
  `board_hardware`, as in Fortive Electrical Engineering and ASML Electrical Engineer. A manufacturing or NPI remit
  drops, as in Cisco Electrical Engineering Technical Leader. A power-plant or consultancy engineering role also drops.
- **Misleading title tokens.** iOS/iPhone requires a developer or engineer title, so Toloka phone recordings drop and
  iOS Developer stays. Clinical research without ML work, F&A delivery management, aptitude QA faculty,
  optical Front End Nights, vacuum/power systems engineering and export-import MIS no longer pick up their
  former software specialties.
- **Mixed commercial and engineering titles.** A sales, pre-sales, customer support or marketing title
  with a specific engineering role requests the description. BrowserStack JR103810 has SDE and automation testing
  in the title. The mocked Workday regression fetches the detail and keeps it as `software_it` / `qa_test`
  when the duties are writing Selenium tests and integrating test frameworks. A mixed SDE title with sales
  quotas, demos and account management drops after detail. A plain Pre-sales Solutions Engineer still drops
  at the title stage. The rules use role language only. The regression uses a synthetic description.
- **Chip role families.** ASIC Engineer and chip/SoC power design use `asic_digital_design`.
  SoC timing and ASIC physical implementation use `physical_design`. Analog, memory and HBM layout use
  `analog_mixed_signal`. Pre-silicon validation uses `design_verification`, and post-silicon validation/bring-up uses
  `post_silicon_validation`. SSD/NAND/NVMe validation adds `embedded_firmware` and `qa_test`, while IC package
  development uses `semiconductor_process`. A clear software title cannot gain a hardware specialty solely from its JD.
- **AI/ML.** Model training and serving, ML development, or explicit AI engineering can establish `ai_ml`.
  Java Technology Lead and Ad Server Engineer stay backend when AI is a tool or passing reference.
  A clear Software Engineer title retains `software_general` when evidence does not establish a specialty.
- **D-169 relevance.** Freelance AI-trainer projects, AI data-gathering gigs and language-led L1 support desks drop.
  Technical Support Engineer stays. Business analytics needs a core analysis duty and working SQL, Python or BI.
  Running SQL to process claims submissions, coordinating investigations, and managing logistics with preferred SQL
  do not qualify. Building risk scorecards with SQL/Python and hands-on quantitative demand forecasting qualify.
- **Dictionary.** Removed Understand. Context distinguishes Retention (UPF retention cells), Teams (Microsoft Teams),
  Linear (issue tracking), Hypothesis (the Python test library), Specify (design tokens), Datasets (Hugging Face),
  Assembly (x86 assembly), Transformers (neural models), Express (Node.js), Electron (desktop framework), Metal
  (Apple graphics), CDC (clock-domain crossing or change data capture), Lean (theorem prover), and Spring
  (the Java framework). Go, C and R require programming context. “We use Go and PostgreSQL” names an
  implementation stack. “Go to level C” supplies no programming evidence.

## Benchmark

The corrected TSV contains 78 drops and 36 keeps. Posting IDs 20451, 17939 and 20218 have the revised drop labels.
The seven uncertain rows are absent. The combined benchmark has 354 rows. Both runs below use the same labels and
requirements excerpts. Excerpts were prepared from the plain source descriptions with the crawler's section and
800-character decisions CSV logic, using the Go heading patterns in a lightweight data-preparation script.

The original gate remains precision, recall and domain accuracy ≥ 95%, with sub-domain micro-F1 ≥ 0.90.

- **Base `8fd08ae`.** Precision 80.3%, recall 93.5%, domain accuracy 89.4%, sub-domain micro-F1 0.873.
  Keep true positives 159, false positives 39, false negatives 11.
- **Revised rules.** Precision 100.0%, recall 98.2%, domain accuracy 98.2%, sub-domain micro-F1 0.952.
  Keep true positives 167, false positives 0, false negatives 3. The separate 16-row synthetic holdout scored
  100.0% precision, recall and domain accuracy, with sub-domain micro-F1 1.000.
  [GitHub Actions comparison and preview fixtures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48687910037)

The 354-row benchmark covers the stored-posting review and the original benchmark. JR103810 and its
commercial neighbors are separate regression cases. Title-stage drops are never stored as jobs and skip
detail fetch. The database therefore cannot measure the current false-drop rate for listings like JR103810.

### Remaining differences from gold

Three keeps are missed on the clipped evidence:

- **Principal Engineer (L5)** has a generic title and a Greenhouse excerpt that ends in the employer introduction.
- **Business Analyst (Wholesale Credit Risk & Python)** names Python, and the excerpt ends before the hands-on duties.
  The revised D-169 policy requires core analysis evidence.
- **Vice President – Wealth Operations Analytics** has the gold `data_analytics` label. Its 800-character
  excerpt cuts off before the SQL, Python and BI qualifications.

Fifteen kept postings have different specialty sets:

- **Sr. Data Scientist**, **Senior Data Scientist (Agentic Solutions)**, **Scientist III, Computational Biology**,
  and **Engineer, IT, AI Enablement** lack the additional gold `ai_ml` tag. The first has substantive predictive
  model development and evaluation, so this is a rule miss. The Agentic Solutions excerpt primarily asks for
  familiarity with specific AI tooling. The AI Enablement excerpt describes low-code enterprise agent integrations.
  Those two older `ai_ml` labels are worth review under the current duty standard. The benchmark labels remain.
- **Cloud Software Development Engineer** gets `backend` instead of `full_stack` alongside `devops_cloud`.
  **Software Engineer – Cloud: Azure** and **Cloud Developer – Golang** miss a gold `backend` tag.
- **Associate / Technical Lead, Software Development** and **Associate / Specialist, Software Technology** gain
  `backend` alongside `software_general`. **Software Development Engineer** retains a surplus `software_general`.
- **Hardware Engineer** gets `hardware_general` with gold `board_hardware`.
  **Staff Engineer, DDEG Design Methodology** misses `design_verification` alongside `cad_eda`.
- **Staff Engineer, AI & Autmation** misses the gold `software_general` alongside `ai_ml`.
  **Staff Software Engineer – AI/ML** misses `full_stack`. **Specialist IS Engineer, Commercialization Technology**
  misses `data_engineering` alongside `it_systems`.

## Audit commands

Run these with the audit database configuration from the chosen audit host.

```sh
naukri247 reclassify --dry-run --manifest-out out/naukri247-relevance-holds.json
naukri247 publication-holds plan --manifest out/naukri247-relevance-holds.json
naukri247 reextract --dry-run
```

The relevance preview reads `jobs.published_jobs` and the supporting canonical records in one PostgreSQL
`REPEATABLE READ READ ONLY` transaction. It prints before/after job, domain, sub-domain and cause counts. Stored
jobs without typed role evidence count under `legacy` before the preview. Drops are counted under `drop/<reason>`
after the preview. The preview path skips migrations. Its only file output is the requested manifest and any numbered
siblings. Each manifest contains at most 500 jobs and can be passed to `publication-holds plan` independently.
The first file uses the supplied path. Additional files use suffixes such as `.002.json`. Existing files are preserved
if a path conflicts. A no-change preview writes an empty, plan-compatible manifest.

Extraction version 5 makes older jobs eligible for refresh. The `reextract` preview still reports existing
coverage counts and now prints the before/after number of published jobs that carry each reviewed skill, counting
a job once across both required and preferred lists. In the seeded Postgres test, one affected posting became eligible,
and the preview reported zero writes while preserving Python as a required skill:

```text
version=5 dry_run=true scanned=1 eligible=1 updated=0
skill="Retention" before_jobs=1 after_jobs=0
skill="Teams" before_jobs=1 after_jobs=0
skill="Understand" before_jobs=1 after_jobs=0
```

[GitHub Actions preview evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48687910037)

## CI evidence and scope

The temporary `.github/workflows/relevance-evidence.yml` made the base comparison reproducible without running
builds or tests on the laptop. In GitHub Actions it copied the corrected benchmark into an archive of `8fd08ae`,
then scored the base and candidate against that file. It also captured candidate misses and the read-only preview
fixture output. The temporary workflow was removed after evidence collection. The standard `crawler (task)`
workflow remains the branch gate. It runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`,
`govulncheck ./...`, `go test -race ./...`, the benchmark, extraction and calibration checks, and Linux builds
for amd64 and arm64. All execution used CI. The live reclassify and reextract commands, production database,
Mudit's server and deployment were outside this run.

Commit `d002529` addressed a separate blocker exposed by the crawler workflow's `govulncheck`. Run
[48685479900](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48685479900) reported GO-2026-7052,
GO-2026-7051, GO-2026-7049 and GO-2026-7038. It identified Go 1.27.5 and `golang.org/x/net` v0.64.0 as the patched
releases. The Go version and checksum-pinned dependency updates, including `x/text` and `x/sync` required by
the upgraded module graph, keep the existing gate operational. The advisory check remains enabled.
[Go releases](https://go.dev/dl/) · [x/net v0.64.0 module](https://proxy.golang.org/golang.org/x/net/@v/v0.64.0.mod)
