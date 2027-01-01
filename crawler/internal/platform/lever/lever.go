package lever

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

// Source is the Lever connector. Lists include descriptions.
type Source struct{}

// Fetch returns every posting for the company.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Lever) {
		return platform.Result{}, fmt.Errorf("invalid lever token")
	}
	u := platform.BaseURL(ctx, "https://api.lever.co") + "/v0/postings/" + b.Token + "?mode=json"
	h := map[string]string{}
	if b.ETag != "" {
		h["If-None-Match"] = b.ETag
	}
	res, err := c.Get(ctx, u, h)
	if err != nil {
		return platform.Result{}, err
	}
	if res.Status == http.StatusNotModified {
		return platform.Result{NotModified: true, ETag: or(res.ETag, b.ETag)}, nil
	}
	if res.Status != http.StatusOK {
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: "/v0/postings/" + b.Token}
	}
	var rows []lvJob
	if err := json.Unmarshal(res.Body, &rows); err != nil {
		return platform.Result{}, err
	}
	out := make([]platform.Posting, 0, len(rows))
	for _, j := range rows {
		out = append(out, j.posting())
	}
	return platform.Result{Postings: out, ETag: res.ETag}, nil
}

// Detail is a no-op; the list already has the description.
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return nil
}

type lvJob struct {
	platform.PublicationAliases
	ID          string          `json:"id"`
	Text        string          `json:"text"`
	Description string          `json:"description"`
	Plain       string          `json:"descriptionPlain"`
	Additional  string          `json:"additionalPlain"`
	HostedURL   string          `json:"hostedUrl"`
	ApplyURL    string          `json:"applyUrl"`
	CreatedAt   platform.FlexID `json:"createdAt"`
	PublishedAt platform.FlexID `json:"publishedAt"`
	Country     string          `json:"country"`
	Workplace   string          `json:"workplaceType"`
	Categories  struct {
		Commitment   string   `json:"commitment"`
		Department   string   `json:"department"`
		Team         string   `json:"team"`
		Location     string   `json:"location"`
		AllLocations []string `json:"allLocations"`
	} `json:"categories"`
	Lists []struct {
		Text    string `json:"text"`
		Content string `json:"content"`
	} `json:"lists"`
}

func (j lvJob) posting() platform.Posting {
	var plain, display strings.Builder
	write := func(text, src string) {
		plain.WriteString(text)
		display.WriteString(htmltext.Storage(src, text))
	}
	body := j.Plain
	if body == "" {
		body = htmltext.ToText(j.Description)
	}
	write(body, j.Description)
	for _, list := range j.Lists {
		if list.Text != "" {
			write("\n"+list.Text, "")
		}
		if list.Content != "" {
			write("\n", "")
			write(htmltext.ToText(list.Content), list.Content)
		}
	}
	if j.Additional != "" {
		write("\n"+j.Additional, "")
	}
	apply := j.ApplyURL
	if apply == "" {
		apply = j.HostedURL
	}
	p := platform.Posting{
		SourceJobID: j.ID,
		Title:       j.Text,
		Department:  strings.TrimSpace(j.Categories.Department),
		Team:        strings.TrimSpace(j.Categories.Team),
		ApplyURL:    apply,

		DescriptionHTML:  j.Description,
		DescriptionPlain: strings.TrimSpace(plain.String()),
		Employment:       j.Categories.Commitment,
		Workplace:        j.Workplace,
		NeedsDetail:      false,
	}
	if rendered := strings.TrimSpace(display.String()); rendered != p.DescriptionPlain {
		p.DescriptionDisplay = rendered
	}
	p.OfferDate("lever.publishedAt", string(j.PublishedAt))
	j.ApplyDates(&p)
	if p.PostedAt == nil && !p.DateConflict {
		p.OfferDate("lever.createdAt", string(j.CreatedAt))
	}
	locs := j.Categories.AllLocations
	if len(locs) == 0 && j.Categories.Location != "" {
		locs = []string{j.Categories.Location}
	}
	var remote *bool
	if strings.EqualFold(j.Workplace, "remote") {
		on := true
		remote = &on
	}
	for _, loc := range locs {
		p.Locations = append(p.Locations, platform.Location{Text: loc, Country: j.Country, Remote: remote})
	}
	if len(p.Locations) == 0 && j.Country != "" {
		p.Locations = []platform.Location{{Country: j.Country}}
	}
	return p
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
