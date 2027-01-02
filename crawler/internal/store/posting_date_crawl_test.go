package store_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

type publicationRow struct {
	id                   int64
	firstSeen            time.Time
	posted, listed       *time.Time
	searchDate           *string
	title, text          string
	description, content []byte
}

func TestFreshteamFullReadFillsNullPublicationDate(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	const (
		published    = "2026-03-02 04:52:14 UTC"
		publishedUTC = "2026-03-02T04:52:14Z"
		otherDate    = "2026-04-01 00:00:00 UTC"
	)
	mode := atomic.Value{}
	mode.Store("undated")
	var details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /jobs\nDisallow: /\n")
			return
		}
		teaser := "Build Go APIs."
		if mode.Load() == "resignature" {
			teaser = "Build Go services."
		}
		if r.URL.Path == "/jobs" {
			_, _ = io.WriteString(w, freshteamList(teaser))
			return
		}
		if r.URL.Path != "/jobs/FS123/software-engineer" {
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		details.Add(1)
		switch mode.Load() {
		case "detail-down":
			w.WriteHeader(http.StatusInternalServerError)
			return
		case "blocked":
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		date := ""
		switch mode.Load() {
		case "dated", "stable":
			date = published
		case "resignature":
			date = otherDate
		}
		_, _ = io.WriteString(w, freshteamDetail(date))
	}))
	t.Cleanup(srv.Close)
	opt := dateCrawlOptions(st, srv.URL, platform.Freshteam, seed.Board{
		Company: "Acme", Domain: "acme.example", Platform: platform.Freshteam, Token: "acme.freshteam.com",
	})
	run := func() crawl.Summary {
		t.Helper()
		got, err := crawl.Run(ctx, opt)
		if err != nil || got.BoardsFailed != 0 || got.Expired != 0 || got.BoardsTruncated != 0 {
			t.Fatalf("crawl %s err %v", got.String(), err)
		}
		return got
	}
	if got := run(); got.BoardsOK != 1 || got.New != 1 || details.Load() != 1 {
		t.Fatalf("seed %s details %d", got.String(), details.Load())
	}
	undated := readDateRow(t, db, ctx, "FS123")
	if undated.posted != nil || undated.searchDate != nil {
		t.Fatalf("undated detail was stored: %+v", undated)
	}
	pinPublication(t, db, ctx, undated.id)
	before := readDateRow(t, db, ctx, "FS123")

	mode.Store("dated")
	for pass := 0; pass < 2; pass++ {
		if got := run(); got.BoardsOK != 1 || got.Updated != 0 || got.New != 0 || got.BoardsTruncated != 0 || details.Load() != 1 {
			t.Fatalf("ordinary crawl %d %s details %d", pass, got.String(), details.Load())
		}
	}
	held := readDateRow(t, db, ctx, "FS123")
	if held.posted != nil || held.id != before.id || !held.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("ordinary crawl filled a known null date: %+v", held)
	}

	mode.Store("detail-down")
	opt.RecoverPublicationDates = true
	beforeOK := boardConfirmedAt(t, db, ctx)
	if got := run(); got.BoardsOK != 1 || got.BoardsFailed != 0 || got.BoardsTruncated != 0 || got.New != 0 || details.Load() != 2 {
		t.Fatalf("optional detail failure %s details %d", got.String(), details.Load())
	}
	if status, confirmed := boardClosure(t, db, ctx); status != "ok" || !confirmed.After(beforeOK) {
		t.Fatalf("optional detail failure left closure %s at %s", status, confirmed)
	}
	skipped := readDateRow(t, db, ctx, "FS123")
	if skipped.posted != nil || skipped.id != before.id || !skipped.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("optional detail failure changed the listing: %+v", skipped)
	}

	mode.Store("dated")
	if got := run(); got.BoardsOK != 1 || got.Updated != 1 || got.New != 0 || got.BoardsTruncated != 0 || details.Load() != 3 {
		t.Fatalf("repair %s details %d", got.String(), details.Load())
	}
	opt.RecoverPublicationDates = false
	repaired := readDateRow(t, db, ctx, "FS123")
	if repaired.posted == nil || repaired.posted.UTC().Format(time.RFC3339) != publishedUTC ||
		repaired.listed == nil || !repaired.listed.Equal(*repaired.posted) ||
		repaired.searchDate == nil || *repaired.searchDate != "2026-03-02" {
		t.Fatalf("publication date did not reach ordering and search: %+v", repaired)
	}
	if repaired.id != before.id || !repaired.firstSeen.Equal(before.firstSeen) ||
		!bytes.Equal(repaired.description, before.description) || !bytes.Equal(repaired.content, before.content) {
		t.Fatalf("date fill changed identity or content")
	}

	mode.Store("stable")
	if got := run(); got.Updated != 0 || got.New != 0 || got.BoardsTruncated != 0 || details.Load() != 3 {
		t.Fatalf("repeat crawl reread the detail %s details %d", got.String(), details.Load())
	}
	held = readDateRow(t, db, ctx, "FS123")
	if held.posted == nil || !held.posted.Equal(*repaired.posted) || held.id != before.id || !held.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("repeat crawl changed the date: %+v", held)
	}

	mode.Store("resignature")
	if got := run(); got.New != 0 || got.Expired != 0 || got.BoardsTruncated != 0 || details.Load() != 4 {
		t.Fatalf("signature refresh %s details %d", got.String(), details.Load())
	}
	kept := readDateRow(t, db, ctx, "FS123")
	if kept.posted == nil || !kept.posted.Equal(*repaired.posted) || kept.id != before.id || !kept.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("a later source date replaced the known date: %+v", kept)
	}

	mode.Store("blocked")
	opt.RecoverPublicationDates = true
	opt.Client = dateCrawlOptions(st, srv.URL, platform.Freshteam, seed.Board{
		Company: "Acme", Domain: "acme.example", Platform: platform.Freshteam, Token: "acme.freshteam.com",
	}).Client
	confirmedBeforeBlock := boardConfirmedAt(t, db, ctx)
	blocked, err := crawl.Run(ctx, opt)
	if err != nil || blocked.BoardsFailed != 1 || blocked.BoardsOK != 0 || blocked.BoardsTruncated != 0 || blocked.Expired != 0 {
		t.Fatalf("rate stop %s err %v", blocked.String(), err)
	}
	if _, confirmed := boardClosure(t, db, ctx); !confirmed.Equal(confirmedBeforeBlock) {
		t.Fatalf("rate stop confirmed the board at %s, was %s", confirmed, confirmedBeforeBlock)
	}
	final := readDateRow(t, db, ctx, "FS123")
	if final.posted == nil || !final.posted.Equal(*repaired.posted) || final.id != before.id || !final.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("rate stop changed the stored date: %+v", final)
	}
}

