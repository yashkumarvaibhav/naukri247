// Package smartrecruiters fetches the public SmartRecruiters postings API.
package smartrecruiters

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the SmartRecruiters connector.
type Source struct{}

// Fetch pages through the company postings. Descriptions are left for Detail.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.SmartRecruiters) {
		return platform.Result{}, fmt.Errorf("invalid smartrecruiters token")
	}
	capPages := b.PageCap
	if capPages <= 0 {
		capPages = 50
	}
	var all []platform.Posting
	offset := 0
	const limit = 100
	truncated := false
	for page := 0; page < capPages; page++ {
		u := fmt.Sprintf("%s/v1/companies/%s/postings?limit=%d&offset=%d", platform.BaseURL(ctx, "https://api.smartrecruiters.com"), b.Token, limit, offset)
		res, err := c.Get(ctx, u, nil)
		if err != nil {
			return platform.Result{}, err
		}
		if res.Status != http.StatusOK {
			return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: "/postings"}
		}
		var body srPage
		if err := json.Unmarshal(res.Body, &body); err != nil {
			return platform.Result{}, err
		}
		for _, j := range body.Content {
			p := j.posting()
			p.ApplyURL = "https://jobs.smartrecruiters.com/" + b.Token + "/" + j.ID
			all = append(all, p)
		}
		offset += limit
		if b.ShouldStop != nil && b.ShouldStop(all) {
			break
		}
		if offset >= body.TotalFound || len(body.Content) == 0 {
			return platform.Result{Postings: all}, nil
		}
		if page+1 >= capPages {
			truncated = offset < body.TotalFound
		}
	}
	return platform.Result{Postings: all, Truncated: truncated}, nil
}

// Detail loads the job ad HTML for one posting.
func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if !b.Valid(platform.SmartRecruiters) || p.SourceJobID == "" {
		return fmt.Errorf("invalid smartrecruiters detail")
	}
	u := platform.BaseURL(ctx, "https://api.smartrecruiters.com") + "/v1/companies/" + b.Token + "/postings/" + p.SourceJobID
	res, err := c.Get(ctx, u, nil)
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: "/postings/" + p.SourceJobID}
	}
	var body struct {
		platform.PublicationAliases
		ID           platform.FlexID `json:"id"`
		ReleasedDate string          `json:"releasedDate"`
		PostingURL   string          `json:"postingUrl"`
		ApplyURL     string          `json:"applyUrl"`
		RefNumber    string          `json:"refNumber"`
		JobAd        struct {
			Sections map[string]struct {
				Text string `json:"text"`
			} `json:"sections"`
		} `json:"jobAd"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return err
	}
	if string(body.ID) == p.SourceJobID {
		p.OfferDate("smartrecruiters.releasedDate", body.ReleasedDate)
		body.ApplyDates(p)
	}
	var html strings.Builder
	for _, key := range []string{"jobDescription", "qualifications", "additionalInformation"} {
		if s, ok := body.JobAd.Sections[key]; ok {
			html.WriteString(s.Text)
			html.WriteString("\n")
		}
	}
	if html.Len() == 0 {
		for _, s := range body.JobAd.Sections {
			html.WriteString(s.Text)
			html.WriteString("\n")
		}
	}
	p.DescriptionHTML = html.String()
	p.DescriptionPlain = htmltext.ToText(p.DescriptionHTML)
	if body.ApplyURL != "" {
		p.ApplyURL = body.ApplyURL
	} else if body.PostingURL != "" && p.ApplyURL == "" {
		p.ApplyURL = body.PostingURL
	}
	if p.RequisitionID == "" {
		p.RequisitionID = body.RefNumber
	}
	p.NeedsDetail = p.DescriptionPlain == "" && p.DescriptionHTML == ""
	return nil
}

type srPage struct {
	TotalFound int     `json:"totalFound"`
	Content    []srJob `json:"content"`
}

type srJob struct {
	platform.PublicationAliases
	ID           string `json:"id"`
	Name         string `json:"name"`
	ReleasedDate string `json:"releasedDate"`
	RefNumber    string `json:"refNumber"`
	Location     struct {
		City         string `json:"city"`
		Region       string `json:"region"`
		Country      string `json:"country"`
		Remote       bool   `json:"remote"`
		Hybrid       bool   `json:"hybrid"`
		FullLocation string `json:"fullLocation"`
	} `json:"location"`
	Department struct {
		Label string `json:"label"`
	} `json:"department"`
	TypeOfEmployment struct {
		Label string `json:"label"`
	} `json:"typeOfEmployment"`
}

func (j srJob) posting() platform.Posting {
	remote := j.Location.Remote
	text := j.Location.FullLocation
	if text == "" {
		text = strings.Trim(strings.Join([]string{j.Location.City, j.Location.Region, j.Location.Country}, ", "), ", ")
	}
	p := platform.Posting{
		SourceJobID:   j.ID,
		RequisitionID: j.RefNumber,
		Title:         j.Name,
		Department:    j.Department.Label,
		ApplyURL:      "",

		Employment:  j.TypeOfEmployment.Label,
		NeedsDetail: true,
		Locations: []platform.Location{{
			Text: text, City: j.Location.City, Region: j.Location.Region,
			Country: j.Location.Country, Remote: &remote,
		}},
	}
	if j.Location.Hybrid {
		p.Workplace = "hybrid"
	} else if remote {
		p.Workplace = "remote"
	}
	p.OfferDate("smartrecruiters.releasedDate", j.ReleasedDate)
	j.ApplyDates(&p)
	return p
}
