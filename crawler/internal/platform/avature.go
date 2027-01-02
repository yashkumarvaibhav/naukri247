package platform

import "strings"

// AvaturePortal describes the pagination and detail routes actually observed
// on a reviewed search. No host, locale or search term comes from page links.
type AvaturePortal struct {
	Root, Paging, Detail string
	Width                int
}

func ReviewedAvature(token string) (AvaturePortal, bool) {
	var p AvaturePortal
	switch token {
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
	p.Root, _, _ = strings.Cut(token, "/SearchJobs/")
	if p.Paging == "" {
		p.Paging = "job"
	}
	if p.Detail == "" {
		p.Detail = "JobDetail"
	}
	return p, true
}

const Avature = "avature"
