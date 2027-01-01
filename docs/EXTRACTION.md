# naukri247 — what we extract from every job posting

_v0.1, 2026-11-03 (D-035). Goal: capture **every useful fact the posting actually states**, accurately, so filters,
matching and the tech classifier (`docs/TAXONOMY.md`) work well. Never invent: if the posting doesn't say it, the
field is empty, not guessed. IDs (EX-…) are referenced by prompts, audits and `docs/TRACEABILITY.md`._

## 1. How extraction works

1. **Sources, in order of trust:** the job board's structured fields (API) → the JD text → the title → the company
   registry (company-level facts, not from the JD).
2. **JD section splitter (EX-0)** — first, split the plain-text JD into: about the company · responsibilities ·
   **requirements (must-have)** · **preferred (nice-to-have)** · benefits/perks · hiring process · eligibility ·
   other. Uses headings and common phrasings ("What you'll do", "Must have", "Good to have", "Qualifications",
   "Who can apply", "Perks"). The classifier and experience reader keep the shared split. EX-15 uses a separate heading pass.
3. **Layer A — rules in the crawler (now):** deterministic extractors with tests for everything with clear patterns.
4. **Layer B — open-source model on Mudit's GPU (next, M2):** a free local model reads the JD and returns JSON for
   the fields rules miss or mark low-confidence; validated against a schema; **cached by `description_hash`** so each
   JD is read once; nightly batch; **public job data only**. Layer B never overrides an API field.
5. **Every extracted value carries** `source` (api / rules / duties / model) and `confidence` (high / medium / low). The site
   shows medium/low values with a small "from the description" hint; filters use only high/medium.
6. **Quality bar by reliability tier** (precision on the orchestrator's hand-labelled sample — same benchmark file as
   the classifier, extra columns; coverage reported per field in each crawl report):
   - **Tier A — copied from the job board's structured fields** (title, IDs, apply URL, structured location, posted
     date where exact, department/team, Lever/Ashby workplace type, Ashby compensation, structured employment type):
     **≈100%** — exactly what the employer entered. Errors only where the employer mislabels.
   - **Tier B — clear patterns in the text** (INR salary/stipend when stated, experience years when numeric, education
     level/branch, CGPA/% cut-offs, batch years, bond, notice period, shift, languages, openings, apply-by date, skills
     mentioned): **≥ 95%**.
   - **Tier C — needs judgement** (seniority across companies, required vs preferred without headings, work mode from
     prose, sub-domains, benefits tags, hiring process, agency detection, tech/non-tech for vague titles): **≥ 85–90%**,
     always shown with a "from the description" hint; the model layer (Layer B) aims to lift these.
   - **Not extractable — never guessed:** pay that isn't disclosed, true work-from-office policy when unstated, exact
     posting date behind Workday's "30+ days ago", which city a multi-city role sits in, the real employer behind
     "a leading MNC", ghost/evergreen postings (only *signals* like age and reposts), visa sponsorship when not
   mentioned, team culture, interview difficulty, company size/funding (comes from company data, EX-36), and text
   inside scanned-image attachments (needs OCR, later). Absent means **"not stated"**, never "no".
   **D-077, D-083 and D-084:** explicit JD eligibility can map to a 0–1 years filter bucket with the original cue
   in `details.employer_early_career_cue`. The numeric employer marker is reserved for numeric statements.
   When employer experience is missing and cues agree, a calibrated title cohort may store a band in
   `details.suggested_experience` with the exact label `Naukri24x7 suggested`. The suggested band stays
   outside the experience filter columns. Titles supply no compensation values.
7. **Users can report wrong details** ("Report incorrect info" on the job page) — reports feed the benchmark and fixes.

## 2. Fixes to current extraction (from the 2026-11-03 review)

