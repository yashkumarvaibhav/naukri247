// Package workable reads Workable's public careers widget (no account API key).
package workable

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

type Source struct{}

func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Workable) {
		return platform.Result{}, fmt.Errorf("invalid workable board")
	}
	base := platform.BaseURL(ctx, "https://apply.workable.com")
	path := "/api/v1/widget/accounts/" + b.Token
	next := base + path + "?details=true"
	// Workable documents 10 requests / 10 seconds. Use the conservative same
	// limit for its public widget, while keeping any stricter robots delay.
	c.MinimumHostDelay(next, time.Second)
	capPages := b.PageCap
	if capPages <= 0 || capPages > 100 {
		capPages = 100
	}
	seen := map[string]bool{}
	byID := map[string]int{}
	var out platform.Result
	for n := 0; n < capPages; n++ {
		if seen[next] {
			return platform.Result{}, fmt.Errorf("workable pagination cycle")
		}
		seen[next] = true
		headers := map[string]string{}
		if n == 0 && b.ETag != "" {
			headers["If-None-Match"] = b.ETag
		}
		res, err := c.Get(ctx, next, headers)
		if err != nil {
			return platform.Result{}, err
		}
		if n == 0 && res.Status == http.StatusNotModified {
			return platform.Result{NotModified: true, ETag: b.ETag}, nil
		}
		if res.Status != http.StatusOK {
			return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: path}
		}
		var body struct {
			Jobs   *[]job `json:"jobs"`
			Paging struct {
				Next string `json:"next"`
			} `json:"paging"`
		}
		if err := json.Unmarshal(res.Body, &body); err != nil {
			return platform.Result{}, err
		}
		if body.Jobs == nil {
			return platform.Result{}, fmt.Errorf("workable response has no jobs array")
		}
		for _, j := range *body.Jobs {
			if j.Shortcode == "" || j.Title == "" {
				return platform.Result{}, fmt.Errorf("workable job missing identity/title")
			}
			p := j.posting()
			if index, ok := byID[p.SourceJobID]; ok {
				b.CheckDuplicate(out.Postings[index], p, true)
				out.Postings[index].MergeRepeatedDate(p)
				out.Postings[index].Locations = mergeLocations(out.Postings[index].Locations, p.Locations)
			} else {
				byID[p.SourceJobID] = len(out.Postings)
				out.Postings = append(out.Postings, p)
			}
		}
		if body.Paging.Next == "" {
			if n == 0 {
				out.ETag = res.ETag
			}
			return out, nil
		}
		u, err := url.Parse(body.Paging.Next)
		if err != nil {
			return platform.Result{}, err
		}
		root, _ := url.Parse(base)
		u = root.ResolveReference(u)
		if u.Scheme != root.Scheme || u.Host != root.Host || u.Path != path || u.User != nil {
			return platform.Result{}, fmt.Errorf("workable pagination outside public board")
		}
		next = u.String()
		// Read all bounded pages before verification: a later city row may
		// add India eligibility to a shortcode first seen in another country.
	}
	out.Truncated = true
	return out, nil
}

func mergeLocations(existing, incoming []platform.Location) []platform.Location {
	type key struct {
		text, city, region, country string
		remote                      int
	}
	seen := map[key]bool{}
	var out []platform.Location
	for _, loc := range append(existing, incoming...) {
		remote := -1
		if loc.Remote != nil {
			remote = 0
			if *loc.Remote {
				remote = 1
			}
		}
		k := key{loc.Text, loc.City, loc.Region, loc.Country, remote}
		if !seen[k] {
			seen[k] = true
			out = append(out, loc)
		}
	}
	return out
}
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return nil
}

type location struct {
	Country string `json:"country"`
	Code    string `json:"countryCode"`
	City    string `json:"city"`
	Region  string `json:"region"`
}
type job struct {
	platform.PublicationAliases
	Shortcode   string     `json:"shortcode"`
	Code        string     `json:"code"`
	Title       string     `json:"title"`
	Department  string     `json:"department"`
	Employment  string     `json:"employment_type"`
	Remote      bool       `json:"telecommuting"`
	URL         string     `json:"url"`
	ApplyURL    string     `json:"application_url"`
	Published   string     `json:"published_on"`
	Country     string     `json:"country"`
	City        string     `json:"city"`
	State       string     `json:"state"`
	Locations   []location `json:"locations"`
	Description string     `json:"description"`
}

func (j job) posting() platform.Posting {
	apply := j.ApplyURL
	if apply == "" {
		apply = j.URL
	}
	p := platform.Posting{SourceJobID: j.Shortcode, RequisitionID: j.Code, Title: j.Title, Department: j.Department,
		ApplyURL: apply, DescriptionHTML: j.Description,
		DescriptionPlain: htmltext.ToText(j.Description), Employment: j.Employment}
	if j.Remote {
		p.Workplace = "remote"
	}
	for _, loc := range j.Locations {
		country := loc.Code
		if country == "" {
			country = loc.Country
		}
		p.Locations = append(p.Locations, platform.Location{City: loc.City, Region: loc.Region, Country: country, Remote: &j.Remote})
	}
	if len(p.Locations) == 0 {
		p.Locations = []platform.Location{{Text: strings.TrimSpace(j.City + " " + j.State), City: j.City, Region: j.State, Country: j.Country, Remote: &j.Remote}}
	}
	p.OfferDate("workable.published_on", j.Published)
	j.ApplyDates(&p)
	return p
}
