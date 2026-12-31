// Package recruitee reads one employer's public company XML feed.
// The document is GET https://{company}.recruitee.com/api/offers.xml.
// It does not call the JSON offers API or send a Careers Site token.
package recruitee

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/publicsuffix"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const offerPath = "/api/offers.xml"

// MaxOffers bounds one document. A longer document is cut and marked
// Truncated so the unseen tail cannot expire stored jobs.
const MaxOffers = 5000

// Source is the Recruitee company XML connector.
type Source struct{}

// Fetch reads the employer's offers document through the shared HTTP client.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Recruitee) {
		return platform.Result{}, fmt.Errorf("%w: invalid Recruitee host", platform.ErrInvalidPortal)
	}
	origin := "https://" + b.Token
	base := platform.BaseURL(ctx, origin)
	ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	c.MinimumHostDelay(base, time.Second)
	headers := map[string]string{"Accept": "application/xml, text/xml;q=0.9"}
	if b.ETag != "" {
		headers["If-None-Match"] = b.ETag
	}
	res, err := c.Get(ctx, base+offerPath, headers)
	if err != nil {
		return platform.Result{}, err
	}
	if res.Status == http.StatusNotModified && b.ETag != "" {
		return platform.Result{NotModified: true, ETag: firstNonEmpty(res.ETag, b.ETag)}, nil
	}
	if res.Status != http.StatusOK {
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: offerPath}
	}
	out, err := Parse(res.Body, b.Token)
	if err != nil {
		return platform.Result{}, err
	}
	out.ETag = res.ETag
	return out, nil
}

// Detail is unused. The company document already carries the description.
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return nil
}

// Parse turns a company offers document into postings. Only status=published
// rows are returned. closed and draft are inactive because the offer element
// says so. Any other status, a second root, trailing markup, a document with
// no offer elements, or inconsistent employer links is rejected so the
// caller cannot expire jobs. The root is either offers or a hash whose only
// element child is one offers container.
func Parse(body []byte, host string) (platform.Result, error) {
	body = bytes.TrimSpace(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")))
	if len(body) == 0 || body[0] != '<' {
		return platform.Result{}, fmt.Errorf("%w: recruitee response is not an offers document", platform.ErrInvalidPortal)
	}
	doc, err := readOffers(body)
	if err != nil {
		return platform.Result{}, err
	}
	if len(doc.Offers) == 0 {
		return platform.Result{}, fmt.Errorf("%w: recruitee offers document has no offers", platform.ErrInvalidPortal)
	}
	var out platform.Result
	out.Truncated = len(doc.Offers) > MaxOffers
	seen := map[string]bool{}
	var company string
	links := documentLinks{board: host}
	for i, offer := range doc.Offers {
		link, err := links.selectLink(offer)
		if err != nil {
			return platform.Result{}, err
		}
		// The host constraint covers inactive rows and the truncated tail.
		if i >= MaxOffers {
			continue
		}
		posting, name, ok, err := offer.posting(host, link)
		if err != nil {
			return platform.Result{}, err
		}
		if name != "" {
			if company == "" {
				company = name
			} else if company != name {
				return platform.Result{}, fmt.Errorf("%w: recruitee document names more than one company", platform.ErrInvalidPortal)
			}
		}
		if posting.SourceJobID == "" || seen[posting.SourceJobID] {
			return platform.Result{}, fmt.Errorf("%w: duplicate recruitee offer id", platform.ErrInvalidPortal)
		}
		seen[posting.SourceJobID] = true
		if !ok {
			continue
		}
		out.Postings = append(out.Postings, posting)
	}
	return out, nil
}

// readOffers decodes one complete document. The root is offers, or hash with
// exactly one direct offers child. xml.Unmarshal stops after the first element,
// so the decoder keeps reading: a second root, a second offers container, any
// other hash child, or trailing markup fails the document.
func readOffers(body []byte) (offersDoc, error) {
	dec := xml.NewDecoder(bytes.NewReader(body))
	start, err := nextStart(dec)
	if err != nil {
		return offersDoc{}, notOffers()
	}
	var doc offersDoc
	switch start.Name.Local {
	case "offers":
		if err := dec.DecodeElement(&doc, &start); err != nil || doc.XMLName.Local != "offers" {
			return offersDoc{}, notOffers()
		}
	case "hash":
		doc, err = readHash(dec)
		if err != nil {
			return offersDoc{}, err
		}
	default:
		return offersDoc{}, notOffers()
	}
	if err := consumeRest(dec); err != nil {
		return offersDoc{}, err
	}
	return doc, nil
}

// readHash accepts one offers element and nothing else as a direct child.
func readHash(dec *xml.Decoder) (offersDoc, error) {
	var doc offersDoc
	var saw bool
	for {
		tok, err := dec.Token()
		if err != nil {
			return offersDoc{}, notOffers()
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local != "offers" || saw {
				return offersDoc{}, notOffers()
			}
			saw = true
			if err := dec.DecodeElement(&doc, &t); err != nil || doc.XMLName.Local != "offers" {
				return offersDoc{}, notOffers()
			}
		case xml.EndElement:
			if !saw {
				return offersDoc{}, notOffers()
			}
			return doc, nil
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return offersDoc{}, notOffers()
			}
		case xml.Comment, xml.ProcInst, xml.Directive:
		default:
			return offersDoc{}, notOffers()
		}
	}
}

