package jsonld

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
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

// The country listing uses the public India location ID and links to exact
// HTML pages. The separate search endpoint is outside this reader's scope.
var radancyIndiaPath = regexp.MustCompile(`^((?:/[a-z]{2})?/location/[a-z0-9-]+/[0-9]+/1269750/2)(?:/1)?/?$`)

func fetchRadancy(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !platform.ValidCareerURL(b.Token) {
		return platform.Result{}, fmt.Errorf("%w: invalid Radancy origin", platform.ErrInvalidPortal)
	}
	listURL, _ := url.Parse(b.Token)
	match := radancyIndiaPath.FindStringSubmatch(listURL.Path)
	if match == nil || listURL.RawPath != "" || listURL.RawQuery != "" || listURL.ForceQuery {
		return platform.Result{}, fmt.Errorf("%w: expected a Radancy India country listing", platform.ErrInvalidPortal)
	}
	origin := listURL.Scheme + "://" + listURL.Host
	wire := platform.BaseURL(ctx, origin)
	ctx = httpclient.WithCareerRequests(ctx)
	limit := b.PageCap
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	path, total, pages := listURL.Path, 0, 0
	seen := map[string]bool{}
	var result platform.Result
	for page := 1; page <= limit; page++ {
		body, err := radancyGet(ctx, c, wire+path)
		if err != nil {
			return platform.Result{}, err
		}
		read, err := parseRadancyList(body, listURL)
		if err != nil {
			return platform.Result{}, err
		}
		if page == 1 {
			total, pages = read.total, read.pages
		}
		if read.page != page || read.total != total || read.pages != pages {
			result.Truncated = true
			break
		}
		for _, p := range read.postings {
			if seen[p.SourceJobID] {
				result.Truncated = true
				continue
			}
			seen[p.SourceJobID] = true
			result.Postings = append(result.Postings, p)
		}
		if page == pages {
			break
		}
		nextPath := match[1] + "/" + strconv.Itoa(page+1)
		if read.next != nextPath || page == limit {
			result.Truncated = true
			break
		}
		path = nextPath
	}
	result.Truncated = result.Truncated || len(seen) != total
	return result, nil
}

type radancyList struct {
	total, pages, page int
	next               string
	postings           []platform.Posting
}

func parseRadancyList(body []byte, listURL *url.URL) (radancyList, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return radancyList{}, err
	}
	for section := range doc.Descendants() {
		if section.Data != "section" || radancyAttr(section, "data-search-results-module-name") == "" {
			continue
		}
		total, totalErr := strconv.Atoi(radancyAttr(section, "data-total-job-results"))
		pages, pagesErr := strconv.Atoi(radancyAttr(section, "data-total-pages"))
		page, pageErr := strconv.Atoi(radancyAttr(section, "data-current-page"))
		if totalErr != nil || pagesErr != nil || pageErr != nil || total < 0 || page < 1 || pages < page {
			break
		}
		result := radancyList{total: total, pages: pages, page: page}
		for node := range section.Descendants() {
			if node.Data != "a" {
				continue
			}
			href := radancyAttr(node, "href")
			if radancyHasClass(node, "next") && !radancyHasClass(node, "disabled") {
				next, err := listURL.Parse(href)
				if err != nil || next.Scheme != listURL.Scheme || next.Host != listURL.Host ||
					next.User != nil || next.RawQuery != "" || next.ForceQuery || next.Fragment != "" || next.RawPath != "" ||
					(result.next != "" && result.next != next.Path) {
					return radancyList{}, fmt.Errorf("%w: invalid Radancy next page", platform.ErrInvalidPortal)
				}
				result.next = next.Path
			}
			if id := radancyAttr(node, "data-job-id"); id != "" {
				p, ok := radancyPosting(node, listURL, href, id)
				if !ok {
					return radancyList{}, fmt.Errorf("%w: invalid Radancy list posting", platform.ErrInvalidPortal)
				}
				result.postings = append(result.postings, p)
			}
		}
		return result, nil
	}
	return radancyList{}, fmt.Errorf("%w: missing Radancy list counts", platform.ErrInvalidPortal)
}

