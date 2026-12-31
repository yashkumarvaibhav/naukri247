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
4. Calm app, rich homepage. Scroll scenes live on the homepage. App controls use brief feedback (BRAND §5).
5. Works on a phone first.

**New-build access revision (user, 2026-11-04):** signed-out visitors see generic landing content
and aggregate counts. The public Coverage page also shows tracked companies and hiring systems (§9).
`/jobs` and job details redirect to separate signin, preserving a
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
| U-1 | Home | Landing v2 (D-173): hero with 3D ring of example roles, live counts and status, product window, pinned Collect → Merge → Match → Apply scene, feature demos, orange band, role carousel, questions; Sign up / Sign in |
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
| U-10 | Your search | **Edit search** opens a collapsed-by-default editor with per-line Edit, Save as my default, Reset to my profile and Saved searches |
| U-11 | Job list | Bands (Strong 80%+ / Good 60–79% / Possible 40–59% / Show more), match % cards, filter chips and Best match / Newest switch in For you, infinite scroll in pages of ~20, and "New jobs — refresh" when new jobs arrive (SPEC MA-6/MA-7) |
| U-12 | Filters rail | Field, multi-select target roles and the supported SF-4 controls. Apply filters updates the For you results. Profile edits have their own editor. |
| U-13 | Job page | Details, match %, Why this job, Apply (external), Save / Hide / Not interested / Applied |
| U-14 | Tracker | Applications by status (list on phone, board on desktop); closed-job notes |
| U-15 | Tracker entry | Status timeline, referral, notes, next step, resume version |
| U-16 | Account settings | Read-only email and username, linked Google, password, two-step, recovery codes, sessions and account deletion |
| U-17 | Offline/cached banner | "Showing your list from 3 hours ago — we'll refresh when we're back" |
| U-18 | Crawler policy | Public `/bot` linked from the footer in both themes |
| U-19 | Coverage | Public `/coverage` with collection policy, catalog totals and a searchable company directory |
| U-20 | Owner dashboard (superseded for `/admin` by `docs/ADMIN-UX.md`, 2026-12-10) | Unlisted `/admin`: KPI totals, a 30-day IST signup chart and boards by hiring system. Ordinary accounts see no metrics |
| U-21 | Terms of Use and sign-up consent | Public `/terms`, the consent checkbox on the details and Google username steps, and a one-time accept screen for existing accounts (D-174) |
| U-22 | Job alerts from a mail | Public `/alerts/off`, reached from an alert mail: alerts off without signing in, and on again |

### U-1 public home (landing v2, D-173, 2026-12-12)

Reference: `docs/design/landing-v2/index.html`, the owner-approved mock (`sizes.html` shows it at phone, tablet,
laptop and wide sizes). Build its design in the Worker. The mock's markup and script are a visual reference, not
production code: rewrite it for our CSP nonce, our self-hosted fonts, our data and both themes. It replaces the 22d
page (role-group, collection and experience scenes, the one-listing focal story).

Sections, in order:

1. **Header.** Wordmark; in-page links How it works, Features, Roles, Questions; Coverage; Sign in; Sign up pill; the
   existing theme control. At 880 px and below: wordmark, Sign up and a menu button that opens a sheet with the links,
   Sign in, Coverage and the theme control.
2. **Hero (centred).** H1 "Tech jobs, straight from the source." on two lines (44–72 px); the lede; **Get my matches**
   (`/signup`) and **See how it works** (`#how`); then the catalog status line (rules below). Behind it a canvas field
   of 3D points with pointer parallax and a soft orange glow. Below it a 3D ring of 18 authored example role cards
   (role, city, years, one tag, "via <hiring system>", no company names) that rotates slowly, spins on drag or swipe
   with inertia, slows on hover and highlights the front card; then "Example roles. Sign in to see today’s openings."
3. **Numbers and sources.** Open jobs and companies from the aggregate (D-069), counted up on first view, and the
   authored "3 checks a day" (Coverage says about three). Then "Read straight from the hiring systems employers already
   use." over a marquee of the hiring systems with active boards (from the coverage aggregate when available, else the
   authored list in the mock). It pauses on hover.
4. **Product window, "Your list, ranked. With reasons."** An HTML rendering of the For you screen: authored example
   profile line ("Example profile · Firmware · C++ · 2 years"), example cards that use descriptors instead of company
   names, match rings and MA-3 bands, a detail pane that follows the clicked card. Scrolling tilts it from 3D into
   place; on desktop it runs off the right edge. Below 760 px of window width the pane hides (container query).
5. **How it works (`#how`).** Collect → Merge → Match → Apply on one stage: sources, two copies of a role merging into
   one listing ("1 listing · 2 sources"), the listing rising to #1 in For you with its reason, the employer apply.
   Wider than 900 px with enough height: pinned and scroll-driven, step titles jump to their phase. 900 px and below,
   or short viewports: the stage plays on its own while visible and the steps are tappable. Reduced motion: static at
   the Match state with all step text shown.
6. **Features (`#features`).** Six cards: Freshers (a working switch that filters a short example list), Years
   that overlap (a two-thumb range against an employer’s 4–7 that says whether it matches), Résumé in, profile out,
   Track every application (Saved → Applied → Interview → Offer), Strong matches by email (opt-in daily digest) and
   Straight to the employer. Pointer glare on all cards and a small 3D tilt on the non-interactive ones.
7. **Standout band (`--peach`).** "Software, and chips." with Software & IT and Electronics (ECE) and a CSS 3D chip
   that rotates, follows the pointer and carries a moving sheen. Its button goes to `/signup`.
8. **Roles (`#roles`).** A draggable, snapping carousel of 12 role searches linking to `/jobs?q=<term>` (signed-out
   visitors reach sign-in with the return path). Previous/Next buttons and arrow keys. Card art is inline SVG until the
   owner’s images (`role-*.webp`, same-origin, see `docs/design/landing-v2/GEMINI-IMAGES.md`) are added.
