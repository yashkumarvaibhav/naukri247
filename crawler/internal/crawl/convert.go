package crawl

import (
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func toLocs(in []platform.Location) []filter.Loc {
	out := make([]filter.Loc, 0, len(in))
	for _, l := range in {
		out = append(out, filter.Loc{Text: l.Text, City: l.City, Region: l.Region, Country: l.Country, Remote: l.Remote})
	}
	return out
}

func plainOf(p platform.Posting) string {
	if t := strings.TrimSpace(p.DescriptionPlain); t != "" && !htmltext.HasMarkup(t) {
		return t
	}
	raw := p.DescriptionHTML
	if strings.TrimSpace(raw) == "" {
		raw = p.DescriptionPlain
	}
	return htmltext.Normalize(raw)
}

func toStore(p platform.Posting, place filter.Place, d filter.Decision, hasPlain bool) store.Posting {
	text := ""
	if hasPlain {
		text = plainOf(p)
	}
	exp := parse.ParseExperience(p.Title, text)
	sal := parse.ParseSalary(text, p.Compensation)
	var expMin, expMax *int16
	if exp.Known {
		v := clamp16(exp.Min)
		expMin = &v
		if !exp.MaxNil {
			m := clamp16(exp.Max)
			expMax = &m
		}
	}
	var salMin, salMax *int32
	if sal.Known {
		a := clamp32(sal.Min)
		b := clamp32(sal.Max)
		salMin, salMax = &a, &b
	}
	return store.Posting{
		SourceJobID:     p.SourceJobID,
		RequisitionID:   p.RequisitionID,
		Title:           p.Title,
		Locations:       place.Cities,
		CountryCodes:    place.CountryCodes,
		WorkMode:        place.WorkMode,
		RemoteScope:     place.RemoteScope,
		LocationUnknown: place.LocationUnknown,
		JobType:         parse.JobType(p.Employment, p.Title, text),
		ExpMin:          expMin,
		ExpMax:          expMax,
		SalaryMin:       salMin,
		SalaryMax:       salMax,
		SalaryCurrency:  sal.Currency,
		SalaryPeriod:    sal.Period,
		PostedAt:        p.PostedAt,
		ApplyURL:        p.ApplyURL,
		ApplyNorm:       normalize.ApplyURL(p.ApplyURL),
		Plain:           text,
		HasPlain:        hasPlain,
		Department:      p.Department,
		Team:            p.Team,
		Domains:         d.Domains,
		Subdomains:      d.Subdomains,
		TechUnsure:      d.Unsure,
		Fresher:         parse.FresherFriendly(p.Title, text, exp),
	}
}

// reuseStoredBody puts back the fields that came from the last detail fetch.
// A list row does not carry the JD, and its location, requisition, and apply
// link are often a shorter form of what the detail call stored. Writing the
// short form back would change the row on every crawl.
func reuseStoredBody(row store.Posting, info store.SourceInfo) store.Posting {
	row.Domains = append([]string(nil), info.Domains...)
	row.Subdomains = append([]string(nil), info.Subdomains...)
	row.TechUnsure = info.Unsure
	row.Fresher = info.Fresher
	row.ExpMin = info.ExpMin
	row.ExpMax = info.ExpMax
	row.SalaryMin = info.SalaryMin
	row.SalaryMax = info.SalaryMax
	row.SalaryCurrency = info.SalaryCurrency
	row.SalaryPeriod = info.SalaryPeriod
	row.Locations = append([]string(nil), info.Locations...)
	row.CountryCodes = append([]string(nil), info.CountryCodes...)
	if info.WorkMode != "" {
		row.WorkMode = info.WorkMode
	}
	row.RemoteScope = info.RemoteScope
	row.LocationUnknown = info.LocationUnknown
	if info.RequisitionID != "" {
		row.RequisitionID = info.RequisitionID
	}
	if info.ApplyNorm != "" {
		row.ApplyURL = info.ApplyURL
		row.ApplyNorm = info.ApplyNorm
	}
	if info.JobType != "" && info.JobType != "unknown" {
		row.JobType = info.JobType
	}
	if row.Department == "" {
		row.Department = info.Department
	}
	if row.Team == "" {
		row.Team = info.Team
	}
	return row
}

func clamp16(n int) int16 {
	if n < 0 {
		return 0
	}
	if n > 60 {
		return 60
	}
	return int16(n)
}

func clamp32(n int) int32 {
	if n < 0 {
		return 0
	}
	if n > 2_000_000_000 {
		return 2_000_000_000
	}
	return int32(n)
}
