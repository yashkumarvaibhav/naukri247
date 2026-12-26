# Career cards and publication dates

## Progress

- Started at `b2517bb` on `task/career-card-details`. The first synthetic commit
  `c0b0331` reproduced stub acceptance and false freshness in Actions 51985858070.
- 51986718970 stopped at vet. Retained `cb82aab`, added follow-up fixtures in
  `a88ce01`, and pushed the unused import fix in `087704e`. Run 51987929032 reached tests.
- Added scoped detail reads, stable listing IDs, publication evidence and a separate
  recovery command. No live boards, databases, deployments or repairs were used.

## Reader audit against b2517bb

Compared the previous publication assignments and parsers with the changed paths in
`crawler/internal/platform`. This is a code and synthetic fixture audit. It does not
measure coverage or date accuracy on production boards.

“Aliases” means explicit camel or snake case publication fields on that job, including
`publish_date`, `publishDate`, `published_at`, `datePosted` and `postingDate`.
“Scoped HTML” includes job attributes, labelled dates, posting-specific time and
microdata, matched JSON state and a complete day in the element immediately below the
job heading. A page timestamp is weakest and needs a proven single detail.
All readers reject placeholder years, ambiguous unsupported dates and relative ages.

| Reader | Primary field or evidence | Fallback | Excluded or unknown |
|---|---|---|---|
| Career page, page | Own section or proved direct detail | Scoped HTML, matching JobPosting or streamed state | Neighbouring jobs, footer, unproved details |
| Career page, links | Detail JobPosting or scoped HTML | Own card date | Other cards, general list metadata |
| Career page, JSON | Original publication or row aliases | Labelled description | Generic creation, date, edit and start fields |
| Greenhouse | `first_published` or explicit original field | `published_at`, aliases or matching detail | `updated_at` alone |
| Lever | `publishedAt` or aliases | `lever.createdAt` as conservative lower bound | No valid timestamp |
| Ashby | RFC3339 `publishedAt` (last publication) | Legacy `publishedDate`, aliases | Invalid current stamp without fallback |
| Workday | Detail `jobPostingInfo.startDate` | Absolute `postedOn`, `datePosted`, `postedDate`, aliases | Today, yesterday, exact-looking or approximate day ages |
| SmartRecruiters | `releasedDate` | Aliases | Robots restriction remains, no repair requests |
| Workable | `published_on` | Aliases | Missing publication |
| Eightfold | `postedTs` in seconds | Matching position detail, aliases | Creation and update timestamps |
| Phenom | `postedDate` including compact zone | Requisition-matched JobPosting or validated embedded job | Created, updated and end dates |
| Freshteam | Matched JobPosting `datePosted` including UTC text | Scoped HTML on list card and detail | Wrong tenant or job, unverified detail |
| Zoho Recruit | Explicit publication or `Date_Opened` | Unique matching detail record, scoped HTML or description label | Duplicate or mismatched record |
| Keka | `publishedOn` | Aliases or description label | Year one, `publishedSinceDays` |
| Recruitee | Feed `published-at` | `published_at` | No valid feed stamp |
| Teamtailor | RSS `pubDate` | Existing RFC1123 variants | Invalid required feed data still fails safely |
| JSON-LD | Each JobPosting's `datePosted` | Publication aliases, labelled description | `validThrough`, unrelated objects |
| JSON-LD Radancy and Paradox | Verified JobPosting as above | Same object only | Unverified detail |
| Enterprise Radancy | JobPosting `datePosted` | Aliases | Ambiguous JobPosting |
| Oracle | `ExternalPostedStartDate` | `PostedDate`, aliases | Generic start date |
| SAP SuccessFactors | Classic job date, explicit detail field or JobPosting | Posting labels with locale-aware numeric parsing | Ambiguous day/month without locale |
| RippleHire | `jobPostingDate` | Aliases | No publication in matching record |
| BambooHR | `datePosted` | Aliases on job opening | Missing posting date |
| Breezy | `published_date` | Aliases or detail JobPosting | Generic modification fields |
| Kula | Verified detail JobPosting | Same-object publication aliases | No job-specific date |

The deliberate reductions from the base are Greenhouse edits, Workday relative ages,
placeholders and the career JSON fallbacks that do not establish publication. Those
include `created*`, `updated*`, `modified*`, `lastModified`, `lastUpdated`, generic
`date`, `startDate` and month-only values that formerly manufactured the first day.
Structural field counts remain separate. Explicit original dates outrank republication.
Unresolved contradictions or failed job binding can also withhold an unsafe value.
Lever creation is the only creation fallback. It may predate public availability.
