# Matching refresh after an empty restore

## Progress

Merged the investigation at 2f1d0869 into 5536aa9d, retaining the candidate
048 intact. Migration 049 is the broad confirmation view. First probe runs
the installed 043 trigger on that candidate. The independent store probes
bound comparison and the repair insert separately. Synthetic Actions data only.

[Failure in crawler / store 162935894872](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52650980694/job/162935894872)
at df5f7673fd2b2d49fbadee1fb2d25e38430e8cd1. TestMatchingLookupBatches
reported SQLSTATE 57014 at 200 ms on 1, 2, 20 and 400 keys, company rename,
backward confirmation, comparison and the independent delete/refill statement.
Forward confirmation completed in 11.33 ms. All three plans showed a sequential
jobs scan and ID join filters. Ladder RoleRefresh/HiddenTech also failed.

Testing 050 with one correlated lookup per distinct key. CheckMatching now
discourages nested loops locally in the comparison and repair transaction.
