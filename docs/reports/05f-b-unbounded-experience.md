# 05f-b Employer experience with Any years

## Progress

- Fixed the audit finding on `task/05f-for-you-experience`, based on `4cbb2ed`.
- Synthetic GitHub Actions verification is pending.

## Behavior

- An explicitly unbounded search keeps the neutral experience contribution. Credible employer
  years retain employer provenance, so the existing weighted percentage determines the band.
  The ranked detail names the employer range and shows that the search has no years comparison.
- Missing and estimated years still receive the uncertainty treatment and limit the band.
  Bounded overlap and eligibility keep the existing rules.

## Checks

- `MatchingTest#unboundedExperienceStaysNeutralAndKeepsItsProvenance` checks neutral points,
  provenance, and bands for employer, missing, and estimated years.
- `AlertPublisherIntegrationTest#legacyUnboundedSearchesPreserveEmployerBandsAndOnlyStrongJobsEnterDigest`
  inserts old default and named documents with explicit null bounds into isolated PostgreSQL,
  reads ranked cards, checks bounded exclusion, and verifies the Strong selection through fake
  email delivery. The Actions workflow keeps live sending off.
- `for-you.spec.ts` checks the saved Any years label and card and detail text at 360 and 1280 px.
