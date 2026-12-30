# Employer job links

## Progress

### Part 2, 2026-12-30

Verified DONE and 53 files covering 234 exported jobs. Seven missing boards (28 rows) are separate. First synthetic checks cover exact title-bearing actions, duplicated title and detail anchors, negative responses and a leading arrow on Apply. No employer input in git.

- Red `4ef79fd95041093cd710977a6151d259c12604c4`, [run 52661489667, crawler / other 162970658827](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661489667/job/162970658827). Both cases in `TestExactCardAddressWhenUnavailable` at line 52 retained SharedApply and the list URL after 503. `TestLeadingArrowApplyProof` at line 100 made zero detail calls. Pushed the fix on those failures per D-266.

- `7e8026682d3c323f1c03731cdac04bccc4595933` added exact full-title path checks when the first probe encounters a temporary network or server failure. New arrow actions are matched after grouping, admission and identity and cannot supply new facts.
- [Run 52662094322](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52662094322) passed the original and new reader race tests in job 162972791684, plus lint, builds and samples before the next test push.
- Additional tests cover a second use of a destination outside the job, the last shared request slot, a second pass, reordering, cached proof, external links and shared destinations.
- Red `ad7021c4988b48ce945eb7e63fbdb7afa89f524a`, [run 52662803172, crawler / other 162975207929](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52662803172/job/162975207929). `TestAddressClaimOutsideCard` exposed the repeated URL at line 119. `TestSupplementalProofUsesSpareSlot` read the new action instead of the established detail at line 134. `TestDiagnoseAddressProof` returned needs_detail for both exact cases at line 203. Pushed normalized list-wide ownership checks, priority for existing requests and the diagnostic reason on this evidence per D-266.

- `c47aa0618b61f818972d9d1b8f794bccb8267898` passed reader and command tests in [run 52663491715, job 162977452005](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52663491715/job/162977452005), plus lint, builds, samples and crawl. The last push adds a three-pass regression for a temporary failure followed by contrary detail evidence and reuse of its cached negative. Removed a vendor label from the historical analysis that also occurred as a seed company name. No sample data or identifiers in fixtures.

### Verification for part 2

Only Actions ran builds and tests. Local checks were file inspection, read-only Python aggregate and layout diagnostics, gofmt and `git diff --check`. No requests to employers, server access, database access, workflow edits, dependency edits or reruns. Checked the job evidence with `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<job-id>/logs`. Watched runs with numeric IDs. The final push deliberately includes code so the task workflow runs on the branch tip. Final run IDs and conclusions are in the handoff.

```sh
gh run watch 52661489667 --exit-status --interval 15
gh run watch 52662094322 --exit-status --interval 15
gh run watch 52662803172 --exit-status --interval 15
gh run watch 52663491715 --exit-status --interval 15
gh run view "$(gh run list --branch task/own-job-links --commit "$(git rev-parse HEAD)" --json databaseId --jq '.[0].databaseId')" --json headSha,conclusion,jobs
```

### Part 1

2026-12-30, part 1 on `task/own-job-links` from `c1ce7972`. Matched 1,928 rows to 463 distinct seed tokens. Added synthetic tests first for offline selection, refusal reasons, shared destinations, cold budget, JSON precedence, required details, identity and invalid pages. Saved pages were pending at the end of part 1. Part 1 did not change seed or production selection policy.

- Red contract commit `8ed164c61c635417379dce13265044f3a75998dc`, [run 52648404701, crawler / lint 162927353485](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52648404701/job/162927353485). Vet failed at `main_test.go:14:12: undefined: run` and `diagnose_test.go:17:15: undefined: Diagnose`. This establishes missing entry points only. Pushed the implementation on that evidence per D-266.
- `22fe800b57482729d1ed65483c5f59effde7d93c` added the command and shared the reader's list stages. [Run 52648732223](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52648732223) follows the cancelled red run.
- The first command and reader tests passed the remaining-tests race step in job 162928554467. Lint, builds, samples and crawl passed. The next test push cancelled store. Added two further synthetic tests for visible but unsupported destinations (panel and form actions, unfamiliar JSON keys) before extending the diagnostic.
- Red tests in `554d7c15454f3bd4e6758da60509fed4ff127d2a`, [run 52649476491, crawler / other 162931068279](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52649476491/job/162931068279). `TestDiagnoseIgnoredTargets` at line 108 returned only one data URL and missed the panel and form. `TestDiagnoseUnsupportedRowFields` at line 127 returned `no_link []` despite two row addresses. Pushed the fix on this evidence without waiting for store. The run ended cancelled.
- Final code `11c5ac8247211327fc44c8c1b75e3fee296e2e75` passed all six checks in [run 52650315722](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52650315722). The final report and trace entry are documentation only.
- Stopped after part 1. The permitted pages directory was empty and `pages/DONE` absent at the final check. No production repair claimed. On resumption, reconcile all 60 saved lists against the export, classify layouts and builders with uncertainty, test the largest supported miss first and verify identity, text, date, expiry and budget before any change. The current task workflow tests the command but does not export its binary. A local Go build remains outside scope.

