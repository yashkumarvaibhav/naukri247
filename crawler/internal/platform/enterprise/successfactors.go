package enterprise

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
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
const jobs = "/services/recruiting/v1/jobs"

func successFactors(b platform.Board, read request) (platform.Result, error) {
	origin := "https://" + b.Token
	first, err := read(origin+search, nil)
	if err != nil {
		return platform.Result{}, err
	}
	if jobLink.Match(first) || bytes.Contains(first, []byte("paginationLabel")) {
		return pages(25, b.PageCap, func(offset int) (page, error) {
			data := first
			first = nil
			if data == nil {
				u := origin + search
				if offset != 0 {
					u += fmt.Sprintf("&startrow=%d", offset)
				}
				var err error
				data, err = read(u, nil)
				if err != nil {
					return page{}, err
				}
			}
			return classic(data, origin, offset)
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
			addLocation(&p, loc)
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
	doc, err := dom.Parse(bytes.NewReader(data))
	if err != nil {
		return page{}, err
	}
	var out page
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
			out.rows = append(out.rows, p)
		}
	}
	if m := results.FindStringSubmatch(labels.String()); m != nil {
		out.total = number(m[3])
		if out.total == 0 && len(out.rows) > 0 {
			return page{}, errInvalid
		}
		if out.total != 0 && (number(m[1]) != offset+1 || number(m[2]) != min(offset+25, out.total)) {
			return page{}, errInvalid
		}
	} else if m := pageCount.FindStringSubmatch(labels.String()); m != nil && number(m[1]) == offset/25+1 && number(m[2]) > 0 {
		out.pagesOnly = true
		out.total = 25 * number(m[2])
	} else {
		return page{}, errInvalid
	}
	return out, nil
}

var reqLabel = regexp.MustCompile(`(?i)\b(?:requisition|req\.?|job)\s*(?:id|number|no\.?|#)\s*:?\s*([a-z0-9_-]+)\b`)

func htmlDetail(data []byte, p *platform.Posting) error {
	doc, err := dom.Parse(bytes.NewReader(data))
	if err != nil {
		return err
	}
	var desc strings.Builder
	for n := range doc.Descendants() {
		if n.Type != dom.ElementNode {
			continue
		}
		key := strings.ToLower(attr(n, "itemprop"))
		if slices.Contains(strings.Fields(attr(n, "class")), "joblayouttoken-label") {
			label := strings.ToLower(strings.TrimSuffix(text(n), ":"))
			next := n.NextSibling
			for next != nil && next.Type != dom.ElementNode {
				next = next.NextSibling
			}
			if next != nil {
				if v := text(next); v != "" {
					switch label {
					case "employment type", "position type", "job type", "contract type":
						p.Employment = v
					case "place of work", "work model", "workplace type", "work arrangement":
						p.Workplace = v
					case "requisition number", "requisition id", "job id", "req id":
						p.RequisitionID = v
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
		case "description":
			if text(n) != "" {
				if err := dom.Render(&desc, n); err != nil {
					return err
				}
				desc.WriteByte('\n')
			}
		case "dateposted":
			if t := date(platform.JoinFields(attr(n, "content"), text(n))); t != nil {
				p.PostedAt = t
			}
		case "employmenttype", "jobtype":
			p.Employment = platform.JoinFields(attr(n, "content"), text(n))
		case "joblocationtype", "workplacetype":
			p.Workplace = platform.JoinFields(attr(n, "content"), text(n))
		case "requisitionid", "jobreqid":
			p.RequisitionID = text(n)
		}
	}
	if desc.Len() == 0 {
		return errInvalid
	}
	if m := reqLabel.FindStringSubmatch(text(doc)); m != nil && p.RequisitionID == "" && strings.ContainsAny(m[1], "0123456789") {
		p.RequisitionID = m[1]
	}
	p.DescriptionHTML = desc.String()
	p.NeedsDetail = false
	return nil
}
