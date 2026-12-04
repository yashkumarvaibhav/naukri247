// Package phenom reads public careers HTML with embedded Phenom search data.
package phenom

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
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
	searchField = regexp.MustCompile(`"eagerLoadRefineSearch"\s*:\s*`)
	detailField = regexp.MustCompile(`"jobDetail"\s*:\s*`)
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
	seen := map[string]string{}
	total, offset := 0, 0
	var overlaps []int
	for page := range limit {
		if offset != 0 {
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
			overlaps = overlapStarts(n)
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
			if signature, duplicate := seen[posting.SourceJobID]; duplicate {
				out.Truncated = out.Truncated || signature != posting.ListSignature
				continue
			}
			seen[posting.SourceJobID] = posting.ListSignature
			out.Postings = append(out.Postings, posting)
		}
		if b.ShouldStop != nil && b.ShouldStop(out.Postings) {
			out.Truncated = true
			break
		}
		if len(seen) >= total {
			break
		}
		offset += n
		if offset >= total {
			if out.Truncated || len(overlaps) == 0 {
				break
			}
			offset, overlaps = overlaps[0], overlaps[1:]
		}
	}
	out.Truncated = out.Truncated || len(seen) != total
	return out, nil
}

// Offset ranking can move equal results between adjacent pages. After the
// ordinary pass, read overlapping public pages with different boundaries.
// The shared page limit also bounds these requests.
func overlapStarts(width int) []int {
	middle := width / 2
	var offsets []int
	for _, offset := range []int{middle, middle / 2, middle + middle/2} {
		if offset > 0 && !slices.Contains(offsets, offset) {
			offsets = append(offsets, offset)
		}
	}
	return offsets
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
			if err := json.NewDecoder(bytes.NewReader(raw[match[1]:])).Decode(dst); err != nil {
				return fmt.Errorf("%w: malformed Phenom embedded data", platform.ErrInvalidPortal)
			}
			return nil
		}
	}
}

func detailBase(list *url.URL) string {
	parts := strings.Split(list.Path, "/")
	return list.Scheme + "://" + list.Host + "/" + parts[1] + "/" + parts[2] + "/job/"
}

func (j job) posting(detail string) (platform.Posting, bool) {
	id, req := string(j.ID), string(j.Requisition)
	title := strings.TrimSpace(j.Title)
	if !jobID.MatchString(id) || !jobID.MatchString(req) || title == "" ||
		(j.Visibility != "" && !strings.EqualFold(j.Visibility, "External")) {
		return platform.Posting{}, false
	}
	j.Locations = slices.Clone(j.Locations)
	slices.Sort(j.Locations)
	metadata, _ := json.Marshal(j)
	posting := platform.Posting{
		SourceJobID: id, RequisitionID: req, Title: title, ApplyURL: detail + id,
		Department: platform.JoinFields(j.Department, j.Category),
		Employment: j.Employment, Workplace: strings.TrimSpace(j.RemoteType),
		PostedAt: platform.ParseTime(j.PostedDate), NeedsDetail: true,
		ListSignature: fmt.Sprintf("%x", sha256.Sum256(metadata)),
	}
	if posting.PostedAt == nil {
		if date, err := time.Parse("2006-01-02T15:04:05.000-0700", j.PostedDate); err == nil {
			posting.PostedAt = &date
		}
	}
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
	postings, broken := jsonld.ParseJobPostings(string(body), detailURL, time.Now())
	if len(postings) == 0 && !bytes.Contains(body, []byte(`"JobPosting"`)) {
		return embeddedDetail(body, p)
	}
	if broken || len(postings) != 1 || postings[0].RequisitionID != p.RequisitionID || postings[0].DescriptionPlain == "" {
		return fmt.Errorf("%w: Phenom JobPosting identity or description unavailable", platform.ErrInvalidPortal)
	}
	detail := postings[0]
	p.DescriptionHTML, p.DescriptionPlain = detail.DescriptionHTML, detail.DescriptionPlain
	if detail.Employment != "" {
		p.Employment = detail.Employment
	}
	p.NeedsDetail = false
	return nil
}

// Some current public Phenom pages omit JobPosting. The same HTML carries
// signed-out job data with an explicit posting status and both identities.
func embeddedDetail(body []byte, p *platform.Posting) error {
	var detail struct {
		Status int `json:"status"`
		Data   struct {
			Job struct {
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
	if err := decodeEmbedded(body, detailField, &detail); err != nil {
		return err
	}
	j := detail.Data.Job
	plain := htmltext.ToText(j.Description)
	if detail.Status != http.StatusOK || j.Status != "OPEN" || j.Visibility != "External" ||
		string(j.ID) != p.SourceJobID || string(j.Requisition) != p.RequisitionID || plain == "" {
		return fmt.Errorf("%w: Phenom embedded detail identity or status unavailable", platform.ErrInvalidPortal)
	}
	if j.PostingEnd != "" {
		end := platform.ParseTime(j.PostingEnd)
		if end == nil || time.Now().After(*end) {
			return fmt.Errorf("%w: Phenom embedded posting is no longer current", platform.ErrInvalidPortal)
		}
	}
	p.DescriptionHTML, p.DescriptionPlain = j.Description, plain
	if j.Employment != "" {
		p.Employment = j.Employment
	}
	p.NeedsDetail = false
	return nil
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
