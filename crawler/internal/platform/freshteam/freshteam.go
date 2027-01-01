// Package freshteam reads an employer's signed-out Freshteam careers HTML.
package freshteam

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"golang.org/x/net/html"
)

const listPath = "/jobs"
const maxPages = 40

var detailPath = regexp.MustCompile(`^/jobs/([A-Za-z0-9_-]{1,64})/([A-Za-z0-9_-]{1,255}/?)?$`)
var canonicalDetailPath = regexp.MustCompile(`^/jobs/([A-Za-z0-9_-]{1,64})/([^/]+/?)?$`)

type Source struct{}

func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Freshteam) {
		return platform.Result{}, fmt.Errorf("%w: invalid Freshteam host", platform.ErrInvalidPortal)
	}
	origin := "https://" + b.Token
	base := platform.BaseURL(ctx, origin)
	pageURL, _ := url.Parse(origin + listPath)
	ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	c.MinimumHostDelay(base, time.Second)
	limit := b.PageCap
	if limit <= 0 || limit > maxPages {
		limit = maxPages
	}
	seen := map[string]int{}
	var out platform.Result
	for page := 1; page <= limit; page++ {
		body, err := get(ctx, c, base+pageURL.RequestURI())
		if err != nil {
			return platform.Result{}, err
		}
		result, next, err := parseList(body, pageURL, page)
		if err != nil {
			return platform.Result{}, err
		}
		if page == 1 {
			out.BoardName = result.BoardName
		}
		out.Truncated = out.Truncated || result.Truncated
		for _, p := range result.Postings {
			if idx, ok := seen[p.SourceJobID]; ok {
				out.Postings[idx].MergeRepeatedDate(p)
				out.Truncated = true
				continue
			}
			out.Postings = append(out.Postings, p)
			seen[p.SourceJobID] = len(out.Postings) - 1
		}
		if b.ShouldStop != nil && b.ShouldStop(out.Postings) {
			out.Truncated = true
			break
		}
		if next != nil && b.Token == platform.SmartXHost {
			// Only the first public list route has been reviewed.
			out.Truncated = true
			break
		}
		if next == nil {
			break
		}
		out.Truncated = out.Truncated || page == limit
		pageURL = next
	}
	return out, nil
}

func parseList(body []byte, pageURL *url.URL, page int) (platform.Result, *url.URL, error) {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return platform.Result{}, nil, err
	}
	var result platform.Result
	var next *url.URL
	for node := range root.Descendants() {
		switch {
		case node.Type == html.ElementNode && node.Data == "title":
			result.BoardName = text(node)
		case hasClass(node, "job-role-list"):
			for anchor := range node.Descendants() {
				if anchor.Type != html.ElementNode || anchor.Data != "a" || !hasAttr(anchor, "data-portal-title") {
					continue
				}
				p, ok := cardPosting(anchor, pageURL)
				if !ok {
					result.Truncated = true
					continue
				}
				result.Postings = append(result.Postings, p)
			}
		case node.Type == html.ElementNode && (node.Data == "a" || node.Data == "link") &&
			slices.Contains(strings.Fields(attr(node, "rel")), "next"):
			link, err := pageURL.Parse(attr(node, "href"))
			if err != nil || !sameOrigin(pageURL, link) || link.EscapedPath() != listPath || link.Fragment != "" {
				return platform.Result{}, nil, fmt.Errorf("%w: unexpected Freshteam pagination URL", platform.ErrInvalidPortal)
			}
			query, err := url.ParseQuery(link.RawQuery)
			if err != nil || len(query) != 1 || len(query["page"]) != 1 || query.Get("page") != strconv.Itoa(page+1) ||
				(next != nil && next.String() != link.String()) {
				return platform.Result{}, nil, fmt.Errorf("%w: invalid Freshteam page sequence", platform.ErrInvalidPortal)
			}
			next = link
		}
	}
	// Only cards inside the list envelope can establish a usable page.
	if len(result.Postings) == 0 {
		return platform.Result{}, nil, fmt.Errorf("%w: no usable Freshteam list cards", platform.ErrInvalidPortal)
	}
	return result, next, nil
}

