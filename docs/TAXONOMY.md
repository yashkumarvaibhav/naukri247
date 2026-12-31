# naukri247 — job taxonomy (domains and sub-domains)

_v0.1, 2026-11-03 (D-033). Used by the crawler's classifier (CR-6), search filters (SF-4), profile target roles
(PR-1) and matching (MA-1). IDs are stable — change names freely, never reuse an ID._

## Which labels count for matching (MA-13)

The rules below decide scope and stored classification. They always own
`jobs.jobs.domains` and `jobs.jobs.subdomains`. By default these are the matching labels too.
With `NAUKRI247_READ_ROLES=on`, matching uses the one or two picked roles in
`published_matching_jobs.role_labels` when present and the rules otherwise. The role table
uses the text vector, title, skills and rule labels. Its `none` outcome has no taxonomy ID,
leaves ordinary rule labels in use and cannot resolve an unsure job.

A matching card belongs to the union of the fields of its effective labels. In particular
`embedded_firmware` belongs to both. With the switch on, Full stack is close to Backend
and Frontend in either direction. This gives filter eligibility and half role credit.
It adds no extra labels to the job. Backend and Frontend are not close to each other.

## Resolving retained tech jobs (CR-6)

The database switch defaults off. Only a job otherwise publishable, including its apply-by
date, can return. It needs 200 or more characters of description, a current vector and a
real winning label. The best real role must beat `none` by at least 0.2. Compare the full
scores. This is separate from the fitted gap between first and second used to pick labels.

A returned job has the picked roles in all published results, including when MA-13 reads are
off. Derive fields from both tables below. A mixed pair and `embedded_firmware` each qualify
in both filters while counting once in the catalog. Never feed the picked roles back into
classification. The stored uncertainty and general rule labels remain available for review.

## Rules

1. Every kept job has **one or both domains** and **one or more sub-domains** (multi-label). Example: "ML Engineer —
   Full Stack" → `software_it` + `ai_ml`, `full_stack`. "Data Scientist" → `software_it` + `data_science` only.
   "Embedded Software Engineer" → both domains + `embedded_firmware`.
