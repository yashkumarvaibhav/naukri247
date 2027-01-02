package careerpage

import (
	"context"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"golang.org/x/net/html"
)

var (
	nonJobPage  = regexp.MustCompile(`(?i)\b(training (?:course|institute|program|in\b|(?:&|and) internship program)|online course|course (?:curriculum|in\b)|meet (our|the) team|success stor(y|ies)|staff directory|employee spotlight|hire .{0,45}developers?)\b`)
	locationTag = regexp.MustCompile(`(?i)(^|[ _-])(location|city|joblocation)([ _-]|$)`)
	markupURL   = regexp.MustCompile(`(?i)"url"\s*:\s*"([^"]+)"`)
	jobMarkup   = regexp.MustCompile(`(?i)"@type"\s*:\s*(?:\[\s*)?"(?:https?://schema.org/)?JobPosting"`)
	applyForm   = regexp.MustCompile(`(?i)(apply|application|resume|cv|candidate)`)
	genericCTA  = regexp.MustCompile(`(?i)\b(apply|detail|details|role|view|know more|learn more|read more|more info|see more)\b`)

	badPath = regexp.MustCompile(`(?i)/(blogs?|news|press|courses?|training|certification|case-stud\w*|stories|story|people|staff|team|services?|solutions?|products?|hire|insights?|events?|webinars?|resources?|privacy|terms|category|tag|author|salaries|interview|testimonials?)(/|-|$)|\.(pdf|jpe?g|png|docx?|zip)$`)
	chrome  = regexp.MustCompile(`(?i)(^|[ _-])(footer|address|navbar|menu|testimonial[s]?|testi[-_]?box|car_testi|testi-(?:name|role|des|quote|content)|team-member|staff-profile|blog-post|course-card|cookie|breadcrumb|social-share|material-icons|material-symbols)([ _-]|$)`)
	more    = regexp.MustCompile(`(?i)^(next( page)?|load more( jobs)?|show more( jobs)?|older posts|›|»|→)\s*[›»→]?$|^\d{1,4}$`)
	totals  = regexp.MustCompile(`(?i)\b(?:\d+\s+of|total(?: jobs)?\s*:?)\s*(\d+)\b|\b(\d+)\s+(?:open )?(?:jobs|openings|positions|roles)\b`)
	heading = regexp.MustCompile(`^(h[1-6]|summary|button|dt|legend|strong|b|span|div|p|td|a)$`)
)

