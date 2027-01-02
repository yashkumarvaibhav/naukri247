package platform

import "strings"

// AvaturePortal describes the pagination and detail routes actually observed
// on a reviewed search. No host, locale or search term comes from page links.
type AvaturePortal struct {
	Root, Paging, Detail string
	Width                int
	WidgetFeed           bool
}

func ReviewedAvature(token string) (AvaturePortal, bool) {
	var p AvaturePortal
	switch token {
	case "https://koch.avature.net/en_US/careers/SearchJobs/?953=%5B329289%5D&953_format=6152&listFilterMode=1&jobRecordsPerPage=6&":
		p.Width = 6
	case "https://www.metlifecareers.com/en_US/ml/SearchJobs/?12310=%5B116642%5D&12310_format=9873&7518=81476&7518_format=5110&listFilterMode=1&jobRecordsPerPage=6&":
		p.Width = 6
	case "https://bravura.avature.net/en_US/careers/SearchJobs":
		p.Width = 0
	case "https://careers.mt.com/en_US/careers/SearchJobs/?6608=%5B287%5D&6608_format=2584&listFilterMode=1":
		p.Width = 10
	case "https://avature.sandisk.com/Careers/SearchJobs":
		p.WidgetFeed = true

	case "https://usijobs.deloitte.com/en_US/careersUSI/SearchJobs/india/",
		"https://jobs.lenovo.com/en_US/careers/SearchJobs/India",
		"https://careers.tesco.com/en_GB/careers/SearchJobs/India":
		p.Width = 10
	case "https://jobs.siemens.com/en_US/externaljobs/SearchJobs/India":
		p.Width, p.Paging = 6, "folder"
	case "https://jobs.bmc.com/Careers/SearchJobs/India":
		p.Width = 6
	case "https://careers.bain.com/jobs/SearchJobs/India":
		p.Width, p.Paging, p.Detail = 10, "folder", "FolderDetail"
	case "https://xerox.avature.net/en_US/careers/SearchJobs/India":
		p.Width = 5
	case "https://jobs.ea.com/en_US/careers/SearchJobs/India",
		"https://bloomberg.avature.net/careers/SearchJobs/India":
		// Only a single page was observed. Require a range to infer a larger width.
	default:
		return p, false
	}
	p.Root, _, _ = strings.Cut(token, "/SearchJobs")
	if p.Paging == "" {
		p.Paging = "job"
	}
	if p.Detail == "" {
		p.Detail = "JobDetail"
	}
	return p, true
}

const Avature = "avature"
