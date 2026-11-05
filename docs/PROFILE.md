# Manual profile contract (04b)

2026-11-05. PR-1 / PR-2 / completion portion of PR-5. Resume import is implemented in 04c; SF-2 remains separate.

`GET /api/profile` returns `{version, profile, computed, updatedAt}` for the complete authenticated session.
A missing record returns a **draft**, version 0, with the verified account name/contact email. It performs no
profile INSERT. On later loads the saved document wins, including explicit empty strings. Contact email and
name in this document never mutate account identity. `PUT /api/profile` accepts **only** `{version,profile}`;
unknown keys, including nested keys, owner IDs and computed fields, are rejected. `GET /api/profile/catalog`
requires the same session. All routes are private/no-store. PUT uses the existing session-bound CSRF and exact
Origin policy. Restricted auth flows have no profile access. Locks use the account/session order already used
by revocation and status changes, then the profile; the entire replacement and version advance commit together.
A concurrent first save is serialized by the account lock. Stale versions return 409 `profile_conflict`.

The document has basics (name/headline/city/contactEmail/phone/links), summary, education, typed experience,
projects (links/tech stack/bullets/team size), skills, achievements, certifications, publications, availability,
preferences and an optional experienceOverride. Collections retain order; a PUT is a whole-document explicit
replacement. Missing root sections normalize to empty objects/arrays. Partial entries are allowed. The UI never
autosaves, persists drafts to browser storage, or shows a completed imported profile. All edits are held in the
page until Save profile. A conflict retains the draft and opens a review of the latest server version, with an
explicit replace-draft action. Backend save failures retain the draft and never claim Saved. Load failures show
no editable blank replacement. Pagehide removes personal DOM/state; persisted pages reload. Session rechecks
on visibility/focus hide the document until validation. An unavailable recheck holds the draft in memory and
requires retry; ended/changed sessions destroy it. Account signout also broadcasts a same-origin ephemeral
notification so an open editor clears immediately.

Experience uses **inclusive calendar months**, not fabricated days. Full-time month sets are unioned so overlap
counts once; internship month sets are a separate union. Ongoing periods end at the injected server clock's
current month. Any period without a start or without either end/current is unknown, contributes zero months,
and appears in the unknown-period count. Contract/freelance are excluded from both totals. Years round to one
decimal (months/12, nearest tenth). At 2026-11-05: Jan–Dec 2024 + Jul 2024–Jun 2025 = 18 full-time months;
Oct 2026–current adds 2 = 20 = 1.7 years. Jan–Jun 2023 internship = 6 = 0.5 years. An unknown interval does not
add anything. A numeric override from 0 through 80 supplies effectiveYears without changing calculated months,
unknown counts or internship years; null/blank restores the calculation. Dates are ISO `YYYY-MM` for section
periods and `YYYY-MM-DD` for availability/awards/certifications/publications. Years are bounded 1950–2100;
experience cannot extend into the future, end before start, or combine an ongoing flag with an end month.

Completion has four equal advisory checks (25% each), computed exclusively by the API:

- Basics: nonblank name, headline and current city. Optional contact email/phone are not required.
- Background: education with nonblank institute+degree, **or** experience with company+role+type,
  **or** a project with title+one-line description. Placeholder/whitespace-only entries do not count.
- Skills: at least five distinct canonical/custom entries in the main skills section. Aliases deduplicate;
  project/experience stacks do not silently inflate this number.
- Preferences: at least one stable target role, job type and work mode, plus a meaningful preferred location or
  explicit remote-India choice. Other preference fields remain optional.

Completion never blocks browsing and never creates a default search or claims matching is live. The display
labels its checks and experience as values from the last saved profile, so edits are not misrepresented.

The Worker bounds **profile PUT only** at 256 KiB, streamed before forwarding. The API independently reads at
most 256 KiB + 1; excessive bodies return 413. Auth retains its 8 KiB proxy cap. JSON nesting is limited to 20;
strings/arrays/objects/numbers/enums/links are independently checked, duplicate JSON keys/trailing input rejected.
The normalized document and its exact PostgreSQL JSONB text representation also stay within 256 KiB; the latter
is measured before INSERT so JSONB structural whitespace cannot turn an oversized save into a constraint error.
Main/stack skill lists <=200, repeated education <=30, other repeated sections <=40, links <=10, bullets <=30
of <=1000 characters; summary <=5000. URLs require absolute http(s), a hostname, no embedded credentials,
backslashes or whitespace. Ownership is never accepted from the client. DTOs contain no auth secrets and no
personal body is logged. Invalid/stale/oversized saves cannot partially replace an existing profile.

