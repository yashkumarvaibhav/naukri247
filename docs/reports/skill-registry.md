# Shared skill registry

## Progress

- Started from db710a8 on task/skill-registry. Added regression tests first for the frozen classifier, phrase and alias ownership, profile merging, catalog repair and dry-run output. The 120-clause fixture omits job IDs and titles.
- Added the public clause fixture explicitly because `*.jsonl` is ignored by default.
- Red CI confirmed the baseline. [Crawler 51555377831](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51555377831) found 98/166, with 4/104 wrong (12 GitHub, 14 Stimulus, 39 SQL, 63 Algorithms). The Trino ownership and preview regressions failed. [API 51555340231](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51555340231) failed only the new test at MS SQL.
- Sync now compares stored owners and repairs changes with a guarded upsert. Read-only preview compares sets per published job and reports the top 20 gains and losses by job count.
- Replaced capped extraction vocabularies with registry.json. Added metadata and integrity tests, isolated extraction ownership, list boundaries and contextual matching. Extraction version is 7. Exporter includes the data hash.
- Regenerated the additive profile catalog. API checks spelling ownership and provenance. Stored skills normalize on read and save, with independent maxima for years and level. Résumé list parsing retains compound slash spellings.
- [First registry CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51556597939) found 164/166 with 7/218 wrong. Restricted Foundation and memory terms to technical evidence, added Gulp, IIS and Pega, and moved extraction cues into registry data. Expanded punctuation and experience invariants.
- Added matching regression coverage for old names and metadata isolation. Applied CI Java formatting and refreshed the generated catalog. Extended résumé list handling to qualified slash terms and named service groups.

- [Crawler 51557670996](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51557670996) passed on 54ca0b1. The [API build on 638e99e](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51557777278) passed catalog parity and the Java suite. The closing commit adds matching punctuation cases in both languages, metadata checks and this report. Exact-tip results accompany the handoff.
- Audited `trial.jsonl` and `lost.jsonl` from the 9,063-job run at 6a84055 and added failing regression tests first on `33e6f34` (`TestLiveAuditFixes` and `ProfileCatalogTest`). Red CI confirmed the gaps: [Crawler 51568940932](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51568940932) and [API 51568941081](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51568941081).
- On `af9b5e0`, added URL/email stripping and degree-field suppression in `registry.go`, restricted homonyms/places/employers (`gtm`, `kong`, `vcs`, `dataflow`, `ant`, `axi`, `saif`, `sbt`, `avr`, `jpa`, `mdm`, `sse`, `dsp`, `roadie`, `aws certified`, `rest assured`, `dfm`, `ios`), relaxed unconditional/everyday-guard rules (`dbt`, `Airflow`, `Snowflake`, `Postman`, `Helm`, `React`, `Microsoft Excel`), added bare-line and skill/product-list acceptance for non-strict context terms, merged versioned entries (`JUnit 5`, `PCIe Gen3`–`6`, `DDR3`–`6`, `LPDDR4`–`5`, `HBM2`–`3`, `USB 2.0`/`3.0`/`4`, `AXI4`, `ARMv7`–`9`, `OpenLane 2`), merged `Linux administration` into `Linux`, split `Data structures and algorithms` into `Data Structures` and `Algorithms` (moving `dsa` to `Data Structures`), and regenerated `profile-catalog.json`.
- On `e04f2c3` and `936eae9`, guarded `AWS` against `AWS Certified Welding Inspector`, added `socs` to `SoC` while keeping `NOC/SOC` operations centers excluded, and got a green [Crawler 51573196731](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51573196731) run (`dev.jsonl` 165/166 = 99.40%, 4/216 = 1.85% wrong; classifier and all existing suites unchanged).
- Closing commit adds final versioned/alias regression cases in Go and Java plus the live-audit summary and line-by-line `lost.jsonl` accounting below. Exact-tip CI run IDs accompany the final handoff.

## Verification

The two workflows trigger on different paths. The final push includes crawler and
API tests so both run at the same commit. To find the exact-tip runs use
`gh run list --branch task/skill-registry --commit "$(git rev-parse HEAD)"`.

- I used Git, targeted file reads, Python for offline data editing and report preparation,
  `gofmt -w` on changed Go sources, `git diff --check` and the GitHub CLI for CI and
  formatting artifacts. I prepared the catalog JSON from the registry and existing
  taxonomy export. The API workflow regenerates it from Go and requires byte parity.
- Crawler CI runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`,
  `govulncheck ./...`, `go test -race ./...`, named benchmarks and Linux amd64 and arm64 builds.
  Its extraction-sample step includes `go test -count=1 -v -run '^TestExtractionVocabulary$' ./internal/skills`
  as part of a longer selector. The dev subtest records all misses and wrong hits.
- API CI copies `tools/export-profile-catalog.go` below `crawler/cmd/profile-catalog`,
  runs `go run ./cmd/profile-catalog "$GITHUB_WORKSPACE"` from `crawler`, then
  `git diff --exit-code -- api/src/main/resources/profile-catalog.json`. It also runs
  `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`,
  isolated database checks, browser flows and Java formatting checks.
- The operational preview command is `naukri247 reextract --dry-run`. I did not run it
  against live data. CI exercises the read-only repeatable-read transaction and verifies
  the archive snapshot does not change. Qualification-band moves alone do not count.
  A rename counts once in each direction. Names are ranked by distinct jobs, then alphabetically.
- No local builds or tests, live requests to job sources, database connections, SSH,
  model calls, deployment or merge. No changes to the section splitter, requirements
  reader, scoring formula, RulesVersion, web, migrations, workflows or schedules.

### Cross-system behavior

`catalog.go` has the same SHA-256 as db710a8. The isolation test checks that file
and runs the same input through classifier, extraction and classifier again. The
classifier still assigns Trino to Presto. The registry owns its entire spelling map.
The archived-year, fresher and seniority tests remain in place. The new coverage
test adds registry skills to otherwise identical clauses and compares non-skill facts.

Go and Java check identical spellings, including punctuation, case, spaces and
retired names. I read `web/src/profile.ts` functions `normalize` and `known`.
They keep letters, numbers and `+#./`, collapse other runs to a space, and look up
canonical names before aliases. All tested profile spellings have a unique owner
under that rule. The editor still receives Name, Category and Aliases.
`MatchingFilters` canonicalizes must-have filters, `MatchingJobsRead` expands the
old job spellings, and `Matching` resolves both sides. The new matching test checks
that a merged job name matches once and a family or implication adds no credit.

