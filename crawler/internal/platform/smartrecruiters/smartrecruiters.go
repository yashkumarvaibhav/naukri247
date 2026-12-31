// Package smartrecruiters fetches the public SmartRecruiters postings API.
package smartrecruiters

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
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
	u := platform.BaseURL(ctx, "https://api.smartrecruiters.com") + postingPath(b.Token, p.SourceJobID)
	res, err := c.Get(ctx, u, nil)
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: "/postings/" + p.SourceJobID}
	}
	return decodeAd(res.Body, p, false)
}

func postingPath(token, id string) string { return "/v1/companies/" + token + "/postings/" + id }

var publicPath = regexp.MustCompile(`^/([a-zA-Z0-9_-]+)/([0-9]+)(?:-[^/]*)?/?(?:apply/?)?$`)

// LinkedAd identifies the public ad behind a career list link. Never
// derive an API host from a supplied URL.
type LinkedAd struct{ token, id string }

func Linked(raw string) (LinkedAd, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "jobs.smartrecruiters.com" || u.User != nil {
		return LinkedAd{}, false
	}
	m := publicPath.FindStringSubmatch(u.EscapedPath())
	if m == nil || !(platform.Board{Token: m[1]}).Valid(platform.SmartRecruiters) {
		return LinkedAd{}, false
	}
	return LinkedAd{m[1], m[2]}, true
}

func (a LinkedAd) URL() string { return "https://api.smartrecruiters.com" + postingPath(a.token, a.id) }

// Text requires an exact response ID and job sections. The normal ATS
// connector also reads dates and links, which belong to the list here.
func (a LinkedAd) Text(data []byte) (string, bool) {
	p := platform.Posting{SourceJobID: a.id}
	if decodeAd(data, &p, true) != nil {
		return "", false
	}
	return p.DescriptionHTML, true
}

func decodeAd(data []byte, p *platform.Posting, linked bool) error {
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
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	if linked {
		jd, hasJD := body.JobAd.Sections["jobDescription"]
		qual, hasQual := body.JobAd.Sections["qualifications"]
		if string(body.ID) != p.SourceJobID || (!hasJD && !hasQual) {
			return platform.ErrInvalidPortal
		}
		// Company notes alone cannot establish that this role has duties.
		if strings.TrimSpace(htmltext.ToText(jd.Text+" "+qual.Text)) == "" {
			return nil
		}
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
	if linked {
		p.DescriptionHTML = html.String()
		return nil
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