Catalog provenance: `tools/export-profile-catalog.go` is copied to a temporary **CI-only** command below
`crawler/` to import the existing Go internal package. It calls `skills.LoadExtraction().Skills()` directly and
extracts all 31 stable IDs/names/domain memberships from TAXONOMY. The generated resource records SHA256 of
all six non-test skill source files plus TAXONOMY. Actions regenerates it and requires a clean diff; the jar
packages the committed resource. No crawler source/runtime changes and no access to real `jobs.skills` occur.
Canonical string names are the keys, never new serial table IDs. Explicit canonical selections take precedence;
otherwise exact aliases resolve in the classifier-first source order. Ambiguous English-word heuristics apply
to **job-text extraction**, not a user's explicit skill selection. Unknown names require explicit Custom and
stay marked separately. Known names/aliases submitted as custom still normalize to canonical, preventing duplicate
counting. Source categories are preserved; UI groups can be edited independently and include electronics.

This is a catalog of **2,005**, not a claim that an eventual 2–3k target is complete: 161 frozen classifier
entries plus extraction entries. Category coverage: language 30, framework 24, concept 17, database 16,
data 292, cloud 372, ML 13, tool 14, hardware 12, security 6, software 309, certification 228,
tools 329, chips/electronics 343. Exact source aliases are present in the API response and searchable in the picker.

## Resume import (04c)

`POST /api/profile/resume` is the only binary mutation: raw `application/octet-stream`, maximum
2,097,152 bytes (2 MiB), sniffed by content. The same session, exact Origin and bound CSRF checks apply.
Restricted/locked/expired/revoked sessions have no access. GET lists only the signed-in user's private-copy
metadata and `storageEnabled`. DELETE `/api/profile/resume/{uuid}` deletes an owned private copy; it leaves
the profile intact. Every response is private/no-store. No filenames, content or extracted text are logged.

PDFBox 3.0.8 / POI 6.0.0 extract text on the API host. PDF limits: 20 pages, 8 MiB memory-only scratch cache,
2 MiB input, 128 Ki characters, bounded random-access reads/seeks. BoundedPdfParser replaces
read-side stream views with lazy bounded decoding (PDFBox scratch settings do not cap those buffers):
2 MiB per decoded stage, 8 MiB aggregate decoded work, at most four text codecs and 512 streams;
image codecs are not invoked for text extraction. Oversized predictor parameters are rejected. DOCX preflight bounds 128 zip entries,
2 MiB per entry, 8 MiB total expanded, 100:1 expansion above 100 KiB, macros/entities/embedded content;
POI has independent zip and array limits. Before POI constructs objects, secure SAX checks all XML:
20,000 elements in total, depth 40, 64 attributes per element, bounded attribute/text lengths, no DTD/entities. No rendering, OCR, fetching external relationships or AI.
DOCX page metadata, inline/rendered page breaks, paragraph breaks and paragraph count are bounded; no claim to compute Word's rendered page count.

One parse is admitted at a time, without a queue; busy returns 503 with Retry-After 2. The five-second
future timeout interrupts extraction. A timed-out task retains its slot until it actually exits; repeated
requests cannot add threads. Java cancellation is cooperative: an uncooperative library call can quarantine
the single import slot until process restart. It cannot create a growing parser pool. A hard process-level
heap/time boundary would require the owner-approved child-JVM change discussed during implementation.
Tomcat raw-body reads time out after five seconds. Per-user, DB-backed upload admission allows ten attempts
per hour, including rejected files and optional-copy requests; failed parsing/storage does not refund attempts.
The limiter stores one row per user and resets the fixed window on the next attempt.

POST returns `{profile,sections,message}` with eight counted content sections; basics/contact, availability and
preferences remain additional editable cards. Explicit aliases resolve through the shared catalog; unknown
skills are marked Custom. Dates are parsed only with month precision when present. Ambiguous entries stay
Check this; unspecified facts stay empty. Basic labelled contact details, tables, dates, education, experience,
projects, skills, awards, certifications, publications and availability are supported by conservative rules.
This is synthetic fixture coverage, not accuracy evidence on real people's resume layouts.