func attr(n *html.Node, k string) string {
	for _, a := range n.Attr {
		if a.Key == k {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func ignored(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "html", "body", "main":
		return false
	case "script", "style", "svg", "noscript", "footer", "address", "nav", "head", "template", "aside", "select", "datalist", "optgroup":
		return true
	}
	if localeControl.MatchString(attr(n, "aria-label")) || localeControl.MatchString(attr(n, "class")) || localeControl.MatchString(attr(n, "id")) {
		return true
	}
	return chrome.MatchString(attr(n, "class") + " " + attr(n, "id") + " " + attr(n, "role"))
}

func walk(n *html.Node, visit func(*html.Node) bool) {
	if !visit(n) {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, visit)
	}
}

func visible(n *html.Node) string {
	var buf strings.Builder
	walk(n, func(v *html.Node) bool {
		if ignored(v) {
			return false
		}
		if v.Type == html.TextNode {
			buf.WriteString(v.Data)
			buf.WriteByte(' ')
		}
		return true
	})
	return clean(buf.String())
}

// Emit text in document order. Heading boundaries are recorded before proof,
// so a section missing an apply action cannot use the next section's action.
type section struct {
	previewEnd                   int
	heading                      *html.Node
	controls, locations          []string
	skip                         bool
	description                  *html.Node
	scripts                      []*html.Node
	card                         jobCard
	dates                        platform.Posting
	inlineDates                  platform.InlineDates
	name, exp, place, titlePlace string
	body                         strings.Builder
	action                       bool
}

func hasAction(n *html.Node) bool {
	switch n.Data {
	case "a":
		if strings.HasPrefix(strings.ToLower(attr(n, "href")), "mailto:") {
			return true
		}
		return apply.MatchString(attr(n, "aria-label") + " " + attr(n, "title"))
	case "input":
		if strings.EqualFold(attr(n, "type"), "file") {
			return true
		}
		return apply.MatchString(attr(n, "value") + " " + attr(n, "aria-label") + " " + attr(n, "title"))
	case "button":
		return apply.MatchString(visible(n) + " " + attr(n, "aria-label") + " " + attr(n, "title"))
	case "form":
		attrs := attr(n, "class") + " " + attr(n, "id") + " " + attr(n, "name") + " " + attr(n, "action") + " " + attr(n, "aria-label")
		lower := strings.ToLower(attrs)
		if strings.Contains(lower, "search") || strings.Contains(lower, "filter") {
			return false
		}
		return applyForm.MatchString(attrs)
	}
	return false
}

func (src Source) sections(root *html.Node, split bool, cards map[*html.Node]jobCard) []*section {
	indian := split && platform.IndianCareerPage(root, "")
	s := &section{}
	all := []*section{s}
	entries := make(map[*html.Node]jobCard)
	for _, c := range cards {
		if c.bounded {
			entries[c.root] = c
		}
	}
	if split {
		src.labelledPanels(root, entries)
	}
	var visit func(*html.Node) bool
	visit = func(n *html.Node) bool {
		if split && s.name != "" && n.Type == html.ElementNode && n.Data == "script" {
			s.scripts = append(s.scripts, n)
			return false
		}
		if src.expanded && split && n.Type == html.ElementNode && n.Data == "label" {
			return false
		}
		if ignored(n) || n.Type == html.ElementNode && n.Data == "header" && attr(n, "role") == "banner" {
			return false
		}
		if n.Type == html.TextNode {
			if split {
				s.dates.ListingLabels(n.Data)
				if s.name != "" {
					s.inlineDates.Read(n, s.heading, indian)
				}
			}
			if prev := n.PrevSibling; prev != nil && prev.Type == html.ElementNode {
				switch prev.Data {
				case "h1", "h2", "h3", "h4", "h5", "h6", "p", "div", "section", "li", "summary", "td", "th", "dd":
					s.body.WriteByte('\n')
				case "dt":
					s.body.WriteString(": ")
				default:
					if isCellGroup(n.Parent) {
						s.body.WriteByte('\n')
					}
				}
			}
			s.body.WriteString(strings.TrimSpace(n.Data))
			s.body.WriteByte(' ')
			return false
		}
		if n.Type != html.ElementNode {
			return true
		}
		if split && !s.card.bounded {
			c := entries[n]
			if c.previewOnly {
				s = all[0]
				return false
			}
			if accordionItem.MatchString(attr(n, "class")) {
				c = accordionCard(n, cards)
			}
			if c.heading != nil {
				// Read this subtree once. Resume outside it without an open job
				// that could acquire the next entry's label, action or facts.
				s = &section{heading: c.heading, card: c, name: c.info.title, exp: c.info.exp, titlePlace: c.info.place}
				if c.labelled {
					s.action = true
				}
				all = append(all, s)
				for child := n.FirstChild; child != nil; child = child.NextSibling {
					walk(child, visit)
				}
				s = all[0]
				return false
			}
		}
		if s.card.bounded && n == s.heading {
			s.dates.HeadingDate(n)
			return false
		}
		if n.PrevSibling != nil && n.PrevSibling.Type == html.ElementNode {
			switch n.PrevSibling.Data {
			case "dt", "th":
				if n.Data == "dd" || n.Data == "td" {
					s.body.WriteString(": ")
				}
			default:
				if isCellGroup(n.Parent) && visible(n) != "" && visible(n.PrevSibling) != "" {
					s.body.WriteByte('\n')
				}
			}
		}
		if src.expanded && split && s.name != "" && s.place == "" && (n.Data == "b" || n.Data == "strong") && !filterHeading(n) {
			s.place = labelledCity(n)
		}
		if src.expanded && s.place == "" && (!split || s.name != "") && n.Data == "span" {
			s.place = metadataPlace(n)
		}
		if src.expanded && split && s.name != "" && s.place == "" && n.Data == "span" && simple(n) {
			if m := badgeCity.FindStringSubmatch(visible(n)); m != nil {
				s.place = m[1] + ", India"
			}
		}
		if s.place == "" && locationTag.MatchString(attr(n, "class")+" "+attr(n, "itemprop")) {
			if value := cleanLocation(visible(n)); value != "" {
				s.place = value
			}
		}
		if n.FirstChild != nil && n.FirstChild == n.LastChild && n.FirstChild.Type == html.TextNode && jobStatus.MatchString(n.FirstChild.Data) && !relatedPanel.MatchString(s.body.String()) {
			s.dates.Closed = true
		}
		if hasAction(n) {
			s.action = true
		}
		if src.expanded && split && !s.card.bounded && n.Data == "a" && strings.HasPrefix(attr(n, "href"), "mailto:") && strings.Contains(strings.ToLower(visible(n)), "application:") {
			return false
		}
		if split && !s.card.bounded && heading.MatchString(n.Data) && simple(n) {
			value := visible(n)
			info := parseTitle(value)
			if info.title == "" && inlineShort(n, value) {
				info.title = value
			}
			c := cards[n]
			// A standalone count or unit is not a title. Its following
			// metadata cannot extend the previous card.
			if bracketCount.MatchString(info.title) {
				if isHeading(n) {
					s = all[0]
				}
				return false
			}
			if info.title != "" && filterHeading(n) {
				info = titleInfo{}
			}
			// Description labels introduce the body of this card. A role
			// restated inside the same body is not another listing.
			if descriptionLabel.MatchString(value) && s.card.heading != nil && descriptionContainer(n, s.card) {
				s.description = n.Parent
			}
			if s.description != nil && c.heading == nil && info.title != "" {
				for parent := range n.Ancestors() {
					if parent == s.description {
						info = titleInfo{}
						break
					}
				}
			}
			if c.heading != nil {
				info = c.info
			}
			if info.title != "" {
				// An overlay or a repeated bold title in the same card is not a
				// second job. Leave genuine sibling sections alone.
				if s.card.root != nil && cardTitleKey(info.title) == cardTitleKey(s.name) {
					for parent := range n.Ancestors() {
						if parent == s.card.root {
							return false
						}
					}
				}
				prevAction := s.action
				s = &section{heading: n, card: c, name: info.title, exp: info.exp, titlePlace: info.place}
				for v := range n.Descendants() {
					if v.Type == html.ElementNode && hasAction(v) {
						if prevAction || v != n {
							s.action = true
						}
					}
				}
				panelControl(s, n)
				s.dates.HeadingDate(n)
				all = append(all, s)
				return false
			}
		}
		if split {
			panelControl(s, n)
			s.dates.PublicationNode(n)
			if s.name != "" {
				s.inlineDates.Read(n, s.heading, indian)
			}
		}
		switch n.Data {
		case "br", "p", "div", "li", "section", "tr", "td", "th", "dd", "h1", "h2", "h3", "h4", "h5", "h6", "button", "summary":
			s.body.WriteByte('\n')
		case "dt":
			s.body.WriteString(": ")
		}
		return true
	}
	walk(root, visit)
	return all
}

var cellMetaClass = regexp.MustCompile(`(?i)(title|role|name|meta|dept|department|team|loc|location|exp|experience|badge|chip|tag|num|count)`)

func isCellGroup(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	nonEmpty := 0
	hasMeta := false
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode && strings.TrimSpace(c.Data) != "" {
			return false
		}
		if c.Type == html.ElementNode {
			v := visible(c)
			if v == "" {
				continue
			}
			nonEmpty++
			class := attr(c, "class")
			if cellMetaClass.MatchString(class) || experienceCue.MatchString(v) || jobTypeCue.MatchString(v) || isPurePlace(v) || trailingMetaChip.MatchString(v) || uuidOrDigits.MatchString(v) {
				hasMeta = true
			}
			if !hasMeta {
				for d := range c.Descendants() {
					if d.Type == html.ElementNode && cellMetaClass.MatchString(attr(d, "class")) {
						hasMeta = true
						break
					}
				}
			}
		}
	}
	if nonEmpty < 2 {
		return false
	}
	return nonEmpty >= 3 || hasMeta
}

