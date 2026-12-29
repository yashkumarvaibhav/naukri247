package careerpage

import (
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

var (
	relatedPanel     = regexp.MustCompile(`(?i)\b(?:similar|related|recommended|recent|other|more|latest|suggested)[ _-]+(?:jobs?|(?:job[ _-]+)?openings?|roles?|positions?|vacancies|opportunities)\b`)
	genericHeading   = regexp.MustCompile(`(?i)^(?:(?:job|career|vacancy|opening|position|role)s?(?: (?:details?|description|opportunities|openings?|listing))?|we(?:'re| are) hiring|join us|apply(?: now)?)[:! ]*$`)
	editorialHeading = regexp.MustCompile(`(?i)^(?:architect|lead|design|drive|deliver|shape|support) (?:the|our|your|a|an)\b`)
	servicePitch     = regexp.MustCompile(`(?i)\b(?:hire (?:our|dedicated|offshore|a team of)|get (?:a |your )?free quote|request (?:a )?quote|our (?:development )?services include|this (?:job|position|opening) (?:has expired|is (?:closed|no longer available)))\b`)
	extraDuties      = regexp.MustCompile(`(?i)\b(?:what you(?:['’]ll| will) (?:actually )?(?:do|build|bring|need)|who you are|must[- ]haves?|job role|role overview|position summary|desired candidate profile|what we expect|what you['’]ve accomplished|your impact|what we['’]re looking for)\b`)
	proseCue         = regexp.MustCompile(`(?i)\b(?:you(?:r|['’]ll)?|candidates?|this role|responsible for|experience (?:in|with)|design|build|develop|maintain|manage|deliver|implement|support|collaborate|create|operate|analyze|test|work with)\b`)
	docSeparator     = regexp.MustCompile(`\s*(?:[|»›]|\s[-–—]\s)\s*`)
)

func isHeading(n *html.Node) bool {
	return len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6'
}

// A nested section header can be several wrappers away from its related
// cards. Remove the recommendation region before looking for competing roles.
func stripRelated(root *html.Node) {
	var panels []*html.Node
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if ignored(n) {
			return false
		}
		if relatedPanel.MatchString(attr(n, "class") + " " + attr(n, "id")) {
			panels = append(panels, n)
			return false
		}
		if isHeading(n) && relatedPanel.MatchString(visible(n)) {
			panel := n
			for parent := n.Parent; parent != nil && parent.Data != "body" && parent.Data != "main" && parent.Data != "article"; parent = parent.Parent {
				if parent.Data == "section" {
					panel = parent
					break
				}
			}
			panels = append(panels, panel)
			return false
		}
		return true
	})
	for _, panel := range panels {
		if panel.Parent != nil {
			panel.Parent.RemoveChild(panel)
		}
	}
}

type cardEvidence struct {
	info    titleInfo
	primary bool
	heading string
}

func breadcrumb(n *html.Node) bool {
	return strings.Contains(strings.ToLower(attr(n, "class")+" "+attr(n, "id")+" "+attr(n, "aria-label")), "breadcrumb")
}

// The document title and the current breadcrumb are hidden from the plain
// description. They can be the only text distinguishing two job pages.
// Hash what the employer returned, never the requested title or address.
func responseFingerprint(root *html.Node) string {
	parts := []string{visible(root)}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "title" {
			parts = append(parts, visible(n))
		}
		if breadcrumb(n) {
			parts = append(parts, currentCrumb(n))
		}
	}
	return digest(parts...)
}

func currentCrumb(n *html.Node) string {
	var last string
	for item := range n.Descendants() {
		if item.Type == html.TextNode && clean(item.Data) != "" {
			last = clean(item.Data)
		}
	}
	return last
}

// Only a whole title in a title-bearing element can prove a card. Prose,
// the URL slug and links to other jobs cannot supply missing title words.
func cardHeading(root *html.Node, title string) (cardEvidence, bool) {
	var evidence cardEvidence
	key := cardTitleKey(title)
	valid := true
	match := func(text string) bool {
		info := parseTitle(text)
		if cardTitleKey(text) == key {
			info.title = title
		}
		if info.title == "" || cardTitleKey(info.title) != key {
			return false
		}
		if evidence.info.title == "" || info.exp != "" || info.place != "" {
			evidence.info = info
		}
		return true
	}
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if n.Data == "head" {
			return true
		}
		if n.Data == "title" {
			raw := visible(n)
			if !match(raw) {
				for _, part := range docSeparator.Split(raw, -1) {
					if match(part) {
						break
					}
				}
			}
			return false
		}
		class := strings.ToLower(attr(n, "class") + " " + attr(n, "id") + " " + attr(n, "aria-label"))
		if breadcrumb(n) {
			match(currentCrumb(n))
			return false
		}
		if ignored(n) {
			return false
		}
		if isHeading(n) {
			value := visible(n)
			if match(value) {
				if !evidence.primary && cardTitleKey(value) == key {
					evidence.heading = value
				}
				evidence.primary = evidence.primary || n.Data == "h1"
			} else if value != "" && !genericHeading.MatchString(value) && !editorialHeading.MatchString(value) && !extraDuties.MatchString(value) && !duties.MatchString(value) && (n.Data == "h1" || parseTitle(value).title != "") {
				valid = false
			}
			return false
		}
		if n.Data == "strong" || n.Data == "b" || strings.Contains(class, "title") || strings.Contains(class, "role") {
			if simple(n) {
				match(visible(n))
			}
		}
		return true
	})
	return evidence, valid
}

