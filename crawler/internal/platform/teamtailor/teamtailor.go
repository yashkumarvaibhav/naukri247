// Package teamtailor reads a public Teamtailor careers RSS feed.
//
// The feed is the jobs page plus ".rss", paged with the documented offset and
// per_page parameters. This package does not call api.teamtailor.com and does
// not send an employer API key.
package teamtailor

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const (
	// pageSize is the vendor's documented default page. A full page is not
	// the end of the feed; the next offset has to come back short.
	pageSize = 100
	// maxPages bounds one board. 50 full pages is 5,000 jobs. Hitting the
	// cap marks the result truncated so stored jobs are not expired.
	maxPages = 50
)

var (
	feedPath            = regexp.MustCompile(`^/(?:[a-z]{2}(?:-[a-z]{2})?/)?jobs\.rss$`)
	guidPattern         = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	jobRequisition      = regexp.MustCompile(`/jobs/(\d+)-`)
	verificationJobPath = regexp.MustCompile(`^/(?:[a-z]{2}(?:-[a-z]{2})?/)?jobs/[0-9]+-[A-Za-z0-9%_-]+/?$`)
)

// Source reads one employer's public jobs RSS feed.
type Source struct{}

// Fetch pages the supplied careers feed. The board token is that feed URL.
// Tenant, site, and wd stay empty: the locale is part of the token path, and
// every later page keeps that same path.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	feed, err := validFeed(b)
	if err != nil {
		return platform.Result{}, err
	}
	ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	base := platform.BaseURL(ctx, feed.Scheme+"://"+feed.Host)
	first := pageRequest(base, feed, 0)
	c.MinimumHostDelay(first, time.Second)
	headers := map[string]string{
		"Accept": "application/rss+xml, application/xml, text/xml;q=0.9, */*;q=0.1",
	}
	limit := b.PageCap
	if limit <= 0 || limit > maxPages {
		limit = maxPages
	}
	seenID := map[string]struct{}{}
	seenPage := map[string]struct{}{}
	var out platform.Result
	offset := 0
	for page := 0; page < limit; page++ {
		res, err := c.Get(ctx, pageRequest(base, feed, offset), headers)
		if err != nil {
			return platform.Result{}, err
		}
		if res.Status != http.StatusOK {
			return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: feed.Path}
		}
		title, posts, err := parseFeed(res.Body, feed.Host, b.VerifyOnly)
		if err != nil {
			return platform.Result{}, err
		}
		if page == 0 {
			out.BoardName = title
		}
		if len(posts) > pageSize {
			return platform.Result{}, feedError("teamtailor page is longer than per_page")
		}
		sig := pageSignature(posts)
		if sig != "" {
			if _, ok := seenPage[sig]; ok {
				return platform.Result{}, feedError("repeated teamtailor page")
			}
			seenPage[sig] = struct{}{}
		}
		for _, p := range posts {
			if _, ok := seenID[p.SourceJobID]; ok {
				return platform.Result{}, feedError("repeated teamtailor page")
			}
			seenID[p.SourceJobID] = struct{}{}
			out.Postings = append(out.Postings, p)
		}
		if len(posts) < pageSize {
			return out, nil
		}
		// A full page, an early stop, or the page cap is not a complete list.
		if page+1 == limit || (b.ShouldStop != nil && b.ShouldStop(out.Postings)) {
			out.Truncated = true
			return out, nil
		}
		offset += len(posts)
	}
	out.Truncated = true
	return out, nil
}

// Detail does not fetch. The RSS item already carries the description.
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return nil
}

func validFeed(b platform.Board) (*url.URL, error) {
	if b.Tenant != "" || b.Site != "" || b.WD != "" {
		return nil, feedError("teamtailor identity is the feed URL")
	}
	if !platform.ValidCareerURL(b.Token) {
		return nil, feedError("teamtailor feed must be a public https url")
	}
	u, err := url.Parse(b.Token)
	if err != nil || u.RawQuery != "" || u.ForceQuery {
		return nil, feedError("teamtailor feed must be a public https url")
	}
	u.Host = strings.ToLower(u.Hostname())
	if apiHost(u.Host) {
		return nil, feedError("teamtailor account api is not the public rss feed")
	}
	if u.EscapedPath() != u.Path || !feedPath.MatchString(u.Path) {
		return nil, feedError("teamtailor feed path must be /jobs.rss or /{locale}/jobs.rss")
	}
	return u, nil
}

func apiHost(host string) bool {
	switch host {
	case "api.teamtailor.com", "api.na.teamtailor.com", "api.au.teamtailor.com":
		return true
	default:
		return false
	}
}

