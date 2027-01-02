package enterprise

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"golang.org/x/net/html"
)

var radancyIndexPath = regexp.MustCompile(`^/([a-z]{2}/)?location/india-jobs/([0-9]+)/1269750/2$`)

func radancyOrigin(b platform.Board) (string, string) {
	lang, site, ok := strings.Cut(b.Site, "/")
	if !ok {
		return "https://" + b.Token, b.Site
	}
	return "https://" + b.Token + "/" + lang, site
}

// The numeric organization in job URLs can differ from the list site.
// A plain list can point to localized jobs. Use the final public ID, since
// data-job-id sometimes holds an employer requisition instead.
var radancyJobPath = regexp.MustCompile(`^/([a-z]{2}/)?job/[a-zA-Z0-9_-]+/[a-zA-Z0-9_-]+/[0-9]{1,20}/([0-9]{1,128})$`)

func radancyID(b platform.Board, address string) string {
	path, ok := strings.CutPrefix(address, "https://"+b.Token)
	if !ok {
		return ""
	}
	m := radancyJobPath.FindStringSubmatch(path)
	if m == nil {
		return ""
	}
	if lang, _, localized := strings.Cut(b.Site, "/"); localized && m[1] != lang+"/" {
		return ""
	}
	return m[2]
}

func radancyTitle(a *html.Node) string {
	for n := range a.Descendants() {
		if n.Type == html.ElementNode && (n.Data == "h2" || n.Data == "h3" || strings.Contains(attr(n, "class"), "__title") || attr(n, "class") == "job-title") {
			return text(n)
		}
	}
	return text(a)
}

func radancyPage(b platform.Board, data []byte, pageNo int) (page, int, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return page{}, 0, err
	}
	var section *html.Node
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == "section" && attr(n, "id") == "search-results" {
			if section != nil {
				return page{}, 0, errInvalid
			}
			section = n
		}
	}
	if section == nil || !bytes.Contains(bytes.ToLower(data), []byte("</section>")) {
		return page{}, 0, errInvalid
	}
	total := attr(section, "data-total-job-results")
	if total == "" {
		total = attr(section, "data-total-results")
	}
	last := attr(section, "data-total-pages")
	current := attr(section, "data-current-page")
	if !jobNumber.MatchString(total) || !jobNumber.MatchString(last) {
		return page{}, 0, errInvalid
	}
	jobs, pagesCount := number(total), number(last)
	if jobs < 0 || pagesCount < 0 || pagesCount == 0 && jobs != 0 || current != "" && current != strconv.Itoa(pageNo) {
		return page{}, 0, errInvalid
	}
	pg := page{total: jobs}
	seen := map[string]bool{}
	for a := range section.Descendants() {
		if a.Type != html.ElementNode || a.Data != "a" || attr(a, "data-job-id") == "" {
			continue
		}
		address := attr(a, "href")
		if strings.HasPrefix(address, "/") {
			address = "https://" + b.Token + address
		}
		id := radancyID(b, address)
		if id == "" {
			return page{}, 0, errInvalid
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		p := platform.Posting{SourceJobID: id, ApplyURL: address, Title: radancyTitle(a)}
		if p.Title == "" {
			return page{}, 0, errInvalid
		}
		sign(&p, radancyDateRule(b.Token))
		pg.rows = append(pg.rows, p)
	}
	if pg.total > 0 && len(pg.rows) == 0 {
		return page{}, 0, errInvalid
	}
	return pg, max(1, pagesCount), nil
}

// Use the declared page count, independent of card count. Follow revised
// bounds but never infer absence from a changing snapshot.
func radancyList(b platform.Board, read request) (platform.Result, error) {
	origin, site := radancyOrigin(b)
	base := origin + "/location/india-jobs/" + site + "/1269750/2"
	var out platform.Result
	seen := map[string]int{}
	last := 1
	const limit = 1000
	for i := 1; i <= min(last, limit); i++ {
		address := base
		if i > 1 {
			address += "/" + strconv.Itoa(i)
		}
		data, err := read(address, nil)
		if i > 1 && errors.Is(err, errMissingPage) {
			out.Truncated = true
			continue
		}
		if err != nil {
			out.Truncated = true
			return out, err
		}
		pg, count, err := radancyPage(b, data, i)
		if err != nil {
			out.Truncated = true
			return out, err
		}
		if out.ListedTotal != nil && (*out.ListedTotal != pg.total || last != count) {
			out.Truncated = true
		}
		last = count
		out.ListedTotal = &pg.total
		for _, p := range pg.rows {
			if j, ok := seen[p.SourceJobID]; ok {
				out.Postings[j] = p
				continue
			}
			seen[p.SourceJobID] = len(out.Postings)
			out.Postings = append(out.Postings, p)
		}
	}
	out.Truncated = out.Truncated || last > limit || len(seen) != *out.ListedTotal
	return out, nil
}

