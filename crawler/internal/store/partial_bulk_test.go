package store_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// The first two UTC days below are one creation day in India. The last
// row is just outside that day and must never supply a fifth vote.
func bulkJobs() string {
	const format = `{"id":"%s","title":"%s Engineer","department":"Engineering","location":"Pune","description":"Develop %s services in Python for order fulfilment. Monitor request queues, debug integration failures and maintain automated service tests.","requirements":"Experience with SQL","jobType":"Full-time","slug":"%s-engineer","benefits":"Health insurance","salaryRange":"INR 12-16 lakh","status":"ACTIVE","isActive":true,"closingDate":null,"deletedAt":null,"createdById":null,"createdAt":"%s"%s}`
	var rows []string
	for i, job := range []struct{ id, role, stamp string }{
		{"1cf937b2-b205-43b6-a184-300d37201493", "Backend", "2024-02-01T18:30:00Z"},
		{"67ba350b-1367-4484-98ba-145b0b5af9a8", "Data", "2024-02-02T01:00:00.123456Z"},
		{"85c15cbc-c7c7-403e-b919-28c40161d677", "Software", "2024-02-02T02:00:00Z"},
		{"bace8668-6484-4aee-8922-f7dcd67ac795", "Cloud", "2024-02-02T03:00:00Z"},
		{"25ad3c79-7020-4952-aa43-23b1aa749f41", "Platform", "2024-02-02T18:29:59Z"},
		{"ae93aa35-b61e-4209-a533-f9048d2024d4", "Frontend", "2024-02-02T18:30:00Z"},
	} {
		update := ""
		if i%2 == 0 {
			update = `,"updatedAt":"` + job.stamp + `"`
		}
		role := strings.ToLower(job.role)
		rows = append(rows, fmt.Sprintf(format, job.id, job.role, role, role, job.stamp, update))
	}
	return quillList(strings.Join(rows, ","))
}