func nextStart(dec *xml.Decoder) (xml.StartElement, error) {
	for {
		tok, err := dec.Token()
		if err != nil {
			return xml.StartElement{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return t, nil
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return xml.StartElement{}, io.ErrUnexpectedEOF
			}
		case xml.Comment, xml.ProcInst, xml.Directive:
		default:
			return xml.StartElement{}, io.ErrUnexpectedEOF
		}
	}
}

func consumeRest(dec *xml.Decoder) error {
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: recruitee response has trailing content", platform.ErrInvalidPortal)
		}
		switch t := tok.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return fmt.Errorf("%w: recruitee response has trailing content", platform.ErrInvalidPortal)
			}
		case xml.Comment, xml.ProcInst, xml.Directive:
		default:
			return fmt.Errorf("%w: recruitee response has trailing content", platform.ErrInvalidPortal)
		}
	}
}

func notOffers() error {
	return fmt.Errorf("%w: recruitee response is not an offers document", platform.ErrInvalidPortal)
}

type offersDoc struct {
	XMLName xml.Name `xml:"offers"`
	Offers  []offer  `xml:"offer"`
}

type xmlText struct {
	Raw string `xml:",innerxml"`
}

type linkSet []string

type offer struct {
	ID                string  `xml:"id"`
	Title             string  `xml:"title"`
	Status            string  `xml:"status"`
	PublishedAt       string  `xml:"published-at"`
	PublishedAtUnder  string  `xml:"published_at"`
	CreatedAt         string  `xml:"createdAt"`
	CreatedAtUnder    string  `xml:"created_at"`
	Department        string  `xml:"department"`
	CompanyName       string  `xml:"company-name"`
	CompanyNameUnder  string  `xml:"company_name"`
	Description       xmlText `xml:"description"`
	Requirements      xmlText `xml:"requirements"`
	Country           string  `xml:"country"`
	CountryCode       string  `xml:"country-code"`
	CountryUnder      string  `xml:"country_code"`
	StateName         string  `xml:"state-name"`
	StateUnder        string  `xml:"state_name"`
	City              string  `xml:"city"`
	Location          string  `xml:"location"`
	Remote            string  `xml:"remote"`
	Hybrid            string  `xml:"hybrid"`
	OnSite            string  `xml:"on-site"`
	OnSiteUnder       string  `xml:"on_site"`
	Employment        string  `xml:"employment-type-code"`
	EmploymentUnder   string  `xml:"employment_type_code"`
	Slug              string  `xml:"slug"`
	CareersURL        linkSet `xml:"careers-url"`
	CareersUnder      linkSet `xml:"careers_url"`
	CareersApply      linkSet `xml:"careers-apply-url"`
	CareersApplyUnder linkSet `xml:"careers_apply_url"`
	GUID              linkSet `xml:"guid"`
	Places            []place `xml:"locations>location"`
}

type place struct {
	City         string `xml:"city"`
	Country      string `xml:"country"`
	CountryCode  string `xml:"country-code"`
	CountryUnder string `xml:"country_code"`
	StateName    string `xml:"state-name"`
	StateUnder   string `xml:"state_name"`
	Name         string `xml:"name"`
}

