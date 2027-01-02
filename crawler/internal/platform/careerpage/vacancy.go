package careerpage

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	genericInternship = regexp.MustCompile(`(?i)^(?:paid |unpaid )?internship$|\bintern here$`)
	paidPath          = regexp.MustCompile(`(?i)\bpaid (?:\d+[ -]months? )?internship\b`)
	trainingOnly      = regexp.MustCompile(`(?i)\b(?:certificate of completion.{0,50}not (?:a stipend or )?a job offer|training (?:programme?|course) only|not a job (?:offer|opening))\b`)
	titleYears        = regexp.MustCompile(`(?i)^(.+?)\s*:\s*(\d+\s*[-–]\s*\d+\s*(?:years?|yrs?))\.?$`)
	mailApplication   = regexp.MustCompile(`(?i)\b(?:mail|send|email) (?:your )?(?:cv|resume) (?:to|at)\b`)
)

// Some templates reuse a testimonial container for vacancies. Require
// explicit job structure and a local application before removing that class.
func vacancyTemplates(root *html.Node) {
	var panels, training []*html.Node
	var bodyNode *html.Node
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if n.Data == "body" {
			bodyNode = n
		}
		if n.Data == "div" && avClass(n, "navbar-padding") {
			for i, a := range n.Attr {
				if a.Key == "class" {
					n.Attr[i].Val = strings.ReplaceAll(a.Val, "navbar-padding", "")
				}
			}
		}
		// A missing closing div can place the entire accordion inside a styled
		// navbar. Recover only complete panels, never the wrapper or menu links.
		if n.Data == "div" && avClass(n, "navbar") {
			for v := range n.Descendants() {
				if v.Data != "div" || !avClass(v, "panel") || avFind(v, "panel-title") == nil {
					continue
				}
				body := avText(v, "panel-body")
				if duties.MatchString(body) && mailApplication.MatchString(body) && strings.Contains(strings.ToLower(body), "location") {
					panels = append(panels, v)
				}
			}
			return false
		}
		if n.Data == "section" && trainingOnly.MatchString(visible(n)) && avFind(n, "job-title") == nil && avFind(n, "panel-title") == nil && !strings.Contains(strings.ToLower(visible(n)), "apply now") {
			training = append(training, n)
			return false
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
	for _, n := range training {
		n.Parent.RemoveChild(n)
	}
	if bodyNode != nil {
		for _, n := range panels {
			n.Parent.RemoveChild(n)
			bodyNode.AppendChild(n)
		}
	}
}

// A collapsible vacancy may put the title, location and years together
// in the control and put all duties in the immediately following panel.
func profileEntry(h *html.Node, entries map[*html.Node]jobCard) {
	target := attr(h, "data-target")
	if !strings.HasPrefix(target, "#") || len(target) < 2 {
		return
	}
	label := avFind(h, "profile")
	if label == nil || !strings.HasPrefix(visible(label), "Profile:") {
		return
	}
	panel := adjacentElement(h.Parent, true)
	if panel == nil || attr(panel, "id") != target[1:] || ignored(panel) || entries[panel].heading != nil {
		return
	}
	info := parseTitle(strings.TrimSpace(strings.TrimPrefix(visible(label), "Profile:")))
	meta := avDescription(h)
	exp, places := cardFactsFromText(meta)
	if info.title == "" || exp == "" || len(places) != 1 || !apply.MatchString(visible(panel)) || !proseCue.MatchString(visible(panel)) || cardClosed(meta, info.title) {
		return
	}
	info.place, info.exp = places[0], exp
	entries[panel] = jobCard{root: panel, heading: label, info: info, bounded: true, labelled: true}
	entries[h] = jobCard{root: h, previewOnly: true}
}

// Limit the heading to one self-contained opening. In particular, a duty
// bullet containing a role must not consume the next opening's metadata.
func vacancyEntry(n *html.Node, entries map[*html.Node]jobCard) {
	if entries[n].heading != nil {
		return
	}
	var h *html.Node
	switch {
	case n.Data == "article" && strings.HasPrefix(attr(n, "id"), "role-") && paidPath.MatchString(visible(n)),
		avClass(n, "card-body") && vacancyBadge(n):
		for v := range n.Descendants() {
			if v.Type == html.ElementNode && isHeading(v) {
				if h != nil {
					return
				}
				h = v
			}
		}
	case n.Data == "details":
		h = adjacentElementStart(n)
		if h == nil || h.Data != "summary" {
			return
		}
		// A disclosure can put department, city and experience beside its
		// heading. Skip only the heading when collecting the rest of the card.
		var inner *html.Node
		for v := range h.Descendants() {
			if v.Type == html.ElementNode && isHeading(v) {
				if inner != nil {
					return
				}
				inner = v
			}
		}
		// Inline titles can also have a separate metadata line. Keep it in
		// the body for the same location and identity rules as unbounded cards.
		if inner == nil {
			for v := adjacentElementStart(h); v != nil; v = adjacentElementStart(v) {
				if (v.Data == "b" || v.Data == "strong" || v.Data == "span") && simple(v) {
					if next := adjacentElement(v, true); next != nil && strings.ContainsAny(visible(next), "•·|") {
						inner = v
						break
					}
				}
			}
		}
		if inner != nil && parseTitle(visible(inner)).title != "" {
			h = inner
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
	if n.Data == "article" && info.title == "" && panelTitleOK(raw) && strings.HasSuffix(strings.ToLower(raw), " development") {
		info.title = raw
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
	if n.Data == "article" && paidPath.MatchString(text) && bullets >= 2 && strings.Contains(strings.ToLower(text), "apply") {
		entries[n] = jobCard{root: n, heading: h, info: info, bounded: true, labelled: true}
		return
	}
	if !duties.MatchString(text) && !(avClass(n, "card-body") && len(text) >= 100 && hasJobLink(n)) && !(n.Data == "details" && bullets >= 3 && proseCue.MatchString(text)) {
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

func vacancyBadge(n *html.Node) bool {
	for v := range n.Descendants() {
		if v.Data == "p" && avFind(v, "badge") != nil && vacancyCount.MatchString(visible(v)) {
			return true
		}
	}
	return false
}

// Employment type, action captions and employer marketing are not roles.
// Keep the boundary so their text cannot extend the preceding job.
var vacancyCaption = regexp.MustCompile(`(?i)^(?:(?:un)?paid internship$|internship\s*\(|view role\s*:.*apply now\s*:|.{0,50}\bdevelopers choose\b|.{1,50} · internship$)`)
