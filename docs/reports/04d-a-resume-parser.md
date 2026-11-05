# 04d-a — resume parser accuracy

## Progress

2026-11-06. Implemented on `task/04d-a-resume-parser`, based on
`6f6d43f63f9ca16122344ac8eb038ae4cb827239`. Ready for orchestrator audit after the final push's
API/web/crawler CI workflows finish. The implementation handoff records the final SHA and exact run URLs.
No merge, deployment, live resume upload, production data access or resource creation.

All execution, fixture generation, formatting and tests run in GitHub Actions. The laptop was used only
for reading/editing files, git, GitHub CLI, and downloading small CI source/test-report artifacts.
No local Java/Go/Node toolchain, database, browser, crawler, test suite or install was run.

## Changes

`ResumeExtraction` reads PDF URI annotations against the text's page coordinates and DOCX hyperlink
relationship targets beside their original source line. It never dereferences a link. A project-title link
therefore stays in that project's block. `mailto:` and `tel:` supply contact fields. Plain visible URLs and
common bare profile/repository URLs are supported. Familiar hosts get LinkedIn/GitHub/GitLab/LeetCode/
Codeforces/Code360/Kaggle/HackerRank labels. A personal-site root defaults to Portfolio; other path anchors
retain visible words. Safe http(s) arrays deduplicate and stop at ten links. Unsafe protocols, credentials,
malformed/overlong URLs and whitespace targets are discarded.

Heading matching normalizes case, punctuation and `&`/`and`. Added contract/freelance, professional/work
history, awards/achievements/honors, personal/academic/key project and about aliases. Known boundaries stop
previous sections. Unsupported heading blocks are retained as explicitly unclassified text for review.
Skill category cells, including LLM & ML, are excluded from the flat list. PDF extraction preserves large
horizontal category/value gaps across PDFBox's separate word callbacks; DOCX retains table-row cells.

Entry headers split education, experience and projects. Date/grade/coursework/stack/link lines remain inside
the entry; award bullets start separate achievements. Month ranges populate ISO month fields. Year-only
ranges remain text: education has no notes field, so its coursework contains `Check this: …`; experience/
project notes use bullets. No January/December date is fabricated. Experience type uses the current header
excluding the company name and historical “previously Intern” parenthesis. Historical header text is retained
in a Check this bullet. Ambiguous continuation text remains editable. Structured sections conservatively stay
Check this; straightforward summary/skills are Found, missing sections Empty; the API message counts those eight
states. API source has no accented resume spelling. The web copy belongs to parallel 04d-b and is untouched.

`docs/SPEC.md`, `docs/PROFILE.md` and `docs/TRACEABILITY.md` document the contract. No schema, dependencies,
`web/`, crawler source, controller/admission, parser executor, quota or storage changes. The initial ops path-filter extension was reverted in the audit fix round; API/web/crawler are the required
exact-SHA gates.

## Synthetic field evidence

`ResumeAccuracyFixtures` generates every binary in CI. All identities are fictional; `example.test` is reserved
and phone numbers use zero placeholders. The one-page PDF has contact words with hidden link targets, an
unlabelled +91 phone, a two-column skills table, CONTRACT WORK and AWARDS AND ACHIEVEMENTS. The DOCX uses
hyperlinks, tables, Contract & Freelance Work and Achievements & Awards. The single-column Morgan fixture uses
About / Academic Background / Professional Experience / Academic Projects / Honors and plain visible URLs.
It is exercised as both a PDF and DOCX. The original 04c fixture sources/tests are unchanged.

The following values are asserted in tests; “PDF + DOCX” means the same assertions run on both binaries.

