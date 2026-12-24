# Shared skill registry

## Progress

- Started from db710a8 on task/skill-registry. Added regression tests first for the frozen classifier, phrase and alias ownership, profile merging, catalog repair and dry-run output. The 120-clause fixture omits job IDs and titles. CI pending.
- Added the public clause fixture explicitly because *.jsonl is ignored by default.
- Red CI confirmed the baseline. [Crawler 51555377831](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51555377831) found 98/166, with 4/104 wrong (12 GitHub, 14 Stimulus, 39 SQL, 63 Algorithms). The Trino ownership and preview regressions failed. [API 51555340231](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51555340231) failed only the new test at MS SQL.
- Sync now compares stored owners and repairs changes with a guarded upsert. Read-only preview compares sets per published job and reports the top 20 gains and losses by job count.
- Replaced capped extraction vocabularies with registry.json. Added metadata and integrity tests, isolated extraction ownership, list boundaries and contextual matching. Extraction version is 7. Exporter includes the data hash.
- Regenerated the additive profile catalog. API checks spelling ownership and provenance. Stored skills normalize on read and save, with independent maxima for years and level. Résumé list parsing retains compound slash spellings.
- [First registry CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51556597939) found 164/166 with 7/218 wrong. Restricted Foundation and memory terms to technical evidence, added Gulp, IIS and Pega, and moved extraction cues into registry data. Expanded punctuation and experience invariants.
- Added matching regression coverage for old names and metadata isolation. Applied CI Java formatting and refreshed the generated catalog. Extended résumé list handling to qualified slash terms and named service groups.
