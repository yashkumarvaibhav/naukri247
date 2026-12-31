# Career description edges

## Progress

### F1 and F2 follow-up from `e29d0658`

Tests first. A standalone notice needs notice wording and a button, either
after sentence punctuation or on a separate line. Scan up to eight lines
at the start or within the last ten nonblank lines. Stop at unfamiliar
lines. Only an explicit control boundary can override the half-length
prefix guard. The existing distinctive footer rules continue independently.
Application sentences now stop a form cut, including a proposed leading
cut. This can retain fields alongside useful prose. File extensions alone
do not count as sentence endings.

Repeated the external procedure below on Go 1.27.3 linux/amd64 using
the same split and unchanged signal counter for both revisions.
Each cell compares baseline → revised, with input counts in parentheses.

| Measure | Development | Reserved |
|---|---:|---:|
| Employers / texts | 340 / 1,493 | 169 / 691 |
| Form signals (212 / 170) | 58 → 63 | 47 → 47 |
| Footer signals (139 / 98) | 46 → 46 | 46 → 46 |
| Either (268 / 191) | 89 → 94 | 56 → 56 |
| Raw cleared | 179 → 174 / 268 (66.8% → 64.9%) | 135 → 135 / 191 (70.7%) |
| Prior manual exclusions, held fixed | 30 → 30 | 39 → 39 |
| Adjusted cleared | 179 → 174 / 238 (75.2% → 73.1%) | 135 → 135 / 152 (88.8%) |
| Changed texts / employers | 280 / 104 → 278 / 102 | 208 / 54 → 208 / 54 |
| Characters removed | 142,089 → 138,592 | 61,572 → 61,572 |
| Shortest changed result | 199 → 199 | 230 → 230 |
| Mean µs/text, five passes | 433.649 → 510.098 | 449.346 → 471.808 |
| Detected emails lost / second-pass changes | 0 / 0 → 0 / 0 | 0 / 0 → 0 / 0 |

Compared every output verbatim. Zero new cuts to read. Each of the six
changed development outputs contained its entire prior output. Reviewed
the restored cues. Five newly flagged forms include file submission
directions, and one already flagged text retains a matching explanation.
No extra exclusions taken. Reserved outputs are byte-identical. This
sample shows no additional notice removals. Synthetic cases exercise F1.
The separate unseen set was not measured. Timing is a mean, not a
worst-case bound. Unfamiliar wording and interrupted notices can remain.

### Earlier rounds

Revised on `task/clean-end` from `0c8025fb`. Tests preceded the implementation.
The existing storage call and all four original tests stay. The current branch
tip's crawler (task) workflow is the CI record. No deployment or backfill.

## Boundary rule

Scan forward for a form start. Check up to six following nonblank lines for
corroborating fields and recognize common inline combinations. An upload
control can also be corroborated by file limits, validation or submission UI.
A directly preceding form introduction can go with it. Distinctive cookie,
consent, newsletter, copyright and menu markers work independently. A new
label or unrecognized widget at the end need not be enumerated.

Keep contacts from the tail and stop a proposed cut at evidence of another
job, duties, pay, dates, skills, company notes, sustained prose or bullets.
A later independent start can still qualify. Only a narrow, field-only block
with both submit and close controls can be removed before protected text.
Leading menus and popups require a separate retained body. Preserve small
remainders by returning the original below 100 characters or 12 words.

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

Before re-reading the supplied dev.jsonl, sort distinct unmodified company
strings by SHA-256 of UTF-8 bytes, ascending. Reserve the first floor(509/3)
companies, preserving file order within both parts. No employer crosses the
split. This is an internal check on a previously supplied sample. The owner's
separate 243 employers were unavailable.

The unchanged signal expressions from the first report count name, upload,
attachment, submission, validation and captcha cues or pairs of short form
labels within three nonblank lines. Footer cues include copyright, newsletter,
cookies, contact, policy, navigation, testimonials, FAQ and download labels.
Inspect the whole text. Count a text once in the union, even with both
categories. A clean result has no signal anywhere. The detector is independent
of the cleaner. It can miss unusual wording and flag legitimate contact labels.

| Final pass | Development | Reserved |
|---|---:|---:|
| Employers / texts | 340 / 1,493 | 169 / 691 |
| Texts with form signals before → after | 212 → 58 | 170 → 47 |
| Texts with footer signals before → after | 139 → 46 | 98 → 46 |
| Texts with either before → after | 268 → 89 | 191 → 56 |
| Cleared, raw | 179/268 (66.8%) | 135/191 (70.7%) |
| Retained forms with later evidence, manually identified | 30 | 39 |
| Cleared after those exclusions | 179/238 (75.2%) | 135/152 (88.8%) |
| Changed texts / affected employers | 280 / 104 | 208 / 54 |
| Unicode characters removed, including whitespace | 142,089 | 61,572 |
| Shortest changed result, characters | 199 | 230 |
| Mean per text | 312.420 µs | 351.303 µs |

The original version cleared 64/268 on development. The first reserved pass
at `d39eea33` cleared **76/191** before further changes. It missed the goal.
After examining residuals, added tests and refined controls with file-size
hints, menu groups, contact and job safeguards. The 88.8% result is a
recheck on those same employers. It exceeds the adjusted target but is
not an independent generalization estimate. Neither raw rate reaches 80%.

Exclusions are a conservative manual count of residuals, separate from
automatic hits. On the reserved side 35 forms preceded equal-opportunity
material, two preceded posting dates and two preceded additional role or
workplace information. The development count includes later requirements,
screening facts, other roles, applicant notices and company or benefit notes.
No exclusion for unexplained leftovers or contact labels alone.

Reviewed over 150 cuts starting with the longest removals, reading boundary
context and grouping identical removals. Early proposals crossed a compact job card or job titles
after a leading button or copyright. Restricted those starts and added
regressions. Also kept explicit choices between a CV and a profile. The final output preserved all detected email addresses and
a second pass changed zero texts in either part.

## Reproduction and limits

Outside the repository, run `python3 split.py` as described above. Copy
clean_end.go with only its package declaration changed to main. Run
`go build -p 2 -o bench main.go cleaner.go signals.go`, then
`./bench < work > work.out` and `./bench < check > check.out`. Go 1.27.5
linux/amd64. Five in-memory passes exclude JSON, counting and review.
Used Python for sorted cut review, residual checks and aggregate comparisons.
Local repository checks were gofmt and `git diff --check`. Only Actions
runs repository builds, lint and tests.

The old field and hint inventory is gone. New evidence and contact checks
increase the size of the production file from 269 to 340 lines. Synthetic
tests increase from 119 to 273 lines. No original test removed.
The main remaining risks are unusual single-line forms, mixed navigation
and company copy, incomplete forms with later job text, and unrecognized
language or contact formats. Real contact labels can still trigger the
counter. No public pages, database or other workspace data were queried.
