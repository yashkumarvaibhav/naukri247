// Package jsonld discovers bounded same-origin career pages and reads only
// schema.org JobPosting objects. It never executes scripts or follows ATS links.
package jsonld

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

type Source struct{}

// Fetch caps all page and sitemap requests together. An incomplete observation
// (cap, malformed JSON-LD, bad sitemap) is truncated and cannot expire sources.
// An index page ETag cannot validate linked job pages, so no board ETag is used.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	switch b.Site {
	case platform.RadancySite:
		return fetchRadancy(ctx, c, b)
	case platform.ParadoxSite:
		return fetchParadox(ctx, c, b)
	}
	if !b.Valid(platform.JSONLD) {
		return platform.Result{}, fmt.Errorf("invalid career URL")
	}
	ctx = httpclient.WithCareerRequests(ctx)
	seed, _ := url.Parse(b.Token)
	if base := platform.BaseURL(ctx, ""); base != "" {
		u, _ := url.Parse(base)
		seed.Scheme = u.Scheme
		seed.Host = u.Host
	}
	root := seed.Scheme + "://" + seed.Host
	limit := b.PageCap
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	// Only the seed and known sitemap requests are list/feed reads.
	// Discovered career links can lead to individual job pages.
	type page struct {
		url    string
		linked bool
	}
	queue := []page{{url: seed.String()}}
	seen := map[string]bool{}
	queued := map[string]bool{seed.String(): true}
	ids := map[string]int{}
	var out platform.Result
	requests := 0
	enqueue := func(raw string, careerOnly bool) {
		u, err := seed.Parse(strings.TrimSpace(raw))
		if err != nil || u.Scheme != seed.Scheme || u.Host != seed.Host || u.User != nil {
			return
		}
		u.Fragment = ""
		if careerOnly && !careerPath(u.Path) {
			return
		}
		s := u.String()
		if !queued[s] {
			// Bound memory as well as HTTP work on hostile/huge sitemaps.
			if len(queue) >= 2000 {
				out.Truncated = true
				return
			}
			queued[s] = true
			queue = append(queue, page{url: s, linked: careerOnly})
		}
	}
	for len(queue) > 0 && requests < limit {
		raw, linked := queue[0].url, queue[0].linked
		queue = queue[1:]
		if seen[raw] {
			continue
		}
		seen[raw] = true
		if !c.ReserveDiscoveryPage(raw, limit) {
			out.Truncated = true
			break
		}
		res, err := c.Get(ctx, raw, nil)
		requests++
		if err != nil {
			if linked && httpclient.JobTransportCategory(err) != "" {
				return platform.Result{}, fmt.Errorf("%w: %w", platform.ErrDetailRead, err)
			}
			return platform.Result{}, err
		}
		if res.Status != http.StatusOK {
			// Optional default sitemap may not exist. A missing job page makes this
			// observation incomplete; successful future passes establish expiry.
			u, _ := url.Parse(raw)
			if res.Status == 404 && u.Path == "/sitemap.xml" {
				continue
			}
			return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: u.Path}
		}
		if requests == 1 {
			for _, s := range c.Sitemaps(raw) {
				enqueue(s, false)
			}
			enqueue(root+"/sitemap.xml", false)
		}
		body := strings.TrimSpace(string(res.Body))
		if strings.HasPrefix(body, "<?xml") || strings.HasPrefix(body, "<urlset") || strings.HasPrefix(body, "<sitemapindex") {
			var sm struct {
				XMLName xml.Name
				URLs    []struct {
					Loc string `xml:"loc"`
				} `xml:"url"`
				Maps []struct {
					Loc string `xml:"loc"`
				} `xml:"sitemap"`
			}
			if err := xml.Unmarshal(res.Body, &sm); err != nil {
				out.Truncated = true
				continue
			}
			for _, v := range sm.URLs {
				enqueue(v.Loc, true)
			}
			for _, v := range sm.Maps {
				enqueue(v.Loc, false)
			}
			continue
		}
		postings, links, broken := parseHTML(body, raw, time.Now())
		if broken {
			out.Truncated = true
		}
		for _, p := range postings {
			if b.AdmissionIssue != nil && p.RequisitionID == "" {
				// The crawler's fallback URL hash is not a publisher ID.
				sum := sha256.Sum256([]byte(p.ApplyURL))
				if p.SourceJobID == hex.EncodeToString(sum[:]) {
					b.AdmissionIssue("missing_id")
				}
			}
			if i, found := ids[p.SourceJobID]; found {
				b.CheckDuplicate(out.Postings[i], p, false)
				out.Postings[i].MergeRepeatedDate(p)
			} else {
				ids[p.SourceJobID] = len(out.Postings)
				out.Postings = append(out.Postings, p)
			}
		}
		for _, link := range links {
			u, err := url.Parse(link)
			if err == nil && u.Scheme == "https" && u.User == nil && len(out.DiscoveryLinks) < 500 {
				host := strings.ToLower(u.Hostname())
				for _, suffix := range []string{"greenhouse.io", "lever.co", "ashbyhq.com", "myworkdayjobs.com", "workable.com", "keka.com", "zohorecruit.com", "zohorecruit.in"} {
					if host == suffix || strings.HasSuffix(host, "."+suffix) {
						out.DiscoveryLinks = append(out.DiscoveryLinks, link)
						break
					}
				}
			}
			enqueue(link, true)
		}
		if b.ShouldStop != nil && b.ShouldStop(out.Postings) {
			out.Truncated = true
			return out, nil
		}
	}
	if len(queue) > 0 {
		out.Truncated = true
	}
	return out, nil
}
func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	switch b.Site {
	case platform.RadancySite:
		return detailRadancy(ctx, c, b, p)
	case platform.ParadoxSite:
		return detailParadox(ctx, c, b, p)
	}
	return nil
}

