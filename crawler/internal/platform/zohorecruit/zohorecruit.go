// Package zohorecruit reads a Zoho Recruit careers site. The signed-out page
// /jobs/{portal} embeds the published job list as JSON in a hidden input; the
// JSON APIs under /recruit/v2 are disallowed by robots.txt and are not used.
// When that list omits a usable description, Detail reads the same site's
// public job page, whose payload is a JavaScript string passed to JSON.parse.
package zohorecruit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"golang.org/x/net/html"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the Zoho Recruit connector.
type Source struct{}

const (
	// DefaultPortal is the careers portal every Zoho Recruit account has.
	DefaultPortal = "Careers"
	// MaxJobs bounds one board; a longer list is cut and marked Truncated.
	MaxJobs = 5000
)

// Fetch reads one careers portal page.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.ZohoRecruit) {
		return platform.Result{}, fmt.Errorf("invalid zohorecruit board")
	}
	portal := b.Site
	if portal == "" {
		portal = DefaultPortal
	}
	if b.Token == platform.ColruytHost {
		ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	}
	base := "https://" + b.Token
	path := "/jobs/" + url.PathEscape(portal)
	u := platform.BaseURL(ctx, base) + path
	// One request per second per account host, or a stricter robots delay.
	c.MinimumHostDelay(u, time.Second)
	headers := map[string]string{"Accept": "text/html,application/xhtml+xml;q=0.9,*/*;q=0.1"}
	if b.ETag != "" {
		headers["If-None-Match"] = b.ETag
	}
	res, err := c.Get(ctx, u, headers)
	if err != nil {
		return platform.Result{}, err
	}
	if res.Status == http.StatusNotModified && b.ETag != "" {
		return platform.Result{NotModified: true, ETag: b.ETag}, nil
	}
	if res.Status != http.StatusOK {
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: path}
	}
	out, err := parseJobs(res.Body, base, portal, b)
	if err != nil {
		return platform.Result{}, fmt.Errorf("%w: %v", platform.ErrInvalidPortal, err)
	}
	out.ETag = res.ETag
	return out, nil
}

// Detail reads one public job page when the list did not include a usable
// description, and when a stored null publication date has to be read from
// Date_Opened. The requested id has to be the only matching record. A missing,
// empty, mismatched or unreadable payload returns an error and does not change
// the posting, so a later crawl can keep the description it already stored.
// Preserve the list description. Merge dates only from this same job ID.
func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	id := ""
	if p != nil {
		id = strings.TrimSpace(p.SourceJobID)
	}
	if !b.Valid(platform.ZohoRecruit) || p == nil || !numericZohoID(id) {
		return fmt.Errorf("%w: invalid zohorecruit detail request", platform.ErrInvalidPortal)
	}
	portal := b.Site
	if portal == "" {
		portal = DefaultPortal
	}
	path := "/jobs/" + url.PathEscape(portal) + "/" + url.PathEscape(id) + "/" + Slug(p.Title)
	if b.Token == platform.ColruytHost {
		path = colruytPath(id, p.Title)
		if path == "" || p.ApplyURL != "https://"+b.Token+path || p.SourceJobID != id {
			return fmt.Errorf("%w: inconsistent Colruyt detail route", platform.ErrInvalidPortal)
		}
		ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	}
	u := platform.BaseURL(ctx, "https://"+b.Token) + path
	c.MinimumHostDelay(u, time.Second)
	res, err := c.Get(ctx, u, map[string]string{"Accept": "text/html,application/xhtml+xml;q=0.9,*/*;q=0.1"})
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: path}
	}
	record, err := detailRecord(res.Body, id)
	if err != nil {
		return err
	}
	plain := htmltext.ToText(record.Description)
	if p.NeedsDetail && (strings.TrimSpace(plain) == "" || teaser(plain)) {
		return fmt.Errorf("%w: zohorecruit detail has no description", platform.ErrInvalidPortal)
	}
	record.dates(p)
	p.DetailDates(res.Body)
	if !p.NeedsDetail {
		return nil
	}
	p.DescriptionHTML = record.Description
	p.DescriptionPlain = plain
	p.NeedsDetail = false
	return nil
}

// Parse reads the careers page. A missing account or a switched-off portal
// still answers HTTP 200 with an error page ("Page does not exist"). Without
// both the portal data and the jobs data the page is an error, never an
// empty board, so stored jobs are not expired by a broken page.
func Parse(body []byte, base, portal string) (platform.Result, error) {
	return parseJobs(body, base, portal, platform.Board{})
}

