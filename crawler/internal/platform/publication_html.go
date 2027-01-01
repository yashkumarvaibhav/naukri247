package platform

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

func attribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func dateText(n *html.Node) string {
	var words []string
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			words = append(words, d.Data)
		}
	}
	return strings.Join(strings.Fields(strings.Join(words, " ")), " ")
}

var dateClass = regexp.MustCompile(`(?i)(?:^|[ _-])(?:date[-_]?posted|post(?:ed|ing)?[-_]?date|published[-_]?on|posted[-_]?on|posted|published)(?:$|[ _-])`)
var fullDay = regexp.MustCompile(`(?i)^` + calendarPattern + `$`)
var otherJobs = regexp.MustCompile(`(?i)\b(?:similar|related|recommended|recent|other|more|latest|suggested)[- _]+(?:jobs?|openings?|roles?|positions?|vacancies|opportunities)\b`)
var roleHeading = regexp.MustCompile(`(?i)\b(?:engineer|developer|designer|manager|analyst|consultant|architect|scientist|specialist|intern|tester|executive|lead|administrator)\b`)

// OtherJobs identifies a separate listing region before any of its text,
// microdata or actions can leak into this job.
func OtherJobs(n *html.Node, title string) bool {
	return otherJobBlock(n, title, false)
}

func otherJobBlock(n *html.Node, title string, career bool) bool {
	if n.Type != html.ElementNode {
		return false
	}
	if otherJobs.MatchString(attribute(n, "id") + " " + attribute(n, "class")) {
		return true
	}
	if n.Data == "h2" || n.Data == "h3" || n.Data == "h4" {
		return otherJobs.MatchString(dateText(n))
	}
	if n.Data != "section" && n.Data != "article" && n.Data != "div" && n.Data != "li" {
		return false
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		switch c.Data {
		case "div", "span", "p":
			if c.FirstChild == c.LastChild && c.FirstChild != nil && c.FirstChild.Type == html.TextNode && otherJobs.MatchString(dateText(c)) {
				return true
			}
		case "h1", "h2", "h3", "h4", "strong", "a":
			text := dateText(c)
			if otherJobs.MatchString(text) || roleHeading.MatchString(text) && !strings.EqualFold(text, title) && !(career && sameCareerTitle(text, title)) && len(text) < 110 {
				return true
			}
		}
		break
	}
	return false
}

// PublicationNode examines just this element. Its caller owns the section
// boundary. A bare time can equally well mean a deadline.
func (p *Posting) PublicationNode(n *html.Node) {
	jobState{Posting: p}.publicationNode(n, p, p)
}

func (p jobState) publicationNode(n *html.Node, labels, marked *Posting) {
	if n.Type != html.ElementNode || nonPostingElement(n) {
		return
	}
	for _, key := range []string{"data-date-posted", "data-posted-on", "data-published-at", "data-posted-at", "data-portal-published-at", "data-published-on", "data-posting-date"} {
		if v := attribute(n, key); v != "" {
			p.OfferDate(key, v)
		}
	}
	for _, key := range []string{"itemprop", "name", "property"} {
		switch strings.ToLower(attribute(n, key)) {
		case "dateposted", "job:date_posted", "job:posted_time", "job:published_time", "posting_date", "date_posted", "jobpostingdate", "published_time":
			v := attribute(n, "content")
			if v == "" {
				v = attribute(n, "datetime")
			}
			if v == "" {
				v = dateText(n)
			}
			p.OfferDate(key+"."+attribute(n, key), v)
		}
	}
	if labels != nil {
		labels.publicationFact(n, marked, p.ownCareer, p.indian, p.gaps)
	}
}

// HeadingDate accepts only the whole date in the very next sibling.
func (p *Posting) HeadingDate(h *html.Node) {
	for n := h.NextSibling; n != nil; n = n.NextSibling {
		if n.Type == html.CommentNode || n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" {
			continue
		}
		if n.Type != html.ElementNode || nonPostingElement(n) {
			return
		}
		if n.Data == "section" || n.Data == "article" || n.Data == "footer" || n.Data == "aside" || n.Data == "nav" || n.Data == "script" || n.Data == "a" {
			return
		}
		if v := factText(n); fullDay.MatchString(v) {
			p.OfferDate("heading.date", v)
		} else if strings.Contains(strings.ToLower(attribute(n, "class")), "meta") {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.TextNode && strings.TrimSpace(c.Data) == "" {
					continue
				}
				if c.Type == html.ElementNode && fullDay.MatchString(factText(c)) {
					p.OfferDate("heading.date", factText(c))
				}
				break
			}
		}
		return
	}
}

