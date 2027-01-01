# Phenom display and file evidence

## Progress

2027-01-01. Base 19e716f4ca32930b8869d5cfa1056cc72befc8b3. Added synthetic canonical and JSONL regressions first. Pending Actions.

## Change and limits

- Kept JSONL adds SeedCompany, DisplayLocations, DisplayOrigin and LocationReview. The preview uses full Plain with line boundaries. No usable body means unavailable. It predicts a fresh insert, not a historical merge, reprocessing of stored descriptions or a backfill. The raw Locations array remains separate. Source disagreement, incomplete locality coverage and unclear evidence are review signals, not corrections.
- Insert and update use the existing board platform. Filling an empty description during attachment passes that platform too. Only Phenom checks the recruitment sentence, complete region and country against a limited city vocabulary. Generic benefits alone do not determine remote mode. Named places elsewhere may conservatively veto a candidate. The check cannot recognize every locality, area or prose conflict. Existing labelled fields still handle the Mumbai control independently.
- Phenom JSONL adds EmployerReview and, when available, HiringOrganization, CompanyName and DetailLocalities. Only a matching requisition supplies hiring evidence. Public open embedded data can corroborate independently. Missing or disagreeing names on matched nodes stay unresolved. Differences from the seed or between fields require a hold, including Niveus against NTT DATA. A match is a name comparison only. No company mapping or admission decision. E098 remains held.
- No eligibility, work mode, hash, source identity, date, deduplication, database schema or seed changes. No production measurements. Only synthetic fixtures. No external collector changes. Review and server run remain separate.

## Verification

Use the crawler task workflow on a branch push. Relevant tests are TestPhenomDisplay, TestFileDisplayParity, TestMatchedEmployer, TestPhenomFileEvidence and TestPhenomReviewOnly. Local operations were file inspection, editing, gofmt, Git and GitHub Actions inspection only. No local builds or test execution.