func radancyPosting(anchor *html.Node, listURL *url.URL, href, id string) (platform.Posting, bool) {
	job, err := listURL.Parse(href)
	number, idErr := strconv.ParseUint(id, 10, 64)
	if err != nil || idErr != nil || number == 0 || job.Scheme != listURL.Scheme || job.Host != listURL.Host ||
		job.User != nil || job.RawQuery != "" || job.ForceQuery || job.Fragment != "" ||
		!strings.Contains(job.Path, "/job/") || !strings.HasSuffix(job.Path, "/"+id) {
		return platform.Posting{}, false
	}
	title := radancyText(anchor)
	for child := range anchor.Descendants() {
		if child.Data == "h2" || child.Data == "h3" || radancyHasClass(child, "search-results__job-title") {
			title = radancyText(child)
			break
		}
	}
	// Locations, titles and dates can be outside the link itself.
	card := anchor
	for n := anchor.Parent; n != nil && n.Data != "section"; n = n.Parent {
		if n.Data == "li" || radancyHasClass(n, "sr-job-item") {
			card = n
			break
		}
	}
	sum := sha256.Sum256([]byte(job.String() + "\n" + radancyText(card)))
	return platform.Posting{
		SourceJobID: id, ApplyURL: job.String(), Title: title, NeedsDetail: true,
		// The country list selects the candidates. JSON-LD supplies the actual
		// locations before the crawl decides whether to publish each job.
		Locations:     []platform.Location{{Country: "IN"}},
		ListSignature: fmt.Sprintf("%x", sum),
	}, title != ""
}

func detailRadancy(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	job, err := url.Parse(p.ApplyURL)
	list, listErr := url.Parse(b.Token)
	if err != nil || listErr != nil || job.Scheme != list.Scheme || job.Host != list.Host ||
		!strings.Contains(job.Path, "/job/") || !strings.HasSuffix(job.Path, "/"+p.SourceJobID) {
		return fmt.Errorf("%w: invalid Radancy detail URL", platform.ErrInvalidPortal)
	}
	origin := job.Scheme + "://" + job.Host
	ctx = httpclient.WithCareerRequests(ctx)
	body, err := radancyGet(ctx, c, platform.BaseURL(ctx, origin)+job.RequestURI())
	if err != nil {
		return err
	}
	// Radancy can insert literal tab whitespace in a JobPosting description.
	// Normalize it without changing valid JSON escapes or relaxing identity checks.
	postings, broken := ParseJobPostings(strings.ReplaceAll(string(body), "\t", " "), p.ApplyURL, time.Now())
	if broken || len(postings) != 1 || postings[0].RequisitionID == "" || postings[0].DescriptionPlain == "" ||
		radancyMeta(body, "search-analytics-currentJobId") != p.SourceJobID {
		return fmt.Errorf("%w: Radancy JobPosting identity or description unavailable", platform.ErrInvalidPortal)
	}
	detail := postings[0]
	detail.SourceJobID, detail.ApplyURL, detail.ListSignature = p.SourceJobID, p.ApplyURL, p.ListSignature
	*p = detail
	return nil
}

func radancyGet(ctx context.Context, c *httpclient.Client, rawURL string) ([]byte, error) {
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

func radancyMeta(body []byte, name string) string {
	z := html.NewTokenizer(bytes.NewReader(body))
	for token := z.Next(); token != html.ErrorToken; token = z.Next() {
		if token != html.StartTagToken && token != html.SelfClosingTagToken {
			continue
		}
		t := z.Token()
		if t.Data != "meta" {
			continue
		}
		node := html.Node{Attr: t.Attr}
		if radancyAttr(&node, "name") == name {
			return radancyAttr(&node, "content")
		}
	}
	return ""
}

func radancyHasClass(n *html.Node, class string) bool {
	for _, word := range strings.Fields(radancyAttr(n, "class")) {
		if word == class {
			return true
		}
	}
	return false
}

func radancyAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func radancyText(n *html.Node) string {
	var text strings.Builder
	for child := range n.Descendants() {
		if child.Type == html.TextNode {
			text.WriteString(child.Data + " ")
		}
	}
	return strings.Join(strings.Fields(text.String()), " ")
}
