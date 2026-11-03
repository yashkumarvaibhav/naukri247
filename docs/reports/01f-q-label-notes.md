# 01f-q development labels

Labelled on 2026-11-04 from `../research/benchmarks/01f-quality-dev.csv` before any model answer was read. The copy is `docs/reports/01f-q-dev-labelled.csv`.

| File | SHA-256 | Bytes |
|---|---|---|
| `research/benchmarks/01f-quality-dev.csv` | `377585f108648300b5c8eb6d0703c5f07996d7d71707ad6ea78ed5a889d1dde1` | 39467 |
| `docs/reports/01f-q-dev-labelled.csv` | `b78235e9ad5192f0370eddb5906058ec304a3cc35f03adc16d8a635ee08fa089` | 41023 |

60 rows. 35 keeps, 25 drops. No title matches the frozen 240-row benchmark. Company, platform, title, department, and requirements are unchanged. Tags follow `docs/TAXONOMY.md` and the labelling principles already in the p1 prompt: the core role is the tag, and a second sub-domain is used only when the posting assigns two kinds of work.

Multi-label keeps:

| Row | Title | Tags | Why both |
|---|---|---|---|
| 11 | Sr Engineer - Systems Architecture and Design | `embedded_firmware` + `solutions_architecture` | The title is systems architecture and the requirements require embedded Linux depth. |
| 30, 41 | Software Solutions Engineer | `devops_cloud` + `it_systems` | The posting states two duties: build deployment tooling, and support customer issues. It does not sell. |
| 34 | Solution Architecture Manager | `engineering_management` + `solutions_architecture` | The person runs a field engineering team and that team implements customer systems. |

## Ambiguous cases

These were judged either way. The label is the core role in the text that was actually captured. Several Workday descriptions are cut at about 800 characters, and a few are only a title.

| Row | Title | Label | Why it is ambiguous |
|---|---|---|---|
| 4 | Management Trainee | drop | Hitachi Energy project engineering lists software among electrical, mechanical, civil, and structural work. The title does not name a kept role. |
| 5 | Engineering Lead Analyst - Vice President | keep `software_general` | The person writes Java, Python, or Go and uses REST and databases, but no one specialty is the job. Backend would also be a fair reading. |
| 10 | Project Engineer - Electrical Hardware Design | drop | AC control and protection panels, cable schedules, and site commissioning. The title can look like board design. This is power-system hardware, not a PCB or a chip. |
| 11 | Sr Engineer - Systems Architecture and Design | keep `embedded_firmware` + `solutions_architecture` | A product systems architect with embedded depth, not a customer presales architect. A firmware-only label would also be defensible. |
| 15 | AI Workforce Development Specialist | drop | Learning and development. AI is the subject of the training. |
| 17 | Sr Principal Systems/Software Engineer | keep `solutions_architecture` | The visible duties are organization-wide software architecture. The title says engineer, not architect, so `software_general` is the other reading. |
| 19 | Director, Solutions Architecture | drop | Department is partner solutions. The visible work is partner engagement and success, not designing a system. The title alone would be a keep. |
| 25 | Executive Escalations Manager | keep `it_systems` | Resolves technical product problems for customers. The customer-relations language could be read as customer success, which is a drop. |
| 26 | Global HEOR Evidence Synthesis Senior Manager | drop | Health-economics models and clinical evidence synthesis. The statistics could be read as `data_science`. The core is pharma evidence, not a software or data product. |
| 29 | Claude Platform Managed Services Lead | keep `it_systems` | The duties are ServiceNow, incidents, and transition. The Claude architect certificate could be read as `ai_ml`. |
| 30, 41 | Software Solutions Engineer | keep `devops_cloud` + `it_systems` | Customer-facing, and the product is NVIDIA AI Enterprise. `ai_ml` would tag the product, not the work. A pure presales reading would drop it. |
| 34 | Solution Architecture Manager | keep both tags above | Field engineering can be read as presales. The text says the team designs and implements, and the person runs that team. |
| 35 | Senior Specialist, Data Science & Artificial Intelligence | keep `ai_ml` | Requirements are GenAI, RAG, agents, and Copilot delivery. The data-science words are in the title. `data_science` as a second tag is the other reading. |
| 36 | GPU Logic Design Engineer | keep `asic_digital_design` | Timing analysis and verification are named inside a logic-design role. They are not a second job. |
| 40 | Commercial Analytics Sr Mgr | drop | Sales and marketing insights. The captured text names no SQL, Python, or BI tool and ends before the numbered duties. |
| 45 | Sr. Data Engineer – Clinical Data Hub | keep `data_engineering` | The captured text is only the career category. The title names the sub-domain. |
| 48 | Senior SRAM Circuit Design Engineer | keep `analog_mixed_signal` | The captured text is NVIDIA company boilerplate. Memory circuit design follows the title. |
| 49 | Senior Software Engineer (RubyOnRails/Cypress/Cloud) | keep `qa_test` | Duties are test automation and manual testing. Rails and cloud are the stack under test, so `full_stack` is the other reading. |
| 51 | Senior/Staff/Principal Engineer | keep `software_general` | Canonical general engineering track. The company boilerplate mentions AI, data science, and IoT. Those are not this person's specialty. |
| 54 | Lead Salesforce Full Stack AI Engineer | keep `full_stack` | The AI tools are coding assistants. Salesforce is the application stack, not an administrator role, so neither `ai_ml` nor `it_systems` is the job. |
| 57 | Operations Support Analyst | drop | Shift-based operations and Office reporting. SQL is one incidental skill, not a data-analytics job. |
| 59 | Lead Product Management – Technical – AI Transformation | keep `product_management` | The captured text is company boilerplate. AI transformation is the product area, not a modelling role. |

Rows with an empty requirements field were labelled from the title: warehouse, accounting, pharmacovigilance, marketing operations, product marketing, service sales, interaction design, medical safety, production supervision, nursing, pharmacy, and banking operations. Interaction design is the only keep among those, because the title names `ui_ux`.
