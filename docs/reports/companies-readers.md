# Company readers · 2027-01-01

## Progress

Regression tests first, then Recruitee and shared text fixes on `task/companies-readers`.
GitHub Actions only. No live board reads, enrollment, database access by the implementor or release.

## Changes and release exposure

Recruitee rejected any non-board host. The XML may now supply one additional public HTTPS
employer hostname across all offers, including inactive rows, repeated fields and the truncated
tail. No credentials, ports, other Recruitee boards or known hiring platforms. The reader
does no DNS or HTTP lookup of destinations. It keeps numeric IDs, link priority, board-relative
links and slug fallback. The 32 reported failures are candidates. The CSV lacks actual URLs.

Breezy detail in `platform/enterprise` passes JSON-LD descriptions to `htmltext.ToText`.
Table cells and several block elements lost their boundaries there. The converter now keeps
spaces between cells and line breaks around blocks while leaving inline words intact.
The Nexthire excerpt for 853ab5036db4 has no source HTML, so its original tags are unknown.

None of the supplied hosts appear in this revision's seed CSV. Its seven Breezy tenants are
rootstock-software, anovia, sa-global, marlabs, xanadustudio-ai, ontrac-solutions-llc and
vigil-global. Only descriptions with affected markup should change on reread. This also
applies to HTML from Greenhouse, Lever, Ashby, Workday, SmartRecruiters, Workable, Keka,
Zoho Recruit, Eightfold, Oracle, SuccessFactors, RippleHire, BambooHR, Kula, Radancy,
Phenom, Freshteam, Recruitee, Teamtailor, career pages and JSON-LD via direct conversion
or the crawl fallback. Exact production exposure was not measured.

## Verification

Red SHA `5f819cffe085b76bbb7af7ed30746397956f89a3`, run 53043799139,
`crawler / other` 164249407604. `TestEmployerLinks` failed on the employer URL,
`TestBreezyBlockBoundaries` produced “LevelSeniorPune ToolsDevOps” and
`TestBlockBoundaries` produced “CityPune”. Captured via
`gh api repos/{owner}/{repo}/actions/jobs/164249407604/logs`.

Green code SHA `63b16a1fe8891d87b2bc7eec2dc9a2a3980d39a8` includes Recruitee
`dde35835`. [Run 53044328619](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53044328619)
passed all seven jobs (build amd64/arm64, lint, samples, crawl, both store jobs and other).
[Job 164251244227](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53044328619/job/164251244227)
shows race tests passed for htmltext and all 17 platform packages.
To repeat, push a crawler change on a task branch and watch its run ID.
Commands used included `git diff --check`, `gofmt -w` on changed Go files,
`gh run watch 53043799139 --interval 12 --exit-status`,
`gh run watch 53044328619 --interval 20 --exit-status` and
`gh api repos/{owner}/{repo}/actions/jobs/164251244227/logs`.
