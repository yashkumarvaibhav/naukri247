package store_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

const landingBackend = `{"id":71204,"requisitionId":"REQ-401","title":"Backend Engineer","location":"Pune","description":"Develop backend services for order fulfilment. Monitor request queues, debug integration failures and maintain automated service tests.","applyUrl":"https://quill.test/jobs","datePosted":"2024-02-01T00:00:00Z"}`
const landingData = `{"id":71205,"requisitionId":"REQ-502","title":"Data Engineer","location":"Bengaluru","description":"Build data pipelines for the reporting team. Validate incoming records, monitor daily imports and maintain warehouse schemas.","applyUrl":"https://quill.test/jobs","createdAt":"2024-03-12T07:15:00Z"}`

// Model an independently retained requisition. Ordinary career JSON does
// not populate it. Use real crawl conversion and storage for both hashes.
type landingFixture struct{ *store.Store }

func (s landingFixture) ApplyBoard(ctx context.Context, in store.ApplyInput) (store.ApplyResult, error) {
	for i := range in.Postings {
		p := &in.Postings[i]
		if p.ApplyNorm != "" || p.ApplyURL != "https://quill.test/jobs" {
			return store.ApplyResult{}, fmt.Errorf("unexpected shared identity %q, %q", p.ApplyNorm, p.ApplyURL)
		}
		p.RequisitionID = map[string]string{"71204": "REQ-401", "71205": "REQ-502"}[p.SourceJobID]
	}
	in.Ladder = nil
	return s.Store.ApplyBoard(ctx, in)
}

func TestPartialJSONLandingConfirmation(t *testing.T) {
	checkLandingConfirmation(t, false)
}

func TestPartialJSONOrdinaryLanding(t *testing.T) {
	checkLandingConfirmation(t, true)
}

const ordinaryBackend = `{"_id":"65bb14c68bf2a1c947b0d304","title":"Backend Engineer","location":"Pune","description":"Develop backend services in Python for order fulfilment. Monitor request queues, debug integration failures and maintain automated service tests.","experience":"3-5 years","datePosted":"2024-02-01T00:00:00.123456Z"}`
const ordinaryData = `{"id":"65f0015ff1248ac6b509ad05","title":"Data Engineer","location":"Bengaluru","description":"Build data pipelines for the reporting team. Validate incoming records, monitor daily imports and maintain warehouse schemas.","experience":"2-4 years","createdAt":"2024-03-12T07:15:00Z"}`

