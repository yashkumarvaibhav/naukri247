# Crawler rules 13

**Progress** — Integrated on 4aac3820. First-parent merges 2e6a0e67 (f32c8a97 date labels), a9aaeaf5 (5fb47228 Freshteam links), 59435ea6 (d6fffccf NTT DATA city). Kept both sides of each traceability conflict.

**Comparison** — In platform/types.go, review-only DetailEvidence is separate from date evidence and excluded from JSON. In crawl/convert.go, toStore resolves the day from the posting and copies DateFact, plain text and place.Cities separately. In store/store.go, Posting keeps those distinct from review evidence. In store/apply.go, chooseDate reconciles source and job facts. The displayLocations fallback receives the platform and plain text to recognize an invitation without changing the date or source identity.

**Reread** — A board still on 12 skips ETag reuse and rechecks its list under 13, including unchanged career pages and eligible unchanged Workday details. Freshteam links and Phenom detail text are reconsidered under the same version. A complete list advances the board version. Ordinary cache and retry rules then apply.

**Actions tests** — TestLabelRulesUpgrade seeds the real store with the label withheld and board version 12, then serves identical Workday and career pages twice under 13. TestPhenomInvitationAndPostingDay checks Pune and the labelled day together. Repeat runs must report zero new, updated, merged or expired jobs. Fixtures use local HTTP and CI PostgreSQL only.

**CI** — ce6cb34b17f6b0c1147dfef21119adf5b8c43276, [53146647990 / crawler store-2, 164576275083](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53146647990/job/164576275083). The combined predicates returned false at posting_date_crawl_test.go:668 (career page pass 1) and :714 (Phenom pass 0). Corrected the expected provenance to label for scoped HTML and JSON-LD. Workday uses text.label through ResolveDate.

## Posting-day compatibility

Tests first at `5dd3d7ee7848503f3a8cb91f8dc9481e4ea6fcfb`. [53161195727, crawler / other 164621918684](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53161195727/job/164621918684) failed TestInlinePostedTime at details_test.go:362 with nil and empty evidence for both responsive layouts, and TestSplitPostingBeforeSchema at own_page_days_test.go:150 with 2026-11-02 state.datePosted instead of 2026-10-30 label+reposted. The plain wrapper passed. The responsive wrapper is a synthetic reproduction, not a claim about the live site's CSS.
