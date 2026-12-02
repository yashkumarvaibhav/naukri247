# naukri247 — product and UX spec

**Display copy (D-051, 2026-11-05):** the service users see is **naukri24x7**.
All page titles, header/visible copy, privacy copy, email subject/body and authenticator
issuer/label use this name; see BRAND §6. Domain, email addresses and internal identifiers
stay naukri247. Both names are reserved usernames.


_v0.1, 2026-11-02. Owner: Yash. What users see and how it behaves. Technical rules are in `docs/SPEC.md`
(IDs referenced as PR-, SF-, MA-, AU-, TR-); look and feel in `docs/BRAND.md`. Mockups of the main screens:
`docs/design/screens.html` (open in a browser). Principle: **full freedom for users, personalised by default.**_

## 1. Principles

1. The profile describes the person; search preferences describe what they want **today**. They are separate, and
   changing one never silently changes the other.
2. Every ranking is explained: a match % on every card and "Why this job" on every job page.
3. Never a dead end: every error says what happened and what to do next; manual entry is always possible.
4. Calm app, rich homepage: motion lives on the homepage only (BRAND §5).
5. Works on a phone first.

**New-build access revision (user, 2026-11-04):** signed-out visitors see generic landing content
and aggregate counts only. `/jobs` and job details redirect to separate signin, preserving a
validated same-origin intended job/search path. API failure stays calm and fails closed. Complete
signup/username/TOTP and acknowledge the first-signin prompt before entering jobs. Profile Skip
for now leads to authenticated jobs, not an anonymous list. Never include real snapshot sample
cards/metadata in signed-out HTML or embedded data. **D-064 exception:** a shared `/jobs/<id>` with
no session shows only that job's title and company, branding, the footer disclaimer and "Sign in to
see the full job and apply" (returns to that job). No description, location, salary, apply link or
other jobs. Expired, locked and onboarding sessions still go to sign-in and do not see the preview.
The deployed preview is unchanged until a separate release authorization.

**Earlier public preview (2026-11-04, D-040/D-041), superseded for the new build:** U-1/U-2 and basic public job detail use one approved saved
metadata snapshot, without accounts or personalized matching. Keep desktop cards, collapsible mobile filters,
orange controls and the remembered light theme. The user removed the detailed snapshot/crawl/hash panel and the
visible pause-motion control. Preserve both data timestamps internally and reduced-motion support; do not describe
the export time as a fresh source crawl. Later signed-in screens and matching below remain future scope.

## 2. Screens

