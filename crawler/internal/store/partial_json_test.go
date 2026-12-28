package store_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

const quillFour = `{"id":"4","title":"Engineer 4","url":"/jobs/4","location":"Pune","datePosted":"2024-02-01T18:30:00Z"}`
const quillFive = `{"id":"5","title":"Engineer 5","url":"/jobs/5","location":"Pune","postingDate":"2024-05-02","updatedAt":"2024-02-01T18:30:00Z"}`

func quillList(rows string) string {
	return `{"total":99,"jobs":[` + rows + `]}`
}

func quillReader(t *testing.T, st *store.Store) (seed.Board, func() crawl.Options, *atomic.Value, *atomic.Int32) {
	t.Helper()
	var body atomic.Value
	body.Store(quillList(quillFour + "," + quillFive))
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case "/careers":
			calls.Add(1)
			_, _ = io.WriteString(w, body.Load().(string))
		default:
			t.Errorf("unexpected route %s", r.URL.RequestURI())
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(server.Close)
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.CareerPage, Token: "https://quill.test/careers", Site: "json", Tenant: "https://quill.test/jobs"}
	return b, func() crawl.Options { return dateCrawlOptions(st, server.URL, b.Platform, b) }, &body, &calls
}

func TestPartialJSONDefaultRefusesAndReportsDuplicate(t *testing.T) {
	st, db := store.LegacyCrawlTestStore(t)
	b, options, body, calls := quillReader(t, st)
	for _, duplicate := range []bool{false, true} {
		want := "partial_list"
		if duplicate {
			body.Store(quillList(quillFour + "," + quillFive + "," + quillFour))
			want = "duplicate"
		}
		rows, err := crawl.PublicationBatch(t.Context(), st, options(), b, 3, 0, 2, true)
		if err != nil || len(rows) != 2 || rows[0].Status != want || rows[1].Status != "partial_list" || rows[0].Eligible() || rows[1].Eligible() {
			fmt.Printf("::error title=%s::Expected %s and partial_list on incomplete JSON\n", t.Name(), want)
			t.Fatal(rows, err)
		}
	}
	var untouched bool
	if err := db.QueryRow(t.Context(), `SELECT NOT EXISTS(SELECT FROM jobs.publication_undo)
 AND (SELECT count(*) FROM jobs.published_job_dates WHERE id IN (4,5) AND effective_posted_at IS NULL)=2`).Scan(&untouched); err != nil || !untouched || calls.Load() != 2 {
		t.Fatal(untouched, err, calls.Load())
	}
}

