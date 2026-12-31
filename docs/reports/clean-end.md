# Career description edges

## Progress

Implemented on `task/clean-end` from `19ef7368`. Synthetic tests came first. The
external measurement and cut review are complete. Check the crawler (task)
workflow on the branch tip for the exact CI result. No deployment or backfill.

## Placement and effects

* The reader, admission, decision log, `toStore`, extraction and list signatures
  keep the input. The board sets an internal career flag. The only call is in
  `Store.materialize` before gzip on a fresh body. This is later than the
  store's source and duplicate lookup, including the incoming text comparison
  in `catalog.findDup`. No code here can reject a row or change an apply link.
* For an existing source with otherwise identical input, the new SHA-256 of
  the plain description changes the content hash. The ordinary update writes
  the body and updates the modification time. Subsequent identical observations
  are stable. The edit supplies no new identity, first-seen date, posting day,
  reopening event or closing day. Existing source date selection and closing
  validation still apply. Attaching a duplicate only fills an empty description.
* Current skill IDs come from the original extraction details. Even the
  fallback dictionary sees the original body. Typed facts and rule-based score
  inputs stay the same for this edit. Migration 039 clears a stale vector
  transactionally. Matching gets zero semantic adjustment without a current
  vector. Re-embedding the shorter text can change the semantic score.
* Reused descriptions and skipped details wait for a fresh read. A later
  re-extraction or similarity comparison against stored text sees the shorter
  body. The partial JSON date review still requires exact stored text and hash
  agreement and can decline a raw/cleaned mismatch. No date rules changed.

## External measurement

Used only the supplied dev.jsonl, with the benchmark and output outside Git.
Copied clean_end.go changing only the package to main, then ran
`go build -p 2 -o bench main.go cleaner.go signals.go` and
`./bench < dev > out` with dev pointing to that file. Go 1.27.5 linux/amd64.
Decoded once and timed five complete in-memory passes, excluding I/O, signal
counts and review. Mean **50.985 µs per text** against a 1 ms budget.

| Measure | Before | After |
|---|---:|---:|
| Texts | 2,184 | 2,184 |
| Unicode characters including whitespace | 4,600,770 | 4,527,302 |
| Suspected form blocks (texts containing them) | 501 (382) | 316 (233) |
| Suspected footer blocks (texts containing them) | 274 (237) | 201 (181) |

230 changed across 61 employers, one leading cut and 229 trailing cuts.
73,468 characters removed. Every output was a substring of its input, the
shortest changed body was 303 characters and a second pass changed zero.
Read the removed blocks grouped by identical whitespace-normalized wording
and checked the adjacent retained text for each changed record, including
the additional cuts after refinement. No lost job fact spotted in that review.

The separate counter scans the entire text including middle blocks. It flags
name, upload, attachment, submission, validation and captcha cues or two
short contact/form labels within three nonblank lines. Footer cues include
copyright, newsletter, cookies, contact, policy and navigation labels,
testimonials, FAQs and download links. For each category a gap greater than
six nonblank line positions between hits starts another block. These are
proxies. They can count a legitimate label or split a long form and miss
unusual wording. They do not measure recall on unseen employers.

## Limits and checks

Keep document checklists, isolated location or experience labels, job-specific
email/subject/walk-in directions, forms before further content or another job,
and ambiguous company prose or benefits in quotes and FAQs. Shared text alone
never qualifies. Unknown languages, mixed lines, incomplete menus, unsupported
widgets and tiny remainders are deliberately conservative. In particular some
forms precede equal-opportunity text or posting dates and some cuts leave
earlier fields. The quote and FAQ rules require narrow, complete structures.

Local checks used the external program, a Python comparison of its output
against the sample, gofmt on edited Go files and `git diff --check`. Only
GitHub Actions runs the repository tests, lint and builds. The storage tests
cover hashes, skill evidence, cached and other-platform bodies. The synthetic
edge cases exercise both directions, near misses and short results. No live
source, server, database or held-out sample was used for the measurements.
