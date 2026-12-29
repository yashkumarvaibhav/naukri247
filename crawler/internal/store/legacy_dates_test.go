package store

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

// Simulate the old writer, including coexisting sources and a source date
// updated independently from its canonical date. All records are invented.
func legacyDates(t *testing.T) *Store {
	t.Helper()
	return migrateDateFixture(t, `
 INSERT INTO jobs.companies(name,domain) VALUES ('Quill Orchard','quill.test');
 INSERT INTO jobs.boards(company_id,platform,token,site,tenant) VALUES
 (1,'greenhouse','quill','',''),(1,'lever','quill','',''),
 (1,'careerpage','https://quill.test/careers','json','https://quill.test/jobs'),
 (1,'careerpage','https://quill.test/careers','page',''),
 (1,'ashby','quill','',''),(1,'lever','other','','');
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,content_hash,description_hash,posted_at,first_seen_at,apply_url)
 SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}','x','x',
 CASE WHEN i IN (2,15) THEN '2024-02-01 18:29:59Z'::timestamptz
 WHEN i=16 THEN '2024-02-01 18:30:00.000123Z'::timestamptz
 ELSE '2024-02-01 18:30:00Z'::timestamptz END,
 '2024-05-01 18:30:00Z','https://quill.test/jobs/'||i FROM generate_series(1,16) i;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,content_hash,source_posted_at,first_seen_at,last_seen_at)
 SELECT id,CASE WHEN id IN (1,2,3) THEN 1 WHEN id IN (4,5) THEN 3 WHEN id=6 THEN 4 WHEN id IN (14,15) THEN 5 ELSE 2 END,
 id::text AS source_key,title,apply_url,apply_url,'x',CASE WHEN id=12 THEN posted_at+interval '1 day' ELSE posted_at END,first_seen_at,now()
 FROM jobs.jobs AS j ORDER BY j.id;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,content_hash,source_posted_at,last_seen_at)
 SELECT id,CASE WHEN id=7 THEN 6 ELSE 5 END,'other-'||id,title,apply_url,apply_url,'x',posted_at,now()
 FROM jobs.jobs WHERE id IN (3,7,13);
 INSERT INTO jobs.job_search(job_id,subdomains,job_type,work_mode,fresher_friendly,posted_on)
 SELECT id,subdomains,job_type,work_mode,false,(posted_at AT TIME ZONE 'UTC')::date FROM jobs.jobs;`)
}

func migrateDateFixture(t *testing.T, fixture string) *Store {
	t.Helper()
	ctx := t.Context()
	st := testStore(t)
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	installMigrationFixture(t, ctx, st, slices.DeleteFunc(names, func(n string) bool { return n[:3] > "047" }))
	_, err = st.pool.Exec(ctx, fixture)
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) {
			fmt.Printf("::error title=%s::Synthetic setup SQLSTATE %s at position %d\n", t.Name(), pg.Code, pg.Position)
		}
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return st
}

func expectLegacy(t *testing.T, st *Store, id int, kind, day string, usable, cluster bool) {
	t.Helper()
	var ok bool
	err := st.pool.QueryRow(t.Context(), `SELECT d.date_kind=$2 AND d.date_value::text=$3 AND d.creation_cluster=$4
 AND (d.effective_posted_at IS NOT NULL)=$5 AND d.newness_eligible=$5 AND d.posted_within_eligible=$5 AND d.freshness_eligible=$5
 AND (d.publication_instant IS NULL OR d.publication_instant=d.raw_posted_at)
 AND (d.date_kind<>'first_seen' OR (d.date_source='first_seen_at' AND d.publication_instant IS NULL))
 AND d.raw_posted_at=j.posted_at AND d.first_seen_at=j.first_seen_at
 FROM jobs.published_job_dates d JOIN jobs.jobs j ON d.id=j.id WHERE j.id=$1`, id, kind, day, cluster, usable).Scan(&ok)
	if err != nil || !ok {
		fmt.Printf("::error title=%s::Unexpected projection for synthetic identity %d\n", t.Name(), id)
		t.Fatal(id, ok, err)
	}
}

