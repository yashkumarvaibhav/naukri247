# Avature • 2027-01-02

## Progress

From ae15195b on task/companies-release-3. [193076ca passed all seven jobs](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53222612921).
Final revision adds isolated stop and budget checks. See Actions for this commit.
No employer requests, enrollment, migration, rules change or release.
Local checks used `gofmt -w` on changed Go files and `git diff --check`.

## Candidate seeds

“Yes” covers a saved list and matching detail. Further pages use simulated responses.
Reconcile BMC with its existing links board before enrollment.

| Site | Works | Missing or limited | Suggested seed CSV |
|---|---|---|---|
| Deloitte US-India | Yes | 318 results | `Deloitte US-India,deloitte.com,careerpage,https://usijobs.deloitte.com/en_US/careersUSI/SearchJobs/india/,,avature,,false,Avature review,` |
| Siemens | Yes | 638 results need 107 pages, default 100 is partial | `Siemens,siemens.com,careerpage,https://jobs.siemens.com/en_US/externaljobs/SearchJobs/India,,avature,,false,Avature review,` |
| Lenovo | Yes | Generic Date ignored | `Lenovo,lenovo.com,careerpage,https://jobs.lenovo.com/en_US/careers/SearchJobs/India,,avature,,false,Avature review,` |
| Tesco | Yes | Feed day disagrees | `Tesco,tesco.com,careerpage,https://careers.tesco.com/en_GB/careers/SearchJobs/India,,avature,,false,Avature review,` |
| Electronic Arts | Yes | No explicit posting day | `Electronic Arts,ea.com,careerpage,https://jobs.ea.com/en_US/careers/SearchJobs/India,,avature,,false,Avature review,` |
| Bain & Company | Yes | FolderDetail | `Bain & Company,bain.com,careerpage,https://careers.bain.com/jobs/SearchJobs/India,,avature,,false,Avature review,` |
| BMC Software | Yes | Existing board | `BMC Software,jobs.bmc.com,careerpage,https://jobs.bmc.com/Careers/SearchJobs/India,,avature,,false,Avature review,` |
| Bloomberg | Yes | No explicit posting day | `Bloomberg,bloomberg.com,careerpage,https://bloomberg.avature.net/careers/SearchJobs/India,,avature,,false,Avature review,` |
| Xerox | Yes | Generic Date ignored | `Xerox,xerox.com,careerpage,https://xerox.avature.net/en_US/careers/SearchJobs/India,,avature,,false,Avature review,` |
| Maximus | No | Static Job-Description links, no saved detail | — |
| Kyndryl | No | JavaScript searchJobsList widget, no rendered rows | — |
| Gensler | No | Same widget, no rendered rows | — |
| HARMAN | No | Saved TLS verification failed | — |

Tesco 221636 has RSS 2026-12-08 and datePosted 2026-12-22. Tesco 214838 agrees
on 2026-11-13. No matching Deloitte or Bain IDs in the saved feeds. Ignore all feeds.
Use datePosted, Siemens Posted since or BMC Date Published, otherwise leave the day unset.
