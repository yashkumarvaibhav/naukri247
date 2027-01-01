package platform

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var nonPostingFact = regexp.MustCompile(`(?i)(?:^|[ _-])(?:(?:posting[-_ ]?)?end[-_ ]?date|date[-_ ]?modified|last[-_ ]?modified|clos(?:e|ing)|last[-_ ]?date|updat(?:ed|e)|modified|expiry|expires?|deadline|join(?:ing)?|walk[-_ ]?in|valid[-_ ]?through|apply[-_ ]?by|start[-_ ]?date)(?:[-_ ]?(?:date|at|on|time))?(?:$|[ _-])`)

func nonPostingElement(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	for _, key := range []string{"data-careersite-propertyid", "itemprop", "class", "id", "aria-label", "name", "property"} {
		if value := attribute(n, key); value != "" && nonPostingFact.MatchString(value) {
			return true
		}
	}
	return false
}

var hiddenStyle = regexp.MustCompile(`(?i)(?:^|;)\s*(?:display\s*:\s*none|visibility\s*:\s*hidden)\b`)

func hiddenFact(n *html.Node) bool {
	for _, a := range n.Attr {
		if a.Key == "hidden" || a.Key == "aria-hidden" && strings.EqualFold(a.Val, "true") || a.Key == "style" && hiddenStyle.MatchString(a.Val) {
			return true
		}
	}
	return false
}

// factText flattens one short fact, never a container of cards. Ignore
// icon and comment nodes. A single wrapper may surround a label or value.
func factText(n *html.Node) string {
	return strings.Join(strings.Fields(factLines(n)), " ")
}

func factLines(n *html.Node) string {
	return readFact(n, false)
}

// Keep the original field and wrapper checks for padded values. Bound the
// raw work before trimming, and allow just one nonempty text node so that
// removing indentation cannot join date fragments across nodes or lines.
func readFact(n *html.Node, padded bool) string {
	remaining, nodes := 32<<10, 64
	var text strings.Builder
	var add func(*html.Node, int) bool
	add = func(v *html.Node, depth int) bool {
		if depth > 10 || text.Len() > 180 {
			return false
		}
		if padded {
			if nodes == 0 || len(v.Data) > remaining {
				return false
			}
			nodes--
			remaining -= len(v.Data)
		}
		switch v.Type {
		case html.TextNode:
			data := v.Data
			if padded {
				data = strings.TrimSpace(data)
				if data == "" {
					return true
				}
				if text.Len() != 0 || strings.ContainsAny(data, "\r\n") {
					return false
				}
			}
			if len(data) > 180 {
				return false
			}
			text.WriteString(data)
			text.WriteByte(' ')
			return true
		case html.CommentNode:
			return true
		case html.ElementNode:
			// Decorative icons often carry aria-hidden. Their contents
			// cannot supply any part of the label or day.
			if (v.Data == "svg" || v.Data == "img" || v.Data == "i" && v.FirstChild == nil) && !nonPostingElement(v) {
				return true
			}
			if nonPostingElement(v) || hiddenFact(v) {
				return false
			}
			switch v.Data {
			case "i":
				if strings.Contains(strings.ToLower(attribute(v, "class")), "icon") {
					return true
				}
			case "span", "strong", "b", "small", "em", "time", "label", "font", "abbr":
			case "ul", "ol":
				// Only a single nested list item can be a wrapper around one fact.
				items := 0
				for c := v.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.CommentNode || c.Type == html.TextNode && strings.TrimSpace(c.Data) == "" {
						continue
					}
					if c.Type != html.ElementNode || c.Data != "li" {
						return false
					}
					items++
				}
				if items != 1 {
					return false
				}
			case "div", "p", "h1", "h2", "h3", "h4", "h5", "h6", "dt", "dd", "td", "th", "li":
				if depth > 0 && (v.Data == "li" && v.Parent.Data != "ul" && v.Parent.Data != "ol" || v.Data == "td" || v.Data == "th" || v.Data == "dt" || v.Data == "dd") {
					return false
				}
			default:
				return false
			}
		default:
			return false
		}
		for c := v.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode {
				switch c.Data {
				case "div", "p", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol":
					if factSibling(c, false) != nil || factSibling(c, true) != nil {
						return false
					}
				}
			}
			if !add(c, depth+1) {
				return false
			}
		}
		return true
	}
	if !add(n, 0) {
		return ""
	}
	return text.String()
}

// Do not climb ancestors here. Wrappers are inspected independently by the
// normal walk, so a trailing label cannot take a value from the next card.
func factSibling(n *html.Node, next bool) *html.Node {
	for {
		if next {
			n = n.NextSibling
		} else {
			n = n.PrevSibling
		}
		if n == nil {
			return nil
		}
		if n.Type == html.CommentNode || n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" {
			continue
		}
		return n
	}
}