| ID | Screen | Purpose |
|---|---|---|
| U-0 | Intro (first visit only) | ≤1.2 s branded intro, skippable, never on return visits or with reduced motion |
| U-1 | Home | What naukri247 does; pinned scroll scene "every career page → no duplicates → matched to you"; generic concept deck and aggregate counts; Sign up / Sign in to browse jobs |
| U-2 | Browse jobs (signed in) | Verified session required; filters and no match % in this slice |
| U-3 | Separate sign-in screen | Username/email + password · **Continue with Google** · Sign up · Forgot password. TOTP/recovery challenge after a valid password when enabled. No passwordless email-code login. |
| U-3a | Sign-up credentials (after username) | Full name, email, password, confirm password, consent notice; Back preserves non-secret choices, passwords never enter URLs/cookies |
| U-4 | Signup email verification | 6-digit code, "resend in 0:59", "wrong email?"; success leads to optional TOTP setup, not directly to a full session |
| U-4b | Choose username (first signup step) | Availability/suggestion, rules and "can't be changed later"; then credentials. New Google accounts also require username before ordinary access. |
| U-5 | Optional two-step setup after verification | QR + key, confirm code, 10 recovery codes (download/copy, confirm saved); **Skip for now**. Completion/skip signs in automatically. |
| U-5a | First-sign-in profile prompt | **Complete your profile for personalized job matching**; includes automatic sign-in after signup, working Skip for now to authenticated jobs, acknowledgement persisted |
| U-6 | Forgot password | Email → code → new password (two-step code too if enabled) |
| U-7 | Build profile — start | "Upload resume" or "Start from scratch" (in the profile rail, §3a) |
| U-8 | Resume parse review | Draft profile with found / empty sections rendered as structured entries (§3a), edit everything, confirm |
| U-9 | Profile editor | Rail · editor · live preview (§3a); sections from SPEC PR-1, add/edit/reorder items, exhaustive skills picker, labelled profile links |
| U-10 | Your search (summary) | "We'll show you jobs that …" lines with Edit; Save as default; See jobs |
| U-11 | Job list | Bands (Strong 80%+ / Good 60–79% / Possible 40–59% / Show more), cards with match %, filter bar; infinite scroll in pages of ~20, band headers appear while scrolling, "New jobs — refresh" pill instead of reshuffling (SPEC MA-6/MA-7) |
| U-12 | Filters drawer | **Field** (Software & IT / Chips & Electronics) then sub-domain chips (multi-select); all other SF-4 filters; "Save as default"; "Also update my profile" (unticked by default) |
| U-13 | Job page | Details, match %, Why this job, Apply (external), Save / Hide / Not interested / Applied |
| U-14 | Tracker | Applications by status (list on phone, board on desktop); closed-job notes |
| U-15 | Tracker entry | Status timeline, referral, notes, next step, resume version |
| U-16 | Account & security | Email, linked Google, set/change password, username (shown, can't change), two-step, recovery codes, sessions, delete account |
| U-17 | Offline/cached banner | "Showing your list from 3 hours ago — we'll refresh when we're back" |

## 3. Profile flow (PR-1…PR-5)

Account entry order (user, 2026-11-04 / D-044): username → full name/email/password/confirmation →
email OTP → optional TOTP → automatic sign-in → first-sign-in profile prompt. Existing users have a
separate username/email + password screen with Google as an alternative. Google supplies verified identity;
new Google users choose username without a redundant local password or email OTP. This supersedes the old
combined signup/signin screen. The account slice may deliver the prompt and Skip for now before the full
profile editor/parser; it must not pretend to have parsed or saved a completed profile.

1. U-7: two big choices. Upload accepts PDF/DOCX up to 2 MB (drag and drop or picker).
2. U-8: parsed sections appear as cards marked **Found**, **Check this** (low confidence) or **Empty**; skills appear
   as chips (matched to the skill dictionary) with "Add more skills". Nothing is saved until **Looks good — save
   profile**.
3. U-9: the full editor; projects have a tech-stack chip input; skills have groups and optional level/years.
4. Work preferences step asks: job types (full-time, internship, contract, part-time), work modes, preferred
   locations, open to relocate, expected salary/stipend.
5. When complete enough (PR-5) → U-10.

## 3a. Profile editor (D-056, D-057, 2026-11-06; reached at `/profile?edit=1`)

The address `/profile` is the saved view in §3b. This section is the editor opened by `/profile?edit=1`,
by onboarding **Build profile**, by account **Edit profile**, and by **Edit profile** on the saved view.
Saving from the direct editor stays in the editor. Saving from the saved view or the Jobs panel returns
to the saved view. **Cancel** discards the draft (confirming when it is dirty) and returns to the saved view.
If Save has already been sent, Cancel leaves that save running (UX-SPEC §3b).

**Layout (like the jobs page).** Full app container width (`min(1680px, 100% − 48px)`), no narrow centred
column. Title "Build your profile" with the save state on the right. **Save profile** and **Cancel** sit
together; the page also keeps **Browse jobs**. From 1024 px three columns:
- **Left rail (sticky):** completion % with a bar and a 4-item checklist (name/headline/city; education,
  experience or a project; at least 5 skills; work preferences — the same rule as the API's `computed`,
  updated live from the draft), the section nav (with a small count or ✓ per section), and the resume box:
  **Upload resume**, **Start from scratch**, "PDF or Word (.docx), up to 2 MB", private copies with Delete.
- **Centre:** resume status/errors and the review (when importing), then the editor for the selected section
  and Save / Browse jobs with the status message next to Save.
- **Right panel (sticky, scrolls on its own):** the full profile **preview**, updated live from the unsaved
  draft: name, headline, city · email · phone, labelled links; then Summary, Education (institute bold,
  degree · branch, dates "Aug 2023 – Jun 2027 (expected)", grade, coursework), Experience (company bold,
  role · type, dates · location · work mode, tech chips, bullets), Projects (title bold, one-liner,
  role · team · dates, links, stack chips, bullets), Skills (chips by group, level/years), Achievements,
  Certifications, Publications, Availability and Work preferences. An empty section is one quiet
  "+ Add …" line that opens that section.
Under 1024 px the page stacks: title, a compact rail (completion, a horizontally scrolling section bar,
resume buttons), an **Edit / Preview** toggle, then the editor or the preview. 360 px fits without
horizontal scroll; both themes.

**Resume review (U-8).** Same per-section cards, status chips (Found / Check this / Empty), per-section
Keep mine / Use resume / Add resume items for existing profiles and the explicit "Looks good — save profile"
— but each card shows the same structured entry rendering as the preview (no "·"-joined run-on text).
Empty cards say "Nothing found." The summary line is computed in the website from the section states
(§6 "Partial parse"); the API's message text is not used. Nothing is saved before confirmation.
Since the 04d-a parser, a file without headings puts its text into Summary as "Check this — unclassified
text", so it shows "We filled 1 of 8 sections. …" with Summary marked Check this; the "couldn't find clear
sections" line appears only when every section state is Empty.

**Profile links (basics).** Rows of *label picker + URL + Remove*. Default rows **LinkedIn, GitHub,
Portfolio** are always offered; rows without a URL are never saved. "+ Add link" adds a row (max 10 in
total) whose label is picked from LinkedIn, GitHub, Portfolio, LeetCode, Codeforces, Code360, Kaggle,
HackerRank, CodeChef, Stack Overflow, Medium, Behance, Dribbble or **Other** (custom label, ≤ 80
characters). Pasting a URL into a row without a chosen label suggests the label from the host
(e.g. `leetcode.com` → LeetCode, `naukri.com/code360` → Code360). Only http(s) links the API accepts;
a bare `github.com/x` becomes `https://github.com/x` on leaving the field; anything else shows "Use a full
link that starts with https://" and blocks saving with "Check your profile links: …". The preview shows
each label as a link opening in a new tab (`rel="noopener noreferrer"`).

**Loading.** The direct editor sends its frame (title, rail, nav, preview panel with placeholders and a
small "Loading your profile…" status) so it paints at once. The browser then makes one parallel wave:
`/api/auth/me`, `/api/profile`, `/api/profile/catalog` (kept in memory for retries) and
`/api/profile/resume`. Opening the editor from the saved view paints "Loading the editor…" immediately
and fetches the catalog and resume copies only then. If the session is gone the page shows "Sign in to
open your profile"; if the API can't be reached, "Your profile is taking a break" with Try again.

**Session re-checks.** Window focus / tab visible triggers a **silent** `/api/auth/me` check at most once
per 60 s, never hiding or re-drawing the page (a click on Upload resume after returning from the file
picker always works). The page is scrubbed only when the check says the session ended (401/403) or
changed (different session); a sign-out in another tab (BroadcastChannel) scrubs instantly. If the server
can't be reached, a quiet notice says "We can't reach our servers right now. Your draft is still here."
with **Check again**; the draft stays visible.

**Copy.** "resume" everywhere users read it (no accents, D-057). No filler lines (e.g. no "Save a little at
a time…", "No AI is used", "Completion is advisory…", "Personalized matching is coming separately").

## 3b. Saved profile view and Jobs panel (D-075)

**Page.** `/profile` leads with the saved profile, in a column about 920 px wide. The server paints a compact
identity header ("Profile", "Your profile", "Loading your profile…") and a short skeleton immediately. The
client then requests only `/api/auth/me` and `/api/profile`. When both succeed it shows the name (or "Your
profile"), the headline or "Add a headline that describes what you do.", city · email · phone, labelled
links, a primary **Edit profile** button, "Saved ✓ · Version N" or "Not saved yet", and the completion
percent. The profile is private, so that hint does not say an employer can see it. Only sections that have
something saved are drawn. On a wide screen the narrative sections (summary, education, experience,
projects) are one stack and the supporting ones (skills, achievements, certifications, publications,
availability, preferences) are another. Those stacks start at the same top edge. Below 860 px, and in the
Jobs panel, they stay in that document order in one column. The empty-sections card spans the full width
under both stacks. An account that has only its name and contact email gets one card: "Nothing else is saved
yet.", the sentence "Edit your profile to add experience, projects, skills and what you're looking for.",
and **Add the missing sections**. A profile that already has some sections gets one card, "Some sections
are still empty", naming the empty ones, and **Add the empty sections**. Role ids still read sensibly
before the catalog has loaded.

**Panel.** On a signed-in Jobs page, **Profile** (`href="/profile"`) opens that same view in a side panel.
An ordinary click is intercepted; modified clicks and no-JavaScript use the link. The panel has **Close**,
**Edit profile** (disabled until the saved profile arrives) and **Open full page**. It sits under the
header and is about 440 px wide; at 720 px and below it fills the screen. The page behind it does not
scroll while the panel is open. The identity type is smaller than on the page. From the moment it opens, including while
"Loading your profile…" is showing, the dialog's accessible name is "Your profile"; after the profile
loads, the name is the person's name. Closing or Escape returns focus to Profile and does not change the
jobs URL, filters or scroll position. **Cancel** returns focus to the toolbar **Edit profile** button.
While editing, the panel uses the same editor, one section at a time, and hides the live preview. The
section list stays one compact row, **Resume and progress** is a closed disclosure (completion and resume
upload), and the fields start on the first screen. **Save profile** and **Cancel** stay pinned to the
bottom of the panel. The full-page editor keeps its rail, upload and preview. **Open full page** goes to
`/profile`, or `/profile?edit=1` while editing.

**Leaving.** Close, Escape, Cancel, Open full page, other links and leaving the editor URL use the existing
unsaved-changes confirmation. Dismissing it keeps the draft. If a save is already in flight, those actions
do not ask to discard and do not close or navigate: the draft stays, the status says "Saving…", and the
action line says "Still saving your profile. It stays here until that finishes." If a resume is still
being read, the same actions stay put and say "Still reading your resume. It stays here until that
finishes." They do not say the profile is saving. When the save succeeds,
the saved view appears. A held profile request shows the loading line at once. A failed load shows "Your
profile is taking a break" and **Try again**. Sign-out, expiry and an account switch clear the draft,
copies and catalog from memory; the panel then says "Sign in to open your profile". Nothing personal is
stored in the URL or in browser storage. Repeating Profile does not add another panel or another set of
listeners.

## 4. "Your search" summary (SF-2) — copy

> **We'll show you jobs that:**
> · are **Backend / Full-stack** roles — Edit
> · fit **0–2 years** of experience (fresher-friendly included) — Edit
> · are **Full-time or Internship** — Edit
> · are in **Bengaluru, Hyderabad, Delhi NCR** or **remote in India** — Edit
> · use skills like **Python, Go, PostgreSQL, React** — Edit
> · were posted in the **last 7 days** — Edit
>
> [See matching jobs]   [Save as my default search]
>
> _Changing these doesn't change your profile._

## 5. Job card (U-11) and job page (U-13)

Card: match % badge (colour by band), title, company, **up to 3 sub-domain tags** (e.g. AI/ML · Full stack), location(s) or "Location not stated", work mode, job type,
experience range, salary if stated, posted "2 days ago", fresher-friendly tag, Save/Hide icons.
Job page adds a **Key facts** box with every extracted field that has a value (`docs/EXTRACTION.md` §5, with a
"from the description" hint for less certain values), Why this job (matched skills ✓, missing skills, experience fit, location fit), full description,
"Also posted on" sources, a **"Report incorrect info"** link, Apply button (opens the company page in a new tab) and Applied button.

**03b-lite (D-068, 2026-11-06) — what ships now.** The list keeps today's layout (filters rail, cards, Previous /
Next of 20, "Showing 1–20 of N"), reads live jobs newest first, and its lede reads "Live jobs from company career
sites, newest first. Personal matching and saved searches are coming later." Filters add **Job type: Any type /
Full-time / Internship** (radio, auto-applies like Field). Cards show a job-type badge (accent outline) before the
field chips when the type is stated; nothing when it isn't. The job page adds a **Job type** row (`Not stated` when
unknown) and an **About the job** section: the description as plain-text paragraphs (never HTML), with "The rest of
the description is on the company site." when cut at 20,000 characters, or "This posting has no description here.
The company site has the details." when empty. No match %, bands or full Key facts box yet.
**03f (D-077).** The private detail shows employer experience in the stated unit, including months and open
bounds. An ambiguous legacy 0–1 year range shows "Experience not stated". A suggestion requires no employer
number and no ambiguous legacy range. The card and hard years filter use the existing year buckets. Annual pay
is labelled "a year" and monthly pay is labelled "a month". CTC or fixed pay is named. A stipend is its own row,
"a month". A foreign range is shown in
its own currency with "Not converted to INR" and is not an India salary. Missing pay says "Pay not stated".
The suggestion's visible text is exactly "Naukri24x7 suggested", with a left border so it is not only a colour
change. It is not on the card and not in the hard years filter. The saved-list fallback and the signed-out
title/company preview do not show pay or the suggestion.
When live jobs can't be read, the saved list keeps its old lede ("Explore the saved jobs. …") under the notice below.

**Signed-in panel (D-052).** Choosing a job keeps the list mounted and opens that job beside it from 960px up, and as a full-screen sheet below that. The detail shows "Loading this job" at once, with a **Close** control and a compact skeleton, including on the phone sheet. The results, filters and selection stay where they are while the detail is read. A newer choice cancels the previous read, and an older reply cannot replace the newer job. If that read fails in an ordinary way, the detail says "This job didn't load. Try again." and Try again repeats it. A closed job says "This job isn't open any more, or the link is out of date." with Back to results and no Try again. A rate limit says "You're searching very quickly. Please wait a minute, then try again." and Try again repeats the fragment. The page does not load a second time for those results. A redirect to sign-in still leaves the page.

The detail toolbar is four icon controls, each with its own name: Hide results (Show results once the list is collapsed), Share, Open job in new tab, and Back to results. Below 960px Hide results is not shown. The job title is the heading and the company sits under it. Apply is a compact primary button beside that pair from 960px up, and on the next line on a phone. Its name is still "Apply on the company site (opens in a new tab)". The description is the same plain text and scrolls in its own area; the toolbar and heading stay put. Inside the panel, About the job is a 16px heading, and a long title, company or description wraps instead of widening the page.

The address keeps the list filters in `from`. That return path is the one jobs-list context: valid filters and the page stay, any other parameter is omitted, a repeated parameter is dropped, and any other path becomes `/jobs`. Close and Escape remove the job from the current address with `replaceState` and return to that list. Browser Back and Forward step through job selections and list changes. A job shown without a list navigates to the list instead of leaving an empty page. Escape and Back to results return focus to the opened job. On a phone, opening the sheet focuses it and Tab stays inside until it closes. A saved job keeps the dated "saved list, updated X ago" notice on the detail, including when the list beside it is live.

Share opens a small menu anchored to the Share button. The rows are quiet text rows, not outlined buttons, and each one has an icon beside its label. Copy link is first, then Phone share sheet where the browser supports it, then WhatsApp, LinkedIn, X, Facebook, Telegram and Email. Copy, Email and the device share sheet use utility icons. The five social rows use the Simple Icons glyphs (CC0-1.0, https://github.com/simple-icons/simple-icons), inlined from this origin; those names and logos belong to their owners. The menu stays inside the viewport on a phone. Escape closes the menu and returns to Share. A click outside closes it too. Copy still says "Link copied", or shows the address to copy by hand. Every shared link is the canonical site URL `/jobs/<id>` on the public origin, without filters, `layout`, the employer apply link or account state. A shared link with no session shows title and company only (D-064), and so does Open job in new tab when signed out. Signing in from that link opens this panel for the same job. Signing in from a standalone tab, including after an expired session, returns to `/jobs/<id>?layout=job` and keeps a valid list context. The shared address itself never includes `layout`. A supported list context keeps the filters, page and close path. An invalid or overlong context keeps the job and returns the panel to `/jobs`.

Top-bar Previous and Next move through the current results page. The position reads **N of M**, and
**j** and **k** move forward and back while focus is in the detail. The selected card is highlighted and
brought into view. The job shell immediately uses the selected card's title, company, location and years.
The description skeleton gives way to the full detail while the heading holds its position. Signed-in
pages may read two job fragments concurrently in advance, up to eight per rolling minute. Neighbors
start after the detail mounts, and hover or focus starts after 100 ms. Navigation cancels outstanding
speculation, except for a read the user just selected. A 429 pauses prefetch for the retry period.
Completed fragments stay in the current tab's memory for up to a minute. Responses are private and
sent with `no-store`.

Filters and list paging use the same server-rendered results in place, with a **Loading jobs** skeleton
and shareable URLs. Without JavaScript, the links and **Show jobs** form still work. If the new list
doesn't include the open job, its detail offers **Keep open** and **Close job**. Signing out in another
tab clears the workspace and returns to sign-in.

Open job in new tab opens `/jobs/<id>?layout=job` in a new tab. That page is the standalone detail: no results list and no divider. Back to results still uses the list context. The shared URL does not include `layout`.

Hide results, from 960px, collapses the results and filters without removing them. The selected card, the query, the results scroll position and the divider width all remain, and Show results puts them back. If the list was scrolled, Show results, Share and Back to results stay fully visible under the sticky header, and the description still scrolls inside the detail. The control is a button, so Enter and Space operate it, and focus stays on it.

The header theme control changes the theme on the current page immediately. The open job, the scroll position and the address stay. The choice is saved with the existing same-origin theme form, and that save does not wait for an account lookup. Clicks are saved in order, so a slow earlier click cannot overwrite a later one. If the save does not succeed, the page says "This theme couldn't be saved. It will reset when you leave this page." With script off, the form still posts and the next page comes back in the chosen theme.

Filters and paging still load a new document and stay in history. The page shows "Loading jobs" as soon as Show jobs, a filter change, Clear, Previous or Next is used. For a signed-in list, the session check and the list read overlap, and the cards or the saved list are written only after the session and profile checks succeed. A signed-out visit still does not read the private list.

**Desktop resize (D-071).** From 960px a visible divider sits between the list and the detail. It is a vertical separator named "Resize job detail". Dragging it left widens the detail and dragging it right narrows the detail. Left and Right arrows do the same while it is focused, and its value follows the detail's width. The detail stays at least 280px and the list keeps the filters and a card. The description scrolls inside the detail at the default width and after a resize, including at the top and bottom of that scroll, without moving the results or the page. Hide results removes the divider from view and keeps its width for Show results. Below 960px the detail remains a full-screen sheet with its own scroll and no divider. A job shown without a list has no divider. At 959 the sheet has no divider and no Hide results; at 960 both are back.

## 6. Messages (exact copy; keep the tone)

| Case | Message |
|---|---|
| Resume wrong type | "We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand." |
| Resume too big | "That file is over 2 MB. Try exporting a smaller PDF, or fill your profile by hand." |
| Password-protected PDF | "This PDF is password-protected, so we can't read it. Upload an unlocked copy or fill your profile by hand." |
| Scanned / image-only | "This looks like a scanned image — there's no text we can read. Upload a PDF exported from Word/Docs/LaTeX, or fill your profile by hand." |
| Couldn't find sections | "We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts." |
| Partial parse | "We filled 5 of 8 sections. 3 sections are marked Empty and need your help." (singular: "1 section is marked Empty and needs your help."; none empty: "We filled all 8 sections. Check each one before saving."; all empty: the "Couldn't find sections" message). Computed in the website from section states. |
| Code sent | "If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes." |
| Wrong code | "That code doesn't match. You have 3 tries left." |
| Username taken | "That username is taken. Try `yash.vaibhav2` or another one." |
| Code expired | "This code has expired. We've sent you a new one." |
| Password sign-in failed | "That username/email and password don't match. Try again, or reset your password." |
| Password confirmation mismatch | "Those passwords don't match. Please enter them again." |
| First-sign-in profile prompt | "Complete your profile for personalized job matching" |
| Google email not verified | "Your Google account's email isn't verified, so we can't use it. Continue with email instead." |
| Too many tries | "Too many tries. Please wait 2 minutes before trying again." |
| Step-up needed | "To change this, enter the code we just emailed you (or your authenticator code if two-step is on)." |
| No jobs for filters | "No jobs match all of these filters right now. Try widening the experience range or adding remote jobs." + buttons |
| Backend down | "We can't reach our servers right now. You're seeing your list from 3 hours ago." |
| Live jobs unreadable, saved list shown (03b-lite) | "We can't reach our servers right now. You're seeing the saved list, updated 2 days ago." (minutes / hours / days from the snapshot time) |
| Type filter in the saved list | "The saved list doesn't have job types, so that filter is paused until live jobs are back." |
| Unknown job type in the URL | "That job type isn't in this list. Showing all job types." |
| Job gone (live) | Title "Job not found" — "This job isn't open any more, or the link is out of date." + Browse jobs |
| Job not in the saved list while live jobs are unreadable | Title "Job unavailable right now" — "We can't reach our servers right now, and this job isn't in the saved list. Try again in a moment." + Browse jobs |
| Shared job link, signed out (D-064) | Title and company only, then "Sign in to see the full job and apply" (returns to that job). No description, location, salary or apply link. |
| Shared job link missing or closed | Title "Job not found" — "This job isn't open any more, or the link is out of date." No job fields. |
| Shared job link unreadable | Title "Job unavailable right now" — "We can't reach our servers right now. Try again in a moment." No saved job. |
| Job detail still loading in the panel | "Loading this job" |
| Job detail failed in the panel | "This job didn't load. Try again." + Try again |
| Closed job in the panel | "This job isn't open any more, or the link is out of date." No Try again. |
| Rate limit in the panel | "You're searching very quickly. Please wait a minute, then try again." + Try again |
| Jobs list navigating | "Loading jobs" |
| Theme could not be saved | "This theme couldn't be saved. It will reset when you leave this page." |
| Search rate limit | Title "Too many searches" — "You're searching very quickly. Please wait a minute, then try again." |
| Tracked job closed | "This job closed on 12 Mar 2027. We'll keep this record until 12 Sep 2027." |

Password inputs (user refinement, 2026-11-04): signin, signup password/confirmation and reset
new password/confirmation each have a 44px local eye button. Default masked on every load;
Show/Hide labels and pressed state are accessible. Each toggles independently, keeps the typed
value/focus/caret and supports mouse/keyboard without submitting or persisting visibility.

## 7. Accessibility and motion

WCAG 2.2 AA contrast on the warm dark palette; focus rings in accent glow; all actions keyboard reachable;
`prefers-reduced-motion`; no motion on app pages beyond small fades. The current preview has no visible
"Pause motion" switch, as requested by the user on 2026-11-04 (D-041).