## Development sample

Use only the 120 clause texts for extraction. Resolve both must and ok labels through
the current registry. Each canonical prediction counts once per clause. Recall is
must hits divided by all must labels. Wrong rate is predictions outside both label
sets divided by all predictions, including allowed optional hits. The sample favors
missing skills and is a development set, so the results do not estimate production accuracy.

| Run | Must found | Misses | Allowed optional hits | Wrong / predictions |
|---|---:|---:|---:|---:|
| db710a8 rules | 98 / 166 (59.04%) | 68 | 2 | 4 / 104 (3.85%) |
| Registry v7 | 165 / 166 (99.40%) | 1 | 47 | 4 / 216 (1.85%) |

The total number of wrong hits stayed at four. The rate fell because more correct
and allowed skills were found. All four baseline errors disappeared, with different
errors in the expanded vocabulary. The requested thresholds are 95% recall and
at most 3% wrong. Clause numbers are the original zero-based `n` values.

| Clause | Result | Evidence and label review |
|---:|---|---|
| 54 | Missed Android | The text names Android SDK. The label requires Android and allows Android SDK. The longer SDK name wins. I would allow the specific SDK to satisfy the platform label in a future assessment. |
| 84 | Wrong Code review | The clause explicitly discusses RTL/TB code review. I would allow the technical practice. |
| 89 | Wrong Data ingestion | Explicitly listed alongside pipeline design. I would allow this practice. |
| 89 | Wrong ELT | ETL/ELT names two distinct processing orders. The label lists only ETL. I would allow both. |
| 119 | Wrong Performance optimization | The wording names this practice explicitly. It is broader than the two security protocols in the label. I would allow it. |

I kept these disagreements in the score. Clause 118 uses Shell for Bash. That is
the existing vocabulary convention, though Shell alone does not identify a particular interpreter.

### Existing benchmarks

The [base run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51504896329)
and [v7 run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51557670996)
show identical classifier benchmark counts (168 true keeps, 7 false keeps, 2 missed keeps,
199/5/14 sub-domain true positives, false positives and misses). The 329 archived year
cases remained at 327 correct, the 80 year audit cases at 74 correct, and the 122
fresher cases at 30 true positives, zero false positives and zero misses.

The existing qualification tests score exact names and required/preferred placement.
I left their labels, thresholds and interpretation unchanged.

| Corpus | Precision before → after | Recall before → after | Correct / extra / missed after |
|---|---:|---:|---:|
| Archived skills, 56 excerpts | 98.89% → 91.18% | 95.70% → 100% | 93 / 9 / 0 |
| Audit skills, 128 excerpts | 94.25% → 77.50% | 67.77% → 76.86% | 93 / 27 / 28 |

Both old suites lose measured precision. For example, archive 21.3 names device
driver development and multi-threading but labels only Linux. Archive 37.4 names
synthesis and timing analysis but labels only Lint and CDC. Some extras are valid
new vocabulary. The table includes all extras, and no correction is assumed for
the remaining differences. These broader results limit how far the dev score can
be generalized.

### Baseline misses by zero-based clause

| Clause | Missing must labels |
|---:|---|
| 3 | SPC |
| 4 | Android |
| 7 | Power BI, Gemini |
| 9 | Metabase, Retool |
| 12 | GitHub Copilot, Devin |
| 14 | Functional coverage, Assertion-based verification |
| 17 | Adobe Experience Manager |
| 18 | Signal integrity, EMI/EMC |
| 21 | Logic analyzer, Oscilloscope |
| 22 | Retrofit |
| 29 | Place and route |
| 30 | ClearML, MLOps |
| 31 | Wi-Fi, Bluetooth |
| 33 | MBIST |
| 39 | C#, SQL Server |
| 41 | Claude Code, Cursor |
| 45 | Design verification |
| 47 | Clock tree synthesis |
| 50 | AWS Lambda, AWS API Gateway, AWS Amplify |
| 51 | RF design, Keysight ADS, HFSS, CST |
| 54 | Android |
| 57 | RTL design |
| 61 | Machine Learning |
| 64 | Infrastructure as Code |
| 67 | Snowflake, Data warehousing |
| 70 | LangGraph, Temporal |
| 71 | Emulation |
| 72 | Celonis |
| 75 | AWS EKS, Google Kubernetes Engine |
| 77 | Physical design |
| 78 | iOS |
| 79 | Signal integrity |
| 87 | Logic synthesis |
| 89 | ETL, Data pipelines |
| 91 | EMI/EMC |
| 95 | LangGraph |
| 96 | SPC |
| 97 | Gulp |
| 105 | Salesforce, Salesforce CPQ |
| 110 | OneStream |
| 113 | Power BI, Data visualization |
| 114 | Claude, Gemini, Prompt engineering |
| 118 | Bash, SKILL |
| 119 | JWT |

## Inventory

