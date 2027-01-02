package store_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// Stop at the writer boundary. Use real classification, extraction and
// conversion against the local Quill server, without running a 048 writer.
type sharedCapture struct {
	crawl.Applier
	input store.ApplyInput
}

func (c *sharedCapture) ApplyBoard(_ context.Context, in store.ApplyInput) (store.ApplyResult, error) {
	c.input = in
	return store.ApplyResult{}, nil
}

const sharedInstant = "2024-02-01T18:30:00.123456Z"

func sharedKey(i int) string {
	return fmt.Sprintf("1cf937b2-b205-43b6-a184-300d372014%02d", i)
}

type sharedStudy struct {
	original, review string
	keys             []string
	controls         [4]string
	changed          []string
	short            string
}

func sharedJobs() (jobs, keys []string) {
	for i, role := range []string{"Backend", "Data", "Software", "Cloud", "Platform", "Frontend", "DevOps",
		"React", "Android", "Full Stack", "Site Reliability"} {
		slug := strings.ReplaceAll(strings.ToLower(role), " ", "-")
		keys = append(keys, sharedKey(i))
		jobs = append(jobs, fmt.Sprintf(`{"id":"%s","title":"%s Engineer","department":"Engineering",
			"location":"Pune","description":"Develop %s services in Python for order fulfilment.",
			"requirements":"Experience with SQL","jobType":"Full-time","slug":"%s-engineer",
			"benefits":"Health insurance","salaryRange":"INR 12-16 lakh","status":"ACTIVE",
			"isActive":true,"closingDate":null,"deletedAt":null,"createdById":null,"createdAt":"%s"}`,
			sharedKey(i), role, slug, slug, sharedInstant))
	}
	return jobs, keys
}

func TestSharedPreviewCutover(t *testing.T) {
	jobs, keys := sharedJobs()
	original := quillList(strings.Join(jobs, ","))
	// Two lookalikes and two absent IDs. Reverse the proven rows to prevent
	// positional matches against the source cursor.
	jobs[7] = strings.Replace(jobs[7], "Python", "Java", 1)
	jobs[8] = strings.Replace(jobs[8], "{", `{"unknown":null,`, 1)
	jobs = jobs[:9]
	slices.Reverse(jobs[:7])
	review := quillList(strings.Join(jobs, ","))
	runSharedStudy(t, sharedStudy{
		original: original, review: review, keys: keys,
		controls: [4]string{"shared_review", "shared_review", "missing", "missing"},
		changed: []string{
			strings.Replace(review, "backend services", "backend APIs", 1),
			strings.Replace(review, "00.123456Z", "00.123457Z", 1),
			strings.Replace(review, "Java", "Rust", 1),
		},
	})
}

