# 02a coverage evidence

Public job-source metadata only; no credentials or applicant/user data.

- `02a-candidates.json`: one result per original candidate CSV row, in input order; a tech witness count is **at most one**, not a count of the board's complete jobs. Verification never writes the database. `Truncated` records early witness stops or page caps. No witness on a capped observation is inconclusive, not proof of zero India jobs.
- `02a-candidates.time`: GNU time resource measurement from Mudit's server.
- `seed_discovered_02a.csv` (one directory above this evidence folder): candidates extracted from direct company career links in the public lists below, plus official indexed employer boards. `how_found` preserves the exact source and link. A public list is a discovery hint, never proof of an active job or eligibility.

Public lists fetched on Mudit's server through the same honest-UA, robots-aware client:

- https://github.com/Kaustubh-Natuskar/moreThanFAANGM (HTML company links in README)
- https://github.com/abhishek-ssingh/List-of-companies (Career Page column)
- https://github.com/Bhanubasyan/hiring-companies-list-2026 (no ATS links extracted)

Original CSV: 459 lines including header = **458 candidates**, not 459 candidate records. The original file is preserved.
