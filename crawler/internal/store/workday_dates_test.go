package store

import (
	"fmt"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// b040d92 ParsePostedOn: Today, Yesterday, 3 Days Ago, 30+ Days Ago.
// The list clock preceded insertion. Re-reading the same list could change
// source_posted_at alone. Neither the input nor its observation survived.
func workdayHistory(t *testing.T) *Store {
	t.Helper()
	return migrateDateFixture(t, `
 INSERT INTO jobs.companies(name,domain) VALUES ('Quill Orchard','quill.test');
 INSERT INTO jobs.boards(company_id,platform,token,tenant,site,wd) VALUES
 (1,'workday','','quill','Careers','wd5'),(1,'greenhouse','quill','','',''),
 (1,'careerpage','https://quill.test/api','https://quill.test/jobs','json',''),
 (1,'ashby','quill','','',''),(1,'workday','','quill','Other','wd5');
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,content_hash,description_hash,posted_at,first_seen_at,apply_url)
 SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}','x','x',
 CASE WHEN i=13 THEN '2024-03-01 00:00Z'::timestamptz WHEN i=14 THEN NULL
 ELSE '2024-04-01 18:29:59.123456Z'::timestamptz -
   make_interval(days=>CASE i WHEN 1 THEN 0 WHEN 2 THEN 1 WHEN 3 THEN 3 ELSE 30 END) END,
 '2024-04-01 18:30:03Z','https://quill.wd5.myworkdayjobs.com/en-US/Careers/job/India/Engineer_JR'||i
 FROM generate_series(1,14) i;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,requisition_id,source_title,apply_url,apply_url_norm,content_hash,source_posted_at,first_seen_at,last_seen_at)
 SELECT id,1,'/job/India/Engineer_JR'||id,'JR'||id,title,apply_url,apply_url,'x',
 CASE WHEN id IN (5,10) THEN posted_at+interval '8 days'
 WHEN id=6 THEN posted_at-interval '1 second' WHEN id=7 THEN NULL
 WHEN id=14 THEN '2024-03-02 18:29:59.123456Z'::timestamptz ELSE posted_at END,first_seen_at,now()
 FROM jobs.jobs ORDER BY id;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,content_hash,source_posted_at,last_seen_at)
 SELECT id,CASE id WHEN 8 THEN 2 WHEN 9 THEN 3 WHEN 12 THEN 5 ELSE 4 END,
 'other-'||id,title,apply_url,apply_url,'x',CASE WHEN id=11 THEN posted_at+interval '1 microsecond' ELSE posted_at END,now()
 FROM jobs.jobs WHERE id BETWEEN 8 AND 12;
 INSERT INTO jobs.job_search(job_id,subdomains,job_type,work_mode,fresher_friendly,posted_on)
 SELECT id,subdomains,job_type,work_mode,false,(posted_at AT TIME ZONE 'UTC')::date FROM jobs.jobs;`)
}

func TestWorkdayHistoryBeforeFetchAnd304(t *testing.T) {
	defer publicationFailure(t)
	st := workdayHistory(t)
	ctx := t.Context()
	for pass := range 2 {
		if pass == 1 {
			if _, err := st.ApplyBoard(ctx, ApplyInput{BoardID: 1, CompanyID: 1, Platform: platform.Workday, NotModified: true}); err != nil {
				t.Fatal(err)
			}
		}
		// A matching Ashby stamp survives even when the Workday source moved.
		expectLegacy(t, st, 10, "posted", "2024-03-02", true, false)
		for _, id := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13} {
			expectLegacy(t, st, id, "first_seen", "2024-04-02", false, false)
		}
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT count(*)=14 AND bool_and(
 j.first_seen_at='2024-04-01 18:30:03Z' AND d.observed_at IS NULL AND NOT d.approximate
 AND j.date_fact IS NULL AND s.date_fact IS NULL
 AND q.posted_on IS NOT DISTINCT FROM (j.posted_at AT TIME ZONE 'UTC')::date
 AND (s.source_posted_at IS NULL OR (l.stamp IS NOT DISTINCT FROM s.source_posted_at AND l.fact->>'kind'='first_seen'))
 AND (j.id<>14 OR (d.date_kind='first_seen' AND d.raw_posted_at IS NULL AND d.effective_posted_at IS NULL)))
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id AND s.board_id=1
 JOIN jobs.job_search q ON q.job_id=j.id JOIN jobs.published_job_dates d ON d.id=j.id
 LEFT JOIN jobs.legacy_source_dates l ON l.source_id=s.id`).Scan(&ok)
		if err != nil || !ok {
			t.Fatal(pass, ok, err)
		}
	}
}

func TestWorkdayHistoryPreviewAndUndo(t *testing.T) {
	defer publicationFailure(t)
	st := workdayHistory(t)
	ctx := t.Context()
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.Workday, Tenant: "quill", Site: "Careers", WD: "wd5"}
	preview := func() []PublicationRow {
		rows, err := st.StoredPublication(ctx, b, 1, 0, 14, false)
		if err != nil || len(rows) != 14 {
			t.Fatal(len(rows), err)
		}
		return rows
	}
	rows := preview()
	for _, i := range []int{0, 3, 4, 5, 6, 12, 13} {
		r := rows[i]
		if r.Eligible() || r.Status != "review_legacy" || r.LegacyReview == "" || r.EffectiveKind != "first_seen" || r.Fact != nil {
			fmt.Printf("::error title=%s::job %d preview %s %s\n", t.Name(), r.JobID, r.Status, r.EffectiveKind)
			t.Fatal(i)
		}
	}
	prove := func(r *PublicationRow, raw, req string) {
		p := platform.Posting{SourceJobID: r.SourceJobID, Title: r.title, RequisitionID: req}
		p.OfferDate("original.workday.startDate", raw)
		r.Assess(b.Platform, p)
	}
	prove(&rows[3], "2024-03-15", "JR0")
	if rows[3].Status != "identity_conflict" {
		t.Fatal(rows[3].Status)
	}
	for _, raw := range []string{"2024-04-03", "2024-04-01T18:30:04Z"} {
		prove(&rows[3], raw, "JR4")
		if rows[3].Status != "after_first_seen" {
			t.Fatal(raw, rows[3].Status)
		}
	}
	prove(&rows[4], "2024-03-15", "JR5")
	prove(&rows[9], "2024-03-15", "JR10")
	if rows[4].Status != "conflict" || rows[9].Status != "shared_review" {
		t.Fatal(rows[4].Status, rows[9].Status)
	}
	prove(&rows[3], "2024-03-15", "JR4")
	prove(&rows[12], "2024-03-01", "JR13")
	if err := st.PlanPublication(ctx, rows); err != nil || rows[3].Status != "verify_legacy" || !rows[12].Eligible() {
		t.Fatal(err, rows[3].Status, rows[12].Status)
	}
	expectLegacy(t, st, 4, "first_seen", "2024-04-02", false, false)
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	expectLegacy(t, st, 4, "posted", "2024-03-15", true, false)
	expectLegacy(t, st, 13, "posted", "2024-03-01", true, false)
	if err := st.ApplyPublicationWindow(ctx, rows); err == nil {
		t.Fatal("stale preview applied")
	}
	again := preview()
	prove(&again[3], "2024-03-15", "JR4")
	if again[3].Eligible() {
		t.Fatal(again[3].Status)
	}
	if n, err := st.UndoPublication(ctx, 1, rows[3].BatchID); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	restored := preview()
	for _, i := range []int{3, 12} {
		r := restored[i]
		if r.rawJobFact != nil || r.rawSourceFact != nil || !sameDate(r.Stored, rows[i].Stored) || !sameDate(r.SourceDate, rows[i].SourceDate) || !r.FirstSeen.Equal(rows[i].FirstSeen) || r.EffectiveKind != "first_seen" {
			t.Fatal(i)
		}
	}
	var ok bool
	if err := st.pool.QueryRow(ctx, `SELECT posted_on=DATE '2024-03-02' FROM jobs.job_search WHERE job_id=4`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}

func TestWorkdayHistoryOrdinaryRepeat(t *testing.T) {
	defer publicationFailure(t)
	st := workdayHistory(t)
	in := ApplyInput{CompanyID: 1, BoardID: 1, Company: "Quill Orchard", Platform: platform.Workday, Truncated: true}
	p := sample("/job/India/Engineer_JR6", "https://quill.wd5.myworkdayjobs.com/en-US/Careers/job/India/Engineer_JR6", "JR6")
	p.Title, p.ApplyNorm = "Engineer 6", p.ApplyURL
	for _, raw := range []string{"30+ Days Ago", "Yesterday", ""} {
		var src platform.Posting
		src.OfferDate("workday.postedOn", raw)
		p.DateFact = src.ResolveDate(time.Date(2024, 4, 2, 0, 0, 0, 0, time.UTC))
		applyQuill(t, st, in, p)
		expectLegacy(t, st, 6, "first_seen", "2024-04-02", false, false)
		var ok bool
		err := st.pool.QueryRow(t.Context(), `SELECT j.posted_at='2024-03-02 18:29:59.123456Z'
 AND s.source_posted_at='2024-03-02 18:29:58.123456Z' AND d.observed_at IS NULL
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.published_job_dates d ON d.id=j.id WHERE j.id=6`).Scan(&ok)
		if err != nil || !ok {
			t.Fatal(raw, ok, err)
		}
	}
	for _, raw := range []string{"2024-04-03", "2024-04-01T18:30:04Z"} {
		var src platform.Posting
		src.OfferDate("original.workday.startDate", raw)
		p.DateFact, p.PostedAt = src.ResolveDate(time.Time{}), src.PostedAt
		applyQuill(t, st, in, p)
		expectLegacy(t, st, 6, "first_seen", "2024-04-02", false, false)
	}
	for _, raw := range []string{"2024-03-15", "2024-03-19", "30+ Days Ago", ""} {
		var src platform.Posting
		src.OfferDate("original.workday.startDate", raw)
		p.DateFact, p.PostedAt = src.ResolveDate(time.Time{}), src.PostedAt
		applyQuill(t, st, in, p)
		expectLegacy(t, st, 6, "posted", "2024-03-15", true, false)
	}
}

func TestWorkdayIndependentPostingSurvives(t *testing.T) {
	defer publicationFailure(t)
	st := workdayHistory(t)
	in := ApplyInput{CompanyID: 1, BoardID: 1, Company: "Quill Orchard", Platform: platform.Workday, Truncated: true}
	p := sample("/job/India/Engineer_JR10", "https://quill.wd5.myworkdayjobs.com/en-US/Careers/job/India/Engineer_JR10", "JR10")
	p.Title, p.ApplyNorm = "Engineer 10", p.ApplyURL
	for _, raw := range []string{"30+ Days Ago", "2024-03-15", ""} {
		var src platform.Posting
		src.OfferDate("original.workday.startDate", raw)
		p.DateFact, p.PostedAt = src.ResolveDate(*platform.PublicationTime("2024-04-01")), src.PostedAt
		applyQuill(t, st, in, p)
		expectLegacy(t, st, 10, "posted", "2024-03-02", true, false)
	}
}

func TestWorkdayUnprovedClockCannotVerifyHistory(t *testing.T) {
	defer publicationFailure(t)
	// A caller passing only a raw timestamp cannot distinguish a prior
	// relative conversion from the reader's absolute field evidence.
	old := platform.PublicationTime("2024-03-02T18:29:59.123456Z")
	first := *platform.PublicationTime("2024-04-01T18:30:03Z")
	held := &platform.DateFact{Kind: "first_seen", Source: "legacy.workday.postedOn", Precision: "instant"}
	for _, raw := range []string{"2024-03-02T18:29:59.123456Z", "2024-03-01T17:12:09Z"} {
		p := sample("/job/India/Engineer_JR4", "https://quill.test/job/4", "JR4")
		p.PostedAt = platform.PublicationTime(raw)
		ex := existingSource{FirstSeen: first, SourceTitle: p.Title, Req: "JR4", SourceDate: old, SourceFact: held, PostedAt: old, JobFact: held}
		r := PublicationRow{SourceJobID: p.SourceJobID, title: p.Title, req: ex.Req, FirstSeen: first, Stored: old, SourceDate: old, StoredFact: held, SourceFact: held}
		r.Assess(platform.Workday, platform.Posting{SourceJobID: p.SourceJobID, Title: p.Title, RequisitionID: p.RequisitionID, PostedAt: p.PostedAt})
		p.resolveSource(platform.Workday, ex, first)
		if !sameFact(p.DateFact, held) || !sameDate(p.PostedAt, old) || r.Eligible() {
			fmt.Printf("::error title=%s::unproved clock accepted in ordinary read or preview (%s)\n", t.Name(), r.Status)
			t.Fatal(raw)
		}
	}
}

func TestDescriptionDayHistory(t *testing.T) {
	first := *platform.PublicationTime("2024-04-01T18:30:00Z")
	old := platform.PublicationTime("2024-03-01")
	held := &platform.DateFact{Kind: "first_seen", Source: "legacy.workday.postedOn"}
	for _, tc := range []struct {
		day    string
		prior  *platform.DateFact
		now    time.Time
		accept bool
	}{
		{"2024-04-02", held, first, true},
		{"2024-04-03", held, first.Add(48 * time.Hour), false},
		{"2024-04-02", held, first.Add(-time.Second), false},
		{"2024-02-01", &platform.DateFact{Kind: "posted", Source: "datePosted", Precision: "day"}, first, false},
		{"2024-04-02", &platform.DateFact{Kind: "online_since", Creation: true}, first, true},
	} {
		row := platform.Posting{DescriptionPlain: "Date Posted:\n" + tc.day}
		f := row.ResolveDate(time.Time{})
		p := Posting{PostedAt: row.PostedAt, DateFact: f}
		p.resolveSource(platform.Workday, existingSource{FirstSeen: first, SourceDate: old, SourceFact: tc.prior}, tc.now)
		if (p.DateFact == f) != tc.accept {
			t.Errorf("%s prior=%+v now=%v got %+v", tc.day, tc.prior, tc.now, p.DateFact)
		}
	}
}
