package careerpage

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

var detailButton = regexp.MustCompile(`(?i)^(?:(?:view|show|read|learn|know|see)(?: (?:job|role|position|more|full|description|details?)){1,3}|details?|more)\s*[→›»]*$`)
var applyButton = regexp.MustCompile(`(?i)^(?:view\s*(?:and|&)\s*)?apply(?:\s+now)?\s*[→›»↗]*$`)
var formPath = regexp.MustCompile(`(?i)/(?:apply(?:[-_]?(?:now|online))?|(?:job[-_]?)?application(?:[-_]?form)?|(?:apply|job|candidate|career)[-_]?form|forms?|login|log[-_]?in|sign[-_]?in|register|registration|submit[-_]?(?:resume|cv)|upload[-_]?(?:resume|cv))(?:\.[a-z0-9]+)?(?:/|$)`)
var shortTitle = regexp.MustCompile(`^[\pL][\pL\d.+#-]{0,29}$`)

type jobCard struct {
	previewOnly   bool // matched title and labelled experience moved to its dialog
	root, heading *html.Node
	info          titleInfo
	link          string
	optional      bool // Apply action, as opposed to a description link
	whole         bool
	alternate     bool // www variant used for comparison only
	labelled      bool // title and application verified together in a local panel
	bounded       bool // complete entry with a known end, including inline content
}

// A card supplies a real title. Slug discovery's word overlap would also
// accept a different seniority, specialty or level here.
func cardTitleKey(title string) string {
	title = strings.ReplaceAll(strings.ToLower(normalize.Title(title)), "&", "and")
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#' {
			return r
		}
		return -1
	}, title)
}

var pageDetailButton = regexp.MustCompile(`(?i)^(?:more details?|job description|(?:learn|read|know|view) more (?:and|&) apply|view (?:job )?description)\s*[→›»↗]*$`)
var compactTitle = regexp.MustCompile(`^[\pL][\pL\d.+#-]{0,29}(?: [\pL\d.+#-]{1,20}){1,3}$`)

var (
	descriptionLabel = regexp.MustCompile(`(?i)^(?:full\s+)?(?:job|role|position)\s+descriptions?\s*:?$`)
	filterClass      = regexp.MustCompile(`(?i)(?:^|[ _-])(?:filters?|categories|category|facets?|state-tile|listbox|option)(?:[ _-]|$)`)
	filterQuery      = regexp.MustCompile(`(?i)(?:^|&)(?:state|category|department|location|filter|city)(?:_?id)?=`)
)

// A category chip can sit closer to the Details action than the title.
// Do not treat the options, their list or a filter destination as headings.
func filterControl(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	if n.Data == "option" || attr(n, "data-filter") != "" || filterClass.MatchString(attr(n, "role")) {
		return true
	}
	if filterClass.MatchString(attr(n, "class")+" "+attr(n, "id")) && (n.Data == "form" || n.Data == "a" || n.Data == "button" || simple(n)) {
		return true
	}
	if n.Data == "a" {
		_, query, _ := strings.Cut(attr(n, "href"), "?")
		return filterQuery.MatchString(query)
	}
	return false
}

func filterHeading(n *html.Node) bool {
	if filterControl(n) {
		return true
	}
	for parent := range n.Ancestors() {
		if parent.Data == "body" || parent.Data == "main" {
			break
		}
		if filterControl(parent) || attr(parent, "aria-live") != "" && parent.Parent != nil && isHeading(parent.Parent) {
			return true
		}
	}
	for child := range n.Descendants() {
		if filterControl(child) {
			return true
		}
	}
	return false
}

func independentFacts(c jobCard) bool {
	text := strings.Replace(visible(c.root), visible(c.heading), "", 1)
	return jobTypeCue.MatchString(text) || hasKnownPlace(text) || detailYears.MatchString(text) || experienceCue.MatchString(text)
}

func cardFacts(n *html.Node) bool {
	text := visible(n)
	return jobTypeCue.MatchString(text) || locationTag.MatchString(text) || hasKnownPlace(text) || experienceCue.MatchString(text)
}

func possibleShortTitle(tag, value string, page bool) bool {
	switch tag {
	case "div", "h2", "h3", "h4", "strong", "span":
	default:
		return false
	}
	return (shortTitle.MatchString(value) || page && compactTitle.MatchString(value)) &&
		!trailingExpParen.MatchString(value) && !isPurePlace(value) && !isNonJobTitle(value) &&
		!locationTag.MatchString(value) && !jobTypeCue.MatchString(value) && !genericCTA.MatchString(value)
}