9. **Questions (`#faq`).** Six `details` items from the mock, opening with an animated height where supported.
10. **Final call to action and footer.** "Your next role is already posted." with Get my matches and Sign in; footer
    links (Jobs, Coverage, Crawler policy, Privacy, Terms) with the D-060 disclaimer, and a giant wordmark lit by the
    pointer.

**Data and privacy (unchanged).** Signed-out HTML and embedded data carry no real listings or account fields (D-045);
every example card is authored. Counts and catalog status come from the approved aggregate path. The status line keeps
its states: “Live · scanning employers” while a catalog-writing crawl holds a valid lease; otherwise “Last catalog
activity … ago” from the newest qualifying activity; an older API without activity fields says “Updated X ago” and
never “Live”; known fields with unknown times say “Catalog activity is temporarily unavailable”; a saved snapshot shows
its dated sentence. The open page polls and replaces the sentence and counts. The page never shows an error.

**Motion and performance.** The server HTML holds the hero text, actions, counts and every section’s copy, so a visit
with JavaScript off reads the whole page with static scenes. Animation code starts after first paint. The canvas, ring
and chip pause off-screen and in hidden tabs. `prefers-reduced-motion`: no auto-rotation, drifting points, marquee or
pinning, and reveals are instant. Homepage LCP stays under 2.5 s on a mid-range phone. No new runtime dependency: the
effects are CSS 3D, canvas 2D and small scripts.

**Light theme.** Every section uses the BRAND §2 light tokens. Orange text and links use `--accent` (`#9a3412` in
light); orange fills stay `--control` `#ff7438` with `#101012` labels. Showcase surfaces (ring cards, product window,
stage, feature demos, carousel art) use `--surface`/`--surface-2` with `--line` borders and lighter shadows; the
points use `--muted` plus orange. The orange band and the 3D chip look the same in both themes. The U-0 intro stays
dark.

### Account screens look (U-3…U-6, D-173, 2026-12-12)

Reference: `docs/design/landing-v2/auth.html`. Its hash views show each state: `#signin`, `#signin-error`,
`#signin-2fa`, `#forgot`, `#reset-code`, `#reset-password`, `#signup`, `#google`, `#details`, `#code`, `#twostep`,
`#recovery`, `#done`. This is a restyle: the routes, step order (D-044), §6 copy, validation, rate limits, sessions,
TOTP and Google handling stay exactly as built.

- **Layout.** Wider than 960 px: a split screen. Left, a rounded panel with the wordmark, a tilted, slowly scrolling
  wall of authored example cards (role, city · years, a match band; no company names) and, at the foot, one line plus
  the live open-jobs count from the aggregate. Right, the form column (max 420 px) with Home at the top and footer
  links. 960 px and below: the wall becomes a 200 px band at the top with the wordmark chip, then the form.
- **Navigation.** Sign in and Create account stay separate routes; the segmented control above them is two links with
  a sliding indicator. The signup steps (username, details, email code, two-step) show a four-part progress bar and a
  Back link where the flow already allows going back.
- **Parts.** Google button on a light surface with the official G mark; an "or" divider; 54 px fields with labels
  above, the orange focus ring and the show/hide eye (D-046); inline field errors (`aria-invalid` plus
  `aria-describedby`); error alerts and green notes; a primary pill with a busy spinner; six code boxes (auto-advance,
  paste, backspace) and the resend countdown; live username availability with suggestion chips; a four-part password
  strength meter (10+ characters); the QR black on white with the manual key; recovery codes in a grid with Copy and
  Download and an "I’ve saved my recovery codes" check that enables Continue; the profile prompt with two choice cards
  (Upload résumé, Start from scratch) and Skip for now.
- **Motion.** A step change slides 28 px and fades, and focus moves to the new heading; a wrong code or failed submit
  shakes the form once. Reduced motion turns these off. Both themes use the BRAND §2 tokens; in light theme the wall panel
  and its cards use the light surfaces.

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

A read that exceeds five seconds shows the existing timeout message. The user can immediately try another
file. A concurrent upload still shows the existing busy message.

