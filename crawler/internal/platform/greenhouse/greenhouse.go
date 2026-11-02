// Package greenhouse fetches the public Greenhouse job board API.
package greenhouse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the Greenhouse connector.
type Source struct{}

// Fetch lists jobs without description content.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Greenhouse) {
		return platform.Result{}, fmt.Errorf("invalid greenhouse token")
	}
	u := platform.BaseURL(ctx, "https://boards-api.greenhouse.io") + "/v1/boards/" + b.Token + "/jobs"
	h := map[string]string{}
	if b.ETag != "" {
		h["If-None-Match"] = b.ETag
	}
	res, err := c.Get(ctx, u, h)
	if err != nil {
		return platform.Result{}, err
	}
	if res.Status == http.StatusNotModified {
		return platform.Result{NotModified: true, ETag: firstNonEmpty(res.ETag, b.ETag)}, nil
	}
	if res.Status != http.StatusOK {
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: "/v1/boards/" + b.Token + "/jobs"}
	}
	var body struct {
		Jobs []ghJob `json:"jobs"`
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

// Detail loads the description for one job.
func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if !b.Valid(platform.Greenhouse) || p.SourceJobID == "" {
		return fmt.Errorf("invalid greenhouse detail request")
	}
	u := platform.BaseURL(ctx, "https://boards-api.greenhouse.io") + "/v1/boards/" + b.Token + "/jobs/" + p.SourceJobID
	res, err := c.Get(ctx, u, nil)
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: "/jobs/" + p.SourceJobID}
	}
	var j ghJob
	if err := json.Unmarshal(res.Body, &j); err != nil {
		return err
	}
	filled := j.posting()
	p.DescriptionHTML = filled.DescriptionHTML
	p.DescriptionPlain = filled.DescriptionPlain
	if p.RequisitionID == "" {
		p.RequisitionID = filled.RequisitionID
	}
	if len(filled.Locations) > 0 {
		p.Locations = filled.Locations
	}
	p.NeedsDetail = p.DescriptionHTML == "" && p.DescriptionPlain == ""
	return nil
}

type ghJob struct {
	ID            platform.FlexID `json:"id"`
	Title         string          `json:"title"`
	AbsoluteURL   string          `json:"absolute_url"`
	UpdatedAt     string          `json:"updated_at"`
	RequisitionID string          `json:"requisition_id"`
	Content       string          `json:"content"`
	Location      struct {
		Name string `json:"name"`
	} `json:"location"`
	Departments []struct {
		Name string `json:"name"`
	} `json:"departments"`
	Offices []struct {
		Name     string `json:"name"`
		Location string `json:"location"`
	} `json:"offices"`
}

func (j ghJob) posting() platform.Posting {
	p := platform.Posting{
		SourceJobID:     string(j.ID),
		RequisitionID:   j.RequisitionID,
		Title:           j.Title,
		ApplyURL:        j.AbsoluteURL,
		PostedAt:        platform.ParseTime(j.UpdatedAt),
		DescriptionHTML: j.Content,
		NeedsDetail:     j.Content == "",
	}
	if len(j.Departments) > 0 {
		p.Department = j.Departments[0].Name
	}
	if j.Location.Name != "" {
		p.Locations = append(p.Locations, platform.Location{Text: j.Location.Name})
	}
	for _, o := range j.Offices {
		text := o.Name
		if o.Location != "" {
			text = o.Location
		}
		if text != "" {
			p.Locations = append(p.Locations, platform.Location{Text: text, City: o.Name})
		}
	}
	return p
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
