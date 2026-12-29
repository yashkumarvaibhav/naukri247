# Java ranking cost · 2026-12-29

## Progress

- Started on `task/posting-dates-java-fix` at `d9387efb4d6285f01716f9c38035ca650cadc770`.
  API runs 52561422785 and 52570450587 failed MA-14 at +41 and +52 ms.
- Tests first. Compare the stream and ranked rows to fresh cards with a scalar cosine
  reference. Keep the 20,000-job page clocks and thresholds first. Collect the existing
  judge checks even on a combined miss and then time Java candidate addition separately.
  No production change in this step. Actions results pending.