**Copy.** "resume" everywhere users read it (no accents, D-057). No filler lines (e.g. no "Save a little at
a time…", "No AI is used", "Completion is advisory…", "Personalized matching is coming separately").

## 3b. Saved profile view and Jobs panel (D-075)

**Page.** `/profile` leads with the saved profile, in a column about 920 px wide. The server paints a compact
identity header ("Your profile", "Loading your profile…") and a short skeleton immediately. The
client then requests only `/api/auth/me` and `/api/profile`. When both succeed it shows the name (or "Your
profile"), the headline or "Add a headline that describes what you do.", city · email · phone, labelled
links, a primary **Edit profile** button, "Saved ✓" or "Not saved yet", and the completion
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

**Jobs context panel (D-081).** Profile opens the context slot in §5a. The panel shows an initials
avatar, name, headline or college, and location. Details and Bio sit side by side when they fit. Detail labels
use normal case, e.g. "Location", "Email" and "College". Saved
sections show their count and edit or add controls. Long entries can be opened with **More**. An edit
or add opens a dialog with **Cancel** and **Save profile**. The dialog uses the existing editor fields,
validation, version and CSRF. **Full editor** in the expanded Profile opens `/profile?edit=1`. On a
signed-in Jobs page, modified clicks and no-JavaScript still use the header's `/profile` link.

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

## 4. "Your search" editor (SF-2)

> **We'll show you jobs that:**
> · are **Backend / Full-stack** roles — Edit
> · fit **0–2 years** of experience (fresher-friendly included) — Edit
> · are **Full-time or Internship** — Edit
> · are in **Bengaluru, Hyderabad, Delhi NCR** or **remote in India** — Edit
> · use skills like **Python, Go, PostgreSQL, React** — Edit
> · were posted in the **last 7 days** — Edit
>
> [Edit filters]   [Save as my default]   [Reset to my profile]
>
> _Changing these doesn't change your profile._

### For you experience controls (05f)

Show the effective years and their source alongside the current experience range. Provide a
**Use profile years** control and a separately labelled **Use estimated experience in filters**
control. Unverified experience has a short explanation in the ranked result and job detail.
In Profile, place the current matching total and the existing override near the start of the
Experience section. Distinguish calculated years from a manual override in both edit and saved views.

**All jobs personal score (05g).** Show the signed-in user's score using the default search.
Keep the normal Browse order. A role outside the years range can remain visible with an
outside-range explanation. If the profile or a score is unavailable, keep the original card
and browse controls usable.

## 5. Job card (U-11) and job page (U-13)

**Identical openings (LJ-15).** All jobs, For you and the saved list show a quiet
**63 openings** line below the location and date. Only matching, visible openings count.
When the totals differ, show **Showing 1–20 of 27 jobs · 101 openings** in All jobs and the saved
list. For you shows **24 jobs · 98 openings**. Use **1 job · 63 openings** for a single job.
Keep the usual single card and count copy otherwise. The selected opening supplies its own
date, match, details and Apply link. Prefer the person's saved or tracked opening.
Save, Applied, Hide, Not interested and Report affect only the selected opening.

On the signed-in job page only, when LJ-17 confirms that Apply opens a general careers
page, put a small ordinary note directly below Apply. Use the displayed employer and
title verbatim. For example, ‘Opens the careers page of IDBI Intech. Look there for
"Java Developer" in Mumbai.’ Include ‘ in Mumbai’ only for exactly one place, using its
displayed name. Otherwise end with ‘"Java Developer".’ Connect the note to Apply with
`aria-describedby`. Keep the button label, target and link safety checks. Use no icon
or warning colour. Append **· Careers page** to each qualifying numbered link and its
accessible name. This works independently of the selected opening, including after
Show more. Leave direct and unknown links unchanged.

On the signed-in job page, **63 identical openings** follows the facts. Each row has a
numbered employer link and its own publication label and age. Start with the newest ten.
**Show more** adds the next ten in place, keeps the original job open and disappears at the end.
If a link fails the existing safety check, show **Link unavailable**. A direct link still
opens its exact job. Mark the visible representative as current and show its position even
if the requested ID is another opening in that group. Show **This job is not in these results.**
only when neither the job nor a sibling is in the displayed results. The tracker retains one entry and timeline per opening.

Card: match % badge (colour by band), title, company, **up to 3 sub-domain tags** (e.g. AI/ML · Full stack), location(s) or "Location not stated", work mode, job type,
experience range, salary if stated, one publication or discovery label, experience-level chip (Fresher / Early career), Save/Hide icons.
Job page adds a **Key facts** box with every extracted field that has a value (`docs/EXTRACTION.md` §5, with a
"from the description" hint for less certain values), Why this job (matched skills ✓, missing skills, experience fit, location fit), full description,
"Also posted on" sources, a **"Report incorrect info"** link, Apply button (opens the company page in a new tab) and Applied button.

**Publication and discovery (LJ-14).** Put one label in the metadata line of All jobs and For you,
in the pending panel, in the detail facts on direct and in-list opens, and on saved and tracked
jobs and their details. Retain the label in an outage. Use the same typography as the other facts.
The detail term supplies the label once. Keep last checked, saved-copy age, application and closure
dates separate. Keep just the calendar value on one line in both themes, including when space
is tight on the phone or in a tracker lane. Allow the label and qualifier to wrap naturally.

Append elapsed age after a middle dot. Count changes of calendar day in India,
including in saved copies. The examples below use 2026-12-29 IST.

- **Posted 2026-12-24 · 5 days ago** for a written employer day. Show evidenced instants
  and explicit `legacy.posted_at` facts in India. On December 5, 18:29:59 UTC still displays December 5 and 18:30 UTC
  displays December 6. Use **today** and **1 day ago** on the first two days.
- **First seen by us 2026-12-28 · 1 day ago** measures time since original discovery.
- **Online since at least 2026-12-12 · at least 17 days ago** preserves a proven bound,
  including likely bulk creation days. A current-day bound says **today or earlier**.
- **Posted 2026-11 · 1 month ago** and **Posted 2025 · 1 year ago** compare calendar
  months or years. Use **this month** or **this year** for the current period. Never infer a day.
- **Posted week of 2026-12-01 (approximate) · about 4 weeks ago** keeps the supplied
  week anchor. Count complete seven-day intervals. Use **within the past week** for fewer
  than seven days. Keep **(approximate)** for every relative observation, including days,
  months, years and rounded lower bounds. Qualify the age too, as in **about 2 months ago**
  or **at least about 38 days ago**.
- **Date unavailable** stands alone when a job has no usable publication or discovery
  evidence. Keep the job visible even if an older API or v1 saved row supplies only
  `postedAt`. A valid zoned timestamp can confirm the calendar day of a supplied legacy
  fact. It cannot establish a posting by itself or replace rejected evidence. Keep
  the closure and retention dates on closed tracker entries. For a future calendar
  value, keep the dated label without an age.

Read the age from the displayed fact alone. Never use a refresh, edit, save, last check or
device time zone. Recalculate at India midnight, on return to a tab or restored page, and
on in-page navigation, including prefetched details. Keep the age in the accessible text
without moving focus or announcing every change. No network request is needed.

Confirmed postings lead Newest. Other evidence follows in descending calendar order, then
descending ID. Only confirmed new postings can produce the refresh prompt. Posting filters
exclude partial periods, approximate dates, lower bounds and discovery dates.

**Browse (D-068, D-081).** The compact **Browse jobs** heading includes the results count. The list reads live jobs
newest first and keeps the filter rail and page links. At ≥1280 CSS px the open desktop filter column
is 216 px wide, with even group padding and shorter Field labels. Filters add **Job type: Any type /
Full-time / Internship** (radio, auto-applies like Field). Cards show a job-type badge (accent outline) before the
field chips when the type is stated; nothing when it isn't. The job page adds a **Job type** fact when known and an **About the job** section: the description as plain-text paragraphs (never HTML), with "The rest of
the description is on the company site." when cut at 20,000 characters. **All jobs** uses the browse list and facts strip.

**Missing description (U-13).** When only headings, placeholders or title words remain, or the body is empty,
keep all known facts and show this under **About the job** in place of the body and truncation notice.

> The employer gives no description here. Open the job on the employer's site to read more.

Link “Open the job on the employer's site” to the same verified destination as Apply, opening in a new tab.
For a general careers page keep the existing lookup hint by Apply and show only the first sentence here.
Use only that first sentence if no safe link exists. Keep even very short substantive descriptions intact.
Keep the body out of search and share metadata. The shared preview uses the company name as its description.

**For you (05c).** Signed-in Jobs offers **All jobs** and **For you** in the same workspace. An incomplete
profile gives a short prompt and **Finish profile**. The first search starts with the saved profile unless the
user has a saved default. Results are grouped into **Strong match**, **Good match** and
**Possible match**. Each card shows its percentage, compact reasons when available, and the experience-level chip for a
supported reason. Title-derived years carry **Naukri24x7 suggested**. **Show more** includes scores below 40%.
The score stays at the top right. On narrower cards the company and title wrap below it.
Long words can break within the card, including while the job panel is open.

Opening a ranked card places **Why this job** above the existing detail, with up to three matched skills,
two missing skills, and one line each for experience and location. A listing edit can leave an explanation
unavailable. The panel pager follows the loaded ranked cards, including appended pages.

**Missing job information (MA-4, MA-11).** Use the normal text colour (`--text`) on For you
cards, in Why this job and on All jobs cards with personal scores. Show at most one line.

- `no_years` — Not enough information: the post gives no years of experience
- `no_skills` — Not enough information: the post names no skills
- `no_years_or_skills` — Not enough information: the post gives no years or skills
- `unclear_years` — Not enough information: the years in the post aren't clear

Keep **Naukri24x7 suggested** ranges and any separate level explanation. Omit the redundant
“Experience not stated.” or unusable range sentence. With an older API, use the unverified
flag and experience reason for years only. Never infer absent skills from an empty match list.

Scrolling or **Load more jobs** appends results in their current order. **New jobs — refresh** appears when the
API detects arrivals. **Refresh results** starts again when a cursor expires. A capped search explains that
it used the newest 1,00,000 eligible jobs and offers **Narrow search**, with posted-within and location controls.
Unavailable results and validation errors use quiet in-page messages. A profile save or applying filters
starts a fresh ranked list. The first branded wait uses the 300 ms delay. The workspace layout and themes
apply to both views. The ranked view stays in memory, with ordinary job URLs for the detail panel.

**Sort and search preferences (05d–05e).** **Best match** is selected for a profile-derived search. Within each
band it orders by match percentage, then the publication order above. **Newest** orders within each band by
the publication order above. Changing sort starts a fresh ranked list and the detail pager follows that list.

Compact, removable chips above the ranked cards are the always-visible summary of applied filters, including
filters built from the profile. Removing a chip clears its filter and starts a fresh first page. Location
labels retain acronyms such as **Delhi NCR**. **Edit search** opens **Your search** in the list column with
"We'll show you jobs that …" and a line for each active filter. Each **Edit** button opens the form and focuses
that control. **Edit filters** gives access to the full form. **Apply filters** updates the list and returns
to the editor overview. **Close editor** collapses the editor. All jobs keeps its collapsible filter rail.
Untouched profile skills and qualifications continue to inform matches.
The match pill sits in the top-right of each ranked card. Employer zero-to-zero years read **0 years**.
Title suggestions read, for example, **Naukri24x7 suggested 5–7 years**.

The **Saved searches** picker shows **Default search** and up to five named entries. Selecting one starts a
new list. **Save as a new search**, **Save changes**, **Rename search** and **Delete search** are available in
the picker. At the limit it says "You have 5 saved searches. Delete one to save another." **Save as my default**
copies the applied filters and sort into the default. Named searches also remember their sort.
**Reset to my profile** selects the default and returns it to the current profile values and **Best match**.
When there are unsaved edits, the reset asks for confirmation and focuses **Cancel**
first. Switching with unsaved edits also asks before discarding them. Stale writes keep the draft visible and
offer **Reload saved searches**. Search controls use the existing list slot in both themes and stay private to the
signed-in workspace.

**03i (D-084, D-180; approved mock `docs/design/fresher-tiers/mock.html` in the orchestration workspace).**
An **Experience level** group sits below Keywords: a three-option segmented radio control **Any** (all jobs) ·
**Freshers** (0 yrs) · **Early career** (≤1 yr), with the help line "Freshers: internships, graduate roles,
"freshers can apply" and 0-year minimums. Early career also shows roles asking up to 1 year." It combines with
the other filters, uses `fresher` absent / `1` / `early`, starts at the first results page on change, and works
with **Show jobs** when JavaScript is off. The URL keeps it through paging and returns from job detail. On a
phone the three options share one row in the filter sheet. The desktop rail stacks three full-width rows
with the small hints aligned to the right. Both layouts use one radio group.

Each flagged signed-in card has one level chip: **Fresher** (peach-tinted, peach border) or **Early career · ≤1 yr**
(neutral). The chip replaces the old reason badge, so a "1–3 years" card never carries a "0–1 years" chip. The
job page facts card has an **Experience level** fact: the tier as its value and the reason as its line
(**Internship**, **Apprenticeship**, **Freshers can apply**, **Graduate role**, **Entry-level role**,
**Eligible batch**, **No minimum experience**, **Asks for up to 1 year** for a positive minimum below 12 months,
**Asks for at least 1 year** for a one-year minimum, **Junior role**). The **Experience**
fact keeps the employer's stated range or units. On desktop the level label stays on one line and the
reason uses the same size as the other fact sub-lines, without a left border. A missing or unsupported reason leaves the chip and fact absent.

When a live search with **Freshers** has no matches, show "No jobs for freshers match these filters right now."
with "Roles asking up to 1 year may still fit you.", a primary **Show early-career jobs** button and
**Clear experience level**. With **Early career**: "No early-career jobs match these filters right now." +
**Clear experience level**. Both keep the other filters. The saved list shows a note that the experience-level
filter is paused. The signed-out preview gives only the job title and company. The landing demo switch is
labelled **Freshers**.

**Last checked (D-088, D-100).** When a job was last confirmed four or more IST calendar days ago,
show **Last checked N days ago** in muted secondary text on All jobs and For you cards and beneath the
job detail title. From day eight, it drops out of results and counts (from day 15 for Workday jobs). Opening its shared link shows
“This job isn't open any more, or the link is out of date.” A successful check can bring back the same job.
A visible signed-out preview still shows the title and company only.

**03f (D-077).** The private detail shows employer experience in the stated unit, including months and open
bounds. An ambiguous legacy 0–1 year range shows "Experience not stated". A suggestion requires no employer
number and no ambiguous legacy range. The card and hard years filter use the existing year buckets. Annual pay
is labelled "a year" and monthly pay is labelled "a month". CTC or fixed pay is named. A stated INR range
gets room for both amounts on one line, with the period and pay basis on the line below. A stipend is its own row,
"a month". A foreign range is shown in
its own currency with "Not converted to INR" and is not an India salary. The facts strip omits missing pay and other missing facts.
The suggestion's visible text is exactly "Naukri24x7 suggested", in small muted type with a left border. It is not on the card and not in the hard years filter. The saved-list fallback and the signed-out
title/company preview do not show pay or the suggestion.
When live jobs can't be read, the list shows "Explore the saved jobs." alongside the saved-data notice.

**Signed-in detail (D-052, D-081).** The toolbar has back, **Jobs / Company**, the current-page pager,
Share, Open job in new tab, Expand and Close. The identity row has an initials tile, company and location
with Apply on the right. The title leads into a facts card with thin dividers and the posting in readable
sections. The facts card includes only available experience, experience level, pay or stipend, work mode, job type and posted
date. A supported work mode from the posting description uses the same quiet treatment and says "From the description". 360 CSS px wraps
the toolbar and the facts. The posting scrolls inside its pane. An in-flight read shows "Loading this job"
and a skeleton. A failed detail offers Try again when appropriate. A closed job explains that the posting
is gone. A rate-limited read gives the user a retry message, and a session redirect opens sign-in.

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
and shareable URLs. A refresh never touches the field the person is typing in: the Keywords and year boxes
keep their live value, caret, selection and IME composition. A response for an older query does not
overwrite newer typing (D-180). Without JavaScript, the links and **Show jobs** form still work. If the new list
doesn't include the open job, its detail offers **Keep open** and **Close job**. Signing out in another
tab clears the workspace and returns to sign-in.

Open job in new tab opens `/jobs/<id>?layout=job` in a new tab. That page is the standalone detail: no results list and no divider. Back to results still uses the list context. The shared URL does not include `layout`.

The results and filters have their own collapse controls. Session storage remembers choices the user made.
Automatic folding follows the viewport and open panes. Resize controls clamp to readable widths. The active
pane has an orange header edge.

The header theme control changes the theme on the current page immediately. The open job, the scroll position and the address stay. The choice is saved with the existing same-origin theme form, and that save does not wait for an account lookup. Clicks are saved in order, so a slow earlier click cannot overwrite a later one. If the save does not succeed, the page says "This theme couldn't be saved. It will reset when you leave this page." With script off, the form still posts and the next page comes back in the chosen theme.

For a signed-in list, the session check and the list read overlap. The cards or the saved list are written only after the session and profile checks succeed. A signed-out visit does not read the private list.

**Desktop resize (D-071, D-081).** Drag the divider or press its Left and Right keys to adjust a pane.
Home and End move to the minimum and maximum in the current layout. The list holds at least 320 CSS px,
the job 480 and the profile 420. The bounds account for the other visible slots. The description has its
own scroll at every width. A full-screen sheet or a standalone job has no divider.

## 5a. Panel management model (D-081, 03g)

**Job actions (TR-1, U-13).** The job panel groups **Save**, **Applied**, **Hide** and **Not interested**
beside the posting. Save gives a status and a link to the entry. Applied opens the application editor.
Hide and Not interested remove the job from the current results immediately and provide **Undo**.
An unsuccessful change restores the previous result state and offers **Try again**. The signed-out
job preview invites visitors to sign in to save or track the role.

### Slots (each panel type has exactly one home)

| Slot | Holds | Opened by | Replaced by |
|---|---|---|---|
| **L — list** | All jobs has a collapsible filter rail. For you has sort controls, filter chips and the on-demand Your search editor with Saved searches. Both show a results list. | `/jobs` (always the base) | never; it only collapses |
| **D — detail** | One job | clicking a card, pager ‹ ›, keyboard j/k, a shared `/jobs/<id>` link | another job (same slot, in place) |
| **C — context** | Profile or Tracker | header Profile or Tracker, or Applied on a job | the other context panel in place |

Rules that follow from slots:
- Job and the current context panel live in different slots: side by side at ≥1500 px; at 900–1499 px Profile temporarily takes the side
  panel with "← Back to job" (the job stays loaded); on phones each is a full-screen view. Tracker uses the same behaviour.
- Opening a job while one is open replaces it. Opening the current context panel again focuses it. Profile and Tracker swap in place.

### How many panels are visible (by the browser's CSS width, not the device) — owner chose 2 / 1 / full-screen

| Width | Side panels next to the list | When the user opens Profile while a job is open |
|---|---|---|
| ≥ 1500 px | **2** (D + C), list stays visible | Both show: list \| job \| profile. Filters fold into an icon rail. |
| 900–1499 px | **1** | Profile takes the side-panel place; the job stays loaded underneath and a **"← Back to job"** chip at the top of Profile returns to it instantly (and closing Profile does the same). |
| < 900 px (phones, small tablets) | **0** — no side panels | Job and Profile open as **full-screen views** that slide in; Back/close returns to the previous view and the list keeps its scroll position. |

- A 1920 px screen at 125 % scaling is 1536 CSS px → 2 side panels. 1366/1440 laptops → 1.
- Anything collapsed automatically comes back when the panel that caused it closes. A pane the **user** collapsed stays
  collapsed until the user opens it (remember both in session storage).
- Each pane has a minimum and maximum width where its layout holds (e.g. list ≥ 320, job ≥ 480, profile ≥ 420 px).
  Dividers clamp to those limits. If the window shrinks below what the open panes need, drop to the next row of the
  table (2 → 1 → full-screen) instead of squeezing. Never horizontal scrolling.

### Actions → result

| Action | Result |
|---|---|
| Click a job card | D shows that job (instant shell, fills in); focus moves to D's heading; C untouched. |
| ‹ › / j k in D | Next/previous job of the current result page in D; list highlights the same card and scrolls it into view. |
| × on D, or Esc while D is focused | D closes; auto-collapsed L/filters return; URL drops the job (replaceState, **never history.back**). |
| Header **Profile** | C opens with Profile (or focuses it); at ≥1500 px D stays beside it; at 900–1499 px Profile takes the side panel with "← Back to job"; on phones it opens full-screen. |
| × on C, or Esc while C is focused | C closes; layout returns to what it was before C opened (at 900–1499 px the job comes back). |
| Expand (⤢) on D or C | That panel takes the full content width; others fold away; ⤢ again restores the previous layout exactly. Not shown on phones (already full-screen). |
| Open in new tab (↗) | Standalone full-width job page (`?layout=job`). |
| Filters, paging or For you sort changes | L updates in place; D stays open if its job is still in the new results, otherwise D shows "not in these results" with keep-open/close. |
| Sign-out (any tab) | All panes scrub private data; land on sign-in. |

- **Esc** closes only the focused/top-most panel, one at a time. Focus never jumps to a hidden pane.
- The **active** panel (last clicked/focused) gets a subtle orange header accent.

### URL and history

- URL reflects layout so reload and share restore it with `/jobs/<id>` (D) and `?pane=profile` or `?pane=tracker` (C).
  All jobs filters stay in the query. For you search state stays private to the view and saved account records.
  Opening panels pushes history; × and Esc use replaceState (close is not "back").
- Browser Back steps through what the user opened (job B → job A → list), as browsers do; it never reopens a closed pane
  unless the user goes Back to it.

### Waiting states per slot

- L: list skeleton rows in place (no page reload).
- D: shell with the card's data immediately; description skeleton; prefetched jobs show instantly.
- C: Profile shell instantly; section skeletons; saves show "Saving… / Saved".
- Full-screen branded loader only for sign-in/callback and first page loads slower than ~300 ms.

The full-screen waiting mark draws naukri24x7's orange **24x7** outline in the current theme above
a small mono status. Password, factor and Google sign-in use **SIGNING YOU IN**. First Jobs and
Profile loads use **LOADING JOBS** and **LOADING PROFILE**. Resume import uses **READING YOUR RESUME**.
The mark appears after 300 ms of pending work. Short requests leave it out. Reduced motion shows
the static outline. The fixed layer leaves the page geometry alone and exposes its label through
`role=status`. List changes and sidebar reads retain the local skeletons in the table above.

## 5b. Account settings (U-16)

The Account menu opens **Account settings** at `/accounts`. Show the verified email with
“Changing email comes later.”, the immutable username, and whether Google is linked. Keep
identity, sign-in and security, and signed-in devices in separate cards. Keep Delete account
in its own outlined card. Use the same app tokens and focus treatment in both themes, with
stacked cards on narrow screens and no horizontal scrolling from 360 to 1920 CSS px.

- **Password.** Show **Change password** when a local password exists and **Set password** for
  Google-only accounts. Verify the user before showing the form. Changing asks for the current
  password. Both flows ask for the new password and its confirmation, with independent Show/Hide
  controls, and keep the current session.
- **Two-step verification.** Show its status. Turning it on starts with a fresh email code, followed by the
  local QR and manual key, authenticator confirmation and ten recovery codes. Offer **Copy codes** and
  **Download codes**. Enable **Done** after **I've saved my recovery codes** is checked. Once two-step
  is on, step-up asks for an authenticator or unused recovery code. Turning two-step off or creating
  new codes also asks for explicit confirmation.
- **Signed-in devices.** Show the current session and other sessions, with one sign-out action per session.
  Show last activity in IST with an India date and time, for example “3 Dec 2026, 11:02 pm”.
  **Sign out everywhere else** keeps the current session.
- **Delete account.** Verify the user, explain what will be removed, and ask them to type their
  exact username before **Delete account permanently**. On success go to `/account-deleted`
  with the signed-out header, a note about encrypted backup retention, and a homepage link.
  Verification and failures stay in the settings layout. For temporary service issues, explain how to retry.

### Email alerts (U-20, AL-1)

Account settings has an **Email alerts** control for one daily digest of new Strong matches from the
default search. Default off. Show the current state and an inline result for saving or failing to
save. When an account lacks a verified email or a complete matching profile, explain the missing
step and link to the existing place to complete it. Keep opt-out reachable. The digest links back
to Account settings to manage alerts.

### Job alerts from a mail (U-22, AL-5)

"Turn off job alerts" in an alert mail opens `/alerts/off`. The page has the signed-out header, one heading, one
sentence and one button, in both themes and from 360 px. It works without signing in and without script.

| State | Heading | Text | Button |
|---|---|---|---|
| Opened without script, or reloaded | Turn off job alerts? | You won’t get job alert mails any more. You can turn them on again here. | Turn off job alerts |
| Off (after opening, automatic) | Job alerts are off | We won’t send you job alert mails any more. | Turn them on again |
| On | Job alerts are on | You get at most one mail a day, only when there are new Strong matches. | Turn them off |
| Can't be turned on here | Job alerts are still off | Please turn them on in Account settings. Something there needs a look first. | Account settings |
| Old, changed or unknown link | This link doesn’t work | It may be old or incomplete. You can turn job alerts on or off in Account settings. | Account settings |
| No connection | That didn’t go through | Please try again in a moment. | Try again |

While the change is on its way the heading says "Turning off job alerts". After a click the focus goes to the new
heading. The page never shows an address or a name.

### Jobs activity (U-20, AD-2)

Account settings has a **Jobs activity** card after Email alerts. It is off by default. **Turn on
Jobs activity** and **Turn off Jobs activity** save immediately and show an inline result. Turning
it off says the saved days were deleted. When the choice is on but the server has not started
recording, say: "Your choice is saved. Recording has not started, so nothing is stored yet."
A failure to load or save stays on the card. The delete-account explanation includes Jobs activity
days. The Jobs page checks this choice before sending an activity request. It sends that request
only when the choice is on and recording has started. If the check or the request fails, the Jobs
page stays as it was. A restored opt-in from before withdrawal shows as off until the person turns
it on again.

The owner dashboard adds a **Jobs activity** section after the account notes and before the signup
chart. It is not part of the account KPI grid. It names the opt-in population, when collection
started or that it has not started, and that the open IST day is not counted as zero. The four
figures are Daily active accounts, Weekly active accounts, Monthly active accounts and DAU/MAU.
A missing window reads "Not measured". A measured zero reads "0". A measured ratio reads as the
two counts, for example "5/9". A zero monthly count reads "Undefined". If the usage read fails,
the section says Jobs activity is temporarily unavailable and the other dashboard figures stay.
The same fallback applies when an older API omits the section or a newer API is read by a Worker
that does not ask for it. The account KPI grid does not move.

The privacy notice, updated 2026-12-07, says Jobs activity is off by default, stores only the
account and the IST day, uses no analytics cookie, stores no search text or profile details,
deletes the days on opt-out and account deletion, deletes a day after 45 days, and leaves those
days out of the encrypted account backups.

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
| Step-up needed | “Verify it's you” with a fresh email code when two-step is off. With two-step on, “Enter a current authenticator code or one unused recovery code.” |
| Step-up expired | “Verify it's you again to continue.” |
| Delete confirmation mismatch | “Enter your username exactly as shown.” |
| Account deleted | “Your account was deleted”, “You've been signed out. Thank you for using naukri24x7.” and “Copies in our encrypted backups expire within about 8 weeks.” |
| No jobs for filters | "No jobs match all of these filters right now. Try widening the experience range or adding remote jobs." + buttons |
| No live jobs with Freshers | "No jobs for freshers match these filters right now." + Show early-career jobs + Clear experience level |
| No live jobs with Early career | "No early-career jobs match these filters right now." + Clear experience level |
| Backend down | "We can't reach our servers right now. You're seeing your list from 3 hours ago." |
| Live jobs unreadable, saved list shown (03b-lite) | "We can't reach our servers right now. You're seeing the saved list, updated 2 days ago." (minutes / hours / days from the snapshot time). For a bounded copy append “This list shows only the newest jobs that fit in the saved copy.” |
| Live jobs unreadable, no confirmed saved jobs (14g) | Use the existing calm jobs-unavailable state. The dated saved-list notice appears when showing saved jobs and uses the actual export time. A detail missing from the eligible saved list uses **Job unavailable right now**. Signed-out and session-unavailable journeys follow their usual account or shared-preview screens. |
| Type filter in the saved list | "The saved list doesn't have job types, so that filter is paused until live jobs are back." |
| Experience level in the saved list | "The experience-level filter is paused while you're viewing the saved list." |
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
new password/confirmation and every settings password field each have a 44px local eye button. Default masked on every load;
Show/Hide labels and pressed state are accessible. Each toggles independently, keeps the typed
value/focus/caret and supports mouse/keyboard without submitting or persisting visibility.

## 7. Accessibility and motion

WCAG 2.2 AA contrast in both themes. All actions are keyboard reachable, with an accent focus ring.
Hover and press feedback uses 170 ms transitions without changing layout.
`prefers-reduced-motion` turns off the transitions and movement. The current preview has no visible
"Pause motion" switch, as requested by the user on 2026-11-04 (D-041).


## 8. Public crawler policy (U-18, D-089)

The footer's **Crawler policy** link opens `/bot` without sign-in. Use the standard naukri24x7 header,
theme control and footer. The page lists the crawler's user agent, the public listings it reads, the
robots.txt opt-out example, request rate and crawl times in IST, challenge handling, how requests are sent,
and the privacy email. Under **How requests are sent**, say that some sites, including Workday career sites,
are read with the standard curl program under the same naukri247-bot user agent and rules (D-100). Explain
that when Web Bot Auth is enabled, the crawler signs every request so sites can verify its identity.
Show the quoted `Signature-Agent` value `"https://naukri247.tech"` and link the displayed
`https://naukri247.tech/.well-known/http-message-signatures-directory` URL (D-104).
The user agent and URL wrap on small screens. The opt-out example keeps its two lines.

## 9. Public coverage (U-19, D-060, D-093)

The footer’s **Coverage** link opens `/coverage` in the naukri24x7 shell, with both themes and a
single-column layout on narrow screens. Show **Companies tracked**, **Active jobs**, **Full-time jobs**
and **Internships** above **Last updated** using the last qualifying crawl time in IST. If the
timestamp is unknown, show “Last updated time is unavailable”. Show **Active boards by hiring system**
and **Companies A–Z**. Use the company display name and its hiring systems in each row.
**Search by company name** matches names case-insensitively. **Clear** resets the filter.

Explain that listings come from company career sites and hiring systems, with public directories and
links helping find official career pages. Checks run about three times a day; Workday and Eightfold
career sites are checked once a day. Confirmed closures and jobs unconfirmed for more than seven days
(14 for Workday) are hidden. Include “We don’t list jobs posted more than a year ago.”
Say that LinkedIn, Indeed and Naukri are outside the listing sources.
Explain that the crawler follows robots.txt, identifies itself as `naukri247-bot` on every request,
keeps requests slow, and stops requesting a site for the rest of that crawl when it answers with a bot
challenge. Companies can ask it to stop at any time. Link to **Crawler policy**. This wording reflects
D-094, D-096 and D-100.

The directory and totals show the same public fields for all visitors. Individual job details still
follow the access rules in §1. During a temporary outage, say “Showing saved coverage” and show its
retrieval time when a same-day copy is available. Otherwise leave the collection explanation visible
with “Coverage data is temporarily unavailable” and **Try again**.


## 9a. Owner dashboard (U-20, AD-1)

`/admin` is not in the header or footer. A signed-out visit goes to the existing sign-in page and
returns to `/admin`. A query on `/admin` is removed. The page uses the naukri24x7 shell, both themes,
and the same private no-store response as other signed-in pages.

In **Admin → Jobs**, show the publication hint inside the selected job card immediately
below its company name, including when the viewer has read-only access.

The title is **Owner dashboard**. KPI cards show the value, the unit and the time range. Labels in one row share a single area, so the large numbers line up when one label wraps. A desktop row holds four cards. At 360 px the cards are two across, and catalog freshness uses the full width so its value stays on one line:

- **Verified accounts** — current accounts
- **New verified accounts, 7 days** and **New verified accounts, 30 days** — inclusive IST dates
- **Sign-in activity, 7 days** and **Sign-in activity, 30 days** — accounts by their latest recorded sign-in, not sessions
- **Published jobs**, **Companies with a published job**, **Companies tracked** and **Catalog freshness**

A missing catalog value says **Unavailable**. The word and a populated freshness time stay on one line
in both themes. When the published catalog cannot be read at all, account
cards stay and a separate note says **Published catalog is temporarily unavailable**. Full-time and
internship counts sit under the cards when both numbers are present.

**New verified accounts by day** is a chart of the 30 IST dates. Each day keeps its exact count in the
table. At 360 px the days are a compact grid. From 720 px the bars share one baseline and the date
ticks stay horizontal.
A window with no new accounts also says **No new verified accounts in these 30 IST days**.

**Boards by hiring system** is a labelled donut. The centre and the legend use the sum of tracked
boards as the denominator, and each legend row gives the exact count. No tracked boards says **No
tracked boards in the published roster**. When board counts cannot be read, say **Board counts are
temporarily unavailable**.

**How these numbers are counted** states the IST window boundaries, that sign-in activity is the latest
recorded sign-in, that deletion removes the account from every count, and that published totals and the
coverage roster do not include the onboarding queue.

An ordinary account sees **This page isn't available** and **This page isn't available for this
account**, with **Browse jobs**. That page does not say “owner” and does not show metrics. When the
read fails, or the overview body is rejected or interrupted, the page says **The owner dashboard is temporarily unavailable** and offers **Try again**. The partial body is not shown.

## 9b. Terms of Use and sign-up consent (U-21, D-174, 2026-12-13)

The approved text lives in `docs/legal/`: `terms-of-use.md` (render word for word on `/terms`), `privacy-additions.md`
(add to `/privacy`, keep every existing section) and `consent.md` (checkbox, wording, recording and the one-time screen).

- `/terms` and `/privacy` are public, use the `/privacy` page shell in both themes and read well at 360 px. Each shows
  its version date ("Last updated" / "Updated") from a constant that is also stored in consent records.
- Every footer links the privacy notice and the Terms of Use. The landing footer keeps its short labels (Privacy,
  Terms); the app shell and account screens say "Privacy notice" and "Terms of Use".
- Sign-up: one unticked checkbox "I'm 18 or older and I agree to the Terms of Use and the Privacy notice." above
  "Send verification code" (details step) and above "Finish signup" (Google username step). Both links open in a new
  tab. Submitting unticked keeps the button enabled and shows "Tick the box to continue." under it.
- The server rejects account creation without acceptance and records Terms version, Privacy version, UTC time and
  method (password, google or reaccept), append-only, deleted with the account, never shown to other users or staff.
- Existing accounts without a record for the current Terms version see "We've added Terms of Use" after sign-in,
  before any signed-in page: the same checkbox, Continue (to the validated return path) and Sign out. If the API is
  unreachable it fails closed with a calm message.
- Email alerts, Jobs activity and the resume copy stay separate switches, off by default (D-044 order unchanged).

## 10. Application tracker (U-14 and U-15)

- **U-14.** The header opens **Tracker** in the Jobs context slot. `/tracker` opens the same workspace.
  Below 900 CSS px, applications appear as a full-screen list grouped by status. From 900 px the side
  panel uses a wrapping board, with more columns when the panel is expanded. Each card opens its entry.
  When publication is explicitly null and no closure exists, show “Not listed here any more.
  One possible reason: it was posted more than a year ago.” on the card and in the editor.
  The same response covers other exclusions, including non-technical jobs. Keep the
  snapshot and status editable. Do not infer closure or a retention date from missing publication.
  A closed entry shows its closure and retention dates, for example **Closed on 12 Mar 2027 · kept until 12 Sep 2027**.
  The empty state guides the user to Save or Applied on a posting. A temporary API outage shows the last list available in the open
  panel and offers **Try again**.
- **U-15.** The entry shows the posting snapshot, status timeline and fields for applied date, link,
  referral, notes, next step, next step date and resume version. Selecting a new status shows its date
  field, prefilled with today's local date. **Save changes** refreshes the timeline in the open editor.
  Each step has an **Edit date** control with a labelled date input, **Save date**, **Cancel**, and inline
  feedback. The Applied step and the Applied date field stay in sync. The newest displayed day appears
  first, with newest recorded changes first on the same day. Tracker text dates use a format such as
  **9 Nov 2026** and a date-only `<time datetime="2026-11-09">` with no timezone shift.
  Failed saves keep the draft. **Remove application** asks for confirmation.
  - The Status picker describes the selected status. Saved reads “You saved this job to come back to.”
    Applied reads “You applied and are waiting to hear back.” Assessment reads “The company asked you
    to complete an assessment.” Interview reads “The company invited you to interview.” Offer reads
    “The company offered you the job.” Rejected reads “The company said no.” Withdrawn reads
    “You pulled out.” No reply reads “You stopped waiting; the company never answered.”
  - An eligible Applied entry shows **No answer for 30 days — mark as No reply?** with **Mark No reply**
    and **Still waiting**. Mark No reply adds a No reply step dated today. Still waiting hides the prompt
    across devices until the entry's status or a step date changes. The prompt appears inside the entry.
  The editor provides **All applications**, and closing the context restores the job or results.
  Fields have visible labels, application and timeline groups have headings, status changes are
  announced to assistive technology, and the panel keeps visible keyboard focus in both themes.