func pageRequest(base string, feed *url.URL, offset int) string {
	q := url.Values{}
	q.Set("offset", strconv.Itoa(offset))
	q.Set("per_page", strconv.Itoa(pageSize))
	return base + feed.Path + "?" + q.Encode()
}

func pageSignature(posts []platform.Posting) string {
	if len(posts) == 0 {
		return ""
	}
	ids := make([]string, len(posts))
	for i, p := range posts {
		ids[i] = p.SourceJobID
	}
	return strings.Join(ids, "\n")
}

type element struct {
	name string
	text string
	kids []element
}

func parseFeed(body []byte, feedHost string, verifyOnly bool) (string, []platform.Posting, error) {
	root, err := decode(body)
	if err != nil {
		return "", nil, err
	}
	channels := named(root, "channel")
	// A second channel makes the document ambiguous: using the first one could
	// hide jobs and age the stored rows out.
	if len(channels) != 1 {
		return "", nil, feedError("malformed teamtailor feed")
	}
	channel := channels[0]
	var posts []platform.Posting
	for _, kid := range channel.kids {
		if kid.name != "item" {
			continue
		}
		p, err := parseItem(kid, feedHost, verifyOnly)
		if err != nil {
			return "", nil, err
		}
		posts = append(posts, p)
	}
	title := strings.TrimSpace(child(channel, "title"))
	// An empty list is complete only when the channel identifies itself.
	// A bare channel is not evidence that the employer has no jobs.
	if len(posts) == 0 && title == "" {
		return "", nil, feedError("teamtailor channel is not identified")
	}
	return title, posts, nil
}

func parseItem(item element, feedHost string, verifyOnly bool) (platform.Posting, error) {
	id := strings.ToLower(strings.TrimSpace(child(item, "guid")))
	if !guidPattern.MatchString(id) {
		return platform.Posting{}, feedError("teamtailor item is missing a global id")
	}
	title := child(item, "title")
	if title == "" {
		return platform.Posting{}, feedError("teamtailor item is missing a title")
	}
	href, requisition, err := careerLink(feedHost, child(item, "link"), verifyOnly)
	if err != nil {
		return platform.Posting{}, err
	}
	posted, err := parsePubDate(child(item, "pubdate"))
	if err != nil {
		return platform.Posting{}, err
	}
	desc := description(item)
	plain := htmltext.Normalize(desc)
	if strings.TrimSpace(plain) == "" {
		return platform.Posting{}, feedError("teamtailor item is missing a description")
	}
	workplace, remote, err := remoteStatus(child(item, "remotestatus"))
	if err != nil {
		return platform.Posting{}, err
	}
	return platform.Posting{
		SourceJobID:      id,
		RequisitionID:    requisition,
		Title:            title,
		Department:       platform.JoinFields(child(item, "department"), child(item, "division")),
		Team:             child(item, "role"),
		Locations:        locations(item, remote),
		ApplyURL:         href,
		PostedAt:         &posted,
		DescriptionHTML:  desc,
		DescriptionPlain: plain,
		Workplace:        workplace,
	}, nil
}

func description(item element) string {
	for _, kid := range item.kids {
		if kid.name != "description" {
			continue
		}
		if strings.TrimSpace(kid.text) != "" {
			return strings.TrimSpace(kid.text)
		}
		return kid.characterData()
	}
	return ""
}

// remoteStatus maps the feed value. none is not remote. fully and hybrid set
// the location flag. temporary is a remote status but still only a flag:
// the caller must not treat that flag, by itself, as India eligibility.
func remoteStatus(raw string) (string, *bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "none":
		return "", nil, nil
	case "onsite", "on-site", "on_site":
		return "onsite", flag(false), nil
	case "hybrid":
		return "hybrid", flag(true), nil
	case "fully", "full", "remote":
		return "remote", flag(true), nil
	case "temporary":
		return "temporary", flag(true), nil
	default:
		return "", nil, feedError("teamtailor remote status is not a known value")
	}
}

func flag(on bool) *bool {
	v := on
	return &v
}

func locations(item element, remote *bool) []platform.Location {
	var nodes []element
	for _, kid := range item.kids {
		switch kid.name {
		case "location":
			nodes = append(nodes, kid)
		case "locations":
			nested := named(kid, "location")
			if len(nested) == 0 {
				if strings.TrimSpace(kid.text) != "" {
					nodes = append(nodes, element{text: strings.TrimSpace(kid.text)})
				}
				continue
			}
			nodes = append(nodes, nested...)
		}
	}
	var out []platform.Location
	for _, n := range nodes {
		loc, ok := readLocation(n, remote)
		if ok {
			out = append(out, loc)
		}
	}
	if len(out) == 0 && remote != nil {
		// Keep the flag on the posting without inventing a country.
		out = []platform.Location{{Remote: remote}}
	}
	return out
}