func TestPartialJSONReviewedWindow(t *testing.T) {
	ctx := t.Context()
	st, db := store.LegacyCrawlTestStore(t)
	b, options, body, calls := quillReader(t, st)
	snapshot := func(all bool) string {
		t.Helper()
		var state string
		err := db.QueryRow(ctx, `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(b) ORDER BY id) FROM jobs.boards b),
 (SELECT jsonb_agg(to_jsonb(j)-CASE WHEN $1 OR id NOT IN (4,5) THEN '{}'::text[] ELSE '{posted_at,date_fact}'::text[] END ORDER BY id) FROM jobs.jobs j),
 (SELECT jsonb_agg(to_jsonb(s)-CASE WHEN $1 OR job_id NOT IN (4,5) THEN '{}'::text[] ELSE '{source_posted_at,date_fact}'::text[] END ORDER BY id) FROM jobs.job_sources s),
 (SELECT jsonb_agg(to_jsonb(q)-CASE WHEN $1 OR job_id NOT IN (4,5) THEN '{}'::text[] ELSE '{posted_on}'::text[] END ORDER BY job_id) FROM jobs.job_search q),
 (SELECT jsonb_agg(to_jsonb(h) ORDER BY job_id) FROM jobs.publication_holds h),
 (SELECT count(*) FROM jobs.publication_undo WHERE $1))::text`, all).Scan(&state)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	check := func(token string, refuse bool) ([]store.PublicationRow, string) {
		t.Helper()
		before := calls.Load()
		rows, review, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 2, token != "", token)
		if calls.Load() != before+1 || (err != nil) != refuse || !refuse && (len(rows) != 2 || !rows[0].PartialList || !rows[1].PartialList || len(review) != 64) {
			fmt.Printf("::error title=%s::Review refused=%t, rows=%d, requests=%d, error=%v\n", t.Name(), refuse, len(rows), calls.Load()-before, err)
			t.Fatal(rows, err)
		}
		return rows, review
	}
	initial, unrelated := snapshot(true), snapshot(false)
	rows, token := check("", false)
	if rows[0].Status != "verify_legacy" || rows[1].Status != "correct_edit" || rows[0].Fact.Precision != "instant" || rows[1].Fact.Precision != "day" {
		fmt.Printf("::error title=%s::Expected legacy instant and corrected day, got %s and %s\n", t.Name(), rows[0].Status, rows[1].Status)
		t.Fatal(rows)
	}
	if _, again := check("", false); again != token || snapshot(true) != initial {
		t.Fatal("unstable or mutating preview")
	}
	if err := st.ApplyPublicationWindow(ctx, rows); err == nil {
		t.Fatal("bypassed review")
	}
	original := body.Load().(string)
	for _, changed := range []string{
		quillList(quillFour), quillList(quillFive), quillList(quillFour + "," + quillFive + "," + quillFive),
		strings.Replace(original, "datePosted", "publishedAt", 1),
		strings.Replace(original, "2024-05-02", "2024-04-02", 1),
		strings.Replace(original, "/jobs/5", "/jobs/new", 1),
		strings.Replace(original, "Engineer 5", "Engineer 6", 1),
		strings.Replace(original, "99", "2", 1),
	} {
		body.Store(changed)
		check(token, true)
		if snapshot(true) != initial {
			t.Fatal("partial commit on changed response")
		}
	}
	body.Store(original)
	if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 1, true, token); err == nil {
		t.Fatal("changed limit accepted")
	}
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]string{
		{"UPDATE jobs.jobs SET first_seen_at=first_seen_at+interval '1 second' WHERE id=5", "UPDATE jobs.jobs SET first_seen_at=first_seen_at-interval '1 second' WHERE id=5"},
		{"UPDATE jobs.job_sources SET first_seen_at=first_seen_at+interval '1 second' WHERE job_id=5", "UPDATE jobs.job_sources SET first_seen_at=first_seen_at-interval '1 second' WHERE job_id=5"},
		{"UPDATE jobs.job_sources SET content_hash='z' WHERE job_id=5; UPDATE jobs.jobs SET content_hash='z' WHERE id=5", "UPDATE jobs.job_sources SET content_hash='x' WHERE job_id=5; UPDATE jobs.jobs SET content_hash='x' WHERE id=5"},
		{"UPDATE jobs.job_search SET posted_on=NULL WHERE job_id=5", "UPDATE jobs.job_search SET posted_on='2024-02-01' WHERE job_id=5"},
		{"UPDATE jobs.job_sources SET source_title=NULL WHERE job_id=5", "UPDATE jobs.job_sources SET source_title='Engineer 5' WHERE job_id=5"},
		{"UPDATE jobs.job_sources SET source_job_id='other' WHERE job_id=5", "UPDATE jobs.job_sources SET source_job_id='5' WHERE job_id=5"},
		{"UPDATE jobs.boards SET enabled=false WHERE id=3", "UPDATE jobs.boards SET enabled=true WHERE id=3"},
		{"INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash) VALUES(5,1,'other','z')", "DELETE FROM jobs.job_sources WHERE job_id=5 AND board_id=1"},
	} {
		exec(pair[0])
		if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 2, true, token); err == nil {
			t.Fatal("accepted changed basis", pair[0])
		}
		exec(pair[1])
		if snapshot(true) != initial {
			t.Fatal("basis drift wrote dates", pair[0])
		}
	}
	rows, _ = check(token, false)
	batch := rows[0].BatchID
	if batch == 0 || rows[1].BatchID != batch || snapshot(false) != unrelated {
		t.Fatal("batch or unrelated drift", rows)
	}
	var projected bool
	if err := db.QueryRow(ctx, `SELECT count(*)=2 AND bool_and(j.posted_at=s.source_posted_at AND j.date_fact=s.date_fact AND d.newness_eligible AND
 ((j.id=4 AND d.date_value='2024-02-02' AND q.posted_on='2024-02-01' AND d.date_precision='instant') OR
 (j.id=5 AND d.date_value='2024-05-02' AND q.posted_on='2024-05-02' AND d.date_precision='day')))
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id JOIN jobs.published_job_dates d ON d.id=j.id WHERE j.id IN (4,5)`).Scan(&projected); err != nil || !projected {
		t.Fatal("projection", err)
	}
	applied := snapshot(true)
	check(token, true)
	_, again := check("", false)
	repeat, _ := check(again, false)
	if repeat[0].Status != "unchanged" || repeat[1].Status != "unchanged" || repeat[0].BatchID != 0 || snapshot(true) != applied {
		t.Fatal("repeat", repeat)
	}
	// Undo visits source 4 first. A failure at 5 must also roll back 4.
	exec("UPDATE jobs.job_search SET posted_on=NULL WHERE job_id=5")
	if _, err := st.UndoPublication(ctx, 3, batch); err == nil {
		t.Fatal("undo accepted stale search day")
	}
	exec("UPDATE jobs.job_search SET posted_on='2024-05-02' WHERE job_id=5")
	if snapshot(true) != applied {
		t.Fatal("failed undo changed earlier job")
	}
	for _, want := range []int{2, 0} {
		if n, err := st.UndoPublication(ctx, 3, batch); err != nil || n != want || snapshot(true) != initial {
			t.Fatal("undo", n, err)
		}
	}
}