func cardPosting(anchor *html.Node, pageURL *url.URL) (platform.Posting, bool) {
	var title, location, teaser string
	for child := range anchor.Descendants() {
		switch {
		case hasClass(child, "location-info"):
			location = text(child)
		case hasClass(child, "job-title"):
			title = text(child)
		case hasClass(child, "job-desc"):
			teaser = text(child)
		}
	}
	link, id := jobLink(pageURL, attr(anchor, "href"))
	if id == "" || title == "" {
		return platform.Posting{}, false
	}
	remote := attr(anchor, "data-portal-remote-location")
	jobType := attr(anchor, "data-portal-job-type")
	if location == "" {
		location = strings.TrimSpace(attr(anchor, "data-portal-location"))
	}
	metadata, _ := json.Marshal([]string{id, title, link, location, remote, jobType, teaser})
	p := platform.Posting{
		SourceJobID: id, Title: title, ApplyURL: link, NeedsDetail: true,
		ListSignature: fmt.Sprintf("%x", sha256.Sum256(metadata)),
	}
	p.JobDates(anchor)
	if location != "" || strings.EqualFold(remote, "true") {
		loc := platform.Location{Text: location}
		if strings.EqualFold(remote, "true") {
			yes := true
			loc.Remote, p.Workplace = &yes, "remote"
		}
		p.Locations = []platform.Location{loc}
	}
	return p, true
}

func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if !b.Valid(platform.Freshteam) {
		return fmt.Errorf("%w: invalid Freshteam host", platform.ErrInvalidPortal)
	}
	origin := "https://" + b.Token
	portal, _ := url.Parse(origin)
	link, id := jobLink(portal, p.ApplyURL)
	if id == "" || id != p.SourceJobID {
		return fmt.Errorf("%w: invalid Freshteam detail URL", platform.ErrInvalidPortal)
	}
	base := platform.BaseURL(ctx, origin)
	ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	c.MinimumHostDelay(base, time.Second)
	body, err := get(ctx, c, base+strings.TrimPrefix(link, origin))
	if err != nil {
		return err
	}
	jobs, broken := jsonld.ParseLinkedJobPostings(string(body), link, time.Now())
	var detail *platform.Posting
	for i := range jobs {
		if canonicalJobID(portal, jobs[i].ApplyURL) != id {
			continue
		}
		if detail != nil {
			return fmt.Errorf("%w: ambiguous Freshteam detail", platform.ErrInvalidPortal)
		}
		detail = &jobs[i]
	}
	if broken || detail == nil || strings.TrimSpace(detail.DescriptionPlain) == "" {
		return fmt.Errorf("%w: missing matching Freshteam JobPosting", platform.ErrInvalidPortal)
	}
	p.RequisitionID = detail.RequisitionID
	p.MergeDate(*detail)
	if len(jobs) == 1 {
		p.DetailDates(body)
	}
	p.LabelledDates(detail.DescriptionPlain)
	p.DescriptionHTML, p.DescriptionPlain = detail.DescriptionHTML, detail.DescriptionPlain
	p.Employment, p.NeedsDetail = detail.Employment, false
	return nil
}

// Freshteam JobPosting JSON-LD can use an encoded title in place of the list
// slug. Only the tenant and ID identify that posting. The request and apply
// link still use the validated, actually linked list route.
func canonicalJobID(base *url.URL, raw string) string {
	u, err := base.Parse(raw)
	if err != nil || !sameOrigin(base, u) {
		return ""
	}
	match := canonicalDetailPath.FindStringSubmatch(u.EscapedPath())
	if match == nil {
		return ""
	}
	return match[1]
}

func jobLink(base *url.URL, raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	link, err := base.Parse(raw)
	if err != nil || !sameOrigin(base, link) {
		return "", ""
	}
	match := detailPath.FindStringSubmatch(link.EscapedPath())
	if match == nil {
		return "", ""
	}
	if base.Host == platform.SmartXHost {
		// Accept only the linked slug route, without normalization, query
		// stripping or an ID-only fallback on this custom host.
		if match[2] == "" || (raw != match[0] && raw != "https://"+base.Host+match[0]) {
			return "", ""
		}
	}
	// Tracking parameters and fragments are irrelevant to this public route.
	return base.Scheme + "://" + base.Host + match[0], match[1]
}

func sameOrigin(base, link *url.URL) bool {
	return link.Scheme == base.Scheme && link.Host == base.Host && link.User == nil
}

func get(ctx context.Context, c *httpclient.Client, rawURL string) ([]byte, error) {
	res, err := c.Get(ctx, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if res.Status != http.StatusOK {
		u, _ := url.Parse(rawURL)
		return nil, &httpclient.StatusError{Status: res.Status, Path: u.Path}
	}
	return res.Body, nil
}

func hasClass(node *html.Node, class string) bool {
	return node.Type == html.ElementNode && slices.Contains(strings.Fields(attr(node, "class")), class)
}

func attr(node *html.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(node *html.Node, key string) bool {
	return slices.ContainsFunc(node.Attr, func(a html.Attribute) bool { return a.Key == key })
}

func text(node *html.Node) string {
	var body strings.Builder
	_ = html.Render(&body, node)
	return strings.Join(strings.Fields(htmltext.ToText(body.String())), " ")
}
