# Board verification coverage fixes

## Progress

2026-12-07. Implemented and formatted scoped changes on top of the audited India location branch. The crawler task workflow runs the synthetic checks on the branch. Production enrollment remains paused.

## Changes

- Verification continues when one listing detail returns 404 or 410. An error from the board list remains a board-level result.
- Recruitee verification accepts a correctly formed empty offer list as an empty observation. Published offers on branded domains can supply admission evidence when the feed's slug matches the posted URL. Verification constructs a same-tenant path and does not request the branded hostname. An unresolved individual link marks the observation partial.
- A Teamtailor RSS item can supply admission evidence using a numbered job path on the original feed host when the branded link has the expected public job shape. The verifier does not visit that external link.
- Freshteam verification recognizes the explicit vendor template for an unclaimed tenant as a missing board. HTTP 5xx and other invalid documents still produce inconclusive results.
- Freshteam verification recognizes its public layout with separate links for the title, location and description. The fields must reference the same job on the same tenant. Verification can continue past an incomplete detail while recording that the observation is partial.
- The older Freshteam job detail template can supply verification-only description text when the exact same-tenant job URL returns one job section with a title matching the list card. An ambiguous document or mismatched title still fails the detail check.

The existing production location and link policies, expiry safeguards, source pacing and request permissions remain in effect. These changes do not roll out a crawler or enroll a board.

## Evidence

The December 7 independent check read published India roles on the GSB Solutions and Sioux Recruitee feeds after the strict links had failed. The Freshteam public pages reproduced an explicit unclaimed-tenant placeholder. Synthetic regression tests cover these cases and a detail request that returns 404 or 410 while another job still qualifies.
