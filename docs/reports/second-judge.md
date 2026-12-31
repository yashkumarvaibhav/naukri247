# Second judge

## Progress

Migration 055 and synthetic publication tests on task/second-judge from 88454c3b.
The switch defaults off. Calibration and the fitted table follow separately.

## Actions diagnostics

On 31b273e677491d72b0be090ce3c114052f1f2c59, [crawler 53003235987, store-2 job 164114425382](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53003235987/job/164114425382)
failed the fresh, 003 and 016 migration ledger comparisons at extraction_migrate_test.go
lines 43, 161 and 216. The expected version list ended at 053. TestMatchingLookupUpgrade
and TestCutoverReaders included the new private judge_candidates view when comparing
the 047 view set. Added 055 to the exact list and excluded only the new view from that
historical comparison. TestSecondJudge passed in this run.
