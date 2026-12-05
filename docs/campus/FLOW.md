# One placement season

2026-12-05 · The first release serves IIIT Delhi. All college settings below refer to the [settings table](QUESTIONS.md). The office publishes its operative choices before the affected steps open.

## Season diagram

```mermaid
flowchart TD
  A["Set up college and office team"] --> B["Upload roster and send invites"]
  B --> C["Students submit profile and proof"]
  C --> D["Verify, freeze and reconcile academic records"]
  D --> E["Approve an opportunity and its eligibility rules"]
  E --> F["Notify eligible students and accept applications"]
  F --> G["Release shortlist or stage outcome"]
  G --> H["Record attendance at the next stage"]
  H --> I{"More stages?"}
  I -- Yes --> G
  I -- No --> J["Confirm offers, upgrades and any reversals"]
  J --> K["Close season and report results"]
```

## 1. Set up the college and team

- **Who and what:** Platform admin sets up the host and invites the placement head. The head assigns office members. Authorized staff invite student coordinators by email and scope their tasks. Coordinators retain student participation when eligible. Office can remove one or dissolve the group mid-cycle or after it.
- **Settings/default:** CS-01/02/03. No extra permissions until granted. Default coordinator duties are limited to assigned logistics. Removing roles does not remove student membership.
- **Notices and record:** Send role invitations and role-change notices. Record approvals, grant scopes, dependency revocations and handoffs.

## 2. Upload the roster and send invitations

- **Who and what:** Office uploads the placement-year Excel roster. Preview good rows, duplicates, missing keys and mismatches. Confirm the accepted rows and send. Student sees the signing-in and registration deadline.
- **Settings/default:** CS-02/07. Match by college, year and roll number. Invitation expires after seven days or at the enrollment deadline, whichever comes first.
- **Notices and record:** Send invite email. Office sees queued, sent, bounced, accepted, expired or revoked. Store upload revision, mapping, actor, deadlines and reissue history.

## 3. Complete registration

- **Who and what:** Student accepts the invitation, fills their academic biodata and campus profile, uploads required evidence and submits. Education supports 10th, 12th or diploma, UG, PG and other applicable stages. Campus profile includes the existing basics, summary, experience, projects, skills, awards, certifications, publications, availability and preferences.
- **Settings/default:** CS-08. Office picks proof by field or stage. A 10th mark sheet and PG applicants' 12th and UG evidence are examples of selectable requirements.
- **Notices and record:** Show submission receipt and missing items in-app. Store each submission version and proof link separately from identity.

## 4. Verify before full registration

- **Who and what:** Staff see the review queue and verify, reject or request corrections on configured items. Students see what is pending and why. Full registration happens only when all required items are verified.
- **Settings/default:** CS-08. Default verify applicable education. Alternatives include current education, whole profile, education plus experience, or named fields.
- **Notices and record:** In-app status/correction notice and required email where configured. Log reviewer, dates, reason, evidence version and resulting registration state.

## 5. Freeze the fields under review

- **Who and what:** At the deadline the portal freezes selected fields. Students see what is locked and can edit unfrozen sections any time. Office can lift the freeze for one student or all, or directly edit any student's details under its permissions. Frozen CGPA remains changeable only by the office.
- **Settings/default:** CS-09. Freeze the verification set. Keep projects and unselected experience fields editable. An approved unlock is scoped and can expire.
- **Notices and record:** Show locked/editable state and applicable reopen deadline. Notify affected students of an unlock or correction. Record field-by-field old/new values, actor, time and reason.

## 6. Reconcile the academic-office workbook

- **Who and what:** Authorized office staff map roll number, name, email, program, CGPA, backlog and completed-credit columns. The preview fills blanks where approved and shows student versus academic-office values side by side. Staff confirm proposed replacements.
- **Settings/default:** CS-10/14. Check grade scale and mapped source. Current official values govern new applications; prior applications keep their CGPA snapshot and stay registered. Office decides whether follow-up is needed.
- **Notices and record:** Notify affected students of confirmed changes under the college's local settings. Record source, import revision, verification and office corrections.

## 7. Set academic and company eligibility

- **Who and what:** Authorized office staff configure and preview rules using program, grades, backlogs, completed credits, work experience and other criteria per track. Staff with delegated authority can grant defined exceptions.
- **Settings/default:** CS-05/06/11. All applicable criteria must pass. One, limited-batch and all-student authority depend on the head's grant. Company-cutoff exceptions follow the specific agreement.
- **Notices and record:** Show student-safe reasons or “needs review.” Keep ruleset revision, exception scope/approval and evaluated facts.