| ID | Problem seen | Fix |
|---|---|---|
| EX-F1 | Work mode says **onsite for 96%** (defaults to onsite whenever a city is listed) | Only set onsite/hybrid/remote when the API or JD states it (incl. "3 days in office" → hybrid, `office_days=3`); otherwise `unknown` |
| EX-F2 | **84 of 90 salaries are USD** ranges pasted from US pay-transparency text | Keep only salaries that apply to the India role (INR, or stated for India); foreign ranges stored as `foreign_pay_range` and **never shown as the salary** |
| EX-F3 | Skill **"Go" on 698 jobs** — matches the English word "go" | Ambiguous aliases (Go, R, C, Rust, Spark, Swift, Dart, Ruby…) need context (e.g. "Golang", "Go language", next to other languages, in a skills list) |
| EX-F4 | Department/team used but **not saved** | Store it (`department`, `team`) |
| EX-F5 | Experience found for only **34%** | More patterns: "minimum/at least N years", "N–M yrs", months, "N+ years of experience in …", "fresher", per-skill years |
| EX-F6 | Skill list has only **155 skills** | Use the shared registry below with unique aliases and taxonomy sub-domain IDs |

### Skill registry, version 8 (EX-F3, EX-F6, EX-15)

Edit [registry.json](../crawler/internal/skills/registry.json) to change the vocabulary.
Keep the assigned ID when renaming a skill. Retain every earlier name of the same skill as
an alias and never reuse the ID. A canonical name or alias has one owner after case,
punctuation and whitespace normalization. Keep product punctuation such as `C++`, `C#`,
`.NET` and `PL/SQL`. Use a distinct entry for a distinct technology, such as Trino and Presto.
Include searchable technologies, technical practices, standards and certifications.
Exclude occupations, employers, degrees, personal qualities and generic nouns.

Each row has Name, Category, Aliases, ID, Kind, Families and Implies. Families use
[TAXONOMY](TAXONOMY.md) sub-domain IDs. A general skill like Git can have none.
Implies contains only direct, high-confidence skill IDs. Both are metadata only.
A mention of EKS produces AWS EKS alone. Matching receives no extra credit for AWS or Kubernetes.

For prose, qualify ambiguous spellings in Context. Near is an alternative list of cue
expressions with up to four intervening tokens. Pattern marks the exact occurrence with
`@` when order matters. Go, C and R use programming and language-list cues. Explicit
profile selections use exact normalized lookup without prose checks. Prefer the longest
non-overlapping phrase. A registry row's `KeepLiteral` allows another explicit
match on overlapping tokens, such as REST in “REST API development” and Integration
testing in “system integration testing”. Preserve SAP in SAP ECC, SAP PP and SAP Security,
and Data modeling for “database design” inside “relational database design”. Do not
infer ERP. Treat UAT in testing and rollout lists as user acceptance testing. Exclude
environment paths, deployment targets and patching. Respect comma and slash boundaries, preserving registered slash
terms. For example, `MS SQL` gives SQL Server and `EKS/GKE` gives two services.
Keep the colon inside official certificate names. Distinguish banking SWIFT from the
language and the verb “excel” from the spreadsheet. Reject ECR near engineering
changes or ECO, CISA near agency advisories, alerts or threat intelligence, and
FishEye near cameras, lenses or images. A capitalized Go after a software
construction cue such as “services in Go” counts in the extraction reader. Classifier decisions use only
`skills.Load()`. Years, seniority, fresher and suggested ranges keep the shared reader.

### Skill evidence (EX-0, EX-15)

- Read headings separately for skills. Requirements and eligibility supply required skills.
  Whole headings such as “Strongly Preferred Skills” set preferred scope. Within prose,
  optional wording applies to the clause. Explicit required evidence wins across lists.
- “Ideally, you’ll have” is preferred. “Required”, “The experience we need” and
  expanded headings about what candidates need or bring are required.
- Check all sections for reviewed employer boilerplate and narrow product introductions,
  legal, recruitment and benefit notices. Keep descriptions of work such as “we use” and
  “we build”, as well as duties in benefits or recruitment software. Within an explicit
  tool list, capitalized Go after a framework or database also counts (“we use React and Go”).
- Under responsibilities or unfamiliar headings, qualification cues such as “proficient in”
  give required evidence. Other work supplies up to 40 distinct skills in posting order,
  stored sorted in `details.skills_duties`. Keep employer and product descriptions, perks,
  legal and fraud notices, links, degree fields and other teams’ tools out of the lists.
