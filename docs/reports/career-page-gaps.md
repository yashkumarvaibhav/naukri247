# Career page gaps

## Progress

Analysis at b67d9165 before repairs. Read-only 2027-01-02 inputs. Two hundred saved responses including one 403 (510). All 515 reviewed pages contribute to the human baseline. 89 answers were inconclusive. Only 810 of the 1,706 yes/yes rows have an exact open title in the affected-page replay. Other pages have no supplied HTML or did not reproduce. The replay uses page mode and supplies no details. A hit is a case-insensitive title on that page, counted per survey row, including repeats. It measures reader candidates before location, classification, deduplication and holds.

## A — 152 browser negatives

| Evidence | Rows | Old hits | New hits | Page number and examples | Plan |
|---|---:|---:| ---: |---|---|
| Static text disagrees with browser list or title | 61 | 60 | 60 | 15 SRE (Site Reliability Engineer) · 15 Lead Developer · 19 Full Stack Developer | later |
| Not in captured markup under reviewed title | 30 | 1 | 1 | 13 Power BI Developer and Architect · 13 Datadog Architect · 13 Product designer | later |
| Labels, prose, tags or role examples | 21 | 20 | 20 | 23 Architect, deploy, and maintain custom · 47 Delivery · Compliance · QA · 61 Full Stack | later |
| Markup only, outside static text | 14 | 0 | 0 | 22 Senior System Administrator · 22 Linux Monitoring Manager · 22 Technical Writer | later |
| Static sections disabled at every breakpoint alongside live openings | 10 | 10 | 0 | 20 Sr D365 Developer (Power Platform) · 20 Senior Microsoft Dynamics 365 Developer · 20 Project Manager | repaired in reader |
| Explicit vacancy-free notice beside list or inactive accordion | 10 | 10 | 0 | 72 Senior full stack developer · 72 AI/ML engineer · 72 Mobile app developer | repaired in reader |
| Individual closure or interest pool | 6 | 4 | 4 | 163 Senior Software Engineer (Angular) · 214 GRC Associate · 307 Trading Systems Engineer Engineering | later |

## B — 642 browser additions

| Evidence | Rows | Old hits | New hits | Page number and examples | Plan |
|---|---:|---:| ---: |---|---|
| Text hit without exact reader title, includes fragments | 163 | 0 | 0 | 2 React Typescript · 2 Senior Test Automation · 2 Machine Learning Engineer | later |
| JavaScript postback pages beyond saved grid | 126 | 0 | 0 | 2 Oracle PL/SQL · 2 Platform Engineer · 2 React Native Developer | later |
| Stored, insufficient role evidence without hold | 109 | 70 | 70 | 1 Lab technician · 2 Product Development Engineer – BMCSJP00011905 · 4 Data Enrichment consultants | later |
| Reader emits title, no exact stored match | 52 | 52 | 52 | 2 Full Stack Developer · 4 ML Engineers · 17 Consultant/Lead Consultant - PCI | later |
| Linked cards on truncated board at detail budget | 37 | 37 | 37 | 496 Guidewire ClaimCenter System Architect · 496 Guidewire Digital Portals System Architect · 496 Guidewire Cloud Platform (GWCP) System Architect | later |
| Further listing UI, pagination or load more | 36 | 0 | 0 | 106 MERN Stack Developer · 106 React Native Developer · 106 Mobile Engineer (iOS Native Developer) | later |
| Absent from response, dynamic or changed list unverified | 34 | 0 | 0 | 5 Contractor · 5 Senior D365 Techno Functional · 7 R Analytics Support (SA_ID_CHN_000014) | later |
| Same title shown, identity unresolved | 29 | 29 | 29 | 16 Design Engineer - DFT · 37 Windchill Developer - MPL Extensions · 40 Teamcenter Developer | later |
| Short heading with matching Apply metadata and modal | 22 | 0 | 22 | 1 Design Verification- Fusa · 1 DFD Validation · 1 Design Verification: PAGLS | repaired in reader |
| Stored with hold | 14 | 8 | 8 | 59 Senior UI Developer/UI Developer (React JS / Angular JS) · 59 DevOps Engineer · 64 Senior Tibco Consultant | later |
| Short accordion heading with labelled job role and Apply | 13 | 0 | 13 | 127 Desktop L1 · 127 Storage L3 · 127 O365 L2 | repaired in reader |
| Markup only, outside static text | 5 | 0 | 0 | 22 Technical Support Lead - Endpoint · 22 Jira Administrator · 22 Detection Engineer/Endpoint Security Engineer | later |
| Spelling or title variant | 1 | 0 | 0 | 2 Dotnet Developer | later |
| Stored location rejection | 1 | 1 | 1 | 64 Apigee Architect | later |

