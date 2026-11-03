package crawl

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func openSafetyDB(t *testing.T) (*store.Store, *pgx.Conn) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	s, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		s.Close()
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(247001)`); err != nil {
		conn.Close(ctx)
		s.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock(247001)`)
		_ = conn.Close(context.Background())
		s.Close()
	})
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `
		TRUNCATE jobs.companies, jobs.cities, jobs.expired_jobs, jobs.crawl_runs,
			jobs.classify_cache, jobs.classify_bursts
		RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	return s, conn
}

type leverMode struct {
	mu   sync.Mutex
	mode string
}

func (m *leverMode) set(mode string) {
	m.mu.Lock()
	m.mode = mode
	m.mu.Unlock()
}

func (m *leverMode) get() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.mode
}

func leverPosting(id, title, department, plain string) string {
	return `{"id":"` + id + `","text":"` + title + `","categories":{"commitment":"Full-time","department":"` + department + `","location":"Bangalore"},"descriptionPlain":"` + plain + `","applyUrl":"https://jobs.lever.co/acme/` + id + `","createdAt":1700000000000,"country":"IN"}`
}

func leverServer(t *testing.T, mode *leverMode) *httptest.Server {
	t.Helper()
	assoc := leverPosting("assoc-1", "Associate", "", "Map the procurement process for the vendor team.")
	engineer := leverPosting("se-1", "Software Engineer", "Engineering", "Build Go APIs and PostgreSQL services for the platform.")
	live := leverPosting("be-1", "Backend Engineer", "Engineering", "Write automated tests for the billing service.")
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		switch mode.get() {
		case "notmod":
			w.WriteHeader(http.StatusNotModified)
		case "gone":
			w.Header().Set("ETag", `"gone"`)
			_, _ = w.Write([]byte("[" + engineer + "]"))
		case "engineer":
			w.Header().Set("ETag", `"eng"`)
			_, _ = w.Write([]byte("[" + engineer + "]"))
		case "empty":
			w.Header().Set("ETag", `"empty"`)
			_, _ = w.Write([]byte("[]"))
		case "live":
			w.Header().Set("ETag", `"live"`)
			_, _ = w.Write([]byte("[" + live + "]"))
		default:
			w.Header().Set("ETag", `"full"`)
			_, _ = w.Write([]byte("[" + assoc + "," + engineer + "]"))
		}
	}))
}

func safetyCrawl(t *testing.T, s *store.Store, base string, boards []seed.Board) {
	t.Helper()
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: s, BaseURL: base, Out: io.Discard,
		ClassifyModel: filter.ModelVersion(""), Seeds: boards,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum.BoardsFailed != 0 {
		t.Fatalf("crawl failed: %s", sum)
	}
}

func acmeBoard() seed.Board {
	return seed.Board{Company: "Acme", Domain: "acme.test", Platform: platform.Lever, Token: "acme"}
}

func rescueAssociate(t *testing.T, s *store.Store) {
	t.Helper()
	ctx := context.Background()
	d := filter.Classify("Associate", "", "Map the procurement process for the vendor team.")
	if d.Keep || filter.Route(d) != filter.RouteDecide {
		t.Fatalf("rescue fixture route=%s keep=%v stage=%s reason=%s", filter.Route(d), d.Keep, d.Stage, d.DropReason)
	}
	model := filter.ModelVersion("")
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	for _, row := range exported {
		if row.Title == "Associate" {
			if row.Purpose != filter.RouteDecide {
				t.Fatalf("queued associate purpose=%s, want decide", row.Purpose)
			}
			hash = row.DescriptionHash
		}
	}
	if hash == "" {
		t.Fatalf("associate was not queued: %+v", exported)
	}
	if _, err := s.ApplyClassify(ctx, model, []store.RawAnswer{{
		DescriptionHash: hash,
		Text:            `{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.8,"reason":"Systems work."}`,
	}}); err != nil {
		t.Fatal(err)
	}
}

func TestRescuedJobSurvivesTwoFullResponses(t *testing.T) {
	s, conn := openSafetyDB(t)
	mode := &leverMode{mode: "full"}
	srv := leverServer(t, mode)
	defer srv.Close()
	board := []seed.Board{acmeBoard()}
	safetyCrawl(t, s, srv.URL, board)
	rescueAssociate(t, s)
	safetyCrawl(t, s, srv.URL, board)
	safetyCrawl(t, s, srv.URL, board)
	var missed int
	err := conn.QueryRow(context.Background(), `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'assoc-1'`).Scan(&missed)
	if err != nil {
		t.Fatalf("rescued listing was removed: %v", err)
	}
	if missed != 0 {
		t.Fatalf("listed rescued job missed_runs=%d", missed)
	}
}

func TestRescuedJobSurvivesFullThen304(t *testing.T) {
	s, conn := openSafetyDB(t)
	mode := &leverMode{mode: "full"}
	srv := leverServer(t, mode)
	defer srv.Close()
	board := []seed.Board{acmeBoard()}
	safetyCrawl(t, s, srv.URL, board)
	rescueAssociate(t, s)
	safetyCrawl(t, s, srv.URL, board)
	mode.set("notmod")
	safetyCrawl(t, s, srv.URL, board)
	var missed int
	err := conn.QueryRow(context.Background(), `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'assoc-1'`).Scan(&missed)
	if err != nil {
		t.Fatalf("304 removed a listed rescued job: %v", err)
	}
	if missed != 0 {
		t.Fatalf("missed_runs=%d after full response then 304", missed)
	}
}

func TestRealAbsenceStillExpires(t *testing.T) {
	s, conn := openSafetyDB(t)
	mode := &leverMode{mode: "full"}
	srv := leverServer(t, mode)
	defer srv.Close()
	board := []seed.Board{acmeBoard()}
	safetyCrawl(t, s, srv.URL, board)
	rescueAssociate(t, s)
	hooked := 0
	s.SetPreDeleteHook(func(context.Context, []store.Snapshot) error {
		hooked++
		return nil
	})
	mode.set("gone")
	safetyCrawl(t, s, srv.URL, board)
	safetyCrawl(t, s, srv.URL, board)
	var assoc int
	if err := conn.QueryRow(context.Background(), `SELECT count(*) FROM jobs.jobs WHERE title = 'Associate'`).Scan(&assoc); err != nil {
		t.Fatal(err)
	}
	if assoc != 0 || hooked != 1 {
		t.Fatalf("assoc=%d hook=%d", assoc, hooked)
	}
	var prints int
	if err := conn.QueryRow(context.Background(), `SELECT count(*) FROM jobs.expired_jobs WHERE source_job_id = 'assoc-1'`).Scan(&prints); err != nil {
		t.Fatal(err)
	}
	if prints != 1 {
		t.Fatalf("fingerprints=%d", prints)
	}
	var engineer int
	if err := conn.QueryRow(context.Background(), `SELECT count(*) FROM jobs.jobs WHERE title = 'Software Engineer'`).Scan(&engineer); err != nil {
		t.Fatal(err)
	}
	if engineer != 1 {
		t.Fatalf("engineer=%d", engineer)
	}
}

func TestTruncationDoesNotCountAsAbsence(t *testing.T) {
	s, conn := openSafetyDB(t)
	mode := &leverMode{mode: "full"}
	srv := leverServer(t, mode)
	defer srv.Close()
	board := []seed.Board{acmeBoard()}
	safetyCrawl(t, s, srv.URL, board)
	rescueAssociate(t, s)
	ctx := context.Background()
	var companyID, boardID int64
	if err := conn.QueryRow(ctx, `SELECT company_id, id FROM jobs.boards LIMIT 1`).Scan(&companyID, &boardID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, store.ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: platform.Lever,
		Truncated: true, Postings: nil,
	}); err != nil {
		t.Fatal(err)
	}
	var missed int
	if err := conn.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'assoc-1'`).Scan(&missed); err != nil {
		t.Fatal(err)
	}
	if missed != 0 {
		t.Fatalf("truncated response counted a miss: %d", missed)
	}
}

