package careerpage

import (
	"bytes"
	"regexp"

	"golang.org/x/net/html"
)

var (
	storyRegion    = regexp.MustCompile(`(?i)(?:^|[ _-])(?:employee|career|staff|team[-_ ]?member)[-_ ]*(?:career[-_ ]*)?(?:stor(?:y|ies)|spotlights?|journeys?|testimonials?)(?:[ _-]|$)`)
	storyHeading   = regexp.MustCompile(`(?i)^(?:our )?(?:employee|career|staff|team member) (?:career )?(?:stor(?:y|ies)|spotlights?|journeys?|testimonials?)[:!]?$`)
	storyAction    = regexp.MustCompile(`(?i)^(?:read|watch|discover|explore) (?:my|her|his|their|the|our) (?:full |career |employee )*(?:story|journey)\b`)
	personalCareer = regexp.MustCompile(`(?i)\b(?:my (?:career )?journey (?:at|with|here|began|started)|my first (?:role|job) (?:here|at|with)|i (?:joined|started (?:here|as|my career)|began my career)|i(?: have|[’']ve) been (?:with|working (?:at|for|here))|since i joined)\b`)
	vacancyText    = regexp.MustCompile(`(?i)^(?:(?:key |job )?(?:responsibilities|requirements|qualifications|job description)\b|what you(?:['’]ll| will) (?:do|bring)|you will|we(?:['’]re| are) (?:hiring|looking for)|(?:open|current|available) (?:positions|roles|openings|jobs)\b)`)
)

// Remove editorial blocks before card discovery, grouping, date extraction and
// detail fingerprints. A story can have the same heading and city as a job.
// Merely ignoring its link would still let it borrow the page's Apply button.
func parseCareerHTML(body []byte) (*html.Node, error) {
	root, err := html.Parse(bytes.NewReader(body))
	if err == nil {
		stripStories(root)
	}
	return root, err
}

type storySignals struct {
	label, personal, vacancy, action, detail, removed bool
	roles                                             int
}

// Carry a caption or first-person account only to its enclosing card. Never
// discard a shared container with independent hiring evidence or the page
// itself. A mention in the work (e.g. building a stories portal) is not a label.
func stripStories(n *html.Node) storySignals {
	var s storySignals
	if ignored(n) {
		return s
	}
	if n.Type == html.TextNode {
		s.personal = personalCareer.MatchString(n.Data)
		line := clean(n.Data)
		s.label = storyHeading.MatchString(line)
		s.vacancy = vacancyText.MatchString(line)
		return s
	}
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		c := stripStories(child)
		s.label = s.label || c.label
		s.personal = s.personal || c.personal
		s.roles += c.roles
		s.removed = s.removed || c.removed
		s.vacancy = s.vacancy || c.vacancy
		s.action = s.action || c.action
		s.detail = s.detail || c.detail
		child = next
	}
	if s.personal && s.roles > 0 && (n.Data == "body" || n.Data == "main" || s.roles > 1) {
		stripSiblingStories(n)
	}
	if n.Type != html.ElementNode || n.Data == "html" || n.Data == "body" || n.Data == "main" {
		return s
	}
	if isHeading(n) || n.Data == "summary" || n.Data == "a" || n.Data == "button" || n.Data == "strong" {
		label := visible(n)
		s.label = s.label || storyHeading.MatchString(label) || storyAction.MatchString(label)
		if s.roles == 0 && role.MatchString(label) {
			s.roles++
		}
		s.action = s.action || applyButton.MatchString(label)
		if n.Data == "a" && attr(n, "href") != "" && (detailButton.MatchString(label) || pageDetailButton.MatchString(label) || s.roles > 0) {
			s.detail = true
		}
	}
	marked := storyRegion.MatchString(attr(n, "class")) || storyRegion.MatchString(attr(n, "id")) || storyHeading.MatchString(attr(n, "aria-label"))
	// A nested story card may already have been removed. Drop its section
	// caption too, so it cannot extend the preceding inline description.
	caption := s.label && (s.removed || s.roles > 1)
	if !s.vacancy && (marked || !s.action && (caption || s.roles == 1 && (s.label || s.personal))) {
		n.Parent.RemoveChild(n)
		return storySignals{removed: true}
	}
	// A linked card that survived its own local checks is independent of
	// a story caption or navigation link elsewhere in the parent. Wait until
	// here because a personal account can itself have a Read more link.
	if s.roles == 1 && s.detail && (n.Data == "article" || n.Data == "li" || n.Data == "div") {
		s.action = true
	}
	if n.Data == "article" || n.Data == "section" || n.Data == "li" {
		s.personal, s.label = false, false
	}
	return s
}

// Some pages put several title and paragraph runs in one container. Inspect
// only the siblings owned by a role heading. Stop at the next card, heading
// or navigation control and leave any section with its own job evidence.
func stripSiblingStories(parent *html.Node) {
	for h := parent.FirstChild; h != nil; {
		next := h.NextSibling
		if h.Type != html.ElementNode || !isHeading(h) || !role.MatchString(visible(h)) {
			h = next
			continue
		}
		var last *html.Node
		for n := next; n != nil; n = n.NextSibling {
			if n.Type == html.ElementNode && n.Data != "p" && n.Data != "blockquote" && n.Data != "span" && n.Data != "br" {
				if (n.Data == "a" || n.Data == "button") && storyAction.MatchString(visible(n)) {
					last = n
				} else if n.Data == "button" || n.Data == "a" || n.Data == "form" || isHeading(n) && duties.MatchString(visible(n)) {
					last = nil
				}
				break
			}
			line := visible(n)
			if vacancyText.MatchString(line) || apply.MatchString(line) || totals.MatchString(line) {
				last = nil
				break
			}
			if personalCareer.MatchString(line) {
				last = n
			}
		}
		if last == nil {
			h = next
			continue
		}
		next = last.NextSibling
		for h != next {
			after := h.NextSibling
			parent.RemoveChild(h)
			h = after
		}
	}
}
