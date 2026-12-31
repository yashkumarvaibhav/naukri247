package store

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

type dateSnapshot struct {
	Version int       `json:"version"`
	At      time.Time `json:"at"`
	Rows    []dateRow `json:"rows"`
}

// Only verified days participate in historical comparisons. The remaining
// observations are needed for this report only.
type dateRow struct {
	ID                     int64  `json:"i"`
	Company                int64  `json:"c"`
	System                 string `json:"s"`
	Kind                   string `json:"k"`
	Day                    string `json:"d,omitempty"`
	Kept                   string `json:"p,omitempty"` // Pending comparison only. Never counts toward coverage.
	name                   string
	display                string
	read, missing, invalid bool
}

type dateShare struct {
	Total    int64 `json:"total"`
	Verified int64 `json:"verified"`
}

func coverageFell(old, now dateShare) bool {
	return old.Total >= 50 && now.Total >= 50 &&
		10*(old.Verified*now.Total-now.Verified*old.Total) > old.Total*now.Total
}

type dateGroup struct {
	Company  int64  `json:"company_id"`
	Employer string `json:"employer"`
	System   string `json:"system"`
	Category string `json:"category"`
	Day      string `json:"day,omitempty"`
}
type dateFinding struct {
	dateGroup
	IDs   []int64 `json:"job_ids"`
	Count int     `json:"count"`
}
type dateReport struct {
	At       time.Time            `json:"at"`
	Previous time.Time            `json:"previous"`
	Baseline bool                 `json:"baseline"`
	Jobs     int                  `json:"jobs"`
	Counts   map[string]int       `json:"counts"`
	Before   map[string]dateShare `json:"before"`
	Now      map[string]dateShare `json:"now"`
	Findings []dateFinding        `json:"findings"`
}

var dateCategories = []string{"missing", "lost", "invalid_eligibility", "future", "later", "concentration", "coverage_drop"}

type companyDay struct {
	company int64
	day     string
}
type dateTotals struct {
	shares    map[string]dateShare
	companies map[int64]int
	days      map[companyDay]int
	jobs      int
}

// Rows are ordered by job then system. Cross-posts count once for the
// employer and once in each distinct system's coverage denominator.
func summarizeDates(rows []dateRow) dateTotals {
	totals := dateTotals{shares: make(map[string]dateShare), companies: make(map[int64]int), days: make(map[companyDay]int)}
	for i, r := range rows {
		share := totals.shares[r.System]
		share.Total++
		if r.Day != "" {
			share.Verified++
		}
		totals.shares[r.System] = share
		if i > 0 && rows[i-1].ID == r.ID {
			continue
		}
		totals.jobs++
		totals.companies[r.Company]++
		if r.Day != "" {
			totals.days[companyDay{r.Company, r.Day}]++
		}
	}
	return totals
}

func (t dateTotals) concentrated(key companyDay) bool {
	n := t.days[key]
	return n >= 20 && 2*n >= t.companies[key.company]
}

// A confirmation from any linked system resolves the pending comparison
// for the whole job. Leave read flags intact for attribution of lost dates.
func postingComparison(previous dateRow, links []dateRow) string {
	prior := cmp.Or(previous.Kept, previous.Day)
	pending := ""
	if prior != "" && (previous.Kept != "" || links[0].Day == "") &&
		!slices.ContainsFunc(links, func(r dateRow) bool { return r.read }) {
		pending = prior
		prior = ""
	}
	for i := range links {
		links[i].Kept = pending
	}
	return prior
}