func simple(n *html.Node) bool {
	if isCellGroup(n) {
		return false
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			switch c.Data {
			case "div", "section", "article", "p", "ul", "ol", "li", "table", "tr", "td", "th", "h1", "h2", "h3", "h4", "h5", "h6", "br", "hr", "button", "summary", "dl", "dt", "dd", "form", "fieldset", "blockquote":
				return false
			}
			if !simple(c) {
				return false
			}
		}
	}
	return true
}

func sectionLocations(text, place, titlePlace string) []string {
	if locs := locationsFromText(text); len(locs) > 0 {
		return locs
	}
	if locs := splitPlaceText(place, true); len(locs) > 0 {
		return locs
	}
	for _, line := range strings.Split(text, "\n") {
		line = clean(line)
		if line == "" || duties.MatchString(line) || apply.MatchString(line) || locationLine.MatchString(line) || nonPlaceExact.MatchString(line) {
			continue
		}
		if locs := splitPlaceText(line, false); len(locs) > 0 {
			return locs
		}
	}
	if titlePlace != "" {
		return splitPlaceText(titlePlace, true)
	}
	return nil
}

func sectionExperience(text string) string {
	for i, line := range strings.Split(text, "\n") {
		if i > 6 {
			break
		}
		line = clean(line)
		if line == "" {
			continue
		}
		if m := trailingExpLabel.FindStringSubmatch(line); m != nil {
			val := strings.TrimSpace(m[1])
			if val != "" && !isPlaceholder(val) && !expNoteParen.MatchString(val) {
				return val
			}
		}
		if trailingExpParen.MatchString(line) {
			return line
		}
	}
	return ""
}

// Details include a title and layout whitespace. Count meaningful
// metadata lines only, without changing the historical inline ID input.
func detailExperience(text string) string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		line = clean(line)
		if line == "" {
			continue
		}
		if trailingExpLabel.MatchString(line) && parseTitle(line).title != "" {
			continue
		}
		lines = append(lines, line)
		if len(lines) == 7 {
			break
		}
	}
	return sectionExperience(strings.Join(lines, "\n"))
}

func hasPageApply(parts []*section) bool {
	for _, s := range parts {
		if s.action {
			return true
		}
		nonJobCooldown := 0
		for _, line := range strings.Split(s.body.String(), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if nonJobPage.MatchString(trimmed) {
				nonJobCooldown = 2
				continue
			}
			if nonJobCooldown > 0 {
				nonJobCooldown--
				continue
			}
			if apply.MatchString(trimmed) {
				return true
			}
		}
	}
	return false
}