// Cross only literal blank lines, never an empty-looking hidden field,
// a semantic container, or a node rejected by the fact reader.
func labelSibling(n *html.Node) *html.Node {
	for next := factSibling(n, true); next != nil; next = factSibling(next, true) {
		if next.Type != html.ElementNode || len(next.Attr) != 0 {
			return next
		}
		if next.Data == "br" {
			continue
		}
		if next.Data == "p" && (next.FirstChild == nil || next.FirstChild == next.LastChild && next.FirstChild.Type == html.TextNode && strings.TrimSpace(next.FirstChild.Data) == "") {
			continue
		}
		return next
	}
	return nil
}

// Only the adjacent value inside a disclosure may have extra template padding.
func indentedDisclosureValue(n *html.Node) string {
	for depth, a := 0, n.Parent; a != nil && depth < 10; depth, a = depth+1, a.Parent {
		switch a.Data {
		case "details":
			return readFact(n, true)
		case "article", "section", "table":
			return ""
		}
	}
	return ""
}

// A bare JOB code decorates one complete field. Never carry its label to
// another line or let the code participate in selecting a job.
var careerJobDay = regexp.MustCompile(`(?i)^JOB-?\d{1,20}(?:-\d{1,12}){1,3} *(?:[|•·;,–—]| - ) *` +
	publicationLabel + `(?: *[:–—-] *| )((\d{1,2})(?:st|nd|rd|th)?[ /-].+)$`)

func (p *Posting) careerJobLine(raw string) {
	if len(raw) > 180 {
		return
	}
	line := strings.TrimSpace(raw)
	if len(line) < 3 || !strings.EqualFold(line[:3], "JOB") || strings.ContainsAny(line, "\r\n") {
		return
	}
	m := careerJobDay.FindStringSubmatch(strings.Join(strings.Fields(line), " "))
	if m == nil {
		return
	}
	// The shared parser can also resolve US slash dates. Here the first
	// number must be the day, and ambiguous orders still fail parsing.
	if day := lineDay(m[2]); day != nil && strings.TrimPrefix(m[3], "0") == day.Format("2") {
		p.offer(labelKind("label", m[1]), day, "day")
	}
}

func (p *Posting) publicationFact(n *html.Node, marked *Posting, career, indian bool, gaps *Posting) {
	if nonPostingElement(n) || n.FirstChild == nil && n.Data != "time" {
		return
	}
	lines := factLines(n)
	text := strings.Join(strings.Fields(lines), " ")
	if text != "" {
		// Keep the old inline grammar, but do not assemble new dates from
		// fragments on separate lines.
		p.localLabels(text, "label", marked, p.ScopedDates && !strings.Contains(strings.TrimSpace(lines), "\n"))
		if p.ScopedDates && marked != nil {
			text = strings.TrimPrefix(text, jobReference.FindString(text))
			if career {
				text = strings.TrimPrefix(text, calendarMarker.FindString(text))
				if m := labelledValue.FindStringSubmatch(text); indian && m != nil {
					marked.indianNumeric(m[2])
				}
			}
		}
		if label := labelOnly.FindStringSubmatch(text); label != nil {
			next := factSibling(n, true)
			if career && marked != nil {
				if across := labelSibling(n); across != next {
					next = across
					if gaps != nil {
						marked = gaps
					}
					if (n.Data == "strong" || n.Data == "b") && next != nil && next.Type != html.TextNode && next.Data != "span" && next.Data != "time" {
						return
					}
				}
			}
			if next != nil {
				if career && (careerExcluded(next) || careerCard(next)) {
					return
				}
				raw := strings.TrimSpace(factLines(next))
				value := strings.Join(strings.Fields(raw), " ")
				if agePattern.MatchString(value) || (!p.ScopedDates || marked == nil) && fullDay.MatchString(value) {
					p.ListingLabels(text + " " + value)
				} else if p.ScopedDates && marked != nil {
					if career && raw == "" {
						raw = indentedDisclosureValue(next)
					}
					if indian {
						marked.indianNumeric(raw)
					}
					marked.offer(labelKind("label", label[1]), lineDay(raw), "day")
				}
			}
		}
	}
	if n.Data == "time" {
		stamp := attribute(n, "datetime")
		if prev := factSibling(n, false); prev != nil {
			label := factText(prev)
			if labelOnly.MatchString(label) {
				p.OfferDate("label", stamp)
			}
		} else if n.Parent != nil && dateClass.MatchString(attribute(n.Parent, "class")) {
			p.OfferDate("posted.element", stamp)
		}
	}
	if dateClass.MatchString(attribute(n, "class")) {
		if stamp := attribute(n, "datetime"); stamp != "" {
			p.OfferDate("posted.element", stamp)
		} else if fullDay.MatchString(text) || agePattern.MatchString(text) {
			p.OfferDate("posted.element", text)
		}
	}
}

