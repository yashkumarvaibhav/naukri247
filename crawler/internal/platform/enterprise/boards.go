package enterprise

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
)

// Single-response boards require a recognized list and unique, usable rows.
func single(rows []platform.Posting, total *int) (platform.Result, error) {
	n := len(rows)
	out := platform.Result{ListedTotal: &n}
	if total != nil {
		out.ListedTotal = total
		out.Truncated = *total != n
	}
	seen := map[string]bool{}
	for _, p := range rows {
		if !validID.MatchString(p.SourceJobID) || strings.TrimSpace(p.Title) == "" || p.ApplyURL == "" {
			return platform.Result{}, errInvalid
		}
		if seen[p.SourceJobID] {
			out.Truncated = true
			continue
		}
		seen[p.SourceJobID] = true
		sign(&p, "")
		out.Postings = append(out.Postings, p)
	}
	return out, nil
}

type bambooPlace struct{ City, State, Province, Country, AddressCountry string }
type bambooJob struct {
	platform.PublicationAliases
	ID                                                             platform.FlexID
	JobOpeningName, DepartmentLabel, EmploymentStatusLabel         string
	Description, DatePosted, MinimumExperience, JobOpeningShareURL string
	Location, ATSLocation                                          bambooPlace
}

func (j bambooJob) places(p *platform.Posting) {
	for _, l := range []bambooPlace{j.ATSLocation, j.Location} {
		country := platform.JoinFields(l.Country, l.AddressCountry)
		region := platform.JoinFields(l.State, l.Province)
		s := platform.JoinFields(l.City, region, country)
		if s == "" {
			continue
		}
		if len(p.Locations) > 0 && p.Locations[0].Text == s {
			continue
		}
		p.Locations = append(p.Locations, platform.Location{Text: s, City: l.City, Region: region, Country: country})
	}
}

func bamboo(b platform.Board, read request) (platform.Result, error) {
	base := "https://" + b.Token + "/careers/"
	data, err := read(base+"list", nil)
	if err != nil {
		return platform.Result{}, err
	}
	var l struct {
		Meta   struct{ TotalCount *int }
		Result []bambooJob
	}
	if json.Unmarshal(data, &l) != nil || l.Result == nil {
		return platform.Result{}, errInvalid
	}
	var rows []platform.Posting
	for _, j := range l.Result {
		id := string(j.ID)
		if !jobNumber.MatchString(id) {
			return platform.Result{}, errInvalid
		}
		p := platform.Posting{SourceJobID: id, Title: j.JobOpeningName, Department: j.DepartmentLabel, Employment: j.EmploymentStatusLabel, ApplyURL: base + id}
		j.ApplyDates(&p)
		p.OfferDate("bamboo.datePosted", j.DatePosted)
		j.places(&p)
		rows = append(rows, p)
	}
	return single(rows, l.Meta.TotalCount)
}

func bambooDetail(b platform.Board, p *platform.Posting, read request) error {
	if !jobNumber.MatchString(p.SourceJobID) {
		return errInvalid
	}
	target := "https://" + b.Token + "/careers/" + p.SourceJobID
	data, err := read(target+"/detail", nil)
	if err != nil {
		return err
	}
	var d struct {
		Result struct{ JobOpening bambooJob }
	}
	if json.Unmarshal(data, &d) != nil {
		return errInvalid
	}
	j := d.Result.JobOpening
	if j.ID != "" && string(j.ID) != p.SourceJobID || htmltext.ToText(j.Description) == "" || j.JobOpeningShareURL != "" && j.JobOpeningShareURL != target {
		return errInvalid
	}
	if len(p.Locations) == 0 {
		j.places(p)
	}
	p.DescriptionHTML = j.Description
	p.DescriptionPlain = htmltext.ToText(j.Description)
	j.ApplyDates(p)
	p.OfferParsedDate("bamboo.datePosted", j.DatePosted, date(j.DatePosted))
	p.Experience = j.MinimumExperience
	p.NeedsDetail = false
	return nil
}

type breezyPlace struct {
	Name, City     string
	Country, State struct{ ID, Name string }
	IsRemote       *bool `json:"is_remote"`
}

func breezy(b platform.Board, read request) (platform.Result, error) {
	data, err := read("https://"+b.Token+"/json", nil)
	if err != nil {
		return platform.Result{}, err
	}
	var jobs []struct {
		platform.PublicationAliases
		ID, Name, URL, Department string
		Published                 string `json:"published_date"`
		Type                      struct{ Name string }
		Location                  breezyPlace
		Locations                 []breezyPlace
	}
	if json.Unmarshal(data, &jobs) != nil || jobs == nil {
		return platform.Result{}, errInvalid
	}
	var rows []platform.Posting
	for _, j := range jobs {
		p := platform.Posting{SourceJobID: j.ID, Title: j.Name, Department: j.Department, ApplyURL: j.URL, Employment: j.Type.Name}
		p.OfferParsedDate("breezy.published_date", j.Published, date(j.Published))
		j.ApplyDates(&p)
		if !jobAddress(platform.Breezy, b, &p) {
			return platform.Result{}, errInvalid
		}
		seen := map[string]bool{}
		for _, l := range append(j.Locations, j.Location) {
			country := l.Country.ID
			if country == "" {
				country = l.Country.Name
			}
			label := l.Name
			if label == "" {
				label = platform.JoinFields(l.City, l.State.Name, country)
			}
			key := label + "|" + country
			if label == "" || seen[key] {
				continue
			}
			seen[key] = true
			p.Locations = append(p.Locations, platform.Location{Text: label, City: l.City, Region: l.State.Name, Country: country, Remote: l.IsRemote})
		}
		rows = append(rows, p)
	}
	return single(rows, nil)
}

func jobAddress(kind string, b platform.Board, p *platform.Posting) bool {
	prefix := "https://" + b.Token + "/p/"
	if kind == platform.Kula {
		prefix = "https://" + b.Token + "/" + b.Site + "/"
	}
	slug, ok := strings.CutPrefix(p.ApplyURL, prefix)
	return ok && slugPattern.MatchString(slug) && (slug == p.SourceJobID || strings.HasPrefix(slug, p.SourceJobID+"-"))
}

func structuredDetail(kind string, b platform.Board, p *platform.Posting, read request) error {
	if !jobAddress(kind, b, p) {
		return errInvalid
	}
	data, err := read(p.ApplyURL, nil)
	if err != nil {
		return err
	}
	jobs, broken := jsonld.ParseJobPostings(string(data), p.ApplyURL, time.Now())
	if broken || len(jobs) != 1 || jobs[0].DescriptionPlain == "" {
		return errInvalid
	}
	j := jobs[0]
	p.DescriptionPlain, p.DescriptionHTML = j.DescriptionPlain, j.DescriptionHTML
	if strings.EqualFold(strings.TrimSpace(j.Title), strings.TrimSpace(p.Title)) || j.RequisitionID != "" && j.RequisitionID == p.RequisitionID {
		p.MergeDate(j)
	}
	if p.Employment == "" {
		p.Employment = j.Employment
	}
	p.RequisitionID = j.RequisitionID
	p.Workplace = j.Workplace
	if len(p.Locations) == 0 {
		p.Locations = j.Locations
	}
	p.NeedsDetail = false
	return nil
}
