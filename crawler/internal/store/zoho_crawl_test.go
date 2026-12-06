package store_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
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

// Synthetic careers pages use the public Zoho shapes: a hidden list input, and
// a detail page whose description is a JavaScript string passed to JSON.parse.
// The ids match the two live listings that motivated the repair. The text does not.
func TestZohoDetailRepairsEmptyDescription(t *testing.T) {
	for _, tc := range []struct {
		name, company, host, id, title, city, jobType, sentence string
	}{
		{
			name: "com", company: "Northwind Labs", host: "northwind.zohorecruit.com",
			id: "248544000265927930", title: "Senior Full Stack Engineer", city: "Bengaluru",
			jobType: "Permanent", sentence: "Build Go & PostgreSQL services for the synthetic Northwind board.",
		},
		{
			name: "in", company: "Harbor Studio", host: "harbor.zohorecruit.in",
			id: "126521000007364873", title: "Internship UI/UX Designer", city: "Pune",
			jobType: "Apprenticeship / Internship", sentence: "Design accessible interface flows for the synthetic Harbor board.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testZohoDetailRepair(t, tc.company, tc.host, tc.id, tc.title, tc.city, tc.jobType, tc.sentence)
		})
	}
}

func testZohoDetailRepair(t *testing.T, company, host, id, title, city, jobType, sentence string) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	const peerID = "900000000000010"
	peerText := "Keep the peer " + company + " listing."
	listText := "List text before the description was cleared."
	mode := atomic.Value{}
	mode.Store("seed")
	var detailMu sync.Mutex
	var detailPaths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /jobs\nAllow: /jobs/\nAllow: /jobs/*\nDisallow: /\n")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/jobs/Careers/") {
			detailMu.Lock()
			detailPaths = append(detailPaths, r.URL.Path)
			detailMu.Unlock()
			if !strings.Contains(r.URL.Path, "/"+id+"/") {
				t.Errorf("detail for a different listing: %s", r.URL.Path)
			}
			switch mode.Load() {
			case "down":
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = io.WriteString(w, "busy")
			case "mismatch":
				_, _ = w.Write(zohoDetailPage(t, `[{"id":"1","Job_Description":"<p>This must not replace the saved description.</p>"}]`))
			default:
				_, _ = w.Write(zohoDetailPage(t, `[{"id":"`+id+`","Job_Description":"<p>`+html.EscapeString(sentence)+`</p><script>alert(1)</script>"}]`))
			}
			return
		}
		if r.URL.Path != "/jobs/Careers" {
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("If-None-Match") == `"zoho-v1"` && mode.Load() == "notmodified" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"zoho-v1"`)
		include := mode.Load() == "seed"
		_, _ = w.Write(zohoListPage(company, id, title, city, jobType, listText, peerID, peerText, include))
	}))
	t.Cleanup(srv.Close)

	opt := crawl.Options{
		Client: httpclient.New(httpclient.Options{
			UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 1, MaxRetries: 0,
			Sleep: func(context.Context, time.Duration) error { return nil },
		}),
		Applier: st, Out: io.Discard, BaseURL: srv.URL, Platform: platform.ZohoRecruit,
		Seeds: []seed.Board{{
			Company: company, Domain: host, Platform: platform.ZohoRecruit, Token: host, Site: "Careers",
		}},
	}
	paths := func() []string {
		detailMu.Lock()
		defer detailMu.Unlock()
		return append([]string(nil), detailPaths...)
	}
	run := func() crawl.Summary {
		t.Helper()
		result, err := crawl.Run(ctx, opt)
		if err != nil {
			t.Fatalf("crawl: %v", err)
		}
		return result
	}
	type row struct {
		id                           int64
		jobSeen, sourceSeen          time.Time
		title, company, plain, apply string
		sources                      int
	}
	read := func(sourceID string) row {
		t.Helper()
		var r row
		var desc []byte
		if err := db.QueryRow(ctx, `
			SELECT p.id, j.first_seen_at, s.first_seen_at, p.title, p.company, j.description, j.apply_url,
			       (SELECT count(*) FROM jobs.job_sources WHERE job_id = j.id)
			FROM jobs.job_sources s
			JOIN jobs.jobs j ON j.id = s.job_id
			JOIN jobs.published_jobs p ON p.id = j.id
			WHERE s.source_job_id = $1`, sourceID).Scan(
			&r.id, &r.jobSeen, &r.sourceSeen, &r.title, &r.company, &desc, &r.apply, &r.sources); err != nil {
			t.Fatal(err)
		}
		r.plain = gunzipDescription(t, desc)
		return r
	}
	if got := run(); got.BoardsOK != 1 || got.New != 2 || got.BoardsFailed != 0 || len(paths()) != 0 {
		t.Fatalf("seed crawl %s detail=%v", got.String(), paths())
	}
	before, peer := read(id), read(peerID)
	if before.plain != listText || peer.plain != peerText || before.sources != 1 {
		t.Fatalf("seed text target=%q peer=%q", before.plain, peer.plain)
	}
	pinned := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	emptyGz, emptyHash := emptyDescription()
	if _, err := db.Exec(ctx, `
		UPDATE jobs.jobs SET description = $1, description_hash = $2, first_seen_at = $3 WHERE id = $4`,
		emptyGz, emptyHash, pinned, before.id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE jobs.job_sources SET first_seen_at = $1 WHERE job_id = $2`, pinned, before.id); err != nil {
		t.Fatal(err)
	}

	mode.Store("notmodified")
	if got := run(); got.BoardsNotModified != 1 || got.Updated != 0 || got.New != 0 || len(paths()) != 0 {
		t.Fatalf("304 before repair %s detail=%v", got.String(), paths())
	}
	skipped := read(id)
	if skipped.plain != "" || skipped.id != before.id || !skipped.jobSeen.Equal(pinned) || !skipped.sourceSeen.Equal(pinned) {
		t.Fatalf("304 changed the empty listing: %+v", skipped)
	}

	mode.Store("down")
	if got := run(); got.BoardsFailed != 1 || got.New != 0 || got.Updated != 0 {
		t.Fatalf("transient detail %s", got.String())
	}
	held := read(id)
	if held.plain != "" || held.id != before.id || !held.jobSeen.Equal(pinned) || !held.sourceSeen.Equal(pinned) || held.sources != 1 {
		t.Fatalf("transient detail changed the empty listing: %+v", held)
	}

	// A full list response, not decisions mode, fills only the empty description.
	mode.Store("repair")
	if got := run(); got.BoardsOK != 1 || got.BoardsFailed != 0 || got.New != 0 || got.Updated != 1 || got.Expired != 0 || got.Merged != 0 {
		t.Fatalf("repair %s", got.String())
	}
	repaired := read(id)
	preview := repaired.title + "\n" + repaired.company
	if repaired.plain != sentence || strings.Contains(repaired.plain, "<") || strings.Contains(repaired.plain, "alert") ||
		strings.Contains(preview, "synthetic") || strings.Contains(preview, sentence) {
		t.Fatalf("signed-in text or preview leak: plain=%q preview=%q", repaired.plain, preview)
	}
	if repaired.id != before.id || !repaired.jobSeen.Equal(pinned) || !repaired.sourceSeen.Equal(pinned) ||
		repaired.sources != 1 || repaired.title != title || repaired.company != company ||
		!strings.Contains(repaired.apply, "/"+id+"/") {
		t.Fatalf("repair changed identity or first-seen: %+v", repaired)
	}
	if again := read(peerID); again.plain != peerText || again.id != peer.id || !again.jobSeen.Equal(peer.jobSeen) {
		t.Fatalf("peer changed: %+v", again)
	}
	var jobs int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil || jobs != 2 {
		t.Fatalf("jobs=%d err=%v", jobs, err)
	}

	mode.Store("mismatch")
	opt.Decisions = filepath.Join(t.TempDir(), "mismatch.csv")
	if got := run(); got.BoardsFailed != 0 || got.New != 0 || got.Expired != 0 || got.BoardsTruncated != 1 {
		t.Fatalf("mismatched detail %s", got.String())
	}
	kept := read(id)
	if kept.plain != sentence || strings.Contains(kept.plain, "must not replace") || kept.id != before.id ||
		!kept.jobSeen.Equal(pinned) || !kept.sourceSeen.Equal(pinned) {
		t.Fatalf("mismatched detail replaced the description: %+v", kept)
	}

	mode.Store("down")
	opt.Decisions = filepath.Join(t.TempDir(), "down-again.csv")
	if got := run(); got.BoardsFailed != 1 || got.New != 0 {
		t.Fatalf("transient detail after repair %s", got.String())
	}
	stable := read(id)
	if stable.plain != sentence || stable.id != before.id || !stable.jobSeen.Equal(pinned) || !stable.sourceSeen.Equal(pinned) {
		t.Fatalf("transient detail cleared a saved description: %+v", stable)
	}
}

func zohoListPage(company, id, title, city, jobType, sentence, peerID, peerText string, includeTarget bool) []byte {
	target := map[string]any{
		"id": id, "Posting_Title": title, "Country": "India", "City": city,
		"Job_Type": jobType, "Publish": true, "Date_Opened": "2026-11-04",
	}
	if includeTarget {
		target["Job_Description"] = "<p>" + html.EscapeString(sentence) + "</p>"
	}
	peer := map[string]any{
		"id": peerID, "Posting_Title": "Software Engineer", "Country": "India", "City": city,
		"Job_Type": "Permanent", "Publish": true, "Date_Opened": "2026-11-03",
		"Job_Description": "<p>" + html.EscapeString(peerText) + "</p>",
	}
	jobs, err := json.Marshal([]any{target, peer})
	if err != nil {
		panic(err)
	}
	page := `{"detail":{"advsettings":{"meta":{"title":"Jobs at ` + company + `"}},"section":{"data":[{"blocktype":"jobs"}]}}}`
	return []byte(`<html><body><input type="hidden" id="pageJson" value="` + html.EscapeString(page) + `"><input type="hidden" id="jobs" value="` + html.EscapeString(string(jobs)) + `"></body></html>`)
}

func zohoDetailPage(t *testing.T, records string) []byte {
	t.Helper()
	return []byte(`<html><body><script>var jobs = JSON.parse('` + zohoJSEscape(records) + `');</script></body></html>`)
}

func zohoJSEscape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '\'':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			if c < 0x20 || c >= 0x7f || c == '"' || c == '<' || c == '>' || c == '&' {
				fmt.Fprintf(&b, `\x%02X`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}

func emptyDescription() ([]byte, []byte) {
	sum := sha256.Sum256(nil)
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	_ = zw.Close()
	return buf.Bytes(), sum[:]
}

func gunzipDescription(t *testing.T, b []byte) string {
	t.Helper()
	if len(b) == 0 {
		return ""
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
