# Stored descriptions · rules 12

## Progress

Branch `task/text-clean-2` restores `e13c2491` career cuts, partial-read reuse
and extraction of all facts. Existing form, menu and cookie behavior remains,
including known losses. No migration, backfill or deployment.

## Display changes

- Render private-use and decorative arrow markers as bullets at line starts.
  One inline run gives `A - B`. Two or more give `A · B · C`. Counts reset
  per line and exclude leading bullets. Invisible marks never create separators.
  Before comparing repeated passages, collapse each symbol run to one separator, a space beside existing punctuation or nothing at line end.
  Preserve ordinary arrows, script and emoji joiners. Repair known broken
  punctuation and rupee sequences.
- Remove empty trailing SuccessFactors Skill/Other Requirements fields, including
  `null` and `NA`.
- Collapse adjacent exact copies of whole lines or blocks of at least 70 Unicode
  characters within a section. Compare up to 128 lines, preserving bullets,
  indentation and internal breaks. Headings interrupt comparison. Ambiguous
  unpunctuated text can remain.
- On fresh reads, restore spaces where structural HTML tags separate words and
  the original rendering matches a unique complete fragment. Skip ambiguous
  matches and bodies changed by career cuts.

## Verification

All 26 original career cleaner call sites also compare decompressed storage
with the restored cleaner. The original assertions remain. Local checks used
`gofmt`, `git diff --check e13c2491` and a zero diff for the two career cleaners,
skills and extraction. Builds and tests ran only in Actions.

Added `TestInlineSymbols` first in `840a9740`. It checks spaced and unspaced
entries, mixed markers, line boundaries and a second cleaning pass.

D-266 · `e62ab24a058d1a340b5b4794259ea42de5548599`, run 53089833161,
samples 164398571411, `TestCompanyLadderCost/RoleRefresh/HiddenTech`.
At `hidden_tech_cost_test.go:203`, alerts off took 328.502 ms against 322.044 ms.
All seven checks passed on the same SHA after `gh run rerun 53089833161 --failed`.
Used `gh run watch 53089833161 --interval 60 --exit-status` and verified the
[run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53089833161)
and commit checks. No benchmark or threshold changes.
