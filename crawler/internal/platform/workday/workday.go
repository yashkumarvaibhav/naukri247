// Package workday fetches the public Workday CXS jobs API.
package workday

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the Workday connector.
type Source struct{}

type wdRequest struct {
	Limit         int                 `json:"limit"`
	Offset        int                 `json:"offset"`
	SearchText    string              `json:"searchText"`
	AppliedFacets map[string][]string `json:"appliedFacets"`
}

// Fetch pages the tenant. It uses an India location facet when the tenant offers one.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Workday) {
		return platform.Result{}, fmt.Errorf("invalid workday board")
	}
	capPages := b.PageCap
	if capPages <= 0 {
		capPages = 100
	}
	endpoint := endpoint(ctx, b)
	first, err := postPage(ctx, c, endpoint, 0, nil)
	if err != nil {
		return platform.Result{}, err
	}
	partial := false
	facetKey, facetIDs := indiaFacet(first.Facets)
	facets := map[string][]string{}
	if facetKey != "" && len(facetIDs) > 0 {
		if len(facetIDs) > 100 {
			partial = true
			facetIDs = facetIDs[:100]
		}
		facets[facetKey] = facetIDs
		// The unfiltered first page is not the India list. Start again with the facet.
		first, err = postPage(ctx, c, endpoint, 0, facets)
		if err != nil {
			return platform.Result{}, err
		}
	}
	// Only the first filtered page reliably reports a total. Later
	// offsets can omit it or return zero. A hole must never prove absence.
	if first.Total == nil || *first.Total < 0 || first.JobPostings == nil {
		return platform.Result{}, fmt.Errorf("incomplete workday list")
	}
	highestTotal := *first.Total
	received := 0
	var all []platform.Posting
	seenPath := map[string]int{}
	page := first
	offset := 0
	for n := 0; n < capPages; n++ {
		if n > 0 {
			page, err = postPage(ctx, c, endpoint, offset, facets)
			if err != nil {
				return platform.Result{}, err
			}
		}
		// Pagination offsets are request positions, not evidence of rows.
		// Workday counts repeated paths too, before we merge their dates.
		if page.Total != nil && *page.Total < 0 {
			partial = true
		} else if page.Total != nil {
			highestTotal = max(highestTotal, *page.Total)
		}
		received += len(page.JobPostings)
		for _, j := range page.JobPostings {
			if !strings.HasPrefix(j.ExternalPath, "/job/") || strings.TrimSpace(j.Title) == "" {
				partial = true
				continue
			}
			p := j.posting(b)
			if p.SourceJobID != "" {
				if idx, dup := seenPath[p.SourceJobID]; dup {
					all[idx].MergeRepeatedDate(p)
					continue
				}
				seenPath[p.SourceJobID] = len(all)
			}
			all = append(all, p)
		}
		offset += 20
		if b.ShouldStop != nil && b.ShouldStop(all) {
			return platform.Result{Postings: all, Truncated: true}, nil
		}
		if len(page.JobPostings) == 0 || offset >= highestTotal || received >= highestTotal {
			return platform.Result{Postings: all, Truncated: partial || received < highestTotal}, nil
		}
	}
	return platform.Result{Postings: all, Truncated: true}, nil
}

