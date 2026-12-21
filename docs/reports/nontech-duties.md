# CR-5 and CR-6 duty review

## Progress

2026-12-21 · Traced listing, observed and stored decisions at `1a93aa6`. Capturing
a per-row spot baseline and synthetic diagnostics in the existing crawler Actions job
before editing rules. No live evaluation.

## Decision path

`crawl/run.go` checks `DecidePosting`, then `ClassifyListing` on the space-joined
department and team. Only a final listing drop stops role review. With a description,
worksite checks precede `ClassifyWithBoilerplate`, using refreshed department and
team. `store.classifyStored` decompresses the JD, checks stored geography and calls
the same observed classifier. A drop generates a hold proposal. Changed labels,
including hidden unsure, generate a relabel proposal. Prior evidence is not a veto.
