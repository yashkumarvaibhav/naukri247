package platform

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

var (
	careerSection    = regexp.MustCompile(`(?i)^(?:(?:job|role|position) (?:summary|description|details|overview)|about (?:the |this )?(?:role|job|position)|(?:key |main )?responsibilities|(?:(?:required|preferred|technical|additional|desirable|core)(?: / [a-z]+)? )?(?:skills?|skill set|qualifications|requirements)|why join us|apply now|benefits(?: & perks)?) *[?:]?$`)
	experienceSuffix = regexp.MustCompile(`(?i) *\(\d{1,2}(?: *[-–] *\d{1,2}|\+)? years? experience\)$`)
	jobTitleClass    = regexp.MustCompile(`(?i)(?:^|[ _-])(?:job|role|position)(?:[-_]?card)?[-_]?title(?:$|[ _-])`)
	unrelatedBlock   = regexp.MustCompile(`(?i)(?:^|[ _-])(?:events?|blogs?|news|copyright|hidden|articles?|settings)(?:$|[ _-])`)
	jobBlock         = regexp.MustCompile(`(?i)(?:^|[ _-])(?:job|role|vacancy)[-_]?(?:card|row|item)(?:$|[ _-])`)
)

func sameCareerTitle(raw, title string) bool {
	raw = strings.Join(strings.Fields(raw), " ")
	if before, after, ok := strings.Cut(raw, ":"); ok && roleField.MatchString(before) {
		raw = strings.TrimSpace(after)
	}
	return title != "" && (strings.EqualFold(raw, title) || strings.EqualFold(experienceSuffix.ReplaceAllString(raw, ""), title))
}

func careerCard(n *html.Node) bool {
	class := attribute(n, "class")
	return n.Data == "article" || jobBlock.MatchString(class) && !jobTitleClass.MatchString(class)
}

func careerExcluded(n *html.Node) bool {
	return unrelatedBlock.MatchString(attribute(n, "class") + " " + attribute(n, "id"))
}

// A plain div is not a heading. An application title in the page head
// can corroborate a visible, standalone title in the main content.
func applicationTitle(n *html.Node, title string) bool {
	if attribute(n, "property") != "og:title" {
		return false
	}
	raw := attribute(n, "content")
	for _, sep := range []string{" — ", " – ", " - ", " | "} {
		if prefix, _, ok := strings.Cut(raw, sep); ok && strings.EqualFold(prefix, "Apply for "+title) {
			return true
		}
	}
	return strings.EqualFold(raw, "Apply for "+title)
}

func careerDivTitle(n *html.Node, title string, corroborated bool) bool {
	if n.Data != "div" || n.FirstChild == nil {
		return false
	}
	if jobTitleClass.MatchString(attribute(n, "class")) || attribute(n, "role") == "heading" {
		return sameCareerTitle(factText(n), title)
	}
	if corroborated && n.FirstChild == n.LastChild && n.FirstChild.Type == html.TextNode && sameCareerTitle(n.FirstChild.Data, title) {
		for a := range n.Ancestors() {
			if a.Data == "main" {
				return true
			}
		}
	}
	return false
}

// Only a declared Indian locale or Indian domain resolves ambiguous slash dates.
func indianPage(root *html.Node, addr string) bool {
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "html" {
			if lang := strings.ToLower(attribute(c, "lang")); strings.Contains(lang, "-") {
				return strings.HasSuffix(lang, "-in")
			}
		}
	}
	u, err := url.Parse(addr)
	return err == nil && strings.HasSuffix(strings.ToLower(u.Hostname()), ".in")
}

func (p *Posting) indianSlash(raw string) {
	if strings.Count(raw, "/") != 2 || slashDay(raw) != nil {
		return
	}
	if d, err := time.Parse("2/1/2006", raw); err == nil {
		p.offer("label", Publication(d), "day")
	}
}

// A late republication synchronized with a save is not a launch date.
// Creation alone cannot establish when the edited entry became public.
func CMSPublication(created, updated, published string) bool {
	c, u, d := PublicationTime(created), PublicationTime(updated), PublicationTime(published)
	return c != nil && u != nil && d != nil && !d.Before(*c) && !u.Before(*c) &&
		(d.Sub(*c) <= 24*time.Hour || d.Sub(*u).Abs() > 5*time.Minute)
}

// Reject future evidence at the career reader boundary. Storage separately
// checks the original discovery clock when reconciling prior observations.
func (p *Posting) CheckCareerDay() {
	if p.PostedAt == nil {
		return
	}
	now := time.Now()
	future := p.PostedAt.After(now)
	if p.datePrecision == "day" {
		future = civilDay(*p.PostedAt).After(civilDay(now.In(india)))
	}
	if future {
		p.PostedAt = nil
		p.DateEvidence = ""
		p.datePrecision = ""
	}
}