func (src Source) inline(ctx context.Context, body []byte, raw string, get loader) (platform.Result, error) {
	var out platform.Result
	root, err := src.parseCareerHTML(body)
	if err != nil {
		return out, platform.ErrInvalidPortal
	}
	if nonCareer(root) {
		return out, platform.ErrInvalidPortal
	}
	cards := pageCards(root, raw)
	parts := src.sections(root, true, cards)
	joinPanels(parts[1:])
	groupInline(parts[1:])
	groupDestinations(parts[1:])
	// An old URL reserves an ID only if that card is still in this list.
	present := map[string]bool{}
	for _, part := range parts[1:] {
		c := part.card
		if !part.skip && c.link != "" {
			present[cardURLKey(c.link)] = true
		}
	}
	pageApply := hasPageApply(parts)
	var defaultPlace string
	var paidOnly bool
	var groups map[*html.Node]string
	if src.expanded {
		defaultPlace, paidOnly = sharedPlace(root)
		groups = officeGroups(root)
	}
	identities := map[string]bool{}
	inlineSeen := map[string]bool{}
	schema := platform.InlineCareerPostings(root)
	var pending []jobCard
	for index, s := range parts[1:] {
		if s.skip || src.expanded && vacancyCaption.MatchString(s.name) {
			continue
		}
		text := strings.TrimSpace(s.body.String())
		if src.expanded && s.card.link == "" && !s.action && text == "" && index+2 < len(parts) && repeatedCaption(s, parts[index+2]) {
			continue
		}
		if src.expanded && paidOnly && !s.card.labelled && strings.Contains(strings.ToLower(s.name), "intern") && (!actionDuties(text) || genericInternship.MatchString(s.name)) && s.card.link == "" {
			continue
		}
		locs := s.locations
		if src.expanded && len(locs) == 0 {
			locs = vacancyPlaces(text, s.name)
		}
		if src.expanded && len(locs) == 0 {
			if city := compactPlace(text); city != "" {
				locs = []string{city}
			} else if defaultPlace != "" && (!paidOnly || paidPath.MatchString(text) || jobTypeCue.MatchString(text) && !strings.Contains(strings.ToLower(s.name), "intern")) {
				locs = []string{defaultPlace}
			}
		}
		if src.expanded && len(locs) == 0 && s.heading != nil && (s.action || apply.MatchString(text)) && (duties.MatchString(dutyText(text)) || experienceCue.MatchString(text)) {
			for ancestor := range s.heading.Ancestors() {
				if ancestor.Data == "section" {
					if city := groups[ancestor]; city != "" {
						locs = []string{city}
					}
					break
				}
			}
		}
		hasEvidence := s.card.labelled || src.expanded && len(locs) > 0 && s.action && compactPlace(text) != "" || duties.MatchString(dutyText(text)) || experienceCue.MatchString(text) || jobTypeCue.MatchString(text) || len(s.locations) > 0
		link := s.card.link
		closed := s.dates.Closed || cardClosed(text, s.name) || inactiveList(s.heading)
		if !closed && link == "" && (!hasEvidence || (!s.card.optional && !pageApply && !s.action && !apply.MatchString(text))) {
			out.Truncated = true
			continue
		}
		// Keep the historical grouping key independent of new evidence.
		p := s.inlineDates.Posting(s.heading, s.dates)
		p.Closed, p.ClosingText = closed, text
		p.InlineComplete = link == "" && duties.MatchString(dutyText(text)) && (s.action || apply.MatchString(text))
		p.Title, p.ApplyURL, p.SharedApply, p.DescriptionPlain, p.Experience = s.name, raw, true, text, s.exp
		locateAll(&p, locs)
		identify(&p)
		keyDates := s.dates
		keyDates.Title, keyDates.ApplyURL, keyDates.SharedApply, keyDates.SourceJobID = p.Title, p.ApplyURL, p.SharedApply, p.SourceJobID
		for _, script := range s.scripts {
			if !strings.EqualFold(attr(script, "type"), "application/ld+json") {
				p.CareerDates(script)
				if link == "" {
					keyDates.CareerDates(script)
				}
			}
		}
		if link != "" {
			norm := cardURLKey(link)
			if prior := src.byURL[norm]; prior != "" {
				p.SourceJobID = prior
			} else if identities[p.SourceJobID] || present[src.byID[p.SourceJobID]] {
				p.SourceJobID = digest(p.SourceJobID, norm)
			}
		}
		if link == "" {
			key := digest(p.SourceJobID, clean(text))
			if keyDates.PostedAt != nil {
				key = digest(key, keyDates.PostedAt.String())
			}
			if inlineSeen[key] {
				continue
			}
			inlineSeen[key] = true
			if identities[p.SourceJobID] || present[src.byID[p.SourceJobID]] {
				p.SourceJobID = key
			}
		}
		identities[p.SourceJobID] = true
		schema.Apply(&p)
		s.inlineDates.FillMissing(&p)
		p.CheckCareerDay()
		p.ScopedDates = true
		pending = append(pending, s.card)
		out.Postings = append(out.Postings, p)
	}
	if err := src.enrichCards(ctx, &out, pending, root, get); err != nil {
		return platform.Result{}, err
	}
	if len(out.Postings) == 0 && (len(parts) > 1 || !empty.MatchString(parts[0].body.String())) {
		return out, platform.ErrInvalidPortal
	}
	for i := range out.Postings {
		for k, l := range out.Postings[i].Locations {
			if m := badgeCity.FindStringSubmatch(l.Text); src.expanded && m != nil && l.Country == "" {
				out.Postings[i].Locations[k].Text = m[1] + ", India"
			}
		}
	}
	meta := src.pagination(root, raw)
	out.Truncated = out.Truncated || meta.partial || len(meta.next) > 0 || meta.total > len(out.Postings) && !(src.expanded && meta.positionTotal && countedVacancies(out.Postings, meta.total))
	return out, nil
}

