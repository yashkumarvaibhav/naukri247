package enterprise

import (
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	dom "golang.org/x/net/html"
)

// A forward can change the public URL number. The employer's requisition
// can differ from both public numbers and is never a substitute for a URL.
type sfDateScope struct {
	job         *platform.Posting
	base        *url.URL
	destination string
}

func sfScope(p *platform.Posting, address string) sfDateScope {
	base, err := url.Parse(address)
	if err != nil {
		base = &url.URL{}
	}
	id, _, _ := sfJobPathParts(base.Path)
	return sfDateScope{p, base, id}
}

func (s sfDateScope) matchesURL(raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	u, err := s.base.Parse(strings.TrimSpace(raw))
	if err != nil || u.User != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, s.base.Host) {
		return false
	}
	id, _, ok := sfJobPathParts(u.Path)
	return ok && (id == s.job.SourceJobID || id == s.destination)
}

func (s sfDateScope) matchesID(id string) bool {
	id, _ = sfNumberLocale(strings.TrimSpace(id))
	return id != "" && (id == s.job.SourceJobID || id == s.destination || id == s.job.RequisitionID)
}

var sfHiddenStyle = regexp.MustCompile(`(?i)(?:^|;)\s*(?:display\s*:\s*none|visibility\s*:\s*hidden)\b`)

func (s sfDateScope) blocked(n *dom.Node) bool {
	switch n.Data {
	case "aside", "nav", "footer", "template", "noscript", "style", "address":
		return true
	}
	for _, a := range n.Attr {
		switch a.Key {
		case "hidden":
			return true
		case "aria-hidden":
			if strings.EqualFold(strings.TrimSpace(a.Val), "true") {
				return true
			}
		case "style":
			if sfHiddenStyle.MatchString(a.Val) {
				return true
			}
		case "data-job-id", "data-jobid", "data-requisition-id":
			if a.Val != "" && !s.matchesID(a.Val) {
				return true
			}
		case "itemid", "data-job-url":
			if strings.Contains(a.Val, "/job/") && !s.matchesURL(a.Val) {
				return true
			}
		}
	}
	return false
}

func (s sfDateScope) listField(n *dom.Node) bool {
	for a := n; a != nil; a = a.Parent {
		if s.blocked(a) || s.foreignLink(a) || sfRelated(a) {
			return false
		}
	}
	for c := range n.Descendants() {
		if c.Type == dom.ElementNode && (s.blocked(c) || s.foreignLink(c) || platform.OtherJobs(c, s.job.Title)) {
			return false
		}
	}
	return true
}

var sfRoleHeading = regexp.MustCompile(`(?i)\b(?:engineer|developer|designer|manager|analyst|consultant|architect|scientist|specialist|intern|tester|executive|lead|administrator)\b`)

// Only inspect this element's markers. A broad container can start
// with a navigation link or an unrelated heading before the selected h1.
func sfRelated(n *dom.Node) bool {
	return platform.OtherJobs(&dom.Node{Type: n.Type, Data: "span", Attr: n.Attr}, "")
}

func (s sfDateScope) foreignLink(n *dom.Node) bool {
	if n.Data != "a" && !strings.EqualFold(attr(n, "itemprop"), "url") {
		return false
	}
	raw := attr(n, "href")
	if raw == "" {
		raw = attr(n, "content")
	}
	return strings.Contains(raw, "/job/") && !s.matchesURL(raw)
}

// A section about the job can contain a role noun without naming another
// opening. Do not let the generic role-heading heuristic end the job there.
var sfSectionHeading = regexp.MustCompile(`(?i)^(?:meet |what |how |why |about |your |our |the role |life as |a day |responsibilities |requirements |skills |hiring manager\b)`)

func sfMask(n *dom.Node) {
	// Keep a boundary between adjacent fields after removing unsafe text.
	n.Type, n.Data, n.DataAtom, n.Attr = dom.ElementNode, "span", 0, nil
	n.FirstChild, n.LastChild = nil, nil
}

