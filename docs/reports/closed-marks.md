# Closed marks

## Progress

All seven [Actions checks](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53068527105) passed on
`4b598356cb613b9dfb7ade037314b573b2c98fdd`. All 14 supplied cases and two controls
kept both jobs visible and preserved the neighboring deadline. Tests landed first at `106c2e1c` on `task/closed-marks`. Rules version 12, no migration.
Synthetic Actions fixtures only. No live data or release. Zoho reader unchanged from `7e3f523d`.

## What changed

- Match only the whole vacancy statuses in SPEC CR-9. Bare “Closed” must follow a place or job
  type in the uninterrupted card header. Any “Open” in the block vetoes that short status.
  A separate “Position closed” element counts before a
  navigation link. An unsplit footer or another job’s status does not.
- Only the explicit PRF sentence and minor variants restrict assignment. Names,
  groups and assignment numbers alone create no exclusion or retry record.
- EX-30 accepts eight direct labels in the job block. Shared forms can carry
  separate job deadlines. Structured validity still wins. Ignore a label if the preceding
  nonempty line or trailing date context identifies another subject, such as a
  referral programme, training batch or event registration.
- Keep the source ID and partial successes. Rotate hidden reads through the
  existing queue, capped per domain at 4 of 40 career requests or 30 of 300
  enterprise requests. Failed probes stay private. Complete inline jobs with
  Apply and full JSON rows can reopen immediately without a detail request.
  Intentionally, unlisted wording may leave some closed jobs visible.

## Actions evidence

The 41st link reopened on run two. All first 40 had another turn over ten runs.
The sibling kept its November 30 deadline over November 18 in the detail.
Reproduce by pushing crawler changes. Ran `gh run watch 53068527105 --interval 60 --exit-status`
and `git diff --check e13c2491`. Earlier failures are recorded at `7e3f523d`.

- 08f7393d225ced1548b726c4138684cc0dbbbb37 · 53060545094 · other 164304219129
  · closing_test.go:61 accepted “Applications close 12/12/26”, :101 hid Riya Sen,
  reader_test.go:1078 borrowed a neighboring status.
- 07e2b1d49aaa88486270e7231ac8b00073d74623 · 53061598912 · crawl 164307766880
  · closed.go:12 redeclared vacancyText from stories.go:16. Renamed helper.
- 5e5456cce6da9b781e6e5166783cd0493137e8d2 · 53062311915 · other 164310016895
  · adjacent_test.go:154 unstable link evidence, reader_test.go:1105 missed
  “Location: Delhi” before Closed. Preserved card lines and recognized field labels.
- 106c2e1cf8154834412e7108a82a1c2bdc137ee6 · 53066666024 · crawl 164324222105
  · closed_marks_test.go:65 failed all 16 new cases. Six status cases kept one
  of two jobs. Ten date cases failed the deadline checks.
