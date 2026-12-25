package enterprise

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	dom "golang.org/x/net/html"
)

const search = "/search/?q=&locationsearch=India"
const jobs = "/services/recruiting/v1/jobs"

func successFactors(b platform.Board, read request) (platform.Result, error) {
	origin := "https://" + b.Token
	first, err := read(origin+search, nil)
	if err != nil {
		return platform.Result{}, err
	}
	if jobLink.Match(first) || bytes.Contains(first, []byte("paginationLabel")) {
		initial, err := classic(first, origin, 0)
		if err != nil {
			return platform.Result{}, err
		}
		width := initial.width
		cached := true
		return pages(width, b.PageCap, func(offset int) (page, error) {
			if cached {
				cached = false
				return initial, nil
			}
			u := origin + search
			if offset != 0 {
				u += fmt.Sprintf("&startrow=%d", offset)
			}
			data, err := read(u, nil)
			if err != nil {
				return page{}, err
			}
			return classicPage(data, origin, offset, width)
		})
	}
	return pages(10, b.PageCap, func(offset int) (page, error) {
		body := fmt.Appendf(nil, `{"locale":"en_US","pageNumber":%d,"sortBy":"","keywords":"","location":"India","facetFilters":{},"brand":"","skills":[],"categoryId":0,"alertId":"","rcmCandidateId":""}`, offset/10)
		data, err := read(origin+jobs, body)
		if err != nil {
			return page{}, err
		}
		return modern(data, origin)
	})
}

func modern(data []byte, origin string) (page, error) {
	var d struct {
		TotalJobs       *int
		JobSearchResult []struct {
			Response struct {
				ID                                                         platform.FlexID
				UnifiedURLTitle, URLTitle                                  string
				UnifiedStandardTitle, UnifiedStandardStart, Shift          string
				JobLocationShort, CustEmploymentLevel, CustWorkFlexibility []string
			}
		}
	}
	if json.Unmarshal(data, &d) != nil || d.TotalJobs == nil || d.JobSearchResult == nil {
		return page{}, errInvalid
	}
	out := page{total: *d.TotalJobs}
	for _, row := range d.JobSearchResult {
		r := row.Response
		slug := r.UnifiedURLTitle
		if slug == "" {
			slug = r.URLTitle
		}
		slug = html.UnescapeString(slug)
		if slug == "" || strings.ContainsAny(slug, "/\\?#") || slug == "." || slug == ".." {
			return page{}, errInvalid
		}
		id := string(r.ID)
		p := platform.Posting{SourceJobID: id, RequisitionID: id, Title: html.UnescapeString(r.UnifiedStandardTitle), ApplyURL: origin + "/job/" + url.PathEscape(slug) + "/" + id + "-en_US", Employment: strings.Join(r.CustEmploymentLevel, " "), Workplace: platform.JoinFields(strings.Join(r.CustWorkFlexibility, " "), r.Shift), PostedAt: date(r.UnifiedStandardStart)}
		for _, loc := range r.JobLocationShort {
			modernPlaces(&p, loc)
		}
		sign(&p, "")
		out.rows = append(out.rows, p)
	}
	return out, nil
}

