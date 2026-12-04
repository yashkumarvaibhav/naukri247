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

var detailPath = regexp.MustCompile(`^/jobs/([A-Za-z0-9]{1,64})/[A-Za-z0-9_-]{1,255}/?$`)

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
	seen := map[string]bool{}
	var out platform.Result
	for page := 1; page <= limit; page++ {
		body, err := get(ctx, c, base+pageURL.RequestURI())
		if err != nil {
			return platform.Result{}, err
		}
		postings, next, name, err := parseList(body, pageURL, page)
		if err != nil {
			return platform.Result{}, err
		}
		if page == 1 {
			out.BoardName = name
		}
		for _, p := range postings {
			if seen[p.SourceJobID] {
				out.Truncated = true
				continue
			}
			out.Postings = append(out.Postings, p)
			seen[p.SourceJobID] = true
		}
		if b.ShouldStop != nil && b.ShouldStop(out.Postings) {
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

func parseList(body []byte, pageURL *url.URL, page int) ([]platform.Posting, *url.URL, string, error) {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, nil, "", err
	}
	var (
		postings []platform.Posting
		lists    int
		empty    bool
		next     *url.URL
		name     string
	)
	for node := range root.Descendants() {
		switch {
		case node.Type == html.ElementNode && node.Data == "title":
			name = text(node)
		case hasClass(node, "job-role-list"):
			lists++
			for card := range node.Descendants() {
				if !hasClass(card, "job-list") {
					continue
				}
				p, ok := cardPosting(card, pageURL)
				if !ok {
					return nil, nil, "", fmt.Errorf("%w: malformed Freshteam job card", platform.ErrInvalidPortal)
				}
				postings = append(postings, p)
			}
		case hasClass(node, "no-jobs-found"):
			empty = true
		case node.Type == html.ElementNode && (node.Data == "a" || node.Data == "link") &&
			slices.Contains(strings.Fields(attr(node, "rel")), "next"):
			link, err := pageURL.Parse(attr(node, "href"))
			if err != nil || !sameOrigin(pageURL, link) || link.EscapedPath() != listPath || link.Fragment != "" {
				return nil, nil, "", fmt.Errorf("%w: unexpected Freshteam pagination URL", platform.ErrInvalidPortal)
			}
			query, err := url.ParseQuery(link.RawQuery)
			if err != nil || len(query) != 1 || len(query["page"]) != 1 || query.Get("page") != strconv.Itoa(page+1) ||
				(next != nil && next.String() != link.String()) {
				return nil, nil, "", fmt.Errorf("%w: invalid Freshteam page sequence", platform.ErrInvalidPortal)
			}
			next = link
		}
	}
	if lists == 0 || (len(postings) == 0 && (!empty || page > 1 || next != nil)) {
		return nil, nil, "", fmt.Errorf("%w: missing Freshteam list envelope", platform.ErrInvalidPortal)
	}
	return postings, next, name, nil
}

func cardPosting(card *html.Node, pageURL *url.URL) (platform.Posting, bool) {
	var anchor *html.Node
	var title, location, teaser string
	for child := range card.Descendants() {
		switch {
		case child.Type == html.ElementNode && child.Data == "a" && attr(child, "data-portal-title") != "":
			if anchor != nil {
				return platform.Posting{}, false
			}
			anchor = child
		case hasClass(child, "location-info"):
			location = text(child)
		case hasClass(child, "job-title"):
			title = text(child)
		case hasClass(child, "job-desc"):
			teaser = text(child)
		}
	}
	if anchor == nil {
		return platform.Posting{}, false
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
	jobs, broken := jsonld.ParseJobPostings(string(body), link, time.Now())
	if broken || len(jobs) != 1 || jobs[0].DescriptionPlain == "" {
		return fmt.Errorf("%w: missing Freshteam JobPosting detail", platform.ErrInvalidPortal)
	}
	detail := jobs[0]
	if _, detailID := jobLink(portal, detail.ApplyURL); detailID != id || !strings.EqualFold(strings.Join(strings.Fields(detail.Title), " "), p.Title) {
		return fmt.Errorf("%w: Freshteam detail differs from list identity", platform.ErrInvalidPortal)
	}
	p.RequisitionID, p.PostedAt = detail.RequisitionID, detail.PostedAt
	p.DescriptionHTML, p.DescriptionPlain = detail.DescriptionHTML, detail.DescriptionPlain
	p.Employment, p.NeedsDetail = detail.Employment, false
	return nil
}

func jobLink(base *url.URL, raw string) (string, string) {
	link, err := base.Parse(strings.TrimSpace(raw))
	if err != nil || !sameOrigin(base, link) {
		return "", ""
	}
	match := detailPath.FindStringSubmatch(link.EscapedPath())
	if match == nil {
		return "", ""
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

func text(node *html.Node) string {
	var body strings.Builder
	_ = html.Render(&body, node)
	return strings.Join(strings.Fields(htmltext.ToText(body.String())), " ")
}
