# labeled_titles.csv — hand-labelled benchmark for the tech classifier (CR-6)

240 real India postings from the 2026-11-03 crawl (`out/decisions.csv`), stratified (kept/dropped, title/JD/department
stage, chips & electronics), one row per company+title, labelled by the orchestrator **without seeing the
classifier's answer**. Columns: company, platform, title, department, requirements (the 800-char requirements excerpt
the crawler exported; Greenhouse rows still contain raw HTML — see note), keep, domains, subdomains (`|`-separated,
IDs from `docs/TAXONOMY.md`).

## Labelling principles
- **Keep** when the job's core work is building or running software, data or IT systems, or chips/electronics.
- Business analysts / analytics roles **without** tech tooling (procurement, credit, process analytics) → drop; with
  SQL/Python/BI/data engineering → keep (`data_analytics`).
- Technical support engineers, service desk, technical services engineers → keep (`it_systems`).
- Finance/HR/tax **systems** roles (ERP, Workday, SAP, "Financial Systems Lead", "IS – Tax Technologies") → keep
  (`it_systems`). Finance/HR/tax roles themselves → drop.
- Presales / sales engineers / solutions engineers in sales / technical marketing engineers / customer success →
  drop. Customer-facing solution architects that design systems → keep (`solutions_architecture`).
- Technical writing and community/developer relations → keep (`devrel_techwriting`).
- Memory/analog circuit design, PCB/board, electronics design → keep (chips & electronics).
- Power/energy (HVDC, substations, switchgear), mechanical, civil, plant project engineering, manufacturing,
  QMS/quality, clinical biostatistics → drop.
- Borderline calls (noted for review): #0 procurement data analytics (drop), #86 credit-risk BA with Python (keep),
  #110 AI solutions architect (keep), #138/#143 product specialists (drop), #153 technical marketing engineer (drop),
  #157 NPI project manager (drop).

## Baseline (classifier @ 2738067 vs these labels)
precision 94.2% · recall 84.3% · domain accuracy 99.1% · sub-domain micro-F1 0.52.
Main misses: the JD stage drops real tech (circuit/electronics design, service desk, tech writing, Java manager,
production support); "excluded" wins over systems titles (Financial Systems Lead, Integration Architect – HR
Applications, IS – Tax Technologies). Greenhouse requirements excerpts are raw HTML starting with the company intro,
so the section splitter isn't finding the requirements there.

Target (CR-6 / TAXONOMY): precision ≥ 95%, recall ≥ 95%, domain ≥ 95%, sub-domain micro-F1 ≥ 0.90. Keep this file as a
held-out test: tune on other titles; don't add words that only fit these rows.
