package careerpage

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	titleYears      = regexp.MustCompile(`(?i)^(.+?)\s*:\s*(\d+\s*[-–]\s*\d+\s*(?:years?|yrs?))\.?$`)
	mailApplication = regexp.MustCompile(`(?i)\b(?:mail|send|email) (?:your )?(?:cv|resume) (?:to|at)\b`)
)

// Some templates reuse a testimonial container for vacancies. Require
// explicit job structure and a local application before removing that class.
func vacancyTemplates(root *html.Node) {
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if attr(n, "class") == "testimonial-block" && avFind(n, "career-title") != nil && avFind(n, "job-details") != nil && hasJobLink(n) {
			for i, a := range n.Attr {
				if a.Key == "class" {
					n.Attr[i].Val = "job-card"
				}
			}
		}
		return !ignored(n) && n.Data != "form"
	})
}

// Limit the heading to one self-contained opening. In particular, a duty
// bullet containing a role must not consume the next opening's metadata.
func vacancyEntry(n *html.Node, entries map[*html.Node]jobCard) {
	if entries[n].heading != nil {
		return
	}
	var h *html.Node
	switch {
	case n.Data == "details":
		h = adjacentElementStart(n)
		if h == nil || h.Data != "summary" {
			return
		}
	case avClass(n, "job-details"):
		h = avFind(n, "job-topic")
	case avClass(n, "panel") && avFind(n, "panel-body") != nil:
		h = avFind(n, "panel-title")
	default:
		h = adjacentElementStart(n)
		if h == nil || !isHeading(h) || !avClass(h, "job-title") {
			return
		}
	}
	if h == nil || filterHeading(h) {
		return
	}
	raw := visible(h)
	info := parseTitle(raw)
	if m := titleYears.FindStringSubmatch(raw); m != nil {
		info = parseTitle(m[1])
		info.exp = m[2]
	}
	if info.title == "" {
		return
	}
	text := visible(n)
	if personalCareer.MatchString(text) || nonJobPage.MatchString(text) || !apply.MatchString(text) && !mailApplication.MatchString(text) {
		return
	}
	bullets := 0
	for v := range n.Descendants() {
		if v.Type != html.ElementNode {
			continue
		}
		if v.Data == "form" || v.Data == "details" || avClass(v, "panel-title") && v != h || avClass(v, "job-topic") && v != h {
			return
		}
		if v.Data == "li" {
			bullets++
		}
	}
	if !duties.MatchString(text) && !(n.Data == "details" && bullets >= 3 && proseCue.MatchString(text)) {
		return
	}
	entries[n] = jobCard{root: n, heading: h, info: info, bounded: true, labelled: true}
}

func adjacentElementStart(n *html.Node) *html.Node {
	for v := n.FirstChild; v != nil; v = v.NextSibling {
		if v.Type == html.ElementNode {
			return v
		}
		if v.Type == html.TextNode && strings.TrimSpace(v.Data) != "" {
			return nil
		}
	}
	return nil
}
