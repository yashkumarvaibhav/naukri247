// Package eightfold reads the public PCSX career search and posting details.
package eightfold

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const (
	searchPath = "/api/pcsx/search"
	detailPath = "/api/pcsx/position_details"
	maxPages   = 60
)

type Source struct{}

type position struct {
	platform.PublicationAliases
	ID           platform.FlexID `json:"id"`
	ATSJobID     platform.FlexID `json:"atsJobId"`
	DisplayJobID platform.FlexID `json:"displayJobId"`
	Name         string          `json:"name"`
	Department   string          `json:"department"`
	Locations    []string        `json:"locations"`
	WorkLocation string          `json:"workLocationOption"`
	CreationTS   int64           `json:"creationTs"`
	PostedTS     int64           `json:"postedTs"`
	UpdatedTS    int64           `json:"updatedTs"`
	Private      bool            `json:"isPrivate"`
}

type searchResult struct {
	Data struct {
		Count     *int       `json:"count"`
		Positions []position `json:"positions"`
	} `json:"data"`
}

func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Eightfold) {
		return platform.Result{}, fmt.Errorf("%w: invalid Eightfold board", platform.ErrInvalidPortal)
	}
	ctx = httpclient.WithEightfoldRequests(ctx)
	if entry, ok := reviewed[strings.ToLower(b.Token)]; ok {
		if b.Site != entry.site {
			return platform.Result{}, platform.ErrInvalidPortal
		}
		raw := b.Token + "/careers/sitemap.xml?domain=" + entry.site
		data, err := readPage(ctx, c, b.Token, raw)
		if err != nil {
			return platform.Result{}, err
		}
		return parseMap(data, b.Token, b.PrevSitemapCount)
	}
	base := platform.BaseURL(ctx, b.Token)
	capPages := b.PageCap
	if capPages <= 0 || capPages > maxPages {
		capPages = maxPages
	}
	var out platform.Result
	seen := make(map[platform.FlexID]bool)
	total, offset := 0, 0
	for page := range capPages {
		q := url.Values{"domain": {b.Site}, "location": {"India"}, "query": {""}, "start": {strconv.Itoa(offset)}}
		var payload searchResult
		if err := get(ctx, c, base, searchPath, q, &payload); err != nil {
			return platform.Result{}, err
		}
		count, rows := payload.Data.Count, payload.Data.Positions
		if count == nil || *count < 0 || rows == nil || (page == 0 && *count > 0 && len(rows) == 0) {
			return platform.Result{}, fmt.Errorf("%w: invalid PCSX list envelope", platform.ErrInvalidPortal)
		}
		if page == 0 {
			total = *count
		} else if total != *count {
			// A changing count cannot confirm a complete observation.
			out.Truncated = true
			total = max(total, *count)
		}
		for _, row := range rows {
			p, ok := row.posting(b.Token)
			if !ok || seen[row.ID] {
				out.Truncated = true
				continue
			}
			seen[row.ID] = true
			out.Postings = append(out.Postings, p)
		}
		offset += len(rows)
		if b.ShouldStop != nil && b.ShouldStop(out.Postings) {
			out.Truncated = true
			break
		}
		if offset >= total || len(rows) == 0 {
			break
		}
	}
	out.Truncated = out.Truncated || len(seen) != total
	return out, nil
}

func (row position) requisition() string {
	if id := strings.TrimSpace(string(row.ATSJobID)); id != "" {
		return id
	}
	return strings.TrimSpace(string(row.DisplayJobID))
}

func (row position) posting(origin string) (platform.Posting, bool) {
	number, err := strconv.ParseUint(string(row.ID), 10, 64)
	title, req := strings.TrimSpace(row.Name), row.requisition()
	if err != nil || row.Private || number == 0 || title == "" || req == "" {
		return platform.Posting{}, false
	}
	row.Locations = slices.Clone(row.Locations)
	slices.Sort(row.Locations)
	// Search scores and ranking can change between identical observations.
	metadata, _ := json.Marshal(row)
	p := platform.Posting{
		SourceJobID:   string(row.ID),
		RequisitionID: req,
		Title:         title,
		Department:    strings.TrimSpace(row.Department),
		ApplyURL:      origin + "/careers/job/" + string(row.ID),
		Workplace:     row.WorkLocation,
		NeedsDetail:   true,
		ListSignature: fmt.Sprintf("%x", sha256.Sum256(metadata)),
	}
	if row.PostedTS > 0 {
		stamp := time.Unix(row.PostedTS, 0).UTC()
		p.OfferTime("eightfold.postedTs", platform.Publication(stamp))
	}
	row.ApplyDates(&p)
	for _, loc := range row.Locations {
		if loc = strings.TrimSpace(loc); loc != "" {
			p.Locations = append(p.Locations, platform.Location{Text: loc})
		}
	}
	return p, true
}

func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	ctx = httpclient.WithEightfoldRequests(ctx)
	if _, ok := SitemapSlot(b.Token); ok {
		if id, _ := address(p.ApplyURL, b.Token); id == "" || id != p.SourceJobID {
			return platform.ErrInvalidPortal
		}
		data, err := readPage(ctx, c, b.Token, p.ApplyURL)
		if err != nil {
			return err
		}
		job, err := parseJob(string(data), b.Token, p.SourceJobID, time.Now())
		if err != nil {
			return err
		}
		job.ListSignature = p.ListSignature
		*p = job
		return nil
	}
	q := url.Values{"domain": {b.Site}, "hl": {"en"}, "position_id": {p.SourceJobID}}
	var payload struct {
		Data struct {
			position
			JobDescription string   `json:"jobDescription"`
			TimeType       []string `json:"efcustomTextTimeType"`
		} `json:"data"`
	}
	if err := get(ctx, c, platform.BaseURL(ctx, b.Token), detailPath, q, &payload); err != nil {
		return err
	}
	detail := payload.Data
	plain := htmltext.ToText(detail.JobDescription)
	if detail.Private || string(detail.ID) != p.SourceJobID || detail.requisition() != p.RequisitionID || plain == "" {
		return fmt.Errorf("%w: PCSX detail identity or description missing", platform.ErrInvalidPortal)
	}
	p.DescriptionHTML, p.DescriptionPlain = detail.JobDescription, plain
	if detail.PostedTS > 0 {
		p.OfferTime("eightfold.postedTs", platform.Publication(time.Unix(detail.PostedTS, 0).UTC()))
	}
	detail.ApplyDates(p)
	p.Employment = strings.Join(detail.TimeType, " ")
	p.NeedsDetail = false
	return nil
}

func get(ctx context.Context, c *httpclient.Client, origin, path string, q url.Values, dst any) error {
	res, err := c.Get(ctx, origin+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: path}
	}
	if err := json.Unmarshal(res.Body, dst); err != nil {
		return fmt.Errorf("%w: malformed PCSX JSON", platform.ErrInvalidPortal)
	}
	return nil
}