func careerPath(path string) bool {
	s := strings.ToLower(path)
	for _, term := range []string{"career", "/jobs", "/job/", "/openings", "/positions", "/vacanc", "/join-us"} {
		if strings.Contains(s, term) {
			return true
		}
	}
	return false
}

// ParseJobPostings reads schema.org JobPosting objects from one public page.
func ParseJobPostings(body, page string, now time.Time) ([]platform.Posting, bool) {
	postings, _, broken := parseHTML(body, page, now)
	return postings, broken
}

func parseHTML(body, page string, now time.Time) ([]platform.Posting, []string, bool) {
	return parsePage(body, page, now, false, nil)
}

// ParseLinkedJobPostings requires the publisher to supply a rooted job path.
// A missing URL or a query alone would otherwise inherit the requested ID.
func ParseLinkedJobPostings(body, page string, now time.Time) ([]platform.Posting, bool) {
	posts, _, broken := parsePage(body, page, now, true, nil)
	return posts, broken
}

// ParseSingle requires exactly one explicit job, even if a second job is
// expired or incomplete. Inspect receives only that record's own fields.
func ParseSingle(body, page string, now time.Time, inspect func(map[string]any) bool) (platform.Posting, bool) {
	posts, _, broken := parsePage(body, page, now, true, inspect)
	if broken || len(posts) != 1 {
		return platform.Posting{}, false
	}
	return posts[0], true
}

func parsePage(body, page string, now time.Time, requirePath bool, inspect func(map[string]any) bool) ([]platform.Posting, []string, bool) {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil, nil, true
	}
	var posts []platform.Posting
	var links []string
	broken := false
	records := 0
	explicitURL, list := false, false
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key == "href" {
					links = append(links, a.Val)
				}
			}
		}
		if n.Type == html.ElementNode && n.Data == "script" {
			ld := false
			for _, a := range n.Attr {
				if a.Key == "type" && strings.EqualFold(strings.TrimSpace(a.Val), "application/ld+json") {
					ld = true
				}
			}
			if ld {
				var text strings.Builder
				for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
					if ch.Type == html.TextNode {
						text.WriteString(ch.Data)
					}
				}
				var value any
				if err := json.Unmarshal([]byte(text.String()), &value); err != nil {
					broken = true
				} else {
					// Walk @graph/arrays and nested ItemList entries, but accept only JobPosting.
					var visit func(any, int)
					visit = func(v any, depth int) {
						if depth > 32 {
							broken = true
							return
						}
						switch v := v.(type) {
						case []any:
							for _, e := range v {
								visit(e, depth+1)
							}
						case map[string]any:
							if v["@type"] == "ItemList" || v["itemListElement"] != nil {
								list = true
							}
							if isJob(v["@type"]) {
								records++
								if inspect != nil && (records != 1 || !inspect(v)) {
									broken = true
									return
								}
								raw := str(v["url"])
								explicitURL = raw != ""
								if requirePath {
									u, err := url.Parse(raw)
									if err != nil || !strings.HasPrefix(u.Path, "/") {
										broken = true
										return
									}
								}
								p, valid, malformed := posting(v, page, now)
								broken = broken || malformed
								if valid {
									posts = append(posts, p)
								}
								return
							}
							for _, e := range v {
								switch e.(type) {
								case map[string]any, []any:
									visit(e, depth+1)
								}
							}
						}
					}
					visit(value, 0)
				}
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(doc)
	// A list may have only one remaining job. Require one complete record
	// with its own URL equal to this page, never the default URL fallback.
	if !broken && !list && records == 1 && len(posts) == 1 && explicitURL && posts[0].ApplyURL == page {
		posts[0].JobDates(doc)
	}
	return posts, links, broken
}
func isJob(v any) bool {
	if a, ok := v.([]any); ok {
		for _, t := range a {
			if isJob(t) {
				return true
			}
		}
		return false
	}
	s, _ := v.(string)
	return s == "JobPosting" || s == "https://schema.org/JobPosting" || s == "http://schema.org/JobPosting"
}
func str(v any) string            { s, _ := v.(string); return strings.TrimSpace(s) }
func object(v any) map[string]any { m, _ := v.(map[string]any); return m }
func list(v any) []any {
	if v == nil {
		return nil
	}
	if a, ok := v.([]any); ok {
		return a
	}
	return []any{v}
}
func label(v any) string {
	if s := str(v); s != "" {
		return s
	}
	return str(object(v)["name"])
}

