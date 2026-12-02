# 05a — matching score core

2026-12-02. Branch `task/05a-matching-core`. No merge, deploy, migration, public route, or UI.

## Progress / handoff

**Ready for audit.** Verified SHA `f26120c68083ce021f9cb15e509875366d147b3d`. API, web, and crawler workflows succeeded for that commit. `MatchingTest` is 18/18. This note only records that run. Local Maven was not run. No production data is read.

The next private on-demand slice calls `Matching.evaluate`. It still has to load openings (columns plus `jobs.details`), apply the same filters in SQL where that is cheaper, and persist a snapshot. This slice does not do that.

## Delivered

`api/src/main/java/tech/naukri247/accounts/Matching.java` is a Spring `Component` with one constructor, `Matching(ProfileCatalog)`. It is not a controller. It does not open a connection or write personal data.

- `evaluate(profile, search, opening)` is the integration entry. It runs hard filters, scores only when none fail, then applies the minimum-match bar. A failed filter leaves score, band, components, and reasons null. A minimum-match miss keeps the percentage and sets `shown` false.
- `score(...)` is the percentage only. It ignores posted time, salary, education, companies, the fresher flag, and `allowInferredExperience`.
- `prerequisites(...)` is the hard-filter list without the minimum-match check, so a later SQL layer can mirror the same outcomes.
- `percentage`, `band`, and `compare` are static. `compare` orders by band, then newer `postedAt` (null last), then higher id. It does not rescore.

`ProfileSignals.fromDocument` reads skills, experience uses, project uses, the highest-ranked degree, and graduation from `availability.graduation` or an education row marked `expectedGraduation`. It does not read preferences or `experienceOverride`. `SearchQuery.fromPreferences` copies roles, job types, work modes, locations, relocate, and remote-in-India. The experience range stays unset until the caller sets it. `JobOpening.fromStored` maps crawler columns plus the extraction `details` object. Title text is stored and not parsed. `published_jobs` does not yet expose skills, subdomains, work mode, seniority, or details, and this slice does not change that view.

## Score

Weights are skills 50, role 20, experience 20, location/work mode 10. Each part is a per-mille of its weight. The percentage is `(skills*50 + role*20 + experience*20 + location*10 + 500) / 1000`, clamped to 0–100. Half a per-mille rounds up.

Bands: 80–100 Strong match, 60–79 Good match, 40–59 Possible match, below 40 Show more.

Skill weight is 3 for required and 1 for preferred. A name listed as both counts once, as required. Aliases resolve through `ProfileCatalog` (`profile-catalog.json`, the same catalog as the profile editor): `js` / `javascript` / `ecmascript` → JavaScript, `k8s` → Kubernetes, `postgres` → PostgreSQL, `go` / `golang` → Go. Repeated aliases do not add weight. An unknown name matches the same normalized text once (`r:` key). At most 200 required and 200 preferred names are read.

Profile strength is 700 when the skill is only listed, 850 when it appears on a project or experience and recency is unknown or the end is older than 24 months, and 1000 when the use is ongoing or the end is within 24 months of the caller’s `asOf`, including that boundary. A null `asOf` does not grant recency. Projects have no ongoing flag, so a project without an end is 850. Level and years on a profile skill are ignored.

Role fit is three quarters subdomain overlap and one quarter title-seniority alignment: `(overlap*3 + seniority) / 4`. Overlap uses the 31 taxonomy ids. Unrecognized ids are ignored. If either side has no recognized role, overlap is half, not zero. Title seniority is used only when confidence is `high`. Suggested ranges, representative midpoint by floor division: intern 0–0, entry 0–1, mid 2–4, senior 5–7, lead/staff 8–12, principal 10–15, manager 6–12, director+ 12–20.

Experience uses one representative year: floor of the midpoint when both ends exist, otherwise the open end (`N+` uses the minimum, “up to N” uses the maximum). Inside the search range, including the edges, is 1000. Each year outside loses 200 per-mille. Five or more years outside is 0. A range whose midpoint is inside scores full even if the other end sticks out (4–6 against 0–5 is 1000). The hard filter is interval overlap, the same idea as the live jobs list, so a wide range can pass and still score low (employer 0–20 against search 2–3 passes, representative 10 scores 0).

Employer years count only when `employerExperience` is true. `fromStored` sets that flag when a column min or max is present, otherwise when `details.exp_min` or `exp_max` has a number. Columns win when either column is non-null. Integers without the flag are ignored. A reversed employer range (`min > max`) is unusable. Flag true with both years null is “not stated”, not corrupt. When employer years are absent and the search range is bounded, the title suggestion is scored and the line says “Naukri24x7 suggested”. The role-seniority slice is then forced to half, so the title is not counted in both the experience 20% and the role 20%. When employer years exist, title seniority still scores inside role fit. `allowInferredExperience` changes the experience filter only. The percentage does not depend on it.

Location: if the job has no usable city and is not a remote India-open match the search wants, the whole 10% is half, whatever the work mode says. The reason line still names the work mode. When the place is known, the component is the average of place fit and mode fit. City match is normalized equality, or containment when both norms are at least 3 characters. There is no geocoder. Remote-open means work mode remote and `remote_scope` of india, apac, or worldwide. An empty scope is not India-open. Relocate scores 600 on the place half and does not bypass the location filter. Unknown work mode is half of the mode half when the place is known, which is higher than a stated mode outside the search.

