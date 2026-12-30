package careerpage

import (
	"bytes"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	storyRegion    = regexp.MustCompile(`(?i)(?:^|[ _-])(?:employee|career|staff|team[-_ ]?member)[-_ ]*(?:career[-_ ]*)?(?:stor(?:y|ies)|spotlights?|journeys?|testimonials?)(?:[ _-]|$)`)
	storyHeading   = regexp.MustCompile(`(?i)^(?:our )?(?:employee|career|staff|people|team(?: member)?) (?:career )?(?:stor(?:y|ies)|spotlights?|journeys?|testimonials?|voices)[:!]?$|^hear from our (?:team|people|employees|staff|engineers|developers)[:!]?$`)
	storyAction    = regexp.MustCompile(`(?i)^(?:read|watch|discover|explore) (?:my|her|his|their|the|our) (?:full |career |employee )*(?:story|journey)\b`)
	personalCareer = regexp.MustCompile(`(?i)\b(?:my (?:career )?journey (?:at|with|here|began|started)|my career (?:started|began)|my first (?:role|job) (?:here|at|with)|my time (?:at|with|here)|i (?:(?:first )?joined|(?:first )?started (?:here|as|out|in|with|my career)|(?:first )?began (?:here|as|in|with|my career)|came (?:here|in|on) as|was hired as|(?:grew|moved|transitioned|progressed|advanced|rose) (?:from|into))|i(?: have|[’']ve) (?:been (?:with|working (?:at|for|here))|grown (?:from|into|here|at|with)|spent (?:my |the )?(?:\d+|one|two|three|four|five|six|seven|eight|nine|ten|several|many|a few) years? (?:at|with|here))|(?:starting|beginning) (?:out )?(?:as|in) (?:an? |the )?[a-z][a-z -]{1,35},?\s+i\b|since (?:i joined|joining|i started|starting here)|still remember my first day)\b`)
	vacancyText    = regexp.MustCompile(`(?i)^(?:(?:key |job )?(?:responsibilities|requirements|qualifications|job description)\b|what you(?:['’]ll| will) (?:do|bring)|you will|we(?:['’]re| are) (?:hiring|looking for)|(?:open|current|available) (?:positions|roles|openings|jobs)\b)`)
	storyDateLine  = regexp.MustCompile(`(?i)^(?:posted|published|updated|date)(?: on)?\s*[:–—-]`)
)