## Part 2 findings

**Keep the general reader.** In this draw, the two largest local layouts account for 166 exported jobs and do not expose a usable individual job address in the saved markup. The largest saved board uses submit buttons. A custom parser for each employer would not turn a form submission into a public job page. The best link opportunities are two corroborated address patterns and a missed Apply label. No production row has been changed or verified live.

### Evidence and denominators

The supplied collection was made once on 2026-12-30. The log starts at 07:37:57 IST and ends at 07:42:41. DONE exists. Matched all 60 numbers to seed tokens and used the complete export for titles, including all 44 at site 47. There are 47 HTML responses with 206 rows and six JSON responses with 28. The seven missing boards have 28 more rows. Blocked 7, 34, 41 and 45 account for 18. Site 42 returned 404 (three), robots failed at 56 (one) and 11 was outside the permitted scope (six). Those 28 are **unknown**, excluded from both outcome classes. No retries.

The part 1 run published zero binary artifacts. Local builds, workflow changes and uploading snapshots are out of scope. For the saved files I ran an interpreted, read-only diagnostic with Python, BeautifulSoup and the installed lxml parser. It traversed all 234 (site number, source ID) pairs. This reproduced the list evidence separately. The compiled Go command did not run on the employer bytes. The Go reader and command were exercised with invented inputs in Actions. No assertion of exact production parser coverage or historical HTTP failure rates follows from this sample.

For reproduction, match the full token including query to `sites.json.url`, group `jobs.jsonl` by board, open the numbered response and dispatch on the seed mode. For JSON walk nested records and match direct source IDs before comparing titles. For HTML remove non-content nodes, compare title text ignoring case, layout punctuation and spaces while retaining + and #, then inspect the enclosing card, title anchor, local action and sibling panels. Also scan the entire list for address collisions, control-only destinations, builder and form markers. Review each distinct target family against the original structure. A title mentioned in prose cannot establish a vacancy. The broad neighborhood scan returned 23 additional same-host leads. Manual inspection found eight shared inquiry links, five sets of site navigation, three prefills, three empty-path leads, one portfolio, one expired entry, one neighboring group and one shortened job address. None passed independent address proof.

### Board classification

Numbers below are sample positions, never employer names. Categories describe the dominant evidence for the affected openings on a board. They do not count other, correctly linked jobs. A route is evidence of the employer's intended address. Response status and contents of the destination were not supplied.

| Evidence | Positions | Boards | Export rows | Decision |
|---|---|---:|---:|---|
| Individual same-origin paths | 14, 17 | 2 | 11 | Nine corroborated addresses, one shortened, one missing opening |
| Individual external paths | 2, 3, 12, 33 | 4 | 18 | 17 consistent external routes, one conflicting card. No external reads |
| Ambiguous category-like Apply path | 26 | 1 | 1 | A newly recognized action, requires full proof |
| Local disclosures, popups or expanded card bodies | 8, 9, 10, 16, 18, 19, 21, 22, 24, 25, 29, 30, 32, 40, 43, 48, 51, 52, 54, 55 | 20 | 88 | Keep page mode. Form prefills, duplicate renderings and panel IDs do not establish job URLs |
| Inline list, email, form, common destination or no local detail action | 4, 5, 13, 15, 28, 31, 35, 37, 38, 39, 44, 47, 50, 57, 58, 59 | 16 | 78 | Preserve list and application route. The largest has 44 matched rows with submit buttons |
| JSON without an exposed usable row URL | 1, 23, 27, 46, 49 | 5 | 24 | 23 matched records. One absent at 27. Five matched records contain a slug without a proven route |
| Script-dependent controls | 20, 36, 60 | 3 | 12 | Static cards or tables plus controls with no navigable target. One title absent at 60. The click result is unknown |
| Expired-marked plugin entry | 6 | 1 | 1 | Do not promote its query address or expire it from this snapshot |
| Testimonial | 53 | 1 | 1 | A project role in client feedback. Hold for a separate eligibility review, no link or expiry change |
| Not observed | 7, 11, 34, 41, 42, 45, 56 | 7 | 28 | Unknown |
| Total | | 60 | 262 | 53 received, 234 rows inspected |