func TestLegacyBeforeFetchAnd304(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	for range 2 {
		for _, i := range []int{1, 2, 4, 5} {
			expectLegacy(t, st, i, "first_seen", "2024-05-02", false, false)
		}
		// Independent supporting source, page mode, mismatched Lever stamp,
		// mixed provenance and non-millisecond precision cannot cast creation votes.
		for _, i := range []int{3, 6, 12, 13, 14, 16} {
			expectLegacy(t, st, i, "posted", "2024-02-02", true, false)
		}
		expectLegacy(t, st, 15, "posted", "2024-02-01", true, false)
		for i := 7; i <= 11; i++ {
			expectLegacy(t, st, i, "online_since", "2024-02-02", false, true)
		}
		var n int
		err := st.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs j JOIN jobs.job_sources s ON j.id=s.job_id
 WHERE j.date_fact IS NOT NULL OR s.date_fact IS NOT NULL OR j.first_seen_at<>'2024-05-01 18:30:00Z'`).Scan(&n)
		if err != nil || n != 0 {
			t.Fatal(n, err)
		}
		for _, id := range []int64{1, 2, 3} {
			if _, err := st.ApplyBoard(ctx, ApplyInput{BoardID: id, CompanyID: 1, NotModified: true}); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestLegacyRecoveryAndUndo(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.Greenhouse, Token: "quill"}
	window := func() []PublicationRow {
		rows, err := st.PublicationWindow(ctx, b, 1, 0, 3)
		if err != nil || len(rows) != 3 {
			t.Fatal(err, len(rows))
		}
		return rows
	}
	propose := func(rows []PublicationRow) {
		for i := range rows {
			r := &rows[i]
			p := platform.Posting{Title: r.title, SourceJobID: r.SourceJobID, ApplyURL: r.ApplyNorm}
			if i == 1 {
				p.OfferDate("published_at", "2024-02-01T18:29:59Z")
			} else {
				p.OfferDate("original.first_published", "2024-03-02")
			}
			r.Assess(b.Platform, p)
		}
		if err := st.PlanPublication(ctx, rows); err != nil {
			t.Fatal(err)
		}
	}
	rows := window()
	propose(rows)
	if !rows[0].Eligible() || !rows[1].Eligible() || rows[2].Eligible() || rows[2].Status != "shared_review" {
		t.Fatal(rows)
	}
	expectLegacy(t, st, 1, "first_seen", "2024-05-02", false, false)
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	expectLegacy(t, st, 1, "posted", "2024-03-02", true, false)
	expectLegacy(t, st, 2, "posted", "2024-02-01", true, false)
	again := window()
	propose(again)
	if again[0].Eligible() || again[1].Eligible() || again[1].StoredFact == nil || again[1].StoredFact.Source != "published_at" {
		t.Fatal(again)
	}
	if n, err := st.UndoPublication(ctx, 1, rows[0].BatchID); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	for _, id := range []int{1, 2} {
		expectLegacy(t, st, id, "first_seen", "2024-05-02", false, false)
	}
}

func TestLegacyLeverProofExpiryAndBoundaries(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.Lever, Token: "quill"}
	rows, err := st.PublicationWindow(ctx, b, 2, 7, 1)
	if err != nil || len(rows) != 1 {
		t.Fatal(err)
	}
	p := platform.Posting{Title: "Engineer 8", SourceJobID: "8", ApplyURL: rows[0].ApplyNorm}
	p.OfferDate("original.firstPublishedAt", "2024-03-01T18:30:00Z")
	rows[0].Assess(b.Platform, p)
	if err := st.PlanPublication(ctx, rows); err != nil || !rows[0].Eligible() || rows[0].CreationCluster {
		t.Fatal(rows, err)
	}
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	expectLegacy(t, st, 7, "posted", "2024-02-02", true, false)
	expectLegacy(t, st, 8, "posted", "2024-03-02", true, false)
	if n, err := st.UndoPublication(ctx, 2, rows[0].BatchID); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	expectLegacy(t, st, 8, "online_since", "2024-02-02", false, true)
	if _, err := st.pool.Exec(ctx, "UPDATE jobs.job_sources SET missed_runs=1 WHERE job_id=8"); err != nil {
		t.Fatal(err)
	}
	if res, err := st.ApplyBoard(ctx, ApplyInput{BoardID: 2, CompanyID: 1, Platform: platform.Lever, Company: b.Company, NotModified: true}); err != nil || res.Expired != 1 {
		t.Fatal(res, err)
	}
	expectLegacy(t, st, 9, "online_since", "2024-02-02", false, true)
	rows, err = st.StoredPublication(ctx, b, 2, 8, 1, false)
	if err != nil || len(rows) != 1 || !rows[0].CreationCluster {
		t.Fatal(rows, err)
	}
}

func TestIndiaDayPreservesLiteralAndInstant(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	in := quillBoard(t, st, platform.Lever)
	var posts []Posting
	for i, raw := range []string{"2024-04-01T18:29:59Z", "2024-04-01T18:30:00Z", "2024-04-01", "2024-04-01T21:30:00"} {
		var src platform.Posting
		src.OfferDate("publishedAt", raw)
		p := quillJob(i+1, fmt.Sprintf("Engineer %d", i))
		p.DateFact, p.PostedAt = src.ResolveDate(time.Time{}), src.PostedAt
		posts = append(posts, p)
	}
	applyQuill(t, st, in, posts...)
	for i, day := range []string{"2024-04-01", "2024-04-02", "2024-04-01", "2024-04-01"} {
		expectLegacy(t, st, i+1, "posted", day, true, false)
		var ok bool
		if err := st.pool.QueryRow(t.Context(), `SELECT raw_posted_at=$2 AND (publication_instant IS NOT NULL)=$3 AND date_period IS NULL FROM jobs.published_job_dates WHERE id=$1`, i+1, posts[i].PostedAt, i < 2).Scan(&ok); err != nil || !ok || posts[i].DateFact.Date != day {
			t.Fatal(i, ok, err)
		}
	}
}

func TestLegacyMatchingAndUnchangedCrawl(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	in := ApplyInput{CompanyID: 1, BoardID: 1, Company: "Quill Orchard", Platform: platform.Greenhouse, Truncated: true}
	post := quillJob(1, "Engineer 1")
	post.ApplyURL = "https://quill.test/jobs/1"
	post.ApplyNorm = post.ApplyURL
	for range 2 {
		applyQuill(t, st, in, post)
		expectLegacy(t, st, 1, "first_seen", "2024-05-02", false, false)
	}
	var proof platform.Posting
	proof.OfferDate("original.first_published", "2024-02-10T18:30:00Z")
	post.PostedAt, post.DateFact = proof.PostedAt, proof.ResolveDate(time.Time{})
	applyQuill(t, st, in, post)
	expectLegacy(t, st, 1, "posted", "2024-02-11", true, false)
	proof = platform.Posting{}
	proof.OfferDate("published_at", "2024-04-01")
	post.PostedAt, post.DateFact = proof.PostedAt, proof.ResolveDate(time.Time{})
	applyQuill(t, st, in, post)
	expectLegacy(t, st, 1, "posted", "2024-02-11", true, false)
	if _, err := st.pool.Exec(ctx, "UPDATE jobs.job_sources SET missed_runs=1 WHERE job_id=3 AND board_id=5"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ApplyBoard(ctx, ApplyInput{BoardID: 5, CompanyID: 1, Platform: platform.Ashby, NotModified: true}); err != nil {
		t.Fatal(err)
	}
	expectLegacy(t, st, 3, "posted", "2024-02-02", true, false)
}

func TestLegacyMixedPreviewAndReproof(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.CareerPage, Token: "https://quill.test/careers", Site: "json", Tenant: "https://quill.test/jobs"}
	rows, err := st.StoredPublication(ctx, b, 3, 0, 2, false)
	if err != nil || len(rows) != 2 || rows[0].Status != "review_legacy" || rows[0].EffectiveKind != "first_seen" {
		t.Fatal(rows, err)
	}
	for i := range rows {
		r := &rows[i]
		p := platform.Posting{Title: r.title, SourceJobID: r.SourceJobID, ApplyURL: r.ApplyNorm}
		if i == 0 {
			p.LegacyDate = r.Stored
			p.OfferDate("postingdate", "2024-03-02")
		} else {
			p.OfferDate("dateposted", "2024-02-01T18:30:00Z")
		}
		r.Assess(b.Platform, p)
		if !r.Eligible() {
			t.Fatal(i, r)
		}
	}
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	expectLegacy(t, st, 4, "posted", "2024-03-02", true, false)
	expectLegacy(t, st, 5, "posted", "2024-02-02", true, false)
	if n, err := st.UndoPublication(ctx, 3, rows[0].BatchID); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	expectLegacy(t, st, 4, "first_seen", "2024-05-02", false, false)
	expectLegacy(t, st, 5, "first_seen", "2024-05-02", false, false)
}

func TestSameStampRecoveryRecordsEvidence(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.Ashby, Token: "quill"}
	rows, err := st.PublicationWindow(ctx, b, 5, 13, 1)
	if err != nil || len(rows) != 1 {
		t.Fatal(err)
	}
	p := platform.Posting{Title: "Engineer 14", SourceJobID: "14"}
	p.OfferDate("ashby.publishedAt", "2024-02-01T18:30:00Z")
	rows[0].Assess(b.Platform, p)
	if !rows[0].Eligible() {
		t.Fatal(rows)
	}
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err = st.pool.QueryRow(ctx, `SELECT date_source='ashby.publishedAt' AND date_precision='instant' AND publication_instant=raw_posted_at FROM jobs.published_job_dates WHERE id=14`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if n, err := st.UndoPublication(ctx, 5, rows[0].BatchID); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	expectLegacy(t, st, 14, "posted", "2024-02-02", true, false)
}

func TestLegacyEditComparisonRequiresExactProof(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.CareerPage, Token: "https://quill.test/careers", Site: "json", Tenant: "https://quill.test/jobs"}
	window := func() []PublicationRow {
		rows, err := st.PublicationWindow(ctx, b, 3, 0, 1)
		if err != nil || len(rows) != 1 {
			t.Fatal(err)
		}
		return rows
	}
	rows := window()
	r := &rows[0]
	p := platform.Posting{Title: r.title, SourceJobID: r.SourceJobID, ApplyURL: r.ApplyNorm}
	wrong := r.Stored.Add(time.Second)
	p.LegacyDate = &wrong
	r.Assess(b.Platform, p)
	if r.Eligible() || r.Status != "review_legacy" {
		t.Fatal(r)
	}
	p.LegacyDate = r.Stored
	r.Assess(b.Platform, p)
	if !r.Eligible() || r.Status != "mark_edit" || r.Proposed != nil {
		t.Fatal(r)
	}
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	expectLegacy(t, st, 4, "first_seen", "2024-05-02", false, false)
	again := window()
	again[0].Assess(b.Platform, p)
	if again[0].Eligible() || again[0].Status != "edit_only" {
		t.Fatal(again)
	}
	if n, err := st.UndoPublication(ctx, 3, r.BatchID); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if row := window()[0]; row.StoredFact == nil || row.StoredFact.Source != "legacy.careerpage.json" {
		t.Fatal(row)
	}
}

func TestMigratedLeverAndNewCreationShareOneGroup(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	in := ApplyInput{CompanyID: 1, BoardID: 2, Company: "Quill Orchard", Platform: platform.Lever, Truncated: true}
	// Mixed source with an independently supported posting. A source-only
	// repeat or its later creation must not demote the canonical posting.
	prior := quillJob(13, "Engineer 13")
	prior.ApplyURL = "https://quill.test/jobs/13"
	prior.ApplyNorm = prior.ApplyURL
	for range 2 {
		applyQuill(t, st, in, prior)
		expectLegacy(t, st, 13, "posted", "2024-02-02", true, false)
	}
	// Promote an original at the same timestamp, leaving four creations.
	b := seed.Board{Company: in.Company, Domain: "quill.test", Platform: platform.Lever, Token: "quill"}
	rows, err := st.PublicationWindow(ctx, b, 2, 7, 1)
	if err != nil || len(rows) != 1 {
		t.Fatal(err)
	}
	src := platform.Posting{Title: "Engineer 8", SourceJobID: "8"}
	src.OfferDate("original.firstPublishedAt", "2024-02-01T18:30:00Z")
	rows[0].Assess(in.Platform, src)
	if !rows[0].Eligible() {
		t.Fatal(rows)
	}
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	expectLegacy(t, st, 9, "posted", "2024-02-02", true, false)
	more := quillJob(23, "Engineer 23")
	more.ApplyNorm = more.ApplyURL
	src = platform.Posting{}
	src.OfferDate("lever.createdAt", "2024-02-02T18:29:59Z")
	more.DateFact, more.PostedAt = src.ResolveDate(time.Time{}), src.PostedAt
	for range 2 {
		applyQuill(t, st, in, more)
		expectLegacy(t, st, 8, "posted", "2024-02-02", true, false)
		expectLegacy(t, st, 9, "online_since", "2024-02-02", false, true)
		expectLegacy(t, st, 13, "posted", "2024-02-02", true, false)
	}
	var n int
	if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_job_dates WHERE creation_cluster`).Scan(&n); err != nil || n != 5 {
		t.Fatal(n, err)
	}
}

