# Shared career page starts

## Summary

On `task/clean-start-shared` (from `task/release-next` at `c3353ded`), added
per-board shared-prefix stripping for `platform.CareerPage` postings before
`cleanCareerText` runs during compression. Uses Go's standard library only
(`regexp`, `slices`, `strings`, `unicode`, `unicode/utf8`), no employer list,
no migration, and no changes to scoring, dates, roles, skills, API, web,
workflows, or dependencies.

## What changed

- `crawler/internal/store/clean_start.go` (153 lines; 144 non-blank):
  - `sharedStartCuts(texts, titles, places, company)` tokenizes up to the
    first 9,000 bytes into lowercased letter/digit words with byte spans, sorts
    job indices lexicographically, and scans left/right across adjacent LCPs for
    the 2nd-longest shared start (at least 3 words) with other jobs whose title
    words differ (empty titles neither get cut nor act as peers).
  - Finds the first matching title word sequence beginning in
    `[shared - len(title), shared + 12]` on a single line with no letter/digit
    before it and at most 4 words after it.
  - Stops the cut at the first protected line before that title: labels for
    location/place/city, experience, salary/pay/compensation/package, shift,
    posted/closing/last date, walk-in, job/ref/req number, company overview or
    about the company, outage/maintenance or applying notices (`notice` within
    55 bytes of `apply`/`application` checked without regex backtracking),
    numbers of years, the job's own places, or a 12+-word sentence starting with
    `We are` or `At` or containing the employer name.
  - Applies the 15-character minimum cut and 200-character minimum remainder
    guards (on trimmed runes). Result depends only on the multiset of jobs, not
    input order.
  - Memoizes Rule 6 results per `(prefix, joined places)` so repeated menus
    are scanned once per board.
  - `boardStartCuts` deduplicates by `SourceJobID` (matching `applyFull`),
    keeps only fresh postings (`HasPlain`), and marks `partial = in.Truncated`
    or any existing board source missing a fresh body.
  - `isSuffixCut` guards partial/incremental reads (see below).
- `crawler/internal/store/store.go` (+2 lines): unexported `startCut int` and
  `keepSuffix bool` on `Posting`.
- `crawler/internal/store/apply.go` (+13 / -2 lines): calls `boardStartCuts`
  once per `CareerPage` board in `applyFull`, and slices `plain[p.startCut:]`
  in `materialize` right before `cleanCareerText`. `p.Plain` stays untouched, so
  roles, skills, dates, duplicates, locations, links, and unchanged hashes are
  preserved.
- `crawler/internal/store/clean_start_test.go`: synthetic tests committed first
  (`52af5b6f`) covering menu, cookie notice, 700+-char chat, login form, title
  in sentence, trailing-word limit, `"C++ / .NET Developer"`, menu mention,
  window bounds, all 24 protected lines and non-protected controls, 2 jobs only,
  equal titles, order independence, short remainder/prefix, no-change, 9,000-byte
  cap, 1,000-job speed (< 100 ms), `materialize`/hash stability, and partial
  anti-flap with PostgreSQL.

## Preventing partial-read flapping

When a crawl reads only part of a board (`Truncated == true` or some existing
source on the board has no fresh body), a posting can have fewer than two
distinct-title peers (or a shorter shared prefix) than on the full crawl.
Without a guard, `materialize` would overwrite the previously cleaned stored
description with the uncleaned prefix, then strip it again on the next full
crawl. Because there is no migration to store a raw-text hash, `materialize`
checks `isSuffixCut(cleanCareerText(plain[p.startCut:]), gunzipText(ex.Desc))`
only when `partial` is true and an existing description is non-empty: if the
stored description (at least 100 runes) is verbatim at the end of the candidate
right after a newline with at least 15 trimmed runes ahead of it, the stored
`Desc` and `DescHash` are kept. Real body edits fail the suffix check and
update normally; full crawls disable the guard.

## Verification (GitHub Actions only)

- Initial push `64505d10`, run `53010259189`: 6/7 jobs passed (`build`, `lint`,
  `crawl`, `other`, `samples`, `store-1`). `crawler / store-2` failed only
  `TestSharedStartBoard1000Speed` (9.18s from `(?i)` + `.{0,40}` regex running
  12,000 times under `-race`) and `TestSharedStartMaterializeAndHash` (fixture
  menu used `navLabel` words already stripped by `cleanCareerText`).
- Fix `7d482a46`, run `53012479496`: **all 7/7 jobs passed** (`build`, `lint`
  with `go vet`/`staticcheck`/`gosec`/`govulncheck`, `crawl`, `other`,
  `samples`, `store-1`, `store-2`). `TestSharedStartBoard1000Speed` elapsed
  **74.864368 ms** under `-race`; `TestSharedStartPartialNoFlap` and all other
  tests passed.
- Local checks only: `gofmt -w`, `git diff --check`, `git diff --stat`. No
  builds, tests, DB, network, or private data used locally.

## Open points

1. **Line budget:** Total product diff vs `c3353ded` is `168 insertions(+), 2 deletions(-)`
   (net `+166`; `clean_start.go` is 153 lines / 144 non-blank; `apply.go`
   `+13/-2`; `store.go` `+2`). The extra ~16 lines over 150 come from the
   per-board memoization, ASCII fast path in `splitWords` (for `< 100 ms` under
   `-race`), and the partial-board anti-flap guard.
2. **Real-data replay:** Not run here (no DB or private data); evaluate on the
   3,271 career texts before deployment if desired.
3. **Partial-read trade-off:** Without a stored raw hash, a genuine short
   prefix prepended during a partial crawl waits for the next full crawl, and a
   body edit during a partial crawl with `< 2` peers temporarily stores the
   prefix until the next full crawl.
4. **Employer name:** Matches the exact lowercased word sequence of `in.Company`;
   legal suffixes (e.g. `Pvt. Ltd.`) may not match shorter prose mentions.
5. **Worst-case timing:** The 1,000-job test uses ~1,150-byte texts sharing an
   804-byte menu and one city (`74.86 ms` under `-race`); near-9,000-byte shared
   prefixes with many distinct cities were not benchmarked.
