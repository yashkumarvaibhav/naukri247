package enterprise

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const rest = "/hcmRestApi/resources/latest/recruitingCEJobRequisition"

type oracleOffice struct {
	Country, TownOrCity string
}

type requisition struct {
	WorkLocation, OtherWorkLocations                       []oracleOffice
	platform.PublicationAliases
	ID                                                     platform.FlexID
	Title, PostedDate                                      string
	PrimaryLocation, PrimaryLocationCountry                string
	SecondaryLocations                                     []struct{ Name, CountryCode string }
	JobSchedule, JobType, ContractType                     string
	WorkplaceType, ShortDescriptionStr                     string
	ExternalPostedStartDate, ExternalDescriptionStr        string
	ExternalQualificationsStr, ExternalResponsibilitiesStr string
}

func (r requisition) posting(b platform.Board) platform.Posting {
	id := string(r.ID)
	p := platform.Posting{SourceJobID: id, RequisitionID: id, Title: r.Title, Employment: platform.JoinFields(r.JobSchedule, r.JobType, r.ContractType), Workplace: r.WorkplaceType,
		ApplyURL: "https://" + b.Token + "/hcmUI/CandidateExperience/en/sites/" + b.Site + "/job/" + id}
	if r.PrimaryLocation != "" || r.PrimaryLocationCountry != "" {
		p.Locations = append(p.Locations, platform.Location{Text: r.PrimaryLocation, Country: r.PrimaryLocationCountry})
	}
	for _, l := range r.SecondaryLocations {
		p.Locations = append(p.Locations, platform.Location{Text: l.Name, Country: l.CountryCode})
	}
	p.OfferDate("oracle.postedDate", r.PostedDate)
	sign(&p, r.ShortDescriptionStr)
	r.ApplyDates(&p)
	return p
}
func oracle(b platform.Board, read request) (platform.Result, error) {
	finder := "https://" + b.Token + rest + "s?onlyData=true&expand=requisitionList.secondaryLocations,flexFieldsFacet.values&finder=findReqs;siteNumber=" + b.Site
	base := finder + ",facetsList=LOCATIONS%3BTITLES%3BCATEGORIES,limit=25"
	const order = ",sortBy=POSTING_DATES_DESC"
	data, err := read(base+order, nil)
	if err != nil {
		return platform.Result{}, err
	}
	var first struct {
		Items []struct {
			TotalJobsCount         *int
			SiteNumber             string
			SelectedLocationsFacet platform.FlexID
			LocationsFacet         []struct {
				Name string
				ID   platform.FlexID
			}
		}
	}
	if json.Unmarshal(data, &first) != nil || len(first.Items) != 1 || first.Items[0].LocationsFacet == nil {
		return platform.Result{}, errInvalid
	}
	for _, f := range first.Items[0].LocationsFacet {
		if !strings.EqualFold(strings.TrimSpace(f.Name), "India") {
			continue
		}
		if !validID.MatchString(string(f.ID)) {
			return platform.Result{}, errInvalid
		}
		return oraclePages(b, read, base+",selectedLocationsFacet="+string(f.ID)+order, 25, f.ID, nil)
	}
	// The locations facet only names the largest groups. Establish coverage
	// against the entire site before counting Indian jobs.
	site := first.Items[0]
	if site.TotalJobsCount == nil || *site.TotalJobsCount < 0 || site.SelectedLocationsFacet != "" || site.SiteNumber != "" && site.SiteNumber != b.Site {
		return platform.Result{}, errInvalid
	}
	if *site.TotalJobsCount == 0 {
		return platform.Result{ListedTotal: site.TotalJobsCount}, nil
	}
	if *site.TotalJobsCount > 5000 {
		return platform.Result{Truncated: true}, nil
	}
	result, err := oraclePages(b, read, finder+",limit=200"+order, 200, "", site.TotalJobsCount)
	result.Postings = slices.DeleteFunc(result.Postings, func(p platform.Posting) bool {
		for _, loc := range p.Locations {
			if strings.EqualFold(strings.TrimSpace(loc.Country), "IN") {
				return false
			}
		}
		return true
	})
	result.ListedTotal = nil
	if err != nil || result.Truncated {
		result.Truncated = true
		return result, err
	}
	count := len(result.Postings)
	result.ListedTotal = &count
	return result, nil
}