func runSharedStudy(t *testing.T, study sharedStudy) {
	t.Helper()
	ctx := t.Context()
	st, db := store.SharedPreview047(t)
	b, options, body, calls := quillReader(t, st)
	body.Store(study.original)
	capture := &sharedCapture{Applier: st}
	opt := options()
	opt.Applier = capture
	result, err := crawl.Run(ctx, opt)
	in := capture.input
	if err != nil || calls.Load() != 1 || !in.Truncated || len(in.Postings) != 11 {
		t.Fatal("047 conversion", result, err)
	}
	slices.SortFunc(in.Postings, func(a, b store.Posting) int {
		return slices.Index(study.keys, a.SourceJobID) - slices.Index(study.keys, b.SourceJobID)
	})
	for i, p := range in.Postings {
		if p.SourceJobID != study.keys[i] {
			t.Fatalf("047 key %d: got %q, want %q", i, p.SourceJobID, study.keys[i])
		}
	}
	store.InsertShared047(t, st, in)
	board := in.BoardID
	check := func(stage, sql string, args ...any) {
		t.Helper()
		var ok bool
		if err := db.QueryRow(ctx, sql, args...).Scan(&ok); err != nil || !ok {
			t.Fatalf("%s failed: %v", stage, err)
		}
	}
	check("047 before migration", `SELECT max(version)='047' AND to_regclass('jobs.legacy_job_dates') IS NULL
		AND to_regclass('jobs.legacy_source_dates') IS NULL FROM jobs.schema_migrations`)
	// Compare every predecessor field, including hashes, discovery, validators,
	// source confirmation and the raw UTC search day, across the whole cycle.
	base := func() string {
		t.Helper()
		var state string
		err := db.QueryRow(ctx, `SELECT jsonb_build_array(
			(SELECT jsonb_agg(b ORDER BY id) FROM jobs.boards b),
			(SELECT jsonb_agg(CASE WHEN to_jsonb(j)->>'place_line' IS NULL AND to_jsonb(j)->>'wide_city' IS NULL
                THEN to_jsonb(j)-'date_fact'-'place_line'-'wide_city' ELSE to_jsonb(j)-'date_fact' END ORDER BY id) FROM jobs.jobs j),
			(SELECT jsonb_agg(to_jsonb(s)-'date_fact' ORDER BY id) FROM jobs.job_sources s),
			(SELECT jsonb_agg(q ORDER BY job_id) FROM jobs.job_search q),
			(SELECT jsonb_agg(k ORDER BY job_id,skill_id) FROM jobs.job_skills k),
			(SELECT jsonb_agg(CASE WHEN to_jsonb(p)->>'place_line' IS NULL
                THEN to_jsonb(p)-'place_line' ELSE to_jsonb(p) END ORDER BY id) FROM jobs.published_jobs p),
			(SELECT jsonb_agg(m ORDER BY id) FROM jobs.published_matching_jobs m),
			(SELECT jsonb_agg(r ORDER BY id) FROM jobs.published_ready_matching_jobs r))::text`).Scan(&state)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	check("047 distinct jobs and shared raw instant", `SELECT count(*)=11 AND count(DISTINCT j.id)=11
		AND count(DISTINCT j.title)=11 AND count(DISTINCT s.source_job_id)=11
		AND bool_and((s.board_id=$1 AND s.id=j.id+90 AND s.source_title=j.title AND s.content_hash=j.content_hash
			AND octet_length(j.content_hash)=32 AND s.source_locations=j.locations AND j.locations='{Pune}'
			AND s.apply_url=$2 AND j.apply_url=$2 AND s.apply_url_norm='' AND s.requisition_id=''
			AND j.posted_at=$3::text::timestamptz AND s.source_posted_at=j.posted_at AND q.posted_on='2024-02-01'
			AND j.first_seen_at='2024-05-01 18:30Z' AND s.first_seen_at='2024-05-02 08:00Z') IS TRUE)
		FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id`,
		board, b.Tenant, sharedInstant)
	// Check each view separately, including the stale control. An inner
	// join could conceal a leak in just one of the matching projections.
	var mismatches string
	err = db.QueryRow(ctx, `SELECT coalesce(string_agg(format(
		'%s unsure=%s card=%s matching=%s ready=%s',j.title,j.tech_unsure,p.id,m.id,r.id),', '),'')
		FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
		LEFT JOIN jobs.published_jobs p ON p.id=j.id
		LEFT JOIN jobs.published_matching_jobs m ON m.id=j.id
		LEFT JOIN jobs.published_ready_matching_jobs r ON r.id=j.id
		WHERE (CASE WHEN j.id=21 THEN p.id IS NULL AND m.id IS NULL AND r.id IS NULL
			ELSE p.posted_at=j.posted_at AND p.listed_at=j.posted_at AND p.last_checked_at=s.last_seen_at
				AND m.posted_at=j.posted_at AND r.posted_at=j.posted_at END) IS NOT TRUE`).Scan(&mismatches)
	if err != nil || mismatches != "" {
		t.Errorf("047 visibility: %s (error %v)", mismatches, err)
	}
	check("047 public counts", `SELECT (SELECT count(*) FROM jobs.published_jobs)=10
		AND (SELECT count(*) FROM jobs.published_matching_jobs)=10
		AND (SELECT count(*) FROM jobs.published_ready_matching_jobs)=10`)
	before := base()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	check("migration reached 048 or later", `SELECT max(version)>='048' FROM jobs.schema_migrations`)
	check("048 captured both histories", `SELECT (SELECT count(*) FROM jobs.legacy_source_dates)=11 AND (SELECT count(*) FROM jobs.legacy_job_dates)=11
		AND count(*)=11 AND bool_and((ls.fact=lj.fact AND lj.fact->>'kind'='first_seen'
			AND lj.fact->>'source'='legacy.careerpage.json' AND lj.fact->>'precision'='instant') IS TRUE)
		FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
		JOIN jobs.legacy_source_dates ls ON ls.source_id=s.id AND ls.source_key=s.source_job_id
			AND ls.board_id=s.board_id AND ls.stamp=s.source_posted_at
		JOIN jobs.legacy_job_dates lj ON lj.job_id=j.id AND lj.company_id=j.company_id AND lj.stamp=j.posted_at`)
	history := func() string {
		t.Helper()
		var state string
		if err := db.QueryRow(ctx, `SELECT jsonb_build_array(
			(SELECT jsonb_agg(l ORDER BY source_id,stamp) FROM jobs.legacy_source_dates l),
			(SELECT jsonb_agg(l ORDER BY job_id,stamp) FROM jobs.legacy_job_dates l))::text`).Scan(&state); err != nil {
			t.Fatal(err)
		}
		return state
	}
	captured := history()
	// Logical equality alone would miss a redundant UPDATE of a refused
	// identity. Compare tuple versions on all rows until the genuine apply,
	// and on the four controls throughout apply and undo.
	versions := func(first int) string {
		t.Helper()
		var state string
		err := db.QueryRow(ctx, `SELECT jsonb_agg(jsonb_build_array(j.id,j.xmin::text,s.xmin::text,q.xmin::text)
			ORDER BY j.id)::text FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
			JOIN jobs.job_search q ON q.job_id=j.id WHERE j.id >= $1`, first).Scan(&state)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	initial, controls := versions(11), versions(18)
	assertState := func(stage string, batch int64) {
		t.Helper()
		if versions(18) != controls {
			t.Fatalf("%s rewrote an unproven job, source or search row", stage)
		}
		if base() != before || history() != captured {
			t.Fatalf("%s changed predecessor data, visibility or cutover history", stage)
		}
		check(stage+" facts and undo", `SELECT count(*)=11 AND bool_and((CASE WHEN $1::bigint>0 AND j.id BETWEEN 11 AND 17
			THEN j.date_fact=s.date_fact AND j.date_fact @> '{"kind":"online_since","source":"careerpage.createdAt",
				"precision":"instant","date":"2024-02-02","creation":true}'
				AND u.batch_id=$1 AND u.board_id=s.board_id AND u.job_id=j.id AND u.source_key=s.source_job_id
				AND u.source_hash=s.content_hash AND u.first_seen=j.first_seen_at AND u.new_fact=j.date_fact
				AND u.old_job_fact IS NULL AND u.old_source_fact IS NULL AND u.new_stamp=j.posted_at
				AND u.old_job=j.posted_at AND u.old_source=s.source_posted_at AND u.old_search='2024-02-01'
			ELSE j.date_fact IS NULL AND s.date_fact IS NULL AND u.source_id IS NULL END) IS TRUE)
			AND (SELECT count(*) FROM jobs.publication_undo)=CASE WHEN $1>0 THEN 7 ELSE 0 END
			AND NOT EXISTS (SELECT FROM jobs.expired_creation_counts)
			AND (SELECT coalesce(sum(votes),0) FROM jobs.creation_day_counts)=CASE WHEN $1>0 THEN 7 ELSE 0 END
			FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id LEFT JOIN jobs.publication_undo u ON u.source_id=s.id`, batch)
		check(stage+" publication", `SELECT count(*)=10 AND count(DISTINCT d.id)=10 AND bool_and((
			d.id BETWEEN 11 AND 20 AND d.raw_posted_at=j.posted_at AND d.first_seen_at=j.first_seen_at
			AND d.publication_instant IS NULL AND d.effective_posted_at IS NULL AND d.date_precision='instant'
			AND NOT d.approximate AND NOT d.after_first_seen AND NOT d.posted_within_eligible
			AND NOT d.freshness_eligible AND NOT d.newness_eligible
			AND CASE WHEN $1 AND d.id<=17 THEN d.creation_cluster AND d.date_kind='online_since'
				AND d.date_source='careerpage.createdAt' AND d.date_value='2024-02-02'
			ELSE NOT d.creation_cluster AND d.date_kind='first_seen'
				AND d.date_source='first_seen_at' AND d.date_value='2024-05-02' END) IS TRUE)
			FROM jobs.published_job_dates d JOIN jobs.jobs j ON j.id=d.id`, batch > 0)
	}
	assertState("cutover", 0)
	body.Store(study.review)
	rows, err := crawl.PublicationBatch(ctx, st, options(), b, board, 0, 40, true)
	if err != nil || len(rows) != 11 {
		t.Fatal("ordinary review", len(rows), err)
	}
	for _, r := range rows {
		if !r.PartialList || r.Eligible() || r.BatchID != 0 || r.EffectiveKind != "first_seen" {
			t.Fatal("ordinary partial review", r)
		}
	}
	assertState("default refusal", 0)

	window := func(token string) ([]store.PublicationRow, string) {
		t.Helper()
		start := calls.Load()
		got, digest, err := crawl.PartialJSONPublication(ctx, st, options(), b, board, 0, 40, token != "", token)
		if err != nil || len(got) != 11 || calls.Load() != start+1 || len(digest) != 64 {
			t.Fatal("partial JSON", len(got), calls.Load()-start, err)
		}
		return got, digest
	}
	verify := func(rows []store.PublicationRow, batch int64, short bool) {
		t.Helper()
		for i, r := range rows {
			if !r.PartialList || r.BoardID != board || r.JobID != int64(11+i) || r.SourceID != int64(101+i) ||
				r.SourceJobID != study.keys[i] || r.ApplyNorm != "" || r.Stored == nil || r.SourceDate == nil ||
				r.Stored.UTC().Format(time.RFC3339Nano) != sharedInstant || !r.Stored.Equal(*r.SourceDate) ||
				r.LegacyReview != "legacy.careerpage.json" {
				t.Fatal("identity or raw date", r)
			}
			if i >= 7 || short {
				want := "shared_review"
				if i >= 7 {
					want = study.controls[i-7]
				} else if i < 4 {
					want = "insufficient_evidence"
				}
				if r.Status != want || r.Eligible() || r.BatchID != 0 || r.CreationCluster || r.CreationVotes != 0 ||
					r.EffectiveKind != "first_seen" || r.Proposed != nil || r.Fact != nil {
					t.Fatalf("job %d: want %s without proof, got %+v", r.JobID, want, r)
				}
				continue
			}
			if !r.Eligible() || r.Status != "verify_legacy" || r.BatchID != batch || r.Proposed == nil ||
				!r.Proposed.Equal(*r.Stored) || !r.CreationCluster || r.CreationVotes != 7 || r.EffectiveKind != "online_since" ||
				r.Fact == nil || !r.Fact.Creation || r.Fact.Kind != "online_since" || r.Fact.Date != "2024-02-02" ||
				r.Fact.Precision != "instant" || r.Fact.Source != "careerpage.createdAt" || r.Fact.Approximate ||
				r.Evidence != "careerpage.createdAt" || r.MatchedEdit {
				t.Fatalf("job %d: status=%s kind=%s votes=%d fact=%+v batch=%d", r.JobID, r.Status, r.EffectiveKind, r.CreationVotes, r.Fact, r.BatchID)
			}
		}
	}
	preview, token := window("")
	verify(preview, 0, false)
	assertState("preview", 0)
	for i, changed := range study.changed {
		if changed == study.review {
			t.Fatalf("stale replay %d did not change the response", i)
		}
		body.Store(changed)
		got, digest, err := crawl.PartialJSONPublication(ctx, st, options(), b, board, 0, 40, true, token)
		if err == nil || !strings.Contains(err.Error(), "publication review changed") || len(got) != 0 || digest != "" {
			t.Fatal("changed evidence", i, len(got), err)
		}
		assertState("rejected replay", 0)
	}
	if study.short != "" {
		body.Store(study.short)
		refused, shortToken := window("")
		verify(refused, 0, true)
		assertState("four proven preview", 0)
		replayed, digest := window(shortToken)
		if digest != shortToken || digest == token {
			t.Fatal("review did not bind the four-job group")
		}
		verify(replayed, 0, true)
		assertState("four proven reviewed apply", 0)
	}
	body.Store(study.review)
	if versions(11) != initial {
		t.Fatal("preview or refused replay rewrote a job, source or search row")
	}
	if study.short != "" {
		// Keep the reviewed bytes identical. Only the source discovery
		// clock now contradicts one of the seven matching clock pairs.
		setDiscovery := func(at time.Time) {
			t.Helper()
			tag, err := db.Exec(ctx, `UPDATE jobs.job_sources SET first_seen_at=$1
				WHERE id=$2 AND board_id=$3 AND source_job_id=$4`,
				at, preview[0].SourceID, board, preview[0].SourceJobID)
			if err != nil || tag.RowsAffected() != 1 {
				t.Fatal("change source discovery", tag, err)
			}
		}
		var discovery time.Time
		if err := db.QueryRow(ctx, "SELECT first_seen_at FROM jobs.job_sources WHERE id=$1",
			preview[0].SourceID).Scan(&discovery); err != nil {
			t.Fatal(err)
		}
		setDiscovery(preview[0].Stored.Add(-time.Microsecond))
		changedBase, changedVersions := base(), versions(11)
		revised, revisedToken := window("")
		if revisedToken == token || revised[0].Status != "after_first_seen" || revised[0].Eligible() ||
			revised[0].EffectiveKind != "first_seen" || revised[0].CreationVotes != 0 {
			t.Fatal("creation after source discovery", revised[0])
		}
		for _, r := range revised[1:7] {
			if !r.Eligible() || r.CreationVotes != 6 || r.EffectiveKind != "online_since" {
				t.Fatal("remaining UUID evidence", r)
			}
		}
		got, digest, err := crawl.PartialJSONPublication(ctx, st, options(), b, board, 0, 40, true, token)
		if err == nil || !strings.Contains(err.Error(), "publication review changed") || len(got) != 0 ||
			digest != "" || base() != changedBase || versions(11) != changedVersions {
			t.Fatal("stale source discovery replay", len(got), err)
		}
		setDiscovery(discovery)
		assertState("restored source discovery", 0)
	}
	applied, replay := window(token)
	batch := applied[0].BatchID
	if replay != token || batch <= 0 {
		t.Fatal("review or batch mismatch")
	}
	verify(applied, batch, false)
	assertState("reviewed apply", batch)
	if n, err := st.UndoPublication(ctx, board, batch); err != nil || n != 7 {
		t.Fatal("undo", n, err)
	}
	assertState("undo", 0)
	restored, again := window("")
	verify(restored, 0, false)
	if again != token {
		t.Fatal("undo changed the review basis")
	}
	assertState("restored preview", 0)
}