func TestLegacyLiveJSONProofAndProtectedEarlierDate(t *testing.T) {
	defer publicationFailure(t)
	st := legacyDates(t)
	ctx := t.Context()
	in := ApplyInput{CompanyID: 1, BoardID: 3, Company: "Quill Orchard", Platform: platform.CareerPage, Truncated: true}
	post := quillJob(4, "Engineer 4")
	post.ApplyURL = "https://quill.test/jobs/4"
	post.ApplyNorm = post.ApplyURL
	src := platform.Posting{}
	src.OfferDate("postingdate", "2024-02-15")
	post.PostedAt, post.DateFact = src.PostedAt, src.ResolveDate(time.Time{})
	post.LegacyDate = platform.PublicationTime("2024-02-01T18:30:00Z")
	applyQuill(t, st, in, post)
	expectLegacy(t, st, 4, "posted", "2024-02-15", true, false)
	// The field now coincides with a proved posting. That coincidence
	// must never let an edit displace this earlier verified date.
	post.LegacyDate = post.PostedAt
	src = platform.Posting{}
	src.OfferDate("postingdate", "2024-03-10")
	post.PostedAt, post.DateFact = src.PostedAt, src.ResolveDate(time.Time{})
	applyQuill(t, st, in, post)
	expectLegacy(t, st, 4, "posted", "2024-02-15", true, false)
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.CareerPage, Token: "https://quill.test/careers", Site: "json", Tenant: "https://quill.test/jobs"}
	rows, err := st.PublicationWindow(ctx, b, 3, 0, 1)
	if err != nil || len(rows) != 1 {
		t.Fatal(err)
	}
	src.SourceJobID, src.Title, src.LegacyDate = post.SourceJobID, post.Title, post.LegacyDate
	rows[0].Assess(in.Platform, src)
	if rows[0].Eligible() {
		t.Fatal(rows)
	}
}

func TestEmployerPeriodNeverInventsInstant(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	in := quillBoard(t, st, platform.Lever)
	var posts []Posting
	for i, raw := range []string{"2024-02", "2023", "March 2024"} {
		var src platform.Posting
		src.OfferDate("datePosted", raw)
		p := quillJob(i+1, fmt.Sprintf("Architect %d", i))
		p.DateFact = src.ResolveDate(time.Time{})
		if src.PostedAt != nil || p.DateFact == nil || p.DateFact.Approximate || p.DateFact.ObservedAt != "" {
			t.Fatal(raw, p.DateFact)
		}
		posts = append(posts, p)
	}
	applyQuill(t, st, in, posts...)
	var ok bool
	err := st.pool.QueryRow(t.Context(), `SELECT array_agg(date_period ORDER BY id)=ARRAY['2024-02','2023','2024-03']
 AND bool_and(date_kind='posted' AND date_value IS NULL AND raw_posted_at IS NULL AND publication_instant IS NULL
 AND effective_posted_at IS NULL AND NOT posted_within_eligible AND NOT freshness_eligible AND NOT newness_eligible AND NOT approximate)
 FROM jobs.published_job_dates`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
}
