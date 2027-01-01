package careerpage

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	panelClass = regexp.MustCompile(`(?i)(?:^|[ _-])(?:panel|dialog|popup|modal|accordion|collapse|tabpanel|region)(?:[ _-]|$)`)
	// Read only simple selectors from declarative popup settings. Never
	// interpret scripts, arbitrary CSS or URLs.
	triggerSelector = regexp.MustCompile(`"extra_selectors"\s*:\s*"([.#][a-zA-Z0-9_-]+)"`)
)

// A caption in a sibling block of the card header can introduce a
// restatement of the job. Never suppress the following cards in a list.
func descriptionContainer(n *html.Node, c jobCard) bool {
	parent := n.Parent
	if parent == nil || parent.Data == "body" || parent.Data == "main" {
		return false
	}
	if parent == c.root || parent == c.root.Parent && (parent.Data == "article" || parent.Data == "li") {
		return true
	}
	// A separate description block follows the header (sometimes wrapped
	// together with its experience and location).
	for prev := parent.PrevSibling; prev != nil; prev = prev.PrevSibling {
		if prev.Type == html.ElementNode {
			return prev == c.root || prev == c.root.Parent
		}
	}
	return false
}

func panelControl(s *section, n *html.Node) {
	if id := attr(n, "aria-controls"); id != "" {
		s.controls = append(s.controls, "#"+id)
	}
	if n.Data != "a" && n.Data != "button" && attr(n, "role") != "button" {
		return
	}
	// Record the end of the preview before unrelated page content
	// between the last card and a distant popup can look like duties.
	if label := visible(n); s.previewEnd == 0 && (descriptionLabel.MatchString(label) || strings.EqualFold(label, "Description") || detailButton.MatchString(label)) {
		s.previewEnd = s.body.Len()
	}
	for _, k := range []string{"data-target", "data-bs-target", "href"} {
		if v := attr(n, k); strings.HasPrefix(v, "#") && len(v) > 1 {
			s.controls = append(s.controls, v)
		}
	}
	for class := range strings.FieldsSeq(attr(n, "class")) {
		s.controls = append(s.controls, "."+class)
	}
	if id := attr(n, "id"); id != "" {
		s.controls = append(s.controls, "#"+id)
	}
}

func panelKeys(h *html.Node) ([]string, bool) {
	var keys []string
	panel := false
	for n := h.Parent; n != nil && n.Data != "body" && n.Data != "main"; n = n.Parent {
		if id := attr(n, "id"); id != "" {
			keys = append(keys, "#"+id)
		}
		if panelClass.MatchString(attr(n, "class")+" "+attr(n, "role")) || n.Data == "dialog" {
			panel = true
		}
		for _, a := range n.Attr {
			if strings.HasPrefix(a.Key, "data-") && strings.Contains(a.Val, "extra_selectors") {
				for _, m := range triggerSelector.FindAllStringSubmatch(a.Val, -1) {
					keys = append(keys, m[1])
				}
			}
		}
	}
	return keys, panel
}

func (s *section) preview() string {
	text := s.body.String()
	if s.previewEnd > 0 {
		return text[:s.previewEnd]
	}
	return text
}

func (s *section) facts() {
	text := strings.TrimSpace(s.body.String())
	s.locations = pageLocations(text, s.place, s.titlePlace)
	if s.exp == "" {
		s.exp = sectionExperience(text)
	}
	if s.exp == "" {
		s.exp = detailExperience(text)
	}
}

func compatibleFacts(a, b *section) bool {
	same := func(x, y string) bool { return x == "" || y == "" || strings.EqualFold(x, y) }
	return same(strings.Join(a.locations, "|"), strings.Join(b.locations, "|")) &&
		same(a.exp, b.exp) && (a.dates.PostedAt == nil || b.dates.PostedAt == nil || a.dates.PostedAt.Equal(*b.dates.PostedAt))
}

func (s *section) absorb(other *section) {
	if len(s.locations) == 0 {
		s.locations = other.locations
	}
	if s.exp == "" {
		s.exp = other.exp
	}
	s.action = s.action || other.action
	s.dates.Closed = s.dates.Closed || other.dates.Closed
	s.dates.MergeDate(other.dates)
	s.inlineDates.MergeDate(other.inlineDates)
	s.scripts = append(s.scripts, other.scripts...)
	other.skip = true
}

