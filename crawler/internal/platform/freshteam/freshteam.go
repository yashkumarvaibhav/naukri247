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

var detailPath = regexp.MustCompile(`^/jobs/([A-Za-z0-9_-]{1,64})/[A-Za-z0-9_-]{1,255}/?$`)
var canonicalDetailPath = regexp.MustCompile(`^/jobs/([A-Za-z0-9_-]{1,64})/[^/]+/?$`)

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
		postings, next, name, err := parseList(body, pageURL, page, b.VerifyOnly)
		if err != nil {
			if b.VerifyOnly && page == 1 && unclaimedPortal(body) {
				return platform.Result{}, fmt.Errorf("%w: Freshteam returned its unclaimed tenant page", platform.ErrBoardAbsent)
			}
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

// An explicit vendor placeholder is a missing board, not an empty employer list.
func unclaimedPortal(body []byte) bool {
	plain := strings.ToLower(htmltext.ToText(string(body)))
	return strings.Contains(plain, "we couldn't find") &&
		strings.Contains(plain, "may be this is still fresh") &&
		strings.Contains(plain, "you can claim it now") &&
		strings.Contains(plain, "freshteam.com")
}

func parseList(body []byte, pageURL *url.URL, page int, verifyOnly bool) ([]platform.Posting, *url.URL, string, error) {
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
			for anchor := range node.Descendants() {
				if verifyOnly && anchor.Type == html.ElementNode && anchor.Data == "li" && hasClass(anchor, "heading") {
					posting, err := legacyCardPosting(anchor, pageURL)
					if err != nil {
						return nil, nil, "", err
					}
					if posting.SourceJobID != "" {
						postings = append(postings, posting)
					}
					continue
				}
				if anchor.Type != html.ElementNode || anchor.Data != "a" || !hasAttr(anchor, "data-portal-title") {
					continue
				}
				p, ok := cardPosting(anchor, pageURL)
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
	return postingFromCard(anchor, pageURL, title, location, teaser)
}

// An older public template puts the title, description and location in
// separate anchors. Each field must point to the same posting on this board.
func legacyCardPosting(card *html.Node, pageURL *url.URL) (platform.Posting, error) {
	var titleLink *html.Node
	for child := range card.Descendants() {
		if child.Type == html.ElementNode && child.Data == "a" && hasClass(child, "job-title") && !hasAttr(child, "data-portal-title") {
			if titleLink != nil {
				return platform.Posting{}, fmt.Errorf("%w: conflicting Freshteam job cards", platform.ErrInvalidPortal)
			}
			titleLink = child
		}
	}
	if titleLink == nil {
		return platform.Posting{}, nil
	}
	link, _ := jobLink(pageURL, attr(titleLink, "href"))
	var location, teaser string
	for child := range card.Descendants() {
		if child.Type != html.ElementNode || child.Data != "a" || !(hasClass(child, "location-info") || hasClass(child, "job-desc")) {
			continue
		}
		got, _ := jobLink(pageURL, attr(child, "href"))
		if got != link {
			return platform.Posting{}, fmt.Errorf("%w: mismatched Freshteam job card links", platform.ErrInvalidPortal)
		}
		if hasClass(child, "location-info") {
			location = text(child)
		} else {
			teaser = text(child)
		}
	}
	p, ok := postingFromCard(titleLink, pageURL, text(titleLink), location, teaser)
	if !ok {
		return platform.Posting{}, fmt.Errorf("%w: malformed Freshteam legacy job card", platform.ErrInvalidPortal)
	}
	return p, nil
}

func postingFromCard(anchor *html.Node, pageURL *url.URL, title, location, teaser string) (platform.Posting, bool) {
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
	if b.VerifyOnly && !broken && len(jobs) == 0 {
		if desc := legacyJobDescription(body, p.Title); desc != "" {
			p.DescriptionPlain = desc
			p.NeedsDetail = false
			return nil
		}
	}
	if broken || len(jobs) != 1 || jobs[0].DescriptionPlain == "" {
		return fmt.Errorf("%w: missing Freshteam JobPosting detail", platform.ErrInvalidPortal)
	}
	detail := jobs[0]
	if canonicalJobID(portal, detail.ApplyURL) != id {
		return fmt.Errorf("%w: Freshteam detail differs from list identity", platform.ErrInvalidPortal)
	}
	p.RequisitionID, p.PostedAt = detail.RequisitionID, detail.PostedAt
	p.DescriptionHTML, p.DescriptionPlain = detail.DescriptionHTML, detail.DescriptionPlain
	p.Employment, p.NeedsDetail = detail.Employment, false
	return nil
}

// The older public detail template supplies description text without JSON-LD.
// The caller has already checked the exact same-tenant job link and redirects.
func legacyJobDescription(body []byte, title string) string {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	var detail, heading, desc *html.Node
	for node := range root.Descendants() {
		if hasClass(node, "job-details") {
			if detail != nil {
				return ""
			}
			detail = node
		}
	}
	if detail == nil {
		return ""
	}
	for node := range detail.Descendants() {
		switch {
		case node.Type == html.ElementNode && node.Data == "h1":
			if heading != nil {
				return ""
			}
			heading = node
		case hasClass(node, "job-details-content"):
			if desc != nil {
				return ""
			}
			desc = node
		}
	}
	if heading == nil || desc == nil || !strings.EqualFold(text(heading), strings.TrimSpace(title)) {
		return ""
	}
	return text(desc)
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

func hasAttr(node *html.Node, key string) bool {
	return slices.ContainsFunc(node.Attr, func(a html.Attribute) bool { return a.Key == key })
}

func text(node *html.Node) string {
	var body strings.Builder
	_ = html.Render(&body, node)
	return strings.Join(strings.Fields(htmltext.ToText(body.String())), " ")
}
