package main

import (
	"encoding/csv"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

type careerLead struct {
	hosts, crawls, lists, detailHosts map[string]bool
}

// careerLeads records archival evidence for ATSes under review. Its output is
// a research ledger, not a seed file. In particular, archives cannot establish
// current jobs, terms, a robots policy or an employer's name.
func careerLeads(seedFile, indexDir, output string) error {
	known, err := seed.Load(seedFile)
	if err != nil {
		return err
	}
	companies, boards := companyIndex{}, make(map[string]string)
	for _, b := range known {
		companies.add(b)
		for _, raw := range []string{b.Token, "https://" + b.Domain} {
			if l := boardLead(raw); pendingCareerSystem(l.System) {
				boards[l.Key] = b.Company
			}
		}
	}
	files, err := filepath.Glob(filepath.Join(indexDir, "*.cdx"))
	if err != nil {
		return err
	}
	found := map[string]*careerLead{}
	for _, path := range files {
		crawl, _, _ := strings.Cut(filepath.Base(path), ".")
		if err := scanFile(path, func(line string) {
			raw := cdxURL(line)
			l := boardLead(raw)
			if !pendingCareerSystem(l.System) {
				return
			}
			row := found[l.Key]
			if row == nil {
				row = &careerLead{
					hosts: map[string]bool{}, crawls: map[string]bool{},
					lists: map[string]bool{}, detailHosts: map[string]bool{},
				}
				found[l.Key] = row
			}
			row.hosts[l.URL], row.crawls[crawl] = true, true
			u := publicURL(raw)
			list, detail := archiveCareerPath(l.System, u)
			if list != "" {
				row.lists[l.URL+list] = true
			}
			if detail {
				row.detailHosts[l.URL] = true
			}
		}); err != nil {
			return err
		}
	}
	return writeCSV(output, []string{"board", "origins", "common_crawl_indexes", "archived_list_urls", "origins_with_archived_detail", "discovery_outcome", "seed_match"}, func(w *csv.Writer) {
		for _, key := range sortedKeys(found) {
			row := found[key]
			system, tenant, _ := strings.Cut(key, "/")
			match, outcome := boards[key], "duplicate_board"
			if match == "" {
				outcome = "possible_duplicate_company"
				for _, origin := range sortedKeys(row.hosts) {
					host := strings.TrimPrefix(origin, "https://")
					match = companies.match(seed.Board{Platform: system, Company: tenant, Token: tenant, Domain: host})
					if match != "" {
						break
					}
				}
			}
			if match == "" {
				outcome = "career_capture"
				if len(row.lists) == 0 && len(row.detailHosts) == 0 {
					outcome = "origin_only"
				}
			}
			writeRow(w, []string{key, joinedKeys(row.hosts), joinedKeys(row.crawls), joinedKeys(row.lists), joinedKeys(row.detailHosts), outcome, match})
		}
	})
}

func pendingCareerSystem(system string) bool {
	return system == "darwinbox" || system == "freshteam"
}

func joinedKeys(values map[string]bool) string { return strings.Join(sortedKeys(values), " ") }

var darwinListPath = regexp.MustCompile(`(?i)^/ms/(?:candidate/(?:[a-z0-9]+/)?careers|candidatev2/[a-z0-9]+/careers/(?:alljobs|home))/?$`)
var darwinDetailPath = regexp.MustCompile(`(?i)^/ms/(?:candidate/(?:[a-z0-9]+/)?careers|candidatev2/[a-z0-9]+/careers/jobdetails)/a[a-f0-9]+/?$`)
var freshteamDetailPath = regexp.MustCompile(`^/jobs/[A-Za-z0-9]+/[^/]+/?$`)

func archiveCareerPath(system string, u *url.URL) (list string, detail bool) {
	path := u.EscapedPath()
	if system == "darwinbox" {
		if darwinListPath.MatchString(path) {
			return path, false
		}
		return "", darwinDetailPath.MatchString(path)
	}
	if path == "/jobs" || path == "/jobs/" {
		return path, false
	}
	return "", freshteamDetailPath.MatchString(path)
}
