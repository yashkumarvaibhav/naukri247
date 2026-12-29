package careerpage

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	documentPath  = regexp.MustCompile(`(?i)\.(pdf|docx?)$`)
	accordionItem = regexp.MustCompile(`(?i)(?:^|[ _-])accordion[-_ ]+(?:item|entry)(?:[ _-]|$)`)
	bracketCount  = regexp.MustCompile(`(?i)^(?:(?:zero|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|years?|yrs?\.?|months?|mos\.?|\d+)[ -]*)+[\[(]`)
)

// The containing item owns the entire body, including facts before its
// title. Only the header supplies a job title. Subheadings in the content
// are part of that job, even when they repeat a role.
func accordionCard(item *html.Node, cards map[*html.Node]jobCard) jobCard {
	header := item.FirstChild
	for header != nil && header.Type != html.ElementNode {
		header = header.NextSibling
	}
	if header == nil || header.NextSibling == nil {
		return jobCard{}
	}
	var found jobCard
	ambiguous := false
	walk(header, func(n *html.Node) bool {
		if ignored(n) || filterControl(n) || ambiguous {
			return false
		}
		if n.Type != html.ElementNode || !heading.MatchString(n.Data) || !simple(n) {
			return true
		}
		value := visible(n)
		c := cards[n]
		if c.heading == nil {
			info := parseTitle(value)
			if info.title == "" && isHeading(n) && shortWithFacts(n, value, header) {
				info.title = value
			}
			if info.title == "" || filterHeading(n) || bracketCount.MatchString(info.title) {
				return false
			}
			c = jobCard{heading: n, info: info}
		}
		if found.heading != nil && cardTitleKey(found.info.title) != cardTitleKey(c.info.title) {
			ambiguous = true
		}
		if found.heading == nil || c.link != "" {
			found = c
		}
		return false
	})
	if ambiguous || found.heading == nil {
		return jobCard{}
	}
	found.root = item
	found.bounded = true
	return found
}

func shortWithFacts(n *html.Node, value string, root *html.Node) bool {
	if !possibleShortTitle(n.Data, value, true) || genericHeading.MatchString(value) || duties.MatchString(value) || hasKnownPlace(value) {
		return false
	}
	rest := strings.Replace(visible(root), value, "", 1)
	return detailYears.MatchString(rest) && hasKnownPlace(rest)
}

// Only inspect cells at the heading's own level. A neighbouring card
// cannot supply evidence for an otherwise ambiguous technology label.
func inlineShort(n *html.Node, value string) bool {
	if !isHeading(n) || !possibleShortTitle(n.Data, value, true) || genericHeading.MatchString(value) || duties.MatchString(value) || filterHeading(n) {
		return false
	}
	years, place := false, false
	for v := n.NextSibling; v != nil; v = v.NextSibling {
		if v.Type != html.ElementNode {
			if v.Type == html.TextNode && strings.TrimSpace(v.Data) != "" {
				break
			}
			continue
		}
		if isHeading(v) || !simple(v) {
			break
		}
		line := visible(v)
		switch {
		case trailingExpParen.MatchString(line) || labelledYears.MatchString(line):
			years = true
		case isPurePlace(line) || detailPlace.MatchString(line) && hasKnownPlace(line):
			place = true
		default:
			return false
		}
		if years && place {
			return true
		}
	}
	return false
}