Employer plus case-insensitive title first separates 29 shown, 124 stored without display and 489 unmatched. Holds take precedence over a weak classification. The remaining rows use reader output, then alphanumeric substring checks in parsed text and markup, then navigation evidence. A substring can be another job's skill. Singletons show the only available example. These are evidence groups, not proof of historic crawl decisions. No distinct external hiring-system link was confirmed for the missing rows. Unknown places alone cannot establish a location rejection.

The largest groups cannot safely be repaired as a unit. Page 2 has Page$2, Page$3 and Last postbacks. Only the first response is available. Pages 106, 117 and 196 have pagination markup, a paginated cards container or Load more. The captures cannot establish which additional response supplied each title. Page 496 offers 46 linked cards and reaches 40 detail attempts. All 37 missing titles already parse. At most six links fall past that limit on a cold run. No saved detail responses or rejection history establish why the others did not persist. Page 514 also emits all ten names but only has counts and experience in the list. Keep request limits and proof requirements intact. Weak role decisions include generic Consultant and Staff Engineer titles. Do not promote them wholesale or override holds.

Work in descending size of reproducible failures. Require job-specific proof for short names. For inactive lists require either explicit local vacancy wording or static all-device suppression alongside a separate live list. Preserve paginated items and collapsible content.

## Results and limits

Analysis committed first in 81e9c08e. Regression fixtures in 2485b79f and 1baec895 failed before the corresponding repairs. RulesVersion 13 → 14. No migrations, site keys, network changes, live crawls or hold changes. The comparison checks the open source ID and title together for every old candidate matching a confirmed good row. Counts below are survey rows except for the first and last lines.

| Measure | Before | After |
|---|---:|---:|
| Open source IDs across captured lists | 1,601 | 1,611 |
| Confirmed good exact hits | 810 | 810 |
| A exact hits | 105 | 85 |
| Inconclusive exact hits | 7 | 7 |
| B exact hits | 197 | 232 |
| Additional loader calls refused offline | 190 | 190 |

Zero matched good source IDs lost or renamed. Of the other 896 good reviews, 761 are outside the captures and 135 lack an exact baseline title on their captured page. No increase in attempted requests on any page. Only five lists changed.

- Page 1 went from 26 to 48. A short heading, Apply metadata, linked dialog's first paragraph and description must agree. Two Analog Layout survey rows share a title. This is a title comparison, not independent verification of vacancies.
- Page 127 went from 4 to 17. Fragment-linked headings require a local Job Role label, additional evidence and their own Apply link.
- Page 20 went from 14 to 2. An untargeted all-breakpoint-disabled section has a separate live job section alongside. Additional candidates closed beyond the ten reviews were CUX Designer and a second Project Manager.
- Page 72 went from 7 to 0 under an explicit notice immediately after the table. Product manager was outside the six negatives.
- Page 152 went from 6 to 0 under an empty-state notice immediately before a hidden block. Business Development Manager and PHP developer were outside the four negatives.

The 25 closed candidates include those five additional IDs. The 35 additions are reader candidates. No claim of new public visibility, expiration or production changes follows from the replay. The remaining survey discrepancies are 132 A and 607 B including rows already emitted or not reproducible. The one location decision concerns Apigee Architect on page 64. The spacing variant is Dotnet Developer versus Dot Net Developer on page 2. Similar titles with different seniority or specialization are not merged.

## Reproduction

From the repository root with Go and Python 3, run

```sh
python3 crawler/cmd/careercompare/compare.py /home/yashkumarvaibhav/Desktop/IIITD/JobSearchEngine/research/career-page-gaps/input > /tmp/career-page-gaps.csv
```

The driver extracts only the baseline Go module files and internal packages into a temporary directory, runs the same helper against each version and prints all 515 page numbers. Blank counts mean no capture. Errors include HTTP refusals and invalid portals. Requests are attempted secondary loads, never outbound requests. The program exits nonzero on loss of a matched good ID. Use --base to compare a different local revision.

Local checks run from crawler included `go test ./internal/platform/careerpage -run '^TestCareerPageGaps$' -count=1` (red then green) and the individual role_bullets and role_education cases (red before support). Ran the snapshot helper with `go run` on both revisions over the full input, compared the outputs with the driver's compare function and exercised the complete driver on a four-page subset. Full checks run only in Actions.

## CI evidence

Run [53198033317](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53198033317) was superseded. Run [53198450866](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53198450866) at f730930a6de6b9ee8b088d0d4697f2b7850dd296 failed two jobs. Crawl 164739920035 reported an unexpected detail read at marks_cache_test.go:160 and marks-checked:14:sig0 at line 283. Store-2 164739919964 returned false at posting_date_crawl_test.go:672 and :718 because the queries required version 13. Changed current-version expectations to filter.RulesVersion, retaining stale-version fixtures and all day, city, hold and cache assertions.