type listing struct {
	jobs           []platform.Posting
	fromSlug       map[string]bool
	next           []string
	total          int
	partial, empty bool
	positionTotal  bool
}

func nonCareer(root *html.Node) bool {
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && (n.Data == "title" || n.Data == "h1") && nonJobPage.MatchString(visible(n)) {
			return true
		}
	}
	return false
}

func (src Source) pagination(root *html.Node, raw string) listing {
	var l listing
	base, _ := url.Parse(raw)
	text := visible(root)
	l.empty = empty.MatchString(text)
	for _, m := range totals.FindAllStringSubmatch(text, -1) {
		count, _ := strconv.Atoi(m[1] + m[2])
		if count > l.total {
			l.positionTotal = strings.HasSuffix(strings.ToLower(m[0]), "positions")
		} else if count == l.total && !strings.HasSuffix(strings.ToLower(m[0]), "positions") {
			l.positionTotal = false
		}
		l.total = max(l.total, count)
	}
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if n.Data == "script" || n.Data == "footer" || src.expanded && n.Data == "label" {
			return false
		}
		if n.Data != "a" && n.Data != "button" && n.Data != "link" {
			return true
		}
		label := visible(n)
		if label == "" {
			label = attr(n, "aria-label")
		}
		if !strings.EqualFold(attr(n, "rel"), "next") && !more.MatchString(label) && !more.MatchString(attr(n, "aria-label")) {
			return true
		}
		// Form wizards and chat counters are not listing pagination.
		if src.expanded && !strings.EqualFold(attr(n, "rel"), "next") {
			if n.Data == "button" && strings.Contains(attr(n, "class"), "form_next_button") {
				return true
			}
			if href := attr(n, "href"); strings.HasPrefix(href, "https://wa.me/") || strings.HasPrefix(href, "tel:") || strings.HasPrefix(href, "mailto:") {
				return true
			}
		}
		u := resolve(raw, attr(n, "href"))
		if u == raw {
			if strings.EqualFold(attr(n, "rel"), "next") || strings.Contains(strings.ToLower(label), "more") {
				l.partial = true
			}
			return true
		}
		v, _ := url.Parse(u)
		if u == "" || v.Host != base.Host || badPath.MatchString(v.Path) {
			l.partial = true
		} else {
			l.next = append(l.next, u)
		}
		return true
	})
	return l
}

func linkGroup(u *url.URL) string {
	if u.RawQuery != "" {
		return u.Path
	}
	trimmed := strings.TrimRight(u.Path, "/")
	folder := path.Dir(trimmed)
	if isOpaqueID(path.Base(trimmed)) {
		parent := path.Dir(trimmed)
		grand := path.Dir(parent)
		if grand != "/" && grand != "." && strings.Contains(path.Base(parent), "-") {
			return grand
		}
	}
	return folder
}

func (src Source) jobLinks(body []byte, raw string) listing {
	root, err := src.parseCareerHTML(body)
	if err != nil {
		return listing{}
	}
	if nonCareer(root) {
		return listing{}
	}
	l := src.pagination(root, raw)
	l.fromSlug = map[string]bool{}
	base, _ := url.Parse(raw)
	groups := map[string][]platform.Posting{}
	seen := map[string]bool{}
	walk(root, func(n *html.Node) bool {
		if ignored(n) {
			return false
		}
		if n.Type != html.ElementNode || n.Data != "a" {
			return true
		}
		link := resolve(raw, attr(n, "href"))
		if link == "" || link == raw || seen[link] {
			return false
		}
		u, _ := url.Parse(link)
		if badPath.MatchString(u.Path) {
			return false
		}
		c := findCard(n, raw, false)
		var info titleInfo
		var locs []string
		var entry string
		var fromSlug bool
		if c.heading != nil {
			if c.link == "" {
				l.partial = true
				return false
			}
			// A detail button can sit beside an ordinary, visible list
			// title. Preserve the original proof level only when the links
			// reader independently identifies that same role. Slug guesses
			// and titles found only by widening the card still need proof.
			listed, _, _, guessed := card(n, raw, link)
			info, entry = c.info, visible(c.root)
			fromSlug = guessed || listed.title == "" || cardTitleKey(listed.title) != cardTitleKey(info.title)
		} else {
			info, locs, entry, fromSlug = card(n, raw, link)
		}
		if info.title == "" {
			return false
		}
		if !strings.EqualFold(u.Host, base.Host) {
			l.partial = true
			return false
		}
		seen[link] = true
		folder := linkGroup(u)
		id := normalize.ApplyURL(link)
		if fromSlug {
			l.fromSlug[id] = true
		}
		// Preserve label boundaries for closing evidence. Keep the flattened
		// entry for the existing signature and the same location proof.
		cardRoot := c.root
		if cardRoot == nil {
			cardRoot = listDateRoot(n)
		}
		local := src.sections(cardRoot, false, nil)[0]
		if c.heading != nil {
			locs = sectionLocations(local.body.String(), local.place, info.place)
		}
		p := platform.Posting{
			Title:         info.title,
			ApplyURL:      link,
			SourceJobID:   id,
			Experience:    info.exp,
			ListSignature: decisionSignature(link, info.title, strings.Join(locs, ";"), entry),
			ClosingText:   strings.TrimSpace(local.body.String()),
			Closed:        local.dates.Closed || cardClosed(local.body.String(), info.title),
		}
		p.CareerDates(cardRoot)
		locateAll(&p, locs)
		groups[folder] = append(groups[folder], p)
		if len(groups[folder]) > len(l.jobs) {
			l.jobs = groups[folder]
		}
		return false
	})
	return l
}

