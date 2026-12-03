// Package zohorecruit reads a Zoho Recruit careers site. The signed-out page
// /jobs/{portal} embeds the published job list as JSON in a hidden input; the
// JSON APIs under /recruit/v2 are disallowed by robots.txt and are not used.
package zohorecruit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the Zoho Recruit connector.
type Source struct{}

const (
	// DefaultPortal is the careers portal every Zoho Recruit account has.
	DefaultPortal = "Careers"
	// MaxJobs bounds one board; a longer list is cut and marked Truncated.
	MaxJobs = 5000
)

// Fetch reads one careers portal page.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.ZohoRecruit) {
		return platform.Result{}, fmt.Errorf("invalid zohorecruit board")
	}
	portal := b.Site
	if portal == "" {
		portal = DefaultPortal
	}
	base := "https://" + b.Token
	path := "/jobs/" + url.PathEscape(portal)
	u := platform.BaseURL(ctx, base) + path
	// One request per second per account host, or a stricter robots delay.
	c.MinimumHostDelay(u, time.Second)
	headers := map[string]string{"Accept": "text/html,application/xhtml+xml;q=0.9,*/*;q=0.1"}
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
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: path}
	}
	out, err := Parse(res.Body, base, portal)
	if err != nil {
		return platform.Result{}, fmt.Errorf("%w: %v", platform.ErrInvalidPortal, err)
	}
	out.ETag = res.ETag
	return out, nil
}

// Detail is not needed: the embedded list carries the description.
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return nil
}

// Parse reads the careers page. A missing account or a switched-off portal
// still answers HTTP 200 with an error page ("Page does not exist"). Without
// both the portal data and the jobs data the page is an error, never an
// empty board, so stored jobs are not expired by a broken page.
func Parse(body []byte, base, portal string) (platform.Result, error) {
	inputs := hiddenInputs(body, "pageJson", "jobs")
	pageJSON, ok := inputs["pageJson"]
	if !ok {
		return platform.Result{}, fmt.Errorf("zohorecruit page has no careers portal data (closed or missing portal)")
	}
	jobsJSON, ok := inputs["jobs"]
	if !ok {
		return platform.Result{}, fmt.Errorf("zohorecruit page has no jobs data")
	}
	title, err := portalTitle(pageJSON)
	if err != nil {
		return platform.Result{}, err
	}
	trimmed := bytes.TrimSpace([]byte(jobsJSON))
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return platform.Result{}, fmt.Errorf("zohorecruit jobs data is not a list")
	}
	var jobs []job
	if err := json.Unmarshal(trimmed, &jobs); err != nil {
		return platform.Result{}, fmt.Errorf("zohorecruit jobs data: %w", err)
	}
	out := platform.Result{BoardName: title}
	seen := map[string]bool{}
	for _, j := range jobs {
		id := strings.TrimSpace(string(j.ID))
		title := strings.TrimSpace(j.PostingTitle)
		if title == "" {
			title = strings.TrimSpace(j.OpeningName)
		}
		if id == "" || title == "" {
			return platform.Result{}, fmt.Errorf("zohorecruit job missing id or title")
		}
		if j.Publish != nil && j.Publish.explicit && !j.Publish.value {
			continue
		}
		if seen[id] {
			continue
		}
		if len(out.Postings) >= MaxJobs {
			out.Truncated = true
			break
		}
		seen[id] = true
		out.Postings = append(out.Postings, j.posting(id, title, base, portal))
	}
	return out, nil
}

// hiddenInputs returns the value of each wanted hidden input by id. Values
// are entity-encoded JSON and may contain a raw '>', so a real HTML
// tokenizer is used rather than a pattern.
func hiddenInputs(body []byte, ids ...string) map[string]string {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := map[string]string{}
	z := html.NewTokenizer(bytes.NewReader(body))
	for len(out) < len(want) {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		name, hasAttr := z.TagName()
		if string(name) != "input" || !hasAttr {
			continue
		}
		var id, typ, value string
		hasValue := false
		for {
			k, v, more := z.TagAttr()
			switch string(k) {
			case "id":
				id = string(v)
			case "type":
				typ = strings.ToLower(string(v))
			case "value":
				value, hasValue = string(v), true
			}
			if !more {
				break
			}
		}
		if typ == "hidden" && want[id] && hasValue {
			if _, dup := out[id]; !dup {
				out[id] = value
			}
		}
	}
	return out
}