func TestPartialJSONBulkCreation(t *testing.T) {
	stage := "ordinary crawl"
	defer func() {
		if t.Failed() {
			fmt.Printf("::error title=%s::Bulk creation regression during %s\n", t.Name(), stage)
		}
	}()
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	b, options, body, calls := quillReader(t, st)
	original := bulkJobs()
	body.Store(original)
	if result, err := crawl.Run(ctx, options()); err != nil || result.New != 6 || calls.Load() != 1 {
		t.Fatal(result, err)
	}
	check := func(query string) {
		t.Helper()
		var ok bool
		if err := db.QueryRow(ctx, query).Scan(&ok); err != nil || !ok {
			t.Fatal(stage, err)
		}
	}
	stage = "ordinary conversion and storage"
	check(`SELECT count(DISTINCT j.id)=6 AND bool_and(s.requisition_id='' AND s.apply_url_norm=''
 AND s.apply_url=b.tenant AND j.apply_url=b.tenant AND s.source_title=j.title
 AND s.content_hash=j.content_hash AND octet_length(j.content_hash)=32
 AND s.source_locations=j.locations AND cardinality(j.locations)>0
 AND EXISTS(SELECT FROM jobs.job_skills WHERE job_id=j.id)
 AND s.source_posted_at=j.posted_at AND j.date_fact=s.date_fact
 AND j.date_fact->>'source'='careerpage.createdAt' AND j.date_fact->>'creation'='true'
 AND q.posted_on=(j.posted_at AT TIME ZONE 'UTC')::date)
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id JOIN jobs.boards b ON b.id=s.board_id
 JOIN jobs.job_search q ON q.job_id=j.id`)
	// Simulate 048 only after the unmodified ingestion path has stored
	// both clocks, identities, normalized content and extracted skills.
	if _, err := db.Exec(ctx, `UPDATE jobs.jobs SET date_fact=NULL;
 UPDATE jobs.job_sources SET date_fact=NULL;
 INSERT INTO jobs.legacy_source_dates SELECT id,board_id,source_job_id,source_posted_at,
 '{"kind":"first_seen","source":"legacy.careerpage.json","precision":"instant"}' FROM jobs.job_sources;
 INSERT INTO jobs.legacy_job_dates SELECT id,company_id,posted_at,
 '{"kind":"first_seen","source":"legacy.careerpage.json","precision":"instant"}' FROM jobs.jobs`); err != nil {
		t.Fatal(err)
	}
	stage = "withheld before opt-in"
	check(`SELECT count(*)=6 AND bool_and(date_kind='first_seen' AND effective_posted_at IS NULL)
 FROM jobs.published_job_dates`)
	snapshot := func() string {
		t.Helper()
		var state string
		err := db.QueryRow(ctx, `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(b) ORDER BY id) FROM jobs.boards b),
 (SELECT jsonb_agg(to_jsonb(j)-'date_fact' ORDER BY id) FROM jobs.jobs j),
 (SELECT jsonb_agg(to_jsonb(s)-'date_fact' ORDER BY id) FROM jobs.job_sources s),
 (SELECT jsonb_agg(to_jsonb(q) ORDER BY job_id) FROM jobs.job_search q),
 (SELECT jsonb_agg(id ORDER BY id) FROM jobs.published_jobs))::text`).Scan(&state)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	initial := snapshot()
	defaultRows, err := crawl.PublicationBatch(ctx, st, options(), b, 1, 0, 6, true)
	if err != nil || len(defaultRows) != 6 {
		t.Fatal(defaultRows, err)
	}
	for _, r := range defaultRows {
		if r.Eligible() || r.Status != "partial_list" {
			t.Fatal("default accepted incomplete evidence", r)
		}
	}
	stage = "five independently eligible canonical creations"
	rows, token, err := crawl.PartialJSONPublication(ctx, st, options(), b, 1, 0, 6, false, "")
	if err != nil || len(rows) != 6 || len(token) != 64 {
		t.Fatal(rows, err)
	}
	for _, r := range rows {
		if r.Stored == nil {
			t.Fatal("lost raw stamp")
		}
		if r.Stored.UTC().Format(time.RFC3339) == "2024-02-02T18:30:00Z" {
			if r.Eligible() || r.EffectiveKind != "first_seen" {
				t.Fatal("next IST day voted", r)
			}
			continue
		}
		if r.Status != "verify_legacy" || r.EffectiveKind != "online_since" || !r.CreationCluster || r.CreationVotes != 5 ||
			r.Fact == nil || !r.Fact.Creation || r.Fact.Kind != "online_since" || r.Fact.Date != "2024-02-02" ||
			r.Proposed == nil || r.SourceDate == nil || !r.Proposed.Equal(*r.Stored) || !r.Proposed.Equal(*r.SourceDate) {
			fmt.Printf("::error title=%s::Stored job %d expected verify_legacy online_since with five votes, got %s %s with %d votes\n", t.Name(), r.JobID, r.Status, r.EffectiveKind, r.CreationVotes)
			t.Fatal(r)
		}
	}

	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	review := func(limit int, replay string) ([]store.PublicationRow, string) {
		t.Helper()
		before := calls.Load()
		got, digest, err := crawl.PartialJSONPublication(ctx, st, options(), b, 1, 0, limit, replay != "", replay)
		if err != nil || len(got) != limit || calls.Load() != before+1 || len(digest) != 64 {
			t.Fatal(stage, got, err)
		}
		return got, digest
	}
	refuse := func(limit int) {
		t.Helper()
		got, digest := review(limit, "")
		for _, r := range got {
			if r.Eligible() || r.EffectiveKind != "first_seen" || r.BatchID != 0 {
				t.Fatal("short group", r)
			}
		}
		if digest == token {
			t.Fatal("review did not bind the changed window")
		}
	}
	stage = "four selected jobs cannot use another stored vote"
	exec(`UPDATE jobs.jobs SET date_fact='{"kind":"posted","source":"careerpage.createdAt","creation":true,"precision":"instant","date":"2024-02-02"}'
 WHERE id=5`)
	refuse(4)
	exec("UPDATE jobs.jobs SET date_fact=NULL WHERE id=5")
	stage = "changed requirements break the group"
	body.Store(strings.Replace(original, "Experience with SQL", "Experience with Java", 1))
	refuse(6)
	if _, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 1, 0, 6, true, token); err == nil {
		t.Fatal("accepted changed response")
	}
	body.Store(original)
	stage = "stored skills and locations"
	var removed int32
	if err := db.QueryRow(ctx, `DELETE FROM jobs.job_skills WHERE job_id=1 AND skill_id=
 (SELECT min(skill_id) FROM jobs.job_skills WHERE job_id=1) RETURNING skill_id`).Scan(&removed); err != nil {
		t.Fatal(err)
	}
	refuse(6)
	if _, err := db.Exec(ctx, "INSERT INTO jobs.job_skills(job_id,skill_id) VALUES(1,$1)", removed); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE jobs.jobs SET locations=ARRAY['Mumbai'] WHERE id=1;
 UPDATE jobs.job_sources SET source_locations=ARRAY['Mumbai'] WHERE id=1`)
	refuse(6)
	exec(`UPDATE jobs.jobs SET locations=ARRAY['Pune'] WHERE id=1;
 UPDATE jobs.job_sources SET source_locations=ARRAY['Pune'] WHERE id=1`)
	stage = "source discovery"
	exec("UPDATE jobs.job_sources SET first_seen_at=first_seen_at-interval '5000 days' WHERE id=1")
	refuse(6)
	exec("UPDATE jobs.job_sources SET first_seen_at=first_seen_at+interval '5000 days' WHERE id=1")
	stage = "canonical discovery and canonical snapshot"
	exec("UPDATE jobs.jobs SET first_seen_at=posted_at-interval '1 microsecond' WHERE id=1")
	refuse(6)
	if _, err := db.Exec(ctx, "UPDATE jobs.jobs SET first_seen_at=$1 WHERE id=1", rows[0].FirstSeen); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE jobs.legacy_job_dates SET stamp=stamp+interval '1 microsecond' WHERE job_id=1")
	// With a missing snapshot the raw canonical stamp is still legacy.
	got, _ := review(6, "")
	for _, r := range got {
		if r.Eligible() {
			t.Fatal("missing job snapshot", r)
		}
	}
	exec("UPDATE jobs.legacy_job_dates SET stamp=stamp-interval '1 microsecond' WHERE job_id=1")
	stage = "source snapshot changed while replay waited for the job writer"
	writer, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = writer.Rollback(ctx) }()
	if _, err := writer.Exec(ctx, `SELECT pg_advisory_xact_lock(247,13);
 UPDATE jobs.legacy_source_dates SET stamp=stamp+interval '1 microsecond' WHERE source_id=1`); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := crawl.PartialJSONPublication(ctx, st, options(), b, 1, 0, 6, true, token)
		done <- err
	}()
	var waiting bool
	for range 400 {
		if err := writer.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pg_locks WHERE locktype='advisory'
 AND classid=247 AND objid=13 AND NOT granted)`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err := writer.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !waiting || err == nil || !strings.Contains(err.Error(), "publication review changed") {
		t.Fatal("stale replay", waiting, err)
	}
	refuse(6)
	exec("UPDATE jobs.legacy_source_dates SET stamp=stamp-interval '1 microsecond' WHERE source_id=1")
	check(`SELECT count(*)=6 AND bool_and(j.date_fact IS NULL AND s.date_fact IS NULL)
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id`)

	stage = "apply"
	applied, _ := review(6, token)
	batch := applied[0].BatchID
	if snapshot() != initial || batch == 0 || applied[4].BatchID != batch || applied[5].BatchID != 0 {
		t.Fatal("write set", applied)
	}
	bounds := func(n int, clustered bool) {
		t.Helper()
		check(fmt.Sprintf(`SELECT count(*)=%d AND bool_and(d.date_kind='online_since' AND d.date_value='2024-02-02'
 AND d.creation_cluster=%t AND d.date_source='careerpage.createdAt' AND d.raw_posted_at=j.posted_at
 AND j.date_fact IS NOT NULL AND s.date_fact IS NOT NULL AND j.date_fact=s.date_fact AND j.date_fact->>'kind'='online_since' AND j.date_fact->>'creation'='true'
 AND s.source_posted_at=j.posted_at AND q.posted_on=(j.posted_at AT TIME ZONE 'UTC')::date
 AND d.effective_posted_at IS NULL AND d.publication_instant IS NULL
 AND NOT d.posted_within_eligible AND NOT d.freshness_eligible AND NOT d.newness_eligible)
 FROM jobs.published_job_dates d JOIN jobs.jobs j ON j.id=d.id JOIN jobs.job_sources s ON s.job_id=j.id
 JOIN jobs.job_search q ON q.job_id=j.id WHERE j.id BETWEEN 1 AND %d`, n, clustered, n))
	}
	bounds(5, true)
	check("SELECT date_kind='first_seen' FROM jobs.published_job_dates WHERE id=6")
	stage = "fresh replay"
	_, fresh := review(6, "")
	repeated, _ := review(6, fresh)
	for _, r := range repeated[:5] {
		if r.Status != "unchanged" || r.BatchID != 0 || r.EffectiveKind != "online_since" {
			t.Fatal("reconfirmation", r)
		}
	}
	stage = "atomic stale undo"
	exec("UPDATE jobs.job_search SET posted_on=NULL WHERE job_id=5")
	if _, err := st.UndoPublication(ctx, 1, batch); err == nil {
		t.Fatal("accepted stale search day")
	}
	exec("UPDATE jobs.job_search SET posted_on='2024-02-02' WHERE job_id=5")
	bounds(5, true)
	stage = "restore the withheld state"
	if n, err := st.UndoPublication(ctx, 1, batch); err != nil || n != 5 || snapshot() != initial {
		t.Fatal(n, err)
	}
	check(`SELECT count(*)=6 AND bool_and(j.date_fact IS NULL AND s.date_fact IS NULL AND d.date_kind='first_seen'
 AND d.effective_posted_at IS NULL AND s.source_posted_at=j.posted_at)
 FROM jobs.published_job_dates d JOIN jobs.jobs j ON j.id=d.id JOIN jobs.job_sources s ON s.job_id=j.id`)
	stage = "ordinary repeat"
	review(6, token)
	if _, err := crawl.Run(ctx, options()); err != nil {
		t.Fatal(err)
	}
	bounds(5, true)
	// A genuine publication on one job removes a vote without expiry
	// credit. Re-observe the four remaining creations outside the cluster.
	stage = "ordinary repeat after losing a vote"
	body.Store(strings.Replace(original, `"createdAt":"2024-02-02T18:29:59Z"`, `"publishedAt":"2024-02-02T18:29:59Z"`, 1))
	for range 2 {
		if _, err := crawl.Run(ctx, options()); err != nil {
			t.Fatal(err)
		}
		bounds(4, false)
	}
	stage = "changed creation clock cannot promote a bound"
	body.Store(strings.ReplaceAll(body.Load().(string), "2024-02-01T18:30:00Z", "2024-02-01T18:29:59Z"))
	if _, err := crawl.Run(ctx, options()); err != nil {
		t.Fatal(err)
	}
	bounds(4, false)
}
