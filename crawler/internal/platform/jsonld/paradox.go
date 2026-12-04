package jsonld

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

const paradoxCountry = "filter[country][0]"

var (
	paradoxRange = regexp.MustCompile(`(?i)^(?:showing )?([0-9,]+)\s*[-–]\s*([0-9,]+)\s+of\s+([0-9,]+)(?: jobs?)?$`)
	paradoxJob   = regexp.MustCompile(`^(?:/[a-zA-Z]{2}(?:-[a-zA-Z]{2})?)?/[^/]+/job/([A-Za-z0-9_-]{1,100})/?$`)
)

func fetchParadox(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !platform.ValidCareerURL(b.Token) {
		return platform.Result{}, fmt.Errorf("%w: invalid Paradox URL", platform.ErrInvalidPortal)
	}
	list, _ := url.Parse(b.Token)
	query, err := url.ParseQuery(list.RawQuery)
	if err != nil || list.EscapedPath() != "/jobs" || len(query) != 1 ||
		len(query[paradoxCountry]) != 1 || query.Get(paradoxCountry) != "India" {
		return platform.Result{}, fmt.Errorf("%w: expected Paradox India list", platform.ErrInvalidPortal)
	}
	ctx = httpclient.WithCareerRequests(ctx)
	origin := list.Scheme + "://" + list.Host
	wire := platform.BaseURL(ctx, origin)
	limit := b.PageCap
	if limit < 1 || limit > 100 {
		limit = 100
	}
	var result platform.Result
	seen := map[string]bool{}
	path := list.Path
	processed := 0
	for page := 1; page <= limit; page++ {
		u := url.URL{Path: path, RawQuery: query.Encode()}
		body, err := readParadoxListPage(ctx, c, wire+u.String())
		if err != nil {
			return platform.Result{}, err
		}
		listed, err := parseParadoxPage(body, list)
		if err != nil {
			return platform.Result{}, err
		}
		if result.ListedTotal == nil {
			result.ListedTotal = &listed.total
		}
		if listed.total != *result.ListedTotal || listed.first != processed+1 {
			result.Truncated = true
			break
		}
		processed = listed.last
		for _, p := range listed.postings {
			if seen[p.SourceJobID] {
				result.Truncated = true
				continue
			}
			seen[p.SourceJobID] = true
			result.Postings = append(result.Postings, p)
		}
		if processed == listed.total {
			break
		}
		next := "/jobs/page/" + strconv.Itoa(page+1)
		// The public next link omits the facet. Carry the verified filter from
		// page one and require the rendered selection again on the next page.
		if listed.next != next || b.ShouldStop != nil && b.ShouldStop(result.Postings) {
			result.Truncated = true
			break
		}
		path = next
	}
	result.Truncated = result.Truncated || len(seen) != *result.ListedTotal
	return result, nil
}

// A long paginated list can encounter a transient upstream failure. Retry
// the same public page once through the polite client, within the crawl deadline.
func readParadoxListPage(ctx context.Context, c *httpclient.Client, rawURL string) ([]byte, error) {
	res, err := c.Get(ctx, rawURL, nil)
	var timeout net.Error
	if ctx.Err() == nil && (err == nil && res.Status == http.StatusInternalServerError && res.Header.Get("Retry-After") == "" ||
		errors.As(err, &timeout) && timeout.Timeout()) {
		return readCareerPage(ctx, c, rawURL)
	}
	if err != nil {
		return nil, err
	}
	if res.Status != http.StatusOK {
		u, _ := url.Parse(rawURL)
		return nil, &httpclient.StatusError{Status: res.Status, Path: u.Path}
	}
	return res.Body, nil
}

type paradoxPage struct {
	first, last, total int
	next               string
	postings           []platform.Posting
}