func readLocation(n element, remote *bool) (platform.Location, bool) {
	if len(n.kids) == 0 {
		text := strings.TrimSpace(n.text)
		if text == "" {
			return platform.Location{}, false
		}
		return platform.Location{Text: text, Remote: remote}, true
	}
	name := child(n, "name")
	address := child(n, "address")
	zip := firstText(child(n, "zip"), child(n, "postalcode"))
	city := child(n, "city")
	region := firstText(child(n, "region"), child(n, "state"))
	country := firstText(child(n, "country"), child(n, "countrycode"), child(n, "country-code"))
	if name == "" && address == "" && zip == "" && city == "" && region == "" && country == "" {
		return platform.Location{}, false
	}
	cityField := city
	if cityField == "" {
		cityField = name
	}
	return platform.Location{
		Text:    platform.JoinFields(name, address, zip, city, region, country),
		City:    cityField,
		Region:  region,
		Country: country,
		Remote:  remote,
	}, true
}

func careerLink(feedHost, raw string, verifyOnly bool) (string, string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Port() != "" {
		return "", "", feedError("teamtailor career link is outside the feed")
	}
	offHost := !strings.EqualFold(u.Hostname(), feedHost)
	if u.Hostname() == "" || (offHost && !verifyOnly) {
		return "", "", feedError("teamtailor career link is outside the feed")
	}
	path := u.EscapedPath()
	low := strings.ToLower(path)
	if strings.HasSuffix(low, ".rss") || !strings.Contains(low, "/jobs/") {
		return "", "", feedError("teamtailor career link is not a job page")
	}
	requisition := ""
	if m := jobRequisition.FindStringSubmatch(path); m != nil {
		requisition = m[1]
	}
	if offHost {
		if requisition == "" || !verificationJobPath.MatchString(path) || !platform.ValidCareerURL(raw) {
			return "", "", feedError("teamtailor career link is outside the feed")
		}
		// The feed owns the numbered vacancy. Verification can use that path
		// without visiting the employer's branded domain.
		return "https://" + feedHost + path, requisition, nil
	}
	return "https://" + strings.ToLower(u.Hostname()) + path, requisition, nil
}

func parsePubDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC1123Z, time.RFC1123} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, feedError("teamtailor item is missing a publication date")
}

func decode(body []byte) (element, error) {
	body = bytes.TrimSpace(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")))
	if len(body) == 0 || body[0] != '<' {
		return element{}, feedError("malformed teamtailor feed")
	}
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	var stack []*element
	var root *element
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return element{}, fmt.Errorf("%w: malformed teamtailor feed: %v", platform.ErrInvalidPortal, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(stack) == 0 && root != nil {
				return element{}, feedError("malformed teamtailor feed")
			}
			stack = append(stack, &element{name: strings.ToLower(t.Name.Local)})
		case xml.EndElement:
			if len(stack) == 0 {
				return element{}, feedError("malformed teamtailor feed")
			}
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			n.text = strings.TrimSpace(n.text)
			if len(stack) == 0 {
				if root != nil {
					return element{}, feedError("malformed teamtailor feed")
				}
				root = n
			} else {
				parent := stack[len(stack)-1]
				parent.kids = append(parent.kids, *n)
			}
		case xml.CharData:
			if len(stack) == 0 {
				if strings.TrimSpace(string(t)) != "" {
					return element{}, feedError("malformed teamtailor feed")
				}
				continue
			}
			stack[len(stack)-1].text += string(t)
		case xml.Comment, xml.ProcInst, xml.Directive:
		}
	}
	if root == nil || len(stack) != 0 || root.name != "rss" {
		return element{}, feedError("malformed teamtailor feed")
	}
	return *root, nil
}

func (e element) characterData() string {
	var b strings.Builder
	var walk func(element)
	walk = func(cur element) {
		if text := strings.TrimSpace(cur.text); text != "" {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(text)
		}
		for _, kid := range cur.kids {
			walk(kid)
		}
	}
	walk(e)
	return b.String()
}

func named(e element, name string) []element {
	var out []element
	for _, kid := range e.kids {
		if kid.name == name {
			out = append(out, kid)
		}
	}
	return out
}

func child(e element, name string) string {
	for _, kid := range named(e, name) {
		if text := strings.TrimSpace(kid.text); text != "" {
			return text
		}
		if text := kid.characterData(); text != "" {
			return text
		}
	}
	return ""
}

func firstText(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func feedError(msg string) error {
	return fmt.Errorf("%w: %s", platform.ErrInvalidPortal, msg)
}