- For every three-name threshold, exclude fields and crafts forced to preferred for this job. Count other distinct direct names across both
  lists. Supplement from duties when no direct requirement remains (including broad-only
  requirements moved to preferred) or the distinct total is below three. In the first
  case, if three or more preferences exist, keep each preferred even when repeated in
  duties. Apply the same field and craft rules to added duties. Keep duties
  separate when at least one direct requirement and three distinct direct names exist.
  Use source `duties` and medium confidence only if a duty adds a requirement. A repeated
  direct requirement alone leaves the list at high confidence. Retain the sorted duty
  names separately for provenance.
- Use the job-only `JobKind` on each registry row. Fields are always preferred. Crafts
  follow the ordinary evidence rules on a primary `product_management` or
  `technical_program` role and are preferred elsewhere. Specific and unmarked rows
  use the ordinary rules. No role inference runs in the skill reader.
- A candidate cue after an inline dash or before a bracketed list can restart the
  reader after ignored text. Keep employer descriptions and recruitment pitches out.
  Refresh all three fields together. Only required and preferred feed the skill union.
  The separate duty field stays internal. The extraction version is 8.

### Reviewed employer clauses (EX-15)

The crawler embeds [ignored_clauses.json](../crawler/internal/extract/ignored_clauses.json).
Membership excludes a whole clause from required, preferred and duty evidence in every
section. Only the normalized SHA-256 digest participates in matching. Employer names and
the first four normalized words (or all words for a shorter clause) help reviewers identify
the entry. The same wording is suppressed across employers. Changing a word gives a new
candidate for review. The classifier, experience reader and original posting text stay intact.

To refresh the list from our own public job texts, follow these steps.

1. Use the crawler’s `skillClauses` boundaries on the same plain text as extraction.
   Collect skill-bearing clauses before the reviewed exclusion, counting distinct job
   titles separately within each employer. Include existing entries during review.
2. Review clauses seen in at least four distinct titles for one employer by hand, with
   surrounding text. Mark actual work, requirements and tech stacks `keep` even when they
   repeat. Mark employer background, notices, equipment and perks `none`. Resolve any
   disagreement for identical normalized text before publishing.
3. Apply `normalizeClause` from `ignored_clauses.go`. Lowercase, separate runs of Unicode
   letters and decimal digits at every other character, and join the words with one ASCII
   space. Hash the UTF-8 bytes without a trailing newline using SHA-256. Use 64 lowercase
   hexadecimal characters. For each unique `none` digest write one object with `hash`,
   `employers` (distinct names) and `first` (at most four words). Sort by hash for review.
   Keep complete negative sentences out of the embedded list.
4. Refresh the independent test references in `testdata/repeated.jsonl`. Preserve row
   numbers, the expected hash for each negative and text and expected skills for positives.
   Check normalization collisions, review removals and adjust fixture counts to the reviewed
   batch. CI runs `TestAuditHoldoutSkills/ReviewedClauses`, the strict loader tests, work
   regressions and the separate company and dev samples. A malformed list fails startup.

## 3. Fields

### Already extracted today (kept as they are; listed so this doc is the complete list)
| ID | Field | From | Filled (2026-11-03) |
|---|---|---|---|
| EX-A1 | `title` | job board field | 100% |
| EX-A2 | `locations[]` (normalised cities), `country_codes[]`, `remote_scope` (India / APAC / worldwide), `location_unknown` | job board location fields (CR-5) | city 91% |
| EX-A3 | `posted_at` and `published_job_dates` | Use the effective posting for filters. Display instants on the India calendar and literal days or periods as supplied. Preserve raw legacy stamps separately from the evidence rules in SPEC §4. | Source dependent |
| EX-A4 | `apply_url`, normalised apply URL, source job ID, `requisition_id` | job board fields (CR-8 dedup) | 100% |
| EX-A5 | full description | stored as compressed plain text (CR-7) | 100% |
| EX-A6 | `job_type`, `work_mode`, experience, salary, fresher flag, skills | rules — being improved below (EX-4, EX-5, EX-10, EX-21, EX-19, EX-15 and fixes F1–F6) | see §2 |


