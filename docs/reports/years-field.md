# Experience field precedence · 2027-01-01

## Progress and measured results

At `6eb21f02`, 24/56 clear texts won and one other job changed wrongly. With the correction **49/56 won with both requested bounds, 0 changed wrongly, 39 fields stayed, 0 lost years**. All 14 field, 13 unclear and 5 overlap cases stayed, including 31208. All 24 previous correct overrides survived. Hidden 87 unmeasured.

From `crawler/`, ran `nice go run -buildvcs=false ./tools/years-field < "$INPUT/known.jsonl" > /tmp/n247-88.jsonl` with INPUT pointing at the owner's input directory. Compared 88 unique IDs, sources and both bounds with the labels and prior results. Blank upper endpoint means open. No examples committed.

| First blocking check at 6eb21f02 | Recovered IDs | Still kept the field |
|---|---|---|
| Another duration, including history or narrower work (11) | 13862, 23126, 27355, 56561, 56992, 36110, 56935, 56659, 38961 | 45506 competing labeled amount, 56942 several pipe-separated amounts |
| Selected evidence classified as skill, degree or leadership (6) | 41461, 37498, 56513, 37792 | 36130 and 31245 leadership |
| Header scope (5) | 56870, 56640, 56526, 29817 | 45508 unlabeled band |
| Role wording outside the previous patterns (7) | 13852, 56518, 47869, 56647, 52445 | 31279 missing separator, 56919 domain and product |
| Inline heading changed quote boundaries (2) | 45496, 39212 | — |
| Later leadership wording affected the first amount (1) | 36047 | — |

## Rule and rollout

CR-6 compares the existing selected required role statement in months, with inclusive endpoints and open maxima. Keep the field for overlap, preferences, adjacent bare numbers, competing role bands or uncertain scope. Check all durations, including beyond the eight excerpts. A lower floor alone never proves a specialty. Scope each amount separately and allow supporting tool or leadership requirements under a clear total. No reader or no-field change. Keka, RippleHire, Zoho Recruit, BambooHR and generic career pages share this path. The winner drives seniority, fresher and early-career flags and selected evidence. Details retain both values and `text over site field`.

**Extraction 9 → 10** invalidates old persisted precedence even when the description did not change. On the next crawl, fresh bodies use the new extractor. When `store.touchSource` handles a reused body below v10, it reads the stored compressed description and details including the original field, refreshes experience, seniority, fresher, skills evidence and closing facts, and includes the version in the posting hash. This applies across sources, including jobs without fields. It does not force network refetches or sweep untouched rows. **filter.RulesVersion still needs a separate bump** before rollout.

## Tests and Actions

Extended `TestStructuredExperienceWinsOverDescription` and `TestStoredExperienceReading`. Updated version assertions in `TestRegistryOnlyChangesSkills` and `TestSkillsFromDutiesPostings`. Added `TestWholeJobOverField`, `TestKeepSiteYears`, `TestExportBounds` and `TestSiteFieldContext`.

Tests first in `crawler / other`. [d8cf86bd](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53148195078/job/164581147478) retained 2–4 over 6–8 on ingest and replay. [0b03c6d530b741ee0636c30f37ea7653c393b5d2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53153038065/job/164596333064) failed at years_field_test.go:89 and :102, retaining eight clear statements and accepting adjacent numbers and suggested years. Remaining jobs superseded.

[5af69c0508789ba10b5f5880034e23b39200d6dd, crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53153728795/job/164598631168) failed `TestSiteFieldContext` at :91. An overall statement made the next tool requirement look like a header. Only duration-free headings now carry forward. Repeated the comparison with unchanged counts. CI runs crawler lint, both Linux builds and race tests on the correction.