// portalTitle requires a careers page. The sanitised fixture marks that page
// with a section block whose blocktype is "jobs". A title is optional. An
// empty detail object has no such marker, so an empty job list on it is a
// board failure and cannot advance misses.
func portalTitle(pageJSON string) (string, error) {
	var root struct {
		Detail json.RawMessage `json:"detail"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(pageJSON)), &root); err != nil {
		return "", fmt.Errorf("zohorecruit portal data is not valid JSON")
	}
	detail := bytes.TrimSpace(root.Detail)
	if len(detail) == 0 || detail[0] != '{' {
		return "", fmt.Errorf("zohorecruit portal data is not a careers page")
	}
	var page struct {
		Adv struct {
			Meta struct {
				Title string `json:"title"`
			} `json:"meta"`
		} `json:"advsettings"`
		Section struct {
			Data []struct {
				BlockType string `json:"blocktype"`
			} `json:"data"`
		} `json:"section"`
	}
	if err := json.Unmarshal(detail, &page); err != nil {
		return "", fmt.Errorf("zohorecruit portal data is not a careers page")
	}
	jobsSection := false
	for _, block := range page.Section.Data {
		if block.BlockType == "jobs" {
			jobsSection = true
			break
		}
	}
	if !jobsSection {
		return "", fmt.Errorf("zohorecruit portal data has no jobs section")
	}
	return strings.TrimSpace(page.Adv.Meta.Title), nil
}

// publishFlag is an explicit true or false. null and a missing field stay
// unset. Any other token is rejected so it cannot be skipped as unpublished.
type publishFlag struct {
	explicit bool
	value    bool
}

func (p *publishFlag) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.ToLower(string(bytes.TrimSpace(b))), `"`)
	switch s {
	case "true":
		*p = publishFlag{explicit: true, value: true}
		return nil
	case "false":
		*p = publishFlag{explicit: true, value: false}
		return nil
	default:
		return fmt.Errorf("unsupported publish value %s", bytes.TrimSpace(b))
	}
}

// flexBool accepts true/false, "true"/"false" and null (false).
type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	*f = strings.Trim(strings.ToLower(string(bytes.TrimSpace(b))), `"`) == "true"
	return nil
}

type job struct {
	ID           platform.FlexID `json:"id"`
	PostingTitle string          `json:"Posting_Title"`
	OpeningName  string          `json:"Job_Opening_Name"`
	OpeningID    platform.FlexID `json:"Job_Opening_ID"`
	City         string          `json:"City"`
	State        string          `json:"State"`
	Country      string          `json:"Country"`
	Remote       flexBool        `json:"Remote_Job"`
	JobType      string          `json:"Job_Type"`
	Experience   string          `json:"Work_Experience"`
	DateOpened   string          `json:"Date_Opened"`
	Description  string          `json:"Job_Description"`
	Publish      *publishFlag    `json:"Publish"`
}

func (j job) posting(id, title, base, portal string) platform.Posting {
	remote := bool(j.Remote)
	city, state, country := strings.TrimSpace(j.City), strings.TrimSpace(j.State), strings.TrimSpace(j.Country)
	// The record id is unique across the account, and one opening can be
	// listed on several portals of the same account. Using it as the
	// requisition lets CR-8 merge those listings into one job.
	req := strings.TrimSpace(string(j.OpeningID))
	if req == "" {
		req = id
	}
	p := platform.Posting{
		SourceJobID:      id,
		RequisitionID:    req,
		Title:            title,
		ApplyURL:         base + "/jobs/" + url.PathEscape(portal) + "/" + id + "/" + Slug(title) + "?source=CareerSite",
		PostedAt:         platform.ParseTime(j.DateOpened),
		DescriptionHTML:  j.Description,
		DescriptionPlain: htmltext.ToText(j.Description),
		Employment:       Employment(j.JobType, title),
		Experience:       strings.TrimSpace(j.Experience),
	}
	if city != "" || state != "" || country != "" || remote {
		p.Locations = []platform.Location{{Text: platform.JoinFields(city, state, country), City: city, Region: state, Country: country, Remote: &remote}}
	}
	if remote {
		p.Workplace = "remote"
	}
	return p
}

var slugJunk = regexp.MustCompile(`[^A-Za-z0-9]+`)

// Slug builds the readable part of a Zoho job URL from the title. Zoho
// resolves the job by its id; the slug is cosmetic.
func Slug(title string) string {
	s := strings.Trim(slugJunk.ReplaceAllString(title, "-"), "-")
	if s == "" {
		return "job"
	}
	return s
}

// Employment normalises Zoho's free job-type picklist. Accounts rename values,
// so typos and combined labels are mapped here; parse.JobType does the rest.
func Employment(jobType, title string) string {
	t := strings.ToLower(strings.TrimSpace(jobType))
	switch {
	case t == "":
		return ""
	case strings.Contains(t, "intern") && strings.Contains(t, "apprentic"):
		// "Apprenticeship / Internship": the title says which one it is.
		if strings.Contains(strings.ToLower(title), "apprentic") {
			return "Apprenticeship"
		}
		return "Internship"
	case strings.Contains(t, "freelance"):
		return "Contract"
	case strings.Contains(t, "parmanent"):
		return "Permanent"
	}
	return strings.TrimSpace(jobType)
}
