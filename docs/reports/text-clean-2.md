# Stored descriptions · rules 12

## Progress

Branch `task/text-clean-2` restores `e13c2491` career cuts, partial-read reuse
and extraction of all facts. Existing form, menu and cookie behavior remains,
including known losses. No migration, backfill or deployment.

## Display changes

- Repair stray marks, private-use bullets and known broken punctuation and rupee
  sequences. Preserve script and emoji joiners and literal escaped line breaks.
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

All seven checks passed on `860b48ffe1f2e337762002e4255c131baab6cc28` in
[Actions 53069835623](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53069835623).
Repeated `gh run watch 53069835623 --interval 60 --exit-status` after a connection
error. Verified the commit checks and [store-2 fixtures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53069835623/job/164334493364).