There is evidence of a per-job target on **6/53** readable boards, of which two are same-origin and four point outside. **41/53** expose only inline controls, shared routes or a feed with no independently usable row URL. Six others remain ambiguous, script-dependent, expired-marked or editorial. On some boards one article covers multiple exported titles. At 21 two equal titles occur in one accordion item. At 52 two punctuation variants correspond to a single article and a dialog. Counts are export rows, never a claim that all are distinct live vacancies. No deduplication or expiry changes.

### Extrapolation

The sampling unit is a board. If the 60 are a simple random sample of 463, estimates of **observable outcomes under the same collection conditions** are as follows. Limits invert the hypergeometric distribution, retaining population counts for which both inclusive tails are at least 0.025. Each interval is marginal.

| Outcome | Sample out of 60 | Estimated boards out of 463 | 95% interval |
|---|---:|---:|---:|
| Separate target visible, any origin | 6 | 46 | 19–91 |
| Of those, same-origin | 2 | 15 | 3–50 |
| Of those, external | 4 | 31 | 10–72 |
| No usable target exposed | 41 | 316 | 259–366 |
| Other unresolved evidence | 6 | 46 | 19–91 |
| No response in scope | 7 | 54 | 24–101 |

These results estimate what a snapshot would show, without assigning a route to a missing board. If the 13 unknown or unresolved boards all had separate pages, the sample share with pages could be as high as 19/60. If none did, it is 6/60. This gives roughly 46–147 boards before sampling uncertainty. Script execution or undisclosed URLs could change even that interpretation. The address sample is too small to estimate the probability of a 503, timeout or successful proof.

### Link outcomes and limits

| Current input outcome | HTML rows | JSON rows | Observed rows | Approximate rows out of 1,928 |
|---|---:|---:|---:|---:|
| Exact address, usable under the temporary-failure rule | 9 | 0 | 9 | 74 |
| Newly recognized action requiring proof | 1 | 0 | 1 | 8 |
| No usable individual target in supplied content | 166 | 23 | 189 | 1,534 |
| External destination outside the allowed reader scope | 13 | 4 | 17 | 137 |
| Other unresolved | 17 | 1 | 18 | 147 |
| Missing, held out | 28 | 0 | 28 | 28 |
| Total | 234 | 28 | 262 | 1,928 |

**Ten opportunities, zero confirmed end-to-end repairs.** The original reader already recognizes the two anchor layouts in synthetic tests. Only an attempted temporary failure with sufficiently strong independent evidence changes their fallback. A known negative response, expired notice, replay, blocked or conflicting target stays general. One newly discoverable address must pass ordinary detail proof. No saved detail responses or cache history exist. A shorter slug at 14 omits parts of the title. A title anchor at 33 and its application action point to different roles. The three missing records are at 17, 27 and 60. No guessed replacements.

For the projection, hold out the 28 missing rows, then estimate each cell as `1685 × HTML count / 206 + 215 × JSON count / 28`. This is a mode-adjusted ratio estimate, assuming the other boards resemble the readable ones in each mode. It suggests about **82 conditional opportunities**, **1,671 without a permissible target in the observed material**, 147 unresolved and 28 held out. It does not imply that 82 links will change. The number of additional successful repairs could be zero. Sampling 47 HTML and six JSON boards with replacement within each mode 20,000 times (Python random seed 1230, HTML then JSON per draw) puts the middle 95% of the opportunity estimates at **0–213**. Dropping board 47 alone raises the point estimate to 104. The 97-job feed is outside the sample. Treat these as planning numbers, not a census or a bound on possible future discoveries.

### What changes on a crawl

