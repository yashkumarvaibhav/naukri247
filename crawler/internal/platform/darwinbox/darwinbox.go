// Package darwinbox reads the public candidate careers site and its job feed.
package darwinbox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	nethtml "golang.org/x/net/html"
)

const (
	listAPI  = "/ms/candidateapi/job/alljobs"
	pageSize = 50
	maxPages = 40
)

var jobID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,95}$`)

type Source struct{}

type listRequest struct {
	Company string `json:"companyId"`
	Page    int    `json:"page"`
	Sort    string `json:"sort_option"`
	Limit   int    `json:"limit"`
}

type listResponse struct {
	Status string    `json:"status"`
	Jobs   *[]jobRow `json:"data"`
	Total  *int      `json:"job_counts"`
}

type jobRow struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Requisition string   `json:"internal_job_code"`
	Location    string   `json:"locations"`
	Locations   []string `json:"tool_tip_locations"`
	Posted      int64    `json:"posted_on"`
	Created     string   `json:"created_on"`
	Updated     string   `json:"updated_on"`
	Department  string   `json:"department"`
	Employment  string   `json:"employment_type"`
	Description string   `json:"jd"`
}

func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Darwinbox) {
		return platform.Result{}, fmt.Errorf("%w: invalid Darwinbox board", platform.ErrInvalidPortal)
	}
	ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	origin := "https://" + b.Token
	base := platform.BaseURL(ctx, origin)
	listPath := careersPath(b) + "allJobs"
	page, err := c.Get(ctx, base+listPath, nil)
	if err := requestError(page, err, listPath); err != nil {
		return platform.Result{}, err
	}
	name, err := portalName(page.Body)
	if err != nil {
		return platform.Result{}, err
	}

	path := listAPI + "?companyId=" + b.Site
	out := platform.Result{BoardName: name}
	limit := b.PageCap
	if limit <= 0 || limit > maxPages {
		limit = maxPages
	}
	seen := map[string]bool{}
	for number := 1; number <= limit; number++ {
		body, _ := json.Marshal(listRequest{Company: b.Site, Page: number, Sort: "new", Limit: pageSize})
		res, err := c.PostJSON(ctx, base+path, body, nil)
		if err := requestError(res, err, listAPI); err != nil {
			return platform.Result{}, err
		}
		var data listResponse
		if err := json.Unmarshal(res.Body, &data); err != nil || data.Status != "success" || data.Jobs == nil ||
			len(*data.Jobs) > pageSize || (data.Total != nil && *data.Total < 0) {
			return platform.Result{}, fmt.Errorf("%w: unexpected Darwinbox jobs response", platform.ErrInvalidPortal)
		}
		if data.Total != nil {
			if out.ListedTotal == nil {
				out.ListedTotal = data.Total
			} else if *out.ListedTotal != *data.Total {
				out.Truncated = true
			}
		}
		for _, row := range *data.Jobs {
			p := row.posting(origin, b)
			if !jobID.MatchString(row.ID) || p.Title == "" {
				return platform.Result{}, fmt.Errorf("%w: malformed Darwinbox job row", platform.ErrInvalidPortal)
			}
			if seen[row.ID] {
				out.Truncated = true
				continue
			}
			seen[row.ID] = true
			out.Postings = append(out.Postings, p)
		}
		if b.ShouldStop != nil && b.ShouldStop(out.Postings) {
			out.Truncated = true
			break
		}
		if len(*data.Jobs) < pageSize {
			out.Truncated = out.Truncated || (out.ListedTotal != nil && len(seen) != *out.ListedTotal)
			break
		}
		if number == limit {
			out.Truncated = true
		}
	}
	return out, nil
}

func (r jobRow) posting(origin string, b platform.Board) platform.Posting {
	metadata, _ := json.Marshal(r)
	post := platform.Posting{
		SourceJobID: r.ID, Title: cleanText(r.Title), RequisitionID: cleanText(r.Requisition),
		ApplyURL: origin + careersPath(b) + "jobDetails/" + r.ID, Department: cleanText(r.Department),
		Employment: cleanText(r.Employment), DescriptionHTML: r.Description,
		DescriptionPlain: htmltext.Normalize(r.Description),
		ListSignature:    fmt.Sprintf("%x", sha256.Sum256(metadata)),
	}
	post.NeedsDetail = post.DescriptionPlain == ""
	switch {
	case r.Posted > 0:
		t := time.Unix(r.Posted, 0).UTC()
		post.PostedAt = &t
	case r.Created != "":
		if t, err := time.Parse(time.RFC3339, r.Created); err == nil {
			post.PostedAt = &t
		}
	}
	locations := r.Locations
	if len(locations) == 0 {
		locations = []string{r.Location}
	}
	for _, raw := range locations {
		if line := cleanText(raw); line != "" {
			post.Locations = append(post.Locations, platform.Location{Text: line})
		}
	}
	return post
}

func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if !b.Valid(platform.Darwinbox) || !jobID.MatchString(p.SourceJobID) {
		return fmt.Errorf("%w: invalid Darwinbox detail identity", platform.ErrInvalidPortal)
	}
	path := careersPath(b) + "jobDetails/" + p.SourceJobID
	origin := "https://" + b.Token
	if p.ApplyURL != origin+path {
		return fmt.Errorf("%w: invalid Darwinbox detail URL", platform.ErrInvalidPortal)
	}
	ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	res, err := c.Get(ctx, platform.BaseURL(ctx, origin)+path, nil)
	if err := requestError(res, err, path); err != nil {
		return err
	}
	jobs, broken := jsonld.ParseJobPostings(string(res.Body), p.ApplyURL, time.Now())
	if broken || len(jobs) != 1 || jobs[0].ApplyURL != p.ApplyURL || jobs[0].DescriptionPlain == "" {
		return fmt.Errorf("%w: missing matching public Darwinbox job detail", platform.ErrInvalidPortal)
	}
	detail := jobs[0]
	p.DescriptionHTML, p.DescriptionPlain, p.NeedsDetail = detail.DescriptionHTML, detail.DescriptionPlain, false
	if p.RequisitionID == "" {
		p.RequisitionID = detail.RequisitionID
	}
	if p.Employment == "" {
		p.Employment = detail.Employment
	}
	if p.PostedAt == nil {
		p.PostedAt = detail.PostedAt
	}
	return nil
}

func careersPath(b platform.Board) string {
	return "/ms/candidatev2/" + b.Site + "/careers/"
}

func requestError(res httpclient.Response, err error, path string) error {
	if errors.Is(err, httpclient.ErrCareerRequest) {
		return fmt.Errorf("%w: Darwinbox request reached a restricted redirect", httpclient.ErrCareerRequest)
	}
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: path}
	}
	return nil
}

func portalName(body []byte) (string, error) {
	root, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	var title string
	for node := range root.Descendants() {
		if node.Type != nethtml.ElementNode {
			continue
		}
		if node.Data == "form" {
			for _, attr := range node.Attr {
				if attr.Key == "action" && strings.Contains(strings.ToLower(attr.Val), "/user/login") {
					return "", fmt.Errorf("%w: Darwinbox careers list requires sign-in", platform.ErrInvalidPortal)
				}
			}
		}
		if node.Data == "title" && node.FirstChild != nil {
			title = cleanText(node.FirstChild.Data)
		}
	}
	if lower := strings.ToLower(title); title == "" || lower == "login" || lower == "sign in" || strings.HasSuffix(lower, ": login") {
		return "", fmt.Errorf("%w: no public Darwinbox careers page", platform.ErrInvalidPortal)
	}
	return title, nil
}

func cleanText(text string) string {
	return strings.Join(strings.Fields(html.UnescapeString(text)), " ")
}