// Probe with the same parsers used for the final observation. A tag name,
// a template class or a word in prose cannot end a foreign card by itself.
// Never merge this scratch evidence into the selected job.
func (s sfDateScope) publicationField(n *dom.Node, locale string) bool {
	var probe platform.Posting
	probe.ScopedDates = true
	if n.Data == "script" && n.FirstChild != nil {
		// readScript filters its input for the later HTML pass. Probe a copy
		// so that explicitly identified records remain available there.
		node, body := *n, *n.FirstChild
		node.FirstChild = &body
		var jobs sfStructuredDates
		s.readScript(&node, &jobs, false)
		for _, j := range jobs.matches {
			if !j.bound {
				j.apply(&probe, locale)
			}
		}
	} else {
		sfPublicationField(n, locale, &probe)
		probe.PublicationNode(n)
	}
	return probe.PostedAt != nil || probe.DateConflict || probe.ResolveDate(probe.Observation()) != nil
}

func sfPublicationField(n *dom.Node, locale string, fields *platform.Posting) {
	if slices.Contains(strings.Fields(attr(n, "class")), "joblayouttoken-label") {
		switch strings.ToLower(strings.TrimSuffix(text(n), ":")) {
		case "date", "date posted", "posting date", "posted on", "posting start date", "job posting date", "job posted on":
			next := n.NextSibling
			for next != nil && next.Type != dom.ElementNode {
				next = next.NextSibling
			}
			if next != nil {
				v := text(next)
				fields.OfferParsedDate("sf.postingLabel", v, sfDate(v, next, locale))
			}
		}
	}
	key := attr(n, "itemprop")
	if key == "" {
		key = attr(n, "data-careersite-propertyid")
	}
	key = strings.ToLower(key)
	switch key {
	case "dateposted", "postingstartdate", "jobpostingdate":
		source := "sf." + key
		if key == "dateposted" {
			source = "sf.datePosted"
		}
		for _, v := range []string{attr(n, "content"), attr(n, "datetime"), text(n)} {
			if v == "" {
				continue
			}
			t := sfDate(v, n, locale)
			if t != nil || sfPeriod.MatchString(strings.TrimSpace(v)) {
				fields.OfferParsedDate(source, v, t)
			}
			if t != nil {
				break
			}
		}
	case "date", "postingdate":
		v := text(n)
		fields.OfferParsedDate("sf.postingLabel", v, sfDate(v, n, locale))
	}
}

// A link inside a heading can identify the entire card, including dates
// before the heading or in a different child. Walk bottom-up before any
// script or field is read. A complete card consumes its own link so it
// cannot exclude a neighbouring card or the enclosing detail.
func (s sfDateScope) maskForeignCards(n *dom.Node, inCard bool, locale string) (foreign, selected, field bool) {
	if s.blocked(n) || sfRelated(n) {
		return false, false, false
	}
	if strings.EqualFold(attr(n, "role"), "navigation") ||
		n.Data == "a" && (strings.EqualFold(attr(n, "rel"), "next") || strings.EqualFold(attr(n, "rel"), "prev")) {
		sfMask(n)
		return false, false, false
	}
	// Only a title link or explicit job URL owns sibling fields. An
	// ordinary next/previous link still has the existing local scope.
	if s.foreignLink(n) {
		return strings.EqualFold(attr(n, "itemprop"), "url") ||
			strings.EqualFold(text(n), s.job.Title), false, false
	}
	card := n.Data == "article" || n.Data == "li" || n.Data == "tr" ||
		slices.Contains(strings.Fields(attr(n, "class")), "job-card") ||
		strings.HasSuffix(attr(n, "itemtype"), "/JobPosting")
	field = s.publicationField(n, locale)
	if n.Data == "a" && s.matchesURL(attr(n, "href")) && strings.EqualFold(text(n), s.job.Title) {
		selected = true
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != dom.ElementNode {
			continue
		}
		other, own, hasField := s.maskForeignCards(c, (inCard || card) && !selected, locale)
		field = field || hasField
		foreign = foreign || other
		selected = selected || own
	}
	if n.Data == "h1" && !foreign && strings.EqualFold(text(n), s.job.Title) {
		selected = true
	}
	if !foreign || selected {
		return false, selected, field && !selected && !card
	}
	// A link and a location alone do not complete a plain card. Propagate
	// the foreign identity to the group containing its date in either order.
	group := !inCard && field && (n.Data == "div" || n.Data == "section")
	if !card && !group {
		return true, false, false
	}
	sfMask(n)
	return false, false, false
}

