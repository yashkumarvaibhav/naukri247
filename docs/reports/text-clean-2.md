# Stored job text

## Progress

Branch `task/text-clean-2` from `e13c2491`, rules 12. Tests first in `031c8c9e`,
`12074c11` and `4e3a5813`. Reviewed the 85 original examples as data. No catalog measurements,
backfill, live requests or deployment. The 14 cut-short examples remain out of scope.

Resumed from `a0c2b7bd`. Added storage tests first in `88022122` and
`38849e42`. The reported 316 form regressions and three lost consent notices
are background counts. This follow-up used invented pages only and did not
read or recount the catalog.

## Stored text and limits

From `crawler/`, use `go run ./cmd/naukri247-clean-text input.jsonl > output.jsonl`.
Input can also come from stdin. Each output row carries title, platform and cleaned
text in order. This previews the new plain-text rules only. Its bounded form
scanner works on previously stored text. Use the storage tests below to check
the original career-page cuts, which need the full posting.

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

Career storage uses the `e13c2491` boundaries. A condition or an unfamiliar
label no longer vetoes a cut. From each accepted range, collect file and answer
conditions, application instructions, contacts, deadlines and applicant agreements
in source order. Append each once below the body, skipping exact matches already
present after trimming surrounding spaces. Count before deduplication. More than
12 qualifying lines leave that range intact. A label sharing a line with a
condition stays on that line. The storage path skips the preview's second form
scan so it cannot override a rejected cut.

In `TestCareerCutAtStorage` a form containing ten labels, a file limit, share
controls, a second job title and a cookie notice leaves only the limit after the
duties. A separate fixture checks the order of answer, portal, email, closing
date and consent lines. `TestCareerRetainedLines` checks both edges and the
second pass. A leading cut ends at Submit, so text following it stays in the body.
The original checks for job evidence, long prose and incomplete boundaries still
apply. Unrecognized wording within a cut can be lost. No missing text is inferred.

In `TestCareerStoredSkills`, Linux and Python remain in coverage while a
Microsoft Word upload format and a Java email subject add no skills. Skill
section parsing skips identified application lines before tokenization. The
legacy career dictionary path also skips them. Other extraction inputs, rules
version 12 and the schema are unchanged.

In the four name/email fixtures the
decompressed body is exactly the duties, one newline and the original instruction
below, including all three lines in the third case.

- Attach your résumé / profile / cover letter (.pdf / .odt / max 4MB)
- Upload CV/Resume * Allowed Type(s): .rtf, .pdf
- Select a document<br>
  3 MB limit.<br>
  Allowed types: pdf, odt.
- You may attach only two files (8 MB combined).

The notice, name/email fields, validation messages, Submit and copyright footer go.
Partial reads check the added prefix for instructions before reusing the stored suffix.
Skipped reads keep cached bytes. Previously lost instructions need a fresh read.

## Verification

Local work used `gofmt -w` on edited Go files and `git diff --check e13c2491`.
Actions alone ran builds and tests. Invented cases check exact changes, a second
pass, separate sections, composed lists, compression, partial reads and JSONL.
D-266 history for `3455ccca9f155c1f2333affdca19901abd3ce4d8`, run 53048223373,
`crawler / lint` 164264087389, ST1018 at `internal/jobtext/clean_test.go:32:55`.
Escaped literal joiners. Prior run 53048606084 passed on `0e531af4`.

Earlier code `c533a69ff1c3c438f569ebf3c18695913cc56dcf` passed all seven jobs in
[run 53061948631](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53061948631).
Used `gh run watch 53061948631 --interval 60 --exit-status` (retried after a connection
error) and `gh run view 53061948631 --json headSha,conclusion,jobs`. Verified all six
storage cases and boundary tests in [store-2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53061948631/job/164308824669).

### Follow-up CI evidence

Static review of `ddcfdf536369020cef485016ccd471c4d39b40c1`, Actions run 53065228119, caught a package name collision before a job failure was observed. The new matcher `duty` conflicted with `internal/jobtext/clean_test.go:8`. Renamed it to `dutyStart`.

- `9355af29b65041a455881c283986739a05833420`, run 53065257627, samples
  164319677263, `skill_repeated_test.go:69` missed 38, 223 and 256 (444/447).
  Store-2 164319677068 was cancelled after logging two incorrect expectations.
  At `application_limits_test.go:122` the original detector can restart at Email
  after rejecting Name under a checklist. At line 157 Linux is already in duties.
- `ad22525c455c438c90a54a79239a69fa499ccdc7`, run 53065385430, samples
  164320186856, same check missed 223 and 256 (445/447). Restricted application
  directions and consent to line openings. Added a separate uncut checklist.
- `094281f14fb103543a3d6554ece71ea9dafd66d6`, run 53065675863, samples
  164321102732 and other 164321103037, `skill_repeated_test.go:69` still
  missed 223 and 256 (445/447). Both store jobs passed. Applying knowledge
  is not consent. A document format in a work description lacks an upload cue.
  Added `TestApplicationContext` and narrowed both patterns.

### Final verification

Code `cb1cbe532b0132a9c5fa444497debc8e2af7d923` passed all seven checks in
[run 53067200643](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53067200643)
including build, lint, crawl, other, samples and both store jobs.
[Store-2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53067200643/job/164325983500)
passed the six storage and prefix tests listed in traceability.
[Samples](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53067200643/job/164325983496)
retained 447/447 reviewed positives with 181 negative references.

Used `gh run watch 53067200643 --interval 60 --exit-status`,
`gh run view 53067200643 --json headSha,conclusion,jobs` and `gh api` for the
commit check runs and job logs. Local checks were formatting and
`git diff --check e13c2491`. The final follow-up commit changes this report only.
