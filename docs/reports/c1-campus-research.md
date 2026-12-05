# C1 — campus placement research and specification

2026-12-05 · `task/c1-campus-research` · Base `release/c` `5977d8c`

## Progress

- Completed the public-source competitor and policy research, generic specification, campus architecture and sizing, IIIT Delhi configuration, and owner questions.
- Incorporated the owner follow-up. Recruiters and student coordinators are part of the demo. Recruiters can submit directly to multiple independently approved colleges, or the office can run the process for a company without any users. Campus uses a central Google callback with separate host-only sessions. The public jobs surface stays on the apex and www.
- Defined the synthetic end-to-end demo and its acceptance scenarios. Implementation and the approval of live IIIT Delhi policy and access are subsequent work.

## Deliverables

- [Research and source ledger](../campus/RESEARCH.md) covers all four vendors, including EDTEX **Skynet**, the feature matrix, reported issues and Indian placement rule patterns.
- [Architecture](../campus/ARCHITECTURE.md) covers separate Worker routes, API, data and release, central callback, tenancy, rules, files, communications, free/paid/institute hosting and capacity estimates.
- [Generic spec and demo release](../campus/SPEC.md) maps owner requirements to CP-1 through CP-39. The demo covers platform admin, office head, office staff, student coordinator, student and company recruiter.
- [IIIT Delhi configuration](../campus/colleges/iiitd.md) records sourced values, policy examples and unknowns. [Owner questions](../campus/QUESTIONS.md) gives a recommendation and implementation impact for each decision.
- The owner-requirement mapping in the generic spec is the campus traceability entry for this branch. `docs/TRACEABILITY.md` is unchanged because the tracker `a199a23` and Workday `1d610af` both add sections at its exact EOF hunk (`@@ -634,3` relative to `5977d8c`). A campus append would overlap those pending changes.

## What I read and what I could not verify

- Repository context included `AGENTS.md`, `docs/SPEC.md`, `docs/UX-SPEC.md`, `docs/BRAND.md`, `docs/QUESTIONS.md`, `docs/TAXONOMY.md`, `docs/EXTRACTION.md` and `docs/TRACEABILITY.md`. Parent context included `docs/PROJECT.md`, `docs/ARCHITECTURE.md`, `docs/INFRASTRUCTURE.md`, `docs/DECISIONS.md` D-101, `docs/RUNBOOK.md` §7, and the C1 checklist. The parent workspace was read-only for this task.
- Read the tracker report and branch traceability at `a199a23`, including session revocation and delayed responses, and the Workday report and branch traceability at `1d610af` for the existing crawler policy contract. Both commits were available through `git show`.
- Read signed-out vendor product/help pages, app listings/reviews, public institutional documentation and official platform documentation. Direct GET checks used `naukri247-research/0.1 (+https://naukri247.tech/bot; user-initiated via Codex)`, with robots checked first and small per-host scope. Search/provider-indexed content supplemented direct checks and did not expose control over the provider's upstream UA. Direct public checks succeeded for the main vendor pages used and for sampled IIT/NIT/IIIT policy pages. No forms were submitted, and no person was contacted.
- Direct TLS verification failed for the IIIT Delhi origin and its www host. The procedure, statistics and brochure observations are from indexed excerpts of official publications, with evidence limits called out in the college configuration. Capterra denied the direct research GET with 403. Publicly indexed review text was available. The historical Reculta case and security declaration do not establish current institution contract terms.
- Public evidence did not establish all four current institutional tariffs, precise role and audit controls, official AICTE/NIRF templates for the vendors, or independent college complaints for Reculta, Pod.ai and EDTEX. The current signed IIIT Delhi rulebook and exact company, offer-type, timing and exception matrix remain unverified.

## Top five disagreements and risks for owner review

