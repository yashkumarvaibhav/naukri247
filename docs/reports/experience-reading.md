# Experience reading · 2026-12-24

## Progress

- Started from `bd1df42` on `task/experience-reading`. Added failing decision and evidence tests and 98 short development excerpts in label order. CI pending.
- Reviewed older degree expectations. Restored heading and degree context in the excerpts and removed trailing material after the last duration.
- Implemented scoped duration collection, bachelor and alternative selection, highest floor and overlap. The title path keeps its separate scope.
- Wired private evidence into fresh and stored coverage, with structured precedence and version 6.
- Added paired gain, loss, rise and fall counts to the existing read-only published-feed preview.
- Kept the supplied labels in the score and separate rule-based assertions for disputed or incomplete examples. Included the score in the verbose extraction job.

## Existing expectations

`TestFullDescriptionExperienceContext` now expects 6+ for all three bachelor 6+ / master 4+ cases (possessive degree names, spelled-out science degrees, reversed order across lines). Previously all three were unknown. The separate 4–5 role band still applies when a doctorate or master's path has a lower floor.

`TestAuditHoldoutYears` keeps the same precision and recall gates. These nine old negative labels expressly abstained on education paths. Each now uses the stated bachelor's path per rule 2.

| Old sample | New years | Reason |
|---|---|---|
| 9533 | 10+ | Bachelor's at least 10, master's at least 15 |
| 8531 | 17–18 | Bachelor's band, with a separate two-year management requirement |
| 8490 | 5–8 | Bachelor's band among three paths, Salesforce is preferred |
| 12054 | 8+ | Bachelor's plus eight, advanced degree plus six, design minimum four |
| 11872 | 4+ | Bachelor's four, master's three |
| 2614 | 15+ | Bachelor's 15, master's eight, no amount for equivalent experience |
| 8457 | 6–8 | Bachelor's band, unnumbered doctorate. Joined the fixture break inside “6 t … o 8 years” |
| 2739 | 8+ | Bachelor of Science eight, Master of Science six |
| 12121 | 4–6 | BE/BTech band follows the number, ME/MS/MTech is 2–4 |
