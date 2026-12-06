package store_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestAshbyFullRefreshRepairsExistingPublicationDate(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	const (
		oldETag      = `"ashby-v1"`
		newETag      = `"ashby-v2"`
		publishedAt  = "2026-12-06T00:30:00.393+05:30"
		publishedUTC = "2026-12-05T19:00:00.393Z"
	)
	var hasDate atomic.Bool
	var conditionals atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
			return
		}
		if r.URL.Path != "/posting-api/job-board/acme" || r.URL.Query().Get("includeCompensation") != "true" {
			t.Errorf("unexpected Ashby request: %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		etag, date := oldETag, ""
		if hasDate.Load() {
			etag, date = newETag, `,"publishedAt":"`+publishedAt+`"`
		}
		if got := r.Header.Get("If-None-Match"); got != "" {
			conditionals.Add(1)
			if got != etag {
				t.Errorf("If-None-Match = %q, want %q", got, etag)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusNotModified) // An unchanged response may omit the ETag.
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = fmt.Fprintf(w, `{"jobs":[
			{"id":"existing","title":"Backend Software Engineer","location":"Bengaluru, India","employmentType":"FullTime",
			 "descriptionPlain":"Build Go microservices and PostgreSQL APIs.","jobUrl":"https://jobs.ashbyhq.com/acme/backend"%s},
			{"id":"peer","title":"Machine Learning Engineer","location":"Bengaluru, India","employmentType":"FullTime",
			 "descriptionPlain":"Train vision models for automated document recognition.","jobUrl":"https://jobs.ashbyhq.com/acme/ml",
			 "publishedAt":"2026-12-05T18:00:00Z"}]}`, date)
	}))
	t.Cleanup(srv.Close)

	opt := crawl.Options{
		Client:  httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 1}),
		Applier: st, Out: io.Discard, BaseURL: srv.URL, Platform: platform.Ashby,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.example", Platform: platform.Ashby, Token: "acme"}},
	}
	run := func() crawl.Summary {
		t.Helper()
		result, err := crawl.Run(ctx, opt)
		if err != nil || result.BoardsFailed != 0 || result.Expired != 0 || result.BoardsTruncated != 0 {
			t.Fatalf("crawl result: %s, failures=%+v: %v", result.String(), result.Failures, err)
		}
		return result
	}
	type row struct {
		id                         int64
		firstSeen, listed, checked time.Time
		posted                     *time.Time
		searchDate                 *string
		description, content       []byte
	}
	read := func(sourceID string) row {
		t.Helper()
		var r row
		if err := db.QueryRow(ctx, `
			SELECT p.id, m.first_seen_at, p.listed_at, p.last_checked_at, p.posted_at,
			       jsearch.posted_on::text, j.description_hash, s.content_hash
			FROM jobs.job_sources s
			JOIN jobs.jobs j ON j.id = s.job_id
			JOIN jobs.published_jobs p ON p.id = j.id
			JOIN jobs.published_matching_jobs m ON m.id = j.id
			JOIN jobs.job_search jsearch ON jsearch.job_id = j.id
			WHERE s.source_job_id = $1`, sourceID).Scan(
			&r.id, &r.firstSeen, &r.listed, &r.checked, &r.posted, &r.searchDate,
			&r.description, &r.content); err != nil {
			t.Fatal(err)
		}
		return r
	}
	order := func(want ...int64) {
		t.Helper()
		var got []int64
		if err := db.QueryRow(ctx, `SELECT array_agg(id ORDER BY listed_at DESC, id DESC)
			FROM jobs.published_jobs`).Scan(&got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("published order = %v, want %v: %v", got, want, err)
		}
	}
	if got := run(); got.BoardsOK != 1 || got.New != 2 {
		t.Fatalf("seed crawl: %s", got.String())
	}
	if _, err := db.Exec(ctx, `
		UPDATE jobs.jobs SET first_seen_at = '2026-12-04T12:00:00Z';
		UPDATE jobs.job_sources SET last_seen_at = now() - interval '2 days'`); err != nil {
		t.Fatal(err)
	}
	before, peer := read("existing"), read("peer")
	if before.posted != nil || before.searchDate != nil || !before.listed.Equal(before.firstSeen) {
		t.Fatalf("missing date did not use first-seen for ordering: %+v", before)
	}
	order(peer.id, before.id)

	if got := run(); got.BoardsNotModified != 1 || got.Updated != 0 {
		t.Fatalf("304 before repair: %s", got.String())
	}
	undated := read("existing")
	if !undated.checked.After(before.checked) || undated.posted != nil || undated.id != before.id ||
		!undated.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("304 should confirm the undated listing: %+v", undated)
	}

	hasDate.Store(true)
	opt.Decisions = filepath.Join(t.TempDir(), "decisions.csv")
	if got := run(); got.BoardsOK != 1 || got.Updated != 1 || got.New != 0 || got.Merged != 0 {
		t.Fatalf("full refresh: %s", got.String())
	}
	repaired := read("existing")
	if repaired.posted == nil || repaired.posted.UTC().Format(time.RFC3339Nano) != publishedUTC ||
		!repaired.listed.Equal(*repaired.posted) || repaired.searchDate == nil || *repaired.searchDate != "2026-12-05" {
		t.Fatalf("publication date did not reach canonical ordering and search: %+v", repaired)
	}
	if repaired.id != before.id || !repaired.firstSeen.Equal(before.firstSeen) ||
		!bytes.Equal(repaired.description, before.description) || !bytes.Equal(repaired.content, before.content) {
		t.Fatalf("date-only repair changed canonical identity, first-seen or content: %+v -> %+v", before, repaired)
	}
	order(repaired.id, peer.id)

	// The same full response is now a no-op for both listings.
	if got := run(); got.BoardsOK != 1 || got.New != 0 || got.Updated != 0 {
		t.Fatalf("repeat full response: %s", got.String())
	}
	if _, err := db.Exec(ctx, `UPDATE jobs.job_sources SET last_seen_at = now() - interval '8 days'`); err != nil {
		t.Fatal(err)
	}
	order()
	opt.Decisions = ""
	if got := run(); got.BoardsNotModified != 1 || got.Updated != 0 || conditionals.Load() != 2 {
		t.Fatalf("304 after repair: %s; conditional requests=%d", got.String(), conditionals.Load())
	}
	confirmed := read("existing")
	if !confirmed.checked.After(repaired.checked) || confirmed.posted == nil ||
		!confirmed.posted.Equal(*repaired.posted) || confirmed.id != before.id ||
		!confirmed.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("304 did not independently reconfirm the repaired listing: %+v", confirmed)
	}
	order(repaired.id, peer.id)
}
