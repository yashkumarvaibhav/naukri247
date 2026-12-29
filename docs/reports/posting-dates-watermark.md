# Ordinary ranking watermark

## Progress

2026-12-30 · [52602840336](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52602840336)
at `132e9544e9cc2c75441e36510b3d364e73273f53`, artifact 18180481622.
Only the new scan-count assertion failed (2 instead of 1, 381 tests).
Ordinary medians 3105.5 and 3313.5 ms. Added the full-input window,
a clock-only snapshot query and checks for missing publication keys,
executed plans and mixed allocation. Reused the formatter wrap from
18178532832. Awaiting implementation run.

2026-12-30 · Started at `9e4387e2134385fb1e128a92e908cf069ca9bb05`
on `task/posting-dates-watermark`. Tests first for the duplicate matching read,
the full visible high ID, tracker exclusions, cap and lookahead, empty catalogue,
empty selection and a committed arrival after the database snapshot.
Keep the original clocks and limits from the [transfer report](posting-dates-transfer.md).
