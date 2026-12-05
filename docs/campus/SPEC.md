# Campus placement management v1

| Owner requirement | Requirements |
|---|---|
| One platform with a branded college host beside the jobs site | CP-1–3, CP-34 |
| Platform admin, placement head, office members, coordinators, students and recruiters | CP-4–8, CP-36–38 |
| Office invitation for a placement year | CP-9–13, CP-40–42 |
| Apply only when eligible for the opportunity | CP-16–22, CP-25, CP-44–45 |
| College-defined tiers, profiles, offer types and upgrades | CP-14–15, CP-23–24, CP-43 |
| College-defined exception authority from one student to everyone | CP-17–22, CP-35 |
| Scoped office actions, accountable changes and reports | CP-5–8, CP-26–32, CP-38, CP-46–48 |

2026-12-05 · Product v1 · First release: real IIIT Delhi placement portal at `iiitd.naukri247.tech`. Each college owns its settings. **CORE** applies to every college. **CONFIG** is a setting with a default. **RULE** is expressed in the rule editor. **EXT** is an optional extension. See the [season flow](FLOW.md), [settings and launch items](QUESTIONS.md), [IIIT Delhi configuration](colleges/iiitd.md), [edge cases](EDGE-CASES.md) and [architecture](ARCHITECTURE.md).

## Tenants, access and invitations

**CP-1 · CORE — Tenant boundary.** Resolve the college from its approved host, then check tenant, year and resource scope on every action, query, file and background job. A recruiter chooses an independently approved company/college/drive relationship. College accounts, records, sessions and files are isolated from other colleges and public jobs. Never send student data to Mudit's server.

**CP-2 · CONFIG — Branding.** The head can set college name, logo, cover photo, text alternatives and sign-in-page visibility. Default: approved college name and neutral naukri24x7 visuals until the office chooses its assets. Use keyboard-accessible controls and readable contrast in both themes.

**CP-3 · CORE — Sign-in.** Use one exact Google callback for campus. Redeem a short-lived one-time code tied to the initiating browser, host, realm and invite or membership. Set a host-only session and enforce that binding server-side. Campus roles and sessions never follow users automatically between tenants, jobs, recruiter or platform-admin surfaces. Require exact-origin and CSRF checks on writes, step-up on privileged actions and timely revocation.

**CP-4 · CORE — Platform admin.** Set up or suspend the college, approve the host and appoint or recover the head through a dedicated administrator permission. Show status and operational health. The role alone gives no access to placement records. Log onboarding, appointment, suspension and authorized succession.

**CP-5 · CORE — Delegation.** The head sets the office's permission ceiling. A grantor can grant only effective, explicitly delegable rights within the same or narrower scope, duration and quantitative limits. A member cannot extend their own grant, grant head transfer, or use another role to bypass restrictions. Recheck grants at commit, including in queued work. Revocation invalidates affected dependent grants.

**CP-6 · CONFIG — Office grants.** Default: members have no added access until assigned. The head can scope invitations, imports, verification, editing, freezes, policy approval, exceptions, company intake, scheduling and attendance, shortlist release, offer actions, dashboard views, file access and exports separately. Limit by role, year, track, drive, field and action where applicable.

**CP-7 · CORE — Private operations.** Publish an explicit student or recruiter view per release. Office drafts, notes, proofs, unpublished shortlists, exception reasons and unreleased compensation stay limited to authorized staff. Student access is to own records and permitted opportunities. Privileges apply to reads, counts, files, bulk operations and exports.

**CP-8 · CORE — Student coordinators.** Add a coordinator by email or grant the role to an eligible existing account. Email acceptance binds a year-scoped office assignment to a student principal. Student participation still requires an invited student membership. Remove one coordinator mid-cycle, or dissolve a set or the entire coordinator roster during or after a cycle. Preview affected assignments, revoke rights and hand off unfinished work without changing student membership or removing the history.

### Roles and permission boundaries

| Role | Typical actions | Authority and limits |
|---|---|---|
| Platform admin | Set up college, route host, appoint or replace head | Platform permissions only. No placement-record access by default. |
| Placement head | Set rules and freeze fields, approve companies, delegate roles and exception limits, oversee the season | Tenant scope. Head handoff needs the platform admin path. |
| Office member | Import rosters, verify, edit, run drives, release results and offers, read reports | Only granted actions and scopes. Exception authority has a head-set limit. |
| Student coordinator | Do assigned office work, such as scheduling, attendance or uploading a shortlist | Office chooses rights. Default is logistics. Conflict rules and stage-release privileges apply. Student permissions remain separate. |
| Student | Accept invite, complete profile, manage resumes, apply, check in and view outcomes | Own records and released material. Frozen fields need an office edit or an approved unlock. |
| Recruiter | Submit openings and work with own applicants | What each college and company agree to for an approved relationship. No access in office-only mode. |