// The smallest common ancestor must contain one action and one title.
// Never widen the search through another action, or through a list boundary.
func findCard(a *html.Node, raw string, page bool) jobCard {
	label := visible(a)
	optional := page && applyButton.MatchString(label)
	detail := detailButton.MatchString(label) || page && pageDetailButton.MatchString(label)
	whole := page && !optional && !detail && label != "" && !simple(a)
	labelTitle := parseTitle(label).title
	titleLink := page && !optional && !detail && !whole && labelTitle != ""
	overlay := page && label == ""
	if !optional && !whole && !detail && !titleLink && !overlay {
		return jobCard{}
	}
	href := strings.ToLower(attr(a, "href"))
	link := resolve(raw, attr(a, "href"))
	if !whole && (href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "javascript:") || link == raw) {
		return jobCard{}
	}
	base, _ := url.Parse(raw)
	u, _ := url.Parse(link)
	alternate := false
	if page && (link == "" || !strings.EqualFold(u.Host, base.Host)) {
		// A www variant can identify another rendering. It cannot authorize a
		// new destination: pageCards requires a matching same-origin link.
		if v, err := base.Parse(attr(a, "href")); err == nil && (v.Scheme == "http" || v.Scheme == "https") && !strings.EqualFold(v.Host, base.Host) &&
			strings.TrimPrefix(strings.ToLower(v.Host), "www.") == strings.TrimPrefix(strings.ToLower(base.Host), "www.") {
			v.Host = base.Host
			link = resolve(raw, v.String())
			u, _ = url.Parse(link)
			alternate = true
		}
	}
	download := page && detail && link != "" && documentPath.MatchString(u.Path)
	if link == "" || page && strings.EqualFold(u.Path, "/cdn-cgi/l/email-protection") || !strings.EqualFold(u.Host, base.Host) || badPath.MatchString(u.Path) || normalize.ApplyURL(link) == normalize.ApplyURL(raw) || page && formPath.MatchString(u.Path) {
		link = ""
	}
	if link == "" && (titleLink || overlay) {
		return jobCard{}
	}
	start := a.Parent
	if whole {
		start = a
	}
	// A short category beside More Details must yield to a real
	// heading in the other column of the same card.
	var fallback jobCard
	for n, i := start, 0; n != nil && i < 7; n, i = n.Parent, i+1 {
		if n.Data == "body" || n.Data == "main" || n.Data == "html" || ignored(n) {
			break
		}
		var strong, weak []jobCard
		other := false
		walk(n, func(v *html.Node) bool {
			if v == a && !titleLink {
				return whole
			}
			if other || ignored(v) || page && filterControl(v) {
				return false
			}
			if v.Type != html.ElementNode {
				return true
			}
			if v.Data == "a" && v != a && attr(v, "href") != "" {
				// A description link outranks a separate application action.
				if page && (detail || titleLink) && applyButton.MatchString(visible(v)) {
					return false
				}
				// Image and button anchors often repeat the exact destination.
				other = link == "" || normalize.ApplyURL(resolve(raw, attr(v, "href"))) != normalize.ApplyURL(link)
				if other || !page || parseTitle(visible(v)).title == "" {
					return false
				}
			}
			if !heading.MatchString(v.Data) || !simple(v) {
				return true
			}
			value := visible(v)
			info := parseTitle(value)
			if page && (filterHeading(v) || bracketCount.MatchString(info.title)) {
				return false
			}
			if info.title != "" {
				if page && len(strong) > 0 && cardTitleKey(strong[0].info.title) == cardTitleKey(info.title) {
					return false
				}
				strong = append(strong, jobCard{root: n, heading: v, info: info, link: link, alternate: alternate, optional: optional || whole, whole: whole})
			} else if possibleShortTitle(v.Data, value, page) && (!page || !descriptionLabel.MatchString(value) && !genericHeading.MatchString(value) && !duties.MatchString(value)) {
				weak = append(weak, jobCard{root: n, heading: v, info: titleInfo{title: value}, link: link, alternate: alternate, optional: optional || whole, whole: whole})
			}
			return false
		})
		if other || len(strong) > 1 {
			return fallback
		}
		if len(strong) == 1 {
			if titleLink && cardTitleKey(strong[0].info.title) != cardTitleKey(labelTitle) {
				return jobCard{}
			}
			if overlay && !independentFacts(strong[0]) {
				return jobCard{}
			}
			c := strong[0]
			c.bounded = page && (download || n.Data == "article" || n.Data == "li" || n.Data == "tr")
			return c
		}
		if len(weak) == 1 && !titleLink && !overlay {
			if !page && cardFacts(n) {
				return weak[0]
			}
			if download && isHeading(weak[0].heading) && shortWithFacts(weak[0].heading, weak[0].info.title, n) {
				c := weak[0]
				c.bounded = true
				return c
			}
			if page && link != "" && fallback.heading == nil && independentFacts(weak[0]) {
				fallback = weak[0]
			}
		}
		if whole || n.Data == "li" || n.Data == "article" || n.Data == "tr" {
			break
		}
	}
	return fallback
}

