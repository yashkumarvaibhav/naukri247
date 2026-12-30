# Matching refresh after an empty restore

## Progress

Merged the investigation at 2f1d0869 into 5536aa9d, retaining the candidate
048 intact. Migration 049 is the broad confirmation view. First probe runs
the installed 043 trigger on that candidate. The independent store probes
bound comparison and the repair insert separately. Synthetic Actions data only.