- At 14, five of six exported titles agree with both the Apply anchor title and the full path slug. At 17, four of five are present with a separate title heading, matching title anchor and matching action destination. These nine require no additional requests. Each normalized URL occurs only inside the matched card. The reader preserves the list facts and can change just the address on a timeout, connection failure or 5xx on the original request. Existing retention of a proved detail comes first. A redirect, absence of a file, ordinary budget deferral, 404/410 or completed negative proof does not activate this new rule. The decision remains retryable and a later negative result can restore the list URL.
- At 26 the leading arrow prevented Apply recognition. The one affected action has a short category-like path, which is insufficient for direct use. The new check requires a unique local heading, a unique same-origin address, no conflicting historical assignment and a full detail check. Only the URL, shared flag and proof signature can change. Candidate binding happens after list identities and admission. Existing signatures and successful details remain reusable.
- For all ten opportunities the hash of lowercased title, list location and experience joined by NUL matched the exported source ID, including the empty field where applicable. This comparison used only the snapshot. IDs, dates, text, worksite and truncation are compared in synthetic tests. There is no seed change, mode switch, ID migration, change to expiry or reclassification pass.
- The two address patterns require **no extra requests**. The arrow board exposes three arrows in total including non-exported titles. Even if all three require checks and each redirects once, six requests fit a fresh 40-slot board and employer budget. Existing checks run first. Waiting order is retained within each group. One eligible crawl suffices for a successful new action with capacity. If the last slot is taken, a second pass can prove it once existing decisions are cached. There is no finite guarantee for recurring failures, a cached rejection, a continuously full budget or a missing route. The number of crawls needed for every link in the population cannot be inferred.
- The diagnostic reports `exact_address_pending_detail` separately from a proved detail. It uses the same normalized URL counts, card proof and cold request ordering. Newly recognized Apply arrows still require ordinary proof and never acquire a URL by address alone.

### Shared systems and owner decisions

The following signals overlap. A CMS, widget library and application form can occur together.

| Signal in saved content | Boards / rows | What is enough |
|---|---:|---|
| WordPress asset path | 23 / 87 | General HTML. No single WordPress pattern describes these vacancies |
| Elementor element markup | 11 / 47 | Shared toggle and accordion handling, local panels and forms. No dedicated reader |
| WPBakery wrapper | 6 / 16 | Shared card and button handling. The exact title attribute pattern at 14 works independently of builder |
| Contact Form 7 form elements | 5 / 13 | Shared form evidence only. A plugin asset alone does not establish a live job form |
| Bootstrap-style toggle attributes | 19 / 123 | Reuse local control/target matching. Some toggles are unrelated navigation. Do not infer a detail route from the library |
| Next.js markers | 6 / 20 | Use static markup or explicit structured job data. Rendered buttons without a target stay unresolved |
| WordPress job openings list markup | 1 / 1 | Its listing is marked expired. One instance does not support a new plugin reader |
| ASP.NET stateful grid | 1 / 44 | Form posts with paging controls. Keep page mode. Do not synthesize GET routes, replay hidden state or follow postbacks |
| Public JSON feeds | 6 / 28 | Keep JSON mode. A CMS slug or numeric key is not a URL template. No common hidden job route was established |

Some thin rows have substantial inline text nearby, particularly the button/panel siblings at 32. Others are metadata rows, shared forms, title repeats or script controls. These observations do not license reassigning text. Text and publication repair are outside this link-only change. The current export has 212 undated rows and 80 below 200 bytes among the received boards. Preserve all evidence and do not infer a date from a page or a list refresh.

**Board list proposal for owner review only.** No automatic edits, no blanket mode changes, no dedicated employer reader. For 14, 17 and 26 retain page mode and use shared rules. For 33 investigate a separately authorized hosted recruiting source only after proving the canonical tenant and a one-to-one identity mapping. The two differing URLs on one card rule out a blanket host exception. For 27 and 49 request evidence of actual individual paths before considering a shared structured reader. For 47, a dedicated implementation would only be worth considering if a separate supported read-only source exists. No sample justifies selectors yet. The two optional settings and drift protections described below remain the maximum proposed scope.

## Part 1 decision for the owner

Keep one general reader with modes. **No existing board can safely switch modes on this evidence. No employer-specific reader is justified yet.** This is an evidence limit. Some pages may have perfectly good detail destinations. A switch to `links` would currently change the source IDs of every affected `page` job, including jobs where a detail exists. Preserve the listing ID and improve its link in place. No mode, seed, migration or stored job changed.

The 30 largest affected boards account for 587 rows (30.4%), the largest 100 for 1,090 (56.5%). The 291 boards with one to three each contribute 521 (27.0%). A rule shared across small boards can matter more than a one-off parser. The largest single board has 97 general links and is a JSON feed. The largest HTML board has 44. Neither size proves that a separate reader is needed.

| Affected jobs per board | Page boards | Page jobs | JSON boards | JSON jobs |
|---|---:|---:|---:|---:|
| 1–3 | 274 | 488 | 17 | 33 |
| 4–10 | 142 | 843 | 7 | 47 |
| 11–20 | 14 | 187 | 1 | 15 |
| 21–40 | 5 | 151 | 1 | 23 |
| Over 40 | 1 | 44 | 1 | 97 |

