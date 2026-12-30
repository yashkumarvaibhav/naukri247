# CR-5 place labels and office addresses

## Progress

2026-12-30 · Started on `task/place-scope-office` at `cbcfadb115ad472ddcdef0d5b739e72d103f374a`.
Tests first. Synthetic loopback feeds exercise the connectors and postingPlace for
both employer settings. Rules v7 failed at `75f54865db76a038bdd8b29fd4d9ea24f216914e`
in [run 52776417870, crawler / crawl 163353974522](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52776417870/job/163353974522).
`TestReaderOfficeScope` at place_office_test.go:116 and `TestOfficeLabelBoundaries` at
line 161 got `drop_location` for all 23 positive shapes. Line 118 showed
`Country="Romania - Bucharest"`. Career page JSON returned empty Text with USA
because the top-level country stopped the search at an absent key. All
negative controls passed. Pushing the fix without waiting for the store job.

## Reader coverage

These are synthetic responses through `connector`, `Fetch` (Workday uses
`Detail`), `platform.Posting`, `postingPlace`, `toLocs` and `DecidePosting`.
Both employer settings run on each parsed posting. A city result requires
the canonical city and IN. APAC requires remote mode and no inferred IN.
All traffic in these tests stays on the Actions runner's loopback interface.

| Reader and input | v7 | v8 |
|---|---|---|
| Ashby primary, India (Noida) beside Austin, Texas, USA | Drop | Noida |
| Ashby secondary, APAC, Australia, Japan beside AU with job remote flag | Drop | APAC |
| Teamtailor RSS, Remote - APAC beside street, Sydney, Australia | Drop | APAC |
| Recruitee XML, Remote (APAC) beside Harbour Office, Manila, PH | Drop | APAC |
| SmartRecruiters fullLocation, APAC - Singapore, Japan beside Singapore, SG, remote flag | Drop | APAC |
| Workable locations array, Remote (APAC) in city beside SG | Drop | APAC |
| Workable fallback, India (Noida) in city beside USA | Drop | Noida |
| Lever location, APAC, Australia, Singapore beside AU with remote workplace | Drop | APAC |
| Lever allLocations, four-office label beside RO | Drop | Pune |
| Greenhouse office location Remote - APAC with Sydney as office name | Drop | APAC |
| SuccessFactors HTML, four-office label | Drop | Pune |
| Keka jobLocations name India (Noida) beside Austin, US | Drop | Noida |
| JSON-LD jobLocation name Remote (APAC) beside Singapore, SG | Drop | APAC |
| Workday detail APAC (Australia, Japan) with remote type and Australia descriptor | Drop | APAC |
| Phenom embedded list, Remote - APAC beside Manila, Philippines | Drop | APAC |
| Breezy location name Remote - APAC beside Sydney, AU | Drop | APAC |
| BambooHR city Kochi in Japan | Drop | Drop |
| Zoho Recruit city Hyderabad in Pakistan | Drop | Drop |
| Career page JSON, India (Noida) with top-level USA | Drop | Noida |
| Oracle selected facet, primary India (Noida) beside US | Drop | Noida |

Four-office label — `France - Puteaux, Germany - Frankfurt, India - Pune, Romania - Bucharest`.
Only SuccessFactors inferred a country from the last comma segment. Its common
location reader serves the classic results, modern rows and detail pages.
Lever can attach one supplied country to every location. Oracle's separate
full-site scan still requires an IN code before CR-5. Radancy supplies only
address fields and has its own Indian-address requirement. Freshteam and
Eightfold pass free text without a paired structured address.

## Additional Ashby boundaries

| Label | Address or remote evidence | v7 | v8 |
|---|---|---|---|
| Remote - APAC | Sydney, AU | Drop | APAC |
| Remote (APAC) | Manila, no country | Drop | APAC |
| APAC | Singapore, SG and remote flag | Drop | APAC |
| APAC: Australia, Singapore, Japan | Sydney, AU and remote flag | Drop | APAC |
| India - Pune | Austin, US | Drop | Pune |
| India Street | London, GB | Drop | Drop |
| India sales | Austin, US | Drop | Drop |
| Austin | Austin, US | Drop | Drop |
| Remote | Sydney, AU | Drop | Drop |
| APAC | Remote: Australia, AU and remote flag | Drop | Drop |
| APAC | Sydney, AU without remote | Drop | Drop |
| APAC, Singapore, Japan | Singapore, SG without remote | Drop | Drop |
| Remote - APAC | London, GB | Drop | Drop |
| Remote - APAC | Sydney, Australia only, AU | Drop | Drop |
| Remote - APAC, must reside in Australia | Sydney, AU | Drop | Drop |
| APAC - Australia only | Sydney, AU and remote flag | Drop | Drop |
| Remote - APAC excluding India | Manila, PH | Drop | Drop |
| Anywhere in France, Belgium, Spain | Paris, FR | Drop | Drop |
| Remote - Europe | Paris, FR | Drop | Drop |
| Remote - Americas | Austin, US | Drop | Drop |
| Remote - Japan - APAC | Tokyo, JP | Drop | Drop |
| Remote, Europe Remote, Global | Paris, FR | Drop | Drop |
| Kochi | Kochi, JP | Drop | Drop |
| Hyderabad | Hyderabad, PK | Drop | Drop |
| Remote APAC or Australia | Sydney, AU | Drop | Drop |
| APAC, Australia, France | Sydney, AU and remote flag | Drop | Drop |
| India - Pune, Germany - Frankfurt, excluding India | Frankfurt, DE | Drop | Drop |
