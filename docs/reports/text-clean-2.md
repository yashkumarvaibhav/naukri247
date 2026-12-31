# Stored job text

## Progress

Branch `task/text-clean-2` from `e13c2491`, rules 12. Tests first in `031c8c9e` and
`12074c11`. Reviewed the 85 original examples as data. No catalog measurements,
backfill, live requests or deployment. The 14 cut-short examples remain out of scope.

## Stored text and limits

From `crawler/`, use `go run ./cmd/naukri247-clean-text input.jsonl > output.jsonl`.
Input can also come from stdin. Each output row carries title, platform and cleaned
text in order. This previews the new plain-text rules only.

- Restore listed complete punctuation and rupee sequences, private-use bullets and
  clear escaped paragraph/list breaks. Leave uncertain encodings, mixed escapes,
  joiners used by scripts or emoji, and soft hyphens within words alone.
- Compare adjacent blocks after character cleanup, ignoring blank separators,
  outer whitespace and a leading bullet. Keep one copy including its heading.
  Require a line of at least 65 characters and five words. Keep short facts,
  separated copies under independent headings and blocks over 128 nonblank lines.
- Match whole career-page controls at edges and submit/close forms inside text.
  Retain upload limits, portfolio instructions and contacts. Unknown validation,
  prose, job titles and incomplete forms can remain. Remove only trailing empty
  SuccessFactors Skill/Other Requirements labels and literal null or NA values.
- Stored text cannot prove a missing HTML boundary. Running words, including
  `ExperienceBachelor`, stay intact without structural evidence.

## Fresh reads and limits

Render structural tags such as table cells and definition lists for display only.
Require the original rendering to match the body or a unique complete line range.
Lever renders each list fragment before assembly. Preserve appended fields.
Missing markup, ambiguous fragments, inline styling and earlier career cuts that
change the body can prevent repair. Recognized constraints veto the earlier
whole-tail cleaner, so more surrounding furniture can remain. Skipped reads
reuse cached text. Extraction, decisions and duplicate lookup keep original inputs.
A changed compressed description has a new hash.

## Verification

Local work used `gofmt -w` on edited Go files and `git diff --check e13c2491`.
Actions alone ran builds and tests. Invented cases check exact changes, a second
pass, separate sections, composed lists, compression, partial reads and JSONL.
D-266 history for `3455ccca9f155c1f2333affdca19901abd3ce4d8`, run 53048223373,
`crawler / lint` 164264087389, ST1018 at `internal/jobtext/clean_test.go:32:55`.
Escaped literal joiners. Prior run 53048606084 passed on `0e531af4`.

Final code `c834aab125923acf1762f6166359bf49970d5de4` passed all seven jobs in
[run 53053474181](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53053474181).
Used `gh run watch 53053474181 --interval 60 --exit-status` (retried after a connection
error) and `gh run view 53053474181 --json headSha,conclusion,jobs` to verify.