func parseJobs(body []byte, base, portal string, b platform.Board) (platform.Result, error) {
	inputs := hiddenInputs(body, "pageJson", "jobs")
	pageJSON, ok := inputs["pageJson"]
	if !ok {
		return platform.Result{}, fmt.Errorf("zohorecruit page has no careers portal data (closed or missing portal)")
	}
	jobsJSON, ok := inputs["jobs"]
	if !ok {
		return platform.Result{}, fmt.Errorf("zohorecruit page has no jobs data")
	}
	title, err := portalTitle(pageJSON)
	if err != nil {
		return platform.Result{}, err
	}
	trimmed := bytes.TrimSpace([]byte(jobsJSON))
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return platform.Result{}, fmt.Errorf("zohorecruit jobs data is not a list")
	}
	var jobs []job
	if err := json.Unmarshal(trimmed, &jobs); err != nil {
		return platform.Result{}, fmt.Errorf("zohorecruit jobs data: %w", err)
	}
	// Some lists carry the same signed-out detail payload as a job page.
	// Index it once. It may supply text, never membership.
	details, _ := detailRecords(body)
	out := platform.Result{BoardName: title}
	seen := map[string]int{}
	for _, j := range jobs {
		id := strings.TrimSpace(string(j.ID))
		title := strings.TrimSpace(j.PostingTitle)
		if title == "" {
			title = strings.TrimSpace(j.OpeningName)
		}
		if id == "" || title == "" {
			return platform.Result{}, fmt.Errorf("zohorecruit job missing id or title")
		}
		if j.Publish != nil && j.Publish.explicit && !j.Publish.value {
			continue
		}
		if i, ok := seen[id]; ok {
			next := j.posting(id, title, base, portal)
			b.CheckDuplicate(out.Postings[i], next, false)
			out.Postings[i].MergeRepeatedDate(next)
			continue
		}
		if len(out.Postings) >= MaxJobs {
			out.Truncated = true
			break
		}
		seen[id] = len(out.Postings)
		p := j.posting(id, title, base, portal)
		if b.Token == platform.ColruytHost {
			path := colruytPath(id, title)
			if path == "" {
				return platform.Result{}, fmt.Errorf("invalid Colruyt job route")
			}
			p.ApplyURL = base + path
		}
		if record, ok := details[id]; ok && numericZohoID(id) {
			if text := htmltext.ToText(record.Description); p.NeedsDetail && strings.TrimSpace(text) != "" && !teaser(text) {
				p.DescriptionHTML, p.DescriptionPlain, p.NeedsDetail, p.ListSignature = record.Description, text, false, ""
				record.dates(&p)
			}
		}
		out.Postings = append(out.Postings, p)
	}
	// Let all list rows for the same job vote before trying a new opening
	// date. A detail request or an existing title day takes precedence.
	for i := range out.Postings {
		p := &out.Postings[i]
		if record, ok := details[p.SourceJobID]; ok && !p.NeedsDetail && numericZohoID(p.SourceJobID) && p.PostedAt == nil && !p.DateConflict {
			prior := *p
			if prior.ResolveDate(time.Time{}) == nil && !prior.DateConflict {
				record.opened(p)
			}
		}
	}
	return out, nil
}

// hiddenInputs returns the value of each wanted hidden input by id. Values
// are entity-encoded JSON and may contain a raw '>', so a real HTML
// tokenizer is used rather than a pattern.
func hiddenInputs(body []byte, ids ...string) map[string]string {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := map[string]string{}
	z := html.NewTokenizer(bytes.NewReader(body))
	for len(out) < len(want) {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		name, hasAttr := z.TagName()
		if string(name) != "input" || !hasAttr {
			continue
		}
		var id, typ, value string
		hasValue := false
		for {
			k, v, more := z.TagAttr()
			switch string(k) {
			case "id":
				id = string(v)
			case "type":
				typ = strings.ToLower(string(v))
			case "value":
				value, hasValue = string(v), true
			}
			if !more {
				break
			}
		}
		if typ == "hidden" && want[id] && hasValue {
			if _, dup := out[id]; !dup {
				out[id] = value
			}
		}
	}
	return out
}

