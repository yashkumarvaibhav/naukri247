package store_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestStoredLocationRecheckedOnListing(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	board := seed.Board{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}
	companyID, boardID, err := st.EnsureBoard(ctx, board.Company, board.Domain, board.Platform, board.Token, "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	const location = "Nashville, TN"
	in := store.ApplyInput{
		CompanyID: companyID, BoardID: boardID, Company: board.Company, Platform: board.Platform,
		RawLocations: map[string]string{"1": location + strings.Repeat("界", 2100)},
		Postings: []store.Posting{{
			SourceJobID: "1", Title: "Software Engineer", CountryCodes: []string{"IN"},
			ApplyURL: "https://example.com/1", ApplyNorm: "https://example.com/1",
			WorkMode: "onsite", JobType: "full-time", Plain: "Build Go services.", HasPlain: true,
			Domains: []string{"software_it"}, Subdomains: []string{"software_general"},
		}},
	}
	if _, err := st.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := db.QueryRow(ctx, `
		SELECT p.id FROM jobs.published_jobs p JOIN jobs.job_sources s ON s.job_id = p.id
		WHERE s.source_job_id = '1' AND char_length(s.raw_location) = 2048`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE jobs.jobs SET tech_unsure = true WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := db.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM jobs.catalog_admin_jobs WHERE id = $1)
		   AND NOT EXISTS (SELECT FROM jobs.published_jobs WHERE id = $1)
		   AND NOT EXISTS (SELECT FROM jobs.published_matching_jobs WHERE id = $1)`, id).Scan(&ok); err != nil || !ok {
		t.Fatalf("unsure visibility: %v %v", ok, err)
	}
	if _, err := db.Exec(ctx, "UPDATE jobs.jobs SET tech_unsure = false WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	const tag = `"unchanged"`
	if _, err := db.Exec(ctx, "UPDATE jobs.boards SET rules_version = 'old', etag = $2 WHERE id = $1", boardID, tag); err != nil {
		t.Fatal(err)
	}
	var restored atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		if !restored.Load() {
			if got := r.Header.Get("If-None-Match"); got != "" {
				if got != tag {
					t.Errorf("unexpected validator %q", got)
				}
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", tag)
		}
		w.Header().Set("Content-Type", "application/json")
		body := `{"jobs":[{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Nashville, TN"}}]}`
		if restored.Load() {
			body = strings.ReplaceAll(body, location, "Chennai, TN")
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	if _, err := crawl.Run(ctx, dateCrawlOptions(st, srv.URL, board.Platform, board)); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		SELECT s.raw_location = $2 AND s.missed_runs = 0 AND s.scope_geo
		   AND NOT ('IN' = ANY(j.country_codes)) AND NOT j.tech_unsure
		   AND NOT EXISTS (SELECT FROM jobs.published_jobs WHERE id = $1)
		FROM jobs.job_sources s JOIN jobs.jobs j ON j.id = s.job_id WHERE j.id = $1`, id, location).Scan(&ok); err != nil || !ok {
		t.Fatalf("stored location: %v %v", ok, err)
	}
	if etag, version, err := st.BoardETag(ctx, boardID); err != nil || version != filter.RulesVersion || etag != tag {
		t.Fatalf("after recheck: etag=%q version=%q err=%v", etag, version, err)
	}
	sum, err := crawl.Run(ctx, dateCrawlOptions(st, srv.URL, board.Platform, board))
	if err != nil || sum.BoardsNotModified != 1 {
		t.Fatalf("expected conditional 304: %s err=%v", sum.String(), err)
	}
	if err := db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM jobs.published_jobs WHERE id = $1)", id).Scan(&ok); err != nil || ok {
		t.Fatalf("published after 304: %v err=%v", ok, err)
	}
	restored.Store(true)
	if _, err := crawl.Run(ctx, dateCrawlOptions(st, srv.URL, board.Platform, board)); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		SELECT s.raw_location = 'Chennai, TN' AND NOT s.scope_geo
		FROM jobs.published_jobs p JOIN jobs.job_sources s ON s.job_id = p.id
		WHERE p.id = $1`, id).Scan(&ok); err != nil || !ok {
		t.Fatalf("restored location: %v %v", ok, err)
	}
}

func TestPresenceCityRepair(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	company, board, err := st.EnsureBoard(ctx, "Fablequartz", "fable.test", "oracle", "fable.fa.oraclecloud.com", "", "CX_7", "", false)
	if err != nil {
		t.Fatal(err)
	}
	in := store.ApplyInput{
		CompanyID: company, BoardID: board, Company: "Fablequartz", Platform: "oracle",
		Postings: []store.Posting{{
			SourceJobID: "one", Title: "Software Engineer", CountryCodes: []string{"IN"},
			ApplyURL: "https://fable.test/one", ApplyNorm: "https://fable.test/one",
			WorkMode: "remote", RemoteScope: "india", JobType: "full-time",
			Plain: "Build Go services.", HasPlain: true, ListSignature: "stable",
			Domains: []string{"software_it"}, Subdomains: []string{"software_general"},
		}},
	}
	if _, err := st.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Postings = nil
	in.PresentSourceIDs = []string{"one"}
	in.ListCities = map[string][]string{"one": {"Thrissur"}}
	for range 2 {
		if _, err := st.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
		var ok bool
		if err := db.QueryRow(ctx, `
			SELECT j.locations = ARRAY['Thrissur'] AND s.source_locations = j.locations
			   AND j.work_mode = 'remote' AND j.remote_scope = 'india' AND s.list_signature = 'stable'
			   AND c.name = 'Thrissur' AND cardinality(q.city_ids) = 1
			FROM jobs.job_sources s JOIN jobs.jobs j ON j.id = s.job_id
			JOIN jobs.job_search q ON q.job_id = j.id JOIN jobs.cities c ON c.id = ANY(q.city_ids)
			WHERE s.board_id = $1 AND s.source_job_id = 'one'`, board).Scan(&ok); err != nil || !ok {
			t.Fatalf("presence city: %v %v", ok, err)
		}
	}
}

func TestPresenceCityPreservesPublication(t *testing.T) {
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	company, board, err := st.EnsureBoard(ctx, "Fablequartz", "fable.test", "oracle", "fable.fa.oraclecloud.com", "", "CX_7", "", false)
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2024, 7, 21, 0, 0, 0, 0, time.UTC)
	deadline := time.Now().UTC().AddDate(0, 1, 0)
	in := store.ApplyInput{
		CompanyID: company, BoardID: board, Company: "Fablequartz", Platform: "oracle",
		Postings: []store.Posting{{
			SourceJobID: "one", Title: "Software Engineer", CountryCodes: []string{"IN"},
			ApplyURL: "https://fable.test/one", ApplyNorm: "https://fable.test/one",
			WorkMode: "remote", RemoteScope: "india", JobType: "full-time",
			Plain: "Build Go services.", HasPlain: true, ListSignature: "stable",
			Domains: []string{"software_it"}, Subdomains: []string{"software_general"},
			PostedAt: &stamp, ApplyBy: &deadline,
			DateFact: &platform.DateFact{Kind: "posted", Source: "jsonld.datePosted", Precision: "day", Date: "2024-07-21"},
		}},
	}
	if _, err := st.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	// A complete observation also advances the normal source confirmation clock.
	// Compare all other stored fields, including first seen, misses and both facts.
	snapshot := func(filled bool) string {
		t.Helper()
		var state string
		var ok bool
		err := db.QueryRow(ctx, `
			SELECT jsonb_build_array(to_jsonb(j) - 'locations' - 'updated_at',
				to_jsonb(s) - 'source_locations' - 'last_seen_at',
				to_jsonb(q) - 'city_ids', to_jsonb(d))::text,
				j.posted_at=$2 AND s.source_posted_at=$2 AND j.date_fact=s.date_fact
				AND j.date_fact->>'source'='jsonld.datePosted' AND j.apply_by IS NOT NULL
				AND s.missed_runs=0 AND NOT EXISTS (SELECT FROM jobs.job_closures WHERE id=j.id)
				AND CASE WHEN $3 THEN j.locations=ARRAY['Thrissur'] AND s.source_locations=j.locations
					AND q.city_ids=ARRAY(SELECT id FROM jobs.cities WHERE name='Thrissur') AND cardinality(q.city_ids)=1
				ELSE cardinality(j.locations)=0 AND coalesce(cardinality(s.source_locations),0)=0 AND cardinality(q.city_ids)=0 END
			FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id
			JOIN jobs.job_search q ON q.job_id=j.id JOIN jobs.published_jobs p ON p.id=j.id
			JOIN jobs.published_job_dates d ON d.id=j.id JOIN jobs.ready_matching m ON m.id=j.id
			WHERE s.board_id=$1 AND s.source_job_id='one'`, board, stamp, filled).Scan(&state, &ok)
		if err != nil || !ok {
			t.Fatalf("city filled=%t, open visible job with publication evidence=%t, err=%v", filled, ok, err)
		}
		return state
	}
	before := snapshot(false)
	in.Postings = nil
	in.PresentSourceIDs = []string{"one"}
	in.ListCities = map[string][]string{"one": {"Thrissur"}}
	if _, err := st.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if after := snapshot(true); after != before {
		t.Fatalf("city repair changed stored or published data: before=%s after=%s", before, after)
	}
}
