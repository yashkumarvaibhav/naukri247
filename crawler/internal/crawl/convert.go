package crawl

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func toLocs(in []platform.Location) []filter.Loc {
	out := make([]filter.Loc, 0, len(in))
	for _, l := range in {
		out = append(out, filter.Loc{Label: l.Label, Text: l.Text, City: l.City, Region: l.Region, Country: l.Country, Remote: l.Remote})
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

func repairedValues(values []string) []string {
	for i, value := range values {
		if fixed := jobtext.Repair(value); fixed != value {
			values = slices.Clone(values)
			values[i] = fixed
			for j := i + 1; j < len(values); j++ {
				values[j] = jobtext.Repair(values[j])
			}
			break
		}
	}
	return values
}

func toStore(p platform.Posting, place filter.Place, d filter.Decision, hasPlain bool) store.Posting {
	p.SourceJobID = jobtext.Repair(p.SourceJobID)
	p.RequisitionID = jobtext.Repair(p.RequisitionID)
	p.Title = jobtext.Repair(p.Title)
	p.ApplyURL = jobtext.Repair(p.ApplyURL)
	p.SFListURL = jobtext.Repair(p.SFListURL)
	p.Department = jobtext.Repair(p.Department)
	p.Team = jobtext.Repair(p.Team)
	place.Cities = repairedValues(place.Cities)
	place.CountryCodes = repairedValues(place.CountryCodes)
	text := ""
	if hasPlain {
		text = jobtext.Repair(plainOf(p))
	}
	if p.DescriptionPlain == "" {
		p.DescriptionPlain = text
	}
	fact := p.ResolveDate(p.Observation())
	if fact == nil {
		p.PostedAt = nil
	}
	var primary string
	if len(d.Primary) > 0 {
		primary = d.Primary[0].ID
	}
	ex := extract.Run(extract.Input{
		PrimaryRole: primary, PostedAt: p.PostedAt, ApplyBy: p.ApplyBy, SharedApply: p.SharedApply, ClosingText: p.ClosingText, IgnoreClosing: p.IgnoreClosing,
		Title: p.Title, Text: text, HTML: p.DescriptionHTML,
		Employment: p.Employment, Workplace: p.Workplace, Compensation: p.Compensation,
		LocationMode: place.WorkMode, Experience: p.Experience,
	})
	expMin, expMax := ex.YearBounds()
	var salMin, salMax *int32
	currency, period := "", ""
	if ex.Pay.SalaryKnown {
		a := clamp32(ex.Pay.SalaryMin)
		b := clamp32(ex.Pay.SalaryMax)
		salMin, salMax = &a, &b
		currency, period = "INR", "year"
	}
	mode := ex.WorkMode
	if mode == "" {
		mode = "unknown"
	}
	var display string
	if hasPlain {
		if p.DescriptionDisplay != "" && text == p.DescriptionPlain {
			display = p.DescriptionDisplay
		} else if rendered := htmltext.Storage(p.DescriptionHTML, text); rendered != text {
			display = rendered
		}
	}
	return store.Posting{
		SourceJobID:       p.SourceJobID,
		CareerCard:        p.ClosingText,
		RequisitionID:     p.RequisitionID,
		Title:             normalize.Title(p.Title),
		Locations:         place.Cities,
		CountryCodes:      place.CountryCodes,
		WorkMode:          mode,
		RemoteScope:       place.RemoteScope,
		LocationUnknown:   place.LocationUnknown,
		JobType:           ex.JobType,
		ExpMin:            expMin,
		ExpMax:            expMax,
		SalaryMin:         salMin,
		SalaryMax:         salMax,
		SalaryCurrency:    currency,
		SalaryPeriod:      period,
		PostedAt:          p.PostedAt,
		DateFact:          fact,
		LegacyDate:        p.LegacyDate,
		Republication:     p.DateEvidence == "ashby.publishedAt",
		ApplyURL:          p.ApplyURL,
		ApplyNorm:         applyIdentity(p),
		Plain:             text,
		DisplayPlain:      display,
		HasPlain:          hasPlain,
		Department:        p.Department,
		Team:              p.Team,
		Domains:           d.Domains,
		Subdomains:        d.Subdomains,
		TechUnsure:        d.Unsure,
		Fresher:           ex.Fresher,
		Seniority:         ex.Seniority,
		OfficeDays:        ex.OfficeDays,
		Shift:             ex.Shift,
		EducationLevel:    ex.EducationLevel,
		MinCGPA:           ex.MinCGPA,
		BatchYears:        ex.BatchYears,
		NoticeDays:        ex.NoticeDays,
		StipendMin:        stipend(ex.Pay.StipendKnown, ex.Pay.StipendMin),
		StipendMax:        stipend(ex.Pay.StipendKnown, ex.Pay.StipendMax),
		BondMonths:        ex.BondMonths,
		ViaAgency:         ex.ViaAgency,
		ApplyBy:           ex.ApplyBy,
		Details:           roleDetails(ex.DetailsJSON, d),
		ExtractionVersion: extract.Version,
		InternalOnly:      ex.InternalOnly,
	}
}

func scopeUpdate(info store.SourceInfo, sourceID string, d filter.Decision, geo bool) (store.ScopeUpdate, bool) {
	if sourceID == "" || !info.Stored {
		return store.ScopeUpdate{}, false
	}
	raw, err := json.Marshal(d.Evidence())
	if err != nil {
		raw = []byte(`{}`)
	}
	u := store.ScopeUpdate{
		SourceJobID: sourceID, Domains: d.Domains, Subdomains: d.Subdomains,
		Unsure: d.Unsure, RoleEvidence: raw,
	}
	if geo {
		u.ReplaceGeography = true
		u.LocationUnknown = false
		u.RemoteScope = ""
		u.WorkMode = "unknown"
		if d.Reason == "overseas_onsite" {
			u.WorkMode = "onsite"
		}
		u.Domains = append([]string(nil), info.Domains...)
		u.Subdomains = append([]string(nil), info.Subdomains...)
		u.Unsure = info.Unsure
	}
	return u, true
}

func roleDetails(details []byte, d filter.Decision) []byte {
	raw, err := json.Marshal(d.Evidence())
	if err != nil {
		return details
	}
	return extract.WithRoleEvidence(details, raw)
}

func stipend(known bool, n int) *int32 {
	if !known {
		return nil
	}
	v := clamp32(n)
	return &v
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
	if !info.GeoRejected {
		// A stored description may predate city recognition. Preserve
		// detail cities, but never erase list evidence with an empty slice.
		if len(info.Locations) != 0 {
			row.Locations = append([]string(nil), info.Locations...)
		}
		// A shortened list can omit detail countries. A cached detail can
		// also predate structured list countries. Keep both sets.
		if slices.Contains(row.CountryCodes, "IN") {
			row.CountryCodes = append(slices.Clone(row.CountryCodes), info.CountryCodes...)
			slices.Sort(row.CountryCodes)
			row.CountryCodes = slices.Compact(row.CountryCodes)
		} else {
			row.CountryCodes = slices.Clone(info.CountryCodes)
		}
		if info.WorkMode != "" {
			row.WorkMode = info.WorkMode
		}
		row.RemoteScope = info.RemoteScope
		row.LocationUnknown = info.LocationUnknown
	}
	if info.RequisitionID != "" {
		row.RequisitionID = info.RequisitionID
	}
	if info.ApplyNorm != "" {
		row.ApplyURL = info.ApplyURL
		row.ApplyNorm = normalize.ApplyURL(info.ApplyURL)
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
	row.Seniority = info.Seniority
	row.OfficeDays = info.OfficeDays
	row.Shift = info.Shift
	row.EducationLevel = info.EducationLevel
	row.MinCGPA = info.MinCGPA
	row.BatchYears = append([]int16(nil), info.BatchYears...)
	row.NoticeDays = info.NoticeDays
	row.StipendMin = info.StipendMin
	row.StipendMax = info.StipendMax
	row.BondMonths = info.BondMonths
	row.ViaAgency = info.ViaAgency
	// A list can include a fresh structured deadline without the body.
	fresh, details := row.ApplyBy, row.Details
	row.ApplyBy = info.ApplyBy
	row.Details = append([]byte(nil), info.Details...)
	if fresh != nil {
		if merged, err := extract.WithClosing(info.Details, details); err == nil {
			row.ApplyBy, row.Details = fresh, merged
		}
	}
	row.StoredExtractionVersion = info.ExtractionVersion
	return row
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

// A shared application destination is useful to applicants but cannot
// establish that two postings are the same job.
func applyIdentity(p platform.Posting) string {
	if p.SharedApply {
		return ""
	}
	if p.SFListURL != "" {
		return normalize.ApplyURL(p.SFListURL)
	}
	return normalize.ApplyURL(p.ApplyURL)
}
