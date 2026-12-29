package crawl

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// PublicationBatch deliberately does not call Run, EnsureBoard or ApplyBoard.
// It reuses normal readers and their network guards, without a list validator.
// The only optional write is the final compare-and-set date transaction.
func PublicationBatch(ctx context.Context, st *store.Store, opt Options, b seed.Board, board, after int64, limit int, apply bool) ([]store.PublicationRow, error) {
	rows, err := st.PublicationWindow(ctx, b, board, after, limit)
	if err != nil || len(rows) == 0 {
		return rows, err
	}
	block, err := st.BoardCrawlBlock(ctx, b.Platform, b.Token, b.Tenant, b.Site)
	if err != nil || block != "" {
		return nil, errors.New("board unavailable for publication audit")
	}
	src, ok := connector(b.Platform)
	if !ok || b.Platform == platform.SmartRecruiters {
		return nil, errors.New("unavailable reader")
	}
	if opt.BaseURL != "" {
		ctx = platform.WithBaseURL(ctx, opt.BaseURL)
	}
	selected := map[string]*store.PublicationRow{}
	for i := range rows {
		selected[rows[i].SourceJobID] = &rows[i]
	}
	review := newJSONReview(rows)
	if b.Platform == platform.CareerPage {
		reader := careerpage.Source{Known: func(p *platform.Posting) bool { return selected[p.SourceJobID] == nil }}
		if b.Site == "json" {
			reader.JSONReview = &review
		}
		if b.Site == "page" {
			for _, r := range rows {
				reader.Remember(r.SourceJobID, r.ApplyNorm)
			}
		}
		src = reader
	}
	pb := boardOf(b, opt)
	result, err := src.Fetch(ctx, opt.Client, pb)
	if err != nil {
		return nil, err
	}
	if result.NotModified {
		return nil, errors.New("no list evidence")
	}
	seen := map[string]bool{}
	for _, p := range result.Postings {
		r := selected[p.SourceJobID]
		if r == nil {
			continue
		}
		if seen[p.SourceJobID] || result.Truncated && review.Duplicate(p.SourceJobID) {
			r.Status = "duplicate"
			continue
		}
		seen[p.SourceJobID] = true
		if b.Platform != platform.CareerPage && (p.NeedsDetail || b.Platform == platform.ZohoRecruit && p.PostedAt == nil) {
			if err := src.Detail(ctx, opt.Client, pb, &p); err != nil {
				if ctx.Err() != nil || blocksBoard(err) {
					return nil, err
				}
				r.Status = "detail_failed"
				continue
			}
		}
		r.Assess(b.Platform, p)
	}
	if result.Truncated {
		for i := range rows {
			rows[i].PartialList = true
			if rows[i].Eligible() || rows[i].Status == "unverified" {
				rows[i].Status = "partial_list"
			}
		}
		return rows, st.PlanPublication(ctx, rows)
	}
	if err := st.PlanPublication(ctx, rows); err != nil {
		return nil, err
	}
	if apply {
		if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// ValidJSONReview keeps preview and replay mutually exclusive, including at
// the command boundary before opening a database or signing any requests.
func ValidJSONReview(apply bool, token string) bool {
	if !apply {
		return token == ""
	}
	if len(token) != 64 {
		return false
	}
	_, err := hex.DecodeString(token)
	return err == nil
}

// PartialJSONPublication never falls through to the complete-list writer.
func PartialJSONPublication(ctx context.Context, st *store.Store, opt Options, b seed.Board, board, after int64, limit int, apply bool, token string) ([]store.PublicationRow, string, error) {
	if b.Platform != platform.CareerPage || b.Site != "json" || !ValidJSONReview(apply, token) {
		return nil, "", errors.New("invalid partial JSON review")
	}
	rows, err := st.PublicationWindow(ctx, b, board, after, limit)
	if err != nil {
		return nil, "", err
	}
	if len(rows) == 0 {
		if apply {
			return nil, "", errors.New("missing publication window")
		}
		return rows, "", nil
	}
	block, err := st.BoardCrawlBlock(ctx, b.Platform, b.Token, b.Tenant, b.Site)
	if err != nil || block != "" {
		return nil, "", errors.New("board unavailable for publication review")
	}
	if opt.BaseURL != "" {
		ctx = platform.WithBaseURL(ctx, opt.BaseURL)
	}
	review := newJSONReview(rows)
	review.CheckLanding = true
	reader := careerpage.Source{JSONReview: &review}
	list, err := reader.Fetch(ctx, opt.Client, boardOf(b, opt))
	if err != nil {
		return nil, "", err
	}
	// Reproduce only selected shared jobs, without a second reader pass,
	// employer-wide queries or changes to ingestion.
	convert := func(p platform.Posting) store.Posting {
		plain := plainOf(p)
		place := filter.GateOverseas(postingPlace(b, p), plain)
		d := filter.ClassifyWithBoilerplate(p.Title, platform.JoinFields(p.Department, p.Team), plain, nil)
		if !place.Keep || !d.Keep {
			return store.Posting{}
		}
		return toStore(p, place, d, true)
	}
	return st.PartialJSONPublication(ctx, b, board, after, limit, list, review, convert, apply, token)
}

func newJSONReview(rows []store.PublicationRow) careerpage.JSONReview {
	selected := make(map[string]bool, len(rows))
	for _, r := range rows {
		selected[r.SourceJobID] = true
	}
	return careerpage.JSONReview{Selected: selected}
}