## 8. Set offer policy and upgrades

- **Who and what:** Authorized policy owners select tiers, offer types, number a student may hold per combination, upgrades, and the event that revokes a prior offer. They preview every stated IIIT Delhi scenario and select how to resolve two offers on the same day.
- **Settings/default:** CS-12/13. Use IIIT Delhi's published categories and the [confirmed matrix entries](colleges/iiitd.md#offer-upgrade-matrix). Pending combinations require office review. Same-day policy can choose higher tier or a student's timed choice.
- **Notices and record:** Before publishing show effective policy to students where applicable. Record caps, event triggers, version, approval and simulation results.

## 9. Show the student eligibility checklist

- **Who and what:** Student opens an opportunity and sees offer limits, first-offer attempts and additional-offer attempts for category, level and cycle, plus total cycle attempts. See required versus actual grades per stage and course, student category, backlogs and other restrictions. Failed rows show a cross and text.
- **Settings/default:** CS-11/15. Use college limits and matching definitions. A configured limit without a required input shows needs review. A missing optional limit shows unlimited.
- **Notices and record:** Display reason and next action immediately. Keep the exact rule, counts, grade scales and data revisions used for the application receipt.

## 10. Classify companies, profiles and offers

- **Who and what:** Office assigns the company's tier, may split its profiles, and can use a written or recorded PPO commitment for an internship-only company. Students see the tier. Office classifies each actual offer separately.
- **Settings/default:** CS-16. Use company/profile tier to decide who may apply. Keep any unreleased PPO amount private. A higher actual offer can have a higher tier than the company. A commitment does not count as an offer.
- **Notices and record:** Show approved terms only. Log source, tier assignments, compensation versions, disclosure rights and revised classifications.

## 11. Add an opportunity and questionnaire

- **Who and what:** Approved recruiter submits a job description directly, or the office registers it for the company. An office reviewer checks terms, rules and optional questions and opens the drive. The recruiter can submit separately to other colleges under their rules.
- **Settings/default:** CS-04/17. Office-run until approved for self-service. Questionnaire off by default, with required/optional fields configurable.
- **Notices and record:** Notify recruiter of review outcome where applicable. Log submitter, terms, questions, criteria, time and who released it.

## 12. Notify eligible students

- **Who and what:** When the opportunity opens, the portal evaluates the audience and sends eligible students an email and an in-app notification. Office sees delivery status and can reconcile failures.
- **Settings/default:** CS-11/17/20. Notify once per student and opening version. Newly eligible students can get a notice before close. Recheck eligibility on apply.
- **Notices and record:** Include deadline and opportunity link, with no private proof or hidden amount. Preserve audience, eligibility version, duplicate-prevention key and delivery outcome.

## 13. Choose a resume and apply

- **Who and what:** Student builds or uploads resumes, selects one, answers any questionnaire and submits. A successful application shows the receipt and next step.
- **Settings/default:** CS-18. Default 200 resumes, 5 MiB per file and 250 MiB across the library. Version the submitted resume. Apply before server-side deadline under the verified criteria and current offer/attempt counts.
- **Notices and record:** In-app receipt. Store resume version, answers, time, eligibility and academic snapshot. Repeated clicks recover the original receipt.

## 14. Run stages and confirm offers

- **Who and what:** Company supplies the shortlist. Authorized recruiter, staff member or assigned representative uploads Excel as allowed. Officer previews and releases both outcomes. Students check in by QR at each PPT, assessment and interview stage. Authorized office staff can mark or unmark manually. Repeat the shortlist/attendance loop until final offers. Record each offer, resolve same-day choices and apply any approved upgrade or prior-offer revocation.
- **Settings/default:** CS-03/04/12/13/19/20. Office release by default. Regular preview and send, with correction by email and inbox if staff make a mistake. Host all stage attendance within the published window and preserve manual edits.
- **Notices and record:** Notify each student if shortlisted or not moving forward, with stage details when relevant. On correction, send updated result via both channels. Store audiences, release revisions, attendance edits, offer decisions and any linked reversals.

## 15. Close and report

- **Who and what:** Head and authorized members review the dashboard, unresolved verification, exception and delivery cases, attendance by stage, and distinct students placed versus total offers. Close the season, dissolve coordinator roles when needed and export approved results.
- **Settings/default:** CS-02/03/21. Internal dashboard and CSV. Add college-approved report definitions and formats when supplied.
- **Notices and record:** Publish the closure and any student next steps. Record closing time, reporting snapshot, export actor, and retained role and decision history.