// Remove editorial blocks before card discovery, grouping, date extraction and
// detail fingerprints. A story can have the same heading and city as a job.
// Merely ignoring its link would still let it borrow the page's Apply button.
func parseCareerHTML(body []byte) (*html.Node, error) {
	root, err := html.Parse(bytes.NewReader(preserveNestedForms(body)))
	if err == nil {
		containers := prepareForms(root)
		stripUI(root)
		for _, f := range containers {
			stripFields(f)
		}
		collapseForms(root)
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
	if s.personal && (n.Data == "body" || n.Data == "main" || n.Data == "section" || n.Data == "div" || n.Data == "ul" || n.Data == "ol" || s.roles > 1) {
		stripSiblingStories(n)
	}
	if n.Type != html.ElementNode || n.Data == "html" || n.Data == "body" || n.Data == "main" {
		return s
	}
	if isHeading(n) || n.Data == "summary" || n.Data == "a" || n.Data == "button" || n.Data == "strong" || n.Data == "b" || n.Data == "cite" || n.Data == "figcaption" || n.Data == "p" || n.Data == "span" {
		label := visible(n)
		if isHeading(n) || n.Data == "summary" || n.Data == "a" || n.Data == "button" || n.Data == "strong" {
			s.label = s.label || storyHeading.MatchString(label) || storyAction.MatchString(label)
			s.action = s.action || applyButton.MatchString(label)
			if n.Data == "a" && attr(n, "href") != "" && (detailButton.MatchString(label) || pageDetailButton.MatchString(label) || role.MatchString(label)) {
				s.detail = true
			}
		}
		if s.roles == 0 && storyRoleLabel(n, label) {
			s.roles++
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

func storyRoleLabel(n *html.Node, label string) bool {
	if label == "" || len(strings.Fields(label)) > 12 || vacancyText.MatchString(label) || personalCareer.MatchString(label) {
		return false
	}
	if isHeading(n) || n.Data == "summary" || n.Data == "a" || n.Data == "button" || n.Data == "strong" || n.Data == "b" {
		return role.MatchString(label)
	}
	if n.Data == "figcaption" || n.Data == "cite" {
		return role.MatchString(label)
	}
	if (n.Data == "p" || n.Data == "span") && simple(n) {
		if parseTitle(label).title != "" {
			return true
		}
		for _, part := range strings.FieldsFunc(label, func(r rune) bool { return r == '·' || r == '|' || r == '–' || r == '—' }) {
			if parseTitle(part).title != "" {
				return true
			}
		}
	}
	return false
}

func isBlankTextNode(n *html.Node) bool {
	return n.Type == html.TextNode && strings.TrimSpace(n.Data) == ""
}

func nextSignificant(n *html.Node) *html.Node {
	for n != nil && isBlankTextNode(n) {
		n = n.NextSibling
	}
	return n
}

func isCardBoundary(n *html.Node) bool {
	return n.Type == html.ElementNode && (n.Data == "article" || n.Data == "section" || n.Data == "li" || n.Data == "form" || n.Data == "table")
}

func hasJobLink(n *html.Node) bool {
	found := false
	walk(n, func(v *html.Node) bool {
		if found || v.Type != html.ElementNode {
			return !found
		}
		if v.Data == "a" && attr(v, "href") != "" {
			label := visible(v)
			if !storyAction.MatchString(label) && (detailButton.MatchString(label) || pageDetailButton.MatchString(label) || applyButton.MatchString(label)) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func isStoryMeta(n *html.Node, line string) bool {
	if n.Type == html.ElementNode && (n.Data == "a" || n.Data == "button") {
		return storyAction.MatchString(line)
	}
	if vacancyText.MatchString(line) || apply.MatchString(line) || totals.MatchString(line) || hasJobLink(n) {
		return false
	}
	return detailPlace.MatchString(line) || isPurePlace(line) || storyDateLine.MatchString(line)
}

func isStoryQuoteStart(n *html.Node) bool {
	if n.Type != html.ElementNode || isCardBoundary(n) || isHeading(n) || n.Data == "a" || n.Data == "button" {
		return false
	}
	switch n.Data {
	case "blockquote", "p", "figure", "span", "div":
	default:
		return false
	}
	line := visible(n)
	return personalCareer.MatchString(line) && !vacancyText.MatchString(line) && !apply.MatchString(line) && !totals.MatchString(line) && !hasJobLink(n)
}

func isShortNameOrMeta(n *html.Node, line string) bool {
	if n.Type != html.ElementNode || isCardBoundary(n) || n.Data == "a" || n.Data == "button" {
		return false
	}
	switch n.Data {
	case "p", "span", "strong", "b", "cite", "figcaption", "div", "h3", "h4", "h5", "h6":
	default:
		return false
	}
	return line != "" && len(strings.Fields(line)) <= 8 && !vacancyText.MatchString(line) && !apply.MatchString(line) && !totals.MatchString(line) && !personalCareer.MatchString(line) && !hasJobLink(n)
}

// Protect a real opening whose heading immediately follows a quotation.
func rolePrecedesOpening(roleNode *html.Node) bool {
	meta := 0
	for n := nextSignificant(roleNode.NextSibling); n != nil; n = nextSignificant(n.NextSibling) {
		if n.Type != html.ElementNode {
			continue
		}
		if isCardBoundary(n) || isHeading(n) || isStoryQuoteStart(n) {
			return false
		}
		line := visible(n)
		if (n.Data == "a" || n.Data == "button") && storyAction.MatchString(line) {
			return false
		}
		if vacancyText.MatchString(line) || apply.MatchString(line) || totals.MatchString(line) || hasJobLink(n) {
			return true
		}
		if meta < 4 && (isStoryMeta(n, line) || experienceCue.MatchString(line) || jobTypeCue.MatchString(line)) {
			meta++
			continue
		}
		return false
	}
	return false
}

func removeNodeRange(parent, first, last *html.Node) *html.Node {
	after := last.NextSibling
	for cur := first; cur != after; {
		next := cur.NextSibling
		parent.RemoveChild(cur)
		cur = next
	}
	return after
}

// Some pages put several title and paragraph runs in one container, either
// heading-first or quotation-first. Inspect only the siblings owned by one
// person, stopping at any card boundary, heading or real opening evidence.
func stripSiblingStories(parent *html.Node) {
	for cur := parent.FirstChild; cur != nil; {
		if cur.Type != html.ElementNode {
			cur = cur.NextSibling
			continue
		}
		// Quote-first layout: quote, optional short name, role label, and
		// optional trailing story metadata or story link.
		if isStoryQuoteStart(cur) {
			var roleNode *html.Node
			skipped := 0
			for n := nextSignificant(cur.NextSibling); n != nil; n = nextSignificant(n.NextSibling) {
				if n.Type != html.ElementNode {
					continue
				}
				if isCardBoundary(n) || isStoryQuoteStart(n) {
					break
				}
				line := visible(n)
				if storyRoleLabel(n, line) && !vacancyText.MatchString(line) && !apply.MatchString(line) && !totals.MatchString(line) && !hasJobLink(n) {
					roleNode = n
					break
				}
				if skipped < 2 && isShortNameOrMeta(n, line) {
					skipped++
					continue
				}
				break
			}
			if roleNode != nil && !rolePrecedesOpening(roleNode) {
				last := roleNode
				for n := nextSignificant(roleNode.NextSibling); n != nil; n = nextSignificant(n.NextSibling) {
					if n.Type != html.ElementNode || isCardBoundary(n) || isHeading(n) || isStoryQuoteStart(n) {
						break
					}
					line := visible(n)
					if isStoryMeta(n, line) {
						last = n
						if (n.Data == "a" || n.Data == "button") && storyAction.MatchString(line) {
							break
						}
						continue
					}
					break
				}
				cur = removeNodeRange(parent, cur, last)
				continue
			}
		}
		// Heading-first layout.
		if !isHeading(cur) || !role.MatchString(visible(cur)) {
			cur = cur.NextSibling
			continue
		}
		var last *html.Node
		for n := cur.NextSibling; n != nil; n = n.NextSibling {
			if isBlankTextNode(n) {
				continue
			}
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
			cur = cur.NextSibling
			continue
		}
		cur = removeNodeRange(parent, cur, last)
	}
}