func oraclePages(b platform.Board, read request, base string, width int, selection platform.FlexID, siteTotal *int) (platform.Result, error) {
	return pages(width, b.PageCap, func(offset int) (page, error) {
		u := base
		if offset > 0 {
			u += fmt.Sprintf(",offset=%d", offset)
		}
		data, err := read(u, nil)
		if err != nil {
			return page{}, err
		}
		var resp struct {
			Items []struct {
				SelectedLocationsFacet platform.FlexID
				SiteNumber             string
				Offset, TotalJobsCount *int
				RequisitionList        []requisition
			}
		}
		if json.Unmarshal(data, &resp) != nil || len(resp.Items) != 1 {
			return page{}, errInvalid
		}
		x := resp.Items[0]
		if x.SiteNumber != "" && x.SiteNumber != b.Site || x.SelectedLocationsFacet != selection || x.TotalJobsCount == nil || x.RequisitionList == nil || x.Offset != nil && *x.Offset != offset {
			return page{}, errInvalid
		}
		if siteTotal != nil && *x.TotalJobsCount != *siteTotal {
			return page{}, errInvalid
		}
		p := page{total: *x.TotalJobsCount}
		for _, r := range x.RequisitionList {
			if siteTotal != nil {
				if strings.TrimSpace(r.PrimaryLocationCountry) == "" || r.SecondaryLocations == nil {
					return page{}, errInvalid
				}
				for _, loc := range r.SecondaryLocations {
					if strings.TrimSpace(loc.CountryCode) == "" {
						return page{}, errInvalid
					}
				}
			}
			p.rows = append(p.rows, r.posting(b))
		}
		return p, nil
	})
}

var oraclePlaceholder = regexp.MustCompile(`\[[^\[\]\r\n]+\]`)
var oracleBoundary = regexp.MustCompile(`[.!?]+(?:\s+|$)|[\r\n]+`)

// Drop whole template sentences without rewriting ordinary short descriptions.
func oracleSummary(raw string) string {
	raw = strings.TrimSpace(raw)
	if !oraclePlaceholder.MatchString(raw) {
		return raw
	}
	var kept []string
	start := 0
	for _, boundary := range oracleBoundary.FindAllStringIndex(raw, -1) {
		sentence := strings.TrimSpace(raw[start:boundary[1]])
		if sentence != "" && !oraclePlaceholder.MatchString(sentence) {
			kept = append(kept, sentence)
		}
		start = boundary[1]
	}
	if tail := strings.TrimSpace(raw[start:]); tail != "" && !oraclePlaceholder.MatchString(tail) {
		kept = append(kept, tail)
	}
	return strings.Join(kept, " ")
}

func oracleCountry(value string) string {
	value = strings.TrimSpace(value)
	if len(value) == 2 {
		return strings.ToUpper(value)
	}
	return filter.CountryNameCode(value)
}

// OracleListCountry returns a country only when the job names that country
// alone. A named town or a conflicting country makes office data ambiguous.
func OracleListCountry(locations []platform.Location) string {
	var country string
	for _, loc := range locations {
		code := oracleCountry(loc.Country)
		if strings.TrimSpace(loc.Text) != "" {
			name := oracleCountry(loc.Text)
			if name == "" || code != "" && code != name {
				return ""
			}
			code = name
		}
		if code == "" || country != "" && country != code || loc.City != "" || loc.Region != "" {
			return ""
		}
		country = code
	}
	return country
}

func oracleDetail(b platform.Board, p *platform.Posting, read request) error {
	u := "https://" + b.Token + rest + "Details?expand=all&onlyData=true&finder=ById;Id=%22" + p.SourceJobID + "%22,siteNumber=" + b.Site
	data, err := read(u, nil)
	if err != nil {
		return err
	}
	var d struct{ Items []requisition }
	if json.Unmarshal(data, &d) != nil || len(d.Items) != 1 || string(d.Items[0].ID) != p.SourceJobID {
		return errInvalid
	}
	r := d.Items[0]
	desc := strings.TrimSpace(strings.Join([]string{r.ExternalDescriptionStr, r.ExternalResponsibilitiesStr, r.ExternalQualificationsStr}, "\n"))
	if desc == "" {
		desc = oracleSummary(r.ShortDescriptionStr)
	}
	info := r.posting(b)
	if info.Employment != "" {
		p.Employment = info.Employment
	}
	if info.Workplace != "" {
		p.Workplace = info.Workplace
	}
	p.MergeDate(info)
	p.OfferDate("original.oracle.externalPostedStartDate", r.ExternalPostedStartDate)
	for _, loc := range info.Locations {
		if !slices.Contains(p.Locations, loc) {
			p.Locations = append(p.Locations, loc)
		}
	}
	if country := OracleListCountry(p.Locations); country != "" {
		for _, offices := range [][]oracleOffice{r.WorkLocation, r.OtherWorkLocations} {
			for _, office := range offices {
				town := strings.TrimSpace(office.TownOrCity)
				if town == "" || oracleCountry(office.Country) != country {
					continue
				}
				loc := platform.Location{City: town, Country: country}
				if !slices.Contains(p.Locations, loc) {
					p.Locations = append(p.Locations, loc)
				}
			}
		}
	}
	p.DescriptionHTML = desc
	p.NeedsDetail = false
	return nil
}
