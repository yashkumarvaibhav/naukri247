# Last small fixes · 2027-01-02

## Progress

- Admin fix ready for Actions. Lock now omitted JSON, ignored HTTP 415 and navigated even on network failure. Only HTTP 200 now navigates. API checks unchanged.
- Reviewed admin writes, accounts, account settings and header sign-out. No other missing JSON header. Inline verification, follow-up approval submission, undo and ending other sessions now surface network failures. Partial session failures no longer get a success toast.
- Connected admin-dashboard.spec.ts uses the existing owner unlock, simulates 415 and connection failure, then closes through the API and replays the old cookie to check revocation. Local check ran `git diff --check`. Builds and browser tests run in Actions only.
- Added a connected HTTP 204 case to enforce exactly 200 and a JSON header assertion. The final push includes this test so all three path-filtered suites check the same revision.

## Posting days

Five single curl requests with the requested bot identity, including both robots files. Synopsys job 105003917776 showed 12/23/2026 twice while JSON-LD datePosted and gtm_firstindex said December 24. No clock was involved. Optum 104953424480 returned 404 and 100343446864 had a Date posted label. The live Optum extract did not capture the label value. Used the supplied mismatch and saved Optum markup. Local evidence-radancy/cargill/07.html also showed December 1 against December 2.

Only enterprise Radancy for Synopsys, Optum and Cargill now uses the explicit US job-date label (radancy.jobDate). Missing, invalid or conflicting dates use the existing schema path. A signature change for these hosts queues fresh details without a global rules bump. Existing source and canonical comparisons keep earlier days. No production writes.

Reviewed the shared ResolveDate India-day conversion, schema conflict checks and store fallback. Reader paths reviewed include Ashby, BambooHR, Breezy, career pages, Eightfold, Freshteam, Greenhouse, JSON-LD (including the separate Radancy and Paradox paths), Keka, Kula, Lever, Oracle, Phenom, Recruitee, RippleHire, SmartRecruiters, SuccessFactors, Teamtailor, Workable, Workday and Zoho Recruit. No other reader had evidence for this change.

Actions tests TestRadancyShownDay and TestRadancyShownDayFallback cover the observed mismatch, UTC, India and Pacific offset midnight boundaries, cache refresh and fallback. TestRadancyRereadCorrectsOnlyEarlier checks the source, canonical and search rows across three reads. Local check ran `git diff --check`.
