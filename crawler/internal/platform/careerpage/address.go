package careerpage

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

// Treat a leading arrow like the existing trailing decoration, but only
// for an independent Apply action and only as a candidate for full proof.
func arrowAction(a *html.Node, raw, label string) jobCard {
	cleaned := strings.TrimSpace(strings.TrimLeft(label, "→›»↗"))
	if cleaned == label || !applyButton.MatchString(cleaned) || !simple(a) {
		return jobCard{}
	}
	c := matchCard(a, raw, cleaned, true)
	c.linkOnly = true
	return c
}

// Include links outside recognized job cards, even in an aside. A
// normalized address used there cannot independently identify this role.
func addressUses(root *html.Node, raw string) map[string]int {
	uses := map[string]int{}
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && n.Data == "a" {
			if target := resolve(raw, attr(n, "href")); target != "" {
				uses[cardURLKey(target)]++
			}
		}
	}
	return uses
}

func uniqueActions(root *html.Node, raw string, extra []jobCard) map[*html.Node]jobCard {
	if len(extra) == 0 {
		return nil
	}
	uses := addressUses(root, raw)
	result := map[*html.Node]jobCard{}
	for _, c := range extra {
		if _, seen := result[c.heading]; seen || uses[cardURLKey(c.link)] != 1 {
			result[c.heading] = jobCard{}
			continue
		}
		result[c.heading] = c
	}
	return result
}

func (s Source) canAttach(parts []*section, p platform.Posting, link string) bool {
	if link == "" {
		return false
	}
	key := cardURLKey(link)
	if id, ok := s.byURL[key]; ok && id != p.SourceJobID {
		return false
	}
	if old := s.byID[p.SourceJobID]; old != "" && old != key {
		return false
	}
	count := 0
	for _, part := range parts {
		if cardTitleKey(part.name) == cardTitleKey(p.Title) {
			count++
		}
	}
	return count == 1
}

var (
	rolePath  = regexp.MustCompile(`^/(?:about/)?(?:jobs?|careers?|openings?|positions?)/(?:[0-9]+/)?$`)
	roleSlug  = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)+$`)
	slugBreak = regexp.MustCompile(`[\s./(),–—-]+`)
)

// An exact final segment alone is insufficient. Require an independent
// heading and the same title on the anchor, plus local employment facts.
// Only simple root slugs and job paths qualify. No opaque suffixes,
// fragments, technical symbols lost to slugification or tracking queries.
func exactAddress(c jobCard, p platform.Posting, uses map[string]int) bool {
	if c.root == nil || c.linkOnly || c.alternate || len(p.Locations) == 0 {
		return false
	}
	u, err := url.Parse(c.link)
	if err != nil || u.RawQuery != "" || u.ForceQuery || u.RawPath != "" {
		return false
	}
	path := strings.TrimSuffix(strings.ToLower(u.Path), "/")
	i := strings.LastIndexByte(path, '/')
	if i < 0 || i > 0 && !rolePath.MatchString(path[:i+1]) {
		return false
	}
	key := cardTitleKey(p.Title)
	slug := path[i+1:]
	if !roleSlug.MatchString(slug) || strings.Trim(slugBreak.ReplaceAllString(strings.ToLower(p.Title), "-"), "-") != slug || !role.MatchString(p.Title) {
		return false
	}
	heading, named := false, false
	anchors := 0
	for n := range c.root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if isHeading(n) {
			label := visible(n)
			if cardTitleKey(label) == key {
				heading = true
			} else if parseTitle(label).title != "" {
				return false
			}
		}
		if n.Data != "a" {
			continue
		}
		anchors++
		ref := attr(n, "href")
		if strings.ContainsAny(ref, "#?") || resolve(p.ApplyURL, ref) != c.link {
			return false
		}
		if v := attr(n, "title"); v != "" && cardTitleKey(v) != key {
			return false
		}
		text := visible(n)
		if cardTitleKey(text) != key && !applyButton.MatchString(text) && !detailButton.MatchString(text) && !pageDetailButton.MatchString(text) {
			return false
		}
		named = named || cardTitleKey(text) == key || cardTitleKey(attr(n, "title")) == key
	}
	return heading && named && anchors == uses[cardURLKey(c.link)]
}