| Measure | db710a8 | Registry |
|---|---:|---:|
| Canonical extraction names | 2,037 | 2,563 |
| Distinct normalized spellings including canonical names | 2,189 | 3,589 |
| Spelling collisions between owners | 3 | 0 |
| Frozen classifier names | 161 | 161 |
| Sub-domain IDs | 31 | 31 |

The original inventory has 1,026 entries with jobs and 1,011 with zero jobs across
the supplied 9,063 postings. I used the examples in `used.jsonl`, all 325 rows in
`missing.tsv` and the useful technical phrases among the 1,500 raw candidates.
Mention frequencies include introductions and benefits. These files do not contain
all the original postings. There is no new live-job coverage count or archive backfill.

The registry keeps 1,949 existing canonical names and introduces 614
canonical spellings, including renamed entries. Merged versioned/generic entries
(`JUnit 5`, `PCIe Gen3`–`6`, `DDR3`–`6`, `LPDDR4`–`5`, `HBM2`–`3`, `USB 2.0`/`3.0`/`4`,
`AXI4`, `ARMv7`–`9`, `OpenLane 2`, `Linux administration`) remain resolvable as
aliases on their base skill, while `Data structures and algorithms` is split into
`Data Structures` (owning `dsa`) and `Algorithms`. The 2,563 entries comprise
2,027 technologies, 232 practices, 179 certifications and 125 standards.
There are 1,026 aliases in addition to canonical spellings.
General skills can have no family. There are 28 rows with direct implications.

## Name decisions

Each earlier canonical name below resolves through the generated catalog. Names
with several aliases share the same skill ID. Presto keeps Presto, while Trino owns
`trino`. Spark keeps Spark, while PySpark owns `pyspark`. Cadence Spectre owns
`spectre`. Scrum, AngularJS and ASP.NET also get independent owners instead of
mapping to Agile, Angular and .NET. The new names are visible to the existing
profile, matching and must-have query resolvers.

| Former name | Current name | Reason |
|---|---|---|
| (ISC)2 CCSP | CCSP | Same credential under its code or full name |
| (ISC)2 CISSP | CISSP | Same credential under its code or full name |
| (ISC)2 SSCP | SSCP | Same credential under its code or full name |
| ABC logic synthesis | Berkeley ABC | Descriptive name of the Berkeley synthesis tool |
| AI-102 | Microsoft Certified Azure AI Engineer | Exam code for this certification |
| Amazon Kinesis | AWS Kinesis | Vendor-qualified or expanded name for the same tool |
| Amazon Neptune | AWS Neptune | Vendor-qualified or expanded name for the same tool |
| Apache ECharts | ECharts | Vendor-qualified or expanded name for the same tool |
| Apache Hive | Hive | Vendor-qualified or expanded name for the same tool |
| Aria | WAI-ARIA | Examples refer to the WCAG accessibility standard |
| AWS DynamoDB | DynamoDB | Vendor-qualified or expanded name for the same tool |
| AWS Machine Learning specialty | AWS Certified Machine Learning Specialty | Same credential under its code or full name |
| AWS Redshift | Redshift | Vendor-qualified or expanded name for the same tool |
| AZ-104 | Microsoft Certified Azure Administrator | Exam code for this certification |
| AZ-204 | Microsoft Certified Azure Developer | Exam code for this certification |
| AZ-305 | Microsoft Certified Azure Solutions Architect | Exam code for this certification |
| AZ-400 | Microsoft Certified DevOps Engineer Expert | Exam code for this certification |
| AZ-500 | Microsoft Certified Azure Security Engineer | Exam code for this certification |
| AZ-700 | Microsoft Certified Azure Network Engineer | Exam code for this certification |
| AZ-900 | Microsoft Certified Azure Fundamentals | Exam code for this certification |
| Azure Active Directory | Microsoft Entra ID | Earlier or alternate product branding |
| Azure AI Studio | Azure AI Foundry | Earlier or alternate product branding |
| Azure AKS | Azure Kubernetes Service | Vendor-qualified or expanded name for the same tool |
| Azure Purview | Microsoft Purview | Earlier or alternate product branding |
| Azure Security Center | Microsoft Defender for Cloud | Earlier or alternate product branding |
| Certified Ethical Hacker | CEH | Same credential under its code or full name |
| Certified Kubernetes Administrator | CKA | Same credential under its code or full name |
| Certified Kubernetes Application Developer | CKAD | Same credential under its code or full name |
| Certified Kubernetes Security Specialist | CKS | Same credential under its code or full name |
| Chromatic UI | Chromatic | Alternate label for the same UI testing tool |
| Cisco CCNA | CCNA | Same credential under its code or full name |
| Cisco CCNP Security | CCNP Security | Same credential under its code or full name |
| CustomSim | Synopsys CustomSim | Vendor-qualified or expanded name for the same tool |
| Demisto | Cortex XSOAR | Earlier or alternate product branding |
| Diagrams.net | draw.io | Earlier or alternate product branding |
| Doris | Apache Doris | Vendor-qualified or expanded name for the same tool |
| DP-100 | Microsoft Certified Azure Data Scientist | Exam code for this certification |
| DP-203 | Microsoft Certified Azure Data Engineer | Exam code for this certification |
| DP-300 | Microsoft Certified Azure Database Administrator | Exam code for this certification |
| DP-600 | Microsoft Certified Fabric Analytics Engineer | Exam code for this certification |
| Elastic Stack | ELK | ELK is the common stack shorthand |
| FineSim | Synopsys FineSim | Vendor-qualified or expanded name for the same tool |
| Fortinet NSE 4 | NSE 4 | Same credential under its code or full name |
| GCP ACE | Google Associate Cloud Engineer | Same credential under its code or full name |
| GCP PCA | Google Professional Cloud Architect | Same credential under its code or full name |
| GCP PDE | Google Professional Data Engineer | Same credential under its code or full name |
| HashiCorp Certified Terraform Associate | Terraform Associate | Same credential under its code or full name |
| HashiCorp Certified Vault Associate | Vault Associate | Same credential under its code or full name |
| HSPICE | Synopsys HSPICE | Vendor-qualified or expanded name for the same tool |
| Humio | LogScale | Earlier or alternate product branding |
| ISACA CISA | CISA | Same credential under its code or full name |
| Java EE | Jakarta EE | Earlier or alternate product branding |
| Kubernetes and Cloud Native Associate | KCNA | Same credential under its code or full name |
| Kubernetes and Cloud Native Security Associate | KCSA | Same credential under its code or full name |
| Linux Foundation Certified Engineer | LFCE | Same credential under its code or full name |
| Linux Foundation Certified System Administrator | LFCS | Same credential under its code or full name |
| MLlib | Spark MLlib | Vendor-qualified or expanded name for the same tool |
| Nessie | Project Nessie | Vendor-qualified or expanded name for the same tool |
| Palo Alto PCNSE | PCNSE | Same credential under its code or full name |
| PL-300 | Microsoft Certified Power BI Data Analyst | Exam code for this certification |
| PL-400 | Microsoft Certified Power Platform Developer | Exam code for this certification |
| PL-900 | Microsoft Certified Power Platform Fundamentals | Exam code for this certification |
| Power BI PL-300 | Microsoft Certified Power BI Data Analyst | Same credential under its code or full name |
| PrestoSQL | Trino | Earlier or alternate product branding |
| Project Management Professional | PMP | Same credential under its code or full name |
| Red Hat Certified Engineer | RHCE | Same credential under its code or full name |
| Red Hat Certified System Administrator | RHCSA | Same credential under its code or full name |
| SC-100 | Microsoft Certified Cybersecurity Architect | Exam code for this certification |
| SC-200 | Microsoft Certified Security Operations Analyst | Exam code for this certification |
| SC-300 | Microsoft Certified Identity and Access Administrator | Exam code for this certification |
| SC-400 | Microsoft Certified Information Protection Administrator | Exam code for this certification |
| Spectre | Cadence Spectre | Vendor-qualified or expanded name for the same tool |
| Tailwind | Tailwind CSS | Short form of the CSS framework |
| Unity Version Control | Plastic SCM | Earlier or alternate product branding |