// Only a unique control or an unambiguous title in a real panel can
// associate distant DOM sections. Never join two independently described jobs.
func joinPanels(parts []*section) {
	controls := map[string]*section{}
	byTitle := map[string]*section{}
	bind := func(index map[string]*section, key string, s *section) {
		if old, ok := index[key]; ok && old != s {
			index[key] = nil
			return
		}
		index[key] = s
	}
	for _, s := range parts {
		s.facts()
		if s.card.bounded && s.card.link == "" || actionDuties(s.preview()) {
			continue
		}
		for _, key := range s.controls {
			bind(controls, key, s)
		}
		if len(s.controls) > 0 || s.card.heading != nil || s.previewEnd > 0 || s.action {
			bind(byTitle, cardTitleKey(s.name), s)
		}
	}
	for _, panel := range parts {
		if panel.skip || panel.card.bounded || !actionDuties(panel.body.String()) {
			continue
		}
		keys, semantic := panelKeys(panel.heading)
		var owner *section
		for _, key := range keys {
			if c := controls[key]; c != nil && c != panel {
				if owner != nil && owner != c {
					owner = nil
					semantic = false
					break
				}
				owner = c
			}
		}
		if owner == nil && semantic {
			owner = byTitle[cardTitleKey(panel.name)]
		}
		if owner == nil || owner == panel || owner.skip || !panelTitleMatches(owner, panel) || actionDuties(owner.preview()) || !compatibleFacts(owner, panel) {
			continue
		}
		if panel.card.link != "" {
			if owner.card.link != "" && cardURLKey(owner.card.link) != cardURLKey(panel.card.link) {
				continue
			}
			if owner.card.link == "" {
				owner.card = panel.card
			}
		}
		if owner.previewEnd > 0 {
			preview := owner.preview()
			owner.body.Reset()
			owner.body.WriteString(preview)
		}
		owner.previewEnd = 0
		owner.body.WriteByte('\n')
		owner.body.WriteString(panel.body.String())
		owner.absorb(panel)
	}
}

// A dialog caption explicitly labelled by a selector can include a region
// before the title. It has no independent job facts or application action.
// A different job heading, even behind a direct control, is never a match.
func panelTitleMatches(owner, panel *section) bool {
	if cardTitleKey(owner.name) == cardTitleKey(panel.name) {
		return true
	}
	if panel.heading.Data != "div" || panel.action || panel.card.heading != nil || len(panel.locations) > 0 || panel.exp != "" || apply.MatchString(panel.body.String()) {
		return false
	}
	prefix, ok := strings.CutSuffix(strings.ToLower(panel.name), " "+strings.ToLower(owner.name))
	if !ok {
		return false
	}
	switch prefix {
	case "north", "south", "east", "west", "central":
	default:
		return false
	}
	id := attr(panel.heading, "id")
	for n := range panel.heading.Ancestors() {
		if id != "" && attr(n, "role") == "dialog" && attr(n, "aria-labelledby") == id {
			return true
		}
	}
	return false
}

// Compare complete sections rather than just the smallest ancestor of
// the link. Place, years or duties can be siblings of that ancestor.
func groupDestinations(parts []*section) {
	groups := map[string][]*section{}
	for _, s := range parts {
		if !s.skip && s.card.link != "" {
			key := cardURLKey(s.card.link)
			groups[key] = append(groups[key], s)
		}
	}
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		best := group[0]
		shared := false
		var known section
		var description string
		for _, s := range group {
			text := descriptionText(s)
			if cardTitleKey(s.name) != cardTitleKey(best.name) || !compatibleFacts(&known, s) || text != "" && description != "" && !strings.EqualFold(description, text) {
				shared = true
				break
			}
			if len(s.locations) > 0 {
				known.locations = s.locations
			}
			if s.exp != "" {
				known.exp = s.exp
			}
			if s.dates.PostedAt != nil {
				known.dates = s.dates
			}
			if text != "" {
				description = text
			}
		}
		for _, s := range group {
			if shared {
				s.card.link = ""
				s.card.optional = true
			} else if s != best {
				best.keepLongest(s)
			}
		}
	}
}

// Keep the first list position and direct address, even when the longer
// copy occurs after other jobs. Never concatenate two renderings.
func (s *section) keepLongest(other *section) {
	if len(clean(other.body.String())) > len(clean(s.body.String())) {
		s.body.Reset()
		s.body.WriteString(other.body.String())
	}
	s.absorb(other)
}

func groupInline(parts []*section) {
	groups := map[string][]*section{}
	for _, s := range parts {
		if s.skip || s.card.link != "" {
			continue
		}
		key := cardTitleKey(s.name)
		groups[key] = append(groups[key], s)
	}
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		for i, s := range group {
			if s.skip {
				continue
			}
			for _, other := range group[i+1:] {
				if other.skip || !compatibleFacts(s, other) {
					continue
				}
				// Two independently described vacancies can share a title and all
				// metadata. A shortened preview is still the same description.
				a, b := descriptionText(s), descriptionText(other)
				if actionDuties(a) && actionDuties(b) && !strings.HasPrefix(a, b) && !strings.HasPrefix(b, a) {
					continue
				}
				s.keepLongest(other)
			}
		}
	}
}

func descriptionText(s *section) string {
	var lines []string
	for raw := range strings.SplitSeq(s.body.String(), "\n") {
		line := clean(raw)
		if line == "" || applyButton.MatchString(line) || detailButton.MatchString(line) || pageDetailButton.MatchString(line) ||
			trailingExpParen.MatchString(line) || labelledYears.MatchString(line) || detailPlace.MatchString(line) ||
			trailingMetaChip.MatchString(line) || isPurePlace(line) || isUnnamedPlaceSegment(line) {
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, " ")
}