var (
	offerID   = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)
	offerSlug = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,180}$`)
)

// posting reports ok=false for a well-formed offer that is not published.
func (o offer) posting(host, link string) (platform.Posting, string, bool, error) {
	id := strings.TrimSpace(o.ID)
	if !offerID.MatchString(id) {
		return platform.Posting{}, "", false, fmt.Errorf("%w: recruitee offer is missing a stable id", platform.ErrInvalidPortal)
	}
	status := strings.ToLower(strings.TrimSpace(o.Status))
	if status == "" {
		return platform.Posting{}, "", false, fmt.Errorf("%w: recruitee offer %s is missing a status", platform.ErrInvalidPortal, id)
	}
	name, err := companyName(o.CompanyName, o.CompanyNameUnder)
	if err != nil {
		return platform.Posting{}, "", false, err
	}
	switch status {
	case "published":
	case "closed", "draft":
		// The offer element itself names a known inactive status.
		return platform.Posting{SourceJobID: id}, name, false, nil
	default:
		return platform.Posting{}, "", false, fmt.Errorf("%w: recruitee offer %s status %q is not evidence for closing jobs", platform.ErrInvalidPortal, id, status)
	}
	title := strings.TrimSpace(o.Title)
	if title == "" {
		return platform.Posting{}, "", false, fmt.Errorf("%w: recruitee offer %s is missing a title", platform.ErrInvalidPortal, id)
	}
	if link == "" {
		slug := strings.TrimSpace(o.Slug)
		if !offerSlug.MatchString(slug) {
			return platform.Posting{}, "", false, fmt.Errorf("%w: recruitee offer has no official careers link", platform.ErrInvalidPortal)
		}
		link = "https://" + host + "/o/" + slug
	}
	remote, hybrid, onsite := flag(o.Remote), flag(o.Hybrid), flag(pick(o.OnSite, o.OnSiteUnder))
	html, plain := description(o.Description.Raw, o.Requirements.Raw)
	p := platform.Posting{
		SourceJobID: id,
		Title:       title,
		Department:  strings.TrimSpace(o.Department),
		Locations:   o.locations(remote),
		ApplyURL:    link,

		DescriptionHTML:  html,
		DescriptionPlain: plain,
		Workplace:        workplace(remote, hybrid, onsite),
	}
	p.OfferParsedDate("recruitee.published-at", o.PublishedAt, publishedAt(o.PublishedAt))
	p.OfferParsedDate("recruitee.published_at", o.PublishedAtUnder, publishedAt(o.PublishedAtUnder))
	if code := pick(o.Employment, o.EmploymentUnder); parse.JobType(code, "", "") != "unknown" {
		p.Employment = code
	}
	p.OfferDate("recruitee.createdAt", o.CreatedAt)
	p.OfferDate("recruitee.created_at", o.CreatedAtUnder)
	return p, name, true, nil
}

func (o offer) locations(remote bool) []platform.Location {
	text := strings.TrimSpace(o.Location)
	var out []platform.Location
	for _, place := range o.Places {
		loc := platform.Location{
			Label:   text,
			Text:    joinText(text, place.Name),
			City:    strings.TrimSpace(place.City),
			Region:  strings.TrimSpace(pick(place.StateName, place.StateUnder)),
			Country: strings.TrimSpace(pick(place.CountryCode, place.CountryUnder, place.Country)),
			Remote:  remotePtr(remote),
		}
		if placeEmpty(loc) {
			continue
		}
		out = append(out, loc)
	}
	if len(out) > 0 {
		return out
	}
	loc := platform.Location{
		Text:    text,
		City:    strings.TrimSpace(o.City),
		Region:  strings.TrimSpace(pick(o.StateName, o.StateUnder)),
		Country: strings.TrimSpace(pick(o.CountryCode, o.CountryUnder, o.Country)),
		Remote:  remotePtr(remote),
	}
	// The remote boolean is workplace evidence. It is not a place, and it does
	// not make the role eligible for India.
	if placeEmpty(loc) {
		return nil
	}
	return []platform.Location{loc}
}

func placeEmpty(loc platform.Location) bool {
	return loc.City == "" && loc.Region == "" && loc.Country == "" && loc.Text == ""
}

// documentLinks never resolves DNS or fetches a destination. Only the board
// and one additional employer hostname may appear in the XML.
type documentLinks struct {
	board, employer string
}

// Validate every occurrence, including aliases, in the original preference order.
func (d *documentLinks) selectLink(o offer) (string, error) {
	var link string
	for _, group := range []struct {
		values []string
		guid   bool
	}{
		{o.CareersURL, false}, {o.CareersUnder, false}, {o.GUID, true},
		{o.CareersApply, false}, {o.CareersApplyUnder, false},
	} {
		// encoding/xml used to retain the last value for a repeated field.
		for i := len(group.values) - 1; i >= 0; i-- {
			raw := strings.TrimSpace(group.values[i])
			if raw == "" || (group.guid && !looksURL(raw)) {
				continue // GUIDs may be opaque identifiers.
			}
			u, err := url.Parse(raw)
			if err != nil || u.User != nil || strings.ContainsAny(raw, " \\\t\r\n") {
				return "", invalidLink()
			}
			if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
				base := url.URL{Scheme: "https", Host: d.board, Path: "/"}
				u = base.ResolveReference(u)
			}
			if u.Scheme != "https" || u.Host == "" || u.Host != u.Hostname() || !asciiHost(u.Host) {
				return "", invalidLink()
			}
			host := strings.ToLower(u.Host)
			if host != d.board {
				if d.employer == "" && employerHost(host) {
					d.employer = host
				}
				if host != d.employer {
					return "", invalidLink()
				}
			}
			if link == "" {
				u.Host, u.Fragment = host, ""
				link = u.String()
			}
		}
	}
	return link, nil
}

func asciiHost(host string) bool {
	for _, r := range host {
		if r >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func invalidLink() error {
	return fmt.Errorf("%w: recruitee careers link is not on this board", platform.ErrInvalidPortal)
}

func employerHost(host string) bool {
	if !platform.ValidEnterpriseHost(host) || !platform.ValidOwnPageURL("https://"+host) {
		return false
	}
	// Use the bundled suffix table, never a network lookup.
	_, icann := publicsuffix.PublicSuffix(host)
	if _, err := publicsuffix.EffectiveTLDPlusOne(host); err != nil || !icann {
		return false
	}
	for _, domain := range []string{
		"recruitee.com", "greenhouse.io", "greenhouse.com", "lever.co", "ashbyhq.com",
		"smartrecruiters.com", "myworkdayjobs.com", "myworkdaysite.com", "workday.com",
		"workable.com", "keka.com", "zohorecruit.com", "zohorecruit.in", "zohorecruit.eu",
		"eightfold.ai", "oraclecloud.com", "successfactors.com", "successfactors.eu",
		"ripplehire.com", "bamboohr.com", "breezy.hr", "kula.ai", "radancy.com",
		"phenom.com", "phenompeople.com", "freshteam.com", "teamtailor.com",
		"darwinbox.com", "darwinbox.in", "icims.com", "jobvite.com", "taleo.net",
		"recruitee.net", "recruitee.io", "jobs2web.com", "paradox.ai",
		"jobylon.com", "hire.trakstar.com", "workdayjobs.com", "join.com", "bamboohr.co.uk",
		"personio.de", "personio.com", "applytojob.com", "jazz.co", "pinpointhq.com",
	} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return false
		}
	}
	return true
}

func looksURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	return strings.Contains(raw, "://") || strings.HasPrefix(raw, "/")
}

func companyName(hyphen, under string) (string, error) {
	hyphen, under = strings.TrimSpace(hyphen), strings.TrimSpace(under)
	if hyphen != "" && under != "" && hyphen != under {
		return "", fmt.Errorf("%w: recruitee company name does not match", platform.ErrInvalidPortal)
	}
	if hyphen != "" {
		return hyphen, nil
	}
	return under, nil
}

func description(body, requirements string) (string, string) {
	html := strings.TrimSpace(body)
	extra := strings.TrimSpace(requirements)
	switch {
	case html != "" && extra != "":
		html += "\n" + extra
	case html == "":
		html = extra
	}
	return html, htmltext.Normalize(html)
}

func publishedAt(s string) *time.Time {
	if t := platform.PublicationTime(s); t != nil {
		return t
	}
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02 15:04:05 UTC", "2006-01-02 15:04:05 -0700"} {
		if t, err := time.Parse(layout, s); err == nil {
			return platform.Publication(t)
		}
	}
	return nil
}

func workplace(remote, hybrid, onsite bool) string {
	switch {
	case hybrid || (remote && onsite):
		return "hybrid"
	case remote:
		return "remote"
	case onsite:
		return "onsite"
	default:
		return ""
	}
}

func flag(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func remotePtr(on bool) *bool {
	if !on {
		return nil
	}
	v := true
	return &v
}

func pick(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func joinText(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(p)
	}
	return b.String()
}

func firstNonEmpty(vals ...string) string {
	return pick(vals...)
}
