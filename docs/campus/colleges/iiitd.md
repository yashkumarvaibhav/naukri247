# IIIT Delhi configuration

2026-12-05 · First real v1 tenant · `iiitd.naukri247.tech` · [College settings](../QUESTIONS.md) · [Generic requirements](../SPEC.md)

## Tenant and office

- **CP-1–8, CP-34, CP-38:** platform admin onboards IIIT Delhi and its head. The head assigns the office team. The office adds coordinators by email and can remove one or dissolve the coordinator group during or after a cycle. Coordinators can continue to apply as students when eligible. Use college-approved branding and institute-provided servers before real student intake.
- **CP-9–13, CP-40–42:** office invites the real roster per placement year. Use the applicable education path and proof checklist. The office publishes verification and freeze settings, including an academic-workbook reconciliation path. CGPA is office-only once frozen. A correction governs new applications, with the original CGPA and registration preserved on existing ones.
- **CP-20–22, CP-36–38:** use the authorized office and coordinator permissions, exception ceilings, and company-specific agreements of the active cycle. Enable either recruitment mode by agreement. Report delivery, head recovery and outage ownership before launch.

## Tiers, offer types and PPO commitments

| Tier | Published IIIT Delhi range used for classification |
|---|---|
| B | Below ₹7 lakh annual CTC. |
| A | ₹7 lakh up to ₹12 lakh as in the published procedure. |
| A+ | ₹12.5 lakh annual CTC and above. |

The public wording gives no rule for the interval above ₹12 lakh and below ₹12.5 lakh. In that interval the office assigns the tier explicitly under its approved policy. Store money and pay basis precisely. The procedure includes compensation components such as joining/retention bonus, relocation, one-year stock and allowances. Confirm how the office counts the components for the season. [IIIT Delhi placement procedure](https://www.iiitd.ac.in/placement/procedure) · [2026 batch statistics](https://iiitd.ac.in/placement/stats)

**CP-15, CP-23–24, CP-43.** Offer types are **Intern only**, **FTE only**, and **Intern + FTE**. A summer internship can be a track under Intern only. Tier of the company (or a separately classified profile) governs applications. The resulting offer has its own tier. A firm advertising ₹10–15 lakh may stay A while a student's actual ₹15 lakh offer is A+. Alternatively, the office may publish distinct A and A+ job profiles. No automatic change to the company's category follows an offer.

For an internship-only company, the office can use the promised PPO commitment to assign B, A or A+ even when the amount is unknown or kept private. Show the assigned tier to students. Store the basis and any confidential amount separately, and omit hidden amounts from student pages and messages. A commitment alone does not count as an offer. Classify a real internship or later PPO offer separately, link any conversion to the prior internship, and record a later disclosure/change as a new version. Published placement procedure treats a PPO as an offer and describes campus-offer priority in certain sequences. Encode the operative sequence and trigger as a rule approved by the office.

## Offer upgrade matrix

Rows are **currently held offers**. Columns use the **company or approved job-profile tier** of the new opportunity, with its advertised offer type. “Allow” means the offer gate passes and all other conditions still apply. “Block” means the offer gate fails. A dash is a combination the office still needs to publish. The two confirmed rows are highlighted by their explicit outcomes. This is a registration matrix. The office separately sets how many offers may coexist and at which confirmed event a previous offer is revoked.

| Held offer | B intern | B FTE | B intern + FTE | A intern | A FTE | A intern + FTE | A+ intern | A+ FTE | A+ intern + FTE |
|---|---|---|---|---|---|---|---|---|---|
| B intern only | — | — | — | — | — | — | — | — | — |
| B FTE only | — | — | — | — | — | — | — | — | — |
| B intern + FTE | — | — | — | — | — | — | — | — | — |
| A intern only | — | — | — | — | — | — | — | — | — |
| **A FTE only** | — | — | — | — | — | — | **Allow** | **Allow** | **Allow** |
| A intern + FTE | — | — | — | — | — | — | — | — | — |
| **A+ intern only** | — | — | — | **Block** | **Allow** | **Block** | — | — | — |
| A+ FTE only | — | — | — | — | — | — | — | — | — |
| A+ intern + FTE | — | — | — | — | — | — | — | — | — |

Keep the published principle that a qualifying A+ offer can end further participation, subject to its offer type and approved exceptions. The A+ intern-only example is an explicit case where an A FTE remains possible. The office must publish B paths, remaining combinations, caps, trigger and revocation timing before affected drives open. Resolve offers on the same day per college setting, such as higher tier wins or the student chooses within a set time.

## Counters in the student view

Each opportunity shows the category, job-profile level and cycle counter groups. Internship or tier A may be a category. Level 2 or level 4 may be a job-profile level. The office configures mappings and values; the following numbers are fictional examples only.

| Scope | Offers held / max | First-offer attempts used / allowed | Additional attempts used / allowed | Total attempts used / allowed |
|---|---|---|---|---|
| Category: Internship | 1 / 2 | 2 / 4 | 1 / 3 | No limit configured |
| Job-profile level: 2 | 0 / 1 | 2 / 2 — **✕ limit reached** | 0 / 1 | No limit configured |
| Cycle: example year | 1 / 3 | 3 / 5 | 2 / 4 | 5 / 10 |

The same fictional opportunity could show the following checks. Include a clear next action for failures or missing facts. Historical milestone and counter rules are in CP-44. Actual company criteria and verified season policy supply the real values.

| Check | Required | Recorded | Result |
|---|---|---|---|
| Class X | At least 75% | 81% | Pass |
| Class XII | At least 70% | 78% | Pass |
| UG | At least 65% | 71% | Pass |
| PG | At least 7.0/10 CGPA | 6.8/10 CGPA | **✕ Below minimum** |
| Active backlogs | 0 | 0 | Pass |
| Student category | One of the listed categories | Approved example category | Pass |
| Course | Approved program and branch | Example eligible program | Pass |
| Other restriction | No overlapping confirmed slot | No overlap recorded | Pass |

Sources consulted in C1 on 2026-12-05 through indexed official excerpts. [Placement procedure](https://www.iiitd.ac.in/placement/procedure) · [Placement brochure](https://iiitd.ac.in/sites/default/files/docs/placements/2025/Final%20Placement%20Brochure%202025-26.pdf#page=38) · [Graduating 2026 statistics](https://iiitd.ac.in/placement/stats)