### Dropped entries

These have no safe single replacement. No stored row is deleted. A saved skill
that no longer resolves remains available as custom text on profile read.

| Former name | Reason |
|---|---|
| Bearer | Authorization header qualifier |
| Collaborator | Soft skill in reviews of teamwork |
| DSCI | Organization without a named credential |
| ETAS | Vendor without a named product |
| Forge | Ordinary verb and multiple products |
| IASSC | Credential issuer without a named credential |
| Launchpad | Multiple unrelated products and ordinary prose |
| NVIDIA DLI | Training provider without a named credential |
| Polaris | Multiple unrelated products and company names |
| Port | Network term, physical connector or ordinary verb |
| refinery | Industrial process or facility |
| Review Board | Review committee or meeting |
| scc | Several unrelated abbreviations including Ariba and Security Command Center |
| Tabular | Generic data shape, use the named Analysis Services product |

### Context-only spellings

287 spellings carry contextual or negative guards in `registry.json` and `registry.go`.
`dbt`, `Airflow`, `Snowflake`, and `Postman` match unconditionally; `Helm`, `React`,
`Microsoft Excel`, `DFM`, `iOS`, and `AWS` use negative-only checks for everyday prose or
homonyms (`at the helm`, `react to`, `excel in`, `Direct Flash Module`, `Cisco IOS`/`NX-OS`,
`AWS Certified Welding Inspector`). Non-strict context entries (`Flask`, `Calico`, `Spark`,
`Ruby`, `Cypress`, `Hive`, `Apex`, `Prophet`, etc., plus all-caps `REST` in lists) also accept
bare lines and short lists with skill or capitalized product neighbours. Strict homonyms and
acronyms (`Go`, `C`, `R`, `SKILL`, `GCC`, `NoC`, `APS`, `ACE`, `GTM`, `Kong`, `VCS`, `MDM`,
`AXI`, `SAIF`, `SBT`, `AVR`, `JPA`, `SSE`, `DSP`, `Roadie`, `SoC`, etc.) require explicit
domain cues. The name in parentheses is the restricted alias when it differs from the display name.

