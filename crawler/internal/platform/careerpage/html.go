package careerpage

import (
	"bytes"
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
	chrome  = regexp.MustCompile(`(?i)(^|[ _-])(footer|address|navbar|menu|testimonial[s]?|testi[-_]?box|car_testi|testi-(?:name|role|des|quote|content)|team-member|staff-profile|blog-post|course-card|cookie|breadcrumb|social-share)([ _-]|$)`)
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
	case "script", "style", "svg", "noscript", "footer", "address", "nav", "head", "template", "aside":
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
	name, place string
	body        strings.Builder
	action      bool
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

func sections(root *html.Node, split bool) []*section {
	s := &section{}
	all := []*section{s}
	walk(root, func(n *html.Node) bool {
		if ignored(n) || n.Type == html.ElementNode && n.Data == "header" && attr(n, "role") == "banner" {
			return false
		}
		if n.Type == html.TextNode {
			if prev := n.PrevSibling; prev != nil && prev.Type == html.ElementNode {
				switch prev.Data {
				case "h1", "h2", "h3", "h4", "h5", "h6", "p", "div", "section", "li", "summary":
					s.body.WriteByte('\n')
				}
			}
			s.body.WriteString(strings.TrimSpace(n.Data))
			s.body.WriteByte(' ')
			return false
		}
		if n.Type != html.ElementNode {
			return true
		}
		if s.place == "" && locationTag.MatchString(attr(n, "class")+" "+attr(n, "itemprop")) {
			if value := cleanLocation(visible(n)); value != "" {
				s.place = value
			}
		}
		if hasAction(n) {
			s.action = true
		}
		if split && heading.MatchString(n.Data) && simple(n) {
			if t := title(visible(n)); t != "" {
				prevAction := s.action
				s = &section{name: t}
				for v := range n.Descendants() {
					if v.Type == html.ElementNode && hasAction(v) {
						if prevAction || v != n {
							s.action = true
						}
					}
				}
				all = append(all, s)
				return false
			}
		}
		switch n.Data {
		case "br", "p", "div", "li", "section", "tr", "h1", "h2", "h3", "h4", "h5", "h6", "button", "summary":
			s.body.WriteByte('\n')
		}
		return true
	})
	return all
}

func simple(n *html.Node) bool {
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

func sectionLocation(text, place, headingName string) string {
	if loc := location(text); loc != "" {
		return loc
	}
	if loc := cleanLocation(place); loc != "" {
		return loc
	}
	for _, line := range strings.Split(text, "\n") {
		line = clean(line)
		if line == "" || len(line) >= 60 || duties.MatchString(line) || apply.MatchString(line) || locationLine.MatchString(line) || nonPlaceExact.MatchString(line) {
			continue
		}
		if loc := cleanLocation(city.FindString(line)); loc != "" {
			return loc
		}
	}
	return cleanLocation(city.FindString(headingName))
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

func inline(body []byte, raw string) (platform.Result, error) {
	var out platform.Result
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return out, platform.ErrInvalidPortal
	}
	if nonCareer(root) {
		return out, platform.ErrInvalidPortal
	}
	parts := sections(root, true)
	pageApply := hasPageApply(parts)
	for _, s := range parts[1:] {
		text := strings.TrimSpace(s.body.String())
		loc := sectionLocation(text, s.place, s.name)
		hasEvidence := duties.MatchString(text) || experienceCue.MatchString(text) || jobTypeCue.MatchString(text) || loc != ""
		if !hasEvidence || (!pageApply && !s.action && !apply.MatchString(text)) {
			out.Truncated = true
			continue
		}
		p := platform.Posting{Title: s.name, ApplyURL: raw, SharedApply: true, DescriptionPlain: text}
		locate(&p, loc)
		identify(&p)
		out.Postings = append(out.Postings, p)
	}
	if len(out.Postings) == 0 && (len(parts) > 1 || !empty.MatchString(parts[0].body.String())) {
		return out, platform.ErrInvalidPortal
	}
	meta := pagination(root, raw)
	out.Truncated = out.Truncated || meta.partial || len(meta.next) > 0 || meta.total > len(out.Postings)
	return out, nil
}

type listing struct {
	jobs           []platform.Posting
	fromSlug       map[string]bool
	next           []string
	total          int
	partial, empty bool
}

func nonCareer(root *html.Node) bool {
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && (n.Data == "title" || n.Data == "h1") && nonJobPage.MatchString(visible(n)) {
			return true
		}
	}
	return false
}

func pagination(root *html.Node, raw string) listing {
	var l listing
	base, _ := url.Parse(raw)
	text := visible(root)
	l.empty = empty.MatchString(text)
	for _, m := range totals.FindAllStringSubmatch(text, -1) {
		count, _ := strconv.Atoi(m[1] + m[2])
		l.total = max(l.total, count)
	}
	walk(root, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if n.Data == "script" || n.Data == "footer" {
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

func jobLinks(body []byte, raw string) listing {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return listing{}
	}
	if nonCareer(root) {
		return listing{}
	}
	l := pagination(root, raw)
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
		t, loc, entry, fromSlug := card(n, raw, link)
		if t == "" {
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
		p := platform.Posting{Title: t, ApplyURL: link, SourceJobID: id, ListSignature: digest(link, t, loc, entry)}
		locate(&p, loc)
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
func card(n *html.Node, raw, link string) (string, string, string, bool) {
	entry := visible(n)
	t := title(entry)
	var name, loc string
	inspect := func(root *html.Node) {
		var spanCand string
		walk(root, func(v *html.Node) bool {
			if ignored(v) {
				return false
			}
			if v.Type != html.ElementNode {
				return true
			}
			class := strings.ToLower(attr(v, "class"))
			if loc == "" && locationTag.MatchString(class) {
				loc = cleanLocation(visible(v))
			}
			if name == "" && (strings.HasPrefix(v.Data, "h") || strings.Contains(class, "title") || strings.Contains(class, "role") || v.Data == "strong" || v.Data == "b") {
				name = title(visible(v))
			} else if spanCand == "" && v.Data == "span" {
				spanCand = title(visible(v))
			}
			return true
		})
		if name == "" {
			name = spanCand
		}
	}
	inspect(n)
	generic := entry == "" || genericCTA.MatchString(entry)
	if t == "" && name == "" && !generic {
		return "", "", "", false
	}
	if name == "" {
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
			if name != "" || loc != "" {
				break
			}
		}
	}
	if name != "" {
		t = name
	}
	fromSlug := false
	if t == "" && generic {
		if st := slugTitle(link); st != "" {
			t = st
			fromSlug = true
		}
	}
	if loc == "" && len(entry) < 180 {
		loc = cleanLocation(city.FindString(entry))
	}
	return t, loc, entry, fromSlug
}

func detailTitle(root *html.Node, listTitle string) string {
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
			if cand := title(raw); cand != "" && titlesMatch(cand, listTitle) {
				return cand
			}
		}
	}
	return ""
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

func proveDetail(p *platform.Posting, body []byte, fromSlug bool) bool {
	raw := string(body)
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return false
	}
	if nonCareer(root) {
		return false
	}
	s := sections(root, false)[0]
	text := strings.TrimSpace(s.body.String())
	hasDetailApply := apply.MatchString(text) || s.action || asideHasAction(root)
	if jobMarkup.MatchString(raw) {
		jobs, broken := jsonld.ParseJobPostings(raw, p.ApplyURL, time.Now())
		if !broken && len(jobs) == 1 {
			d := jobs[0]
			dt := clean(normalize.Title(d.Title))
			if dt != "" && titlesMatch(dt, p.Title) && duties.MatchString(d.DescriptionPlain) && platform.ValidOwnPageURL(d.ApplyURL) &&
				(hasDetailApply || apply.MatchString(d.DescriptionPlain) || explicitJobURL(root, p.ApplyURL, d.ApplyURL)) {
				d.Title = dt
				d.SourceJobID, d.ListSignature = p.SourceJobID, p.ListSignature
				var locs []platform.Location
				for _, loc := range d.Locations {
					if c := cleanLocation(loc.Text); c != "" {
						loc.Text = c
						locs = append(locs, loc)
					} else if loc.City != "" || loc.Country != "" {
						loc.Text = ""
						locs = append(locs, loc)
					}
				}
				if len(locs) > 0 {
					d.Locations = locs
				} else {
					d.Locations = p.Locations
				}
				*p = d
				return true
			}
		}
	}
	if !hasDetailApply {
		return false
	}
	loc := sectionLocation(text, s.place, p.Title)
	if !duties.MatchString(text) && !(experienceCue.MatchString(text) && (len(text) > 120 || loc != "")) {
		return false
	}
	dt := detailTitle(root, p.Title)
	if fromSlug && dt == "" {
		return false
	}
	if dt != "" {
		p.Title = dt
	}
	p.DescriptionPlain = text
	if loc != "" {
		locate(p, loc)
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
