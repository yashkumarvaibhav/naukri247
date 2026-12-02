# 05a — matching score core

2026-12-02. Branch `task/05a-matching-core`. No merge, deploy, migration, public route, or UI.

## Progress / handoff

**Provenance correction is green.** Verified SHA `83edecd5c5607e943e2683364374de13df36857e`. API https://github.com/yashkumarvaibhav/naukri247/actions/runs/46811016273, web https://github.com/yashkumarvaibhav/naukri247/actions/runs/46811016410, and crawler https://github.com/yashkumarvaibhav/naukri247/actions/runs/46811016406 all succeeded. `MatchingTest` is 20/20. The earlier green API run https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806527223 is `f26120c68083ce021f9cb15e509875366d147b3d` and does not include this correction. Local Maven was not run. No production data is read.

The correction follows audited 02e-b (`e6a8fc3` in `naukri247-02e-b-title-seniority`) and the 03f checklist: employer numbers win, and a numeric estimate exists only as a validated `details.suggested_experience` fact.

The next private on-demand slice calls `Matching.evaluate`. It still has to load openings (columns plus `jobs.details`), apply the same filters in SQL where that is cheaper, and persist a snapshot. This slice does not do that.

## Delivered

`api/src/main/java/tech/naukri247/accounts/Matching.java` is a Spring `Component` with one constructor, `Matching(ProfileCatalog)`. It is not a controller. It does not open a connection or write personal data.

- `evaluate(profile, search, opening)` is the integration entry. It runs hard filters, scores only when none fail, then applies the minimum-match bar. A failed filter leaves score, band, components, and reasons null. A minimum-match miss keeps the percentage and sets `shown` false.
- `score(...)` is the percentage only. It ignores posted time, salary, education, companies, and the fresher flag.
- `prepare(profile, asOf)` resolves skill strengths once. `evaluate(profile, prepared, search, opening)` and `scorePrepared(prepared, search, opening)` reuse that map. `score(null, …)` stays an empty profile. Education filters still read the profile.
- `prerequisites(...)` is the hard-filter list without the minimum-match check, so a later SQL layer can mirror the same outcomes.
- `percentage`, `band`, and `compare` are static. `compare` orders by band, then newer `postedAt` (null last), then higher id. It does not rescore.

`ProfileSignals.fromDocument` reads skills, experience uses, project uses, the highest-ranked degree, and graduation from `availability.graduation` or an education row marked `expectedGraduation`. It does not read preferences or `experienceOverride`. `SearchQuery.fromPreferences` copies roles, job types, work modes, locations, relocate, and remote-in-India. The experience range stays unset until the caller sets it. `JobOpening.fromStored` maps crawler columns plus the extraction `details` object. Title text is stored and not parsed. `published_jobs` does not yet expose skills, subdomains, work mode, seniority, or details, and this slice does not change that view.

## Score

Weights are skills 50, role 20, experience 20, location/work mode 10. Each part is a per-mille of its weight. The percentage is `(skills*50 + role*20 + experience*20 + location*10 + 500) / 1000`, clamped to 0–100. Half a per-mille rounds up.

Bands: 80–100 Strong match, 60–79 Good match, 40–59 Possible match, below 40 Show more.

Skill weight is 3 for required and 1 for preferred. A name listed as both counts once, as required. Aliases resolve through `ProfileCatalog` (`profile-catalog.json`, the same catalog as the profile editor): `js` / `javascript` / `ecmascript` → JavaScript, `k8s` → Kubernetes, `postgres` → PostgreSQL, `go` / `golang` → Go. Repeated aliases do not add weight. An unknown name matches the same normalized text once (`r:` key). At most 200 required and 200 preferred names are read.

Profile strength is 700 when the skill is only listed, 850 when it appears on a project or experience and recency is unknown or the end is older than 24 months, and 1000 when the use is ongoing or the end is within 24 months of the caller’s `asOf`, including that boundary. A null `asOf` does not grant recency. Projects have no ongoing flag, so a project without an end is 850. Level and years on a profile skill are ignored.

Role fit is three quarters subdomain overlap and one quarter title seniority: `(overlap*3 + seniority) / 4`. Overlap uses the 31 taxonomy ids. Unrecognized ids are ignored. If either side has no recognized role, overlap is half, not zero. A high-confidence title seniority (`senior`, `lead/staff`, `principal`, `director+`, and the other stored keys) scores the seniority quarter in full and adds “Title suggests …”. It does not create a year range. Missing or medium-confidence seniority leaves that quarter at half. Medium confidence is the crawler’s years-only label.

Experience uses one representative year: floor of the midpoint when both ends exist, otherwise the open end (`N+` uses the minimum, “up to N” uses the maximum). Inside the search range, including the edges, is 1000. Each year outside loses 200 per-mille. Five or more years outside is 0. A range whose midpoint is inside scores full even if the other end sticks out (4–6 against 0–5 is 1000). The hard filter is interval overlap of employer years only, so a wide range can pass and still score low (employer 0–20 against search 2–3 passes, representative 10 scores 0).