**CP-9 · CORE — Invitations.** Issue an expiring, revocable single-use invitation for one verified address, college and placement year. Accepting it starts the student's registration. Full registration requires CP-41 verification. Returning/deferred students need a current invitation. Campus-domain email and Google sign-in alone never enroll a student.

**CP-10 · CONFIG — Cycle and deadlines.** Default new cycle is draft, Asia/Kolkata, with no enrollment or opportunity opening until published. Support graduation cohorts and separate opportunity tracks, date and time per window, and audited deferrals. A date-only deadline means the start of the following day in the cycle timezone, exclusive. Show an explicit date, time and timezone before publishing.

**CP-11 · CONFIG — Roster invitations.** Preview, validate and deduplicate the roster workbook before sending. Default expiry is seven days after dispatch or the registration deadline, whichever is earlier. Capture delivery, bounce, redemption and reissue separately. Retries never create another student or repeat a successful send. Reissue revokes the old token. Invitation deadline and roster membership are independent from email delivery status.

## Profiles, opportunities and policy

**CP-12 · CORE — Student profile.** Collect applicable school and higher-education history, plus basics, summary, employment, projects, skills, awards/achievements, certifications, publications, availability and work preferences from the [existing profile contract](../PROFILE.md) and [jobs spec §6](../SPEC.md#6-profile-milestone-m4). Reuse the field vocabulary, not the public jobs account or profile records. Support 10th, 12th or diploma, UG, PG and additional stages, including equivalent routes. Preserve institution, program, dates, grading basis, and applicable proof and verification status per item. Keep draft content, verified facts and published application snapshots distinguishable.

**CP-13 · CONFIG — Academic and evidence inputs.** The college chooses required education stages, grade scales, programs, branches, credits, active/historical backlogs, category, gap and work-experience fields, evidence requirements and accepted equivalences. Default verifies relevant education, uses source-native grades, asks for proof on office-designated stages, and sends missing required inputs to review. Keep internship and full-time criteria independently configurable.

**CP-14 · CORE — Company directory.** Office-approved college company entries may link to a recruiter account or have no company users. Preserve company identity, aliases and terms history per college. No shared decision, tier or private data follows a company to another tenant.

**CP-15 · CONFIG — Offer types, tiers and levels.** Maintain separate stable values for company tier, job-profile category, profile level, offer type and resulting offer tier. College sets labels and mappings. Company tier, or an approved profile-specific tier, governs who can apply. A resulting offer has its own tier and that tier governs future offer-based eligibility. Default leaves tier and level unclassified until approved and infers no relative rank from names or compensation. Opportunities may inherit a company tier, explicitly use a different tier or be split into distinct profiles. Use fixed currency and pay periods and keep the compensation basis with each version.

**CP-16 · CORE — Opportunity intake.** Recruiter self-service and office entry of a company JD both create a reviewable opportunity with terms, category, level, offer type, criteria, questions, windows and stages. Only authorized college staff release it to students. Version material changes with a preview. Release to eligible students via inbox and email (CP-28/45). Show opportunities with permitted visibility and personalized eligibility to other students when the college allows it.

**CP-17 · CORE — Policy editor.** A guided editor composes typed facts, AND/OR/NOT, comparisons, sets, dates, counters and outcome gates. Draft, validate, preview impacted students and open applications, approve, publish, set an effective time, and roll back as a new version. Store referenced inputs and outcomes. Invalid, conflicting or missing required facts produce needs review and cannot silently allow registration.

**CP-18 · RULE — Eligibility gates.** Express company criteria, academic standing, program/course, college-defined student categories, current credits, backlog counts, current offer state, work experience type/duration, placement track and restrictions. An opportunity may allow internships independently of full-time drives or vice versa. Required eligibility is the intersection of all applicable gates after authorized exceptions. Preserve recorded facts when waiving criteria.

**CP-19 · CORE — Student eligibility checklist.** Show each applicable gate as pass, fail, pending review or waived. Show a cross and text for a failed item. Include required versus actual marks per applicable stage and scale; course, category, backlogs and other restrictions; and CP-44 limits versus usage grouped by category, job-profile level and cycle. Include total cycle attempts. Show safe explanations and next actions without exposing private evidence, confidential compensation or office notes. Recompute on submission against current versions and store the decision. Keep each existing application registered with the facts and policy it was submitted under, including its CGPA snapshot. New applications use the current values. Show impacts of corrections to staff, who decide any follow-up.

**CP-20 · CORE — Exceptions and ceilings.** The head can authorize individual, limited-batch and all-student exceptions. Each grant sets allowed gate types, year/drive scope, approvals, maximum number of distinct students per action and optional cumulative limit, or explicit all-students authority. Validate actual affected population at confirmation, count future entrants only for a permitted all-student scope, and prevent overlapping or split requests from evading a configured cumulative ceiling. Require actor, reason, rule revision, affected scope, start/end, preview and approval. Apply company terms under CP-21.

**CP-21 · CONFIG — Exception policy.** Default: head can approve including all-student changes. Everyone else starts with no exception authority. Head assigns narrower or equal limits explicitly. A company-supplied criterion can be relaxed only as the office and that company agreed; record the agreement or concurrence where required. Default unmatched company terms go to office review. Rules and grants cannot waive tenant boundaries, invite proof, coordinator self-approval restrictions or system integrity.

**CP-22 · CORE — Effective waiver and history.** Apply only approved, active waivers for the matching gate version. Waivers remove specified failures and leave remaining gates intact. Record matching IDs, reason and effective window; use the more specific scope for the student-safe explanation. Reapproval is required when changing scope or referenced rule revision. Revocation changes future decisions and queues existing affected registrations for review.

**CP-23 · CORE — Offer lifecycle.** Track selected, declared, issued, accepted, declined, expired, superseded, withdrawn and reneged as distinct events with effective and recorded timestamps. Record origin (campus, approved external or pre-placement offer), track, type, tier, compensation basis and links to related internship, conversion or prior offers. Verify the candidate, stage and terms before release. Serialize competing offers, revocations, upgrades and registrations per student. Corrections are compensating events and never erase history.

**CP-24 · RULE — Offer transitions.** Set eligibility and offer limits for each held tier/type against proposed tier/type. Specify the counted offer event, attempt event, coexistence limits, upgrade trigger, exact prior-offer revocation and notification. Configure how to decide between offers received on the same day in the cycle timezone (for example, higher tier wins or the student chooses before a fixed deadline), plus PPO/conversion priority, rescission and reinstatement. Default for missing policy is office review rather than auto-approval or automatic revocation. Ordinary admission checks still apply to an allowed transition.

## Drive operation and oversight

**CP-25 · CORE — Application receipt.** Accept one active application per student per opportunity. Recheck eligibility, questionnaire, exact selected resume version and deadline inside the commit. Use server time, idempotency and per-student serialization. Store timestamp, policy and terms versions, answers, snapshot and initial stage. A retry recovers the result. Student withdrawal follows the configured window and does not erase counters already incurred unless an approved policy correction explicitly reverses them.

**CP-26 · CORE — Stage progression.** Support pre-placement talk (PPT), online assessment (OA), interview rounds, selections and offers. Configure stage audience, schedules and decisions. A shortlist import is staged and previewed, with explicit distinctions between shortlisted, not moving forward and unresolved. Release is atomic for the confirmed audience and version. Send communications only after release. Repeat the attendance and result loop until final offers.

**CP-27 · CONFIG — Scheduling.** Default sequence is PPT, OA or test as needed, interview round(s), then final offer. Office can add, skip or reorder stages and set attendance window, location, modality, slots, capacity, clash warnings, reschedule, absence and withdrawal rules per drive. Preserve history and notify affected students.

**CP-28 · CORE — Communications.** Use a durable in-app inbox and a versioned transactional email outbox for invites, openings, releases, and office-approved changes and corrections. Send both shortlist outcomes, and queue control for bounces, retries, duplicate prevention and suppressed audiences. Provide own application receipts and delivery reconciliation. Never include private proof or hidden compensation in notifications.

**CP-29 · CONFIG — Resumes and documents.** A student can build a resume from selected campus profile fields or upload their own. Default up to 200 stored resumes per student, 5 MiB/upload and 250 MiB across the library. Accept PDF resumes and PDF or supported image proofs. Set explicit count, per-file and aggregate quotas. Scan, quarantine, version and permission private files. Application references the submitted version even if the student replaces their library copy. Keep evidence, resumes, letters and exports separate. No public links.

**CP-30 · CORE — Dashboards.** The head and authorized members see registration and verification gaps, unsettled import rows, eligibility and exception activity, company funnel and attendance, offer outcomes by type/tier, open conflicts, delivery health and stage progress. Show cohort and capture date. Count unique students separately from offer events/upgrades, and distinguish total, accepted and withdrawn offers. Limit dashboards and slices by permission.

**CP-31 · CONFIG — Reporting and files.** Default internal dashboard and scoped CSV exports. Choose salary basis, placement/graduate/higher-study definitions, fields, templates and file retention before live activation. Optional NIRF and AICTE-shaped exports require approved mappings. Documents and exports have typed audiences, explicit access permissions and separately configurable retention. Log exports and corrections. In-app and required email are the default communication channels.

**CP-32 · CORE — Audit.** Record tenant, year, actor and active role, action, target, effective and recorded times, version, request ID and authorized before/after values for office edits, policy/permission changes, imports, holds, releases, exceptions, attendance corrections and offer actions. Restrict audit access and mask records where appropriate. Keep raw files, credentials and private proofs out of general logs. Record changes and pending notifications atomically.

**CP-33 · EXT — Institutional adapters.** Later optional college-specific identity adapters, SIS connectors, advanced calendar/slot scheduling, custom domains and report integrations. Default off. Reuse versioned feeds, standard transport and existing boundaries. The spreadsheet paths in v1 work independently.

**CP-34 · CORE — Side-by-side hosting.** Campus uses separate routing, Worker, API, account records and credentials. Preserve the existing jobs hosts, OAuth, crawler policy and releases. Launch IIIT Delhi on separate institute-provided servers before real student intake. See [architecture](ARCHITECTURE.md).

**CP-35 · CORE — Policy independence.** Publish configuration per college and version it per season or applicable scope. An unconfigured policy never borrows another college's defaults or data. Keep compatible versions, snapshots and the college change classification below.

**CP-36 · CONFIG — Company agreements.** Default office-run until the office approves self-service. Record per company and college the modes, actions, scope, student fields, release rights and cutoff-exception terms agreed. A company can work differently with two colleges. A relationship can be revoked instantly without altering another tenant.

**CP-37 · CORE — Recruiter operations.** Recruiters can send separate submissions to multiple approved colleges from one draft. Each college approves independently, with its own rules, terms, audience, applicants and outcomes. Within agreed rights, recruiters can see and move only their own applicants and submit results. Staff can run every step for a company with zero accounts. Attribute office-run actions to the actual office actor and represented company.

**CP-38 · CORE — Coordinator conflicts.** Office chooses coordinator rights and conflict scope. Default recuses a coordinator from staff work on a drive they apply to, have applied to, or declare a conflict in. If they apply after assignment, revoke conflicting access in the application transaction, queue reassignment and review earlier access. Coordinator staff privileges can never be used to approve their own facts, application, eligibility, waiver or outcome, including via bulk operations. Allow ordinary student application and withdrawal. Revocation and dissolution cover open sessions, imports awaiting release and queued work.

**CP-39 · EXT — Later demo.** Off for v1. A future standalone demo may use `iiitd-demo.naukri247.tech`, fictional season data, a role switcher, public demo branding and an optional simulator. It would use separate accounts, storage and mail. Production invitations, Google sign-in and ordinary workflows are the v1 entry points.

**CP-40 · CORE — Workbook import.** Accept bounded Excel workbooks for roster, academic facts and shortlists using templates, dry-run field mapping, normalized stable IDs and row-level errors. Match by college/year and stable roll number or a separately confirmed mapping. Detect mismatched names/email, duplicates and stale preview. Ignore external workbook links, never evaluate formulas, and reject unsupported content. Commit only explicitly accepted rows. Store uploader, digest, mapping, source timestamp and result without names in general logs. Idempotently resume failed imports.

**CP-41 · CONFIG — Completion verification.** Office chooses current education, all education, whole profile, education plus experience, or an explicit field and proof checklist. Default all applicable education. Mark registration fully registered only when configured requirements are verified. Show submitted, pending, correction requested, verified and rejected states. Profile completion advice from the jobs product does not gate campus registration.

**CP-42 · CORE — Freeze and academic reconciliation.** At the published deadline freeze the configured fields under verification. Keep unfrozen projects and other configured sections student-editable. Permit a time-bounded unlock for one student or all, or authorized direct office correction at any time, with full diff and history. CGPA stays frozen for students and only the office can correct it after the deadline. Preserve proofs and previous values. Academic-office Excel may fill blank fields or show student-entered versus official values, then replace after approved review. Verify the new value and show impacts to the office. Existing applications retain the original CGPA and remain registered. New applications use the new CGPA.

**CP-43 · CONFIG — Commitment and visibility.** An internship-only profile may have an office-verified promised PPO tier even before an exact figure is known. Store the commitment basis, date and source, optional compensation value/range, independent offer tier, and visibility. Default show the tier and safe terms, hide unpublished amounts and proofs, and never count a promise as a made offer. Once an actual offer or revised amount arrives, keep the old facts, classify the offer separately and preview affected rules before release.

**CP-44 · RULE — Offer and attempt counters.** Every category, every job-profile level and the whole cycle can set four distinct limits where applicable: maximum qualifying offers held, attempts toward a first offer, attempts toward additional offers, and total attempts (required in the cycle checklist). One attempt records one confirmed application at the configured event and increments each applicable scope once. It is classified as first or additional using the qualifying-offer milestone in that scope at the event time. An offer counts once in each mapped scope at the configured event/state. A combined offer counts once per applicable scope. Default: confirmed application counts as attempt, released/accepted and still-held offer as active offer, previous first-offer milestone stays in the ledger even after a reversal, and any unused limit is shown as unlimited. Record effective scope, rule version and adjustments. Policy changes do not silently reclassify historic events. Show all required and actual counts.

**CP-45 · CONFIG — Questions and opening audience.** Each opportunity can add required/optional short text, choice, number, date or yes/no questions. Default none. Validate and version the form and its responses. Office approves visibility. At opening notify the eligible audience by email and inbox. When a new verification or approved change makes a student eligible before close, notify once for that opening version. Preview changed audiences and protect against repeat or stale notices.

**CP-46 · CORE — Shortlist workbook and correction.** Authorized company staff, office staff or the assigned coordinator can import a shortlist against a stage and version, within the college's agreement. Default requires separate authorized office release. Validate against the eligible or explicitly excepted prior-stage applicant pool, keep wrong or unclear rows pending, and preview both outcomes before sending. When a release or notification is wrong, the office corrects the result and sends a correction by email and in-app to affected students. Preserve the original and corrected versions and update stage access as needed. After the normal preview and confirmation, sending does not require a delay or undo window.

**CP-47 · CORE — QR attendance.** Provide QR check-in for every stage from PPT through final interview. Default stage QR opens the check-in during its attendance window and records one attendance entry per signed-in student and stage with a receipt. The authorized office can mark or unmark any student's stage attendance by hand, including no-phone and proxy cases. Keep who changed what, when and the reason. Proxy attendance is handled by the office.

**CP-48 · CONFIG — Permission and lifecycle defaults.** All configurable product decisions are listed in the [college settings table](QUESTIONS.md). Staff see and publish effective values per cycle/drive before intake or release. Per-college defaults apply until explicitly changed. Scope retirement and resource access never depend on sending a notification.

## Release v1 and later

- **Release v1** runs the real IIIT Delhi season from office setup, invites and verification to eligibility, applications, attendance, offers, outcomes and reports. Confirm live hosting, intake and operational decisions before activation. No beta/demo host is required.
- **Later** may include a separate fictional demo and role switcher, simulator, dedicated demo address, additional institutional integrations, native apps, custom domains and advanced scheduling. Core v1 workflows remain available through ordinary accounts.

## How a college change is classified

| Change | Example | Effect on other colleges |
|---|---|---|
| Configuration only | Verification checklist, freeze scope, recruiter access, deadline or images | None. Change this college's settings. |
| New rule using existing building blocks | Allow an A+ intern-only holder to apply for an A full-time opportunity | None. Preview and publish this college's rule. |
| New generic building block, off by default | Add a verified cohort-placement rate fact | None until a college enables it. Version its contract and supply an adoption path. |
| Change to core behaviour | Change which events guarantee a committed application receipt | Affects every college. Provide compatibility, configuration migration, impact review and rollback. |
