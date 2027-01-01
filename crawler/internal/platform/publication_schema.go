package platform

import (
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	dom "golang.org/x/net/html"
)

// CareerPostings holds only public JobPosting evidence, independently of
// vacancy admission and expiry. Keep all scripts together for conflict checks.
type CareerPostings struct {
	entries    []schemaJob
	canonical  string
	headings   []string
	categories []string
}

type schemaJob struct {
	title, address, raw string
	places              []string
}

func schemaString(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func schemaType(v any) bool {
	if xs, ok := v.([]any); ok {
		for _, x := range xs {
			if schemaType(x) {
				return true
			}
		}
		return false
	}
	switch schemaString(v) {
	case "JobPosting", "https://schema.org/JobPosting", "http://schema.org/JobPosting":
		return true
	}
	return false
}

func (jobs *CareerPostings) add(x map[string]any) {
	j := schemaJob{title: schemaString(x["title"]), address: schemaString(x["url"]), raw: schemaString(x["datePosted"])}
	if j.address == "" {
		j.address = schemaString(x["mainEntityOfPage"])
		if page, ok := x["mainEntityOfPage"].(map[string]any); ok {
			j.address = schemaString(page["@id"])
		}
	}
	locs, ok := x["jobLocation"].([]any)
	if !ok {
		locs = []any{x["jobLocation"]}
	}
	for _, loc := range locs {
		place, _ := loc.(map[string]any)
		addr, _ := place["address"].(map[string]any)
		if city := schemaString(addr["addressLocality"]); city != "" {
			j.places = append(j.places, city)
		}
	}
	jobs.entries = append(jobs.entries, j)
}

var (
	boardPath   = regexp.MustCompile(`(?i)^https?://[^/]+(?:/(?:jobs?|careers?|openings|vacancies)(?:\.html?)?)?/?$`)
	schemaDash  = regexp.MustCompile(` *[-–—‑] *`)
	schemaLevel = regexp.MustCompile(`(?i) *(?:- *)?\(?(?:level|grade|band) [a-z0-9]{1,4}\)?$`)
)

func schemaTitle(s string) string {
	return schemaDash.ReplaceAllString(strings.ToLower(strings.Join(strings.Fields(html.UnescapeString(s)), " ")), "-")
}

func (j schemaJob) matchesTitle(title string) bool {
	a, b := schemaTitle(title), schemaTitle(j.title)
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	a, _, _ = strings.Cut(a, " · ")
	if a == b || schemaLevel.ReplaceAllString(a, "") == b || schemaLevel.ReplaceAllString(b, "") == a {
		return true
	}
	if len(j.places) > 0 {
		suffix := schemaTitle(strings.Join(j.places, ", "))
		for _, sep := range []string{" ", ", ", "-", " | "} {
			if a == b+sep+suffix || b == a+sep+suffix {
				return true
			}
		}
	}
	return false
}

func schemaAddress(base, raw string) string {
	u, err := url.Parse(base)
	if err != nil || raw == "" {
		return ""
	}
	addr, err := u.Parse(html.UnescapeString(raw))
	if err != nil || addr.Host == "" {
		return ""
	}
	addr.Host = strings.TrimPrefix(strings.ToLower(addr.Host), "www.")
	return normalize.ApplyURL(addr.String())
}

func (jobs *CareerPostings) observe(n *dom.Node) {
	switch n.Data {
	case "link":
		if strings.EqualFold(attribute(n, "rel"), "canonical") {
			jobs.canonical = attribute(n, "href")
		}
	case "h1":
		jobs.headings = append(jobs.headings, schemaTitle(dateText(n)))
	case "span", "strong", "b":
		if n.FirstChild != nil && n.FirstChild == n.LastChild && n.FirstChild.Type == dom.TextNode && strings.EqualFold(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(n.FirstChild.Data), ":")), "Job Category") {
			label := n
			if n.Parent != nil && n.Parent.Data == "span" && n.Parent.FirstChild == n.Parent.LastChild {
				label = n.Parent
			}
			if v := factSibling(label, true); v != nil {
				jobs.categories = append(jobs.categories, schemaTitle(factText(v)))
			}
		}
	}
}

// A single canonical job can have its category as the indexed title.
// Require independent agreement on the actual heading and category.
func (jobs CareerPostings) categoryMatch(p *Posting, j schemaJob, base string) bool {
	if p.SharedApply || len(jobs.entries) != 1 || base == "" || j.address != "" || len(jobs.categories) != 1 || jobs.categories[0] != schemaTitle(p.Title) || schemaAddress(p.ApplyURL, jobs.canonical) != base {
		return false
	}
	for _, h := range jobs.headings {
		if h != "" && h == schemaTitle(j.title) {
			return true
		}
	}
	return false
}

// Apply requires one consistent calendar day across all matching entries.
// An application fragment or a common board URL cannot select one of many jobs.
func (jobs CareerPostings) Apply(p *Posting) {
	if len(jobs.entries) == 0 {
		return
	}
	base := schemaAddress(p.ApplyURL, p.ApplyURL)
	var selected Posting
	day := ""
	for _, j := range jobs.entries {
		addr := schemaAddress(p.ApplyURL, j.address)
		same := addr != "" && addr == base
		title := j.matchesTitle(p.Title)
		// Never use a landing page or a shared form as an address-only match.
		byAddress := same && !p.SharedApply && !strings.Contains(j.address, "#") && !boardPath.MatchString(base)
		if !title && !byAddress && !jobs.categoryMatch(p, j, base) {
			continue
		}
		if j.address != "" && !same && !p.SharedApply && base != "" {
			continue
		}
		t := PublicationTime(j.raw)
		if t == nil {
			continue
		}
		var candidate Posting
		candidate.OfferParsedDate("state.datePosted", j.raw, t)
		candidate.CheckCareerDay()
		if candidate.PostedAt == nil {
			continue
		}
		d := t.In(india).Format(time.DateOnly)
		if candidate.datePrecision == "day" {
			d = t.Format(time.DateOnly)
		}
		if day != "" && day != d {
			p.PostedAt = nil
			p.DateEvidence = "state.datePosted"
			p.DateConflict = true
			return
		}
		if day == "" || candidate.datePrecision == "instant" {
			selected = candidate
		}
		day = d
	}
	if day != "" {
		if p.DateEvidence == "label" || p.DateEvidence == "original.label" || p.DateEvidence == "label+reposted" || p.DateEvidence == "original.label+reposted" {
			p.PostedAt, p.DateEvidence, p.DateConflict = nil, "", false
		}
		p.MergeDate(selected)
	}
}

// Inline listings may keep all jobs in the document head, outside every card.
// Decode once per board. Only JobPosting records can date an inline job.
func InlineCareerPostings(root *dom.Node) CareerPostings {
	var jobs CareerPostings
	reader := jobState{Posting: &Posting{}, ownCareer: true, schema: &jobs}
	for n := range root.Descendants() {
		if n.Type != dom.ElementNode || n.Data != "script" || n.FirstChild == nil || !strings.EqualFold(attribute(n, "type"), "application/ld+json") {
			continue
		}
		var data any
		if json.Unmarshal([]byte(n.FirstChild.Data), &data) == nil {
			reader.stateDate(data, 0, false)
		}
	}
	return jobs
}