func TestListedRescueSourceIsNotMissedWhenAnotherSourceExists(t *testing.T) {
	s, conn := openSafetyDB(t)
	mode := &leverMode{mode: "full"}
	srv := leverServer(t, mode)
	defer srv.Close()
	board := []seed.Board{acmeBoard()}
	safetyCrawl(t, s, srv.URL, board)
	rescueAssociate(t, s)
	ctx := context.Background()
	var companyID int64
	var applyNorm, applyURL, req string
	if err := conn.QueryRow(ctx, `
		SELECT b.company_id, s.apply_url_norm, s.apply_url, s.requisition_id
		FROM jobs.job_sources s JOIN jobs.boards b ON b.id = s.board_id
		WHERE s.source_job_id = 'assoc-1'`).Scan(&companyID, &applyNorm, &applyURL, &req); err != nil {
		t.Fatal(err)
	}
	_, board2, err := s.EnsureBoard(ctx, "Acme", "acme.test", platform.Lever, "beta", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	other := store.Posting{
		SourceJobID: "beta-1", RequisitionID: req, Title: "Associate",
		Locations: []string{"Bengaluru"}, CountryCodes: []string{"IN"},
		WorkMode: "onsite", JobType: "full-time", ApplyURL: applyURL, ApplyNorm: applyNorm,
		Plain: "Map the procurement process for the vendor team.", HasPlain: true,
		Domains: []string{"software_it"}, Subdomains: []string{"it_systems"},
	}
	if _, err := s.ApplyBoard(ctx, store.ApplyInput{
		BoardID: board2, CompanyID: companyID, Company: "Acme", Platform: platform.Lever, Postings: []store.Posting{other},
	}); err != nil {
		t.Fatal(err)
	}
	safetyCrawl(t, s, srv.URL, board)
	safetyCrawl(t, s, srv.URL, board)
	var missed int
	err = conn.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'assoc-1'`).Scan(&missed)
	if err != nil {
		t.Fatalf("listed source was deleted while another source remained: %v", err)
	}
	if missed != 0 {
		t.Fatalf("listed source missed_runs=%d", missed)
	}
	var sources int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources`).Scan(&sources); err != nil {
		t.Fatal(err)
	}
	if sources < 2 {
		t.Fatalf("sources=%d", sources)
	}
}