// Prefer a dedicated title inside a card. For a generic "view role" or
// textless link, inspect the single-job card container or fall back to the URL slug for discovery.
func card(n *html.Node, raw, link string) (titleInfo, []string, string, bool) {
	entry := visible(n)
	info := parseTitle(entry)
	var nameInfo, spanCand titleInfo
	var titleNode *html.Node
	var locs []string
	inspect := func(root *html.Node) {
		spanCand = titleInfo{}
		walk(root, func(v *html.Node) bool {
			if ignored(v) {
				return false
			}
			if v.Type != html.ElementNode {
				return true
			}
			class := strings.ToLower(attr(v, "class"))
			if len(locs) == 0 && locationTag.MatchString(class) {
				locs = splitLocations(visible(v))
			}
			if nameInfo.title == "" && (strings.HasPrefix(v.Data, "h") || strings.Contains(class, "title") || strings.Contains(class, "role") || v.Data == "strong" || v.Data == "b") {
				if cand := parseTitle(visible(v)); cand.title != "" {
					nameInfo = cand
					titleNode = v
					return false
				}
			} else if spanCand.title == "" && v.Data == "span" {
				spanCand = parseTitle(visible(v))
			}
			if len(locs) == 0 && v != titleNode && (v.Data == "span" || v.Data == "p" || v.Data == "small" || v.Data == "td") && simple(v) {
				cand := visible(v)
				if split := splitPlaceText(cand, false); len(split) > 0 {
					locs = split
				}
			}
			return true
		})
		if nameInfo.title == "" {
			nameInfo = spanCand
		}
	}
	inspect(n)
	generic := entry == "" || genericCTA.MatchString(entry)
	if info.title == "" && nameInfo.title == "" && !generic {
		return titleInfo{}, nil, "", false
	}
	if nameInfo.title == "" {
		for parent, i := n.Parent, 0; parent != nil && i < 6; parent, i = parent.Parent, i+1 {
			if parent.Data == "body" || parent.Data == "main" || parent.Data == "html" {
				break
			}
			otherLink := false
			for v := range parent.Descendants() {
				if v.Type == html.ElementNode && v.Data == "a" {
					other := resolve(raw, attr(v, "href"))
					if other != "" && other != link {
						otherLink = true
						break
					}
				}
			}
			if otherLink {
				break
			}
			entry = visible(parent)
			inspect(parent)
			if nameInfo.title != "" || len(locs) > 0 {
				break
			}
		}
	}
	if nameInfo.title != "" {
		info = nameInfo
	}
	fromSlug := false
	if info.title == "" && generic {
		if st := slugTitle(link); st != "" {
			info.title = st
			fromSlug = true
		}
	}
	if len(locs) == 0 && info.place != "" {
		locs = splitPlaceText(info.place, true)
	}
	if len(locs) == 0 && len(entry) < 180 {
		rest := strings.TrimSpace(strings.Replace(entry, info.title, "", 1))
		if rest != "" {
			locs = splitPlaceText(rest, false)
		}
	}
	return info, locs, entry, fromSlug
}

