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

## Rules version 4

The old general JD fallback could keep three distinct signals even when the work
was commercial or procedural. The contrary-work list missed outreach paired with
partner list or funnel management. A bare engineer title also bypassed the generic
contrary check. CRM record maintenance could look like technical delivery.
Case design and configuration had no positive systems rule, so the non-tech
department decision survived. Listing already deferred the disputed analyst title.

For ambiguous roles, use responsibilities (or unheaded role text) after employer
boilerplate removal. Require partner context, prospecting and tracking together,
or corrective work plus a quality procedure or process compliance. Preserve
engineering, board design, implementation and analytics evidence. Treat routine
record keeping as insufficient, leaving a negative department in force where
present. Generic tools or named platforms alone no longer reach the distinct
signal threshold. Explicit case type configuration with lifecycle design or
data object configuration, and enterprise system implementation, establish
`it_systems` without requiring a vendor name.

Version 4 invalidates list ETag reuse until a complete apply. An unchanged,
detail-only source may still reuse its stored body and labels. This change does
not refresh all stored descriptions or apply preview decisions.
