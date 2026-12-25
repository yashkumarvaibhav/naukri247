# Fill missing skills

## Progress

**2026-12-25 duty fallback correction.** The owner's 13,296-job trial found 206 shown jobs that lost their required list, including job 539. The reader now checks for an empty required list after moving broad names to preferred, independently of the three-name threshold. The tests cover four preferences, broad-only requirements, overlapping duties, two requirements plus one preference, and three requirements. The test commit and fix share one push. The registry and API are unchanged from `41fb970` ([API run 51696386774](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51696386774)). The stored-job trial has not been repeated here.

**2026-12-25 follow-up.** [Test-only run 51694728392](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51694728392) reproduced nine UAT errors and six missing skill overlaps. The reader now distinguishes testing stages and comma-separated tasks from deployment targets, environment lists and patching. It retains SAP once alongside SAP ECC, SAP PP or SAP Security without adding ERP, and retains Data modeling for “relational database design”. The existing rule already reads the candidate’s own failure analysis and excludes another team’s specialty. [Crawler run 51695500466](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51695500466) passed all 21 UAT cases, nine overlap cases and four ownership cases. Imported the catalog from [Actions run 51695500502](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51695500502) unchanged. Only the two registry source hashes moved. The live UAT count was not remeasured.

- Started from `d7387fd` on `task/fill-skills`. Added regression coverage before implementation for the supplied lines and vocabulary, duty threshold, primary role, and title handling.
- [Test-only crawler run 51683534148](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51683534148) failed in the race suite at `92b2982`. Lint completed first.
- Collected the version 8 title and hash changes, threshold and role handling, registry additions, profile resolver checks and section changes for one push. The API workflow checks the old catalog against its fresh export, then uploads the result even on a mismatch.
- The test-only run missed 23 positive targets and accepted two negative targets in the 44 supplied lines. It also failed the primary-role, vocabulary, threshold, context and title regressions.
- At `1d36e9c` the catalog step failed in [51684542628](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51684542628). Review found an extra alias I added for CDC that duplicated the existing Change data capture name. Removed that alias and added a profile test for both names. The newer push superseded crawler run 51684542659.
- [51684662412](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51684662412) at `dfc95a1` exported 2,630 skills and 31 roles. Its parity check failed against the old catalog. Imported the Actions artifact, then refined literal matching and inline headings. The new registry sources need a fresh provenance check.

- [Crawler 51684662398](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51684662398) passed 43 of the 44 supplied targets. Linux was masked by Linux kernel. Go-to-market was mistaken for a preposition in a team name. Added explicit nested literals, tightened team context, and kept DRAM out of product portfolios. The original vocabulary sample treated several newly requested skills as extras. Added mandatory labels for enterprise architecture (12), stakeholder management (13), relational databases (32) and product roadmap (83). The 120 lines are unchanged, the required count rose from 166 to 170 and both quality thresholds are unchanged. The Jira/Postman case now also requires Defect management for “bug-tracking tool”.

- [Crawler 51685846794](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51685846794) passed all 44 supplied targets and the vocabulary sample. It exposed two remaining overlaps in other tests. Preserve Integration testing in “system integration testing” and Lean in “Lean Six Sigma”. The older catalog differed in [API 51685846780](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51685846780), whose artifact supplied the refreshed spellings.

- [Crawler 51686734838](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51686734838) passed the race suite, classifier benchmark, extraction sample, publication preview and Linux amd64/arm64 builds. All 44 supplied targets and 447 keep clauses passed. The registry sample found 170/170 required labels with four extras among 227 hits. The 20-job batch took nine cold and six warm trips. [API 51686734717](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51686734717) exported the overlap changes. The older duty sample flagged “UAT and Production patching”. Added environment negatives before extending that context rule.

- [API 51687851807](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51687851807) generated the final catalog at `01b9837`. Imported artifact `17809668326` unchanged. Only the registry hash differed after the context correction. The tip adds the manager regression and triggers both task workflows together.

## What changed

1. Count each direct skill once across both lists, excluding fields and crafts forced to preferred for this job. Crafts count in full for product management and technical program roles. Use up to 40 distinct duty names if no direct requirement remains after applying the role rules or the combined direct count is below three. With three or more counted preferences and no requirements, preserve all preferences, including names repeated in duties. An explicit requirement beats a preference. Repeating the same requirement in the duties does not reduce confidence.
2. The database already gives a single source and confidence to an entire list. When a duty adds a required name the resulting list uses `duties` and medium confidence. A list containing only direct requirements keeps `rules` and high confidence. The separate duty list preserves the work evidence. A posting with no recognized evidence stays empty.
3. The registry's job-only `JobKind` makes fields preferred. Crafts are also preferred except on jobs whose primary role is product management or technical program. Those two use the normal required, preferred and duty rules for crafts. Read the classifier decision on intake and its saved primary label on refresh. No role is guessed from a title, secondary label or legacy flat array. Specific skills use the usual rules. The API and profile editor keep their existing skill types.
4. Added all 67 requested names. Existing names `RDBMS` and `API design` still resolve to their old IDs and now carry field weighting. Their two spellings were left off the new entries. Hyphen and case variants that already normalize identically need only one entry. Bare PM, security, payment and support are too ambiguous. GTM alone retains its Google Tag Manager context. GTM strategy denotes go-to-market work.
5. New spellings cover singulars, plurals, abbreviations, UK spelling and common verb phrases. Networking needs computer-network evidence. Guard against company names, other teams, payroll, contact instructions, cable connectors and environment labels. Context now includes data ingestion for CDC, workflow schedulers for Temporal, hardware for capacitors, and Six Sigma for Lean. An explicitly named REST, TCP/IP, Android or Linux can survive a longer registered phrase. A match on a bare kernel never supplies Linux by inference.
6. A spaced dash can introduce a known heading's content. A strong qualification after a short label, or proficiency before a bracketed list, can end an ignored section. Read the actual skill on a short title-like line. Skip company pitches and applicant notices by meaning or the existing reviewed clause filter. No employer-specific exceptions were added.
7. Decode complete named and numeric HTML references once as every connector passes a posting to storage. Source keys, list signatures, URLs and classification inputs stay unchanged. **The version 8 stored-job update corrects old titles**, including jobs skipped by conditional crawls. List-only and merged-description paths respect the stored version. The canonical job update writes the title with the other facts. Verified hashes are advanced with the corrected title in the same pgx batch. No extra per-job queries, close/reopen operation or new listing date.
8. The classifier dictionary, year and fresher rules, level calculation, eligibility, filters, score formula, website, schema and workflows are unchanged.

