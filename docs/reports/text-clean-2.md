# Stored job text

## Progress

Tests first in `031c8c9e` on `task/text-clean-2` from `e13c2491`. Rules version 12.
Reviewed the 85 supplied public examples as data. No catalog run, backfill or deployment.

## What changes

- **Stored text.** Keep the first copy of each byte-identical line of at least 70 trimmed
  characters and 10 words. Compare before other edits. Remove stray invisible marks,
  preserve script and emoji joiners, render private-use glyphs as leading bullets or
  internal spaces and repair only listed complete punctuation and rupee sequences.
  Leave isolated C1 controls and uncertain encodings alone.
- **Stored text by platform.** On `careerpage`, match whole menu or share controls at
  edges and corroborated form fields at edges or through submit and close.
  On `successfactors`, remove trailing Skill/Other Requirements labels with no value,
  `null` or `NA`. Unknown controls, other job titles and application prose can remain.
- **Fresh reads only.** Restore HTML table cell, definition list and section separators
  when the old renderer matches the whole body and earlier career cuts leave it intact.
  No guessed splits inside words or sentences. Missing or truncated source text needs
  separate reader evidence. The 14 cut-short examples are outside this change.

`plainOf` and extraction retain their input. Only compression uses the display version.
Partial reads check both renderings against the cached suffix. Reused bodies stay cached.
A changed description changes its hash. Future processing of stored text sees the edit.

## Preview and verification

From `crawler/`, run `go run ./cmd/naukri247-clean-text input.jsonl > output.jsonl`
or redirect stdin. Each output line contains title, platform and cleaned text in input
order. This previews only the new stored-text rules. It does not replay board or HTML
processing. Invalid input stops the command with a diagnostic.

Local checks used `gofmt -w` on edited Go files and `git diff --check e13c2491`.
Builds, lint and tests run only in GitHub Actions. Coverage includes exact intermediate
outputs, preservation cases, HTML agreement, gzip reuse, partial reads and JSONL errors.

D-266 evidence for `3455ccca9f155c1f2333affdca19901abd3ce4d8`, run 53048223373,
`crawler / lint` job 164264087389. Staticcheck ST1018 at `internal/jobtext/clean_test.go:32:55`
reported literal Unicode format characters. Escaped the joiners without changing test data.

Final code `0e531af4ff52bf4ddba514c53c4d2011df1a123b` passed all seven jobs in
[run 53048606084](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53048606084).
Verified with `gh run watch 53048606084 --interval 20 --exit-status` and `gh run view 53048606084 --json headSha,conclusion`.