The largest JSON feed contributes 97 of 215 JSON fallbacks and 97 of 141 undated JSON fallbacks. All 23 hash-shaped JSON IDs are on a different board, also outside the sample. These two are priorities for a future saved-input review. The export gives no evidence of a reachable route.

## Counts and limits of the export

Exact join from `jobs.jsonl.board` to the full `careerpage` seed token, including query. All 779 tokens are unique. All 1,928 (board, source ID) pairs are distinct and match a seed. Source ID alone gives only 1,868 distinct strings across boards. The 463 boards represent 463 distinct seed domains and 463 distinct company labels. Totals include three seeds marked inactive (two page and one links). One of those page seeds has one exported row. Do not reactivate it on this evidence.

| Mode | All seeds | Affected boards | General links | No date among these | Under 100 bytes | Under 200 bytes | Both under 200 and undated |
|---|---:|---:|---:|---:|---:|---:|---:|
| page | 446 | 436 | 1,713 | 1,713 | 280 | 608 | 608 |
| json | 40 | 27 | 215 | 141 | 12 | 44 | 22 |
| links | 293 | 0 | 0 | 0 | 0 | 0 | 0 |
| Total | 779 | 463 | 1,928 | 1,854 | 292 | 652 | 630 |

- Every page link exactly equals its list token. Every JSON link exactly equals the seed tenant (the public landing URL), distinct from the feed token. Therefore 215 rows (11.2%) come from a mode with no separate detail read. The other 1,713 (88.8%) have the HTML fallback outcome. The export cannot separate missing targets, rejected targets, shared destinations, negative proofs, cache hits, failures or deferrals. Each such HTML cause individually has a possible range of 0–1,713. These are overlapping possibilities. One board can have several causes.
- The owner reports 2,674 undated out of 3,189. Assuming the same snapshot, 820 of 1,261 outside the general-link set are also undated. Even fixing every link would leave a separate date problem. The 723 thin jobs are a full-population figure. No threshold is specified in the export. The byte cuts above are diagnostics, with 200 also used by the JSON row evidence check. No general-link row has zero bytes. 200 boards have at least one row below 200 bytes. Median lengths are 299 bytes for page and 537 for JSON.
- HTML can pass on a title, local facts such as location or experience and a page-wide application action. Only the local section or a supported joined panel supplies text. A short preview, unpaired dialog, form-only action or client-rendered body can therefore leave minimal prose. Negative proof supplies no extra fields. JSON selects one array and reads recognized row fields only. Two structural facts may suffice without substantial prose.
- Dates require job-local evidence (including allowed heading, label, structured publication and scoped creation fallbacks). A shared page's date, edit time or discovery date cannot fill a gap. A list may have no usable date even with excellent text. The export gives no evidence of a missed date on a specific page.
- The random sample contains 54 page boards (234 jobs) and six JSON boards (28 jobs), 262 rows total. Its largest board, number 47, has 44 export rows but only 40 entries in `sites.json.titles`. Use the export for matching. Sample boards 4, 21, 29, 47 and 49 have repeated lowercased titles. Of those 262 rows, 240 are undated and 91 are below 200 bytes. No sample outcome is inferred from a filename or absent file.

## Why a link stays general