1. **Multi-college recruiter submission needs separate approval and disclosure per destination.** Show the fast shared JD workflow in the demo. Let each office decide which recruiter actions and applicant fields to release. Office-run stays available for companies with zero users.
2. **Coordinator access can become conflicted mid-drive.** Preserve student participation, but revoke delegated drive access when a coordinator applies, protect other students' records and have the office review prior access and reassign tasks.
3. **“Any rule” needs a clear scope and durable approval.** Keep all placement gates waivable, including configured employer criteria. Require named gates, reasons, expiry and audit, with separate approval for all-student changes. Platform tenancy and invitation proof remain authorization boundaries.
4. **IIIT Delhi needs a year-specific transition matrix before a live season.** Public A/A+ policy examples and B upgrade statistics leave gaps in thresholds, event semantics and offer types. Use marked fixture values in the demo and obtain the actual matrix before real registration.
5. **A strong demo and a real season have different operating requirements.** Demonstrate durable receipts and failed-delivery reconciliation with synthetic data. Before live invitations, obtain sufficient daily mail capacity, approved roster/visibility policies and a rehearsed restore. The modelled 1,200 initial emails exceed the documented free day limits.

## Verification and delivery

Reviewed the docs-only diff against `5977d8c`, CP/CQ references and the amended scope. Checked whitespace with `git diff --check 5977d8c..HEAD` and branch contents with `git diff --name-only 5977d8c..HEAD`. No code, workflow, migration, database, test suite, live crawl, Mudit-server operation, or deployment is part of C1. The requested delivery is a push of `refs/heads/task/c1-campus-research` only, with no merge.

## c1-c

- Rewrote the [owner questions](../campus/QUESTIONS.md) with lettered choices, preserved CQ-1–12, and added separate decisions for simulation, academic records, company exceptions, invite expiry and document retention. Added a [one-page overview](../campus/OVERVIEW.md) for the owner and placement head.
- Updated CP-39, the demo release, IIIT Delhi configuration and architecture. The proposed demo host is `iiitd-demo.naukri247.tech`, using current hosting, its own synthetic season and replaceable public branding. The walkthrough switcher uses six fictional accounts. Normal invitations and Google sign-in allow independent office-head use.
- The live campus service goes to separate IIIT Delhi-provided servers before real student intake. The live setup starts empty using the same release and approved configuration. The demo dataset size is a proposal, and the simulator stays optional pending CQ-13.
- Checked the Markdown diff and question IDs. No media was downloaded and no infra, data, sign-in or deployment changes were made.

## c2

- Replaced the demo-first plan with the real IIIT Delhi v1 release. Read the existing profile contract and jobs spec §6 for the biodata and resume model. Added the [15-step season flow](../campus/FLOW.md), [edge cases and remedies](../campus/EDGE-CASES.md), [college settings](../campus/QUESTIONS.md) and [IIIT Delhi offer matrix](../campus/colleges/iiitd.md#offer-upgrade-matrix). CP-1–48 cover the revised product. Demo host, switcher, fixtures and simulator are later.
- Incorporated the later corrections. Existing applications keep their CGPA snapshot and registration. The office sends correction notices by email and in-app without a waiting period. Manual attendance edits have a history. Company/profile tier gates applications, the actual offer carries its own tier, and same-day decisions follow college settings.
- The office still supplies the unspecified offer combinations and active numeric limits. Mail capacity, head-account recovery, and outage contacts remain live-launch decisions. No real student records or personal marks are in the docs.
- Assembled the [print source](../campus/print/index.html) using Pandoc and rendered it with local Google Chrome headless, using the existing brand font assets and their licenses. The 29-page A4 PDF lives outside git at the parent workspace's `docs/campus/naukri24x7-campus-spec-v1.pdf`. Rendered all pages with Poppler and inspected every page, the diagram and key tables. Verified contents page references, footer numbering, internal links, A4 size and embedded fonts. Long settings and remedy tables continue at row boundaries with repeated headers.
- Documentation only. No dependencies installed, tests run, or application/hosting changes made. Reprint from the worktree root with `google-chrome --headless --no-pdf-header-footer --print-to-pdf="$(realpath ../docs/campus)/naukri24x7-campus-spec-v1.pdf" "file://$PWD/docs/campus/print/index.html"`.
