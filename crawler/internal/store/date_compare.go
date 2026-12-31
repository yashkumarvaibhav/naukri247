package store

import (
	"fmt"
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

var dateCategories = []string{"missing", "lost", "later", "invalid_eligibility", "future", "concentration", "coverage_drop"}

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
	for _, r := range now.Rows {
		for j < len(old.Rows) && old.Rows[j].ID < r.ID {
			j++
		}
		prior := ""
		if j < len(old.Rows) && old.Rows[j].ID == r.ID {
			prior = old.Rows[j].Day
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
	for _, f := range r.Findings[:min(40, len(r.Findings))] {
		fmt.Fprintf(&out, "\nemployer=%q system=%q category=%s count=%d ids=%v", f.Employer, f.System, f.Category, f.Count, f.IDs[:min(3, len(f.IDs))])
	}
	return out.String()
}
