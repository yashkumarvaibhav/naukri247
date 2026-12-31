# Page encoding and menu titles · 2027-01-01

## Progress

Tests first in `a55f7e53`. GitHub Actions run `53045826926` on `832375f4`,
`crawler / other` job `164256106872`, failed at `menu_test.go:22`. Only
SRE and QA appeared. The fixture lacked the experience line required beside
a location for short inline headings. Added both facts to every candidate,
including the menu controls, without relaxing the reader.
Run `53046441497` on `7fe3721a`, `crawler / other` job `164258248774`, failed at `menu_test.go:25` with only GET missing. The reader now exempts only uppercase GET from its call-to-action check.


## Changes and verification

The HTTP client decodes job responses before HTML parsing or JSON unmarshalling.
Header charset takes precedence over meta, then UTF-8 validity and Windows-1252.
Offline career pages use the same decoder. JSON and shared `crawl.toStore`
repair stray bytes while preserving valid UTF-8 runs. Career pages ignore
locale selectors and code-only listings while retaining short roles such as
IT and QA outside menus. RulesVersion stays at 11. Existing rows were untouched.
A literal replacement character already in valid UTF-8 cannot recover its original byte.

Synthetic tests cover legacy punctuation and no-break spaces, misleading UTF-8,
meta precedence, Hindi, mixed JSON, store conversion and all nine short titles.

All seven crawler jobs passed on `101a4213` in [run 53047207339](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53047207339).
Verified with `gh run watch 53047207339 --interval 30 --exit-status`,
`gh run view 53047207339 --json headSha,conclusion,jobs` and `git diff e13c2491 --check`.
Builds and tests ran only in GitHub Actions.