| Field | Annotated River PDF + hyperlink River DOCX | Plain Morgan PDF + DOCX |
|---|---|---|
| Name | River Example | Morgan Sample |
| Contact email | river@example.test; DOCX visible anchor is Email | morgan@example.test |
| Phone | +91-0000000000; PDF visible number / DOCX tel anchor | +91-0000000001, unlabelled |
| Basics links | Five exact URLs and labels: LinkedIn, GitHub, LeetCode, Codeforces, Portfolio | GitHub user page and personal site; direct/extracted profile parity |
| Summary | Builds fictional search tools. | Fictional embedded engineer.; parity |
| Education entries | Two entries; date/grade line creates no extra entry | One entry; parity |
| Institute / degree / branch | Sample Institute / BTech / Computer Science; Sample College / Diploma / Electronics | Demo University / MSc / Electronics; degree asserted, complete profile parity |
| Education start / end | Year-only first entry has neither; second 2021-07 / 2024-06 | 2023-01 / 2025-03 |
| Expected graduation | true for 2025–Present | Not invented; profile parity |
| Grade | 9.52 and 88% | 8.7; parity |
| Coursework | Algorithms, Networks, plus retained Check this year range | Signals, Circuits; first course asserted, parity |
| Experience entries | Two; neither appears in projects | One |
| Company / role / type | Sample Labs / Software Engineer / contract; Sample Studio / Developer / freelance | Demo Devices / Firmware Engineer / full_time; type asserted, parity |
| Experience start / end | 2026-07 / 2026-08; ongoing second starts 2026-09 | 2025-01 / 2026-10 |
| Ongoing | true for second entry; no end fabricated | Unstated; parity |
| Experience bullets | Built a synthetic API.; Maintains a fictional demo. | Shipped a fictional board. |
| Experience location / mode / stack | Sample City / remote / Python (Git also retained) | Unstated; parity |
| Project entries | Exactly Atlas and Beacon; no contract job | Sensor Kit |
| Title / one-liner | Atlas / A fictional search index; Beacon / A sample dashboard | Sensor Kit / A fictional sensor |
| Project start / end | 2023-01 / 2025-03 and 2026-07 / 2026-08 | 2024-07 / 2024-08 |
| Project links | Exact atlas bare-text repository and beacon annotation/hyperlink repository; neither in basics | Exact sensor repository URL |
| Project stack | Python + PostgreSQL; Java + React | C + Python; C asserted, profile parity |
| Project bullets | Indexed fictional records.; Rendered synthetic metrics. | Measured synthetic signals.; parity |
| Flat skills | Python, Java, PyTorch, TensorFlow, Git, FictionalTool; no category names; custom flag asserted | Five skills; complete profile parity |
| Achievements | Exactly two separate award bullets and exact titles | Fictional hardware prize |
| Certifications / publications | Empty | Sample safety certificate / Sample signals paper |
| Section states / count | Found skills, Check this experience, Empty certifications; message 6 of 8 | Same states after each extraction as direct rules |