// The detail's non-date fields have already been extracted. Restrict all
// date passes to this DOM, including the fallback HTML and state readers.
func (s sfDateScope) prune(root *dom.Node, jobs *sfStructuredDates) {
	other := false
	for n := root.FirstChild; n != nil; n = n.NextSibling {
		if n.Type != dom.ElementNode {
			if other {
				sfMask(n)
			}
			continue
		}
		if s.blocked(n) || sfRelated(n) {
			sfMask(n)
			continue
		}
		if n.Data == "script" && n.FirstChild != nil {
			s.readScript(n, jobs, other)
			if other {
				sfMask(n)
			}
			continue
		}
		switch n.Data {
		case "h1", "h2", "h3", "h4":
			heading := text(n)
			switch {
			case platform.OtherJobs(n, s.job.Title):
				other = true
			case strings.EqualFold(heading, s.job.Title):
				if n.Data == "h1" {
					other = false
				}
			case sfSectionHeading.MatchString(heading):
				sfMask(n)
				continue
			case sfRoleHeading.MatchString(heading):
				other = true
			}
		case "main":
			if other {
				for c := range n.Descendants() {
					if c.Data == "h1" && !s.blocked(c) && strings.EqualFold(text(c), s.job.Title) {
						other = false
						break
					}
				}
			}
		}
		if s.foreignLink(n) {
			other = true
		}
		if other {
			sfMask(n)
			continue
		}
		s.prune(n, jobs)
	}
}

func sfDetailDates(doc *dom.Node, p *platform.Posting, address string) {
	scope := sfScope(p, address)
	locale := sfAddressLocale(address)
	scope.maskForeignCards(doc, false, locale)
	var jobs sfStructuredDates
	scope.prune(doc, &jobs)
	p.ScopedDates = true
	var fields platform.Posting
	for n := range doc.Descendants() {
		if n.Type != dom.ElementNode {
			continue
		}
		if n.Data == "link" && strings.EqualFold(attr(n, "rel"), "canonical") {
			href := attr(n, "href")
			if strings.Contains(href, "/job/") && !scope.matchesURL(href) {
				return
			}
			if locale == "" && scope.matchesURL(href) {
				locale = sfAddressLocale(href)
			}
		}
		sfPublicationField(n, locale, &fields)
	}
	p.MergeDate(fields)
	for _, j := range jobs.matches {
		if j.bound || len(jobs.matches) == 1 && (j.titled || jobs.total == 1) {
			j.apply(p, locale)
		}
	}
	p.JobDates(doc)
}

var sfPeriod = regexp.MustCompile(`^[0-9]{4}(-[0-9]{2})?$`)

// Keep structured jobs separate until all scripts have been read. Only
// one unbound job may rely on the page title or an anonymous detail.
type sfStructuredDates struct {
	total   int
	matches []sfStructuredDate
}

type sfStructuredDate struct {
	node          *dom.Node
	fields        map[string]any
	bound, titled bool
}

func (j sfStructuredDate) apply(p *platform.Posting, locale string) {
	raw, err := json.Marshal(j.fields)
	if err != nil {
		return
	}
	var aliases platform.PublicationAliases
	if json.Unmarshal(raw, &aliases) != nil {
		return
	}
	aliases.ApplyDates(p)
	if v, ok := j.fields["datePosted"].(string); ok {
		if t := sfDate(v, j.node, locale); t != nil {
			p.OfferParsedDate("sf.jsonld.datePosted", v, t)
		}
	}
	// Keep job-specific keys supported by the shared state reader too.
	p.PublicationFields("state.", j.fields)
}