func detailTitleInfo(root *html.Node, listTitle string) titleInfo {
	var primary, secondary, docTitle, strongs []string
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if n.Data == "title" {
			raw := visible(n)
			docTitle = append(docTitle, raw)
			for _, sep := range []string{" | ", " – ", " - ", " — "} {
				if head, _, ok := strings.Cut(raw, sep); ok {
					docTitle = append(docTitle, head)
				}
			}
			return false
		}
		if ignored(n) || n.Data == "header" && attr(n, "role") == "banner" {
			return false
		}
		class := strings.ToLower(attr(n, "class"))
		switch {
		case n.Data == "h1":
			primary = append(primary, visible(n))
		case n.Data == "h2" || n.Data == "h3" || strings.Contains(class, "title") || strings.Contains(class, "role"):
			secondary = append(secondary, visible(n))
		case n.Data == "strong" || n.Data == "b":
			strongs = append(strongs, visible(n))
		}
		return true
	})
	for _, group := range [][]string{primary, secondary, docTitle, strongs} {
		for _, raw := range group {
			if shortTitle.MatchString(listTitle) && strings.EqualFold(clean(raw), listTitle) {
				return titleInfo{title: listTitle}
			}
			if cand := parseTitle(raw); cand.title != "" && titlesMatch(cand.title, listTitle) {
				return cand
			}
		}
	}
	return titleInfo{}
}

func asideHasAction(root *html.Node) bool {
	found := false
	walk(root, func(n *html.Node) bool {
		if found || n.Type != html.ElementNode {
			return !found
		}
		if n.Data == "aside" {
			walk(n, func(v *html.Node) bool {
				if v.Type == html.ElementNode && (hasAction(v) || (v.Data == "a" && apply.MatchString(visible(v)))) {
					found = true
					return false
				}
				return true
			})
			return false
		}
		return true
	})
	return found
}

func (src Source) proveDetail(p *platform.Posting, body []byte, fromSlug bool) bool {
	root, err := src.parseCareerHTML(body)
	if err != nil {
		return false
	}
	return src.proveDocument(p, root, string(body), fromSlug, false)
}

func (src Source) proveDocument(p *platform.Posting, root *html.Node, raw string, fromSlug, optional bool) bool {
	if nonCareer(root) || !optional && !scopeDetail(root, p.Title) {
		return false
	}
	var evidence cardEvidence
	if optional {
		stripRelated(root)
		var valid bool
		evidence, valid = cardHeading(root, p.Title)
		if !valid {
			return false
		}
	}
	s := src.sections(root, false, nil)[0]
	text := strings.TrimSpace(s.body.String())
	if (s.dates.Closed || cardClosed(text, p.Title)) && (optional && evidence.info.title != "" || !optional && detailTitleInfo(root, p.Title).title != "") {
		p.Closed = true
		return true
	}
	// A card action can itself lead to the application page. Optional
	// destinations still need the exact title and actual duty content.
	hasDetailApply := optional || apply.MatchString(text) || s.action || asideHasAction(root)
	hasDuties := func(s string) bool { return duties.MatchString(dutyText(s)) }
	if optional {
		if servicePitch.MatchString(text) {
			return false
		}
		hasDuties = evidence.duties
	}
	if jobMarkup.MatchString(raw) {
		// ParseJobPostings takes HTML. Pass only the JSON-LD scripts so the
		// quoted-string scan never crosses HTML attributes or script boundaries.
		var scripts strings.Builder
		for n := range root.Descendants() {
			if n.Type != html.ElementNode || n.Data != "script" || !strings.EqualFold(strings.TrimSpace(attr(n, "type")), "application/ld+json") {
				continue
			}
			scripts.WriteString(`<script type="application/ld+json">`)
			if n.FirstChild != nil {
				scripts.WriteString(jsonld.EscapeStringControls(n.FirstChild.Data))
			}
			scripts.WriteString("</script>")
		}
		jobs, broken := jsonld.ParseJobPostings(scripts.String(), p.ApplyURL, time.Now())
		if optional && len(jobs) > 1 {
			return false
		}
		if !broken && len(jobs) == 1 {
			d := jobs[0]
			dtInfo := parseTitle(d.Title)
			dt := dtInfo.title
			if dt == "" && shortTitle.MatchString(p.Title) && strings.EqualFold(d.Title, p.Title) {
				dt = p.Title
			}
			if optional {
				if cardTitleKey(dt) != cardTitleKey(p.Title) && cardTitleKey(d.Title) != cardTitleKey(p.Title) {
					return false
				}
				dt = p.Title
			}
			if dt != "" && (!fromSlug || strings.EqualFold(dt, p.Title) || slugTitle(p.ApplyURL) != "") && titlesMatch(dt, p.Title) && hasDuties(d.DescriptionPlain) && platform.ValidOwnPageURL(d.ApplyURL) &&
				(hasDetailApply || apply.MatchString(d.DescriptionPlain) || explicitJobURL(root, p.ApplyURL, d.ApplyURL)) {
				d.Title = dt
				if optional {
					d.Locations = structuredPlaces(d.Locations)
					exp, places := cardFactsFromText(text)
					if d.Experience == "" {
						d.Experience = exp
					}
					if len(d.Locations) == 0 && len(places) > 0 {
						locateAll(&d, places)
					}
				}
				if d.Experience == "" {
					if dtInfo.exp != "" {
						d.Experience = dtInfo.exp
					} else if p.Experience != "" {
						d.Experience = p.Experience
					}
				}
				d.ClosingText = p.ClosingText
				d.SourceJobID, d.ListSignature = p.SourceJobID, p.ListSignature
				var locs []platform.Location
				for _, loc := range d.Locations {
					if parts := splitLocations(loc.Text); len(parts) > 0 {
						for _, part := range parts {
							l := loc
							l.Text = part
							if l.City != "" {
								l.City = cleanLocation(l.City)
							}
							locs = append(locs, l)
						}
					} else if loc.City != "" || loc.Country != "" {
						loc.Text = ""
						if loc.City != "" {
							loc.City = cleanLocation(loc.City)
						}
						locs = append(locs, loc)
					}
				}
				if len(locs) > 0 {
					d.Locations = locs
				} else if dtInfo.place != "" {
					locateAll(&d, splitLocations(dtInfo.place))
				} else {
					d.Locations = p.Locations
				}
				d.ApplyURL = p.ApplyURL
				d.MergeDate(*p)
				d.CareerDates(root)
				if d.Experience == "" {
					d.Experience = detailExperience(text)
				}
				*p = d
				return true
			}
		}
	}
	if optional {
		if evidence.info.title == "" || !hasDuties(text) {
			return false
		}
		exp, locs := cardFactsFromText(text)
		if exp == "" {
			exp = evidence.info.exp
		}
		if exp != "" {
			p.Experience = exp
		}
		if len(locs) == 0 {
			if city := modePlace(text); src.expanded && city != "" && s.place == "" {
				locs = []string{city}
			} else {
				locs = pageFallback(text, s.place, evidence.info.place)
			}
		}
		if src.expanded && len(locs) == 0 && len(p.Locations) == 0 {
			locs = vacancyPlaces(text, p.Title)
		}
		if len(locs) > 0 {
			locateAll(p, locs)
		}
		// As with other detail reads, use the verified page spelling for
		// heading-local evidence. Keep the list spelling on the stored job.
		listTitle := p.Title
		if evidence.heading != "" {
			p.Title = evidence.heading
		}
		p.CareerDates(root)
		p.Title = listTitle
		p.DescriptionPlain = text
		return true
	}
	if !hasDetailApply {
		return false
	}
	locs := sectionLocations(text, s.place, "")
	if !hasDuties(text) && !(experienceCue.MatchString(text) && (len(text) > 120 || len(locs) > 0 || len(p.Locations) > 0)) {
		return false
	}
	dtInfo := detailTitleInfo(root, p.Title)
	if fromSlug && (dtInfo.title == "" || !hasDuties(text) || slugTitle(p.ApplyURL) == "" && !strings.EqualFold(dtInfo.title, p.Title)) {
		return false
	}
	if dtInfo.title != "" {
		p.Title = dtInfo.title
	}
	if p.Experience == "" && dtInfo.exp != "" {
		p.Experience = dtInfo.exp
	}
	if exp := detailExperience(text); exp != "" && dtInfo.exp == "" {
		p.Experience = exp
	}
	p.CareerDates(root)
	p.DescriptionPlain = text
	if len(locs) > 0 {
		locateAll(p, locs)
	} else if len(p.Locations) == 0 && dtInfo.place != "" {
		locateAll(p, splitLocations(dtInfo.place))
	}
	return true
}

