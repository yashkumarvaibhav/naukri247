# Company reader gaps, second round · 2027-01-02

## Progress

Actions 53236634158 replayed the Part A reader before changes. Of 97 employers, 36 had candidates (20 partial), 33 lacked an eligible place, 22 had no proven listing, three had short bodies, one lacked a technical match and two had no successful response.

Actions 53241316729, job 164877023515 found **44 employers and 128 candidates**, up from 36 and 112. Nine employers gained coverage. Four apparent jobs were captions at APRUMO, PPLIO and Srev Evolution. PPLIO lost its only match. Srev now has a backend engineer in place of a work-culture heading. Of the 44 lists, 23 are partial and cannot establish expiry.

The reader separates map badges from adjacent fields, recognizes qualified city and work-mode lines, and scopes office headings to one section. It rejects generic internship, marketing and action captions. No further common repair with evidence for three employers was identified. Missing details, scripts, address-only locations and short text remain unresolved.

Counts use open technical postings with an eligible place and at least 100 normalized characters. Redaction and omitted scripts can affect recognition. A count does not prove the example job or live publication. In Actions run `go test -v -run '^TestSavedReader$' ./cmd/careercompare` from crawler. The test uses only indexed fixtures and guards all 506 open and 177 eligible first-round IDs including Mirafra, known years, and the second round’s eligible IDs.

| Employer | Before | Now | Reason if unreadable or incomplete |
|---|---:|---:|---|
| Nerdy | 1 | 1 | Incomplete list |
| Pavans Group | 1 | 1 |  |
| Quickupp Softech | 1 | 1 |  |
| Softcarve | 0 | 0 | City filter and address only |
| Arth Infosoft | 0 | 0 | No proven listing |
| Asneh Technology | 0 | 0 | Remote without job-specific India proof |
| EduPlux ERP | 4 | 4 | Incomplete list |
| ZealElectroMech | 0 | 0 | Office address insufficient |
| 4BaseCare | 0 | 1 |  |
| 99 Graphics Design | 0 | 0 | No proven listing |
| Airlinq | 2 | 2 |  |
| Algonox | 1 | 1 | Incomplete list |
| Appycodes | 0 | 1 |  |
| Brilyant | 0 | 0 | Detail buttons without saved job details |
| Consilium Software | 2 | 2 | Incomplete list |
| Cybage | 0 | 0 | Under 100 characters |
| Datasoft Comnet Private Limited | 0 | 0 | No proven listing |
| DXC Luxoft | 1 | 1 | Incomplete list |
| EffOne | 0 | 0 | Skills table without job text or apply proof |
| Entra Innovations | 0 | 0 | No eligible job location |
| Geopits | 3 | 3 | Incomplete list |
| Globosoft | 1 | 1 | Incomplete list |
| iBuild Software Solutions | 0 | 0 | Title in form options |
| Lagozon Technologies | 0 | 0 | No proven listing |
| MM Nova Tech | 1 | 1 |  |
| Nallas | — | — | No saved response |
| Netenrich | 3 | 3 |  |
| NetiSoft Consultants | 0 | 0 | No proven listing |
| Nexzu Mobility | 4 | 4 |  |
| Nikhilon | 0 | 0 | No eligible job location |
| Niyati Technologies | 0 | 0 | No eligible job location |
| NOVELIC | 0 | 0 | List links without saved details |
| NSIQ INFOTECH | 0 | 0 | No eligible job location |
| OMP | 1 | 1 | Incomplete list |
| Optimized Solutions | 0 | 2 |  |
| OrderStack | 3 | 3 | Incomplete list |
| Panashi FZCO | 0 | 0 | No eligible job location |
| PDSVISION | 0 | 0 | Under 100 characters |
| Phi Commerce | 1 | 1 | Incomplete list |
| Profinch Solutions | 1 | 1 | Incomplete list |
| ProLance IT LLP | 0 | 0 | No eligible job location |
| PRSsemicon | 0 | 0 | No eligible job location |
| Rapifuzz | 1 | 1 | Incomplete list |
| Render Infotech | — | — | Redirect without a saved secure page |
| Serosoft Solutions Pvt. Ltd. | 0 | 0 | No eligible job location |
| Shopify | 0 | 0 | India in location filter |
| Siemens | 0 | 0 | No eligible job location |
| SiGaN Semiconductors Pvt Ltd | 0 | 0 | No eligible job location |
| Softdel | 2 | 2 | Incomplete list |
| Softfix Technologies | 0 | 0 | No eligible job location |
| SolidCAM | 6 | 6 |  |
| Spintronics AI | 0 | 0 | No eligible job location |
| StrApp Business Solutions | 0 | 0 | No eligible job location |
| Suryavanshi Ventures | 0 | 0 | No eligible job location |
| Sybrant Technologies | 0 | 0 | No eligible job location |
| Tachyon360 System Solutions | 0 | 0 | No proven listing |
| Technoforte Software | 0 | 0 | No eligible job location |
| Testing Mavens | 0 | 0 | No eligible job location |
| TGH Software Solutions | 0 | 0 | No eligible job location |
| The Cigna Group | 0 | 0 | No proven listing |
| Trika Technologies | 1 | 1 |  |
| Turqosoft Solutions | 0 | 0 | No proven listing |
| UltraModern Technologies Pvt. Ltd. | 3 | 3 | Incomplete list |
| Windfall Productions | 0 | 0 | No eligible job location |
| 3SD Solutions | 7 | 7 | Incomplete list |
| Sasken Technologies | 0 | 0 | Loading shell |
| Citrus Informatics | 12 | 12 |  |
| Yelsons India | 0 | 0 | No proven listing |
| Qualitas Technologies | 2 | 2 |  |
| Mercury Powerica | 0 | 0 | Example title absent from saved text |
| APRUMO | 19 | 17 | Partial, two captions removed |
| NexoraTechnoSoft | 3 | 3 |  |
| Kylient | 2 | 2 | Incomplete list |
| GreenDarts | 7 | 7 | Incomplete list |
| CloTech AI | 0 | 0 | Example title absent from saved text |
| PPLIO | 1 | 0 | Internship label removed, remote roles lack India proof |
| NewWay Software | 0 | 0 | No proven listing |
| DM WebSoft LLP | 3 | 3 |  |
| White Label Fox | 0 | 2 | Incomplete list |
| IT WAYS | 0 | 0 | No eligible job location |
| EnactOn Technologies | 1 | 1 |  |
| Unfold Infotech | 0 | 0 | No open technical match |
| Globiz Technology | 0 | 5 | Incomplete list |
| LN Webworks | 0 | 1 |  |
| Synnefa Technologies | 0 | 3 |  |
| Hudini | 6 | 6 |  |
| Associative | 0 | 1 | Incomplete list |
| Provis Technologies | 2 | 2 | Incomplete list |
| Zectos | 0 | 0 | Under 100 characters |
| Callvia | 0 | 0 | Example title absent from saved text |
| Electrolab | 0 | 0 | No proven listing |
| Indian Institute of Technology Kharagpur | 0 | 0 | Loading shell |
| Srev Evolution | 1 | 1 | Partial, marketing heading replaced |
| Nexora Solutions | 0 | 0 | Example title absent from saved text |
| Amaramam Service Pvt Ltd | 0 | 0 | Example title absent from saved text |
| USH IT Solutions | 0 | 3 |  |
| Glorious Insight | 2 | 2 |  |

