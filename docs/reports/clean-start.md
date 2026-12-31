# Career description starts

## Progress

- Branch: `task/clean-start` (from `task/release-next` at `628ef161`)
- Tests-first commit: `38b2b234` (`crawler/internal/store/clean_start_test.go`)
- Implementation commit: `76ac556c` (`crawler/internal/store/clean_start.go`, `crawler/internal/store/apply.go`)
- CI run: pending

## Part 1: Placement and effects

* `cleanCareerStart(plain, p.Title)` runs in `Store.materialize` (`crawler/internal/store/apply.go`) immediately before `cleanCareerText(plain)`, only when `p.HasPlain` and `p.careerPage` are true.
* Identity, source lookup, duplicate detection, extraction, role/skill classification, dates, and apply links continue using the original `p.Plain` (never mutated).
* If Part 1 makes a cut and the combined output after `cleanCareerText` has fewer than 200 runes, Part 1 is reverted and `cleanCareerText(before)` is used instead.
* When Part 1 makes no cut, `cleanCareerText` behaves identically to before.
* No migration, no employer list, no changes to scoring, dates, roles, skills, API, web, workflows, or dependencies.

## Part 1: Rules

`cleanCareerStart` scans only a bounded leading window (`maxStartScan = 5000` bytes) and may chain up to 4 consecutive recognized chrome blocks at the start of the text (covering stacked patterns such as cookie banner + nav strip, or skip header + chat widget, or QR app popup + OTP login modal), handling single-line, multi-line, and mixed text:

1. **Skip-to-content / header search** (`cutSkipHeader`): starts with `Skip to [main/the] content|main|navigation|jobs?|footer` or `Toggle navigation`. Advances through non-protected header text to `Close [this] search [box]`, or to bare `Search [Search]` directly followed by the job title or a job heading. Stops before any protected veto (for example, a walk-in address).
2. **Cookie / consent notice** (`cutCookieNotice`): starts with a cookie heading or consent sentence (e.g. `Cookies on <host>`, `We use essential cookies...`), walks cookie-related sentences/headings only, and requires both a cookie sentence and an explicit consent action button (`Accept`, `Reject`, `Decline`, `Allow all`, `Save/Confirm choices|preferences|settings`, `Accept additional cookies`, `Hide this cookie message`, etc.). Stops and keeps the text if any unit hits a protected veto (e.g. `Apply by 10 May.`).
3. **Chat / AI assistant widget** (`cutChatWidget`): starts with `ASK EXPERT`, `Ask an expert/AI/assistant`, `Chat with us`, `AI Assistant`, `Virtual assistant`, `Live chat`, etc., and requires a chat UI corroborator (`What are you curious about?`, `or press enter`, `Failed to send`, `Please try again`, `Type your question`, `AI-generated`, `Start a new chat`, etc.) before any veto or the job title. Advances past trailing punctuation, 2-letter language codes (`EN`, `DE`, ...), chat controls (`Retry`, `Close`, `Sending...`), and short suggested questions ending in `?`.
4. **QR app-download popup** (`cutAppDownload`): starts with optional `×`/`x` and `Scan [the] QR code` / `Download [our/the] app` / `App Store` / `Google Play`, requires an app-download cue, and consumes only known app-banner UI tokens.
5. **Login / OTP modal** (`cutLoginModal`): starts with optional `×`/`x` and `Login` / `Sign in` / `Login / Register` / `Welcome back`, consumes only known auth form tokens (`Mobile Number *`, `Email Id *`, `Send OTP`, `OTP *`, `Resend OTP`, `Verify`, `Submit`, etc.), and requires at least 2 control tokens plus a strong auth cue (`OTP`, `password`, `Send OTP`, etc.).
6. **Current Openings sidebar/list** (`cutCurrentOpenings`): starts with `Current Openings` / `Open Positions` / `Job Openings` / `Available Positions` / `All Openings` / `Open Roles`. Removes either (a) an exact repeated `<heading> <list> <heading> <list>` block with no sentence punctuation or veto signals, or (b) a multi-line list containing `p.Title` (at least 2 words) plus at least one other role item, stopping right before the repeated `p.Title` (or a job-type label such as `Full-Time Position` immediately before `p.Title`).
7. **Phone / copyright / contact & quick-enquiry form** (`cutContactHeader`): starts with a phone number, non-job email, `(c)`/`©`/`copyright` + year, or contact greeting/enquiry header (`Hello, We are happy to see you!`, `Quick Enquiry`, etc.). Requires either a copyright notice with `(c)`/`©`/`All Rights Reserved` or a contact form cluster (at least 2 distinct fields with `*`/`:` or a contact button such as `Quick Enquiry`, `Send Message`, `Submit`). Rejects job-contact emails (`hr@`, `jobs@`, `careers@`, `recruitment@`, `talent@`, `hiring@`, `resume@`). Consumes trailing breadcrumbs (`careers`, `job`) without clipping `p.Title` or job headings.
8. **Navigation strip** (`cutNavStrip`): starts with `Home`, `Menu`, `Open Menu`, `Main Menu`, `Navigation`, or `About Us` (not `About Us:`). Requires both an offering landmark (`About Us`, `Services`, `IT Services`, `Solutions`, `Products`, `Industries`, etc.) and a careers/contact landmark (`Careers`, `Contact Us`), ends at a nav terminator without clipping `p.Title`, and rejects prose (`?`, `!`, sentence-ending `. `, prose phrases, lines > 65 chars / > 7 words in multi-line text, or 5+ consecutive lowercase non-connector words in single-line text).

### Safeguards