// portalTitle requires a careers page. The sanitised fixture marks that page
// with a section block whose blocktype is "jobs". A title is optional. An
// empty detail object has no such marker, so an empty job list on it is a
// board failure and cannot advance misses.
func portalTitle(pageJSON string) (string, error) {
	var root struct {
		Detail json.RawMessage `json:"detail"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(pageJSON)), &root); err != nil {
		return "", fmt.Errorf("zohorecruit portal data is not valid JSON")
	}
	detail := bytes.TrimSpace(root.Detail)
	if len(detail) == 0 || detail[0] != '{' {
		return "", fmt.Errorf("zohorecruit portal data is not a careers page")
	}
	var page struct {
		Adv struct {
			Meta struct {
				Title string `json:"title"`
			} `json:"meta"`
		} `json:"advsettings"`
		Section struct {
			Data []struct {
				BlockType string `json:"blocktype"`
			} `json:"data"`
		} `json:"section"`
	}
	if err := json.Unmarshal(detail, &page); err != nil {
		return "", fmt.Errorf("zohorecruit portal data is not a careers page")
	}
	jobsSection := false
	for _, block := range page.Section.Data {
		if block.BlockType == "jobs" {
			jobsSection = true
			break
		}
	}
	if !jobsSection {
		return "", fmt.Errorf("zohorecruit portal data has no jobs section")
	}
	return strings.TrimSpace(page.Adv.Meta.Title), nil
}

// publishFlag is an explicit true or false. null and a missing field stay
// unset. Any other token is rejected so it cannot be skipped as unpublished.
type publishFlag struct {
	explicit bool
	value    bool
}

func (p *publishFlag) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.ToLower(string(bytes.TrimSpace(b))), `"`)
	switch s {
	case "true":
		*p = publishFlag{explicit: true, value: true}
		return nil
	case "false":
		*p = publishFlag{explicit: true, value: false}
		return nil
	default:
		return fmt.Errorf("unsupported publish value %s", bytes.TrimSpace(b))
	}
}

// flexBool accepts true/false, "true"/"false" and null (false).
type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	*f = strings.Trim(strings.ToLower(string(bytes.TrimSpace(b))), `"`) == "true"
	return nil
}

type job struct {
	platform.PublicationAliases
	FirstPublished  string `json:"firstPublishedAt"`
	DatePosted      string `json:"datePosted"`
	PublishedAt     string `json:"publishedAt"`
	PostedOn        string `json:"postedOn"`
	PublishedOn     string `json:"Published_On"`
	PostingDate     string `json:"Posting_Date"`
	DatePostedUnder string `json:"Date_Posted"`

	ID           platform.FlexID `json:"id"`
	PostingTitle string          `json:"Posting_Title"`
	OpeningName  string          `json:"Job_Opening_Name"`
	OpeningID    platform.FlexID `json:"Job_Opening_ID"`
	City         string          `json:"City"`
	State        string          `json:"State"`
	Country      string          `json:"Country"`
	Remote       flexBool        `json:"Remote_Job"`
	JobType      string          `json:"Job_Type"`
	Experience   string          `json:"Work_Experience"`
	DateOpened   string          `json:"Date_Opened"`
	Description  string          `json:"Job_Description"`
	Publish      *publishFlag    `json:"Publish"`
}

// Ellipses and a dangling connective at the cut are evidence of a
// preview. A missing full stop alone is common in headings and lists.
var cutEnd = regexp.MustCompile(`(?i)(?:\.{3,}|…|\s(?:and|or|the|with|to|for|of|in|including|a|an))\s*$`)

func teaser(text string) bool { return cutEnd.MatchString(text) }

func (j job) posting(id, title, base, portal string) platform.Posting {
	remote := bool(j.Remote)
	city, state, country := strings.TrimSpace(j.City), strings.TrimSpace(j.State), strings.TrimSpace(j.Country)
	// The record id is unique across the account, and one opening can be
	// listed on several portals of the same account. Using it as the
	// requisition lets CR-8 merge those listings into one job.
	req := strings.TrimSpace(string(j.OpeningID))
	if req == "" {
		req = id
	}
	plain := htmltext.ToText(j.Description)
	p := platform.Posting{
		SourceJobID:   id,
		RequisitionID: req,
		Title:         title,
		ApplyURL:      base + "/jobs/" + url.PathEscape(portal) + "/" + id + "/" + Slug(title) + "?source=CareerSite",

		DescriptionHTML:  j.Description,
		DescriptionPlain: plain,
		NeedsDetail:      strings.TrimSpace(plain) == "",
		Employment:       Employment(j.JobType, title),
		Experience:       strings.TrimSpace(j.Experience),
	}
	if teaser(plain) {
		p.NeedsDetail = true
		p.ListSignature = fmt.Sprintf("zoho-%x", sha256.Sum256([]byte(id+"\x00"+title+"\x00"+j.Description)))
	}
	if city != "" || state != "" || country != "" || remote {
		p.Locations = []platform.Location{{Text: platform.JoinFields(city, state, country), City: city, Region: state, Country: country, Remote: &remote}}
	}
	j.dates(&p)
	if remote {
		p.Workplace = "remote"
	}
	return p
}