## Card heading line
- 5163eca8 made the whole summary a skipped heading. Other expanded rules changed labels, locations and preview years used by IDs.
- Keep 51c76709 whenever it returns any posting, before filtering. Only empty HTML results may expand. JSON has one unchanged reader.
- Reuse list and detail responses including misses. Refusals, challenges and robots stops cannot trigger expansion.
- TestLiveCardIdentity pins Tesark, Allmarc and Kpoint. TestCardHeadingLine and TestOtherCardHeadingLines cover Spintly, Phoenix and Ampcus.
- Open fault retained by request — Mirafra has 48 open rows, 33 with years. The Emulation Engineer preview mixes in other jobs.
  Its separate detail lacks the preview’s 3–12 years. Both IDs are pinned in the trimmed replay.
- cdba4a9e895926f30f4e58aeb7eaaa04128b9323 run 53256371320 crawler / other 164925099304 failed heading_test.go:40
  on omitted preview years and unknown structured job type. Restored years and checked the literal Full-Time line.
- c7c84913365c09e6f508b8316d8b10d99d307d4e run 53259828243 crawler / other 164936064553 failed replay_test.go:104
  on expanded IDs and reader_test.go:1156 on zero detail calls. Restored the live pagination guard and pinned live replay results.
- The earlier eligible counts describe expansion alone. A live posting now wins even when it fails later place or technical filters.
- Offline headline/compare.sh hit and headline/compare.py against 51c76709 found no differences across 399 jobs on 37 pages.
- Local checks used gofmt and git diff --check. Actions runs TestSavedReader and the careerpage tests.