type rowStamp struct {
	job, search, source, queue string
	updated                    string
	subs                       []string
	jobHash, sourceHash        []byte
	descHash                   []byte
}

func readStamp(t *testing.T, conn *pgx.Conn, sourceID string) rowStamp {
	t.Helper()
	var st rowStamp
	err := conn.QueryRow(context.Background(), `
		SELECT j.ctid::text, j.updated_at::text, j.subdomains, j.content_hash, j.description_hash,
		       s.ctid::text, s.content_hash,
		       js.ctid::text,
		       q.ctid::text
		FROM jobs.job_sources s
		JOIN jobs.jobs j ON j.id = s.job_id
		JOIN jobs.job_search js ON js.job_id = j.id
		JOIN jobs.classify_queue q ON q.board_id = s.board_id AND q.source_job_id = s.source_job_id
		WHERE s.source_job_id = $1`, sourceID).Scan(
		&st.job, &st.updated, &st.subs, &st.jobHash, &st.descHash,
		&st.source, &st.sourceHash, &st.search, &st.queue)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// TestCrawlApplyRaceCancelsStaleAndKeepsLive is delayed-result coverage.
// Each crawl finishes before the answers are applied. It is not a concurrency test.
func TestCrawlApplyRaceCancelsStaleAndKeepsLive(t *testing.T) {
	s, conn := openSafetyDB(t)
	mode := &leverMode{mode: "engineer"}
	srv := leverServer(t, mode)
	defer srv.Close()
	board := []seed.Board{acmeBoard()}
	ctx := context.Background()
	safetyCrawl(t, s, srv.URL, board)
	model := filter.ModelVersion("")
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil || len(exported) != 1 || exported[0].Title != "Software Engineer" {
		t.Fatalf("export %v %v", exported, err)
	}
	staleHash := exported[0].DescriptionHash
	hooked := 0
	s.SetPreDeleteHook(func(context.Context, []store.Snapshot) error {
		hooked++
		return nil
	})
	mode.set("empty")
	safetyCrawl(t, s, srv.URL, board)
	safetyCrawl(t, s, srv.URL, board)
	if hooked != 1 {
		t.Fatalf("expiry hook ran %d times", hooked)
	}
	mode.set("live")
	safetyCrawl(t, s, srv.URL, board)
	exported, err = s.ExportClassify(ctx, model, 10)
	if err != nil || len(exported) != 1 || exported[0].Title != "Backend Engineer" {
		t.Fatalf("live export %v %v", exported, err)
	}
	stats, err := s.ApplyClassify(ctx, model, []store.RawAnswer{
		{DescriptionHash: staleHash, Text: `{"keep":true,"domains":["software_it"],"subdomains":["ai_ml"],"confidence":0.4,"reason":"Old title."}`},
		{DescriptionHash: exported[0].DescriptionHash, Text: `{"keep":true,"domains":["software_it"],"subdomains":["qa_test"],"confidence":0.9,"reason":"Tests."}`},
	})
	if err != nil {
		t.Fatalf("stale answer rolled back the live one: %v", err)
	}
	var oldJobs int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE title = 'Software Engineer'`).Scan(&oldJobs); err != nil {
		t.Fatal(err)
	}
	if oldJobs != 0 {
		t.Fatalf("expired answer inserted a closed listing (stats %+v)", stats)
	}
	var subs []string
	if err := conn.QueryRow(ctx, `SELECT subdomains FROM jobs.jobs WHERE title = 'Backend Engineer'`).Scan(&subs); err != nil {
		t.Fatal(err)
	}
	if len(subs) != 1 || subs[0] != "qa_test" {
		t.Fatalf("live answer did not apply: %v", subs)
	}
	var prints int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM jobs.expired_jobs WHERE source_job_id = 'se-1'`).Scan(&prints); err != nil {
		t.Fatal(err)
	}
	if prints != 1 {
		t.Fatalf("fingerprints=%d", prints)
	}
}