| Skill or restricted spelling | Reason for restricting it and examples of qualifying evidence |
|---|---|
| Go, C, R | Ordinary verb or single letter. Require programming wording or a language list. |
| A2A | Short for several integrations. Look for agent interoperability, MCP or protocols. |
| Accessibility | Can refer to office accommodations. Require UI, web or compliance context. |
| ACE, CHI | Shared acronyms. AMBA bus names such as AXI or AHB identify these interfaces. |
| Ada, Agda, Ballerina, Carbon, Chisel, Crystal, Delphi, Elm, Gleam, Idris, Julia, Mojo, Nim, Pascal, Pony, Racket, Zig | Ordinary names, materials and places. Require programming languages or compilers. |
| AFS, APS, Cadence Spectre (spectre), XA | Short names overlap other tools. Require SPICE, Virtuoso or simulation evidence. |
| Agile | Often means adaptable. Require development, Scrum or process terminology. |
| Airflow, Apache Iceberg (iceberg), dbt, Hive, Snowflake | Common nouns and abbreviations. SQL, warehouses or pipeline tools indicate the data stack. |
| Algorithms | Often describes a product. Look for data structures, complexity, graph or sorting work. |
| Amplitude | Physical property. Analytics, Mixpanel or tracking indicates the product. |
| Apache Doris (doris), BadgerDB, Caffeine, caret, Census, Chubby, Dragonfly, Estuary, Feast, Garnet, Ignite, Materialize, Maxwell, Pebble, Prophet, Shiny | Names and everyday nouns. Require databases, caching, data processing or analytics tools. |
| Apex | Ordinary peak or court name. Require Salesforce, Lightning or SOQL. Oracle APEX has its own spelling. |
| Apollo, Relay | Several unrelated products. Require a GraphQL or React client context. |
| ARM | Body part or infrastructure template. Require processor, embedded or architecture cues. |
| Astro, Biome, Bun, Detox, Ember, Emotion, Gatsby, Hotwire, Husky, Jasmine, Jest, Karma, Meteor, Mocha, Parcel, Prettier, Recoil, Remix, Rollup, Rush, Sails, Turbo, Yarn, Yup | Everyday words and project names. Require frontend, JS build or testing tools. |
| AWS Amplify (amplify), AWS Athena (athena), AWS Aurora (aurora), AWS Bedrock (bedrock), AWS Glue (glue), AWS Lambda (lambda) | Verbs, names and physical objects. Require AWS or companion service evidence. |
| AWS API Gateway (api gateway) | Any provider can offer a gateway. Require Amazon or Lambda stack evidence. |
| AWS ECS (ecs), AWS EMR (emr), AWS KMS (kms), AWS MSK (msk), AWS SNS (sns), Azure Data Factory (adf), Azure DevOps (ado), Google Cloud Storage (gcs), Oracle Cloud Infrastructure (oci) | Acronyms shared across industries. Require cloud services, orchestration or data-platform evidence. |
| Azure Bicep (bicep) | Muscle. Azure and infrastructure automation identify the language. |
| Backbone, Stimulus | Metaphor and verification stimuli. Require JavaScript, Rails or frontend tooling. |
| Backstage, Shortcut | Venue or keyboard shortcut. Require issue tracking or developer platform signals. |
| Bare metal | Could describe a material. Require systems, embedded or provisioning work. |
| Bash (shell) | Physical casing or company. Require scripting, Unix or other languages. |
| Beats, Heartbeat | Ordinary verb or heartbeat signal. Require the Elastic stack. |
| BMC | Could refer to a software vendor. Firmware, IPMI or server management identifies the controller. |
| Boost, STL | Common verb and unrelated file format. Require C++ or library terminology. |
| Bootstrap | Startup verb or statistical method. Look for CSS or web frameworks. |
| Bottle, Falcon, Pyramid, Tornado | Objects and brand names. Require Python web or server frameworks. |
| Caching | Broad activity. Look for a cache system, database, API or performance context. |
| Cadence | Also a work rhythm. EDA, PCB or IC design distinguishes the tools. |
| Calico, Contour, Flannel, Goldilocks, Harvester, Headlamp, Longhorn, Octant, Popeye, Rook, Stash | Ordinary names and objects. Require Kubernetes, ingress, networking or cluster storage. |
| CAN bus (can) | Modal verb. Require bus, protocol, frames or an adjacent automotive interface. |
| Capacitor, Expo, Ionic | Electronic component, adjective or event. Look for mobile application tools. |
| Cargo, Ninja | Freight or job-title metaphor. Require build tools, compilation or package management. |
| Change management | Organizational change is broad. Require controlled processes, ITSM or release evidence. |
| Chef, Puppet | Occupations and objects. Look for automation and configuration-management tools. |
| ChromaDB (chroma), Milvus, Pinecone | Color or common nouns. Look for vector databases, embeddings or retrieval tools. |
| Clash, OASIS, Slang, Wishbone | Ordinary words. Require hardware design, buses, HDL or chip layout context. |
| Claude, Gemini | Personal names. Require AI, prompting, model or cloud tooling evidence. |
| Clock tree synthesis (cts) | Many expansions. Clock, placement or routing identifies clock tree synthesis. |
| Codex, Devin | Names or documents. Look for AI coding assistants or developer tools. |
| Cortex | Also a processor line and a data product. Require security operations or Palo Alto terminology. |
| CRM, EPM, ERP | Business vocabulary. Require systems, integration or enterprise platforms. |
| CST, Keysight ADS (ads) | Time zone or advertisements. Require RF, antenna or simulation evidence. |
| Cursor | Screen position or database pointer. Require AI editor or coding assistant evidence. |
| Cypress, Flask, Playwright, Postman | Ordinary names and occupations. Require application frameworks, APIs or testing tools. |
| Dart, Ruby, Rust, Swift | Common nouns and adjectives. Require programming, mobile development or adjacent languages. |
| Diffusers, Flax, Stanza, Tokenizers | Scientific nouns. Look for a model library, NLP or training framework. |
| Emulation | Generic imitation. Require hardware simulation, verification or prototyping. |
| Espresso | Beverage. Require mobile or test framework context. |
| Fossil, Jujutsu, Sapling | Physical objects or sport. Git, SCM or version control identifies these tools. |
| Framer, Sketch, Spline | Ordinary occupations and shapes. Require interface design, illustration or prototyping tools. |
| GCC | Region, compiler or corporate center. Look for compilation and toolchains. |
| GitHub Copilot (copilot) | Several assistants use this name. Require coding, GitHub or AI assistant context. |
| goose | Animal. IEC 61850 and related industrial protocols identify the message standard. |
| Graphite, Leaflet, Mermaid, Sentry | Everyday materials, documents or names. Look for diagram, mapping or observability stacks. |
| Hack | Generic workaround. Require language or compiler evidence. |
| Harness | Ordinary verb or test fixture. Look for CI and deployment tools. |
| HashiCorp Vault (vault) | Physical location. Require HashiCorp, secret storage or key-management context. |
| Helix | Other products share this brand. Require editor or Perforce evidence. |
| Helm | Common metaphor. Require cluster, chart or deployment tooling. |
| Lean | Process management. Require proof or theorem-proving language. |
| Less | Comparative word. Require stylesheets, Sass or another CSS preprocessor. |
| Lint | Generic source checking. Look for RTL, synthesis or verification. |
| Linux kernel (kernel) | Also mathematical and AI terminology. Require operating systems or driver context. |
| LoRA | Radio technology shares the abbreviation. Require model adaptation or training evidence. |
| Microsoft Excel (excel) | Ordinary verb. Require spreadsheet features, office tools or proficiency wording. |
| Microsoft Outlook (outlook), Slack | Everyday nouns. Require collaboration or Microsoft tools. |
| Microsoft Windows (windows) | Often a time interval. Require OS, desktop or administration context. |
| MSA | Ambiguous initialism. Require SPC, quality engineering or measurement evidence. |
| NAS, SAN | Place name or other abbreviation. Require storage or network evidence. |
| NoC | Also a network operations center. Look for chip verification, AXI or interconnect work. |
| NX | Multiple tools share the spelling. Require a web build system or monorepo. |
| Pillow, Poetry, Ray, uv | Ordinary words and scientific units. Look for Python, packages, ML or distributed computing. |
| prism | Optical noun or part of Blue Prism. Require UI framework or highlighting context. |
| Prototyping | Many unrelated activities. Require interactive, design or product cues. |
| RAG | Fabric or status color. Require retrieval, models or AI context. |
| Railway, Render | Rendering and train travel. Require hosting or deployment evidence. |
| React | Ordinary verb. Require UI or development context. |
| REST | Ordinary pause. Look for web services or other API technologies. |
| RTL design (rtl) | Also text direction. Require HDL, chip design or verification terms. |
| SAFe | Ordinary adjective. Require scaled Agile, Scrum or certification cues. |
| Scheme | Benefit plans and bonuses. Require Lisp, Racket or explicit language wording. |
| SKILL | Section label. Require Cadence scripting context such as Virtuoso, Tcl or Lisp. |
| SOAP | Cleaning product. Web protocols or API tooling identify SOAP. |
| SoC | Also a security operations center. Require chip, firmware or verification evidence. |
| Spark | Ordinary verb or noun. Require data processing, streaming or programming evidence. |
| spectral | Signal analysis adjective. Look for specification linting or OpenAPI. |
| Synopsys, Xilinx | Vendor names. Require chip design, FPGA or EDA tool context. |
| SystemVerilog (sv) | Short abbreviation. Require SystemVerilog, UVM or RTL evidence. |
| Temporal | Time adjective. Require orchestration, durable workflows or SDK context. |
| Triton Inference Server (triton) | Multiple tools and products. Require inference or GPU tooling. |
| Unity | Ordinary noun. Require game, graphics or engine evidence. |
| WAI-ARIA (aria) | Musical term or name. Require WCAG, assistive technology or web accessibility context. |
| Whimsical | Adjective. Require diagramming or design tools. |
| Workday | Working day. Require enterprise software or HR platform context. |
| Zoom | Ordinary verb. Require collaboration, meetings or conferencing tools. |
| Twilio Segment (segment) | Ordinary partition. Look for customer data, analytics or tracking software. |
| Microsoft Word (word) | Common noun. Require Microsoft or other office tools. |
| Palo Alto Networks Firewall (palo alto), Palo Alto Networks Firewall (palo alto networks), Fortinet FortiGate (fortinet), Cisco networking (cisco) | Locations and vendors. Require network or firewall equipment signals. |
| NIST CSF (nist), MITRE ATT&CK (mitre) | Institutions. Look for a security framework, controls or standards. |
| AI agents (agentic) | Broad adjective. Require agents, AI or automation workflows. |
| Logic synthesis (synthesis), Low power design (low power), SystemVerilog Assertions (assertions) | General tasks or vocabulary. Look for clock, timing, RTL or verification evidence. |
| Schematic design (schematic), Schematic design (schematics), Custom layout (layout design) | Generic diagrams and page layout. Require PCB, analog or chip design. |
| RHEL (red hat) | Vendor name. Require Linux distributions or RHEL. |
| Unreal Engine (unreal) | Ordinary adjective. Require games, graphics or engine cues. |
| OpenAI API (openai), Anthropic API (anthropic) | Company names. Require model, API or SDK evidence. |
| Oracle Database (oracle) | Employer or enterprise vendor. Require database or SQL context. |
| Node.js (node) | Generic network or hardware node. Require JavaScript ecosystem cues. |
| SONiC | Acoustics or a name. Require networking, ONIE or platform evidence. |
| AMS | Several expansions. Require mixed-signal or verification evidence. |
| DEF | Python keyword or abbreviation. Require LEF, physical design or layout context. |
| JavaScript (js), TypeScript (ts) | Short initials. Require web technologies, language or framework terminology. |
| Rails | Ordinary physical infrastructure. Require Ruby or a web framework. |
| Burp Suite (burp) | Ordinary sound. Look for proxy or security testing terminology. |
| AWK, Sed | Short words and acronyms. Require shell scripting or Unix tooling. |
| DRAM, NAND | Product marketing often names memory types. Require technical design, validation or storage evidence. |
| Retention | Staff and customer retention. Require low-power cells or registers. |
| Teams | Groups of people. Require Microsoft collaboration product features. |
| Linear | Ordinary adjective. Require issue tracking, Jira or workspace cues. |
| Hypothesis | Statistical hypothesis. Require the testing library or pytest. |
| Specify | Ordinary verb. Require the app or design tokens. |
| Datasets | Common noun. Require Hugging Face or library wording. |
| Assembly | Manufacturing process. Require instructions or processor architecture. |
| Transformers | Electrical components. Require neural models or a library. |
| Express | Ordinary verb. Require Node.js, middleware or framework usage. |
| Electron | Physical particle. Require desktop application or JS context. |
| Metal | Material. Require graphics or Apple platform cues. |
| CDC | Ambiguous acronym. Require clock-domain or verification evidence. |
| Spring | Season or mechanical part. Require Java or a Spring component. |
| Foundation | Broad educational and organizational noun. Require Zurb or CSS framework evidence. |
| Gulp | Ordinary verb. Require build, bundling or JS development tooling. |