// Preserve adjacent separators on the custom portal, including the three
// hyphens produced by a space, a dash and a space. Use the same public URL
// for detail and Apply so the robots check includes the actual query.
var colruytSeparator = regexp.MustCompile(`[^A-Za-z0-9]`)

func colruytPath(id, title string) string {
	slug := strings.Trim(colruytSeparator.ReplaceAllString(title, "-"), "-")
	if !numericZohoID(id) || slug == "" {
		return ""
	}
	return "/jobs/Careers/" + id + "/" + slug + "?source=CareerSite"
}

var slugJunk = regexp.MustCompile(`[^A-Za-z0-9]+`)

// Slug builds the readable part of a Zoho job URL from the title. Zoho
// resolves the job by its id; the slug is cosmetic.
func Slug(title string) string {
	s := strings.Trim(slugJunk.ReplaceAllString(title, "-"), "-")
	if s == "" {
		return "job"
	}
	return s
}

// Employment normalises Zoho's free job-type picklist. Accounts rename values,
// so typos and combined labels are mapped here; parse.JobType does the rest.
func Employment(jobType, title string) string {
	t := strings.ToLower(strings.TrimSpace(jobType))
	switch {
	case t == "":
		return ""
	case strings.Contains(t, "intern") && strings.Contains(t, "apprentic"):
		// "Apprenticeship / Internship": the title says which one it is.
		if strings.Contains(strings.ToLower(title), "apprentic") {
			return "Apprenticeship"
		}
		return "Internship"
	case strings.Contains(t, "freelance"):
		return "Contract"
	case strings.Contains(t, "parmanent"):
		return "Permanent"
	}
	return strings.TrimSpace(jobType)
}

func numericZohoID(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 40 {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// detailRecord reads the one careers payload embedded as
// var jobs = JSON.parse('...'). The quotes inside that string are JavaScript
// escapes, never evaluated. A second payload, or more than one record with the
// requested id, is ambiguous and is not used.
func detailRecord(body []byte, wantID string) (job, error) {
	records, err := detailRecords(body)
	if err != nil {
		return job{}, err
	}
	match, ok := records[wantID]
	if !ok || match.ID == "" {
		return job{}, fmt.Errorf("%w: zohorecruit detail does not uniquely match the listing", platform.ErrInvalidPortal)
	}
	return match, nil
}

func detailRecords(body []byte) (map[string]job, error) {
	s := string(body)
	var found []job
	payloads := 0
	for from := 0; from < len(s); {
		start, next := detailLiteral(s, from)
		if start < 0 {
			if next <= from {
				break
			}
			from = next
			continue
		}
		raw, end, ok := jsSingleQuoted(s[start:])
		if !ok {
			from = start + 1
			continue
		}
		from = start + end
		raw = strings.TrimSpace(raw)
		if !strings.HasPrefix(raw, "[") {
			continue
		}
		var records []job
		if err := json.Unmarshal([]byte(raw), &records); err != nil {
			return nil, fmt.Errorf("%w: zohorecruit detail payload is not a job list", platform.ErrInvalidPortal)
		}
		payloads++
		if payloads > 1 {
			return nil, fmt.Errorf("%w: zohorecruit detail page is ambiguous", platform.ErrInvalidPortal)
		}
		found = records
	}
	if payloads != 1 {
		return nil, fmt.Errorf("%w: zohorecruit detail has no job payload", platform.ErrInvalidPortal)
	}
	byID := make(map[string]job, len(found))
	for _, record := range found {
		id := strings.TrimSpace(string(record.ID))
		if _, dup := byID[id]; dup {
			record = job{}
		}
		byID[id] = record
	}
	return byID, nil
}

// detailLiteral returns the index of the first character inside a
// var jobs = JSON.parse('...') literal, and where a failed match should resume.
func detailLiteral(s string, from int) (int, int) {
	const key = "JSON.parse"
	i := strings.Index(s[from:], key)
	if i < 0 {
		return -1, len(s)
	}
	i += from
	resume := i + len(key)
	if !jobsAssignment(s[:i]) {
		return -1, resume
	}
	j := skipSpace(s, resume)
	if j >= len(s) || s[j] != '(' {
		return -1, resume
	}
	j = skipSpace(s, j+1)
	if j >= len(s) || s[j] != '\'' {
		return -1, resume
	}
	return j + 1, resume
}

func jobsAssignment(head string) bool {
	i := trimSpaceEnd(head, len(head))
	if !strings.HasSuffix(head[:i], "=") {
		return false
	}
	i = trimSpaceEnd(head, i-1)
	if !hasSuffixWord(head[:i], "jobs") {
		return false
	}
	i = trimSpaceEnd(head, i-len("jobs"))
	return hasSuffixWord(head[:i], "var")
}

func hasSuffixWord(s, word string) bool {
	if !strings.HasSuffix(s, word) {
		return false
	}
	if len(s) == len(word) {
		return true
	}
	return !unicode.IsLetter(rune(s[len(s)-len(word)-1])) && !unicode.IsDigit(rune(s[len(s)-len(word)-1]))
}

func trimSpaceEnd(s string, i int) int {
	for i > 0 && (s[i-1] == ' ' || s[i-1] == '\t' || s[i-1] == '\n' || s[i-1] == '\r') {
		i--
	}
	return i
}

func skipSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

// jsSingleQuoted decodes one JavaScript single-quoted literal. end is the
// number of source bytes consumed, including the closing quote. \xNN is the
// Unicode scalar U+00NN, and a \u surrogate pair is one supplementary
// character. A lone surrogate or a truncated escape rejects the literal.
func jsSingleQuoted(s string) (string, int, bool) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' {
			return b.String(), i + 1, true
		}
		if c == '\n' || c == '\r' {
			return "", 0, false
		}
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		if i+1 >= len(s) {
			return "", 0, false
		}
		i++
		switch s[i] {
		case '\\', '\'', '"', '/':
			b.WriteByte(s[i])
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case '-':
			b.WriteByte('-')
		case 'x':
			if i+2 >= len(s) {
				return "", 0, false
			}
			n, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
			if err != nil {
				return "", 0, false
			}
			b.WriteRune(rune(n))
			i += 2
		case 'u':
			r, n, ok := jsUnicodeEscape(s[i+1:])
			if !ok {
				return "", 0, false
			}
			b.WriteRune(r)
			i += n
		default:
			return "", 0, false
		}
	}
	return "", 0, false
}

