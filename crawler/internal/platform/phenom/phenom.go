// Package phenom reads public careers HTML with embedded Phenom search data.
package phenom

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"golang.org/x/net/html"
)

const maxPages = 100

var (
	searchField = regexp.MustCompile(`"eagerLoadRefineSearch"\s*:\s*\{`)
	detailField = regexp.MustCompile(`"jobDetail"\s*:\s*\{`)
	jobID       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,100}$`)
)

type Source struct{}

type listing struct {
	Status int  `json:"status"`
	Total  *int `json:"totalHits"`
	Hits   *int `json:"hits"`
	Data   struct {
		Jobs       []job `json:"jobs"`
		Selections struct {
			Country []string `json:"country"`
		} `json:"ui_selections"`
	} `json:"data"`
}

type job struct {
	platform.PublicationAliases
	ID          platform.FlexID `json:"jobId"`
	Requisition platform.FlexID `json:"reqId"`
	Title       string          `json:"title"`
	Category    string          `json:"category"`
	Department  string          `json:"department"`
	Employment  string          `json:"type"`
	Location    string          `json:"location"`
	City        string          `json:"city"`
	State       string          `json:"state"`
	Country     string          `json:"country"`
	Locations   []string        `json:"multi_location"`
	RemoteType  string          `json:"RemoteType"`
	Remote      json.RawMessage `json:"remote"`
	Visibility  string          `json:"visibilityType"`
	PostedDate  string          `json:"postedDate"`
	CreatedDate string          `json:"dateCreated"`
	UpdatedDate string          `json:"dateUpdated"`
	PostingEnd  string          `json:"jobPostingEndDate"`
	Teaser      string          `json:"descriptionTeaser"`
}

func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Phenom) {
		return platform.Result{}, fmt.Errorf("%w: invalid Phenom list URL", platform.ErrInvalidPortal)
	}
	ctx = httpclient.WithCareerRequests(ctx)
	listURL, _ := url.Parse(b.Token)
	q := listURL.Query()
	india := q.Get("qcountry") == "India"
	origin := listURL.Scheme + "://" + listURL.Host
	base := platform.BaseURL(ctx, origin)
	publicDetails := detailBase(listURL)
	limit := b.PageCap
	if limit <= 0 || limit > maxPages {
		limit = maxPages
	}
	var out platform.Result
	seen := map[string]int{}
	total, offset := 0, 0
	// Retry pages containing duplicates first, then the pages where those
	// IDs were originally seen. A moving row can leave a gap on either side.
	first := make(map[string]int)
	var duplicates, originals []int
	var repairs *pageRepairs
	width := 0
	for page := range limit {
		if offset == 0 {
			q.Del("from")
		} else {
			q.Set("from", strconv.Itoa(offset))
		}
		request := url.URL{Path: listURL.Path, RawQuery: q.Encode()}
		body, err := read(ctx, c, base+request.String())
		if err != nil {
			return platform.Result{}, err
		}
		list, err := parseList(body)
		if err != nil {
			return platform.Result{}, err
		}
		if countries := list.Data.Selections.Country; india && (len(countries) != 1 || countries[0] != "India") {
			return platform.Result{}, fmt.Errorf("%w: Phenom dropped the India country filter", platform.ErrInvalidPortal)
		}
		n := len(list.Data.Jobs)
		if page == 0 {
			total = *list.Total
			out.ListedTotal = list.Total
			width = n
		} else if *list.Total != total {
			out.Truncated = true
			break
		}
		if n == 0 && offset < total {
			out.Truncated = true
			break
		}
		for _, row := range list.Data.Jobs {
			posting, ok := row.posting(publicDetails)
			if !ok {
				out.Truncated = true
				continue
			}
			if idx, duplicate := seen[posting.SourceJobID]; duplicate {
				signature := out.Postings[idx].ListSignature
				out.Postings[idx].MergeRepeatedDate(posting)
				out.Truncated = out.Truncated || signature != posting.ListSignature
				if repairs == nil {
					duplicates = append(duplicates, offset)
					originals = append(originals, first[posting.SourceJobID])
				} else {
					// A second move can expose a different original page.
					// Keep it behind every first-pass candidate.
					repairs.add(first[posting.SourceJobID])
				}
				continue
			}
			first[posting.SourceJobID] = offset
			seen[posting.SourceJobID] = len(out.Postings)
			out.Postings = append(out.Postings, posting)
		}
		if b.ShouldStop != nil && b.ShouldStop(out.Postings) {
			out.Truncated = true
			break
		}
		if len(seen) >= total {
			break
		}
		if repairs == nil {
			offset += n
			if offset < total {
				continue
			}
			repairs = repairOffsets(page+1, width, duplicates, originals)
		}
		if out.Truncated || repairs.next == len(repairs.offsets) {
			break
		}
		offset = repairs.offsets[repairs.next]
		repairs.next++
	}
	out.Truncated = out.Truncated || len(seen) != total
	return out, nil
}

type pageRepairs struct {
	offsets []int // Includes consumed offsets so each is tried at most once.
	next    int
	budget  int
}

func (r *pageRepairs) add(offset int) {
	if len(r.offsets) < r.budget && !slices.Contains(r.offsets, offset) {
		r.offsets = append(r.offsets, offset)
	}
}

func repairOffsets(pages, width int, duplicates, originals []int) *pageRepairs {
	// Preserve the existing two-page boundary probe for tiny lists.
	if pages == 2 && width > 1 && len(duplicates) > 0 {
		return &pageRepairs{offsets: []int{width / 2}, budget: 1}
	}
	repairs := &pageRepairs{budget: pages / 4}
	for _, offset := range append(duplicates, originals...) {
		if len(repairs.offsets) == repairs.budget {
			break
		}
		repairs.add(offset)
	}
	return repairs
}

func parseList(body []byte) (listing, error) {
	var result listing
	if err := decodeEmbedded(body, searchField, &result); err != nil {
		return listing{}, err
	}
	if result.Status != http.StatusOK || result.Total == nil || *result.Total < 0 ||
		result.Hits == nil || *result.Hits != len(result.Data.Jobs) ||
		(*result.Total == 0 && len(result.Data.Jobs) != 0) {
		return listing{}, fmt.Errorf("%w: incomplete Phenom embedded list", platform.ErrInvalidPortal)
	}
	return result, nil
}

func decodeEmbedded(body []byte, field *regexp.Regexp, dst any) error {
	tokens := html.NewTokenizer(bytes.NewReader(body))
	inScript := false
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return fmt.Errorf("%w: Phenom has no matching public embedded data", platform.ErrInvalidPortal)
		case html.StartTagToken:
			name, _ := tokens.TagName()
			inScript = string(name) == "script"
		case html.EndTagToken:
			inScript = false
		case html.TextToken:
			if !inScript {
				continue
			}
			raw := tokens.Text()
			match := field.FindIndex(raw)
			if match == nil {
				continue
			}
			if err := json.NewDecoder(bytes.NewReader(raw[match[1]-1:])).Decode(dst); err != nil {
				return fmt.Errorf("%w: malformed Phenom embedded data", platform.ErrInvalidPortal)
			}
			return nil
		}
	}
}

func detailBase(list *url.URL) string {
	dir := path.Dir(strings.TrimSuffix(list.Path, "/"))
	return list.Scheme + "://" + list.Host + dir + "/job/"
}

func (j job) posting(detail string) (platform.Posting, bool) {
	id, req := string(j.ID), string(j.Requisition)
	title := strings.TrimSpace(j.Title)
	if !jobID.MatchString(id) || !jobID.MatchString(req) || title == "" ||
		(j.Visibility != "" && !publicVisibility(j.Visibility)) {
		return platform.Posting{}, false
	}
	j.Locations = slices.Clone(j.Locations)
	slices.Sort(j.Locations)
	metadata, _ := json.Marshal(j)
	posting := platform.Posting{
		SourceJobID: id, RequisitionID: req, Title: title, ApplyURL: detail + id,
		Department: platform.JoinFields(j.Department, j.Category),
		Employment: j.Employment, Workplace: strings.TrimSpace(j.RemoteType),
		NeedsDetail:   true,
		ListSignature: fmt.Sprintf("%x", sha256.Sum256(metadata)),
	}
	posting.OfferDate("phenom.postedDate", j.PostedDate)
	j.ApplyDates(&posting)
	primary := platform.Location{Text: j.Location, City: j.City, Region: j.State, Country: j.Country}
	if strings.EqualFold(posting.Workplace, "Remote") || string(j.Remote) == "true" || strings.EqualFold(string(j.Remote), `"yes"`) {
		remote := true
		primary.Remote = &remote
		posting.Workplace = "remote"
	}
	posting.Locations = []platform.Location{primary}
	for _, location := range j.Locations {
		if location = strings.TrimSpace(location); location != "" && location != j.Location {
			posting.Locations = append(posting.Locations, platform.Location{Text: location})
		}
	}
	return posting, true
}

func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if !b.Valid(platform.Phenom) || !jobID.MatchString(p.SourceJobID) {
		return fmt.Errorf("%w: invalid Phenom detail identity", platform.ErrInvalidPortal)
	}
	ctx = httpclient.WithCareerRequests(ctx)
	listURL, _ := url.Parse(b.Token)
	origin := listURL.Scheme + "://" + listURL.Host
	detailURL := detailBase(listURL) + p.SourceJobID
	wireURL := platform.BaseURL(ctx, origin) + strings.TrimPrefix(detailURL, origin)
	body, err := read(ctx, c, wireURL)
	if err != nil {
		return err
	}
	if err := applyDetail(body, detailURL, p); err != nil {
		return fmt.Errorf("%w: %w", ErrDeferred, err)
	}
	return nil
}

// ErrDeferred marks only unusable content from a successful public GET.
var ErrDeferred = errors.New("deferred Phenom detail")

func publicVisibility(v string) bool {
	return strings.EqualFold(v, "External") || strings.EqualFold(v, "Internal/External")
}

func applyDetail(body []byte, page string, p *platform.Posting) error {
	p.Evidence = platform.DetailEvidence{}
	postings, broken := jsonld.ParseJobPostings(string(body), page, time.Now())
	var anonymous, matched *platform.Posting
	for i := range postings {
		detail := &postings[i]
		if detail.DescriptionPlain == "" {
			continue
		}
		if detail.RequisitionID == p.RequisitionID && p.RequisitionID != "" {
			if matched == nil {
				matched = detail
			} else {
				matched.MergeDate(*detail)
				if !strings.EqualFold(matched.Evidence.HiringOrganization, detail.Evidence.HiringOrganization) {
					matched.Evidence.HiringOrganization = ""
				}
				matched.Locations = append(matched.Locations, detail.Locations...)
			}
		}
		if detail.RequisitionID == "" {
			anonymous = detail
		}
	}
	if matched != nil {
		if broken {
			matched.Evidence.HiringOrganization = ""
		}
		for _, loc := range matched.Locations {
			if loc.City != "" {
				matched.Evidence.Localities = append(matched.Evidence.Localities, loc.City)
			}
		}
		// Markup proves the requisition. Only merge embedded evidence that
		// independently passes the same identity and public status checks.
		if state, err := matchedEmbedded(body, p); err == nil {
			j := state.Data.Job
			state.corroborate(p)
			p.OfferDate("phenom.postedDate", j.PostedDate)
			j.ApplyDates(p)
		}
		return useDetail(p, matched)
	}
	// A page-level identity cannot disambiguate multiple anonymous descriptions
	// or override an explicit identifier for another vacancy.
	if len(postings) > 1 || len(postings) == 1 && anonymous == nil {
		return fmt.Errorf("%w: Phenom JobPosting identity unavailable", platform.ErrInvalidPortal)
	}
	detail, err := matchedEmbedded(body, p)
	if err != nil {
		return err
	}
	j := detail.Data.Job
	detail.corroborate(p)
	p.OfferDate("phenom.postedDate", j.PostedDate)
	j.ApplyDates(p)
	if anonymous != nil && canonicalMatches(body, page, string(j.ID), string(j.Sequence)) {
		anonymous.Evidence = platform.DetailEvidence{}
		return useDetail(p, anonymous)
	}
	// Embedded-only descriptions still require explicit public, open status.
	plain := htmltext.ToText(j.Description)
	if len(postings) != 0 || bytes.Contains(body, []byte(`"JobPosting"`)) || j.Status != "OPEN" || !publicVisibility(j.Visibility) ||
		string(j.ID) != p.SourceJobID || string(j.Requisition) != p.RequisitionID || plain == "" {
		return fmt.Errorf("%w: Phenom description unavailable", platform.ErrInvalidPortal)
	}
	return useDetail(p, &platform.Posting{DescriptionHTML: j.Description, DescriptionPlain: plain, Employment: j.Employment})
}

func matchedEmbedded(body []byte, p *platform.Posting) (embedded, error) {
	var detail embedded
	if err := decodeEmbedded(body, detailField, &detail); err != nil {
		return detail, err
	}
	j := detail.Data.Job
	if detail.Status != http.StatusOK || (j.Status != "" && j.Status != "OPEN") ||
		(j.Visibility != "" && !publicVisibility(j.Visibility)) || (j.Requisition != "" && string(j.Requisition) != p.RequisitionID) ||
		(string(j.ID) != p.SourceJobID && string(j.Sequence) != p.SourceJobID) {
		return detail, fmt.Errorf("%w: Phenom embedded detail identity or status unavailable", platform.ErrInvalidPortal)
	}
	if j.PostingEnd != "" {
		end := platform.ParseTime(j.PostingEnd)
		if end == nil || time.Now().After(*end) {
			return detail, fmt.Errorf("%w: Phenom embedded posting is no longer current", platform.ErrInvalidPortal)
		}
	}
	return detail, nil
}

func useDetail(p, detail *platform.Posting) error {
	p.Evidence.HiringOrganization = detail.Evidence.HiringOrganization
	p.Evidence.Localities = detail.Evidence.Localities
	p.MergeDate(*detail)
	p.DescriptionHTML, p.DescriptionPlain = detail.DescriptionHTML, detail.DescriptionPlain
	if detail.Employment != "" {
		p.Employment = detail.Employment
	}
	p.NeedsDetail = false
	return nil
}

// Corroboration alone cannot identify the hiring organization. Require
// explicit public/open status even on pages with a usable description.
func (e *embedded) corroborate(p *platform.Posting) {
	j := e.Data.Job
	if j.Status == "OPEN" && publicVisibility(j.Visibility) && string(j.Requisition) == p.RequisitionID {
		var name string
		if json.Unmarshal(j.CompanyName, &name) == nil {
			p.Evidence.CompanyName = strings.TrimSpace(name)
		}
	}
}

type embedded struct {
	Status int `json:"status"`
	Data   struct {
		Job struct {
			platform.PublicationAliases
			CompanyName json.RawMessage `json:"companyName"`
			PostedDate  string          `json:"postedDate"`
			Sequence    platform.FlexID `json:"jobSeqNo"`
			ID          platform.FlexID `json:"jobId"`
			Requisition platform.FlexID `json:"reqId"`
			Status      string          `json:"postingStatus"`
			Visibility  string          `json:"visibilityType"`
			Description string          `json:"description"`
			Employment  string          `json:"type"`
			PostingEnd  string          `json:"jobPostingEndDate"`
		} `json:"job"`
	} `json:"data"`
}

// Match the whole job segment on the requested locale and origin. Slugs
// following the number are descriptive and do not establish identity.
func canonicalMatches(body []byte, page, id, sequence string) bool {
	base, err := url.Parse(page)
	if err != nil {
		return false
	}
	// A list prefix may itself contain a segment named "job".
	route := base.EscapedPath()
	i := strings.LastIndex(route, "/job/")
	if i < 0 {
		return false
	}
	prefix := route[:i+len("/job/")]
	tokens := html.NewTokenizer(bytes.NewReader(body))
	matched := false
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return matched
		case html.StartTagToken, html.SelfClosingTagToken:
			name, more := tokens.TagName()
			if string(name) != "link" {
				continue
			}
			var rel, href string
			for more {
				var k, v []byte
				k, v, more = tokens.TagAttr()
				switch string(k) {
				case "rel":
					rel = string(v)
				case "href":
					href = string(v)
				}
			}
			if !strings.EqualFold(rel, "canonical") {
				continue
			}
			u, err := base.Parse(href)
			if err != nil || href == "" || u.Scheme != base.Scheme || u.Host != base.Host || u.User != nil || !strings.HasPrefix(u.EscapedPath(), prefix) {
				return false
			}
			number, _, _ := strings.Cut(strings.TrimPrefix(u.EscapedPath(), prefix), "/")
			if !jobID.MatchString(number) || (number != id && number != sequence) {
				return false
			}
			matched = true
		}
	}
}

func read(ctx context.Context, c *httpclient.Client, rawURL string) ([]byte, error) {
	res, err := c.Get(ctx, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if res.Status != http.StatusOK {
		u, _ := url.Parse(rawURL)
		return nil, &httpclient.StatusError{Status: res.Status, Path: u.Path}
	}
	return res.Body, nil
}