Employer years count only when `employerExperience` is true. `fromStored` sets that flag when a column min or max is present, otherwise when `details.exp_min` or `exp_max` has a number. That includes zero, a one-sided bound, and a real 0–1. Columns win when either column is non-null. Integers without the flag are ignored. A reversed employer range (`min > max`) is unusable. Flag true with both years null is “not stated”, not corrupt. Any such employer number suppresses a suggestion on the opening and in the score.

A numeric estimate is accepted only from `details.suggested_experience` after it matches the 02e-b receipt: label exactly `Naukri24x7 suggested`, source `title`, confidence `medium`, method `employer-median nearest-rank middle half`, evidence date `2026-12-02`, and the cohort band senior 5–7 (39 employers, 100 posts), lead/staff 6–9 (33, 101), or principal 10–14 (29, 97). Anything missing, absent, non-integral, or off that receipt is no estimate. The scorer does not invent intern 0–0, entry 0–1, mid 2–4, manager, or director+ years. When the search has a year range and no employer years, the estimate is a soft score and the reason starts with the fact’s label. It does not pass or fail the experience filter. `allowInferredExperience` is removed. Hide-unknown still fails a job that has only a suggestion, with “Experience not stated.”

Location: if the job has no usable city and is not a remote India-open match the search wants, the whole 10% is half, whatever the work mode says. The reason line still names the work mode. When the place is known, the component is the average of place fit and mode fit. City match is normalized equality, or containment when both norms are at least 3 characters. There is no geocoder. Remote-open means work mode remote and `remote_scope` of india, apac, or worldwide. An empty scope is not India-open. Relocate scores 600 on the place half and does not bypass the location filter. Unknown work mode is half of the mode half when the place is known, which is higher than a stated mode outside the search.

Reasons: up to 3 matched skills (required, then strength, then name), up to 2 missing skills (required first; none when the job states no skills), one experience line, one location line, and one role line. Missing evidence is labeled `missing`. A known contradiction is labeled `known`.

## Filters

Unknown outcomes do not fail. A fail blocks scoring. Active filters:

- Field: `software_it` or `hardware_electronics`. `all`, `both`, and blank are off. An unrecognized id fails closed.
- Roles: OR across recognized ids. If none remain, the filter is off. Empty job roles are unknown and pass. A known non-overlap fails.
- Experience: employer-year overlap, or “hide unknown”. The fresher-friendly flag is its own pass and can include a job outside the year range. A title, including intern, does not. A suggestion does not. A corrupt employer range fails closed when the filter is active. A reversed search fails `experience_order`.
- Job type and work mode: unstated is unknown and passes; a stated mismatch fails. `full-time`, `full_time`, and `fulltime` normalize. Apprenticeship is not internship.
- Location: unknown passes unless `hideUnknownLocation`. A known place outside the search fails even when relocate is on. `remoteIndia` plus a remote India-open scope matches without a city.
- Must-have skills select the listing. Every name, after alias collapse, must appear in the job’s required or preferred skills. A job with no skill facts is unknown and stays eligible. A job that lists other skills and misses one must-have fails. The same profile can pass one listing and fail another. Salary units and the `all` / `both` field behavior are unchanged.
- Education, only when `educationEligibility` is on: level, fields, batch, CGPA, percent. Unknown does not fail. “Equivalent experience” skips level only. CGPA and percentage are not converted into each other. “Any degree” passes. “Any engineering” passes cs, it, ece, ee, mca, or any engineering.
- Company include: a blank company fails. Company exclude: a blank company is unknown and passes.
- Posted-within: `asOf` at UTC midnight minus the day count. A null posted time fails. This is a filter, not a score input.
- Salary: numbers are treated as INR, which is how extraction stores them. Unstated passes unless `hideUnstatedSalary`.

Shift, notice, and bond are not filtered.

## Assumptions

- A null profile, search, or opening does not throw. Null profile and search are empty, with filters off. A null opening fails `opening` and is not scored. An all-missing profile, search, and job scores 50, Possible match.
- Titles are not parsed. High-confidence seniority is a role-fit label only. Years come from employer columns or a validated `suggested_experience` object.
- `fromStored` cannot tell a real 0–1 from the retired synthetic 0–1. Both were stored as source `rules` and confidence `high`, and `FromTitle` was never written. The adapter keeps the number as employer-stated. A typed caller that knows the row is the old guess builds it with `employerExperience` false and without those years.
- Experience fit is against the search range, not profile `fullTimeYears` or `experienceOverride`. If a later slice wants profile years, it copies them into `SearchQuery`.
- `locationUnknown` is kept on the opening. The score treats a location as unknown when the city list is empty and the job is not remote and open to India. A non-empty city list is stated evidence.
- Go, R, and C disambiguation stays in crawler extraction. The scorer only collapses aliases on names it is given.
- Freshness, salary, companies, posted-within, and minimum match do not change the percentage. Within a band, a newer lower score ranks before an older higher score. An older Strong match ranks before a newer Good match.
- Band edges that cannot survive hard filters are still defined by `score()`. `evaluate` returns no percentage for those openings.

