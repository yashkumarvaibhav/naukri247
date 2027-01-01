package platform

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

var (
	careerSection    = regexp.MustCompile(`(?i)^(?:(?:job|role|position|quick|basic|general) (?:summary|description|details|overview|features|information)|apply for (?:this |the )?(?:job|position|role)|about (?:the |this )?(?:role|job|position)|(?:key |main )?responsibilities|(?:(?:required|preferred|technical|additional|desirable|core)(?: / [a-z]+)? )?(?:skills?|skill set|qualifications|requirements)|why join us|apply now|benefits(?: & perks)?) *[?:]?$`)
	experienceSuffix = regexp.MustCompile(`(?i)(?: *\(\d{1,2}(?: *[-–] *\d{1,2}|\+)? years? (?:experience|exp\.?)\)| +[-–—] +\d{1,2}\+? years?)$`)
	jobTitleClass    = regexp.MustCompile(`(?i)(?:^|[ _-])(?:job|role|position)(?:[-_]?card)?[-_]?title(?:$|[ _-])`)
	unrelatedBlock   = regexp.MustCompile(`(?i)(?:^| )(?:events?|blogs?|news|copyright|hidden|settings|(?:news|blog|event)[_-](?:posts?|list|feed|cards?|section|items?|dates?|archive))(?:$| )`)
	jobBlock         = regexp.MustCompile(`(?i)(?:^|[ _-])(?:job|role|vacancy)[-_]?(?:card|row|item)(?:$|[ _-])`)
)

func sameCareerTitle(raw, title string) bool {
	raw = strings.Join(strings.Fields(raw), " ")
	if before, after, ok := strings.Cut(raw, ":"); ok && roleField.MatchString(before) {
		raw = strings.TrimSpace(after)
	}
	if title == "" {
		return false
	}
	if strings.EqualFold(raw, title) || strings.EqualFold(experienceSuffix.ReplaceAllString(raw, ""), title) {
		return true
	}
	// Some subheadings abbreviate a two-part specialization after a dash.
	full, short := schemaTitle(title), schemaTitle(raw)
	stem, parts, ok := strings.Cut(full, "-")
	left, right, pair := strings.Cut(parts, " & ")
	return ok && pair && left != "" && right != "" && short == stem+"-"+left[:1]+"&"+right[:1]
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

// IndianCareerPage authorizes day-first numeric dates for a declared Indian locale or domain.
func IndianCareerPage(root *html.Node, addr string) bool {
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

func (p *Posting) indianNumeric(raw string) {
	if numericDay.MatchString(raw) {
		raw = strings.ReplaceAll(raw, "-", "/")
	}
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

// React streams a pending section into a hidden container before instructing
// the client to insert it. Accept only an exact numbered replacement pair.
var streamReplacement = regexp.MustCompile(`\$RC\("B:([a-f0-9]+)","(S:[a-f0-9]+)"\)`)

func careerReplacements(root *html.Node) map[string]bool {
	var ids map[string]bool
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data != "script" || n.FirstChild == nil || !strings.Contains(n.FirstChild.Data, "$RC(") {
			continue
		}
		for _, m := range streamReplacement.FindAllStringSubmatch(n.FirstChild.Data, -1) {
			if m[2] == "S:"+m[1] {
				if ids == nil {
					ids = make(map[string]bool)
				}
				ids[m[2]] = true
			}
		}
	}
	return ids
}

func careerHeading(n *html.Node) bool {
	return n.Type == html.ElementNode && len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6'
}

// In a flat list the next peer heading ends the section. Never carry a
// label through that boundary or into a nested job container.
func (p jobState) siblingSection(parent *html.Node) (Posting, bool) {
	var dates Posting
	dates.ScopedDates = true
	var start *html.Node
	peer := false
	for n := parent.FirstChild; n != nil; n = n.NextSibling {
		if !careerHeading(n) || hiddenFact(n) || careerExcluded(n) || nonPostingElement(n) {
			continue
		}
		title := dateText(n)
		if sameCareerTitle(title, p.Title) {
			if start != nil {
				return Posting{}, false
			}
			start = n
		} else if roleHeading.MatchString(title) {
			peer = true
		}
	}
	if start == nil || !peer {
		return Posting{}, false
	}
	for n := start.NextSibling; n != nil; n = n.NextSibling {
		if n.Type != html.ElementNode {
			continue
		}
		if careerHeading(n) && !labelOnly.MatchString(factText(n)) || careerCard(n) || otherJobBlock(n, p.Title, true) || jobTitleClass.MatchString(attribute(n, "class")) {
			break
		}
		if careerExcluded(n) || hiddenFact(n) || nonPostingElement(n) {
			continue
		}
		dates.publicationFact(n, &dates, true, p.indian, p.gaps)
	}
	return dates, true
}

var inlineRole = regexp.MustCompile(`(?i)^job title *: *(.+)$`)

// A short publication paragraph followed immediately by an explicit job
// title can bind a disclosure even when its collapsed caption is abbreviated.
func (p jobState) precedingFact(n *html.Node) (Posting, bool) {
	if n.Data != "p" {
		return Posting{}, false
	}
	m := inlineRole.FindStringSubmatch(factText(n))
	if m == nil || !strings.EqualFold(m[1], p.Title) {
		return Posting{}, false
	}
	prev := factSibling(n, false)
	if prev == nil || prev.Data != "p" || hiddenFact(prev) || nonPostingElement(prev) || careerExcluded(prev) {
		return Posting{}, false
	}
	v := labelledValue.FindStringSubmatch(factText(prev))
	if v == nil {
		return Posting{}, false
	}
	var dates Posting
	dates.offer("label", lineDay(v[2]), "day")
	return dates, dates.PostedAt != nil
}