func TestPartialJSONInsufficientEvidence(t *testing.T) {
	st, db := store.LegacyCrawlTestStore(t)
	ctx := t.Context()
	b, options, body, calls := quillReader(t, st)
	for _, bad := range []seed.Board{{Platform: platform.Lever}, {Platform: platform.CareerPage, Site: "links"}, {Platform: platform.CareerPage, Site: "page"}} {
		if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), bad, 3, 0, 2, false, ""); err == nil {
			t.Fatal("unsupported board")
		}
	}
	for _, token := range []string{"", "bad", strings.Repeat("x", 64)} {
		if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 2, true, token); err == nil {
			t.Fatal("invalid replay")
		}
	}
	if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 41, false, ""); err == nil || calls.Load() != 0 {
		t.Fatal("invalid request reached reader")
	}
	replace := func(old, new string) string { return strings.Replace(quillFour, old, new, 1) }
	for _, tc := range []struct{ row, status string }{
		{quillFive, "missing"},
		{replace(`"id":"4",`, ""), "missing"},
		{quillFour + "," + quillFour, "duplicate"},
		{quillFour + `,{"id":"4","active":false}`, "duplicate"},
		{replace("/jobs/4", "/jobs/9"), "identity_conflict"},
		{replace("Engineer 4", "Software Engineer"), "identity_conflict"},
		{replace("/jobs/4", "/jobs"), "shared_review"},
		{quillFour + "," + strings.Replace(quillFive, "/jobs/5", "/jobs/4", 1), "shared_review"},
		{replace("datePosted", "modifiedAt"), "edit_only"},
		{replace("datePosted", "date"), "insufficient_evidence"},
		{replace("2024-02-01T18:30:00Z", "Yesterday"), "insufficient_evidence"},
		{replace("2024-02-01T18:30:00Z", "2024-01"), "insufficient_evidence"},
		{replace("2024-02-01T18:30:00Z", "03/04/2024"), "insufficient_evidence"},
		{replace("2024-02-01T18:30:00Z", "2024-05-01T18:30:01Z"), "after_first_seen"},
		{replace("2024-02-01T18:30:00Z", "2024-05-03"), "after_first_seen"},
		{replace("datePosted", `publishedAt":"2024-02-01T18:30:01Z","datePosted`), "conflict"},
		{replace("datePosted", `publishedAt":"2024-01-31","datePosted`), "conflict"},
		{replace("datePosted", `date_posted":"2024-01-31","datePosted`), "conflict"},
		{replace(`"id":"4"`, `"id":"unrelated","attributes":{"id":"4"}`), "conflict"},
	} {
		body.Store(quillList(tc.row))
		rows, token, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 1, false, "")
		if err != nil || len(rows) != 1 || rows[0].Eligible() || rows[0].Status != tc.status || rows[0].EffectiveKind != "first_seen" {
			fmt.Printf("::error title=%s::Expected %s on synthetic refusal, got %+v, err=%v\n", t.Name(), tc.status, store.CountPublication(b.Platform, rows).Status, err)
			t.Fatal(tc, rows, err)
		}
		if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 1, true, token); err != nil {
			t.Fatal(err)
		}
	}
	var unchanged bool
	if err := db.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM jobs.publication_undo) AND
 (SELECT count(*) FROM jobs.published_job_dates WHERE id IN (4,5) AND effective_posted_at IS NULL)=2`).Scan(&unchanged); err != nil || !unchanged {
		t.Fatal("unexpected date write", err)
	}
}

func TestPartialJSONCreationAndMissingNeighbor(t *testing.T) {
	ctx := t.Context()
	st, db := store.LegacyCrawlTestStore(t)
	b, options, body, _ := quillReader(t, st)
	body.Store(quillList(strings.Replace(quillFour, "datePosted", "createdAt", 1)))
	rows, token, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 2, false, "")
	if err != nil || len(rows) != 2 || !rows[0].CreationCluster || rows[0].EffectiveKind != "online_since" ||
		rows[1].Status != "missing" || rows[1].Eligible() {
		t.Fatal(rows, err)
	}
	body.Store(quillList(strings.Replace(quillFour, "datePosted", "createdAt", 1) + "," + quillFive))
	if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 2, true, token); err == nil {
		t.Fatal("new candidate slipped into replay")
	}
	body.Store(quillList(strings.Replace(quillFour, "datePosted", "createdAt", 1)))
	rows, _, err = crawl.PartialJSONPublication(ctx, st, options(), b, 3, 0, 2, true, token)
	if err != nil || len(rows) != 2 || rows[0].BatchID == 0 || rows[1].BatchID != 0 {
		t.Fatal(rows, err)
	}
	var ok bool
	if err := db.QueryRow(ctx, `SELECT count(*)=2 AND bool_and(effective_posted_at IS NULL AND NOT newness_eligible
 AND NOT freshness_eligible AND NOT posted_within_eligible
 AND ((id=4 AND date_kind='online_since' AND creation_cluster) OR (id=5 AND date_kind='first_seen')))
 FROM jobs.published_job_dates WHERE id IN (4,5)`).Scan(&ok); err != nil || !ok {
		t.Fatal("creation cluster or missing job promoted", err)
	}
	if n, err := st.UndoPublication(ctx, 3, rows[0].BatchID); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