// Only a visible, two-cell title row can bind a table to the selected job.
// A second title could introduce another vacancy even if the names agree.
type publicationTable struct {
	dates             Posting
	matched, conflict bool
}

var roleField = regexp.MustCompile(`(?i)^(?:(?:job |role |position )?title|(?:job )?role|position|designation)\s*:?$`)

func (t *publicationTable) checkTitle(row *html.Node, title string) {
	for cell := row.FirstChild; cell != nil; cell = cell.NextSibling {
		if cell.Type != html.ElementNode {
			continue
		}
		if !roleField.MatchString(factText(cell)) {
			return
		}
		value := factSibling(cell, true)
		if t.matched || value == nil || value.Data != "td" || factSibling(value, true) != nil ||
			title == "" || !strings.EqualFold(factText(value), title) {
			t.conflict = true
			return
		}
		t.matched = true
		return
	}
}

// InlineDates keeps publication evidence separate from the historical
// listing key. Each heading starts a fresh scope in the career reader.
type InlineDates struct {
	fields, labels, extra Posting
	closed, excluded      bool
}

func wrapsHeading(wrapper, heading *html.Node) bool {
	for h := heading; h != nil; h = h.Parent {
		if h == wrapper {
			return true
		}
	}
	return false
}

func (d *InlineDates) Read(n, heading *html.Node, indian bool) {
	if d.closed {
		return
	}
	// A paginated list can hide an entire job, including its heading.
	// Keep only the historical listing grammar there. A hidden fragment
	// inside a visible job still cannot contribute a date.
	hiddenJob := false
	for a := range n.Ancestors() {
		if hiddenFact(a) {
			if !wrapsHeading(a, heading) {
				d.excluded = true
				return
			}
			hiddenJob = true
		}
		if nonPostingElement(a) || otherJobs.MatchString(attribute(a, "class")+" "+attribute(a, "id")) {
			d.excluded = true
			return
		}
		// A CSS class on the whole listing can hide it at one breakpoint.
		// Nested exclusions after the heading still close the scope below.
		if tag := unrelatedBlock.FindString(attribute(a, "class") + " " + attribute(a, "id")); tag != "" && !strings.EqualFold(strings.TrimSpace(tag), "hidden") {
			d.excluded = true
			return
		}
	}
	if n.Type == html.TextNode {
		for line := range strings.SplitSeq(n.Data, "\n") {
			line = strings.Join(strings.Fields(line), " ")
			if otherJobs.MatchString(line) || unrelatedSection.MatchString(line) {
				d.closed = true
				return
			}
			d.labels.ListingLabels(line)
			if !hiddenJob {
				d.extra.localLabels(line, "label", &d.extra, true)
			}
		}
		return
	}
	if n.Type != html.ElementNode {
		return
	}
	if careerExcluded(n) || otherJobs.MatchString(attribute(n, "class")+" "+attribute(n, "id")) {
		d.closed = true
		return
	}
	if hiddenFact(n) || nonPostingElement(n) {
		d.excluded = true
		return
	}
	if hiddenJob {
		jobState{Posting: &d.fields}.publicationNode(n, &d.labels, &d.labels)
		return
	}
	// Only the original inline elements could contribute extended labels.
	// New containers and bare text may fill a gap after schema selection.
	labels := &d.extra
	switch n.Data {
	case "p", "span", "div", "label", "dt", "td", "th", "h3", "h4", "h5", "h6", "strong", "b", "time":
		labels = &d.labels
	}
	labels.ScopedDates = true
	jobState{Posting: &d.fields, ownCareer: true, indian: indian, gaps: &d.extra}.publicationNode(n, labels, labels)
}

// Posting resolves only this section. The reader supplies the matching
// heading separately because it may itself be the card boundary.
func (d *InlineDates) Posting(heading *html.Node, listing Posting) Posting {
	p := d.fields
	if heading != nil {
		p.HeadingDate(heading)
	}
	if !d.closed && !d.excluded && !strings.HasSuffix(d.labels.DateEvidence, "+reposted") {
		p = listing
	}
	p.mergeCareerLabels(d.labels)
	return p
}

// FillMissing runs after embedded state and matching schema have voted.
func (d *InlineDates) FillMissing(p *Posting) {
	if p.PostedAt == nil && !p.DateConflict {
		p.mergeCareerLabels(d.extra)
	}
}

// MergeDate combines a matched panel and its control.
func (d *InlineDates) MergeDate(other InlineDates) {
	d.fields.MergeDate(other.fields)
	d.labels.MergeDate(other.labels)
	d.extra.MergeDate(other.extra)
	d.excluded = d.excluded || other.excluded || other.closed
}
