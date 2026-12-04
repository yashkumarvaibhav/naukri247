# IIIT Delhi campus configuration and rules

2026-12-05 · Draft for placement-office approval · [Generic requirements](../SPEC.md) · [Open decisions](../QUESTIONS.md)

## CONFIG values

| Requirement | IIIT Delhi value and evidence |
|---|---|
| CP-1, CP-2 | Slug `iiitd`, live campus host `iiitd.naukri247.tech`, display name **IIIT Delhi**. For the proposed `iiitd-demo.naukri247.tech` host, use IIIT Delhi's public logo and a campus photo from its public website. Both can be replaced with official files from the office later. |
| CP-6, CP-8, CP-38 | Platform admin onboards the college and appoints the head. Head delegates internal staff rights at or below the head's operational ceiling. Student coordinators are invited students with explicit office assignments and retain student access. Assignment scope, field projection and escalation owner need college approval (CQ-2). |
| CP-9–11 | Office invitations only, per explicit placement year. Actual year labels, roster source, dates, expiry and deferral process are open (CQ-5, CQ-7, CQ-14, CQ-16). |
| CP-13, CP-16 | Use company-submitted JAF/JD, including offer terms and any job-specific criteria. The public procedure supplies distinctions for graduate programs and CGPA. Authoritative roster fields/verification sources and how internship cycles differ are open (CQ-5–6). |
| CP-15 | Company categories **B**, **A**, **A+**. Offer types **Intern only**, **FTE only**, **Intern + FTE**, **Summer intern**. Office must confirm any default category, stable mappings, computation basis/thresholds and policy effects per type (CQ-4). |
| CP-21 | Placement office can relax a rule for one student or for all, with a scoped record and audit. Authorized approvers and when the company must agree remain open (CQ-3, CQ-15). |
| CP-36–37 | Research found office-mediated JAF intake in the public procedure. Both operating modes are supported and must appear in the synthetic demo. Which modes IIIT Delhi permits live, which companies are approved, and what recruiters may see or do remain open (CQ-1). |
| CP-27, CP-29, CP-31 | Actual scheduling templates, evidence/offer documents, notice routing, exports, retention and reporting definitions remain open (CQ-6, CQ-7, CQ-10, CQ-17). |
| CP-39 | The demo uses existing hosting and its own fictional season, student records, companies, drives and files. A walkthrough switcher supplies six fictional accounts. The placement head can accept a normal invitation and explore via Google sign-in as the office head. Keep `iiitd.naukri247.tech` clean for real use. Bring up the live service on separate IIIT Delhi-provided servers well before any real student data arrives. The demo landing view and optional simulator are CQ-9 and CQ-13. |

The role and workflow definitions derive from the owner's requirements and generic spec. Named staff, student identities, exact branding files and company assignments are unspecified.

## RULE entries

| Rule / CP IDs | Condition and outcome | Source and activation decision |
|---|---|---|
| **IIITD-1** · CP-18/19 | Registration requires confirmed year membership and passing all applicable academic, company, placement and other named gates after approved exceptions. | Owner, backed by public Student Eligibility section. Confirm active cycle windows and approved gates in CQ-5. |
| **IIITD-2** · CP-23/24 | A qualifying A+ offer ends ordinary campus placement participation. A valid office waiver may allow explicitly scoped further participation. | Owner and public procedure. Procedure treats final shortlist as an offer, but confirm which types and event boundaries apply in the pilot and what happens to existing registrations (CQ-4, CQ-6). |
| **IIITD-3** · CP-18/24 | An A offer leaves the A+ upgrade path open, subject to the remaining requirements. The published procedure says the previous offer is cancelled when the upgrade occurs. | Owner and public procedure. Confirm exact upgrade trigger, simultaneous offers and office notice event (CQ-4, CQ-6). |
| **IIITD-4** · CP-18/24 | Represent PPO as an offer whose origin is PPO and apply the relevant placement policy. The public procedure says a prior campus offer takes precedence over a later PPO. | Public procedure. Confirm whether this applies to all offer types/tracks and what constitutes receipt or a linked conversion (CQ-4, CQ-6). |
| **IIITD-5** · CP-10/13/18 | Public procedure describes students graduating that academic year, B.Tech CGPA at least 6 and M.Tech at least 6.5, one placement cycle, and possible opt-out with junior-batch participation for entrepreneurship or delayed degree. | Public Student Eligibility section. Confirm the effective year, approved grade verification, other programs and whether/when internship gates diverge (CQ-5). |
| **IIITD-6** · CP-20–22 | Authorized office action can waive a named placement predicate for one student or all students, within an explicit window and year or narrower scope. Re-evaluate on submission and store reason, actor, timing, policy version and audit event. | Owner requirement. Individual versus cohort approval and optional company concurrence in CQ-3. |

### Rule inputs awaiting confirmation

- Public procedure lists an A CTC range from ₹7 lakh to ₹12 lakh and A+ starting at ₹12.5 lakh, using compensation with components. The 2026 statistics include a B category described below ₹7 lakh and 60 B upgrades to A/A+. These are published figures/wording. The remaining interval, exact boundary inclusivity, B transitions, and changes between seasons must be supplied by the office. Historical statistics are evidence for questions, not a rule to activate (CQ-4).
- Public wording gives a final shortlist trigger and says first result can decide where processes run in parallel. Confirm authoritative timestamps, tie-breakers, rejection/reneging, timeouts, reinstatement, termination of existing stages, and type-by-type intern/FTE policy. Do not copy any IIT/NIT thresholds into IIIT Delhi's policies (CQ-4, CQ-6).
- The demo may use clearly marked, fictional policy inputs to exercise all paths. Start the real portal with approved configuration and an empty student store on institute-provided servers (CP-39, CQ-4, CQ-5, CQ-11).

Sources read as indexed public excerpts on 2026-12-05. [Placement procedure and policies](https://www.iiitd.ac.in/placement/procedure) · [2025–26 placement brochure](https://iiitd.ac.in/sites/default/files/docs/placements/2025/Final%20Placement%20Brochure%202025-26.pdf#page=38) · [Graduating 2026 placement statistics, updated 2026-09-25](https://iiitd.ac.in/placement/stats)