// JobDates is for one verified job container, never the whole board.
func (p *Posting) JobDates(root *html.Node) {
	jobState{Posting: p}.read(root)
}

// CareerDates also admits job-bound creation evidence as a last resort.
func (p *Posting) CareerDates(root *html.Node) {
	var jobs CareerPostings
	var gaps Posting
	reader := jobState{Posting: p, ownCareer: true, indian: IndianCareerPage(root, p.ApplyURL), schema: &jobs, gaps: &gaps}
	reader.read(root)
	jobs.Apply(p)
	p.CheckCareerDay()
	// Only retry pages with an actual blank-line candidate and no old day.
	// Replay the same table, heading and card checks before accepting it.
	if p.PostedAt == nil && !p.DateConflict && gaps.PostedAt != nil {
		reader.gaps = nil
		jobs = CareerPostings{}
		reader.read(root)
		jobs.Apply(p)
		p.CheckCareerDay()
	}
}

func (p jobState) read(root *html.Node) {
	p.ScopedDates = true
	var flight strings.Builder
	var weak Posting
	single := root.Type == html.DocumentNode
	// A table title binds its own fields, never a sibling table or page
	// metadata. Hold text separately from ID-bound structured evidence.
	detail := single && p.ownCareer
	pending := Posting{ScopedDates: true}
	var tables Posting
	matchingTables := 0
	matched := false
	headings := 0
	competing := false
	corroborated := false
	var boundary *html.Node
	var priorCompetition bool
	var priorHeadings int
	closed := false
	var replacements map[string]bool
	var blocks Posting
	blockCount := 0
	if detail {
		replacements = careerReplacements(root)
	}
	var visit func(*html.Node, *publicationTable)
	visit = func(n *html.Node, table *publicationTable) {
		marked := p.Posting
		if single {
			marked = nil
			if table != nil {
				marked = &table.dates
			} else if matched && !closed {
				marked = &pending
			}
		}
		labels := p.Posting
		if detail {
			labels = marked
		}
		if labels != nil && n.Type == html.TextNode && n.Parent != nil && n.Parent.Type == html.ElementNode {
			// Read a complete line from one node, before any whitespace folding
			// across siblings. Only the already selected job can receive it.
			if p.ownCareer && marked != nil {
				switch n.Parent.Data {
				case "body", "main", "article", "section", "li", "div", "p", "span", "td", "dd":
					marked.careerJobLine(n.Data)
				}
			}
			switch n.Parent.Data {
			case "body", "main", "article", "section", "li", "div", "p":
				labels.localLabels(n.Data, "label", marked, true)
			}
		}
		if n.Type == html.ElementNode {
			if p.ownCareer && careerExcluded(n) {
				return
			}
			if n != root && (nonPostingElement(n) || hiddenFact(n) && !(n.Data == "div" && replacements[attribute(n, "id")])) {
				return
			}
			if detail && table == nil && !otherJobs.MatchString(attribute(n, "class")+" "+attribute(n, "id")) {
				if n.Data == "div" || n.Data == "section" || n.Data == "body" || n.Data == "main" {
					if dates, ok := p.siblingSection(n); ok {
						blocks = dates
						blockCount++
					}
				}
				if dates, ok := p.precedingFact(n); ok {
					blocks = dates
					blockCount++
				}
			}
			if n != root && otherJobBlock(n, p.Title, detail) {
				return
			}
			if detail {
				p.schema.observe(n)
				if careerHeading(n) && strings.EqualFold(dateText(n), "Jobs in India") {
					p.indian = true
				}
				if n.Data == "meta" && applicationTitle(n, p.Title) {
					corroborated = true
				}
				if careerCard(n) {
					if matched || boundary != nil {
						return
					}
					// An unrelated card can have its own nested role headings.
					// Do not let those headings invalidate the next independent card.
					priorCompetition, priorHeadings = competing, headings
					boundary = n
				}
				if table == nil && !matched && careerDivTitle(n, p.Title, corroborated) {
					matched = true
				}
				if matched && n.Data == "div" && jobTitleClass.MatchString(attribute(n, "class")) && !sameCareerTitle(factText(n), p.Title) {
					closed = true
				}
			}
			switch n.Data {
			case "table":
				if detail {
					if table != nil {
						table.conflict = true
						return
					}
					table = &publicationTable{}
					table.dates.ScopedDates = true
				}
			case "tr":
				if table != nil {
					table.checkTitle(n, p.Title)
				}
			case "meta", "time", "span":
				for _, key := range []string{"property", "itemprop", "name"} {
					switch strings.ToLower(attribute(n, key)) {
					case "article:published_time", "datepublished":
						v := attribute(n, "content")
						if v == "" {
							v = attribute(n, "datetime")
						}
						if v == "" {
							v = dateText(n)
						}
						weak.OfferDate("page."+attribute(n, key), v)
					}
				}
			case "nav", "footer", "aside", "template", "style", "noscript", "address":
				return
			case "script":
				if n.FirstChild != nil {
					raw := strings.TrimSpace(n.FirstChild.Data)
					appendFlight(&flight, raw)
					if _, tail, ok := strings.Cut(raw, "="); ok && strings.HasPrefix(raw, "window.") {
						raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(tail), ";"))
					}
					if strings.HasPrefix(raw, "{") || strings.HasPrefix(raw, "[") {
						var v any
						d := json.NewDecoder(strings.NewReader(raw))
						d.UseNumber()
						if d.Decode(&v) == nil {
							if obj, ok := v.(map[string]any); ok && obj["@type"] == "WebPage" {
								if raw, ok := obj["datePublished"].(string); ok {
									weak.OfferDate("page.datePublished", raw)
								}
							}
							p.stateDate(v, 0, false)
						}
					}
				}
				return
			case "h1", "h2", "h3", "h4", "h5", "h6":
				if !detail && (n.Data == "h4" || n.Data == "h5" || n.Data == "h6") {
					break
				}
				title := dateText(n)
				same := strings.EqualFold(title, p.Title)
				if detail {
					same = sameCareerTitle(title, p.Title)
					if same && n.Data == "h1" && !matched && !competing && (jobTitleClass.MatchString(attribute(n, "class")) || strings.HasSuffix(strings.ToLower(attribute(n, "class")), "jobtitle")) {
						headings = 0
					}
					if matched && !same && (n.Data == "h1" || n.Data == "h2" || n.Data == "h3") && !careerSection.MatchString(title) && !labelOnly.MatchString(title) {
						closed = true
					}
				}
				if (detail || n.Data != "h1") && !same && roleHeading.MatchString(title) {
					competing = true
				}
				if n.Data == "h1" {
					headings++
				}
				if table == nil && same && !closed {
					matched = true
					if detail {
						pending.HeadingDate(n)
					} else {
						p.HeadingDate(n)
					}
				}
			}
			p.publicationNode(n, labels, marked)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && (c.Data == "h2" || c.Data == "h3" || c.Data == "h4") && roleHeading.MatchString(dateText(c)) && !strings.EqualFold(dateText(c), p.Title) && !(detail && sameCareerTitle(dateText(c), p.Title)) {
				competing = true
				break
			}
			if c.Type == html.ElementNode && (c.Data == "h2" || c.Data == "h3" || c.Data == "h4") && OtherJobs(c, p.Title) {
				break
			}
			visit(c, table)
		}
		if n == boundary {
			if !matched {
				competing, headings = priorCompetition, priorHeadings
			}
			boundary = nil
			closed = matched
		}
		if table != nil && n.Type == html.ElementNode && n.Data == "table" && !table.conflict {
			if table.matched {
				matchingTables++
				tables.MergeDate(table.dates)
			} else if matched && !closed {
				pending.MergeDate(table.dates)
			}
		}
	}
	visit(root, nil)
	p.flightDates(flight.String())
	if blockCount == 1 && !p.DateConflict {
		p.mergeCareerLabels(blocks)
	}
	if single && !competing && headings <= 1 && !p.DateConflict {
		if matchingTables == 1 {
			p.mergeCareerLabels(tables)
		}
		if matched {
			p.mergeCareerLabels(pending)
			if !weak.DateConflict || p.PostedAt == nil {
				p.MergeDate(weak)
			}
		}
	}
}

// Distinct labels within one selected section are ambiguous. Keep
// independently verified structured fields outside that decision.
func (p *Posting) mergeCareerLabels(labels Posting) {
	if labels.DateEvidence == "label+reposted" || labels.DateEvidence == "original.label+reposted" {
		labels.PostedAt, labels.DateConflict = nil, true
	}
	p.MergeDate(labels)
}

func (p *Posting) DetailDates(body []byte) {
	if doc, err := html.Parse(bytes.NewReader(body)); err == nil {
		p.JobDates(doc)
	}
}
