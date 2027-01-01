# Page encoding and menu titles · 2027-01-01

## Progress

Tests first in `a55f7e53`. GitHub Actions run `53045826926` on `832375f4`,
`crawler / other` job `164256106872`, failed at `menu_test.go:22`. Only
SRE and QA appeared. The fixture lacked the experience line required beside
a location for short inline headings. Added both facts to every candidate,
including the menu controls, without relaxing the reader.
Run `53046441497` on `7fe3721a`, `crawler / other` job `164258248774`, failed at `menu_test.go:25` with only GET missing. The reader now exempts only uppercase GET from its call-to-action check.

Audit regressions committed first in `2574123c`, followed by decoder fix `f5b6f9ca`.

## Changes and verification

The HTTP client decodes job responses before HTML parsing or JSON unmarshalling.
A UTF-16 byte order mark identifies the byte order. Otherwise the header precedes
HTML meta. Valid UTF-8 survives stale single-byte labels on HTML and JSON.
Multibyte declarations such as Shift_JIS still apply. Undeclared invalid pages
fall back to Windows-1252. JSON and shared `crawl.toStore`
repair stray bytes while preserving valid UTF-8 runs. Career pages ignore
locale selectors and code-only listings while retaining short roles such as
IT and QA outside menus. RulesVersion stays at 11. Existing rows were untouched.
A literal replacement character already in valid UTF-8 cannot recover its original byte.

All response fixtures are decoded again without headers as in offline career-page
reads. Single-byte cases also repeat the original header. Tests cover stale meta,
ISO-8859-1 defaults, ASCII, both UTF-16 byte orders, Shift_JIS, Hindi, legacy
punctuation, mixed JSON, store conversion and all nine short titles.

All seven GitHub Actions jobs passed on `f5b6f9ca` in [run 53049727643](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53049727643).
Verified with `gh run watch 53049727643 --interval 30 --exit-status`,
`gh run view 53049727643 --json headSha,conclusion,jobs` and `git diff e13c2491 --check`.