The browser retains the selected File and draft only in page memory. Review shows Found / Check this / Empty,
all fields editable in the existing editor. Existing profiles default to Keep mine per section, with Use resume
and Add resume items for lists. Nothing autosaves. “Looks good — save profile” uses the same versioned profile
PUT; conflicts preserve the draft. Closing/leaving/revoking the session clears file references and draft.

After a successful PUT, checked consent triggers another binary POST with `?saveVersion=N`. The API checks
the owned current saved version before retaining bytes. No abandoned upload is stored. Keys are random under
`resumes/{userId}/{uuid}`; no public URLs/download route/ACL. Maximum five private copies per user. Metadata (pending/stored state included) is
committed before external PUT so ambiguous/failed external writes still have an owned deletion handle. On a
storage error, the UI distinguishes a saved profile from an unconfirmed copy and offers retry/delete. DELETE
removes the object first and metadata second, allowing a retry after interruption. External PUT/state update and delete serialize
on the same account lock (S3 deadline five seconds), preventing deletion from orphaning an in-flight write. Storage outage/off mode
cannot falsely claim that an existing object was deleted. Turning storage off does not delete old objects;
reconfigure the original backend to delete them. Private storage is operationally opt-in; no bucket was created.


## Resume accuracy rules (04d-a; D-056 / D-057)

The document schema is unchanged. Extraction reads PDF URI link annotations and DOCX hyperlink relationship
URLs beside their source line, as well as plain-text http(s) URLs and common bare profile/repository URLs.
No relationship or URL is fetched. `mailto:` fills contactEmail, `tel:` fills phone; an unlabelled `+91-…`
number also fills phone. Only absolute safe http(s) links enter link arrays. Host labels cover LinkedIn, GitHub,
GitLab, LeetCode, Codeforces, Code360, Kaggle and HackerRank; a personal-site root defaults to Portfolio and
other path anchors keep their visible label. Links are deduplicated and capped at ten per existing list.
A repository link in a project block belongs to that project's links, not basics.

Heading normalization ignores case and punctuation and equates `&` with `and`. Experience aliases include
work/professional experience, employment, internships, contract work, contract & freelance work, freelance and
work history. Achievements accept awards, awards and achievements, achievements & awards, honors/honours and
accomplishments; projects accept personal/academic/key projects; summary accepts profile/objective/about.
Skill category labels such as LLM & ML are never inferred as section boundaries.

Pipes or spaced dashes separate clear entry headers. Dates, grade/coursework, project links and stack lines
stay with their entry; new headers and achievement bullets start entries. Education separates institute,
degree, parenthesized branch, dates, grade and coursework. Experience separates company/role/type and dates;
type comes from the current header, so Contract (previously Intern) stays contract. Projects separate title,
oneLiner, date ranges, stack, links and bullets. Two-column skill rows retain their category/value boundary;
category cells are removed and values become flat canonical/custom skills. Achievement bullets become items.

Only stated months populate month fields. A year-only education range is retained in coursework as
`Check this: …` (education has no generic notes field); Present marks expectedGraduation. Year-only project or
experience dates remain editable in bullets. Unparsed continuation lines stay in coursework/bullets/description.
Recognized unsupported sections (e.g. volunteering/references) and unknown uppercase heading blocks are
retained in an explicitly marked unclassified-text part of summary, rather than inserted into a preceding
project/experience entry. Structured sections remain Check this; simple summary/skills are Found, absent
sections Empty. The count includes exactly the eight states returned by the parser. No accuracy claim is made
for unseen layouts, rotated PDFs, complex independent page columns, scans or ambiguous headings.

04c guards, parser executor/timeout, quota, byte zeroing, ownership and logging are unchanged. Added hidden
link text shares the 128 Ki-character writer budget. PDF annotation processing is capped at 512 annotations
and 2,000,000 glyph/annotation comparisons, with interrupt checks; labels are bounded and targets <=2048
characters. Existing PDF decoded-stream and DOCX ZIP/XML budgets apply before reading targets. No dependencies
were added. API source contains no accented resume copy; existing synthetic 04c fixture text is unchanged.
