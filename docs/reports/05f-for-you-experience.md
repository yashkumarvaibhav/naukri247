# 05f For you experience controls

## Progress

- Implementation and regression cases are on `task/05f-for-you-experience`, based on
  `669c8c5` above audited Ashby commit `8935ebd`.
- GitHub Actions verification is pending. Email delivery is disabled in the API workflow.

## Behavior

- Profile shows the saved matching total, the calculated full-time total and internship
  time. Edit Experience places the optional override first. Clearing it uses the calculated total.
- For you shows the active years range and its source. **Use profile years** applies the Profile
  range to the working search. The existing save controls persist that choice for a default or
  named search. Explicit null and numeric bounds preserve the meaning of earlier records.
- **Use estimated experience in filters** defaults off. When on, a calibrated suggestion is
  tested for overlap in the absence of employer years. The existing label travels with the
  suggestion. Unknown-experience handling is separate, and employer bounds take precedence over
  the fresher filter. Browsing and digest candidate eligibility share this rule.
- Role fit uses target-role overlap. Confidence in a title classification adds no points.
  Unverified experience withholds Good and Strong bands. The existing numeric weighted score
  remains visible alongside the uncertainty.

## Checks

- `MatchingTest` covers the VP / Senior Principal example, VP, AVP, Director and Head without
  number evidence, role overlap, credible employer evidence, optional estimates and fresher conflicts.
- `MatchingJobsIntegrationTest` covers saved and legacy ranges, digest candidate parity, the
  2-year search against a 5–7 estimate, invalid calibration evidence, employer precedence,
  the 0–1-year regression cases and cursor binding.
- `for-you.spec.ts` exercises the Profile override, range source, estimate option and restore
  on a connected Worker and API, with keyboard interaction and a 360 px layout check.

## Scope

- The experience eligibility cases use synthetic records in the published PostgreSQL
  projection. Extracting missing employer-wide experience from stored postings is tracked
  separately under the senior experience evidence task.
