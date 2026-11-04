# 01f-s blind labels

Labelled on 2026-11-04 from a new sample of `out/decisions.csv`. Seed `20261105`. The sampler excluded titles in the frozen 240-row benchmark, the 60-row development file, and the 41-row development file. It did not copy the crawler's keep or tag columns. These labels were written before any model answer on these rows.

35 rows. 28 keeps, 7 drops.

| File | SHA-256 |
|---|---|
| `docs/reports/01f-s-blind-labelled.csv` | `72083e0c29dfdf55d78c2a756524040b2a9cbd2b89321d262cf6180d98a89c17` |

Multi-label keeps: row 4 ServiceNow/Veeva title names both an IS analyst and a DevOps engineer; row 18 deploys GenAI applications and writes the full stack; row 19 architects production GenAI systems; row 30 builds finance data workflows and embeds models in them.

Ambiguous rows, judged from the captured text: row 1 is `data_science` because the title is data scientist and the excerpt has no duties (`ai_ml` is the other reading). Row 5 is `data_engineering` only; manager in the title could be engineering leadership. Row 8 is `engineering_management`; cloud in the title could add `devops_cloud`. Row 10 is `devops_cloud`; the Go APIs could be read as `backend`, and AI is the platform, not the work. Row 15 is a drop; architecture in the title could be a keep if the missing text were systems design. Row 21 is `data_analytics` because Power BI and planning systems are required; FP&A could be read as a finance drop. Row 23 is technical writing for content systems, not a software architect. Row 26 is power-integrity signoff (`physical_design`); the methodology words could be read as `cad_eda`. Row 27 is a drop; the empty title does not name a kept role. Row 31 is `physical_design`; physical verification can also be read as `cad_eda`.
