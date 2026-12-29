// Package keka reads a Keka Hire careers page's public job list: the same
// signed-out JSON the company's careers page loads in a browser. No keys,
// no logins. robots.txt on every tenant allows only /careers.
package keka

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the Keka connector.
type Source struct{}

const (
	listPath = "/careers/api/jobs/default/active"
	// MaxJobs bounds one board. The list has no paging; a longer list is cut
	// and marked Truncated so it cannot expire stored jobs.
	MaxJobs = 5000
)

// Fetch reads every active job of one Keka tenant in one call.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Keka) {
		return platform.Result{}, fmt.Errorf("invalid keka board")
	}
	base := "https://" + b.Token + ".keka.com"
	u := platform.BaseURL(ctx, base) + listPath
	// One request per second per tenant host, or a stricter robots delay.
	c.MinimumHostDelay(u, time.Second)
	headers := map[string]string{"Accept": "application/json"}
	if b.ETag != "" {
		headers["If-None-Match"] = b.ETag
	}
	res, err := c.Get(ctx, u, headers)
	if err != nil {
		return platform.Result{}, err
	}
	if res.Status == http.StatusNotModified && b.ETag != "" {
		return platform.Result{NotModified: true, ETag: b.ETag}, nil
	}
	if res.Status != http.StatusOK {
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: listPath}
	}
	out, err := parseJobs(res.Body, base, b)
	if err != nil {
		return platform.Result{}, fmt.Errorf("%w: %v", platform.ErrInvalidPortal, err)
	}
	out.ETag = res.ETag
	return out, nil
}

// Detail is not needed: the list carries the full description.
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return nil
}

// Parse turns the active-jobs JSON into postings. An unknown tenant answers
// HTTP 200 with an "Invalid Tenant" HTML page; anything that is not a JSON
// array is an error, never an empty board.
func Parse(body []byte, base string) (platform.Result, error) {
	return parseJobs(body, base, platform.Board{})
}

func parseJobs(body []byte, base string, b platform.Board) (platform.Result, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")))
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return platform.Result{}, fmt.Errorf("keka response is not a job list")
	}
	var jobs []job
	if err := json.Unmarshal(trimmed, &jobs); err != nil {
		return platform.Result{}, fmt.Errorf("keka job list: %w", err)
	}
	var out platform.Result
	byID := map[string]int{}
	for _, j := range jobs {
		id := strings.TrimSpace(string(j.ID))
		if id == "" || strings.TrimSpace(j.Title) == "" {
			return platform.Result{}, fmt.Errorf("keka job missing id or title")
		}
		if i, ok := byID[id]; ok {
			next := j.posting(id, base)
			b.CheckDuplicate(out.Postings[i], next, true)
			out.Postings[i].MergeRepeatedDate(next)
			out.Postings[i].Locations = append(out.Postings[i].Locations, j.locations()...)
			continue
		}
		if len(out.Postings) >= MaxJobs {
			out.Truncated = true
			break
		}
		byID[id] = len(out.Postings)
		out.Postings = append(out.Postings, j.posting(id, base))
	}
	return out, nil
}

type location struct {
	Name        string `json:"name"`
	City        string `json:"city"`
	State       string `json:"state"`
	CountryCode string `json:"countryCode"`
	CountryName string `json:"countryName"`
}

type job struct {
	platform.PublicationAliases
	FirstPublished  string `json:"firstPublishedAt"`
	DatePosted      string `json:"datePosted"`
	PublishedAt     string `json:"publishedAt"`
	PostedOn        string `json:"postedOn"`
	PostedDate      string `json:"postedDate"`
	PublicationDate string `json:"publicationDate"`

	ID                 platform.FlexID `json:"id"`
	Title              string          `json:"title"`
	Description        string          `json:"description"`
	Excerpt            string          `json:"excerpt"`
	Department         string          `json:"departmentName"`
	Locations          []location      `json:"jobLocations"`
	JobType            platform.FlexID `json:"jobType"`
	Experience         string          `json:"experience"`
	JobNumber          string          `json:"jobNumber"`
	PublishedOn        string          `json:"publishedOn"`
	PublishedSinceDays json.RawMessage `json:"publishedSinceDays"`
}

var remoteWord = regexp.MustCompile(`(?i)\b(?:remote|work from home|wfh)\b`)

// meaningful drops placeholders such as "." that some tenants put in city.
func meaningful(s string) string {
	s = strings.TrimSpace(s)
	if strings.Trim(s, ".-_ ,") == "" {
		return ""
	}
	return s
}

func (j job) locations() []platform.Location {
	out := make([]platform.Location, 0, len(j.Locations))
	for _, l := range j.Locations {
		country := strings.TrimSpace(l.CountryCode)
		if country == "" {
			country = strings.TrimSpace(l.CountryName)
		}
		city, name := meaningful(l.City), meaningful(l.Name)
		loc := platform.Location{Text: name, City: city, Region: meaningful(l.State), Country: country}
		if remoteWord.MatchString(name) || remoteWord.MatchString(city) {
			remote := true
			loc.Remote = &remote
		}
		out = append(out, loc)
	}
	return out
}

func (j job) posting(id, base string) platform.Posting {
	plain := htmltext.ToText(j.Description)
	if strings.TrimSpace(plain) == "" {
		plain = htmltext.ToText(j.Excerpt)
	}
	p := platform.Posting{
		SourceJobID:   id,
		RequisitionID: strings.TrimSpace(j.JobNumber),
		Title:         strings.TrimSpace(j.Title),
		Department:    strings.TrimSpace(j.Department),
		Locations:     j.locations(),
		ApplyURL:      base + "/careers/jobdetails/" + id,

		DescriptionHTML:  j.Description,
		DescriptionPlain: plain,
		Experience:       strings.TrimSpace(j.Experience),
	}
	j.dates(&p)
	p.Employment = Employment(string(j.JobType), p.Title, plain)
	if len(p.Locations) > 0 {
		all := true
		for _, l := range p.Locations {
			if l.Remote == nil || !*l.Remote {
				all = false
			}
		}
		if all {
			p.Workplace = "remote"
		}
	}
	return p
}

// Employment maps Keka's two-value job type (1 part time, 2 full time, from
// the public careers script). Keka has no internship or contract value, so a
// title or description that says intern, apprentice, contract or part time
// decides instead and the coarse "Full Time" never overrides it.
func Employment(jobType, title, plain string) string {
	if t := parse.JobType("", title, plain); t != "unknown" && t != "full-time" {
		return ""
	}
	switch strings.TrimSpace(jobType) {
	case "1":
		return "Part Time"
	case "2":
		return "Full Time"
	default:
		return ""
	}
}

func (j job) dates(p *platform.Posting) {
	j.ApplyDates(p)
	p.OfferDate("original.firstPublishedAt", j.FirstPublished)
	p.OfferDate("datePosted", j.DatePosted)
	p.OfferDate("publishedAt", j.PublishedAt)
	p.OfferDate("postedOn", j.PostedOn)
	p.OfferDate("publishedOn", j.PublishedOn)
	if strings.TrimSpace(j.PublishedOn) == "" && len(j.PublishedSinceDays) > 0 {
		p.OfferDate("keka.publishedSinceDays", strings.Trim(string(j.PublishedSinceDays), "\"")+" days ago")
	}
	p.OfferDate("postedDate", j.PostedDate)
	p.OfferDate("publicationDate", j.PublicationDate)

	p.LabelledDates(htmltext.ToText(j.Description))
}