func TestZohoDetailFillsNullPublicationDate(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	const id = "7826000000090105"
	mode := atomic.Value{}
	mode.Store("seed")
	var details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /jobs\nAllow: /jobs/\nAllow: /jobs/*\nDisallow: /\n")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/jobs/Careers/") {
			details.Add(1)
			_, _ = w.Write(zohoDetailPage(t, `[{"id":"`+id+`","Date_Opened":"2024-05-16","Job_Description":"<p>Detail text that must not replace the list.</p>"}]`))
			return
		}
		if r.URL.Path != "/jobs/Careers" {
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if mode.Load() != "refresh" && r.Header.Get("If-None-Match") == `"zoho-date-v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"zoho-date-v1"`)
		title := "Senior Software Engineer"
		if mode.Load() == "rename" {
			title = "Senior Backend Engineer"
		}
		_, _ = w.Write(zohoDateList(title))
	}))
	t.Cleanup(srv.Close)
	opt := dateCrawlOptions(st, srv.URL, platform.ZohoRecruit, seed.Board{
		Company: "Harbor Studio", Domain: "harbor.example", Platform: platform.ZohoRecruit,
		Token: "harbor.zohorecruit.in", Site: "Careers",
	})
	run := func() crawl.Summary {
		t.Helper()
		got, err := crawl.Run(ctx, opt)
		if err != nil || got.BoardsFailed != 0 || got.Expired != 0 || got.BoardsTruncated != 0 {
			t.Fatalf("crawl %s err %v", got.String(), err)
		}
		return got
	}
	if got := run(); got.BoardsOK != 1 || got.New != 1 || details.Load() != 0 {
		t.Fatalf("seed %s details %d", got.String(), details.Load())
	}
	undated := readDateRow(t, db, ctx, id)
	if undated.posted != nil || undated.text != "Build Go and Kafka services." {
		t.Fatalf("list without Date_Opened: %+v text %q", undated, undated.text)
	}
	pinPublication(t, db, ctx, undated.id)
	before := readDateRow(t, db, ctx, id)

	if got := run(); got.BoardsNotModified != 1 || got.Updated != 0 || details.Load() != 0 {
		t.Fatalf("304 %s details %d", got.String(), details.Load())
	}
	skipped := readDateRow(t, db, ctx, id)
	if skipped.posted != nil || skipped.id != before.id || !skipped.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("304 changed the undated listing: %+v", skipped)
	}

	mode.Store("refresh")
	if got := run(); got.BoardsOK != 1 || got.BoardsNotModified != 0 || got.Updated != 0 || got.BoardsTruncated != 0 || details.Load() != 0 {
		t.Fatalf("ordinary full list %s details %d", got.String(), details.Load())
	}
	ordinary := readDateRow(t, db, ctx, id)
	if ordinary.posted != nil || ordinary.id != before.id || !ordinary.firstSeen.Equal(before.firstSeen) || ordinary.text != before.text {
		t.Fatalf("ordinary full list filled a known null date: %+v", ordinary)
	}

	mode.Store("seed")
	opt.RecoverPublicationDates = true
	if got := run(); got.BoardsOK != 1 || got.Updated != 1 || got.New != 0 || got.BoardsTruncated != 0 || details.Load() != 1 {
		t.Fatalf("repair %s details %d", got.String(), details.Load())
	}
	opt.RecoverPublicationDates = false
	repaired := readDateRow(t, db, ctx, id)
	if repaired.posted == nil || repaired.posted.UTC().Format("2006-01-02") != "2024-05-16" ||
		repaired.searchDate == nil || *repaired.searchDate != "2024-05-16" || repaired.text != before.text {
		t.Fatalf("detail date was not applied on its own: %+v text %q", repaired, repaired.text)
	}
	if repaired.id != before.id || !repaired.firstSeen.Equal(before.firstSeen) ||
		!bytes.Equal(repaired.description, before.description) || !bytes.Equal(repaired.content, before.content) {
		t.Fatalf("date fill changed identity or content")
	}

	mode.Store("rename")
	opt.Decisions = filepath.Join(t.TempDir(), "rename.csv")
	if got := run(); got.New != 0 || got.Expired != 0 || details.Load() != 1 {
		t.Fatalf("rename %s details %d", got.String(), details.Load())
	}
	renamed := readDateRow(t, db, ctx, id)
	if renamed.title != "Senior Backend Engineer" || renamed.posted == nil || !renamed.posted.Equal(*repaired.posted) ||
		renamed.id != before.id || !renamed.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("a list without a date changed the known publication date: %+v", renamed)
	}
}

func TestKekaSentinelStaysUnknownAndRealDateFillsNull(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	const (
		undatedID = "145710"
		peerID    = "139034"
		realDate  = "2026-08-27T04:53:28.6Z"
		otherDate = "2026-09-01T00:00:00Z"
	)
	mode := atomic.Value{}
	mode.Store("sentinel")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /\nAllow: /careers\nAllow: /careers/\n")
			return
		}
		if r.URL.Path != "/careers/api/jobs/default/active" {
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("If-None-Match") == `"keka-date-v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"keka-date-v1"`)
		w.Header().Set("Content-Type", "application/json")
		published, description := "0001-01-01T00:00:00", "<p>Build Go services and REST APIs.</p>"
		switch mode.Load() {
		case "dated":
			published = realDate
		case "replace":
			published = otherDate
		case "retitle":
			description = "<p>Build Go services, REST APIs and workers.</p>"
		}
		_, _ = w.Write(kekaDateList(published, description))
	}))
	t.Cleanup(srv.Close)
	opt := dateCrawlOptions(st, srv.URL, platform.Keka, seed.Board{
		Company: "Asteria", Domain: "asteria.example", Platform: platform.Keka, Token: "asteria",
	})
	run := func() crawl.Summary {
		t.Helper()
		got, err := crawl.Run(ctx, opt)
		if err != nil || got.BoardsFailed != 0 || got.Expired != 0 || got.BoardsTruncated != 0 {
			t.Fatalf("crawl %s err %v", got.String(), err)
		}
		return got
	}
	if got := run(); got.BoardsOK != 1 || got.New != 2 {
		t.Fatalf("seed %s", got.String())
	}
	pinPublication(t, db, ctx, readDateRow(t, db, ctx, undatedID).id)
	pinPublication(t, db, ctx, readDateRow(t, db, ctx, peerID).id)
	before, peer := readDateRow(t, db, ctx, undatedID), readDateRow(t, db, ctx, peerID)
	if before.posted != nil || peer.posted == nil || peer.posted.UTC().Format(time.RFC3339) != "2026-08-01T00:00:00Z" {
		t.Fatalf("sentinel %+v peer %+v", before.posted, peer.posted)
	}

	if got := run(); got.BoardsNotModified != 1 || got.Updated != 0 {
		t.Fatalf("304 %s", got.String())
	}
	if got := readDateRow(t, db, ctx, undatedID); got.posted != nil || got.id != before.id || !got.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("304 filled a sentinel: %+v", got)
	}

	mode.Store("dated")
	opt.Decisions = filepath.Join(t.TempDir(), "dated.csv")
	if got := run(); got.BoardsOK != 1 || got.Updated != 1 || got.New != 0 {
		t.Fatalf("fill %s", got.String())
	}
	filled := readDateRow(t, db, ctx, undatedID)
	if filled.posted == nil || filled.posted.UTC().Format(time.RFC3339Nano) != realDate ||
		filled.searchDate == nil || *filled.searchDate != "2026-08-27" ||
		filled.id != before.id || !filled.firstSeen.Equal(before.firstSeen) ||
		!bytes.Equal(filled.description, before.description) || !bytes.Equal(filled.content, before.content) {
		t.Fatalf("real publishedOn did not fill only the null date: %+v", filled)
	}
	if again := readDateRow(t, db, ctx, peerID); again.posted == nil || !again.posted.Equal(*peer.posted) || again.id != peer.id || !again.firstSeen.Equal(peer.firstSeen) {
		t.Fatalf("peer changed: %+v", again)
	}

	mode.Store("replace")
	opt.Decisions = filepath.Join(t.TempDir(), "replace.csv")
	if got := run(); got.Updated != 0 || got.New != 0 {
		t.Fatalf("replace %s", got.String())
	}
	kept := readDateRow(t, db, ctx, undatedID)
	if kept.posted == nil || !kept.posted.Equal(*filled.posted) || kept.id != before.id || !kept.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("a later publishedOn replaced the known date: %+v", kept)
	}

	mode.Store("retitle")
	opt.Decisions = filepath.Join(t.TempDir(), "retitle.csv")
	if got := run(); got.Updated != 1 || got.New != 0 {
		t.Fatalf("description change %s", got.String())
	}
	changed := readDateRow(t, db, ctx, undatedID)
	if changed.posted == nil || !changed.posted.Equal(*filled.posted) || changed.id != before.id ||
		!changed.firstSeen.Equal(before.firstSeen) || bytes.Equal(changed.description, before.description) {
		t.Fatalf("sentinel cleared the known date or skipped the description: %+v", changed)
	}

	opt.Decisions = ""
	if got := run(); got.BoardsNotModified != 1 || got.Updated != 0 {
		t.Fatalf("304 after fill %s", got.String())
	}
	final := readDateRow(t, db, ctx, undatedID)
	if final.posted == nil || !final.posted.Equal(*filled.posted) || final.id != before.id || !final.firstSeen.Equal(before.firstSeen) {
		t.Fatalf("304 dropped the filled date: %+v", final)
	}
}

func dateCrawlOptions(st crawl.Applier, base, platformName string, board seed.Board) crawl.Options {
	return crawl.Options{
		Client: httpclient.New(httpclient.Options{
			UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 1, MaxRetries: 0,
			Sleep: func(context.Context, time.Duration) error { return nil },
		}),
		Applier: st, Out: io.Discard, BaseURL: base, Platform: platformName, Seeds: []seed.Board{board},
	}
}

func readDateRow(t *testing.T, db *pgxpool.Pool, ctx context.Context, sourceID string) publicationRow {
	t.Helper()
	var row publicationRow
	err := db.QueryRow(ctx, `
		SELECT p.id, j.first_seen_at, p.posted_at, p.listed_at, jsearch.posted_on::text,
		       p.title, j.description, s.content_hash
		FROM jobs.job_sources s
		JOIN jobs.jobs j ON j.id = s.job_id
		JOIN jobs.published_jobs p ON p.id = j.id
		JOIN jobs.job_search jsearch ON jsearch.job_id = j.id
		WHERE s.source_job_id = $1`, sourceID).Scan(
		&row.id, &row.firstSeen, &row.posted, &row.listed, &row.searchDate,
		&row.title, &row.description, &row.content)
	if err != nil {
		t.Fatal(err)
	}
	row.text = gunzipDescription(t, row.description)
	return row
}

func boardClosure(t *testing.T, db *pgxpool.Pool, ctx context.Context) (string, time.Time) {
	t.Helper()
	var status string
	var confirmed time.Time
	if err := db.QueryRow(ctx, `SELECT last_status, last_ok_at FROM jobs.boards`).Scan(&status, &confirmed); err != nil {
		t.Fatal(err)
	}
	return status, confirmed
}

func boardConfirmedAt(t *testing.T, db *pgxpool.Pool, ctx context.Context) time.Time {
	t.Helper()
	_, confirmed := boardClosure(t, db, ctx)
	return confirmed
}

func pinPublication(t *testing.T, db *pgxpool.Pool, ctx context.Context, id int64) {
	t.Helper()
	pinned := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	if _, err := db.Exec(ctx, `UPDATE jobs.jobs SET first_seen_at = $1 WHERE id = $2`, pinned, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE jobs.job_sources SET first_seen_at = $1 WHERE job_id = $2`, pinned, id); err != nil {
		t.Fatal(err)
	}
}

func freshteamList(teaser string) string {
	return `<title>Acme Careers</title><div class="job-role-list"><div class="job-list">
		<a href="/jobs/FS123/software-engineer" data-portal-title="Backend Software Engineer">
			<div class="job-title">Backend Software Engineer</div>
			<div class="job-desc">` + teaser + `</div>
			<div class="location-info">Bengaluru, India</div>
		</a></div></div>`
}

func freshteamDetail(date string) string {
	field := ""
	if date != "" {
		field = `,"datePosted":"` + date + `"`
	}
	return `<!doctype html><script type="application/ld+json">{
		"@context":"https://schema.org","@type":"JobPosting",
		"title":"Backend Software Engineer",
		"url":"https://acme.freshteam.com/jobs/FS123/software-engineer",
		"description":"<p>Build Go microservices and PostgreSQL APIs.</p>",
		"employmentType":"FULL_TIME"` + field + `}</script>`
}

func zohoDateList(title string) []byte {
	jobs, _ := json.Marshal([]map[string]any{{
		"id": "7826000000090105", "Posting_Title": title, "Country": "India", "City": "Bengaluru",
		"Job_Type": "Permanent", "Publish": true,
		"Job_Description": "<p>Build Go and Kafka services.</p>",
	}})
	page := `{"detail":{"advsettings":{"meta":{"title":"Jobs at Harbor Studio"}},"section":{"data":[{"blocktype":"jobs"}]}}}`
	return []byte(`<html><body><input type="hidden" id="pageJson" value="` + html.EscapeString(page) + `"><input type="hidden" id="jobs" value="` + html.EscapeString(string(jobs)) + `"></body></html>`)
}

func kekaDateList(published, description string) []byte {
	body, _ := json.Marshal([]map[string]any{
		{
			"id": 145710, "title": "Senior Software Engineer", "description": description,
			"departmentName": "Engineering", "jobType": 2, "experience": "5 - 7 Years",
			"jobNumber": "AST-1", "publishedOn": published, "publishedSinceDays": 739955,
			"jobLocations": []map[string]string{{"city": "Pune", "state": "MH", "countryCode": "IN"}},
		},
		{
			"id": 139034, "title": "Machine Learning Engineer", "description": "<p>Train vision models for document recognition.</p>",
			"departmentName": "Engineering", "jobType": 2, "experience": "3 - 5 Years",
			"jobNumber": "AST-2", "publishedOn": "2026-08-01T00:00:00Z", "publishedSinceDays": 10,
			"jobLocations": []map[string]string{{"city": "Pune", "state": "MH", "countryCode": "IN"}},
		},
	})
	return body
}

func TestWorkdayOrdinaryPostingEvidence(t *testing.T) {
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.Workday, Tenant: "quill", Site: "Careers", WD: "wd5"}
	const path = "/job/Bengaluru/Engineer_JR4"
	type response struct{ age, bullet, title, req, start string }
	var current atomic.Value
	var details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		f := current.Load().(response)
		if strings.HasSuffix(r.URL.Path, path) {
			details.Add(1)
			_, _ = io.WriteString(w, `{"jobPostingInfo":{"title":"`+f.title+`","jobReqId":"`+f.req+`","startDate":"`+f.start+`","jobDescription":"<p>Build backend APIs in Go.</p>","location":"Bengaluru","country":{"descriptor":"India"},"timeType":"Full time"}}`)
			return
		}
		_, _ = io.WriteString(w, `{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"`+path+`","locationsText":"Bengaluru","postedOn":"`+f.age+`","bulletFields":["JR4","Full time","`+f.bullet+`"]}]}`)
	}))
	defer srv.Close()
	var first, anchor time.Time
	for i, step := range []struct {
		response
		reads  int32
		posted bool
	}{
		{response{"Posted 30+ Days Ago", "A", "Software Engineer", "JR4", ""}, 1, false},
		{response{"Posted Yesterday", "A", "Software Engineer", "JR4", ""}, 1, false},
		{response{"Posted 30+ Days Ago", "B", "Marketing Director", "", "2023-01-01"}, 2, false},
		{response{"Posted 30+ Days Ago", "C", "Software Engineer", "JR4", "2024-03-15"}, 3, true},
		{response{"Posted Today", "C", "Software Engineer", "JR4", ""}, 3, true},
		{response{"Posted Today", "D", "Software Engineer", "JR4", "2024-03-18"}, 4, true},
		{response{"Posted Today", "E", "Software Engineer", "JR9", "2023-01-01"}, 5, true},
	} {
		current.Store(step.response)
		sum, err := crawl.Run(ctx, dateCrawlOptions(st, srv.URL, b.Platform, b))
		if err != nil || sum.BoardsOK != 1 || details.Load() != step.reads {
			t.Fatal(i, details.Load(), sum.BoardsOK, err)
		}
		var seen time.Time
		var observed *time.Time
		var ok bool
		err = db.QueryRow(ctx, `SELECT d.first_seen_at,d.observed_at,
 CASE WHEN $1 THEN d.date_kind='posted' AND d.date_source='original.workday.startDate'
 AND d.date_value=DATE '2024-03-15' AND d.date_precision='day' AND NOT d.approximate
 AND d.effective_posted_at='2024-03-15 00:00Z' AND s.source_posted_at=d.effective_posted_at
 AND q.posted_on=DATE '2024-03-15' AND d.posted_within_eligible AND d.freshness_eligible AND d.newness_eligible
 ELSE d.date_kind='online_since' AND d.date_source='workday.postedOn' AND d.approximate
 AND d.date_precision='day' AND d.date_value=(d.observed_at AT TIME ZONE 'Asia/Kolkata')::date-30
 AND d.raw_posted_at IS NULL AND s.source_posted_at IS NULL AND q.posted_on IS NULL AND d.effective_posted_at IS NULL
 AND NOT d.posted_within_eligible AND NOT d.freshness_eligible AND NOT d.newness_eligible END
 FROM jobs.published_job_dates d JOIN jobs.job_sources s ON s.job_id=d.id
 JOIN jobs.job_search q ON q.job_id=d.id WHERE s.source_job_id=$2 AND d.publication_instant IS NULL`, step.posted, path).Scan(&seen, &observed, &ok)
		if i == 0 && observed != nil {
			first, anchor = seen, *observed
		}
		if err != nil || !ok || !first.Equal(seen) || step.posted != (observed == nil) || observed != nil && !anchor.Equal(*observed) {
			fmt.Printf("::error title=%s::unexpected ordinary Workday evidence on pass %d\n", t.Name(), i)
			t.Fatal(i, err)
		}
	}
}

// Simulate the previous parser on the first write, keeping the actual text and signatures.
type withoutLabel struct{ *store.Store }

func (s withoutLabel) ApplyBoard(ctx context.Context, in store.ApplyInput) (store.ApplyResult, error) {
	for i := range in.Postings {
		in.Postings[i].PostedAt, in.Postings[i].DateFact = nil, nil
	}
	return s.Store.ApplyBoard(ctx, in)
}

func TestLabelRulesUpgrade(t *testing.T) {
	for _, b := range []seed.Board{
		{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.Workday, Tenant: "quill", Site: "Careers", WD: "wd5"},
		{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Token: "https://careers.lilac.example/work", Site: "page"},
	} {
		t.Run(b.Platform, func(t *testing.T) {
			ctx := t.Context()
			st, db := store.CrawlTestStore(t)
			// CrawlTestStore resets jobs but the policy singleton survives.
			var enabled bool
			if err := db.QueryRow(ctx, "SELECT age_enabled FROM jobs.publication_hold_state WHERE singleton").Scan(&enabled); err != nil {
				t.Fatal(err)
			}
			if !enabled {
				defer func() {
					if _, err := st.SyncOldJobs(ctx, "disable"); err != nil {
						t.Error(err)
					}
				}()
			}
			if _, err := st.SyncOldJobs(ctx, "enable"); err != nil {
				t.Fatal(err)
			}
			var details atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					return
				}
				if b.Platform == platform.CareerPage {
					_, _ = io.WriteString(w, "<h2>Backend Engineer</h2><p>Location: Pune</p><p>Posted date :</p><br><br><p>2024-03-01</p>Requirements: Go and SQL. Apply now")
				} else if strings.HasSuffix(r.URL.Path, "/job/Bengaluru/Engineer_JR4") {
					details.Add(1)
					_, _ = io.WriteString(w, `{"jobPostingInfo":{"title":"Software Engineer","jobReqId":"JR4","jobDescription":"<p>Location:</p><p>Bengaluru</p><p>Job ID:</p><p>JR4</p><p>Date Posted:</p><p>2024-03-01</p><p>Company Name:</p><p>Quill Orchard</p><p>Build backend APIs in Go.</p>","location":"Bengaluru","country":{"descriptor":"India"},"timeType":"Full time"}}`)
				} else {
					_, _ = io.WriteString(w, `{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/Engineer_JR4","locationsText":"Bengaluru","postedOn":"Posted 30+ Days Ago","bulletFields":["JR4","Full time"]}]}`)
				}
			}))
			defer srv.Close()
			var first time.Time
			var hash []byte
			for pass := range 3 {
				var writer crawl.Applier = st
				if pass == 0 {
					writer = withoutLabel{st}
				}
				sum, err := crawl.Run(ctx, dateCrawlOptions(writer, srv.URL, b.Platform, b))
				if err != nil || sum.BoardsOK != 1 {
					t.Fatal(pass, sum.BoardsOK, err)
				}
				if pass == 0 {
					if err := db.QueryRow(ctx, "SELECT first_seen_at,description_hash FROM jobs.jobs WHERE posted_at IS NULL").Scan(&first, &hash); err != nil {
						t.Fatal(err)
					}
					if _, err := db.Exec(ctx, "UPDATE jobs.boards SET rules_version='12'"); err != nil {
						t.Fatal(err)
					}
					continue
				}
				source := "label"
				if b.Platform == platform.Workday {
					source = "text.label"
				}
				var ok bool
				err = db.QueryRow(ctx, `SELECT count(*)=1 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
 JOIN jobs.job_date_basis d ON d.id=j.id JOIN jobs.publication_holds h ON h.job_id=j.id
 WHERE j.first_seen_at=$1 AND j.description_hash=$2 AND d.posted_at='2024-03-01 00:00Z'
 AND d.date_fact->>'source'=$3 AND (SELECT rules_version FROM jobs.boards WHERE id=s.board_id)=$4
 AND s.source_posted_at=d.posted_at AND d.date_fact->>'precision'='day' AND h.batch_id='automatic-age' AND h.active
 AND NOT EXISTS (SELECT FROM jobs.published_jobs WHERE id=j.id)`, first, hash, source, filter.RulesVersion).Scan(&ok)
				if pass == 2 {
					checkStableRelease(t, sum)
				}
				if err != nil || !ok || b.Platform == platform.Workday && details.Load() != 2 {
					t.Fatalf("pass %d posted and hidden=%v detail reads=%d err=%v", pass, ok, details.Load(), err)
				}
			}
		})
	}
}

func checkStableRelease(t *testing.T, sum crawl.Summary) {
	t.Helper()
	if sum.New != 0 || sum.Updated != 0 || sum.Merged != 0 || sum.Expired != 0 {
		t.Fatalf("repeat changed jobs: new=%d updated=%d merged=%d expired=%d", sum.New, sum.Updated, sum.Merged, sum.Expired)
	}
}

func TestPhenomInvitationAndPostingDay(t *testing.T) {
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
		case "/us/en/search-results":
			_, _ = io.WriteString(w, `<script>{"eagerLoadRefineSearch":{"status":200,"hits":1,"totalHits":1,"data":{"ui_selections":{"country":["India"]},"jobs":[{"jobId":"J1","reqId":"J1","title":"Software Engineer","country":"India","location":"India"}]}}}</script>`)
		case "/us/en/job/J1":
			_, _ = io.WriteString(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","identifier":{"value":"J1"},"description":"<p>Date Posted: 2024-03-01</p><p>We seek an engineer to join our team in Pune, Maharashtra (IN-MH), India (IN).</p><p>Build backend APIs in Go and SQL.</p>"}</script>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	b := seed.Board{Company: "NTT DATA", Domain: "ntt.example", Platform: platform.Phenom, Token: "https://careers.ntt.example/us/en/search-results?qcountry=India"}
	for pass := range 2 {
		sum, err := crawl.Run(ctx, dateCrawlOptions(st, srv.URL, b.Platform, b))
		if err != nil || sum.BoardsOK != 1 {
			t.Fatal(pass, sum.BoardsOK, err)
		}
		if pass == 1 {
			checkStableRelease(t, sum)
		}
		var ok bool
		err = db.QueryRow(ctx, `SELECT count(*)=1 FROM jobs.jobs j
 JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.boards b ON b.id=s.board_id
 JOIN jobs.job_date_basis d ON d.id=j.id
 WHERE b.rules_version=$1 AND j.locations=ARRAY['Pune'] AND j.details->>'city_source'='text'
 AND d.posted_at='2024-03-01 00:00Z' AND s.source_posted_at=d.posted_at
 AND d.date_fact->>'source'='label' AND d.date_fact->>'precision'='day'`, filter.RulesVersion).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("pass %d stored invitation city and labelled day=%v err=%v", pass, ok, err)
		}
	}
}
