# Own-page city gaps · 2027-01-01

**Progress** — based on `task/release-two` at `19e716f4ca32930b8869d5cfa1056cc72befc8b3`. Invented regressions first (`0ca64120`), display inference and repeat processing (`89e15793`), stricter alternatives and conversion coverage (`8bf4cd39`).

| Supplied clue | Where it can disappear and expected result |
|---|---|
| Suryalogix | Experience shares the place line. A whole-place reader can miss it and CR-5 previously needed a label. A leading city and state before experience give Pune. |
| Assetcues | A locality and country sit between employment type and Apply. The selected card survives in `ClosingText` even when detail replaces the description. Take Pune. |
| Infobeans | Site codes and neighbourhoods break plain city lists. Resolve every comma component before years and Apply. Deduplicate Indore and Pune. |
| Zessta | The years and employment type precede a terminal unlabelled city. Take Hyderabad. |
| Salzer | The old field reader ignores values starting with “&”. Read the compound heading and offshore qualifier together for Chennai. |
| Lexi | India and office mode give no city. A path ending in Chennai supplies none. |

These are fragment traces, not live observations. Only accepted, non-remote careerpage gaps use the new parser. The selected card and job text are parsed separately. Their city sets and any title qualifier must agree. A partial list, foreign or remote alternative, unqualified Salem, interview venue, office directory, contact form or client preference cannot supply a city. Conservative boundaries can miss valid places in noisy text. No new aliases, requests or budget increases. The 512-byte title and 200,000-byte text limit include the distinct card in the text budget.

**Storage and refresh** — `locations`, search `city_ids` and `details.city_source` use CR-5. Source facts, identity, mode and eligibility keep their original inputs. A later source wins. A changed card can refresh a single-source job even when its content hash matches. Rules version 12 stays unchanged. Backfill can use saved role text with a single careerpage source. It cannot reconstruct a discarded card, missing detail or stripped text. Those need a normal list read or budgeted detail refresh. Cached presence alone is insufficient. Coordinate any forced recheck at release.

**Read-only preview** — in an approved read-only environment run the base and candidate binaries against the same published snapshot with `naukri247 backfill-cities` (no flags). Check `apply=false` and compare aggregate text, title, conflict, foreign and source_pending counts. Counts cover all readers. No live reads, database access, backfill or deployment here.

**Verification** — [Actions 53093597630](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53093597630) passed all seven jobs at `8bf4cd3900f00abe878bb6f3a85e2d3a29e04d84` (lint, samples, amd64/arm64 build, other, crawl, both store jobs). [Store log](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53093597630/job/164410589767) confirms TestOwnPlaces, TestOwnCardRefresh, TestCityTextStorage and TestBackfillCityText passed. Used `gh run watch 53093597630 --interval 60 --exit-status` and checked the commit checks and job logs. Runs 53093066230 and 53093387638 were superseded. Local checks were formatting and `git diff --check 19e716f4` only.