## Live-trial audit (9,063 jobs)

Reviewed all 1,716 matched skills in `trial.jsonl` and all 411 lines across 40 skill groups in `lost.jsonl` from `6a84055`:

1. **Links and addresses:** `stripLinksAndEmails` removes `http(s)://`, `ftp://`, `mailto:`, `www.` links, email addresses, multi-label hostnames, and domain paths before tokenization (`https://jobs.citi.com/dei` no longer emits `HTTPS`), while preserving `HTTP/S`, `HTTPS`, `Render.com`, and `ASP.NET/C#`.
2. **Wrong meanings:** `stripDegreeFields` masks degree-field lists (`Bachelors - Statistics`, `degree in Mathematics, Statistics or related`, `Bachelor's degree in Data Analytics, ... Statistics`) while keeping `strong statistics skills` and `degree of proficiency`. Added strict context/negative rules for `gtm` (`Google Tag Manager`), `kong` (`Hong Kong`), `vcs` (`VCs`), `dataflow` (`Reconfigurable Dataflow Unit`), `ant` (`Ant Financial` and VLSI `ANT`), `axi` (`Axi` forex), `saif` (`SAIF Partners`), `sbt` (`Software Builder Tools`), `avr` (power-grid `AVR`), `jpa` (`JPA partners`), `mdm` (Mobile Device Management), `sse` (Security Service Edge), `dsp` (ad-tech `DSP/SSP`), `roadie` (UPS Roadie), `aws certified` / `aws` (`AWS Certified Welding Inspector`), `rest assured` (`rest assured` prose), `dfm` (`Direct Flash Module`), `zoom` (`zoom out to empower teams`), `relay` (`DHCP client/server/relay`), `crystal` (`Crystal Reports`), and `ios` (`Cisco IOS`/`IOS-XR`/`NX-OS`).
3. **Context relaxation:** Removed context requirement from `dbt`, `Airflow`, `Snowflake`, `Postman`; switched `Helm`, `React`, and `Microsoft Excel` to negative-only everyday-verb checks; enabled bare-line and short skill/capitalized-product list acceptance for non-strict context terms (`Flask`, `Calico`, `Spark`, `Ruby`, `Cypress`, `Hive`, `Apex`, `Prophet`, `Bootstrap`, `Cadence`) and all-caps `REST` in skill lists.
4. **Versions:** Merged `JUnit 5`, `PCIe Gen3`–`6`, `DDR3`–`6`, `LPDDR4`–`5`, `HBM2`–`3`, `USB 2.0`/`3.0`/`4`, `AXI4`, `ARMv7`–`9`, and `OpenLane 2` as aliases on their base skills, and added `versionBase` fallback for unenumerated `<skill><digits>` tokens such as `Java21`, `C++20`, `DDR7`, `LPDDR6`.
5. **Compounds and generic suffixes:** Merged `Linux administration` into `Linux` and removed `Data structures and algorithms` (moving `dsa` to `Data Structures`) so the phrase emits both `Data Structures` and `Algorithms`.

