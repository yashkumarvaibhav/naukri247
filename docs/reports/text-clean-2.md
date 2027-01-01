# Stored job text

## Progress

Static review of `ddcfdf536369020cef485016ccd471c4d39b40c1`, Actions run 53065228119, caught a package name collision before a job failure was observed. The new matcher `duty` conflicted with `internal/jobtext/clean_test.go:8`. Renamed it to `dutyStart`.

Branch `task/text-clean-2` from `e13c2491`, rules 12. Tests first in `031c8c9e`,
`12074c11` and `4e3a5813`. Reviewed the 85 original examples as data. No catalog measurements,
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
change the body can prevent repair. Original decision inputs remain unchanged.

Career storage checks each proposed cut. In the four name/email fixtures the
decompressed body is exactly the duties, one newline and the original instruction
below, including all three lines in the third case.

- Attach your résumé / profile / cover letter (.pdf / .odt / max 4MB)
- Upload CV/Resume * Allowed Type(s): .rtf, .pdf
- Select a document<br>
  3 MB limit.<br>
  Allowed types: pdf, odt.
- You may attach only two files (8 MB combined).

The notice, name/email fields, validation messages, Submit and copyright footer go.
Unknown prose can keep the surrounding form. Contacts and deadlines stay. Partial
reads check the added prefix for instructions before reusing the stored suffix.
Skipped reads keep cached bytes. Previously lost instructions need a fresh read.

## Verification

Local work used `gofmt -w` on edited Go files and `git diff --check e13c2491`.
Actions alone ran builds and tests. Invented cases check exact changes, a second
pass, separate sections, composed lists, compression, partial reads and JSONL.
D-266 history for `3455ccca9f155c1f2333affdca19901abd3ce4d8`, run 53048223373,
`crawler / lint` 164264087389, ST1018 at `internal/jobtext/clean_test.go:32:55`.
Escaped literal joiners. Prior run 53048606084 passed on `0e531af4`.

Final code `c533a69ff1c3c438f569ebf3c18695913cc56dcf` passed all seven jobs in
[run 53061948631](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53061948631).
Used `gh run watch 53061948631 --interval 60 --exit-status` (retried after a connection
error) and `gh run view 53061948631 --json headSha,conclusion,jobs`. Verified all six
storage cases and boundary tests in [store-2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53061948631/job/164308824669).

### Follow-up CI evidence

- `9355af29b65041a455881c283986739a05833420`, run 53065257627, samples
  164319677263, `skill_repeated_test.go:69` missed 38, 223 and 256 (444/447).
  Store-2 164319677068 was cancelled after logging two incorrect expectations.
  At `application_limits_test.go:122` the original detector can restart at Email
  after rejecting Name under a checklist. At line 157 Linux is already in duties.
- `ad22525c455c438c90a54a79239a69fa499ccdc7`, run 53065385430, samples
  164320186856, same check missed 223 and 256 (445/447). Restricted application
  directions and consent to line openings. Added a separate uncut checklist.
