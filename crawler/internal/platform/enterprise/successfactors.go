package enterprise

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	dom "golang.org/x/net/html"
)

const search = "/search/?q=&locationsearch=India"

func successFactors(b platform.Board, read request) (platform.Result, error) {
	read = sfListReader(read)
	origin := "https://" + b.Token
	first, err := read(origin+search, nil)
	if err != nil {
		return platform.Result{}, err
	}
	if jobLink.Match(first) || bytes.Contains(first, []byte("paginationLabel")) || results.Match(first) {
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
			var next page
			if err == nil {
				next, err = classicPage(data, origin, offset, width)
			}
			if issue := SFPageIssue(err); issue != "" {
				return page{sfIssue: issue}, nil
			}
			return next, err
		})
	}
	return successFactorsSitemap(b, read)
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
			for _, seg := range strings.Split(text, " - ") {
				s := strings.ToUpper(strings.TrimSpace(seg))
				if s == "IND" || s == "INDIA" || s == "IN" {
					code = "IN"
					break
				}
			}
		}
	}
	p.Locations = append(p.Locations, platform.Location{Text: text, Country: code})
}
func date(s string) *time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"Jan 2, 2006", "January 2, 2006", "01/02/06", "1/2/06", "1/2/2006", "Mon Jan 2 15:04:05 MST 2006", "2 Jan 2006", "02-Jan-2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return platform.Publication(t)
		}
	}
	return platform.PublicationTime(s)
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
		var jobDate *dom.Node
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
				p.SourceJobID, _ = sfNumberLocale(parts[len(parts)-1])
				p.ApplyURL = origin + u.EscapedPath()
				p.Title = text(c)
			}
			classes := strings.Fields(attr(c, "class"))
			switch {
			case slices.Contains(classes, "jobLocation"):
				addLocation(&p, text(c))
			case slices.Contains(classes, "jobDate"):
				jobDate = c
			case slices.Contains(classes, "jobType"):
				p.Employment = text(c)
			case slices.Contains(classes, "jobWorkplace"):
				p.Workplace = text(c)
			}
		}
		if jobDate != nil {
			p.PostedAt = sfDate(text(jobDate), jobDate, sfAddressLocale(p.ApplyURL))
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
var scriptJobID = regexp.MustCompile(`\bjobID\s*:\s*'?([0-9]+)'?`)
var applyLinkID = regexp.MustCompile(`/talentcommunity/apply/([0-9]+)/`)
var tokensArrayRe = regexp.MustCompile(`"tokens"\s*:\s*\[([^\]]*)\]`)
var jsBlockComment = regexp.MustCompile(`/\*[\s\S]*?\*/`)
var unavailablePhrases = []string{
	"this job is no longer available",
	"job is no longer available",
	"this position is no longer available",
	"position is no longer available",
	"posting is no longer available",
	"requisition is no longer available",
	"no longer accepting applications",
	"this job has been closed",
	"job has been closed",
	"this position has been closed",
	"position has been closed",
	"this job has expired",
	"job has expired",
	"posting has expired",
	"this job is not available",
	"job you are looking for is not available",
	"the job you requested is no longer available",
	"we couldn't find that job",
	"job could not be found",
	"position has been filled",
}

func hasUnavailablePhrase(s string) bool {
	low := strings.ToLower(strings.Join(strings.Fields(s), " "))
	for _, phrase := range unavailablePhrases {
		if strings.Contains(low, phrase) {
			return true
		}
	}
	return false
}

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
	if err != nil {
		return false
	}
	actual = expected.ResolveReference(actual)
	finID, _, ok := sfJobPathParts(actual.Path)
	return ok && actual.Scheme == expected.Scheme && actual.Host == expected.Host && finID == p.SourceJobID
}

func htmlDetail(data []byte, p *platform.Posting) error {
	return htmlDetailAt(data, p, p.ApplyURL)
}