// compareDates also prepares now.Rows for persistence. Only current rows
// receive history, so a closed job cannot leave a pending comparison.
func compareDates(old, now dateSnapshot) dateReport {
	a, b := summarizeDates(old.Rows), summarizeDates(now.Rows)
	report := dateReport{At: now.At, Previous: old.At, Baseline: old.At.IsZero(), Jobs: b.jobs, Counts: make(map[string]int),
		Before: a.shares, Now: b.shares, Findings: []dateFinding{}}
	for _, key := range dateCategories {
		report.Counts[key] = 0
	}
	if report.Baseline {
		return report
	}
	drops := map[string]bool{}
	for system, share := range b.shares {
		if coverageFell(a.shares[system], share) {
			drops[system] = true
		}
	}
	report.Counts["coverage_drop"] = len(drops)
	groups := map[dateGroup]int{}
	last := map[string]int64{}
	today := now.At.In(indiaDay).Format(time.DateOnly)
	j := 0
	var prior string
	for i, r := range now.Rows {
		if i == 0 || now.Rows[i-1].ID != r.ID {
			for j < len(old.Rows) && old.Rows[j].ID < r.ID {
				j++
			}
			prior = ""
			if j < len(old.Rows) && old.Rows[j].ID == r.ID {
				end := i + 1
				for end < len(now.Rows) && now.Rows[end].ID == r.ID {
					end++
				}
				prior = postingComparison(old.Rows[j], now.Rows[i:end])
			}
		}
		add := func(category, day string) {
			key := dateGroup{r.Company, r.name, r.System, category, day}
			index, ok := groups[key]
			if !ok {
				index = len(report.Findings)
				groups[key] = index
				report.Findings = append(report.Findings, dateFinding{dateGroup: key})
			}
			group := &report.Findings[index]
			group.IDs = append(group.IDs, r.ID)
			group.Count++
			if category != "coverage_drop" && last[category] != r.ID {
				report.Counts[category]++
				last[category] = r.ID
			}
		}
		if r.missing {
			add("missing", "")
		}
		if prior != "" && r.Day == "" && r.read {
			add("lost", "")
		}
		if prior != "" && r.Day > prior {
			add("later", "")
		}
		if r.invalid {
			add("invalid_eligibility", "")
		}
		if r.display > today {
			add("future", "")
		}
		key := companyDay{r.Company, r.Day}
		if b.concentrated(key) && !a.concentrated(key) {
			add("concentration", r.Day)
		}
		if drops[r.System] && r.Day == "" {
			add("coverage_drop", "")
		}
	}
	return report
}

func (r dateReport) dirty() bool { return len(r.Findings) > 0 }

func (r dateReport) summary() string {
	var out strings.Builder
	if r.Baseline {
		out.WriteString("baseline created ")
	}
	fmt.Fprintf(&out, "jobs=%d groups=%d", r.Jobs, len(r.Findings))
	for _, k := range dateCategories {
		fmt.Fprintf(&out, " %s=%d", k, r.Counts[k])
	}
	r.writeDetails(&out)
	return out.String()
}

// Build a separate console view. Coverage has exactly one group per
// employer and system in Findings, so each such group adds one employer.
func (r dateReport) writeDetails(out *strings.Builder) {
	buckets := make(map[string][]dateFinding)
	employers := make(map[string]int)
	for _, f := range r.Findings {
		if f.Category == "coverage_drop" {
			employers[f.System]++
			continue
		}
		buckets[f.Category] = append(buckets[f.Category], f)
	}
	for system := range employers {
		share := r.Now[system]
		buckets["coverage_drop"] = append(buckets["coverage_drop"], dateFinding{
			dateGroup: dateGroup{Category: "coverage_drop", System: system}, Count: int(share.Total - share.Verified),
		})
	}
	remaining, omitted := 40, 0
	for _, category := range dateCategories {
		lines := buckets[category]
		if len(lines) == 0 {
			continue
		}
		slices.SortStableFunc(lines, func(a, b dateFinding) int {
			return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Employer, b.Employer), strings.Compare(a.System, b.System))
		})
		// Reserve one slot for each nonempty category still to come.
		delete(buckets, category)
		take := min(len(lines), remaining-len(buckets))
		remaining -= take
		omitted += len(lines) - take
		for _, f := range lines[:take] {
			if category == "coverage_drop" {
				fmt.Fprintf(out, "\nsystem=%q category=coverage_drop count=%d before=%.2f%% now=%.2f%% employers=%d",
					f.System, f.Count, r.Before[f.System].percent(), r.Now[f.System].percent(), employers[f.System])
				continue
			}
			fmt.Fprintf(out, "\nemployer=%q system=%q category=%s count=%d ids=%v", f.Employer, f.System, f.Category, f.Count, f.IDs[:min(3, len(f.IDs))])
		}
	}
	if omitted > 0 {
		fmt.Fprintf(out, "\nomitted=%d", omitted)
	}
}

// Coverage alerts require at least 50 jobs in both snapshots.
func (s dateShare) percent() float64 { return 100 * float64(s.Verified) / float64(s.Total) }
