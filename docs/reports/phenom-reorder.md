# Phenom moving page boundaries

## Progress

- 2026-12-30 · `task/phenom-reorder` from `c0affeb5b5ea273957c9e54a55c6e08059a8ac92`. Tests first. The synthetic list has 305 same-title postings. Check whether a retry that reveals a second moved boundary can recover the last missing ID within the existing budget.
- Tests only at `1e1007496073361ba5bb3baea5d25dafb5139564` failed in [run 52675379601, crawler / other 163016338390](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675379601/job/163016338390). The Remaining tests step reported `TestPhenomMovingBoundaries/second_move_exposes_another_original` at `reorder_test.go:136` with `unique=304 missing=[101] requests=33 truncated=true, want 305 [] 34 false`. The other synthetic cases passed. Pushing the fix on that evidence under D-266.
