# Listing integrity

## Progress

2026-12-30. Started on `task/listing-integrity` at `d9387efb4d6285f01716f9c38035ca650cadc770`.
Offline synthetic tests were pushed before the implementation. No stored rows read or changed.

- `9a30f57670a8e31779a99b3c314944ee01f8d954` — [52610428842](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52610428842) failed in `other`. The story consumed a detail request, masked a missing opening and supplied a false date. The functional consultant lost to `contrary_duties`. The filter also promoted report configuration in an existing ERP.
- `c37452283c89c76ffec4b6a566ffe658421057f9` — [52612114043](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612114043) reproduced additional failures in `other`. Added tests for a mixed story section, personal quotes, required links, the list gate, module delivery, qualification-only evidence and repeated employer prose before changing the reader or filter.
- Implemented local story filtering for both HTML list modes and their details. Added a control for a vacancy containing a quote and a final-slot check with a remembered ID and a second read.

## Career pages

The reader removes marked employee and career story blocks before card discovery, panel joining, grouping and publication extraction. A role with a personal career account or story caption can also identify an editorial card. A local job description or hiring heading protects genuine openings. Generic Read more links, a developer title and a city are valid on either kind of card.

The mixed list is compared with the clean list, including source IDs, signatures, dates, links and full description text. A story cannot take the last available detail request. A failed optional proof keeps the original list card. A failed required proof leaves the list incomplete. The existing total check still detects a missing vacancy. No changes to request policy, grouping keys, URL handling or publication rules.

## Classification

- Added duty rules in `filter/implementation.go`. Direct setup of enterprise software or ERP modules establishes `software_it / it_systems`. When the product family is unclear, require paired implementation and configuration or module setup alongside active integration work. Both paths use the existing duties split and boilerplate removal.
- The same ambiguous title can describe ordinary accounting. Invoice processing, ledger maintenance and policy or report setup can trigger broad technology patterns when a platform is mentioned nearby. Keep the checks for separate engineering work and technical roles. Tool use, familiarity and a preferred implementation skill alone cannot establish the new delivery evidence.
- No company, exact title, source ID or product-specific exception was added. The taxonomy, frozen dictionaries, benchmarks and thresholds are unchanged.

## Stored rows and limits

The changes affect newly read HTML and duties that reach classification. No fleet-wide validator reset, signature change, reclassification or cleanup was performed. `crawl/run.go` loads list exclusions independently of the board validator. Its `ownPage` callback can reuse a detail or exclusion on an unchanged signature. A previously excluded consultant may remain excluded, and an old story detail on a real card can remain cached. A 304 on a conditional source also supplies no fresh duties. A board rules version bump alone would not clear those exclusions.

When a story is absent from a newly parsed list, normal CR-9 expiry needs two eligible complete misses. An unreadable or partial list cannot establish absence. A story-only page without explicit empty evidence remains invalid. No live prevalence or repair was verified. Unmarked content indistinguishable from a genuine job card or duties with no implementation evidence remain ambiguous.