### Kept losses in `lost.jsonl` (grouped by skill)

All lines in `Airflow` (4), `Bootstrap` (2), `Calico` (3), `Cypress` (2), `Flask` (2), `Helm` (7), `Hive` (1), `JUnit` (3), `Microsoft Excel` (4), `PCIe` (3), `Postman` (3), `Prophet` (3), `React` (16), `Ruby` (1), `Snowflake` (18), `XA` (3), and `dbt` (13) are fixed. The kept losses below are intentional:

- **ACE (3 kept; 1 fixed `18737` -> `IBM ACE`):** `21106` Microsoft Teams Adaptive Card Extensions, `15414` Guidewire ACE certification, `15362` IBM ACE Programming (now emits `IBM ACE` instead of AMBA `ACE`).
- **APS (15 kept):** `24484, 24478, 26251, 24481, 26249, 11956` Genpact ADM-APS training academy; `19708, 16219, 16220, 13047, 24008` Wireless Access Points (`APs`); `16900, 1544, 17249` Advanced Planning & Scheduling enterprise software; `9905` mechanical CAD/PDM tool.
- **ARM (3 kept):** `20970, 17437, 17790` Azure Resource Manager (`ARM`) templates rather than ARM CPU architecture (`17437` now emits `Azure Resource Manager`).
- **AWS (30 kept):** 27 postings (`16965, 19705, 14178, 16299, 26887, 12445, 20318, 15021, 19000, 15398, 15407, 24486, 15660, 8191, 13828, 13847, 24631, 15864, 13905, 18299, 17713, 10971, 18395, 8792, 15461, 26602, 19266`) emit the specific AWS service or certification via longest-phrase specialization; `25211, 25223, 25230` are American Welding Society `AWS Certified Welding Inspector (CWI)`, not Amazon Web Services.
- **Agile (9 kept; 27 fixed):** `13308, 13309` ("Agile, Smart and Dynamic IT Professionals"), `11271` ("adaptable agile engineer"), `817` ("agile world"), `13930` ("agile, innovative financial technology company") are ordinary adjectives; `919` is Broadcom Agile Requirements Designer; `6648` (`PRINCE2 Agile`) emits `PRINCE2` and `15413` (`Scaled Agile`) emits `SAFe`; `9053` ("using agile") and `9968` ("ITIL, Agile, or project/program") lack a nearby agile cue inside the 4-token window.
- **Algorithms (30 kept; 10 fixed `11077, 2587, 5854, 2866, 11300, 1259, 2569, 5708, 10264, 10970`):** `625` ("our algorithms that respect privacy") and `626` ("spend pacing algorithms") describe company products; `9446, 5667, 5881, 7889, 2574, 9476, 9493, 9774, 11238, 9898, 9956` are generic/control/clinical/image-analysis algorithm prose without CS/data-structure/complexity cues; `9373, 256, 9475, 8467, 9474, 259, 375, 384, 407, 383, 557, 566, 624, 9658, 6274, 6287, 6187` already emit `Machine Learning`, `Deep Learning`, or `Computer Vision` without separate CS-algorithm cues.
- **Apex (2 kept; 6 fixed):** `26736` (`Oracle EBS and APEX`) and `14382` (`Oracle APEX Technical Lead`) refer to Oracle APEX rather than Salesforce Apex.
- **Azure (40 kept):** All 40 postings (`15202, 14956, 11852, 11924, 11926, 11929, 12079, 12082, 12095, 12369, 12413, 12708, 13017, 13021, 12709, 12069, 12089, 12093, 11925, 11477, 13019, 10323, 10712, 10734, 10356, 10501, 12166, 12165, 12167, 15149, 12947, 15232, 13705, 15714, 13906, 14856, 12422, 11214, 14229, 10264`) emit the specific Azure service or certification via longest-phrase specialization (`Microsoft Entra ID`, `Microsoft Certified Azure Solutions Architect`, `Azure SQL Database`, `Azure Key Vault`, `Azure Machine Learning`, `Azure Synapse Analytics`, `Microsoft Certified Azure Fundamentals`, `Azure AI Foundry`, `Azure Data Lake Storage`, `Azure Data Factory`).
- **BMC (8 kept):** `18752, 11235, 12841, 25177, 20772, 26081, 14916, 25326` refer to BMC Software enterprise ITSM/monitoring/Control-M products, not Baseboard Management Controller (`BMC`).
- **CDC (6 kept):** `19572, 19573, 19411, 16258, 13573, 18394` are Change Data Capture, which now emits `Change data capture` instead of Clock Domain Crossing (`CDC`).
- **CHI (2 kept):** `5498` is ACM CHI conference and `10269` is chi-square tests, not AMBA CHI bus.
- **Cadence (4 kept; 1 fixed `2956`):** `11416, 16852, 20146, 1575` emit `Cadence Virtuoso` specifically instead of bare vendor `Cadence`.
- **Capacitor (4 kept):** `19947, 24523, 17004, 26396` are electronic decoupling / DC-link capacitors, not the Ionic Capacitor mobile framework.
- **Cortex (13 kept; 6 fixed `20760, 10363, 15444, 15443, 18261` -> `Snowflake Cortex`, `25842` -> `Cortex`):** `16232, 25706, 15292, 23899, 2849, 24233, 15790, 15811, 6213, 17331, 18784, 25508` already emit `Snowflake Cortex`, and `18259` ("Snowpark, Cortex, Streamlit") is Snowflake Cortex rather than Palo Alto Cortex.
- **GCC (21 kept):** `22862, 16327, 16446, 15717, 18868, 12732, 25297, 14194, 25785, 7735, 17850, 14325, 14326, 14328, 18882, 15287, 18877, 18878, 18879, 18881, 18930` are Global Capability Center, Gulf Cooperation Council, or FedRAMP GCC-High, not GNU Compiler Collection (`GCC`).
- **Linux kernel (9 kept; 1 fixed `20166`):** `17309, 16846, 20458, 20229, 10977, 6381, 18757` are Microsoft `Semantic Kernel`; `25969` is Windows kernel (`WinDbg`); `2628` ("kernel programming, user space, system space") names no OS, Linux, or driver cue.
- **NX (8 kept):** `12484, 2750, 13004, 13966, 26226, 19367` are Siemens NX CAD/PLM, and `17924, 25553` are Cisco `NX-OS`, not the Nx monorepo tool.
- **NoC (8 kept; 2 fixed `15260, 15246`):** `25927, 20245, 17264, 17272, 13304, 21982, 25803, 26606` are Network Operations Center (`NOC`), not Network on Chip (`NoC`).
- **REST (34 kept; 6 fixed `11733, 11275, 16954, 5854, 12790, 16184`):** `32, 14620, 16679, 15021, 17240, 15667, 8302, 72, 3184, 14971` are ordinary English ("rest", "data at rest"); `16707, 16709, 17137, 17138, 17142, 17144, 17145` are ordinary English "rest assured"; `15965, 16517, 16532, 16632, 13339, 15226, 12447, 13770, 15703, 11738, 11974, 13997, 14195, 9066, 14421` emit `REST Assured`; `8002` ("Django Rest") is Django REST Framework rather than a standalone `REST` list item; `13567` ("CRM REST Builder") is a Dynamics tool name.
- **Shortcut (4 kept):** `19920, 16973, 14876, 18126` are the ordinary English noun/verb "shortcut".
- **Spark (3 kept; 1 fixed `9053`):** `257` ("spark of ambition") is ordinary English; `15970, 10236` emit `PySpark` and `Spark SQL`.
- **Spring (2 kept; 1 fixed `20508`):** `25672, 11902` emit `Spring Boot` via longest-phrase specialization.
- **uv (1 kept; 2 fixed `17707, 17708`):** `18375` is 3D `UV mapping`, not Python `uv`.