### Role
| ID | Field | Notes / examples | Used by |
|---|---|---|---|
| EX-1 | `domains[]`, `subdomains[]` | Per `docs/TAXONOMY.md`. Duties and mandatory qualifications decide scope. Weak department placeholders are supporting evidence. A refetched posting also stores `details.role_evidence` (version 1): decision, reason, evidence strength, and primary, co-primary, and secondary labels. Absent evidence is a legacy flat label. | filters, matching, card |
| EX-2 | `seniority` | intern · entry · mid · senior · lead/staff · principal · manager · director+ (role-qualified title, else years). Lead generation, growth/sales/marketing/business lead, project or group leader, and generic support staff are not title evidence | filter, matching |
| EX-3 | `department`, `team` | API fields (EX-F4) | classification, job page |
| EX-4 | `job_type` | full-time · internship · contract · part-time · apprenticeship; internship `duration_months`. A co-op in the role title is an internship even when the structured employment value says full-time. | filter |
| EX-5 | `work_mode`, `office_days` | onsite · hybrid · remote (EX-F1); "3 days a week in office" → 3 | filter, card |
| EX-6 | `shift` | day · night · US shift · UK shift · rotational · flexible | filter, job page |
| EX-7 | `openings` | "5 positions", "multiple openings" | job page |
| EX-8 | `travel`, `on_call` | travel % or yes/no; on-call/24×7 support duty | job page |
| EX-9 | `reports_to`, `team_size` | when stated | job page |

### Requirements / eligibility
| ID | Field | Notes / examples | Used by |
|---|---|---|---|
| EX-10 | `exp_min`, `exp_max` (years) | EX-F5. Resolve paths, then take the highest applicable minimum and intersect role bands (§4). Numeric employer statements and the separately marked 0–1 bucket for explicit early-career eligibility. A calibrated title cohort may instead add `details.suggested_experience` (D-077) | filter, matching, fresher flag |
| EX-11 | `education_level` | diploma · bachelor's · master's · PhD; "or equivalent experience" flag | filter, matching |
| EX-12 | `education_fields[]` | CS · IT · ECE · EE · any engineering · MCA · any degree | matching |
| EX-13 | `min_cgpa` / `min_percent` | "CGPA ≥ 7.5", "60% throughout", "no active backlogs" (`backlogs_allowed`) | eligibility filter |
| EX-14 | `batch_years[]` | "2025/2026 graduates", "class of 2026" | **eligibility filter for students** |
| EX-15 | `skills_required[]`, `skills_preferred[]`, internal `skills_duties[]` | duty fallback above, plus requirements or eligibility, explicit qualification prose, and preferred headings or inline optional cues; per-skill years when stated. Numeric quotes in `experience_requirements` stay private | **matching (required weigh more)**. CR-6 uses its frozen dictionary |
| EX-16 | `certifications[]` | AWS/Azure/GCP certs, CCNA, CISSP, PMP… | matching, job page |
| EX-17 | `languages[]` | English, Hindi, Japanese, German… (spoken/written) | filter, job page |
| EX-18 | `notice_period_max_days` | "immediate joiners", "≤ 30 days", "15 days" | filter (match to profile notice period) |
| EX-19 | `fresher_friendly`, `details.fresher_friendly_reason` | MA-5 uses affirmative applicant eligibility, an early-career title, or a stated 0–1 year minimum. A senior title, conflicting ranges or a 24+ month minimum on the applicable path vetoes the flag. Ignored alternatives and preferences do not veto it. | filter, card |
| EX-20 | `diversity_hiring` | women-only drive, PwD, returnship, veterans (tags) | filter, job page |

### Pay and terms
| ID | Field | Notes / examples | Used by |
|---|---|---|---|
| EX-21 | `salary_min/max` (INR, yearly) | India pay only (EX-F2); LPA, ₹/month, CTC; `pay_basis` (CTC / fixed) | filter, card |
| EX-22 | `stipend` (INR/month) | internships | filter, card |
| EX-23 | `variable_pay`, `equity` | bonus %, ESOPs/RSUs mentioned | job page |
| EX-24 | `bond_months`, `bond_amount` | service agreement / bond | **"no bond" filter**, warning on card |
| EX-25 | `probation_months` | | job page |
| EX-26 | `benefits[]` | health insurance, WFH allowance, learning budget, meals, cab, gym, parental leave… (tags) | job page, filter later |
| EX-27 | `relocation`, `visa_sponsorship` | yes/no when stated | job page |
| EX-28 | `foreign_pay_range` | kept for transparency, never shown as salary (EX-F2) | — |