// A blank label or a row of metadata above a form is not a description.
// Unlabelled work needs a matching primary heading and substantive prose.
func (e cardEvidence) duties(text string) bool {
	text = dutyText(text)
	if actionDuties(text) {
		return true
	}
	if loc := extraDuties.FindStringIndex(text); loc != nil && dutyContent(text[loc[1]:]) {
		return true
	}
	if !e.primary {
		return false
	}
	for line := range strings.SplitSeq(text, "\n") {
		line = clean(line)
		if len(strings.Fields(line)) >= 12 && proseCue.MatchString(line) && !apply.MatchString(line) {
			return true
		}
	}
	return false
}

var (
	detailYears     = regexp.MustCompile(`(?i)\b` + expRangePat + `\s*(?:years?|yrs?\.?|months?)\b`)
	labelledYears   = regexp.MustCompile(`(?i)^(?:total |work |relevant |required )?(?:experience|exp\.?)\s*[:–—-]?\s*(` + expRangePat + `)(?:\s*(?:years?|yrs?\.?|months?))?$`)
	detailPlace     = regexp.MustCompile(`(?i)^(?:(?:job|work|office) )?(?:locations?(?: of (?:posting|work))?|city|place of work)\s*(?:[:–-]\s*|\s+|$)(.*)$`)
	yearsOnBothEnds = regexp.MustCompile(`(?i)^\d+\s*(?:years?|yrs?)\s*(?:to|[-–—])\s*\d+\s*(?:years?|yrs?)$`)
	placeNote       = regexp.MustCompile(`(?i)\s*\((?:candidates?|applicants?|locals?)\b[^)]*\)\s*$`)
)

// Detail metadata may be split across elements or follow a long header.
// Never use these enriched values to compute the original listing ID.
func cardFactsFromText(text string) (experience string, places []string) {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if v := clean(line); v != "" {
			lines = append(lines, v)
		}
	}
	var proseYears string
	for i, line := range lines {
		if places == nil {
			if m := detailPlace.FindStringSubmatch(line); m != nil {
				value := m[1]
				if value == "" && i+1 < len(lines) {
					value = lines[i+1]
				}
				if !duties.MatchString(value) && !role.MatchString(value) {
					places = cardLocations(value)
				}
			}
		}
		if experience != "" {
			continue
		}
		if labelledYears.MatchString(line) {
			experience = trailingExpLabel.ReplaceAllString(line, "$1")
		} else if years := detailYears.FindString(line); years != "" {
			if trailingExpParen.MatchString(line) || trailingExpLabel.MatchString(line) {
				experience = years
			} else if proseYears == "" && (strings.HasPrefix(line, years) || strings.Contains(strings.ToLower(line), "experience") || strings.Contains(strings.ToLower(line), "minimum")) {
				proseYears = years
			}
		} else if strings.EqualFold(strings.Trim(line, " :"), "Experience") && i+1 < len(lines) {
			next := lines[i+1]
			if labelledYears.MatchString("Experience: "+next) || yearsOnBothEnds.MatchString(next) {
				experience = next
			}
		}
	}
	if experience == "" {
		experience = proseYears
	}
	return experience, places
}

// A label describes the field, not the validity of its value. Apply the
// same recognition check to labelled cells, inline cards and JSON-LD.
func recognizablePlace(v string) bool {
	if v == "" || unnamedProse.MatchString(v) || duties.MatchString(v) || role.MatchString(v) {
		return false
	}
	// Additional standalone city names are scoped to metadata here.
	// They must not change which suffixes are removed from titles.
	switch strings.ToLower(v) {
	case "oslo", "stockholm", "copenhagen", "helsinki", "reykjavik":
		return true
	}
	return hasKnownPlace(v) || filter.HasIndiaCity(v) || filter.HasIndiaStateName(v) || filter.CountryNameCode(v) != ""
}

func cardLocations(raw string) []string {
	var out []string
	for _, place := range splitLocations(placeNote.ReplaceAllString(raw, "")) {
		if recognizablePlace(place) {
			out = append(out, place)
		}
	}
	return out
}

func pageLocations(text, place, titlePlace string) []string {
	if _, locs := cardFactsFromText(text); len(locs) > 0 {
		return locs
	}
	return pageFallback(text, place, titlePlace)
}

func pageFallback(text, place, titlePlace string) []string {
	if locs := cardLocations(place); len(locs) > 0 {
		return locs
	}
	// Skip the label itself, including split labels with no usable value.
	for line := range strings.SplitSeq(text, "\n") {
		line = clean(line)
		if line == "" || detailPlace.MatchString(line) || apply.MatchString(line) || duties.MatchString(line) || nonPlaceExact.MatchString(line) {
			continue
		}
		if locs := splitPlaceText(line, false); len(locs) > 0 {
			return locs
		}
	}
	return cardLocations(titlePlace)
}

func structuredPlaces(locs []platform.Location) []platform.Location {
	var out []platform.Location
	for _, loc := range locs {
		if !recognizablePlace(loc.Text) {
			loc.Text = ""
		}
		if !recognizablePlace(loc.City) {
			loc.City = ""
		}
		if !recognizablePlace(loc.Region) {
			loc.Region = ""
		}
		if !recognizablePlace(loc.Country) && !(len(loc.Country) == 2 && strings.ToUpper(loc.Country) == loc.Country) {
			loc.Country = ""
		}
		if loc.Text != "" || loc.City != "" || loc.Region != "" || loc.Country != "" {
			out = append(out, loc)
		}
	}
	return out
}