func posting(v map[string]any, page string, now time.Time) (platform.Posting, bool, bool) {
	p := platform.Posting{Title: str(v["title"]), DescriptionHTML: str(v["description"])}
	p.PublicationFields("jsonld.", v)
	if p.Title == "" || p.DescriptionHTML == "" {
		return p, false, true
	}
	if raw := str(v["validThrough"]); raw != "" {
		expiry := platform.ParseTime(raw)
		if expiry == nil {
			return p, false, true
		}
		day := extract.IndiaDay(*expiry)
		today := extract.IndiaDay(now)
		// An open-ended placeholder or a contradiction says nothing
		// about expiry. Keep the complete listing and ignore its deadline.
		if day.After(today.AddDate(2, 0, 0)) || (p.PostedAt != nil && day.Before(extract.IndiaDay(*p.PostedAt))) {
			p.IgnoreClosing = true
		} else if day.Before(today) {
			return p, false, false
		} else {
			p.ApplyBy = &day
		}
	}
	p.DescriptionPlain = htmltext.ToText(p.DescriptionHTML)
	p.LabelledDates(p.DescriptionPlain)
	p.ApplyURL = str(v["url"])
	if p.ApplyURL == "" {
		p.ApplyURL = page
	}
	base, _ := url.Parse(page)
	u, err := base.Parse(p.ApplyURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return p, false, true
	}
	p.ApplyURL = u.String()
	// Identifier is the employer's requisition id, allowing cross-platform merge.
	p.Evidence.HiringOrganization = str(object(v["hiringOrganization"])["name"])
	id := v["identifier"]
	p.RequisitionID = str(id)
	if p.RequisitionID == "" {
		p.RequisitionID = str(object(id)["value"])
	}
	p.SourceJobID = str(v["@id"])
	if p.SourceJobID == "" {
		p.SourceJobID = p.RequisitionID
	}
	if p.SourceJobID == "" {
		sum := sha256.Sum256([]byte(p.ApplyURL))
		p.SourceJobID = hex.EncodeToString(sum[:])
	}
	var types []string
	for _, e := range list(v["employmentType"]) {
		types = append(types, strings.ReplaceAll(str(e), "_", "-"))
	}
	p.Employment = strings.Join(types, " ")
	remote := false
	for _, e := range list(v["jobLocationType"]) {
		if strings.EqualFold(str(e), "TELECOMMUTE") {
			remote = true
			p.Workplace = "remote"
		}
	}
	for _, loc := range list(v["jobLocation"]) {
		m := object(loc)
		addr := object(m["address"])
		p.Locations = append(p.Locations, platform.Location{Text: label(m["name"]), City: str(addr["addressLocality"]), Region: str(addr["addressRegion"]), Country: label(addr["addressCountry"]), Remote: &remote})
	}
	if remote {
		for _, loc := range list(v["applicantLocationRequirements"]) {
			p.Locations = append(p.Locations, platform.Location{Text: "Remote " + label(loc), Country: label(loc), Remote: &remote})
		}
	}
	return p, true, false
}