### Hiring process and dates
| ID | Field | Notes / examples | Used by |
|---|---|---|---|
| EX-29 | `process_steps[]`, `rounds` | online test, technical rounds, HR, assignment | job page, tracker |
| EX-30 | `apply_by`, `start_date` | closing date (`validThrough`), joining date | card ("closes in 3 days"), expiry |
| EX-31 | `posted_at` and date evidence | Legacy timestamp stays compatible. See SPEC §4 for the companion view and the API grant required at rollout. | sort, card |
| EX-32 | `via_agency` | "our client", "leading MNC", recruiter postings | label "via agency", dedup layer 4 |
| EX-33 | `internal_only` | "internal candidates only" | drop |

### Text quality
| ID | Field | Notes | Used by |
|---|---|---|---|
| EX-34 | `jd_length`, `jd_language` | | quality, Layer B queue |
| EX-35 | `has_attachment`, `attachment_url` | near-empty JD with an attached file (parse later) | Layer B queue |

### Company-level — EX-36 (from the company registry, not the JD; later step)
`company_type` (product · services · GCC · startup · consulting), `industry`, `size_band`, `hq_country`,
`funding_stage`, `website`, `logo` — filled from company data, shown on cards and as filters.

## 4. Storage

- Columns for anything used in filters or matching: domains/subdomains, seniority, job_type, work_mode, office_days,
  shift, exp_min/max, education_level, min_cgpa, batch_years, notice_period_max_days, salary (INR), stipend,
  bond_months, fresher_friendly, via_agency, apply_by. Compact copies of the filter ones go in `job_search`.
- Everything else in one `details JSONB` column: `{field: {value, source, confidence}}`.
- New extractions mark explicit numeric experience with `employer_numeric_experience: true`. The `exp_months_min`
  and `exp_months_max` facts store the stated month bounds, including zero. Open bounds omit the unstated side.
  The year buckets used for filtering and eligibility stay as before.
- **Experience reading v6 (EX-10, EX-15, EX-19).** A parsed employer field wins subject to the CR-6 disjoint whole-job exception.
  Keep the raw field in `structured_experience` and the selected text bounds in the ordinary
  experience facts. Record `experience_override` only while text wins over a parsed field.
  Bind degree names on either side of the duration (including bracketed BE, B.Tech and BS).
  Choose the bachelor path when degrees carry different amounts. When a master’s or doctorate
  gives a discount on the ordinary path, keep the ordinary band. In the absence of either,
  take the lowest stated graduate path. A high-school, GED, diploma, associate or equivalent
  experience route is a fallback when no regular route supplies years. An independent overall
  statement still applies to every education path. A choice between two ordinary durations
  uses the lower floor.
  For requirements that apply together use the highest floor. Intersect role-wide ranges and
  leave incompatible statements about the same overall experience unknown. A lower relevant,
  skill or leadership range does not cap a longer overall career. An unrelated bullet cannot
  lower a previous minimum. Keep the title overlap policy below.
- Read tilde ranges, possessive activity phrases and skill durations under an experience list.
  Explicit “fresher to N years” wording starts at zero. Retain the numeric upper endpoint
  unless it is open. Purely qualitative eligibility still follows the separate cue policy.
- Reject any minimum of 25 years (300 months) or more across text, title and structured
  fields. A range may have an upper bound of 25 or above. Description months need experience
  wording. Ignore onboarding milestones, team biographies, mentor credentials and award streaks.
- Preferred and nice-to-have sections supply supporting evidence only. A sole Desired Experience
  list counts unless a separate required list exists. Preferences on a tool, language or field
  leave the duration required. “5+ years preferred” is optional. A labelled range such as
  “Experience: 4–7 years (preferred)” remains the header range. Required headings,
  including MUST HAVES, mandatory requirements, required experience and requirements and preferred
  experience, resume required reading even in flattened text. Company history, combined founder
  experience, contract and bond lengths, notice periods and “within” windows are excluded.