func htmlDetailAt(data []byte, p *platform.Posting, address string) error {
	locale := sfAddressLocale(address)
	doc, err := dom.Parse(bytes.NewReader(data))
	if err != nil {
		return err
	}
	var desc strings.Builder
	var pageTitle, pageID, canonical, plainLocation string
	var posted, visible *time.Time
	var structured []*dom.Node
	var scripts strings.Builder
	var layoutTokens, placeTokens []*dom.Node
	for n := range doc.Descendants() {
		if n.Type != dom.ElementNode {
			continue
		}
		if n.Data == "script" && n.FirstChild != nil {
			scripts.WriteString(n.FirstChild.Data)
			scripts.WriteByte('\n')
		}
		if slices.Contains(strings.Fields(attr(n, "class")), "joblayouttoken") {
			layoutTokens = append(layoutTokens, n)
			if pageTitle != "" && desc.Len() == 0 {
				placeTokens = append(placeTokens, n)
			}
		}
		if n.Data == "link" && strings.EqualFold(attr(n, "rel"), "canonical") {
			canonical = attr(n, "href")
			if locale == "" {
				locale = sfAddressLocale(canonical)
			}
		}
		if n.Data == "h1" && pageTitle == "" {
			if t := cleanHeadingTitle(n); t != "" {
				pageTitle = t
			}
		}
		key := strings.ToLower(attr(n, "itemprop"))
		if p.PostedAt == nil && n.Data == "script" && attr(n, "type") == "application/ld+json" && n.FirstChild != nil {
			structured = append(structured, n)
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
					case "title", "job title":
						pageTitle = v
					case "description", "job description":
						if err := dom.Render(&desc, next); err != nil {
							return err
						}
						desc.WriteByte('\n')
					case "date", "date posted", "posting date", "posted on", "posting start date":
						if visible == nil {
							visible = sfDate(v, next, locale)
						}
					case "employment type", "position type", "job type", "contract type":
						p.Employment = v
					case "place of work", "work model", "workplace type", "work arrangement", "work site":
						p.Workplace = v
					case "job area", "department", "job field", "functional area":
						if p.Department == "" {
							p.Department = v
						}
					case "job location", "location", "locations", "primary location", "work location", "city", "country":
						addLocation(p, v)
					case "requisition number", "requisition id", "job requisition id", "job id", "req id", "request id":
						pageID = v
					}
				}
			}
		}
		if key == "" {
			key = strings.ToLower(attr(n, "data-careersite-propertyid"))
			if key == "" && slices.Contains(strings.Fields(attr(n, "class")), "jobLocation") {
				key = "joblocation"
			}
			if key == "" && slices.Contains(strings.Fields(attr(n, "class")), "jobdescription") && desc.Len() == 0 {
				key = "description"
			}
		}
		switch key {
		case "title", "jobtitle":
			if t := text(n); t != "" {
				pageTitle = t
			}
		case "description":
			if text(n) != "" {
				if err := dom.Render(&desc, n); err != nil {
					return err
				}
				desc.WriteByte('\n')
			}
		case "dateposted":
			for _, v := range []string{attr(n, "content"), attr(n, "datetime"), text(n)} {
				if t := sfDate(v, n, locale); t != nil {
					posted = t
					break
				}
			}
		case "date", "postingdate":
			if visible == nil {
				visible = sfDate(text(n), n, locale)
			}
		case "employmenttype", "jobtype":
			p.Employment = platform.JoinFields(attr(n, "content"), text(n))
		case "joblocationtype", "workplacetype":
			p.Workplace = platform.JoinFields(attr(n, "content"), text(n))
		case "requisitionid", "jobreqid", "jobid":
			if v := text(n); v != "" {
				pageID = v
			}
		case "streetaddress", "addresslocality", "addressregion", "addresscountry", "location", "joblocation", "city", "state", "country", "primarylocation":
			if v := strings.TrimSpace(attr(n, "content")); v != "" {
				addLocation(p, v)
			} else if key == "joblocation" {
				plainLocation = text(n)
			} else if v := text(n); v != "" {
				addLocation(p, v)
			}
		}
	}
	applyTokenConfig(scripts.String(), layoutTokens, p, &pageID)
	if len(p.Locations) == 0 {
		addLocation(p, plainLocation)
	}
	if len(p.Locations) == 0 && desc.Len() > 0 {
		if l := sfLayoutPlace(placeTokens); l.Country != "" {
			p.Locations = append(p.Locations, l)
		}
	}
	bodyText := text(doc)
	if desc.Len() == 0 && hasUnavailablePhrase(bodyText) {
		return ErrJobGone
	}
	if desc.Len() > 0 && desc.Len() < 400 && hasUnavailablePhrase(desc.String()) {
		return ErrJobGone
	}
	if m := reqLabel.FindStringSubmatch(bodyText); m != nil && pageID == "" && (p.RequisitionID == "" || desc.Len() == 0) && strings.ContainsAny(m[1], "0123456789") {
		pageID = m[1]
	}
	if pageID == "" && p.RequisitionID == "" {
		if m := scriptJobID.FindStringSubmatch(scripts.String()); m != nil {
			pageID = m[1]
		} else if m := applyLinkID.FindStringSubmatch(string(data)); m != nil {
			pageID = m[1]
		}
	}
	if desc.Len() == 0 {
		if p.Title != "" && !matchesEmptyJob(p, pageTitle, pageID, canonical) {
			return errInvalid
		}
		if p.Title == "" && pageTitle == "" {
			return errInvalid
		}
		if p.Title == "" && pageID == "" && !matchesEmptyJob(&platform.Posting{Title: pageTitle, SourceJobID: p.SourceJobID, ApplyURL: p.ApplyURL}, pageTitle, pageID, canonical) {
			return errInvalid
		}
	}
	if pageTitle != "" {
		p.Title = pageTitle
	}
	if strings.TrimSpace(p.Title) == "" {
		return errInvalid
	}
	if pageID != "" {
		p.RequisitionID = pageID
	}
	if p.PostedAt == nil {
		for _, field := range structured {
			jobPostingDates(p, field, locale)
		}
		if posted != nil {
			p.OfferDate("sf.datePosted", posted.Format(time.DateOnly))
		}
		if visible != nil {
			p.OfferDate("sf.postingLabel", visible.Format(time.DateOnly))
		}
		if p.PostedAt == nil && !p.DateConflict {
			p.JobDates(doc)
		}
	}
	p.DescriptionHTML = desc.String()
	p.NeedsDetail = false
	return nil
}