func pageCards(root *html.Node, raw string) map[*html.Node]jobCard {
	found := map[*html.Node]jobCard{}
	direct := map[string]string{}

	walk(root, func(n *html.Node) bool {
		if ignored(n) || filterControl(n) {
			return false
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			if c := findCard(n, raw, true); c.heading != nil {
				if c.link != "" && !c.alternate {
					direct[cardURLKey(c.link)] = c.link
				}
				old, ok := found[c.heading]
				// A later form action supplies no destination. Keep the
				// boundary established by the local description control.
				if !ok || old.link == "" && !old.bounded || c.link != "" && (old.link == "" || !c.optional) {
					found[c.heading] = c
				}
			}
			return false
		}
		return true
	})
	for h, c := range found {
		if c.alternate {
			c.link = direct[cardURLKey(c.link)]
			found[h] = c
		}
	}
	return found
}

// Employment paths describe the advertised role, even when one of the
// employment types (such as an internship) can also be a standalone title.
var employmentPath = regexp.MustCompile(`(?i)^(?:internship|apprenticeship|contract|part[- ]time)[- ]to[- ](?:full[- ]time|permanent)(?: (?:opportunity|conversion|employment))?$`)

// Only inspect surrounding furniture when a competing heading would
// otherwise reject the detail. Remove the whole panel so its actions and
// text cannot prove the selected job.
func nonJobPanel(h *html.Node, label string) *html.Node {
	for n := range h.Ancestors() {
		switch n.Data {
		case "body", "main", "article":
			return nil
		case "ul":
			if strings.Contains(" "+attr(n, "class")+" ", " nav ") {
				return n
			}
		case "a":
			if u, err := url.Parse(attr(n, "href")); err == nil && strings.Contains(u.Path, "/articles/") {
				return n
			}
		}
		if attr(n, "role") == "dialog" && strings.HasSuffix(strings.ToLower(label), " assistant") {
			return n
		}
	}
	return nil
}

// Discard recommendation panels before checking duties, application
// evidence, or dates. Reject a second independent job heading instead of
// concatenating two vacancies into one successful detail.
func scopeDetail(root *html.Node, title string) bool {
	remove := map[*html.Node]bool{}
	valid, matched := true, false
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if remove[n] || ignored(n) || n.Data == "header" && attr(n, "role") == "banner" {
			return false
		}
		if n.Data == "h1" || n.Data == "h2" || n.Data == "h3" || n.Data == "h4" {
			label := visible(n)
			if matched && employmentPath.MatchString(label) {
				return false
			}
			if info := parseTitle(label); info.title != "" {
				if titlesMatch(info.title, title) {
					matched = true
				} else if panel := nonJobPanel(n, label); panel != nil {
					remove[panel] = true
					return false
				} else if matched && linkedHeading(n) {
					// A link to the next vacancy ends this section. Its
					// following text must not supply duties or an action.
					for v := n; v != nil; v = v.NextSibling {
						remove[v] = true
					}
					return false
				} else {
					valid = false
				}
			}
		}
		if platform.OtherJobs(n, title) && !ownsDetailHeading(n, title) {
			remove[n] = true
			return false
		}
		return true
	})
	for n := range remove {
		n.Parent.RemoveChild(n)
	}
	return valid
}

func linkedHeading(n *html.Node) bool {
	for v := range n.Descendants() {
		if v.Type == html.ElementNode && v.Data == "a" && attr(v, "href") != "" && visible(v) == visible(n) {
			return true
		}
	}
	return false
}

// OtherJobs compares the first child's raw label. A location or experience
// suffix can make the selected role look like a different vacancy. Recheck
// with the displayed spelling so explicit recommendation panels still win.
func ownsDetailHeading(n *html.Node, title string) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		if !isHeading(c) && c.Data != "strong" {
			return false
		}
		label := visible(c)
		return cardTitleKey(parseTitle(label).title) == cardTitleKey(title) && !platform.OtherJobs(n, label)
	}
	return false
}

// A title link may have a sibling publication time. Stop at the smallest
// semantic card and require its only link to be this one.
func listDateRoot(a *html.Node) *html.Node {
	for n, depth := a.Parent, 0; n != nil && depth < 4; n, depth = n.Parent, depth+1 {
		if n.Data == "body" || n.Data == "main" || n.Data == "html" {
			break
		}
		if n.Data != "article" && n.Data != "li" && n.Data != "tr" && !strings.Contains(strings.ToLower(attr(n, "class")), "card") {
			continue
		}
		for v := range n.Descendants() {
			if v.Type == html.ElementNode && v != a && v.Data == "a" {
				return a
			}
		}
		return n
	}
	return a
}