- `details.experience_requirements` is a crawler-only array of up to eight statements, omitted
  when empty. Each object contains nullable `min` and `max`, `unit` (years or months), `kind`
  (overall, skill, leadership or degree), `skill` or `degree` when identified, boolean `required`
  (false means preferred), `quote` (up to 120 Unicode characters of normalized text) and boolean
  `selected`. Mark the source of the resulting minimum, or the upper limit for a maximum-only
  result. Keep that statement even beyond the first eight. A conflict or qualitative cue has
  no selected number. Other statements may constrain the upper bound. This evidence stays out
  of publication, API responses and screens. Re-extraction replaces stale statements.
- **MA-C1 experiment only.** Test fixtures pair a whole-year projection with a separate
  verified mandatory minimum in months. An absent or unverified minimum remains unknown
  even when a year bucket or a suggestion exists. No new extraction, schema or API field.
  EX-15 fixtures use exact catalog names and required wins across both lists. See the
  [registry and provenance limitations](reports/scoring-v2-comparison.md#limits).
- `suggested_experience` is details-only (D-077): `min_years`, `max_years`, `cohort`, `label` (`Naukri24x7 suggested`), `source`, `confidence`, `method`, `evidence_date`, `evidence_employers`, `evidence_posts`.
- **Company calibration (D-084, 02e-f).** At the start of each database-backed crawl and re-extraction, the crawler reads
  canonical open jobs with `employer_numeric_experience: true` and a stored minimum year. It groups them by
  company ID and unambiguous title cohort. VP, AVP, director, and head/chief are separate cohorts.
  Associate Vice President and Assistant Vice President, including a hyphen between the words, are AVP.
  Senior and Executive Vice President are VP. A title that mixes executive grades, such as "VP / Director"
  or "AVP / VP", is not in any cohort. Repeated labels of one grade stay together. A title that
  mixes one of those with a different technical rank, including "VP / Senior Principal", is not in any cohort.
  A cohort with five or more posts uses the nearest-rank 25th and 75th
  percentiles of those minima. This also permits entry, mid and other recognised cohorts with sufficient company
  evidence. Below five, the 2026-12-02 global receipt applies where one exists. VP, AVP, director, and head/chief
  have no global receipt, so they stay unstated until that company's own sample qualifies.
- A title range overlaps the description only when the description's winning statement is role-level
  or overall. The filter stays empty when that overlap is empty. A skill-specific, leadership, or
  preferred description leaves the title range unchanged. `details.experience_provenance` keeps `selected`
  (`title`, `description`, or `intersection`) and the original bounds. A title duration marked
  preferred or optional is not stored as the requirement. Employer numbers still outrank a suggestion.
- Company receipts use method `company ladder nearest-rank middle half`, one evidence employer, the number of
  contributing posts and the UTC run date when written. An identical receipt retains its date. Suggestions are
  separate from employer experience, `experience_min` / `experience_max` and `fresher_friendly`.
- Expected extra size: ~0.5–1 KB per job — fine for the 32 GB database (RESEARCH §3.1).

## 5. Where it shows up (UX-SPEC)

- **Job card:** match %, title, company, sub-domain tags, city / work mode, experience, INR pay or stipend, "fresher
  friendly", "bond" warning, "closes in N days".
- **Job page "Key facts" box:** every extracted field that has a value, grouped as above, with "from the description"
  hints for medium/low confidence. **03f private detail** shows employer years or stated months, India pay with an
  explicit `INR/year` or `INR/month` unit (CTC or fixed when recorded), monthly stipend, and a foreign range labelled
  as not converted. When there is no employer number or ambiguous legacy 0–1 year range, the detail can show
  `details.suggested_experience` with the exact label `Naukri24x7 suggested`.
- **Filters (SF-4 additions):** seniority, shift, education level, **batch year** ("I graduate in 2026"), max notice
  period, no bond, internship stipend, benefits (later).
- **Matching (MA-1):** required skills count more than preferred; education/batch eligibility can be a hard filter
  the user switches on.