// Detail loads the job description.
func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if !b.Valid(platform.Workday) || p.SourceJobID == "" || !strings.HasPrefix(p.SourceJobID, "/job/") {
		return fmt.Errorf("invalid workday detail")
	}
	u := endpoint(ctx, b)
	// endpoint is .../jobs ; detail is the same prefix without /jobs plus externalPath.
	u = strings.TrimSuffix(u, "/jobs") + p.SourceJobID
	res, err := c.Get(ctx, u, nil)
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: p.SourceJobID}
	}
	var body struct {
		Info struct {
			platform.PublicationAliases
			Title          string   `json:"title"`
			JobDescription string   `json:"jobDescription"`
			PostedOn       string   `json:"postedOn"`
			StartDate      string   `json:"startDate"`
			DatePosted     string   `json:"datePosted"`
			PostedDate     string   `json:"postedDate"`
			Location       string   `json:"location"`
			Additional     []string `json:"additionalLocations"`
			TimeType       string   `json:"timeType"`
			ExternalURL    string   `json:"externalUrl"`
			JobReqID       string   `json:"jobReqId"`
			RemoteType     string   `json:"remoteType"`
			Country        struct {
				Descriptor string `json:"descriptor"`
			} `json:"country"`
			JobFamily wdDescriptors `json:"jobFamily"`
		} `json:"jobPostingInfo"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return err
	}
	info := body.Info
	// The request targets the list path. A contradictory response cannot
	// supply dates, including labels embedded in the detail description.
	title := strings.Join(strings.Fields(info.Title), " ")
	p.ScopedDates = info.JobReqID != "" && p.RequisitionID != "" && info.JobReqID != p.RequisitionID ||
		title != "" && !strings.EqualFold(title, strings.Join(strings.Fields(p.Title), " "))
	if !p.ScopedDates {
		// Workday defines this detail field as the first day of the posting.
		p.OfferDate("original.workday.startDate", info.StartDate)
		info.ApplyDates(p)
		p.OfferDate("datePosted", info.DatePosted)
		p.OfferDate("postedDate", info.PostedDate)
		p.OfferDate("postedOn", strings.TrimPrefix(info.PostedOn, "Posted "))
	}
	p.DescriptionHTML = info.JobDescription
	p.DescriptionPlain = htmltext.ToText(info.JobDescription)
	if info.ExternalURL != "" {
		p.ApplyURL = info.ExternalURL
	}
	if info.JobReqID != "" {
		p.RequisitionID = info.JobReqID
	}
	if info.TimeType != "" {
		p.Employment = info.TimeType
	}
	if p.Department == "" && len(info.JobFamily) > 0 {
		p.Department = info.JobFamily[0]
	}
	if info.Country.Descriptor != "" || info.Location != "" {
		remote := strings.Contains(strings.ToLower(info.RemoteType), "remote")
		var locs []platform.Location
		locs = append(locs, platform.Location{Text: info.Location, Country: info.Country.Descriptor, Remote: &remote})
		for _, extra := range info.Additional {
			locs = append(locs, platform.Location{Text: extra})
		}
		p.Locations = locs
	}
	p.NeedsDetail = p.DescriptionPlain == "" && p.DescriptionHTML == ""
	return nil
}

// wdDescriptors accepts a Workday descriptor object or a list of them.
// Any other JSON shape is ignored so a new field type cannot fail the detail call.
type wdDescriptors []string

func (w *wdDescriptors) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	switch b[0] {
	case '[':
		var arr []struct {
			Descriptor string `json:"descriptor"`
		}
		if err := json.Unmarshal(b, &arr); err != nil {
			return nil
		}
		for _, item := range arr {
			if item.Descriptor != "" {
				*w = append(*w, item.Descriptor)
			}
		}
	case '{':
		var one struct {
			Descriptor string `json:"descriptor"`
		}
		if err := json.Unmarshal(b, &one); err != nil {
			return nil
		}
		if one.Descriptor != "" {
			*w = append(*w, one.Descriptor)
		}
	}
	return nil
}

func endpoint(ctx context.Context, b platform.Board) string {
	host := fmt.Sprintf("https://%s.%s.myworkdayjobs.com", b.Tenant, b.WD)
	base := platform.BaseURL(ctx, host)
	// Tests pass the full origin. Production BaseURL returns host when ctx has no override.
	if base != host && !strings.Contains(base, ".myworkdayjobs.com") {
		return base + "/wday/cxs/" + url.PathEscape(b.Tenant) + "/" + url.PathEscape(b.Site) + "/jobs"
	}
	return host + "/wday/cxs/" + url.PathEscape(b.Tenant) + "/" + url.PathEscape(b.Site) + "/jobs"
}

func postPage(ctx context.Context, c *httpclient.Client, endpoint string, offset int, facets map[string][]string) (wdPage, error) {
	if facets == nil {
		facets = map[string][]string{}
	}
	body, err := json.Marshal(wdRequest{Limit: 20, Offset: offset, SearchText: "", AppliedFacets: facets})
	if err != nil {
		return wdPage{}, err
	}
	res, err := c.PostJSON(ctx, endpoint, body, nil)
	if err != nil {
		return wdPage{}, err
	}
	if res.Status != http.StatusOK {
		return wdPage{}, &httpclient.StatusError{Status: res.Status, Path: "/jobs"}
	}
	var page wdPage
	if err := json.Unmarshal(res.Body, &page); err != nil {
		return wdPage{}, err
	}
	return page, nil
}

type wdPage struct {
	Total       *int      `json:"total"`
	JobPostings []wdJob   `json:"jobPostings"`
	Facets      []wdFacet `json:"facets"`
}

type wdFacet struct {
	Parameter string         `json:"facetParameter"`
	Values    []wdFacetValue `json:"values"`
}

type wdFacetValue struct {
	Descriptor string         `json:"descriptor"`
	ID         string         `json:"id"`
	FacetID    string         `json:"facetId"`
	Parameter  string         `json:"facetParameter"`
	Values     []wdFacetValue `json:"values"`
}

func (v wdFacetValue) id() string {
	if v.ID != "" {
		return v.ID
	}
	return v.FacetID
}

type wdJob struct {
	platform.PublicationAliases
	Title         string   `json:"title"`
	ExternalPath  string   `json:"externalPath"`
	LocationsText string   `json:"locationsText"`
	PostedOn      string   `json:"postedOn"`
	BulletFields  []string `json:"bulletFields"`
}

func (j wdJob) posting(b platform.Board) platform.Posting {
	req := reqFrom(j.ExternalPath, j.BulletFields)
	host := fmt.Sprintf("https://%s.%s.myworkdayjobs.com", b.Tenant, b.WD)
	apply := host + "/en-US/" + b.Site + j.ExternalPath
	emp := ""
	for _, field := range j.BulletFields {
		// Most bullets are requisition ids. Keep the one that is a time type.
		if parse.JobType(field, "", "") != "unknown" {
			emp = field
			break
		}
	}
	// postedOn is a relative display string and can change every day without
	// any edit to the job. Hash only stable list metadata.
	bullets := slices.Clone(j.BulletFields)
	slices.Sort(bullets)
	metadata, _ := json.Marshal(append([]string{j.Title, j.ExternalPath, j.LocationsText, emp}, bullets...))
	p := platform.Posting{
		SourceJobID:   j.ExternalPath,
		RequisitionID: req,
		Title:         j.Title,
		ApplyURL:      apply,

		Employment:    emp,
		NeedsDetail:   true,
		ListSignature: fmt.Sprintf("%x", sha256.Sum256(metadata)),
		Locations:     []platform.Location{{Text: j.LocationsText}},
	}
	p.OfferDate("workday.postedOn", strings.TrimPrefix(strings.TrimSpace(j.PostedOn), "Posted "))
	j.ApplyDates(&p)
	return p
}

func indiaFacet(facets []wdFacet) (string, []string) {
	var countryKey, locKey string
	var countryIDs, locIDs []string
	var walk func(param string, values []wdFacetValue)
	walk = func(param string, values []wdFacetValue) {
		norm := strings.ToLower(param)
		norm = strings.ReplaceAll(norm, "_", "")
		norm = strings.ReplaceAll(norm, "-", "")
		norm = strings.ReplaceAll(norm, " ", "")
		country := strings.Contains(norm, "country")
		location := strings.Contains(norm, "location")
		var ids []string
		for _, v := range values {
			if v.Parameter != "" && len(v.Values) > 0 {
				walk(v.Parameter, v.Values)
			}
			if v.id() != "" && indiaValue(v.Descriptor) {
				ids = append(ids, v.id())
			}
		}
		if len(ids) == 0 || param == "" {
			return
		}
		if country && countryKey == "" {
			countryKey, countryIDs = param, ids
			return
		}
		if location && locKey == "" {
			locKey, locIDs = param, ids
		}
	}
	for _, f := range facets {
		walk(f.Parameter, f.Values)
	}
	if countryKey != "" {
		return countryKey, countryIDs
	}
	return locKey, locIDs
}

func indiaValue(descriptor string) bool {
	if indiaDescriptor(descriptor) {
		return true
	}
	// Some tenants abbreviate the country ("Bangalore, In") instead of writing India.
	place := filter.Decide([]filter.Loc{{Text: descriptor}}, false)
	return place.Keep && place.Reason == "india"
}

func indiaDescriptor(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	if low == "india" || low == "republic of india" {
		return true
	}
	if strings.Contains(low, "indianapolis") || strings.Contains(low, "indiana") {
		low = strings.ReplaceAll(low, "indianapolis", "")
		low = strings.ReplaceAll(low, "indiana", "")
	}
	return strings.Contains(low, "india")
}

func reqFrom(path string, bullets []string) string {
	if i := strings.LastIndex(path, "_"); i >= 0 && i+1 < len(path) {
		id := path[i+1:]
		if id != "" {
			return id
		}
	}
	for _, b := range bullets {
		if strings.Contains(strings.ToLower(b), "jr") || strings.Contains(strings.ToLower(b), "req") || strings.Contains(strings.ToLower(b), "r-") {
			return b
		}
	}
	return ""
}