// Project just the public job fields. Ignore unrelated schema properties,
// including recruiter fields, remote hints and alternate application links.
type radancyJob struct {
	platform.PublicationAliases
	Type                                    string `json:"@type"`
	Title, DatePosted, Description          string
	Identifier, JobLocation, EmploymentType json.RawMessage
}

func radancyValues[T any](raw json.RawMessage) ([]T, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var values []T
	if raw[0] == '[' {
		err := json.Unmarshal(raw, &values)
		return values, err
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return []T{v}, nil
}

// Only these boards have verified US labels that can disagree with datePosted.
// Change their list signatures once so unchanged cards get a fresh detail read.
func radancyDateRule(host string) string {
	switch host {
	case "careers.synopsys.com", "careers.unitedhealthgroup.com", "careers.cargill.com":
		return "radancy-job-date-v1"
	}
	return ""
}

var radancyPosted = regexp.MustCompile(`(?i)^Date posted:? ([0-9]{2}/[0-9]{2}/[0-9]{4})$`)

// Desktop and mobile copies must agree. This is a calendar day, even when
// the schema contains a clock or the next day's index date.
func radancyShownDay(doc *html.Node) string {
	var day string
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "span" || attr(n, "class") != "job-date job-info" {
			continue
		}
		m := radancyPosted.FindStringSubmatch(text(n))
		if m == nil {
			continue
		}
		t, err := time.Parse("01/02/2006", m[1])
		if err != nil || platform.Publication(t) == nil || day != "" && day != t.Format(time.DateOnly) {
			return ""
		}
		day = t.Format(time.DateOnly)
	}
	return day
}

func radancyDetail(b platform.Board, p *platform.Posting, read request) error {
	if radancyID(b, p.ApplyURL) != p.SourceJobID {
		return errInvalid
	}
	data, err := read(p.ApplyURL, nil)
	if err != nil {
		return err
	}
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return err
	}
	var job radancyJob
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "script" || attr(n, "type") != "application/ld+json" || n.FirstChild == nil {
			continue
		}
		var j radancyJob
		if json.Unmarshal([]byte(jsonld.EscapeStringControls(n.FirstChild.Data)), &j) != nil || j.Type != "JobPosting" {
			continue
		}
		if job.Type != "" {
			return errInvalid
		}
		job = j
	}
	if strings.TrimSpace(job.Title) == "" {
		return errInvalid
	}
	type place struct {
		Address struct{ AddressLocality, AddressRegion, AddressCountry string }
	}
	places, err := radancyValues[place](job.JobLocation)
	if err != nil {
		return errInvalid
	}
	employment, err := radancyValues[string](job.EmploymentType)
	if err != nil {
		return errInvalid
	}
	var id struct{ Value string }
	if len(job.Identifier) > 0 && json.Unmarshal(job.Identifier, &id) != nil && json.Unmarshal(job.Identifier, &id.Value) != nil {
		return errInvalid
	}
	p.Title = job.Title
	p.RequisitionID = id.Value
	p.Employment = strings.Join(employment, " ")
	var shown string
	if radancyDateRule(b.Token) != "" {
		shown = radancyShownDay(doc)
	}
	if shown != "" {
		p.OfferDate("radancy.jobDate", shown)
	} else {
		p.OfferDate("radancy.datePosted", job.DatePosted)
		job.ApplyDates(p)
	}
	p.DescriptionHTML = job.Description
	p.DescriptionPlain = htmltext.ToText(job.Description)
	p.Locations = nil
	for _, loc := range places {
		a := loc.Address
		p.Locations = append(p.Locations, platform.Location{City: a.AddressLocality, Region: a.AddressRegion, Country: strings.TrimSpace(a.AddressCountry)})
	}
	p.NeedsDetail = false
	return nil
}