func checkLandingConfirmation(t *testing.T, ordinary bool) {
	t.Helper()
	stage := "fixture"
	defer func() {
		if t.Failed() {
			fmt.Printf("::error title=%s::Shared landing assertion failed during %s\n", t.Name(), stage)
		}
	}()
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	b, options, body, calls := quillReader(t, st)
	backend, data := landingBackend, landingData
	if ordinary {
		backend, data = ordinaryBackend, ordinaryData
	}
	original := quillList(backend + "," + data)
	body.Store(original)
	opt := options()
	if !ordinary {
		opt.Applier = landingFixture{st}
	}
	if result, err := crawl.Run(ctx, opt); err != nil || result.New != 2 || calls.Load() != 1 {
		t.Fatal("fixture crawl", result, err, calls.Load())
	}
	if ordinary {
		stage = "ordinary reader storage"
		var retained bool
		err := db.QueryRow(ctx, `SELECT count(*)=2 AND bool_and(
 s.requisition_id='' AND s.apply_url_norm='' AND s.apply_url=b.tenant AND j.apply_url=b.tenant
 AND b.tenant=$1 AND s.content_hash=j.content_hash AND octet_length(j.content_hash)=32
 AND s.source_locations=j.locations AND cardinality(j.locations)>0 AND s.source_title=j.title
 AND s.source_posted_at=j.posted_at AND
 ((s.source_job_id='65bb14c68bf2a1c947b0d304' AND j.posted_at='2024-02-01T00:00:00.123456Z') OR
  (s.source_job_id='65f0015ff1248ac6b509ad05' AND j.posted_at='2024-03-12T07:15:00Z')))
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id JOIN jobs.boards b ON b.id=s.board_id`, b.Tenant).Scan(&retained)
		if err != nil || !retained {
			t.Fatal("ordinary storage", err)
		}
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Reproduce the two private 048 snapshots and absence of live facts.
	exec(`UPDATE jobs.jobs SET date_fact=NULL;
 UPDATE jobs.job_sources SET date_fact=NULL;
 INSERT INTO jobs.legacy_source_dates SELECT id,board_id,source_job_id,source_posted_at,
 '{"kind":"first_seen","source":"legacy.careerpage.json","precision":"instant"}' FROM jobs.job_sources;
 INSERT INTO jobs.legacy_job_dates SELECT id,company_id,posted_at,
 '{"kind":"first_seen","source":"legacy.careerpage.json","precision":"instant"}' FROM jobs.jobs`)
	snapshot := func(facts bool) string {
		t.Helper()
		var state string
		err := db.QueryRow(ctx, `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(b) ORDER BY id) FROM jobs.boards b),
 (SELECT jsonb_agg(to_jsonb(j)-CASE WHEN $1 THEN '' ELSE 'date_fact' END ORDER BY id) FROM jobs.jobs j),
 (SELECT jsonb_agg(to_jsonb(s)-CASE WHEN $1 THEN '' ELSE 'date_fact' END ORDER BY id) FROM jobs.job_sources s),
 (SELECT jsonb_agg(to_jsonb(q) ORDER BY job_id) FROM jobs.job_search q),
 (SELECT jsonb_agg(id ORDER BY id) FROM jobs.published_jobs),
 (SELECT count(*) FROM jobs.publication_undo WHERE $1))::text`, facts).Scan(&state)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	review := func(token string, stale bool) ([]store.PublicationRow, string) {
		t.Helper()
		before := calls.Load()
		rows, next, err := crawl.PartialJSONPublication(ctx, st, options(), b, 1, 0, 2, token != "", token)
		if calls.Load() != before+1 || (err != nil) != stale || !stale && (len(rows) != 2 || len(next) != 64) {
			fmt.Printf("::error title=%s::Stale=%t, requests=%d, rows=%d, err=%v\n", t.Name(), stale, calls.Load()-before, len(rows), err)
			t.Fatal("review", rows, err, calls.Load()-before)
		}
		return rows, next
	}
	stage = "default and reviewed preview"
	initial, fixed := snapshot(true), snapshot(false)
	if rows, err := crawl.PublicationBatch(ctx, st, options(), b, 1, 0, 2, true); err != nil || len(rows) != 2 || rows[0].Eligible() || rows[1].Eligible() || snapshot(true) != initial {
		t.Fatal("default changed", rows, err)
	}
	rows, token := review("", false)
	if rows[0].Status != "verify_legacy" || rows[1].Status != "verify_legacy" ||
		rows[0].Fact.Creation || !rows[1].Fact.Creation || rows[0].Proposed.Equal(*rows[1].Proposed) {
		fmt.Printf("::error title=%s::Expected two independent legacy confirmations, got %s and %s\n", t.Name(), rows[0].Status, rows[1].Status)
		t.Fatal(rows)
	}
	stage = "refused records"
	refuse := func(first string) {
		t.Helper()
		body.Store(quillList(first + "," + data))
		got, _ := review("", false)
		if got[0].Eligible() || got[0].EffectiveKind != "first_seen" || !got[1].Eligible() {
			fmt.Printf("::error title=%s::Expected refusal and unchanged candidate set for neighbor, got %s and %s for %s\n", t.Name(), got[0].Status, got[1].Status, first)
			t.Fatal("unsafe confirmation or lost neighbor", first, got)
		}
		body.Store(original)
	}
	// Exercise stale replay once for the whole window. Keep field grammar
	// cases in the offline reader test, without repeated paced list calls.
	body.Store(strings.Replace(original, "order fulfilment", "payroll", 1))
	review(token, true)
	if ordinary {
		refuse(backend + `,{"_id":"65bb14c68bf2a1c947b0d304","active":false}`)
		for _, pair := range [][2]string{
			{"Pune", "Mumbai"}, {"order fulfilment", "payroll"}, {"3-5 years", "6-8 years"},
			{"Backend Engineer", "Backend Developer"}, {"65bb14c68bf2a1c947b0d304", "65bb14c68bf2a1c947b0d305"},
			{"00:00:00.123456Z", "00:00:00.123455Z"},
			{"2024-02-01T00:00:00.123456Z", "2024-02-01"},
			{`"_id"`, `"applyUrl":"https://quill.test/jobs","_id"`},
			{`"_id"`, `"requisitionId":null,"_id"`},
		} {
			refuse(strings.Replace(backend, pair[0], pair[1], 1))
		}
		stage = "stale stored requisition"
		exec("UPDATE jobs.job_sources SET requisition_id='REQ-401' WHERE id=1")
		review(token, true)
		refuse(backend)
		exec("UPDATE jobs.job_sources SET requisition_id='' WHERE id=1")
		stage = "matching stored locations with stale hashes"
		exec(`UPDATE jobs.jobs SET locations=ARRAY['Mumbai'] WHERE id=1;
 UPDATE jobs.job_sources SET source_locations=ARRAY['Mumbai'] WHERE id=1`)
		refuse(backend)
		exec(`UPDATE jobs.jobs SET locations=ARRAY['Pune'] WHERE id=1;
 UPDATE jobs.job_sources SET source_locations=ARRAY['Pune'] WHERE id=1`)
		stage = "after canonical discovery"
		exec("UPDATE jobs.jobs SET first_seen_at=posted_at-interval '1 microsecond' WHERE id=1")
		refuse(backend)
		exec("UPDATE jobs.jobs SET first_seen_at=$1 WHERE id=1", rows[0].FirstSeen)
	} else {
		for _, pair := range [][2]string{
			{`"id":71204,`, ""}, {"71204", "81204"}, {"REQ-401", "REQ-402"},
			{"Backend Engineer", "Backend Developer"}, {"Pune", "Mumbai"}, {"order fulfilment", "payroll"},
			{"https://quill.test/jobs", "https://quill.test/careers"},
			{"00:00:00Z", "00:00:01Z"}, {"2024-02-01T00:00:00Z", "2024-02-01"},
			{"datePosted", `publishedAt":"2024-02-01T00:00:01Z","datePosted`},
		} {
			refuse(strings.Replace(landingBackend, pair[0], pair[1], 1))
		}
		refuse(landingBackend + `,{"id":71204,"active":false}`)
		stage = "stored identity changes"
		exec("UPDATE jobs.job_sources SET requisition_id='' WHERE id=1")
		refuse(landingBackend)
		refuse(strings.Replace(landingBackend, `"requisitionId":"REQ-401",`, "", 1))
		exec("UPDATE jobs.job_sources SET requisition_id='REQ-401' WHERE id=1")
		for _, key := range []string{"backend-engineer", strings.Repeat("af12", 16)} {
			exec("UPDATE jobs.job_sources SET source_job_id=$1 WHERE id=1", key)
			exec("UPDATE jobs.legacy_source_dates SET source_key=$1 WHERE source_id=1", key)
			refuse(strings.Replace(landingBackend, "71204", `"`+key+`"`, 1))
		}
		exec("UPDATE jobs.job_sources SET source_job_id='71204' WHERE id=1; UPDATE jobs.legacy_source_dates SET source_key='71204' WHERE source_id=1")
	}
	stage = "stored source consistency"
	for _, pair := range [][2]string{
		{"UPDATE jobs.job_sources SET apply_url_norm=apply_url WHERE id=1", "UPDATE jobs.job_sources SET apply_url_norm='' WHERE id=1"},
		{"UPDATE jobs.jobs SET apply_url='https://quill.test/other' WHERE id=1", "UPDATE jobs.jobs SET apply_url='https://quill.test/jobs' WHERE id=1"},
		{"UPDATE jobs.job_sources SET apply_url='https://quill.test/other' WHERE id=1", "UPDATE jobs.job_sources SET apply_url='https://quill.test/jobs' WHERE id=1"},
		{"INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash) VALUES(1,1,'other','x')", "DELETE FROM jobs.job_sources WHERE source_job_id='other'"},
	} {
		exec(pair[0])
		refuse(backend)
		exec(pair[1])
	}
	exec("UPDATE jobs.job_sources SET first_seen_at=first_seen_at-interval '5000 days' WHERE id=1")
	refuse(backend)
	exec("UPDATE jobs.job_sources SET first_seen_at=first_seen_at+interval '5000 days' WHERE id=1")
	if snapshot(true) != initial {
		t.Fatal("preview or stale replay changed data")
	}
	stage = "apply"
	rows, _ = review(token, false)
	batch := rows[0].BatchID
	if batch == 0 || rows[1].BatchID != batch || snapshot(false) != fixed {
		t.Fatal("unexpected writes", rows)
	}
	stage = "projection"
	var ok bool
	if err := db.QueryRow(ctx, `SELECT count(*)=2 AND bool_and(j.date_fact=s.date_fact AND d.effective_posted_at=j.posted_at
 AND d.date_precision='instant' AND ((j.id=1 AND d.date_source='dateposted') OR (j.id=2 AND d.date_source='careerpage.createdAt')))
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.published_job_dates d ON d.id=j.id`).Scan(&ok); err != nil || !ok {
		t.Fatal("projection", err)
	}
	stage = "repeat"
	applied := snapshot(true)
	review(token, true)
	_, fresh := review("", false)
	repeat, _ := review(fresh, false)
	if repeat[0].Status != "unchanged" || repeat[1].Status != "unchanged" ||
		repeat[0].BatchID != 0 || repeat[1].BatchID != 0 || snapshot(true) != applied {
		t.Fatal("repeat wrote dates")
	}
	stage = "stale undo"
	exec("UPDATE jobs.job_search SET posted_on=NULL WHERE job_id=2")
	if _, err := st.UndoPublication(ctx, 1, batch); err == nil {
		t.Fatal("stale undo accepted")
	}
	exec("UPDATE jobs.job_search SET posted_on='2024-03-12' WHERE job_id=2")
	if snapshot(true) != applied {
		t.Fatal("partial rollback")
	}
	stage = "batch undo"
	if n, err := st.UndoPublication(ctx, 1, batch); err != nil || n != 2 || snapshot(true) != initial {
		t.Fatal("undo", n, err)
	}
}