| Stage and code under crawler/internal | What the reader does |
|---|---|
| HTML discovery in `platform/careerpage/{stories,ui_chrome,html,entries}.go` | Parses static HTML. Scripts never run. Actions, email, a form, a local switch, a download or a shared application prompt can support the listing without supplying a job URL. A button, data attribute, panel target or script is not an anchor. Navigation, UI, ignored subtrees and employee stories cannot supply detail proof. Filtered titles, failed gates, invalid portals and explicit empty lists are separate from fallback rows. |
| Candidate recognition in `cards.go` | Looks for supported Details and Apply labels, a parsed title, a whole card or a blank overlay with independent facts. The smallest local ancestor must isolate the title and action. It stops after seven levels or at list/card boundaries. Conflicting titles, intervening actions, filters, counts, weak short titles, another job's link, label mismatch or missing local evidence can defeat association. A heading can still form an inline job. Details outrank a separate Apply action. There is no second-choice probe after a failed proof. |
| URL eligibility in `cards.go`, `reader.go`, `platform/types.go`, `normalize/url.go` | Reject missing or malformed URLs, fragments alone, script, email, protected mail routes, disallowed hosts, credentials, ports, non-public literals, unsupported protocols, off-origin hosts, form/login routes, excluded editorial paths, document/media paths and normalized list equivalents. Same-host HTTP may upgrade. A www variant can correlate renderings only with independent eligible same-origin evidence. Removing fragments, tracking parameters or redundant IDs can collapse two apparently different targets. |
| Panels and collisions in `panels.go` | Only controlled or uniquely matched compatible panels join. Repeated compatible copies retain the first position and longest body. Different titles, places, experience, dates or independent descriptions sharing one normalized destination clear the URL for the whole group. The subsequent inline evidence check still applies. A separate final `distinct` pass drops duplicate source IDs and marks truncation. Repeated apply URLs there become shared for deduplication, without rewriting them to a landing URL. |
| History in `optional.go`, `crawl/run.go` | A known completed negative signature keeps the inline fallback without another request. A current positive signature reuses stored facts. Signatures depend on the candidate, ID, kind, card and inline text and rules version. Detail-only fixes at the employer can remain invisible. Cached exclusions can suppress a job rather than yield a fallback. Remembered normalized addresses protect previously proved identities. |
| Scheduling in `reader.go`, `card_request.go` | New or changed details share 40 slots per board and per employer domain per run including late passes. A canonical redirect consumes a second slot. Budget exhaustion defers. Robots, challenges, 403/429, cooldown and retry refusal can stop the employer. Two optional timeouts or three consecutive server/connection failures also stop reads. Server/connection errors back off for about five seconds. Waiting IDs are prioritized for capacity and unreliable-server deferrals. A cancelled board context aborts the board. |
| Transport and proof in `optional.go`, `card_request.go`, `card_proof.go`, `html.go` | A missing page, network problem, bad status, unsafe or second redirect or unreadable response cannot prove a new body. One HTTPS canonical hop may vary www or trailing slash with the same path and query, never to a list or home. A matching old detail can survive transient failure. An enclosing whole-card link has a narrow unavailable-page exception. A mere budget deferral alone does not qualify. Transport failures are retryable. |
| Completed negative proof | Reject list replay, identical bodies used for different titles, non-career pages, service pitches, explicit closure or expiry notices, competing titles or multiple structured jobs, mismatched title, or missing real duties/qualifications after form, question, story and recommendation removal. A valid single JobPosting or a matched title plus supported work evidence can succeed. Broken markup can still fall back to HTML proof. A completed rejection caches the inline decision. Existing longer inline duty text can survive a proved detail. |
| JSON in `json.go` | No HTML link discovery or job page check. First nonempty normalized field wins in order applyurl, applicationurl, applylink, applicationlink, joburl, url, link. An unusable earlier field can mask a later job URL. Missing or unsupported fields, email, form names, invalid URLs and landing-equivalent addresses fall back to tenant. A row can also carry a usable but shared address. Separate publication review does not create a detail URL. |

### Why links mode has zero and what a switch costs

`jobLinks` selects the largest address family per list page from valid same-host title, card or slug candidates. `Source.links` follows at most five further list pages, possibly fewer under PageCap. It emits only a known or proved required detail. A missing or unproved required job, duplicate ID, cap or pagination gap marks the observation incomplete, or the board fails if none can be proved. Other transport errors can fail the board. There is no code path that substitutes the list on failed proof. A zero count therefore says nothing about recall or whether a generic-looking destination could pass proof.

A mode trial would need all openings including inline-only ones, stable one-to-one destinations, no lost URL family, full pagination and proof of equal or better text, dates, worksite and experience. Compare titles and IDs over reordered lists and repeat crawls. A mode change risks losing inline descriptions, scoped labels, accordion bodies, locations and jobs with no reachable detail. A silently omitted family could eventually cause false expiry. An incomplete list cannot confirm absence. CR-9 still requires two eligible complete misses.

`identify` hashes lowercased title, ordered location/country text and experience in page mode. Already claimed or reserved IDs may instead be disambiguated by normalized destination or inline text and date. Every affected HTML source ID is 64 lowercase hex characters. A `links` job uses the normalized detail URL itself. Switching directly would change all these keys. The shared apply URL supplies no dedup identity (`crawl/convert.go:applyIdentity`). A possible later content match cannot guarantee identity. Repeated case-insensitive titles affect 165 rows on 38 HTML boards and 39 rows on four JSON boards. Never join on title alone.

