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
	root, heading *html.Node
	info          titleInfo
	link          string
	optional      bool // Apply action, as opposed to a description link
	whole         bool
	repeat        bool // the same role is also rendered in another list layout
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
	if link == "" || !strings.EqualFold(u.Host, base.Host) || badPath.MatchString(u.Path) || normalize.ApplyURL(link) == normalize.ApplyURL(raw) || page && formPath.MatchString(u.Path) {
		link = ""
	}
	if link == "" && (titleLink || overlay) {
		return jobCard{}
	}
	start := a.Parent
	if whole {
		start = a
	}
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
			if other || ignored(v) {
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
			if info.title != "" {
				if page && len(strong) > 0 && cardTitleKey(strong[0].info.title) == cardTitleKey(info.title) {
					return false
				}
				strong = append(strong, jobCard{root: n, heading: v, info: info, link: link, optional: optional || whole, whole: whole})
			} else if possibleShortTitle(v.Data, value, page) {
				weak = append(weak, jobCard{root: n, heading: v, info: titleInfo{title: value}, link: link, optional: optional || whole, whole: whole})
			}
			return false
		})
		if other || len(strong) > 1 {
			return jobCard{}
		}
		if len(strong) == 1 {
			if titleLink && cardTitleKey(strong[0].info.title) != cardTitleKey(labelTitle) {
				return jobCard{}
			}
			if overlay && !cardFacts(n) {
				return jobCard{}
			}
			return strong[0]
		}
		if len(weak) == 1 && !titleLink && !overlay && cardFacts(n) {
			return weak[0]
		}
		if whole || n.Data == "li" || n.Data == "article" || n.Data == "tr" {
			break
		}
	}
	return jobCard{}
}

// A repeated destination can be an alternate layout of one vacancy or
// a common action for distinct jobs. Conflicting local facts rule out reuse.
func sameCard(a, b jobCard) bool {
	if cardTitleKey(a.info.title) != cardTitleKey(b.info.title) {
		return false
	}
	facts := func(c jobCard) (string, string) {
		s := sections(c.root, false, nil)[0]
		text := s.body.String()
		locs := sectionLocations(text, s.place, c.info.place)
		return strings.Join(locs, "|"), detailYears.FindString(text)
	}
	placeA, expA := facts(a)
	placeB, expB := facts(b)
	compatible := func(x, y string) bool { return x == "" || y == "" || strings.EqualFold(x, y) }
	return compatible(placeA, placeB) && compatible(expA, expB)
}

func pageCards(root *html.Node, raw string) map[*html.Node]jobCard {
	found := map[*html.Node]jobCard{}
	var order []*html.Node
	walk(root, func(n *html.Node) bool {
		if ignored(n) {
			return false
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			if c := findCard(n, raw, true); c.heading != nil {
				old, ok := found[c.heading]
				if !ok {
					order = append(order, c.heading)
				}
				if !ok || old.link == "" || c.link != "" && !c.optional {
					found[c.heading] = c
				}
			}
			return false
		}
		return true
	})
	// A featured card and its ordinary row can repeat one job. If distinct
	// titles point at the same destination, none owns it.
	owners := map[string]jobCard{}
	for _, h := range order {
		c := found[h]
		if c.link == "" {
			continue
		}
		key := normalize.ApplyURL(c.link)
		if old, ok := owners[key]; !ok {
			owners[key] = c
		} else if old.root != nil && !sameCard(old, c) {
			owners[key] = jobCard{}
		}
	}
	seen := map[string]bool{}
	for _, h := range order {
		c := found[h]
		key := normalize.ApplyURL(c.link)
		if owners[key].root == nil {
			c.optional = true
			c.link = ""
		} else {
			c.repeat = seen[key]
			seen[key] = true
		}
		found[h] = c
	}
	return found
}

// Discard recommendation panels before checking duties, application
// evidence, or dates. Reject a second independent job heading instead of
// concatenating two vacancies into one successful detail.
func scopeDetail(root *html.Node, title string) bool {
	var remove []*html.Node
	valid := true
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if ignored(n) {
			return false
		}
		if n.Data == "h1" || n.Data == "h2" || n.Data == "h3" || n.Data == "h4" {
			if info := parseTitle(visible(n)); info.title != "" && !titlesMatch(info.title, title) {
				valid = false
			}
		}
		if platform.OtherJobs(n, title) {
			remove = append(remove, n)
			return false
		}
		return true
	})
	for _, n := range remove {
		n.Parent.RemoveChild(n)
	}
	return valid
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
