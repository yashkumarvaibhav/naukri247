# General Apply links

## Progress

Tests first in c0e94b95. Implementation pushed. Actions verification in progress.

## CI diagnostics

- 21e26c46b23eadbc1cf093a741bb2cc1e62fdee1, web run 52985640044, web / preview job 164055349564.
  The mixed openings assertion at facts.test.ts line 451 counted both aria-label and visible link text.
  Count visible labels independently and assert the accessible label separately.
- Same SHA, API run 52985639955, core job 164055350656. The formatted-source artifact
  wrapped one assertion at MatchingJobsIntegrationTest.java line 164. Applied the CI version
  before the final format gate. Strengthened the benchmark to require every measured link to qualify.