Reasons: up to 3 matched skills (required, then strength, then name), up to 2 missing skills (required first; none when the job states no skills), one experience line, one location line, and one role line. Missing evidence is labeled `missing`. A known contradiction is labeled `known`.

## Filters

Unknown outcomes do not fail. A fail blocks scoring. Active filters:

- Field: `software_it` or `hardware_electronics`. `all`, `both`, and blank are off. An unrecognized id fails closed.
- Roles: OR across recognized ids. If none remain, the filter is off. Empty job roles are unknown and pass. A known non-overlap fails.
- Experience: overlap, or “hide unknown”. The fresher-friendly extraction flag can include a job outside the year range. A title intern/entry counts as fresher only when inferred experience is allowed. A corrupt employer range fails closed when the filter is active. A reversed search fails `experience_order`.
- Job type and work mode: unstated is unknown and passes; a stated mismatch fails. `full-time`, `full_time`, and `fulltime` normalize. Apprenticeship is not internship.
- Location: unknown passes unless `hideUnknownLocation`. A known place outside the search fails even when relocate is on. `remoteIndia` plus a remote India-open scope matches without a city.
- Must-have skills: alias-collapsed. The first missing canonical name is the detail.
- Education, only when `educationEligibility` is on: level, fields, batch, CGPA, percent. Unknown does not fail. “Equivalent experience” skips level only. CGPA and percentage are not converted into each other. “Any degree” passes. “Any engineering” passes cs, it, ece, ee, mca, or any engineering.
- Company include: a blank company fails. Company exclude: a blank company is unknown and passes.
- Posted-within: `asOf` at UTC midnight minus the day count. A null posted time fails. This is a filter, not a score input.
- Salary: numbers are treated as INR, which is how extraction stores them. Unstated passes unless `hideUnstatedSalary`.

Shift, notice, and bond are not filtered.

## Assumptions

- A null profile, search, or opening does not throw. Null profile and search are empty, with filters off. A null opening fails `opening` and is not scored. An all-missing profile, search, and job scores 50, Possible match.
- Titles are not parsed. Only extracted seniority with confidence `high` suggests years. Confidence `medium` is the crawler’s years-only seniority and does not invent a second range.
- Experience fit is against the search range, not profile `fullTimeYears` or `experienceOverride`. If a later slice wants profile years, it copies them into `SearchQuery`.
- `locationUnknown` is kept on the opening. The score treats a location as unknown when the city list is empty and the job is not remote and open to India. A non-empty city list is stated evidence.
- Go, R, and C disambiguation stays in crawler extraction. The scorer only collapses aliases on names it is given.
- Freshness, salary, companies, posted-within, and minimum match do not change the percentage. Within a band, a newer lower score ranks before an older higher score. An older Strong match ranks before a newer Good match.
- Band edges that cannot survive hard filters are still defined by `score()`. `evaluate` returns no percentage for those openings.

## Tests

`api/src/test/java/tech/naukri247/accounts/MatchingTest.java` is plain JUnit. It builds one `ProfileCatalog` and does not start Spring or Postgres. Synthetic names only.

- `weightsAndBandCutsAreFixed`
- `bandEdgesComeFromTheScore` — 0, 39, 40, 50, 59, 60, 79, 80, 100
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
- `scoringTypeIsNotARoute`

## CI

Workflow `.github/workflows/api.yml`, job `accounts`, on push. `MatchingTest` runs inside the suite step because Surefire runs every test under `api/src/test`. The matching tests do not need the database; the job still provisions Postgres 18 and the other API checks.

Runs on this branch:

- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46804456833 (`a4499e073f4797d3061a644110eeb4af3d3b8d9c`) failed compile. Inside `JobOpening`, `batchYears()` hid `batchYears(JsonNode)`. Four tests also passed a builder where an opening was required.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46804850331 (`5b2b29ebd75cd907948d90677b9340624c43167d`) compiled the formatter's rewrite, ran the suite, and passed the browser steps. Surefire: `Tests run: 18, Failures: 0, Errors: 0, Skipped: 0` in `MatchingTest` (0.684 s). The job failed afterwards because committed source was not yet formatted.
- https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806527223 (`f26120c68083ce021f9cb15e509875366d147b3d`) is the green `api` run on the formatted source. Web https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806527198 and crawler https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806527191 also succeeded for that push. Web and crawler are unchanged by this slice.

The helper is `readBatchYears`. The four `fitJob` arguments call `build()`.

Exact suite command, after Temurin 25, the profile-catalog parity check, and google-java-format 1.37.0 `--replace` (whitespace only; the step does not fail the build on a diff):

```bash
mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify
```

No other workflow was added. Web and crawler workflows are unchanged and are not required for this slice.

## Left for later

MA-2 dictionary storage in the jobs schema, MA-5 through MA-10 (on-demand SQL, snapshots, infinite scroll, KV, budget), match percentage in the UI, a migration or `published_jobs` change, and any production read. `Matching` is injectable so that next private slice can call `evaluate` without a new public route.