func addLocation(p *platform.Posting, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	for _, l := range p.Locations {
		if l.Text == text {
			return
		}
	}
	parts := strings.Split(text, ",")
	i := len(parts) - 1
	if _, err := strconv.Atoi(strings.TrimSpace(parts[i])); err == nil && i > 0 {
		i--
	}
	code := strings.TrimSpace(parts[i])
	switch strings.ToUpper(code) {
	case "IND", "INDIA", "IN":
		code = "IN"
	default:
		if len(code) != 2 && i == 0 {
			code = ""
		}
	}
	p.Locations = append(p.Locations, platform.Location{Text: text, Country: code})
}
func date(s string) *time.Time {
	for _, layout := range []string{"Jan 2, 2006", "January 2, 2006", "01/02/06", "1/2/2006", "Mon Jan 2 15:04:05 MST 2006", "2 Jan 2006", "02-Jan-2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return platform.ParseTime(s)
}
func attr(n *dom.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
func text(n *dom.Node) string {
	var buf strings.Builder
	for c := range n.Descendants() {
		if c.Type == dom.TextNode && c.Parent.Data != "script" && c.Parent.Data != "style" {
			buf.WriteString(c.Data)
			buf.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(buf.String()), " ")
}

var jobLink = regexp.MustCompile(`(?i)href\s*=\s*["']/job/`)
var results = regexp.MustCompile(`(?i)results\s+([0-9,]+)\s*(?:[-–—]|to)\s*([0-9,]+)\s+of\s+([0-9,]+)`)
var pageCount = regexp.MustCompile(`(?i)page\s+([0-9,]+)\s+of\s+([0-9,]+)`)

func number(s string) int {
	n, err := strconv.Atoi(strings.ReplaceAll(strings.TrimRight(s, ","), ",", ""))
	if err != nil || n > 10000000 {
		return -1
	}
	return n
}
func classic(data []byte, origin string, offset int) (page, error) {
	return classicPage(data, origin, offset, 0)
}

// Use the main results table when featured jobs or other sub-lists precede it.
func classicPage(data []byte, origin string, offset, width int) (page, error) {
	doc, err := dom.Parse(bytes.NewReader(data))
	if err != nil {
		return page{}, err
	}
	var out page
	var tables []*dom.Node
	groups := map[*dom.Node][]platform.Posting{}
	var labels strings.Builder
	labels.WriteString(text(doc))
	for n := range doc.Descendants() {
		if label := attr(n, "aria-label"); label != "" {
			labels.WriteByte(' ')
			labels.WriteString(label)
		}
		if n.Type != dom.ElementNode || n.Data != "tr" {
			continue
		}
		var p platform.Posting
		for c := range n.Descendants() {
			if href := attr(c, "href"); c.Data == "a" && strings.HasPrefix(href, "/job/") && p.SourceJobID == "" {
				u, e := url.Parse(href)
				if e != nil || strings.Contains(u.Path, "..") || strings.Contains(u.Path, "\\") {
					return page{}, errInvalid
				}
				parts := strings.Split(strings.TrimRight(u.Path, "/"), "/")
				if len(parts) < 4 {
					return page{}, errInvalid
				}
				p.SourceJobID = strings.TrimSuffix(parts[len(parts)-1], "-en_US")
				p.ApplyURL = origin + u.EscapedPath()
				p.Title = text(c)
			}
			classes := strings.Fields(attr(c, "class"))
			switch {
			case slices.Contains(classes, "jobLocation"):
				addLocation(&p, text(c))
			case slices.Contains(classes, "jobDate"):
				p.PostedAt = date(text(c))
			case slices.Contains(classes, "jobType"):
				p.Employment = text(c)
			case slices.Contains(classes, "jobWorkplace"):
				p.Workplace = text(c)
			}
		}
		if p.SourceJobID != "" {
			sign(&p, text(n))
			table := n.Parent
			for table != nil && table.Data != "table" {
				table = table.Parent
			}
			if _, exists := groups[table]; !exists {
				tables = append(tables, table)
			}
			groups[table] = append(groups[table], p)
		}
	}
	for _, table := range tables {
		if table != nil && (strings.EqualFold(attr(table, "id"), "searchresults") || slices.Contains(strings.Fields(attr(table, "class")), "searchResults")) {
			out.rows = groups[table]
			break
		}
		if len(groups[table]) > len(out.rows) {
			out.rows = groups[table]
		}
	}
	// A range describes rows, while a page label counts pages. Prefer an
	// explicit matching range and retain the first width on a short last page.
	var end, count int
	for _, m := range results.FindAllStringSubmatch(labels.String(), -1) {
		lo, hi, total := number(m[1]), number(m[2]), number(m[3])
		if total == 0 && lo == 0 && hi == 0 && len(out.rows) == 0 && offset == 0 {
			return page{width: 1}, nil
		}
		if lo != offset+1 || hi < lo || hi > total || width > 0 && hi != min(offset+width, total) {
			continue
		}
		// Ignore a sub-list's range when the main table has an exact match.
		exact := hi-offset == len(out.rows)
		if !exact && end-offset == len(out.rows) && end > 0 {
			continue
		}
		if exact && end-offset != len(out.rows) || hi > end || hi == end && total > count {
			end, count = hi, total
		}
	}
	if width == 0 {
		width = max(end, len(out.rows))
	}
	if width <= 0 {
		return page{}, errInvalid
	}
	out.width = width
	if end > 0 && end-offset >= len(out.rows) {
		out.total = count
		return out, nil
	}
	for _, m := range pageCount.FindAllStringSubmatch(labels.String(), -1) {
		if number(m[1]) == offset/width+1 {
			out.total = max(out.total, number(m[2]))
		}
	}
	if out.total <= 0 || out.total > 10000000/width {
		return page{}, errInvalid
	}
	out.pagesOnly = true
	out.total *= width
	return out, nil
}

var reqLabel = regexp.MustCompile(`(?i)\b(?:requisition|req\.?|job)\s*(?:id|number|no\.?|#)\s*:?\s*([a-z0-9_-]+)\b`)

// Modern rows already carry a requisition ID. Require independent evidence
// from the page before accepting a job without a description.
func matchesEmptyJob(p *platform.Posting, title, id, canonical string) bool {
	if title == "" || !strings.EqualFold(title, strings.Join(strings.Fields(p.Title), " ")) {
		return false
	}
	if canonical == "" {
		return id != "" && id == p.SourceJobID
	}
	// Public link IDs can differ from employer requisition numbers.
	expected, err := url.Parse(p.ApplyURL)
	if err != nil || expected.Host == "" {
		return false
	}
	actual, err := url.Parse(canonical)
	if err != nil || !strings.HasPrefix(actual.Path, "/job/") {
		return false
	}
	actual = expected.ResolveReference(actual)
	return actual.Scheme == expected.Scheme && actual.Host == expected.Host &&
		strings.TrimSuffix(path.Base(actual.Path), "-en_US") == p.SourceJobID
}

func htmlDetail(data []byte, p *platform.Posting) error {
	doc, err := dom.Parse(bytes.NewReader(data))
	if err != nil {
		return err
	}
	var desc strings.Builder
	var pageTitle, pageID, canonical string
	var posted, visible *time.Time
	for n := range doc.Descendants() {
		if n.Type != dom.ElementNode {
			continue
		}
		if n.Data == "link" && strings.EqualFold(attr(n, "rel"), "canonical") {
			canonical = attr(n, "href")
		}
		if n.Data == "h1" && pageTitle == "" {
			pageTitle = text(n)
		}
		key := strings.ToLower(attr(n, "itemprop"))
		if p.PostedAt == nil && posted == nil && n.Data == "script" && attr(n, "type") == "application/ld+json" && n.FirstChild != nil {
			posted = jobPostingDate(n.FirstChild.Data)
		}
		if slices.Contains(strings.Fields(attr(n, "class")), "joblayouttoken-label") {
			label := strings.ToLower(strings.TrimSuffix(text(n), ":"))
			next := n.NextSibling
			for next != nil && next.Type != dom.ElementNode {
				next = next.NextSibling
			}
			if next != nil {
				if v := text(next); v != "" {
					switch label {
					case "date", "date posted", "posting date", "posted on":
						if visible == nil {
							visible = date(v)
						}
					case "employment type", "position type", "job type", "contract type":
						p.Employment = v
					case "place of work", "work model", "workplace type", "work arrangement":
						p.Workplace = v
					case "requisition number", "requisition id", "job id", "req id":
						pageID = v
					}
				}
			}
		}
		if key == "" {
			key = strings.ToLower(attr(n, "data-careersite-propertyid"))
			if key == "" && slices.Contains(strings.Fields(attr(n, "class")), "jobdescription") && desc.Len() == 0 {
				key = "description"
			}
		}
		switch key {
		case "title", "jobtitle":
			pageTitle = text(n)
		case "description":
			if text(n) != "" {
				if err := dom.Render(&desc, n); err != nil {
					return err
				}
				desc.WriteByte('\n')
			}
		case "dateposted":
			for _, v := range []string{attr(n, "content"), attr(n, "datetime"), text(n)} {
				if t := date(v); t != nil {
					posted = t
					break
				}
			}
		case "date", "postingdate":
			if visible == nil {
				visible = date(text(n))
			}
		case "employmenttype", "jobtype":
			p.Employment = platform.JoinFields(attr(n, "content"), text(n))
		case "joblocationtype", "workplacetype":
			p.Workplace = platform.JoinFields(attr(n, "content"), text(n))
		case "requisitionid", "jobreqid", "jobid":
			pageID = text(n)
		}
	}
	if m := reqLabel.FindStringSubmatch(text(doc)); m != nil && pageID == "" && (p.RequisitionID == "" || desc.Len() == 0) && strings.ContainsAny(m[1], "0123456789") {
		pageID = m[1]
	}
	if desc.Len() == 0 && !matchesEmptyJob(p, pageTitle, pageID, canonical) {
		return errInvalid
	}
	if pageID != "" {
		p.RequisitionID = pageID
	}
	if p.PostedAt == nil {
		p.PostedAt = posted
		if p.PostedAt == nil {
			p.PostedAt = visible
		}
	}
	p.DescriptionHTML = desc.String()
	p.NeedsDetail = false
	return nil
}

// Only JobPosting datePosted is publication evidence. A page can also
// describe the company, a breadcrumb trail or an unrelated article.
func jobPostingDate(raw string) *time.Time {
	type item struct {
		Type       string `json:"@type"`
		DatePosted string
		Graph      []item `json:"@graph"`
	}
	var nodes []item
	if strings.HasPrefix(strings.TrimSpace(raw), "[") {
		if json.Unmarshal([]byte(raw), &nodes) != nil {
			return nil
		}
	} else {
		var root item
		if json.Unmarshal([]byte(raw), &root) != nil {
			return nil
		}
		nodes = append(nodes, root)
	}
	for len(nodes) > 0 {
		n := nodes[0]
		nodes = append(nodes[1:], n.Graph...)
		if n.Type == "JobPosting" {
			if t := date(n.DatePosted); t != nil {
				return t
			}
		}
	}
	return nil
}
