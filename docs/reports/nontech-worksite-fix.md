# CR-5 mixed worksite review

## Progress

2026-12-20 · Base `39d6ef8`. The live audit found that the original nil-location fixture
could not exercise the Indian city guard. The v3 proposal requires agreement between a
standalone foreign title qualifier and a direct employee worksite requirement.
Synthetic coverage uses mixed locations. No production action is part of this change.

2026-12-21 · Implemented the CR-5 exception, version 3 and the shared preview decision.
Crawler Actions is the verification gate. No local build, test, live request, SSH or database run.

2026-12-21 · Follow-up from `92abbb0`. `ConfirmedWorksite` now checks the lowercased title
with `hybridIsWorkplace` as it already did for the description. RulesVersion stays at 3.
`TestWorksiteHybridTitle` in filter, crawl and store exercises the filter, crawl decision
and stored preview classifier with Chennai and Al Khobar, unknown work mode and
“Candidates must work in Saudi Arabia.” The India guard protects “Engineer (Hybrid)
(Saudi Arabia)”. “Hybrid Cloud Engineer (Saudi Arabia)” still triggers `foreign_worksite`.
The four mixed-location cases below remain unchanged. Verification uses the branch push
to `crawler (task)` and its existing race suite and verbose benchmarks.

2026-12-21 · Follow-up from `0d2237e` (green [crawler run 50675551061](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50675551061)).
The employee requirement pattern now accepts “job location” alongside “work location”
and “work site”. The change keeps RulesVersion 3 and uses no employer or posting IDs.
The branch push runs the existing crawler suite and benchmarks in GitHub Actions.

## Rule and limits

Require one distinct foreign title qualifier and a complete statement assigning the job
to that location or requiring the applicant to work there. Country names use the existing
dictionary. A country qualifier can agree with a recognized city such as Al Khobar.
A Dubai title needs Dubai, even when another city shares its country. The new rule
records `foreign_worksite` as a geographic exclusion. It leaves CR-6 labels alone.

Keep the city protection for Indian alternatives, remote or hybrid options, conflicting
requirements, an absent body, or employer, client, market and travel references alone.
The match deliberately misses unfamiliar cities and indirect phrasing. Even an incidental
Indian place or remote mention can prevent a new exclusion. The old no-India title fallback
and description-only on-site check still apply independently.

- Workable provides current descriptions on the list. The crawler and technical witness
  check use the current posting. Stored detail-only conflicts get a fresh request even
  for a repeated signature. A failed refresh preserves scope and prevents marking the
  board complete. Version 3 invalidates v2 ETag reuse until a complete pass commits.
- The read-only preview and hold plan use the same rule with the stored body, city,
  country, work mode and remote scope. Neither can verify that the source still says
  what the snapshot says. Repeat the preview if evidence changes and discard stale
  manifests. The destructive tech-only command and publication writes are unchanged.

## Synthetic coverage

`TestWorksiteJobLocation` in filter and store uses “Piping Engineer (Saudi Arabia)”
with Chennai, Delhi NCR and Mumbai as the only feed cities. The listing passes the India
guard until “If selected, the job location would be onsite at Saudi Arabia.” confirms
`foreign_worksite` in both the filter and stored preview. Filter controls cover missing
text, an Indian alternative, hybrid and remote options, client references and travel.

| Audit reference | Indian sourcing locations | Independent description evidence |
| --- | --- | --- |
| 18586 | Bengaluru and Chennai | Selected candidate works on-site in Al-Khobar, Saudi Arabia |
| 18587 | Bengaluru | Selected candidate works on-site in Saudi Arabia |
| 18590 | Bengaluru | Work location in Al Khobar, Saudi Arabia |
| 22103 | Chennai with several foreign sites | Willingness to work in Saudi Arabia and adapt locally |

Numbers identify test scenarios only. Each listing first passes CR-5 with mixed structured
locations. The description then supplies the second signal. Other regressions cover a
stored source geography update, technical witness counts, remote detail, an unchanged
Workday signature with changed or unavailable detail, and replacement of a stored body
between previews. The original spot fixture still lacks real feed locations.

## Operator review before release

With owner approval in the configured crawler environment, use a fresh output path

```sh
naukri247 reclassify --dry-run --manifest-out out/naukri247-worksite-v3.json
```

This reads the published snapshot and writes review manifests, including numbered overflow
files. Independently reconcile all 19 candidates with current source text and the preview,
review every proposed removal and check a blind sample of 100 keeps. Record discrepancies.
The four examples are expected exclusions under the synthetic inputs. The other 15 need
review. No live effect or blind error rate has been measured here. Obtain separate owner
approval for each production action.

## Verification

GitHub Actions crawler run [50663402888](https://github.com/yashkumarvaibhav/naukri247/actions/runs/50663402888)
passed for integration commit `53741e1`. It ran `go test -race ./...`, the existing verbose
classifier and extraction benchmarks, store checks, vet, staticcheck, gosec, govulncheck
and both Linux builds. The final revision adds safeguards for employer and preferred
sections, structured remote detail tests and limits technical witness changes to the
new conflict check. Verify the exact final SHA separately in Actions.

| Spot label | Confident keep | Unsure | Drop |
| --- | ---: | ---: | ---: |
| keep | 270 | 11 | 0 |
| non_tech | 0 | 0 | 33 |
| foreign | 0 | 0 | 2 |
| non_tech_foreign | 0 | 0 | 1 |
| borderline (observed only) | 16 | 2 | 1 |

All 317 asserted outcomes passed. The labeled benchmark recorded 0.960 precision, 0.988 recall,
0.988 domain accuracy and 0.954 subdomain F1. The synthetic catalog holdout recorded 1.000 on
all four metrics. Both audit rounds and catalog incidents passed. These checks do not replace
the independent review of live removals and keeps.