func TestWarmCacheRepeatDoesNotRewrite(t *testing.T) {
	s, conn := openSafetyDB(t)
	mode := &leverMode{mode: "engineer"}
	srv := leverServer(t, mode)
	defer srv.Close()
	board := []seed.Board{acmeBoard()}
	ctx := context.Background()
	safetyCrawl(t, s, srv.URL, board)
	model := filter.ModelVersion("")
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil || len(exported) != 1 {
		t.Fatalf("export %v %v", exported, err)
	}
	if _, err := s.ApplyClassify(ctx, model, []store.RawAnswer{{
		DescriptionHash: exported[0].DescriptionHash,
		Text:            `{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":0.93,"reason":"Server APIs."}`,
	}}); err != nil {
		t.Fatal(err)
	}
	before := readStamp(t, conn, "se-1")
	if len(before.subs) != 1 || before.subs[0] != "backend" {
		t.Fatalf("model tags missing before repeat: %v", before.subs)
	}
	safetyCrawl(t, s, srv.URL, board)
	after := readStamp(t, conn, "se-1")
	if after.updated != before.updated || after.job != before.job || after.search != before.search || after.source != before.source || after.queue != before.queue {
		t.Fatalf("warm repeat wrote rows\n before job=%s search=%s source=%s queue=%s updated=%s\n after  job=%s search=%s source=%s queue=%s updated=%s",
			before.job, before.search, before.source, before.queue, before.updated,
			after.job, after.search, after.source, after.queue, after.updated)
	}
	if string(after.jobHash) != string(before.jobHash) || string(after.sourceHash) != string(before.sourceHash) || string(after.descHash) != string(before.descHash) {
		t.Fatal("warm repeat changed a content hash")
	}
	if len(after.subs) != 1 || after.subs[0] != "backend" {
		t.Fatalf("tags changed to %v", after.subs)
	}
}