* **Protected veto** (`firstProtectedOffset`): blocks cutting across applicant outage/scam notices, posting/closing dates, deadlines, job/req/ref IDs, pay/salary/CTC/stipend/`₹`, shifts, walk-in addresses, `Location:`/`Experience:` lines, role/duty headings, employer introductions (`founded in`, `about our/the company`, `we are a ... company`, `we build/develop`), application email instructions, `hr@`/`jobs@`/`careers@`/`recruitment@`/`talent@`/`hiring@`/`resume@` addresses, and non-Latin text.
* **Job start anchor** (`isStartAnchor`): a cut is committed only if the remaining text begins with `p.Title`, a job/notice/metadata heading, a role-title line (not a question), a real job/employer sentence, or protected metadata within the first 200 bytes.
* **Minimum length & never drop**: if fewer than 200 runes would remain (or `p.Title` would be dropped), the original text is returned unchanged.

## Examples

| Input shape (shortened) | Result |
|---|---|
| `Skip to content info@example.com 1 Broadway, Cambridge Search Search Close this search box Senior Developer ...` | Cut through `Close this search box`; starts at `Senior Developer ...` |
| `ASK EXPERT EN EN DE What are you curious about? \| or press enter Can you integrate X...? Failed to send. Please try again. Oracle EBS Consultant Experience: 12+ Years ...` | Cut through `Failed to send. Please try again.`; starts at `Oracle EBS Consultant ...` |
| `Cookies on example.com We use essential cookies to run this site. With your permission we also use analytics cookies ... Accept Reject Backend Engineer ...` | Cut through `Accept Reject`; starts at `Backend Engineer ...` |
| `x Scan the QR code to download the App ... x Login Mobile Number * Email Id * Send OTP OTP * Verify Submit Senior Developer ...` | Cut QR popup + OTP modal; starts at `Senior Developer ...` |
| `Home About Us IT Services AI Infrastructure Cloud & IT Solutions ... Careers Contact Us Careers Senior Cloud Engineer ...` | Cut through final `Careers`; starts at `Senior Cloud Engineer ...` |
| `+1 (317) 701-3647 (c) 2010 - 2026 Example. All Rights Reserved. Hello, We are happy to see you! Name * Email * Phone Message Quick Enquiry careers job Software Engineer ...` | Cut through `careers job`; starts at `Software Engineer ...` |
| `Current Openings Java Developer Embedded Developer Current Openings Java Developer Embedded Developer Full-Time Position Java Developer ...` | Cut repeated list; keeps `Full-Time Position Java Developer ...` |
| `Notice: our recruitment system has an outage. Please email your CV to jobs@example.org. Backend Engineer ...` | Kept unchanged |
| `Skip to content ... Close this search box Notice: our recruitment system has an outage. ...` | Cut header only; keeps `Notice: ...` |
| `Walk-in Drive: ...`, `Posted on: ...`, `Ref: ENG-...`, `Location: ...`, `Salary: ₹18–25 LPA`, `Night shift ...`, `Example Corp is a leading ... founded in 2015.` | Kept unchanged |
| Cookie notice + 199-rune body | Kept unchanged |

## Part 2: Employee stories without story cues (left out)

Part 2 asked whether cards of the form `"Angela Roberts | Senior Consultant, Example Ltd"` can be rejected when the card has no other sign of a story, while keeping `"Developer | Java | Pune"`, `"Java Developer | Example Ltd"`, `"Business Analyst | Bangalore | Example Money"`, and `"Data Engineer, Example Ltd"`.

**Left out — no safe rule is possible right now:**

1. `careerpage` does not receive the employer name: `platform.Board` carries only `Token`, `Tenant`, `Site`, `WD`, and `careerpage.Source` is given no company name from `crawl/run.go`. Inferring it from `<title>` or the host is fragile across legal suffixes, brands, and subsidiaries (e.g. `Example Ltd` vs `Example Money`).
2. Without a story cue on the card (class/id/heading/link/first-person prose), the only difference between `"Angela Roberts | Senior Consultant, Example Ltd"` and a real posting such as `"Cloud Security | Senior Consultant, Example Ltd"`, `"Morgan Stanley | Java Developer, Example Ltd"`, `"John Deere | Embedded Engineer, Example Ltd"`, or `"Gift City | Senior Consultant, Example Ltd"` is whether the segment before `|` is a person's name rather than a practice, team, client, product, or unlisted locality.
3. A fixed name list would miss many Indian and global names while falsely matching real clients, surnames, products, technologies, and cities (e.g. `Morgan`, `Grant`, `Taylor`, `Baker`, `Maya`, `Julia`, `Ruby`, `Dev`).
4. Silently dropping a real card breaks listing integrity and can affect list counts or completeness checks.

Per the task instructions, `crawler/internal/platform/careerpage/stories.go` was left unchanged.

## Verification

Tests ran only in GitHub Actions (`crawler (task)` workflow, Go 1.27.5). Local checks were limited to editing files and `git` commands (no builds or tests run on the laptop).

- Pending push and CI run ID.

## Open points

- Existing stored career descriptions are not rewritten retroactively; cleaning runs when fresh bodies pass through `Store.materialize`.
- Single-line `Current Openings` lists that do not repeat the heading or list are intentionally kept (only exact repeats or multi-line lists containing a multi-word `p.Title` followed by `p.Title` or `<job-type>\n<title>` are cut).
- Unusual chat phrasing without a known UI marker, heavily customized contact forms, or navigation strips longer than 2,000 bytes are intentionally kept rather than risking a false cut.
- `cleanCareerStart` was verified on synthetic texts only (no live requests, database, or private sample data). Live precision/recall and non-race real-world latency should be checked in a later audit if desired.
- Part 2 remains open unless a reliable signal (e.g. employer metadata plus explicit editorial/card structure) is introduced.