func sfString(v any) string {
	switch v := v.(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	}
	return ""
}

// All supplied identifiers must agree. A matching title or URL alone
// cannot erase another, conflicting identifier on the same record.
func (s sfDateScope) identity(obj map[string]any) (bound, conflict bool) {
	for _, key := range []string{"url", "jobUrl", "job_url", "@id", "jobId", "jobID", "job_id", "id", "requisitionId", "requisitionID", "reqId", "jobReqId", "jobReqID", "identifier"} {
		value := obj[key]
		if value == nil || value == "" {
			continue
		}
		if identifier, ok := value.(map[string]any); key == "identifier" && ok {
			value = identifier["value"]
		}
		raw := sfString(value)
		if key == "url" || key == "jobUrl" || key == "job_url" || key == "@id" && (strings.Contains(raw, "/") || strings.HasPrefix(raw, "#")) {
			if !s.matchesURL(raw) {
				return false, true
			}
		} else if !s.matchesID(raw) {
			return false, true
		}
		bound = true
	}
	return bound, false
}

// The shared HTML pass also reads script state. Remove handled JobPostings
// and conflicting records from that input so it cannot re-admit them.
func (s sfDateScope) readScript(n *dom.Node, jobs *sfStructuredDates, requireID bool) {
	raw := strings.TrimSpace(n.FirstChild.Data)
	if _, tail, ok := strings.Cut(raw, "="); ok && strings.HasPrefix(raw, "window.") {
		raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(tail), ";"))
	}
	if !strings.HasPrefix(raw, "{") && !strings.HasPrefix(raw, "[") {
		return
	}
	var data any
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if decoder.Decode(&data) != nil {
		return
	}
	var visit func(any, int) any
	visit = func(v any, depth int) any {
		if depth > 18 {
			return nil
		}
		switch x := v.(type) {
		case []any:
			for i, child := range x {
				x[i] = visit(child, depth+1)
			}
		case map[string]any:
			typ := sfString(x["@type"])
			if typ == "JobPosting" || typ == "https://schema.org/JobPosting" {
				jobs.total++
				bound, conflict := s.identity(x)
				titled := false
				for _, key := range []string{"title", "jobTitle", "job_title", "postingTitle", "Posting_Title"} {
					if title := sfString(x[key]); title != "" {
						titled = true
						if !strings.EqualFold(title, s.job.Title) {
							return nil
						}
					}
				}
				if !conflict && (bound || !requireID && (titled || attr(n, "type") == "application/ld+json")) {
					jobs.matches = append(jobs.matches, sfStructuredDate{n, x, bound, titled})
				}
				return nil
			}
			// A generic envelope ID need not identify its nested job.
			if typ == "" && len(x) > 1 && x["id"] != nil && x["job"] != nil && x["jobTitle"] == nil && x["title"] == nil {
				delete(x, "id")
			}
			if _, conflict := s.identity(x); conflict && (typ == "" || typ == "WebPage") {
				return nil
			}
			for key, child := range x {
				switch strings.ToLower(key) {
				case "company", "companies", "organization", "employer", "hiringorganization", "template", "pagetemplate", "site", "board", "author", "publisher", "department", "brand", "navigation", "menu",
					"related", "relatedjobs", "related_jobs", "recommendedjobs", "recommended_jobs", "similarjobs", "similar_jobs", "recommendations", "recentjobs", "recent_jobs", "articles", "footer":
					delete(x, key)
				default:
					x[key] = visit(child, depth+1)
				}
			}
		}
		return v
	}
	safe, err := json.Marshal(visit(data, 0))
	if err != nil {
		n.FirstChild.Data = ""
		return
	}
	n.FirstChild.Data = string(safe)
}
