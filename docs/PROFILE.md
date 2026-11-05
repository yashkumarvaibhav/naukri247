# Manual profile contract (04b)

2026-11-05. PR-1 / PR-2 / completion portion of PR-5. Resume import and SF-2 remain separate.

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
