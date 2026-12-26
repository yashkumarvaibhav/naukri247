package platform

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"golang.org/x/net/html"
)

func attribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func dateText(n *html.Node) string {
	var words []string
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			words = append(words, d.Data)
		}
	}
	return strings.Join(strings.Fields(strings.Join(words, " ")), " ")
}

var dateClass = regexp.MustCompile(`(?i)(?:^|[ _-])(?:date[-_]?posted|post(?:ed|ing)?[-_]?date|published[-_]?on|posted[-_]?on|posted|published)(?:$|[ _-])`)
var isoDay = regexp.MustCompile(`^\d{4}-\d\d-\d\d$`)
var metaBlock = regexp.MustCompile(`(?i)(?:meta|job[-_ ]?(?:info|details|header|data)|posting[-_ ]?info)`)

// PublicationNode examines just this element. Its caller owns the section
// boundary. A bare time can equally well mean a deadline.
func (p *Posting) PublicationNode(n *html.Node) {
	if n.Type != html.ElementNode {
		return
	}
	for _, key := range []string{"data-date-posted", "data-posted-on", "data-published-at", "data-posted-at", "data-portal-published-at", "data-published-on", "data-posting-date"} {
		if v := attribute(n, key); v != "" {
			p.OfferDate(key, v)
		}
	}
	for _, key := range []string{"itemprop", "name", "property"} {
		switch strings.ToLower(attribute(n, key)) {
		case "dateposted", "job:date_posted", "job:posted_time", "job:published_time", "posting_date", "date_posted", "jobpostingdate", "datepublished", "article:published_time", "published_time":
			v := attribute(n, "content")
			if v == "" {
				v = attribute(n, "datetime")
			}
			if v == "" {
				v = dateText(n)
			}
			p.OfferDate(key+"."+attribute(n, key), v)
		}
	}
	if dateClass.MatchString(attribute(n, "class")) || n.Data == "time" && n.Parent != nil && dateClass.MatchString(attribute(n.Parent, "class")) {
		v := attribute(n, "datetime")
		if v == "" {
			v = dateText(n)
		}
		p.OfferDate("posted.element", v)
	}
	if n.Data == "time" && n.PrevSibling != nil {
		label := n.PrevSibling.Data
		if n.PrevSibling.Type == html.ElementNode {
			label = dateText(n.PrevSibling)
		}
		p.LabelledDates(label + " " + attribute(n, "datetime"))
	}
	if n.FirstChild != nil && n.FirstChild == n.LastChild && n.FirstChild.Type == html.TextNode {
		p.LabelledDates(n.FirstChild.Data)
	}
}

// HeadingDate accepts an unlabelled ISO day only immediately below the
// identified heading, inside the job metadata, before the description.
func (p *Posting) HeadingDate(h *html.Node) {
	for n := h.NextSibling; n != nil; n = n.NextSibling {
		if n.Type == html.CommentNode || n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" {
			continue
		}
		if n.Type != html.ElementNode {
			return
		}
		if !metaBlock.MatchString(attribute(n, "class") + " " + attribute(h.Parent, "class")) {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.TextNode && strings.TrimSpace(c.Data) == "" {
				continue
			}
			v := strings.TrimSpace(c.Data)
			if c.Type == html.ElementNode {
				v = dateText(c)
			}
			if isoDay.MatchString(v) {
				p.OfferDate("heading.iso", v)
			}
			return
		}
		return
	}
}

func (p *Posting) stateDate(v any, depth int) {
	if depth > 18 {
		return
	}
	switch x := v.(type) {
	case []any:
		for _, item := range x {
			p.stateDate(item, depth+1)
		}
	case map[string]any:
		val := func(keys ...string) string {
			for _, key := range keys {
				switch s := x[key].(type) {
				case string:
					if s != "" {
						return strings.TrimSpace(s)
					}
				case json.Number:
					return s.String()
				}
			}
			return ""
		}
		typ := val("@type")
		title := val("jobTitle", "title", "postingTitle", "Posting_Title")
		id := val("jobId", "jobID", "id", "requisitionId", "reqId")
		addr := val("url", "jobUrl", "applyUrl")
		matchURL := false
		if base, err := url.Parse(p.ApplyURL); err == nil && addr != "" {
			if u, err := base.Parse(addr); err == nil {
				matchURL = normalize.ApplyURL(u.String()) == normalize.ApplyURL(p.ApplyURL)
			}
		}
		matchID := id != "" && (id == p.SourceJobID || id == p.RequisitionID)
		if (typ == "" || typ == "JobPosting" || typ == "https://schema.org/JobPosting") && (title == "" || strings.EqualFold(title, p.Title)) &&
			(matchID || matchURL && id == "" || title != "" && addr == "" && id == "" && (typ == "JobPosting" || val("jobTitle") != "")) {
			p.OfferDate("original.state", val("firstPublishedAt", "first_published", "originalPostingDate"))
			for _, key := range []string{"datePosted", "publishedAt", "publishedOn", "postedAt", "postedOn", "postingDate", "postedDate", "datePublished"} {
				p.OfferDate("state."+key, val(key))
			}
		}
		for key, child := range x {
			switch strings.ToLower(key) {
			case "relatedjobs", "recommendedjobs", "similarjobs", "recommendations", "related", "articles", "footer":
				continue
			}
			p.stateDate(child, depth+1)
		}
	}
}

// JobDates is for one verified job container, never the whole board.
func (p *Posting) JobDates(root *html.Node) {
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "nav", "footer", "aside", "template", "style", "noscript", "address":
				return
			case "script":
				if n.FirstChild != nil {
					raw := strings.TrimSpace(n.FirstChild.Data)
					if _, tail, ok := strings.Cut(raw, "="); ok && strings.HasPrefix(raw, "window.") {
						raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(tail), ";"))
					}
					if strings.HasPrefix(raw, "{") || strings.HasPrefix(raw, "[") {
						var v any
						d := json.NewDecoder(strings.NewReader(raw))
						d.UseNumber()
						if d.Decode(&v) == nil {
							p.stateDate(v, 0)
						}
					}
				}
				return
			case "h1", "h2", "h3":
				if strings.EqualFold(dateText(n), p.Title) {
					p.HeadingDate(n)
				}
			}
			p.PublicationNode(n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			visit(c)
		}
	}
	visit(root)
}

func (p *Posting) DetailDates(body []byte) {
	if doc, err := html.Parse(bytes.NewReader(body)); err == nil {
		p.JobDates(doc)
	}
}
