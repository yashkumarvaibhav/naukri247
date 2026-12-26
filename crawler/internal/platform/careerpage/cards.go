package careerpage

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

var detailButton = regexp.MustCompile(`(?i)^(?:(?:view|show|read|learn|know|see)(?: (?:job|role|position|more|full|description|details?)){1,3}|details?|more)\s*[→›»]*$`)
var shortTitle = regexp.MustCompile(`^[\pL][\pL\d.+#-]{0,29}$`)

type jobCard struct {
	root, heading *html.Node
	info          titleInfo
	link          string
}

// The smallest common ancestor must contain one action and one title.
// Never widen the search through another action, or through a list boundary.
func findCard(a *html.Node, raw string) jobCard {
	if !detailButton.MatchString(visible(a)) {
		return jobCard{}
	}
	href := strings.ToLower(attr(a, "href"))
	link := resolve(raw, attr(a, "href"))
	if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "javascript:") || link == raw {
		return jobCard{}
	}
	base, _ := url.Parse(raw)
	u, _ := url.Parse(link)
	if link == "" || !strings.EqualFold(u.Host, base.Host) || badPath.MatchString(u.Path) {
		link = ""
	}
	for n, i := a.Parent, 0; n != nil && i < 7; n, i = n.Parent, i+1 {
		if n.Data == "body" || n.Data == "main" || n.Data == "html" || ignored(n) {
			break
		}
		var strong, weak []jobCard
		other := false
		walk(n, func(v *html.Node) bool {
			if other || v == a || ignored(v) {
				return false
			}
			if v.Type != html.ElementNode {
				return true
			}
			if v.Data == "a" && attr(v, "href") != "" {
				other = true
				return false
			}
			if !heading.MatchString(v.Data) || !simple(v) {
				return true
			}
			value := visible(v)
			info := parseTitle(value)
			if info.title != "" {
				strong = append(strong, jobCard{n, v, info, link})
			} else if (v.Data == "div" || v.Data == "h2" || v.Data == "h3" || v.Data == "h4" || v.Data == "strong" || v.Data == "span") && shortTitle.MatchString(value) && !isPurePlace(value) && !isNonJobTitle(value) && !locationTag.MatchString(value) && !jobTypeCue.MatchString(value) && !genericCTA.MatchString(value) {
				weak = append(weak, jobCard{n, v, titleInfo{title: value}, link})
			}
			return false
		})
		if other || len(strong) > 1 {
			return jobCard{}
		}
		if len(strong) == 1 {
			return strong[0]
		}
		if len(weak) == 1 && (jobTypeCue.MatchString(visible(n)) || locationTag.MatchString(visible(n)) || hasKnownPlace(visible(n)) || experienceCue.MatchString(visible(n))) {
			return weak[0]
		}
		if n.Data == "li" || n.Data == "article" || n.Data == "tr" {
			break
		}
	}
	return jobCard{}
}

func pageCards(root *html.Node, raw string) map[*html.Node]jobCard {
	found := map[*html.Node]jobCard{}
	walk(root, func(n *html.Node) bool {
		if ignored(n) {
			return false
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			if c := findCard(n, raw); c.heading != nil {
				found[c.heading] = c
			}
			return false
		}
		return true
	})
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