JSON keeps a publisher ID first. With no ID, a direct URL field can become the ID before the fallback hash. Of 215 general rows, 192 IDs cannot be that hash (115 numeric and 77 other), while 23 look hash-shaped. Their origin needs the original rows. Any later improvement must bind to the old ID before changing the address. Do not change inputs to grouping or key derivation as a side effect of enrichment.

## Which reader fits

The seed describes the address and mode. It lacks selectors, card markup, plugin versions and form actions. A path is a clue only. For example, after lowercasing and removing outer slashes, `careers` occurs on 198 page seeds and 147 links seeds. It cannot decide the layout.

| Observable group | Boards | General jobs | Simplest current choice |
|---|---:|---:|---|
| HTML ending .html | 48 | 137 | General page reader, verify rendered structure in the sample |
| HTML ending .php | 24 | 121 | Same. This suffix does not identify WordPress |
| HTML ending .aspx or .asp | 6 | 17 | Same. Inspect real anchors versus postbacks |
| Other HTML paths | 358 | 1,438 | Same. These include extensionless paths across unrelated systems |
| Feed ending .json | 5 | 110 | General JSON. Check row-level addresses, including the largest feed |
| Feed ending .php | 3 | 26 | General JSON. Inspect field precedence before adding an alias |
| Sanity query endpoint | 1 | 4 | Keep JSON. A CMS query alone supplies no article route |
| Other feed endpoints | 18 | 75 | Keep JSON. A shared adapter would require repeated evidence of the same schema |
| Existing links boards | 293 | 0 | Retain required proof mode |

One seed exposes the WordPress REST `awsm_job_openings` collection and contributes zero of these 1,928. That signal does not identify plugins on HTML sites. No affected page token by itself proves a plugin or hosted form. Do not infer a builder from a generic careers path. In part 2, separately label layout and system using repeated markup, plugin assets and form-action hosts. A CMS theme and a job plugin may coexist.

| If the pages show… | Recommendation |
|---|---|
| Same-origin job cards with a usable target | Teach the general reader the recurring shape, preserving its inline fallback. Required links mode suits new fully linked lists after completeness checks |
| Popup, accordion or disclosure | Keep page mode. Join only a unique local body. Keep the landing URL when no job URL exists |
| Hosted form, upload or email only | Keep the application route as evidence only. No new reader can manufacture a job page |
| Repeated job plugin or structured embedded feed | Prefer one shared mapping or parsing helper. Use a shared reader only for a distinct protocol with its own pagination, proof or identity rules |
| Script shell or unreadable response | Mark unresolved. No inferred routes, no execution, no absence from the shell. A large site merits a separate reader only after shared approaches fail and a stable permitted source is demonstrated |

**No proposed board changes today.** If a verified static layout defeats shared rules, the smallest optional settings would be a job container selector and a relative detail-anchor selector. Keep the existing reader as the baseline. Restrict selectors to simple structural matches, never code or URL templates. Require one unambiguous title and one unique same-origin destination per matched card, a one-to-one match with existing listing identities, and the ordinary job proof. Check for empty/duplicate matches, cross-card capture, changed counts or pagination, conflicting fields and lost IDs. On structural drift discard the override for the board, count the reason, use the general pass and suppress absence evidence if completeness is in doubt. On a failed detail keep the inline or previously proved fallback under existing rules. A selector must never create a job or bypass address, identity, proof or request limits.

## Capacity and uncertainty

Part 1 adds **zero requests**. For an unchanged backlog of N uncached one-hop details with no competing traffic or failures, the nominal minimum is ceil(N / 40) crawls per employer. A canonical hop adds one request. With two requests per job, capacity is 20. Only one affected HTML board exceeds 40 exported rows (44). If every exported HTML row needed exactly one read and there were no other reads, 435 boards would fit in one pass and one would take two. This scenario does not establish that the budget caused any of the fallbacks. Other openings, queues, redirects, stops, changed signatures and rejected or persistently missing targets can change the outcome. JSON currently spends no detail slots. No finite repair time can be inferred for every job.

For the random 60 of 463, count boards separately from jobs, retain unreadable and unresolved cases, and report mixed layouts explicitly. Use board sampling uncertainty, without treating jobs inside a board as independent. The six JSON boards and absence of the 97-job feed in the sample especially limit generalization. Do not extrapolate the observed fraction of 262 jobs directly to all 1,928.

## Reproduction

The counts use only the permitted export and seed. From the repository root set `input` to the supplied input directory. This reproduces the core cross-tab without displaying employer data.