## Tests

`api/src/test/java/tech/naukri247/accounts/MatchingTest.java` is plain JUnit. It builds one `ProfileCatalog` and does not start Spring or Postgres. Synthetic names only.

- `weightsAndBandCutsAreFixed`
- `bandEdgesComeFromTheScore` — formula cuts 0, 39, 40, 50, 59, 60, 79, 80, 100; score() fixtures 3, 42, 43, 50, 59, 60, 79, 80, 100 because a missing title is half of the role quarter
- `evaluateKeepsEdgesThatPassAndDropsHardMisses`
- `requiredSkillsOutweighPreferredAndAliasesCollapse`
- `reasonsAreCompactAndKnownMissesAreNotInvented`
- `recentUseOutranksListedAndStaleUse`
- `unknownLocationIsHalfAndUnknownModeBeatsAKnownMiss`
- `rangeUsesARepresentativeAndTheFilterUsesOverlap`
- `inferredYearsStayDistinctFromEmployerYears`
- `titleSuggestionIsNotEmployerEvidence`
- `fresherFlagPassesWithoutChangingTheEmployerScore`
- `freshnessOrdersABandAndIsNotPartOfTheScore`
- `minimumMatchHidesWithoutChangingThePercentage`
- `filtersDistinguishMissingEvidenceFromAKnownMiss`
- `educationAndBatchStayExplicit`
- `documentsUseTheCatalogAndIgnoreUnusedProfileFields`
- `incompleteInputsDoNotThrowAndTheScoreIsDeterministic`
- `suggestionFactIsValidatedAndEmployerYearsSuppressIt`
- `preparedSkillsCanScoreTwoListings`
- `scoringTypeIsNotARoute`

## CI

Workflow `.github/workflows/api.yml`, job `accounts`, on push. `MatchingTest` runs inside the suite step because Surefire runs every test under `api/src/test`. The matching tests do not need the database; the job still provisions Postgres 18 and the other API checks.

Runs on this branch:

- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46804456833 (`a4499e073f4797d3061a644110eeb4af3d3b8d9c`) failed compile. Inside `JobOpening`, `batchYears()` hid `batchYears(JsonNode)`. Four tests also passed a builder where an opening was required.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46804850331 (`5b2b29ebd75cd907948d90677b9340624c43167d`) compiled the formatter's rewrite, ran the suite, and passed the browser steps. Surefire: `Tests run: 18, Failures: 0, Errors: 0, Skipped: 0` in `MatchingTest` (0.684 s). The job failed afterwards because committed source was not yet formatted.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806527223 (`f26120c68083ce021f9cb15e509875366d147b3d`) is the green `api` run before the provenance correction. Web https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806527198 and crawler https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806527191 also succeeded for that push.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46809516192 failed test compile: `score(null, …)` matched both the profile overload and a prepared-skill overload. The prepared path is now `scorePrepared`.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46809981943 compiled and failed one label: a score of 42 is Possible match, not Show more. The other 19 `MatchingTest` cases passed.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46810456778 (`ff6d0c634674c5f22b97a2c55af7c0aef3c298a7`) passed `mvn verify`, including `MatchingTest`, then failed the final formatting check.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46811016273 (`83edecd5c5607e943e2683364374de13df36857e`) is the green `api` run. Surefire: `Tests run: 20, Failures: 0, Errors: 0, Skipped: 0` in `MatchingTest`. Web https://github.com/yashkumarvaibhav/naukri247/actions/runs/46811016410 and crawler https://github.com/yashkumarvaibhav/naukri247/actions/runs/46811016406 also succeeded.

The helper is `readBatchYears`. The four `fitJob` arguments call `build()`.

Exact suite command, after Temurin 25, the profile-catalog parity check, and google-java-format 1.37.0 `--replace` (whitespace only; the step does not fail the build on a diff):

```bash
mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify
```

No other workflow was added. Web and crawler workflows are unchanged and are not required for this slice.

## Limitations

- Stored `experience_min` / `experience_max` and `details.exp_min` / `exp_max` do not carry a source that separates a real 0–1 from the old synthetic 0–1. This core does not drop 0–1.
- `suggested_experience` is not on `published_jobs`. Until a crawl writes the fact, `fromStored` has no numeric estimate for title-only rows.
- The estimate is soft. A search that hides unknown experience still drops a suggestion-only job.
- Title seniority in the role quarter is “this title has a high-confidence level”, not a comparison with the search’s years.
- Must-have skills are not a SQL predicate yet. The outcome is defined so a later query can apply the same alias collapse.

## Left for later

MA-2 dictionary storage in the jobs schema, MA-5 through MA-10 (on-demand SQL, snapshots, infinite scroll, KV, budget), match percentage in the UI, a migration or `published_jobs` change, and any production read. `Matching` is injectable so that next private slice can call `evaluate` without a new public route.