2. **Titles are often unclear, so the job description (JD) decides whenever the title can't.** Classification runs in
   stages (CR-6):
   - **Stage 1 — title + department/team:** clear keep (e.g. "Backend Engineer"), clear drop (e.g. "Pharmacy Intern"),
     or **ambiguous** (e.g. "Associate", "Analyst II", "Engineer", "Specialist", "Consultant", "Project Manager").
   - **Stage 2 — JD text** (fetched for every ambiguous India posting, even where the list API has no description):
     look in the responsibilities/requirements for **distinct skills from the skill dictionary** and for domain
     signals — software (Java, Python, React, AWS, Kubernetes, SQL…), chips/electronics (Verilog, SystemVerilog, UVM,
     STA, Cadence/Synopsys, PCB, Altium, firmware/RTOS…) — versus non-tech signals (patients, pharmacy, sales quotas,
     IFRS/GAAP, KYC, lab protocols…). A drop requires a clear excluded occupation, contrary work, gig evidence,
     or a non-tech department without technical duties. Unheaded employer introductions and prose repeated
     across at least three distinct postings from the employer are excluded from relevance evidence.
   - **Blank JD, still unsure (D-284).** Require a named technology and a technical function,
     a product with a technical designation (e.g. JDE Technical), or a technical grade paired
     with explicit work such as app development, cloud infrastructure, testing services or
     hardware development. Pair security, data, software, enterprise, test, chip, AI research and
     systems administration terms with suitable grades. Software or a language can qualify an
     intern, trainee or fresher. An engineering department may corroborate a named software area
     such as Search for a senior engineer. Ignore trailing subcontractor or offshore terms.
     An employer, department, generic grade, automation alone or a
     tool in a business, functional-only, commercial or plant role cannot qualify. Assign
     the title's role only. Any nonblank JD returns to ordinary classification.
   - **Sub-domains** come from the title first, then department, then **strong JD signals** (≥2 skills of that
     sub-domain's family in the requirements). Repeated occurrences of a phrase supply one signal. A clear-title job
     can gain a specialty when its duties support it, such as model training with PyTorch and
     TensorFlow for `ai_ml`. Bare mentions of AI, LLMs or GenAI, including department labels,
     do not assign `ai_ml`.
   - **Attached documents:** if a posting's text is nearly empty but it links an attached JD (PDF/DOCX), count and report
     it in v1; parsing attachments comes later.
   - **Stage 3 (deferred for this rollout, D-034 / SPEC CR-15):** D-169 starts with rules. A free model on Mudit's
     GPU is a later option for unresolved public postings if the rules leave a large grey area.
3. A job whose domain is clear but sub-domain isn't (e.g. "Software Engineer" with no specialty) gets
   `software_general` / `hardware_general` — not "unsure".
4. **`tech_unsure`** retains an observed posting when the title and duties provide insufficient relevant
   evidence. Keep it unpublished unless the resolver below accepts it (D-180).
   A weak or empty description is eligible for this fallback. Use `software_general` or
   `hardware_general` according to the available domain context. Engineering, Technology, R&D and similar
   placeholders supply no specialty evidence. Non IT supplies no IT signal. Generic or preferred tools
   (Python, SQL, NumPy, pandas and the like) do not outvote clear contrary duties. A proven hybrid title
   keeps every specific role it names.
5. Anything in the **Excluded** list is dropped unless the title clearly names a kept sub-domain
   ("Finance Systems Engineer" → kept as `it_systems`; "Mechanical Engineer" → dropped).
   Electrical and thermal engineering need board, schematic, PCB or other electronics design/test duties.
   Manufacturing, NPI and power-plant work are outside scope. Sales and customer-facing titles with a
   specific engineering role, such as SDE or test automation, are decided from the duties. Code, test and
   integration work can establish scope. Customer-facing configuration, deployment, technical delivery and
   application support are in scope. An engineering or technical role protects a posting from a generic
   contrary-duty decision. Sales quotas and prospecting establish a commercial remit when they dominate the
   work in a mixed role. Industry terms alone do not exclude technical titles.
   Non-tech work also includes teaching and training delivery, learning-experience design, content creation,
   proposal and bid management, admissions, unpaid volunteering, biostatistics, mechanical testing, channel
   sales, utility power application engineering, industrial plant projects, and manufacturing supplier quality.
   Semiconductor metrology process development stays in scope. Cleanroom alignment and production support
   belong to the separate physical-production family.
6. **D-169.** AI-trainer, data-labelling, evaluation-task and language-media gigs are dropped, along with
   voice or language-led L1 support desks, including trainees. Freelance and contract engineering jobs qualify on the same duties as other
   engineering jobs.
   Technical support engineering stays. Business analytics is `data_analytics` when hands-on
   analysis is a core duty and the posting requires SQL/Python/BI tooling. Incidental mentions
   in operations, planning or stakeholder roles do not qualify.

## Domain `software_it` — Software & IT

| ID | Name | Typical titles / signals |
|---|---|---|
| `software_general` | Software engineering (general) | Software Engineer, SDE I/II/III, Member of Technical Staff, Programmer — no specialty stated |
| `backend` | Backend | Backend, server-side, API, Java/Go/Node/Python developer (server), microservices, distributed database or storage engineering |
| `frontend` | Frontend | Frontend, web UI, React/Angular/Vue developer |
| `full_stack` | Full stack | Full stack, MERN/MEAN |
| `mobile` | Mobile | Android, iOS/iPhone developer or engineer, Flutter, React Native |
| `ai_ml` | AI / ML | ML/AI engineer, applied scientist, NLP engineer, model training or serving, agent and LLM runtime engineering, MLOps, AI research |
| `data_science` | Data science | Data scientist, decision scientist, statistician (modelling), quant research (tech) |
| `data_engineering` | Data engineering | Data engineer, ETL, big data, data platform, analytics engineer |
| `data_analytics` | Data / BI analytics | Data analyst, BI developer, reporting/Power BI/Tableau, product analyst |
| `devops_cloud` | DevOps / Cloud / SRE | DevOps, SRE, cloud, platform/infrastructure engineer, Kubernetes, release engineering |
| `qa_test` | QA / Test | QA, SDET, test automation, performance testing |
| `security` | Security | AppSec, cloud/network security, SOC/MDR, threat research and hunting, incident response, vulnerability management, IAM, security GRC |
| `it_systems` | IT support & enterprise systems | IT support, help desk, sysadmin, DBA, network admin, SAP/Salesforce/ERP/Workday admin & consultants, business-systems analyst |
| `product_management` | Product management | Product manager/owner, APM, group PM |
| `ui_ux` | UI / UX design | Product designer, UX/UI designer, UX researcher, interaction designer |
| `technical_program` | Technical program / project management | TPM, technical project manager, scrum master, delivery manager (tech) |
| `engineering_management` | Engineering leadership | Engineering manager, director/head/VP of engineering, CTO |
| `solutions_architecture` | Solutions / technical architecture | Solution/enterprise/technical/cloud architect (not presales) |
| `devrel_techwriting` | DevRel / technical writing | Technical writer, documentation engineer, developer advocate |

## Domain `hardware_electronics` — Chips & Electronics

| ID | Name | Typical titles / signals |
|---|---|---|
| `hardware_general` | Hardware / electronics (general) | Hardware engineer, electronics engineer — no specialty stated |
| `asic_digital_design` | Digital / ASIC / RTL design | RTL, ASIC Engineer, SoC power, chip power estimation, micro-architecture, Verilog/VHDL design |
| `design_verification` | Design verification | DV, UVM, SystemVerilog verification, formal and pre-silicon verification, emulation |
| `physical_design` | Physical design / STA | Physical design, place & route, STA/SoC timing, floorplanning, layout (digital) |
| `dft` | DFT / test | DFT, ATPG, scan, MBIST |
| `analog_mixed_signal` | Analog / mixed-signal / RF | Analog/AMS/RF IC design, PLL, SerDes (analog), analog and memory/HBM layout |
| `post_silicon_validation` | Post-silicon validation | Silicon/system validation, bring-up, characterization, high-speed IO validation |
| `fpga` | FPGA / prototyping | FPGA design, FPGA prototyping |
| `embedded_firmware` | Embedded / firmware (**both domains**) | Firmware, embedded C, BSP, device drivers, bootloader, BIOS, RTOS, SSD/NAND/NVMe validation (also QA) |
| `board_hardware` | Board / electronics hardware | PCB/board design, signal/power integrity, electronics hardware, power electronics |
| `semiconductor_process` | Semiconductor process & devices | Device modelling, process/integration/yield engineer, TCAD, IC packaging |
| `cad_eda` | CAD / EDA | EDA/CAD engineer, design methodology/flows |

## Excluded (dropped)

- **Non-software, non-electronics engineering:** mechanical, structural, civil, environmental, chemical, electrical
  power/utilities (substation, HVDC, grid, transformers), manufacturing/production, plant "project engineering",
  EHS/sustainability, non-software quality (QC, GMP).
- **Non-tech families:** finance, banking/ops, accounting, audit, tax, legal, HR/recruiting, sales (including quota-led
  pre-sales engineering), marketing, communications, pharmacy, clinical, medical, nursing/care, customer service/success, supply
  chain, procurement, logistics, regulatory, facilities, admin.

Business occupations include sales and pre-sales executives, telecalling, admissions advising,
recruitment and talent acquisition, PR, social media and marketing executives, data entry, operations
associates and trainees, service planning, insurance and loan sales, NGO programme work, delegate
acquisition and growth internships. Expert sourcing establishes a commercial research associate role.
Industrial design, factory quality and physical optics work also fall outside the two domains.

Require main duties building, running or supporting software or systems to override those occupations.
AI, Excel, CRM and other tool mentions alone are insufficient. Fetch duties for sales engineers and
pre-sales solutions engineers. Keep technical delivery and retain uncertain hybrids as `tech_unsure`.
Exclude paid courses, simulated projects and placement offers that charge candidates a fee.
Employer-funded training as a benefit is compatible with a job.

## Where it's used

| Place | How |
|---|---|
| Crawler (CR-6, CR-7) | stores `domains[]`, `subdomains[]`, `tech_unsure` per job; `job_search` gets the sub-domain ids |
| Search (SF-4) | "Field" filter: Software & IT · Chips & Electronics (either or both) → sub-domain chips (multi-select, OR within) |
| Profile (PR-1) | target roles are picked from these sub-domains |
| Matching (MA-1) | role fit = overlap between the job's sub-domains and the search's chosen sub-domains |
| Job card (UX-SPEC §5) | up to 3 sub-domain tags |

## Quality bar (CR-6)

Measured on the hand-labelled benchmark `crawler/internal/filter/testdata/labeled_titles.csv` (columns: company,
platform, title, department, requirements, keep, domains, subdomains), labelled by the orchestrator from real postings:
keep/drop **precision ≥ 95% and recall ≥ 95%**, domain accuracy ≥ 95%, sub-domain **micro-F1 ≥ 0.90**. CI runs it.

## Job skill weighting (EX-15, MA-1b)

The extraction registry has a job-only `JobKind` in addition to its existing technology,
practice, certification or standard `Kind`. A field such as data engineering is preferred
on every job. A craft such as project management is preferred unless the deciding
`role_evidence.primary` label is `product_management` or `technical_program`. In those
two roles, use the employer's evidence for crafts. A secondary, co-primary or unknown
role alone does not establish that exception. A specific skill or an unmarked row uses
the ordinary rules. Profile lookup accepts all three kinds equally.

The field labels do not create roles. The classifier keeps its frozen dictionary.
`RDBMS` and `API design` retain their existing IDs and spelling ownership as fields.
`Relational databases` and `API development` own their remaining spellings.

### Second judge

An optional [publication hold](reports/second-judge.md) checks ordinary `jd_role`
and strong `title_role` decisions against the role and description models.
It preserves the rule labels and evidence. Supporting titles, department-only evidence,
missing reasons and `tech_unsure` are outside this policy.