```sh
python3 - "$input" <<'PY'
import collections, csv, json, sys
with open('data/seed_boards.csv') as f:
    seeds = {r['token']: r for r in csv.DictReader(f) if r['platform'] == 'careerpage'}
with open(sys.argv[1] + '/jobs.jsonl') as f:
    rows = list(map(json.loads, f))
sizes = collections.Counter(r['board'] for r in rows)
for mode in ('page', 'json', 'links'):
    jobs = [r for r in rows if seeds[r['board']]['site'] == mode]
    print(mode, len({r['board'] for r in jobs}), len(jobs), sum(r['no_date'] for r in jobs),
          *(sum(r['text_bytes'] < n for r in jobs) for n in [100, 200]),
          sum(r['no_date'] and r['text_bytes'] < 200 for r in jobs))
    print('exact landing', sum(r['link'] == (seeds[r['board']]['tenant'] or r['board']) for r in jobs))
print('top 30 and 100', *(sum(v for _, v in sizes.most_common(k)) for k in [30, 100]))
PY
```

Use a prebuilt `naukri247-own-links` binary from `crawler/cmd/naukri247-own-links`. Supply the matching seed flags. The command reads up to 32 MiB from stdin, emits one JSON object per list decision, and never loads a URL or connects to a database. Keep input and output outside git. Examples use reserved names.

```sh
naukri247-own-links -site page -token https://jobs.example/careers < saved.html
naukri247-own-links -site links -token https://jobs.example/careers < saved.html
naukri247-own-links -site json -token https://jobs.example/feed -tenant https://jobs.example/careers < saved.json
```

`candidate` is a list choice only. `needs_detail` and `required_detail` remain unverified. `over_cold_budget` models a new isolated page with no remembered decisions or redirect cost. No history, prior exclusion, HTTP result, hidden script content or actual budget state is reconstructed. For HTML the nearby controls are display context. The reader's own card match, grouping and identity gates decide eligibility. For links mode smaller families are shown separately. For JSON inspect the winning list array and field order. URL-like scalar fields outside the supported aliases are inspection hints only. Form actions, data attributes and panel controls also supply hints without authorizing a request. Invalid pages return an error. Explicit vacancy-free lists can emit zero rows. Missing titles from the export must be recorded separately, never counted as successful proof.

## Part 1 verification

Only GitHub Actions built, linted and tested the changes. The command's synthetic stdin test and reader race tests are in the remaining packages job. The build job cross-compiles the existing main crawler for both Linux architectures. The workflow does not publish a standalone diagnostic binary. No employer input went to Actions. No local build, test suite, network crawl, server, database, workflow edit, rerun, PR, merge or release.

Local work comprised file inspection, Python standard-library aggregation of the specified seed and inputs, editing, `gofmt -w` on changed Go files, `git diff --check`, branch pushes and GitHub status inspection. Checked job failures and package and sample evidence with `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<job-id>/logs`. Used numeric watches and checked the head SHA and job conclusions with `gh run view`.

```sh
gh run watch 52648404701 --exit-status --interval 15
gh run watch 52648732223 --exit-status --interval 15
gh run watch 52649476491 --exit-status --interval 15
gh run watch 52650315722 --exit-status --interval 15
```

[Final code run 52650315722](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52650315722) on `11c5ac8247211327fc44c8c1b75e3fee296e2e75` passed all six checks.

| Job | ID | Coverage |
|---|---:|---|
| crawler / build | 162933843550 | Linux amd64 and arm64 |
| crawler / lint | 162933843667 | vet, staticcheck, gosec, govulncheck |
| crawler / crawl | 162933843678 | Race suite |
| crawler / samples | 162933843685 | Classifier, extraction, publication and company calibration |
| crawler / other | 162933843709 | Race suite including command (1.129 s) and careerpage (191.233 s) |
| crawler / store | 162933843249 | Store race suite |

The sample results match the [listing-integrity baseline](listing-integrity.md) and the intermediate run's samples job 162928554888. Labeled precision 0.960, recall 0.988, domain accuracy 0.988 and subdomain F1 0.954. Keep TP/FP/FN 168/7/2 and subdomain TP/FP/FN 199/5/14. Synthetic holdout 1.000 on all four with 9/0/0 keeps. Audit rounds retained 27/27 and 23/23 gold keeps and dropped 12/12 and 5/5 gold drops. Incident baseline 13/13. Experience context kept 42/42 already correct, exact 97/100, preserved 97/97. Public extraction and company ladder tests passed.