// jsUnicodeEscape reads one Unicode scalar from the bytes after a \u.
// n is how many of those bytes it consumed. A high surrogate must be
// followed immediately by a low-surrogate \u escape.
func jsUnicodeEscape(s string) (r rune, n int, ok bool) {
	if len(s) < 4 {
		return 0, 0, false
	}
	unit, err := strconv.ParseUint(s[:4], 16, 16)
	if err != nil {
		return 0, 0, false
	}
	r = rune(unit)
	if !utf16.IsSurrogate(r) {
		return r, 4, true
	}
	if r > 0xDBFF || len(s) < 10 || s[4] != '\\' || s[5] != 'u' {
		return 0, 0, false
	}
	low, err := strconv.ParseUint(s[6:10], 16, 16)
	if err != nil {
		return 0, 0, false
	}
	lr := rune(low)
	if lr < 0xDC00 || lr > 0xDFFF {
		return 0, 0, false
	}
	r = utf16.DecodeRune(r, lr)
	if r == unicode.ReplacementChar {
		return 0, 0, false
	}
	return r, 10, true
}

var openingPeriod = regexp.MustCompile(`^[0-9]{4}(-[0-9]{2})?$`)

func (j job) dates(p *platform.Posting) {
	j.ApplyDates(p)
	p.OfferDate("original.firstPublishedAt", j.FirstPublished)
	p.OfferDate("datePosted", j.DatePosted)
	p.OfferDate("publishedAt", j.PublishedAt)
	p.OfferDate("postedOn", j.PostedOn)
	p.OfferDate("Published_On", j.PublishedOn)
	p.OfferDate("Posting_Date", j.PostingDate)
	p.OfferDate("Date_Posted", j.DatePostedUnder)
	j.opened(p)
	p.LabelledDates(htmltext.ToText(j.Description))
}

func (j job) opened(p *platform.Posting) {
	// Keep the existing full-date grammar. Resolve literal periods through
	// the shared validator without inventing a timestamp or admitting ages.
	if raw := strings.TrimSpace(j.DateOpened); platform.ParseTime(raw) != nil || openingPeriod.MatchString(raw) {
		p.OfferDate("Date_Opened", raw)
	}
}