The original 04c case still covers all eight sections, canonical/alias/custom skills, internship, month ranges,
project role/teamSize and noticeDays. A complete direct-text/extracted-profile comparison also checks that
fixture (allowing only its existing PDF helper's intentional résumé→resume summary substitution).

Additional boundary tests cover every requested heading alias, unknown-section preservation, skill sub-labels,
inline date headers, URL/date-bearing bullets, year-only dates, company names such as Intern Labs that must
not imply employment type, unsafe links, link labels/deduplication/caps and hidden-target resource budgets.
A new real HTTP/Postgres integration case uploads each rich binary, verifies no profile or private copy was
created by parsing, explicitly PUTs its draft, and checks saved education/project-link/experience values.

These are authored regression fixtures, not measured accuracy on real or independent unseen resumes. The
owner's real file was neither obtained nor committed.

## Validation and reproduction

The code checkpoint `59f3a36` passed **88 Java tests, 0 failures/errors/skips**, including the new HTTP save
round trip. JUnit totals were read from the Actions artifact; nothing was rerun locally. CI formatting is
copied back from Actions before the final push. The final handoff separately verifies API/web/crawler workflows
on the exact final SHA, including the report/formatting commit. Find those runs with:

```sh
git rev-parse HEAD
gh run list --branch task/04d-a-resume-parser --limit 12 --json databaseId,workflowName,headSha,status,conclusion
```

Validation performed by repository workflows:

- API: `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`; fresh PostgreSQL 18
  V001–V004 migrations, non-superuser role/isolation checks, catalog parity, production-JAR checks, Java format
  clean-diff gate. `ResumeAccuracyTest` (2), `ResumeBoundaryTest` (6), unchanged `ResumeRulesTest` (3),
  `ResumeExtractionTest` (7), `ResumeParserTest` (3), `ResumeStorageTest` (3), plus account/profile integration
  and other existing tests, for 88 total.
- API connected browser stages: `npm run test:browser -- --output=test-results/connected`; production Worker
  `npx playwright test browser/resume.spec.ts browser/accounts.spec.ts browser/profile.spec.ts browser/private-jobs.spec.ts browser/origin-alias.spec.ts browser/preview.spec.ts browser/privacy.spec.ts --output=test-results/production-connected`;
  both outage-session setup/stopped-API stages. All are CI-only, using the unchanged web tree and fake providers.
- Web: the existing locked-CLI, release-policy, type/build/unit/browser workflow, unchanged.
- Crawler: the existing vet/staticcheck/gosec/govulncheck/race-test/build workflow, unchanged.
- Ops: the existing shellcheck, retention, heartbeat and PostgreSQL backup/restore drill workflow; fake local
  services/storage, no provider credentials.
- Laptop: `git diff --check`, branch/status/log/diff inspection, small commits and pushes, `gh run list/view`,
  `gh run download` for formatted source and JUnit XML, reading/summing XML report attributes. No test execution.

Current workflow evidence is available through the [branch's Actions runs](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F04d-a-resume-parser).
Exact final-SHA URLs are included in the implementation handoff to avoid referring to an earlier green SHA.

## Safety and remaining limits

04c 2 MiB upload / 20 pages / 128 Ki characters, bounded PDF decoded streams/scratch/read work, DOCX ZIP/XML
expansion/structure/page/paragraph caps remain. Hidden link targets share the bounded writer. New limits:
512 PDF annotations per document, 2,000,000 glyph/annotation comparisons with interruption checks,
2048-character targets and bounded anchor labels. No fetching, OCR, rendering, AI or new dependencies.
Five-second cooperative timeout, one parser slot retained until work exits, ten attempts/hour, authenticated
ownership/Origin/CSRF, private/no-store responses, no content logging, and finally-block byte zeroing are unchanged.
The existing uncooperative-library-call quarantine limitation remains documented in PROFILE.md.

Complex independent columns, rotated PDF text/link geometry, images/scans, arbitrary unknown headings and
ambiguous entry layouts can still need manual correction. Personal-domain versus shared-site labels are best
effort and editable. Year-only education text in coursework is an intentional schema-compatible review fallback.
Partial fields never imply a complete or saved profile. Live owner verification and rollout are still separate
orchestrator tasks; no merge or deployment was performed here.


## Fix round — 2026-11-06

Audit requested two small corrections. Restored both ops workflow path filters exactly to
`['ops/**', 'docs/BACKUP.md', '.github/workflows/ops.yml']`; ops is not required for API changes or this release
gate. Narrowed Code360 labels to `naukri.com/code360` and its child paths, plus `codingninjas.com`. Other
naukri.com links retain the visible anchor word (host fallback only if no visible word exists).
`ResumeBoundaryTest.code360LabelRequiresItsNaukriPathOrCodingNinjasHost` asserts the Code360 root/profile and
Coding Ninjas positives, ordinary Naukri profile/root negatives and a lookalike path negative, preserving URLs.
The additional boundary test brings the Java suite to 89 tests. Validation remains CI-only; exact final-SHA
API/web/crawler results and run URLs are recorded in the fix-round handoff. No merge or deployment.