## Twenty examples

Each row follows the named target. Other skills on the same line are omitted. Numbers refer to the order in the supplied missed-lines fixture. The baseline is the test-only run at `92b2982`. The first two examples exercise the threshold and the final two check company descriptions.

| Example | Before | After |
|---|---|---|
| Required SQL, build in Java | SQL only | SQL and Java required |
| Required SQL twice, SQL and Python preferred, use Java | SQL required, Python preferred | SQL and Java required, Python preferred |
| 2 · AI models and tools such as Claude | Claude missed | Claude read |
| 3 · Dependency management, change management | Change management missed | Change management read |
| 4 · Ingestion from source systems (batch, CDC, APIs) | CDC missed | CDC read |
| 6 · Java, Spring, Oracle/Kinetica | Oracle Database missed | Oracle Database read |
| 9 · Algorithms and datastructures | Algorithms missed | Algorithms read |
| 10 · Windows Servers, Active Directory | Windows Server missed | Windows Server read |
| 12 · Data models, permissions, caching | Caching missed | Caching read |
| 18 · Lakehouse tools (Airflow, ADF) | Azure Data Factory missed | Azure Data Factory read |
| 27 · Firebase and Android SDKs | Android SDK missed | Android SDK read |
| 31 · Continuous improvement (Lean, Six Sigma) is a plus | Lean missed | Lean preferred |
| 32 · Linux kernel internals | Linux kernel alone | Linux and Linux kernel |
| 36 · Design tools (Valor, schematic, CAD) | Schematic design missed | Schematic design read |
| 37 · HBM and DRAM concepts | DRAM missed | DRAM read |
| 39 · Bandgap references, LDOs, charge pumps | LDO missed | LDO read |
| 40 · Migrate a legacy batch scheduler to Temporal | Temporal missed | Temporal read |
| 41 · HV equipment / capacitors preferred | Capacitor missed | Capacitor preferred |
| 14 · Description of a digital transformation partner | Adobe Experience Manager counted | Excluded |
| 15 · Recruiting pitch about engineering challenges | Power electronics counted | Excluded |

## Limits and uncertainty

- These examples concern the supplied snippets and synthetic tests. The 9,067-job population, 334 possible duty gains and 16 affected live titles are owner observations. No live crawl or stored-job update was executed. The full-catalog gain, title count and wall-clock performance remain unmeasured.
- Some names span unrelated specialties. CDC can describe data capture or clock domain crossing. Lean and Capacitor likewise have software and non-software senses. The requested short labels remain shared. Nearby context reduces false matches but cannot eliminate them. Short company introductions and missing headings are still ambiguous.
- A mixed list has one confidence value. An older job without a saved primary label conservatively keeps crafts preferred. Separate canonical entries can both appear if a posting explicitly uses both the old and new names.

## Verification and reproduction

Only GitHub Actions builds and runs tests. Push the task ref with
`git push origin HEAD:refs/heads/task/fill-skills`. The crawler workflow runs
`go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...` and
`go test -race ./...`, followed by the classifier, extraction and publication
checks and both Linux builds. The existing batch-traffic test allows at most
10 cold and 6 warm trips per 20 jobs. The title tests check source key, job ID,
first seen, listing date, repeat refresh and no rewrite on an identical full crawl.
The manager regression checks both the presence and absence of Java in the duties.

The API task runs the shared exporter in Actions and compares the result byte for
byte with the checked-in catalog. On a source change the first mismatch is expected.
Import only the generated `profile-catalog.json` artifact from that run, with no
manual edits. Run numbers above identify intermediate results. To check a final
push, use `gh run list -b task/fill-skills --commit "$(git rev-parse HEAD)"` and
pass each numeric ID to `gh run view` or `gh run watch`. The final run links
accompany the handoff so recording them does not create another untested tip.

The earlier 80-line duty benchmark at `617ba36` scored 75/80, with zero skills on
negative rows. Two rows select an additional preferred field before checking the
expected duty list. The other differences involve another team's work, an
“Ideally” heading and the UAT environment case addressed afterwards. In the older
128 qualification-only snippets the published lists scored 65.03% precision and
76.86% recall. Scoring direct evidence alone gave 74.40% and 76.86%. These older
labels omit duty evidence. The separate 56-snippet archive scored 89.42%
precision and 100% recall. These measurements are from CI fixtures only.