func explicitJobURL(root *html.Node, page, target string) bool {
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data != "script" || !strings.EqualFold(attr(n, "type"), "application/ld+json") || n.FirstChild == nil {
			continue
		}
		data := n.FirstChild.Data
		if !jobMarkup.MatchString(data) {
			continue
		}
		for _, m := range markupURL.FindAllStringSubmatch(data, -1) {
			if resolve(page, strings.ReplaceAll(m[1], `\/`, "/")) == target {
				return true
			}
		}
	}
	return false
}

// A repeated role label may elaborate on the immediately preceding title.
// Never discard a stand-alone heading from a separate job block.
func repeatedCaption(a, b *section) bool {
	if b.skip || a.heading.Parent == nil || b.heading.Parent == nil {
		return false
	}
	if isHeading(a.heading) && strings.HasPrefix(strings.ToLower(b.name), strings.ToLower(a.name)+" ") {
		next := adjacentElement(a.heading, true)
		if next == nil || (next != b.heading && next != b.heading.Parent) || !strings.HasPrefix(strings.ToLower(visible(next)), "role:") {
			return false
		}
		return true
	}
	return a.heading.Data == "span" && a.heading.Parent.Data == "a" && b.heading.Parent == a.heading.Parent && isHeading(b.heading) && len(strings.Fields(a.name)) == 1 && strings.Contains(" "+strings.ToLower(b.name)+" ", " "+strings.ToLower(a.name)+" ")
}

// A list can advertise the number of positions rather than the number of
// descriptions. Reconcile only when every entry carries one explicit count.
func countedVacancies(posts []platform.Posting, total int) bool {
	sum := 0
	for _, p := range posts {
		count := 0
		for line := range strings.SplitSeq(p.DescriptionPlain, "\n") {
			if m := vacancyCount.FindStringSubmatch(clean(line)); m != nil {
				if count != 0 {
					return false
				}
				count, _ = strconv.Atoi(m[2])
			}
		}
		if count == 0 {
			return false
		}
		sum += count
	}
	return sum == total
}