func parseParadoxPage(body []byte, origin *url.URL) (paradoxPage, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return paradoxPage{}, err
	}
	var out paradoxPage
	var india bool
	var listCount int
	for node := range doc.Descendants() {
		switch {
		case hasClass(node, "results-header"):
			if m := paradoxRange.FindStringSubmatch(nodeText(node)); m != nil {
				out.first, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
				out.last, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
				out.total, _ = strconv.Atoi(strings.ReplaceAll(m[3], ",", ""))
			}
		case hasClass(node, "jobs-current-searches__tag-label"):
			india = india || nodeText(node) == "India"
		case hasClass(node, "results-list"):
			listCount++
			for card := range node.Descendants() {
				if !hasClass(card, "results-list__item") {
					continue
				}
				for a := range card.Descendants() {
					if a.Data != "a" || !hasClass(a, "results-list__item-title--link") {
						continue
					}
					link, id := paradoxLink(origin, nodeAttr(a, "href"))
					title := nodeText(a)
					if id == "" || title == "" {
						return paradoxPage{}, fmt.Errorf("%w: invalid Paradox job card", platform.ErrInvalidPortal)
					}
					sig := sha256.Sum256([]byte(link + "\n" + nodeText(card)))
					out.postings = append(out.postings, platform.Posting{
						SourceJobID: id, ApplyURL: link, Title: title, NeedsDetail: true,
						Locations: []platform.Location{{Country: "IN"}}, ListSignature: fmt.Sprintf("%x", sig),
					})
					break
				}
			}
		case node.Data == "a" && hasClass(node, "page-link-next") && !hasClass(node, "not-selectable"):
			next, err := origin.Parse(nodeAttr(node, "href"))
			if err != nil || next.Scheme != origin.Scheme || next.Host != origin.Host || next.User != nil ||
				next.RawQuery != "" || next.ForceQuery || next.Fragment != "" || next.RawPath != "" ||
				(out.next != "" && out.next != next.Path) {
				return paradoxPage{}, fmt.Errorf("%w: invalid Paradox next link", platform.ErrInvalidPortal)
			}
			out.next = next.Path
		}
	}
	if !india || listCount != 1 || out.first < 1 || out.last < out.first ||
		out.last > out.total || len(out.postings) != out.last-out.first+1 {
		return paradoxPage{}, fmt.Errorf("%w: Paradox lost the India filter or returned an incomplete page", platform.ErrInvalidPortal)
	}
	return out, nil
}

func paradoxLink(origin *url.URL, raw string) (string, string) {
	job, err := origin.Parse(raw)
	if err != nil || job.Scheme != origin.Scheme || job.Host != origin.Host || job.User != nil ||
		job.RawQuery != "" || job.ForceQuery || job.Fragment != "" {
		return "", ""
	}
	m := paradoxJob.FindStringSubmatch(job.EscapedPath())
	if m == nil {
		return "", ""
	}
	return job.String(), m[1]
}

func detailParadox(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	list, err := url.Parse(b.Token)
	if err != nil || !platform.ValidCareerURL(b.Token) {
		return fmt.Errorf("%w: invalid Paradox origin", platform.ErrInvalidPortal)
	}
	link, id := paradoxLink(list, p.ApplyURL)
	if id == "" || id != p.SourceJobID {
		return fmt.Errorf("%w: invalid Paradox detail link", platform.ErrInvalidPortal)
	}
	origin := list.Scheme + "://" + list.Host
	body, err := readCareerPage(httpclient.WithCareerRequests(ctx), c, platform.BaseURL(ctx, origin)+strings.TrimPrefix(link, origin))
	if err != nil {
		return err
	}
	postings, broken := ParseJobPostings(string(body), link, time.Now())
	if broken || len(postings) != 1 || postings[0].RequisitionID == "" || postings[0].DescriptionPlain == "" {
		return fmt.Errorf("%w: Paradox JobPosting identity or description unavailable", platform.ErrInvalidPortal)
	}
	detail := postings[0]
	if _, detailID := paradoxLink(list, detail.ApplyURL); detailID != id {
		return fmt.Errorf("%w: Paradox detail differs from list identity", platform.ErrInvalidPortal)
	}
	detail.SourceJobID, detail.ApplyURL, detail.ListSignature = p.SourceJobID, link, p.ListSignature
	*p = detail
	return nil
}
