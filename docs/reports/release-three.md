# Crawler rules 13

**Progress** — Integrated on 4aac3820. First-parent merges 2e6a0e67 (f32c8a97 date labels), a9aaeaf5 (5fb47228 Freshteam links), 59435ea6 (d6fffccf NTT DATA city). Kept both sides of each traceability conflict.

**Comparison** — In platform/types.go, review-only DetailEvidence is separate from date evidence and excluded from JSON. In crawl/convert.go, toStore resolves the day from the posting and copies DateFact, plain text and place.Cities separately. In store/store.go, Posting keeps those distinct from review evidence. In store/apply.go, chooseDate reconciles source and job facts. The displayLocations fallback receives the platform and plain text to recognize an invitation without changing the date or source identity.

**Reread** — A board still on 12 skips ETag reuse and rechecks its list under 13, including unchanged career pages and eligible unchanged Workday details. Freshteam links and Phenom detail text are reconsidered under the same version. A complete list advances the board version. Ordinary cache and retry rules then apply.

**Actions tests** — TestLabelRulesUpgrade seeds the real store with the label withheld and board version 12, then serves identical Workday and career pages twice under 13. TestPhenomInvitationAndPostingDay checks Pune and the labelled day together. Repeat runs must report zero new, updated, merged or expired jobs. Fixtures use local HTTP and CI PostgreSQL only.

**CI** — ce6cb34b17f6b0c1147dfef21119adf5b8c43276, [53146647990 / crawler store-2, 164576275083](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53146647990/job/164576275083). The combined predicates returned false at posting_date_crawl_test.go:668 (career page pass 1) and :714 (Phenom pass 0). Corrected the expected provenance to label for scoped HTML and JSON-LD. Workday uses text.label through ResolveDate.

## Posting-day compatibility

Tests first at `5dd3d7ee7848503f3a8cb91f8dc9481e4ea6fcfb`. [53161195727, crawler / other 164621918684](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53161195727/job/164621918684) failed TestInlinePostedTime at details_test.go:362 with nil and empty evidence for both responsive layouts, and TestSplitPostingBeforeSchema at own_page_days_test.go:150 with 2026-11-02 state.datePosted instead of 2026-10-30 label+reposted. The plain wrapper passed. The responsive wrapper is a synthetic reproduction, not a claim about the live site's CSS.

**Comparison with 4aac3820** — [Baseline 164624138288](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53161870327/job/164624138288) ran the fixture assertions on 4aac38202e19dd25d69873c12b7d32528e00d7ab in Actions. [Joined reader 164624138641](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53161870327/job/164624138641) passed the same saved fixture checks. The temporary baseline job was removed after the comparison. The assertions remain in the reader tests. From crawler, the relevant command in CI is `go test -race ./internal/platform/...`. No local build, test or live read.

| Saved fixture | Dated rows | Exact source |
| --- | ---: | --- |
| Career tabs | 12 | label |
| JSON-LD graph and Freshteam detail | 2 | jsonld.datePosted |
| Phenom list | 1 | phenom.postedDate |
| Zoho careers | 5 | Date_Opened |
| Keka active | 6 | publishedOn |
| Recruitee offers | 6 | recruitee.published-at |
| Teamtailor root and locale | 7 | teamtailor.pubDate |
| Eightfold search | 1 | eightfold.postedTs |

**Exceptions** — None among the 40 dated rows. Eleven other tab rows have ambiguous day/month order and stay empty. The negative cases still reject unrelated sections, a second job and two distinct label days. A valid label paired with a later structured day is a repost. The three post-merge expectations for label versus schema, itemprop and description versus datePosted now retain the earlier label in line with 4aac3820.

**Cause and correction** — Inline publication discarded the section's listing evidence even when the scoped scan had no date. Retain it inside the job boundary, keeping the grouping key independent. The adjacent block reader already calls lineDay on the sibling. The regression came after parsing, when mergeCareerLabels suppressed the label against an existing structured date and CareerPostings.Apply independently erased labels before schema reconciliation. Both paths now merge established evidence. Newly bridged labels wait for existing dates. JSON keeps admission separate from job-local labels. Zoho checks list duplicates and existing evidence before the same-ID embedded opening. No change to rules 13. The owner's site files were not part of this checkout, so the seven live rows still need a file replay.

**Fixture source correction** — At `0c66c2c6e5f32be3322fcb37ccc30eb3cb087f5e`, [53162561926, crawler / other 164626352566](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53162561926/job/164626352566) found a test helper assuming label for every input. TestEmployeeStoryBesideOpenings and TestStoryCannotProveDetail use fullRole's bare metadata (2024-01-02 heading.date). TestReadBoardPublicationEvidence uses a graph in either order (2024-02-01 and 2024-03-02 state.datePosted). Specified their actual sources explicitly. Reader code unchanged.

## Hidden inline jobs on task/release-five

At b29ac82b the four missing labels followed their own headings inside `<li hidden="">` after the first four cards. InlineDates treated the shared wrapper as an excluded fragment and discarded the listing date. The section patterns and duplicate titles were uninvolved.

Tests first at 621cf833. Ran only `GOPROXY=off go test . -run '^TestInlineHiddenJobWrapper$' -v -count=1` in crawler/internal/platform/careerpage with a temporary read-only replay of paltech-careers.html. The raw 12 rows included all four reported nil dates and Executive-Inside Sales (outside the ten-job comparison). The synthetic control passed. HTML hidden, aria-hidden and display:none each returned nil and empty evidence instead of 2026-08-14 label. The private replay was removed before push.

[b78bd659](https://github.com/yashkumarvaibhav/naukri247/commit/b78bd659efe844ad5d687466091060b282b94620) keeps the legacy grammar when the wrapper also contains the job heading. A hidden date inside a visible card remains excluded. Rules stay at 13. The saved page was not replayed after the fix.

[Actions 53177866546](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53177866546) passed all seven crawler jobs on b78bd659. API, web and ops passed on b29ac82b only. Their path filters skipped this push and they have no manual dispatch.
