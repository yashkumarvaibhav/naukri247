# 01f-s development labels

Labelled on 2026-11-04 from a fixed sample of `out/decisions.csv` on Mudit's server. The sampler is `experiments/01f-s/sample_dev.py` with seed 20261104. It copied company, platform, title, department, and requirements. It did not copy the crawler's keep, domain, or sub-domain columns. Labels were written before any model answer on these rows. No title matches the frozen 240-row benchmark or `docs/reports/01f-q-dev-labelled.csv`.

41 rows. 33 keeps, 8 drops. Tags follow `docs/TAXONOMY.md` and the same principles as the 01f-q notes: the core role is the tag, and a second sub-domain is used only when the title or the captured duties assign two kinds of work. An empty excerpt is labelled from the title.

| File | SHA-256 |
|---|---|
| `docs/reports/01f-s-dev-labelled.csv` | `614086a80a2a2afadd26c9bd4ab07b59ef084683389a0189bf36c2ecc31f7ab3` |

Multi-label keeps:

| Row | Title | Tags | Why both |
|---|---|---|---|
| 2 | Specialist Software Engineer – Full Stack AI/ML/GenAI | `ai_ml` + `full_stack` | The captured text is company boilerplate. The title names both kinds of work. |
| 26 | Senior Engineer, CAD Layout | `cad_eda` + `physical_design` | The duties are layout automation and place-and-route for memory layouts. |
| 28 | Staff/ Principal / Agentic AI Architect – Knowledge Engineering | `ai_ml` + `solutions_architecture` | The duties are agentic systems and the architecture of those systems. |
| 37 | Lead Engineer, Cloud and Platform Engineering | `devops_cloud` + `full_stack` | The title is cloud and platform work, and the first requirement is delivering full-stack applications. |

## Ambiguous cases

| Row | Title | Label | Why it is ambiguous |
|---|---|---|---|
| 0 | Data Sciences Sr Mgr | keep `data_science` | Predictive modelling and causal inference, plus leading an analytics team. Machine learning is a method here, not a separate `ai_ml` role, and the team is not an engineering-management role. |
| 1 | Specialist SAP Architect, Order to Cash | keep `it_systems` | The captured text is the company introduction. SAP order-to-cash is an enterprise-systems role. Architect in the title could be read as `solutions_architecture`. |
| 2 | Specialist Software Engineer – Full Stack AI/ML/GenAI | keep both tags above | Boilerplate only. A full-stack-only or AI-only reading would also fit the title. |
| 3 | Global Marketing & Digital Wealth QA Engineer, Associate | keep `qa_test` | No description. The title names a QA engineer. Marketing in the title could be read as a drop. |
| 8 | Credit Card Marketing Data Analyst - Python and SQL | keep `data_analytics` | No description. Python and SQL are in the title, so the analytics role stays. Marketing could be read as a drop. |
| 9 | Full Stack App Development Manager AVP | keep `full_stack` | The captured text is a hands-on Angular and Java skill list. Manager in the title could be `engineering_management`. |
| 12 | Senior Analyst - Forecasting/Capacity Planning | keep `data_analytics` | Workforce planning with Power BI, SQL, and Tableau. An operations-only reading would drop it. |
| 13 | Engineering Manager (Ingestion) | keep `engineering_management` | The captured text is a requisition id. Ingestion could be read as `data_engineering`. |
| 15 | Data Analyst | keep `ai_ml` | The duties are generative AI and machine learning, not reports. The title alone would be `data_analytics`. |
| 19 | Senior CAD Software Engineer - IC design | keep `cad_eda` | The captured text is only the degree and years. Software engineer could be read as `software_general`. |
| 20 | System Test Engineering Experienced Professional | drop | The duties are substation relay panels and grid automation, not software QA. |
| 25 | Engineering Manager- Platform | keep `engineering_management` | Platform and backend are the background, and the role is the engineering team. `backend` or `devops_cloud` is the other reading. |
| 31 | Software Engineer(Python/Perl, Any database, Microsevices, Kubernetes) | keep `software_general` | No description. The parenthetical list is a stack, not a second role. |
| 32 | Senior Associate, Data Manager, Clinical Data Sciences | drop | No description. Clinical data management, not a data-engineering role. |
| 34 | Principal Software Engineer - Golang | keep `software_general` | The captured text is a degree and a return-to-office note. Golang could be read as `backend`. |
| 37 | Lead Engineer, Cloud and Platform Engineering | keep both tags above | The skill list also reads as one full-stack role that happens to deploy to the cloud. |