func cleanHeadingTitle(h1 *dom.Node) string {
	var buf strings.Builder
	for c := range h1.Descendants() {
		if c.Type == dom.TextNode && c.Parent.Data != "script" && c.Parent.Data != "style" {
			if slices.Contains(strings.Fields(attr(c.Parent, "class")), "joblayouttoken-label") {
				continue
			}
			buf.WriteString(c.Data)
			buf.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(buf.String()), " ")
}

func applyTokenConfig(script string, tokens []*dom.Node, p *platform.Posting, pageID *string) {
	if len(tokens) == 0 || !strings.Contains(script, "aTokenConfig") {
		return
	}
	brand := ""
	if u, err := url.Parse(p.ApplyURL); err == nil {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) == 4 && parts[1] == "job" {
			brand = parts[0]
		}
	}
	if brand == "" {
		return
	}
	idx := strings.Index(script, "aTokenConfig")
	cfg := script[idx:]
	// Locate the entry for this brand.
	target := `"` + brand + `"`
	pos := strings.Index(cfg, target)
	if pos < 0 {
		return
	}
	m := tokensArrayRe.FindStringSubmatch(cfg[pos:])
	if m == nil {
		return
	}
	clean := jsBlockComment.ReplaceAllString(m[1], "")
	var names []string
	for _, raw := range strings.Split(clean, ",") {
		s := strings.TrimSpace(raw)
		if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
			names = append(names, strings.ToLower(strings.TrimSpace(s[1:len(s)-1])))
		} else if s != "" {
			names = append(names, strings.ToLower(s))
		}
	}
	for i, name := range names {
		if i >= len(tokens) {
			break
		}
		v := text(tokens[i])
		if v == "" {
			continue
		}
		switch name {
		case "location", "country":
			addLocation(p, v)
		case "jobconditions":
			if p.Employment == "" {
				p.Employment = v
			}
		case "work flexibility":
			if p.Workplace == "" {
				p.Workplace = v
			}
		case "jobid":
			if *pageID == "" {
				*pageID = v
			}
		}
	}
}

// Bind structured dates to the job after the detail has established
// its title. A single anonymous JobPosting can supply the date too.
func jobPostingDates(p *platform.Posting, field *dom.Node, locale string) {
	type item struct {
		platform.PublicationAliases
		Type              string `json:"@type"`
		Title, DatePosted string
		Graph             []item `json:"@graph"`
	}
	raw := field.FirstChild.Data
	var nodes []item
	if strings.HasPrefix(strings.TrimSpace(raw), "[") {
		if json.Unmarshal([]byte(raw), &nodes) != nil {
			return
		}
	} else {
		var root item
		if json.Unmarshal([]byte(raw), &root) != nil {
			return
		}
		nodes = append(nodes, root)
	}
	var jobs []item
	for len(nodes) > 0 {
		n := nodes[0]
		nodes = append(nodes[1:], n.Graph...)
		if n.Type == "JobPosting" {
			jobs = append(jobs, n)
		}
	}
	for _, n := range jobs {
		if !strings.EqualFold(n.Title, p.Title) && (n.Title != "" || len(jobs) != 1) {
			continue
		}
		n.ApplyDates(p)
		if t := sfDate(n.DatePosted, field, locale); t != nil {
			p.OfferDate("sf.jsonld.datePosted", t.Format(time.DateOnly))
		}
	}
}
