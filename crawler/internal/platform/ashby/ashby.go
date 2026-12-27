package ashby

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the Ashby connector. Lists include descriptions and compensation.
type Source struct{}

// Fetch returns the job board.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Ashby) {
		return platform.Result{}, fmt.Errorf("invalid ashby token")
	}
	u := platform.BaseURL(ctx, "https://api.ashbyhq.com") + "/posting-api/job-board/" + b.Token + "?includeCompensation=true"
	h := map[string]string{}
	if b.ETag != "" {
		h["If-None-Match"] = b.ETag
	}
	res, err := c.Get(ctx, u, h)
	if err != nil {
		return platform.Result{}, err
	}
	if res.Status == http.StatusNotModified {
		etag := res.ETag
		if etag == "" {
			etag = b.ETag
		}
		return platform.Result{NotModified: true, ETag: etag}, nil
	}
	if res.Status != http.StatusOK {
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: "/posting-api/job-board/" + b.Token}
	}
	var body struct {
		Jobs []ashJob `json:"jobs"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return platform.Result{}, err
	}
	out := make([]platform.Posting, 0, len(body.Jobs))
	for _, j := range body.Jobs {
		out = append(out, j.posting())
	}
	return platform.Result{Postings: out, ETag: res.ETag}, nil
}

// Detail is a no-op.
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return nil
}

type postal struct {
	Country string `json:"addressCountry"`
	Region  string `json:"addressRegion"`
	City    string `json:"addressLocality"`
}

type ashJob struct {
	platform.PublicationAliases
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Department     string          `json:"department"`
	Team           string          `json:"team"`
	EmploymentType string          `json:"employmentType"`
	Location       string          `json:"location"`
	IsRemote       bool            `json:"isRemote"`
	WorkplaceType  string          `json:"workplaceType"`
	JobURL         string          `json:"jobUrl"`
	ApplyURL       string          `json:"applyUrl"`
	HTML           string          `json:"descriptionHtml"`
	Plain          string          `json:"descriptionPlain"`
	PublishedAt    json.RawMessage `json:"publishedAt"`
	PublishedDate  json.RawMessage `json:"publishedDate"`
	Address        struct {
		Postal postal `json:"postalAddress"`
	} `json:"address"`
	Secondary []struct {
		Location string `json:"location"`
		Address  struct {
			Postal postal `json:"postalAddress"`
		} `json:"address"`
	} `json:"secondaryLocations"`
	Compensation struct {
		Summary string `json:"compensationTierSummary"`
		Salary  string `json:"scrapeableCompensationSalarySummary"`
	} `json:"compensation"`
}

func (j ashJob) postedAt() *time.Time {
	var publishedAt string
	if json.Unmarshal(j.PublishedAt, &publishedAt) == nil {
		if t, err := time.Parse(time.RFC3339, strings.TrimSpace(publishedAt)); err == nil {
			return platform.Publication(t)
		}
	}
	// Keep accepting the legacy field, including date-only values.
	var publishedDate string
	_ = json.Unmarshal(j.PublishedDate, &publishedDate)
	return platform.PublicationTime(publishedDate)
}

func (j ashJob) posting() platform.Posting {
	plain := j.Plain
	if plain == "" {
		plain = htmltext.ToText(j.HTML)
	}
	apply := j.ApplyURL
	if apply == "" {
		apply = j.JobURL
	}
	comp := j.Compensation.Summary
	if comp == "" {
		comp = j.Compensation.Salary
	}
	remote := j.IsRemote
	p := platform.Posting{
		SourceJobID:      j.ID,
		Title:            j.Title,
		Department:       strings.TrimSpace(j.Department),
		Team:             strings.TrimSpace(j.Team),
		ApplyURL:         apply,
		PostedAt:         j.postedAt(),
		DescriptionHTML:  j.HTML,
		DescriptionPlain: plain,
		Employment:       j.EmploymentType,
		Workplace:        j.WorkplaceType,
		Compensation:     comp,
		NeedsDetail:      false,
		Locations: []platform.Location{{
			Text:    j.Location,
			City:    j.Address.Postal.City,
			Region:  j.Address.Postal.Region,
			Country: j.Address.Postal.Country,
			Remote:  &remote,
		}},
	}
	var stamp string
	if json.Unmarshal(j.PublishedAt, &stamp) == nil && p.PostedAt != nil {
		if _, err := time.Parse(time.RFC3339, strings.TrimSpace(stamp)); err == nil {
			p.DateEvidence = "ashby.publishedAt"
		}
	}
	for _, s := range j.Secondary {
		p.Locations = append(p.Locations, platform.Location{
			Text: s.Location, City: s.Address.Postal.City, Region: s.Address.Postal.Region, Country: s.Address.Postal.Country,
		})
	}
	if p.DateEvidence == "" {
		p.PostedAt = nil
	}
	var legacy string
	if json.Unmarshal(j.PublishedDate, &legacy) == nil {
		p.OfferDate("ashby.publishedDate", legacy)
	}
	j.ApplyDates(&p)
	return p
}
