package store

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestPublicationAssessment(t *testing.T) {
	defer publicationFailure(t)
	first := time.Date(2024, 5, 19, 18, 30, 0, 0, time.UTC)
	edit := platform.PublicationTime("2024-05-21")
	original := platform.PublicationTime("2024-05-20")
	p := platform.Posting{SourceJobID: "42", Title: "Data Engineer", PostedAt: original, LegacyDate: edit, DateEvidence: "original.first_published"}
	r := PublicationRow{SourceJobID: "42", FirstSeen: first, Stored: edit, SourceDate: edit, title: p.Title}
	check := func(want string) {
		t.Helper()
		r.Assess(platform.Greenhouse, p)
		if r.Status != want {
			t.Fatalf("got %+v want %s", r, want)
		}
	}
	check("correct_edit")
	p.LegacyDate = nil
	check("conflict")
	r.FirstSeen = first.Add(-time.Second)
	check("after_first_seen")
	r.FirstSeen = first
	r.Stored, r.SourceDate = original, original
	check("unchanged")
	r.Stored, r.SourceDate = nil, nil
	r.shared = true
	check("shared_review")
	r.shared = false
	check("fill")
	p.PostedAt = nil
	check("unsupported")
	p.DateConflict = true
	check("conflict")
	p.Title = "Data Analyst"
	check("identity_conflict")
}

func TestRepostPreviewProtectsStoredDate(t *testing.T) {
	defer publicationFailure(t)
	p := platform.Posting{Title: "Data Engineer", SourceJobID: "A"}
	p.OfferDate("phenom.postedDate", "2025-12-12")
	p.OfferDate("jsonld.datePosted", "2025-09-10")
	r := PublicationRow{title: p.Title, SourceJobID: "A", FirstSeen: time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)}
	r.Assess(platform.Phenom, p)
	if r.Status != "fill" || r.Evidence != "jsonld.datePosted+reposted" || r.Proposed == nil || r.Proposed.Format(time.DateOnly) != "2025-09-10" {
		t.Fatal(r)
	}
	r.Stored = platform.PublicationTime("2025-09-12")
	r.Assess(platform.Phenom, p)
	if r.Status != "conflict" || r.Stored.Format(time.DateOnly) != "2025-09-12" {
		t.Fatal(r)
	}
}

func TestPublicationHistoryAndProjection(t *testing.T) {
	defer publicationFailure(t)
	s := testStore(t)
	ctx := t.Context()
	c, b, err := s.EnsureBoard(ctx, "Acme", "acme.test", "freshteam", "acme.freshteam.com", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://example.com/jobs/1", "r1")
	for _, day := range []string{"2023-02-01", "2022-01-04", "2024-04-01", "", "304"} {
		p.PostedAt = platform.PublicationTime(day)
		in := ApplyInput{CompanyID: c, BoardID: b, Company: "Acme", Platform: "freshteam", Postings: []Posting{p}}
		if day == "304" {
			in.NotModified = true
			in.Postings = nil
		}
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
		if day == "2023-02-01" {
			continue
		}
		var ok bool
		err = s.pool.QueryRow(ctx, `SELECT j.posted_at=s.source_posted_at AND q.posted_on=DATE '2022-01-04'
 AND j.posted_at=p.posted_at AND j.posted_at=m.posted_at AND j.posted_at=r.posted_at
 AND d.date_kind='posted' AND d.date_value='2022-01-04' AND NOT d.approximate
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id
 JOIN jobs.published_jobs p ON p.id=j.id JOIN jobs.published_matching_jobs m ON m.id=j.id
 JOIN jobs.published_ready_matching_jobs r ON r.id=j.id JOIN jobs.published_job_dates d ON d.id=j.id`).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("history on %q: %v %v", day, ok, err)
		}
	}
}

func TestFirstSeenGuards(t *testing.T) {
	defer publicationFailure(t)
	for _, name := range []string{platform.Freshteam, platform.ZohoRecruit, platform.Keka} {
		r := PublicationRow{FirstSeen: *platform.PublicationTime("2024-03-01"), SourceJobID: "42", title: "Developer"}
		p := platform.Posting{SourceJobID: "42", Title: r.title, DateEvidence: "ashby.publishedAt", PostedAt: platform.PublicationTime("2024-03-02")}
		r.Assess(name, p)
		if r.Status != "after_first_seen" {
			t.Error(name, r)
		}
	}
}

func TestPublicationAgeIsDisplayOnly(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	c, b, err := st.EnsureBoard(ctx, "Acme", "acme.test", "workday", "acme", "acme", "Careers", "wd1", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("age", "https://example.com/jobs/1", "r")
	for _, step := range []struct{ age, kind, day string }{
		{"", "first_seen", ""}, {"30+ Days Ago", "online_since", "2024-01-02"}, {"10+ Days Ago", "online_since", "2024-01-02"}, {"", "online_since", "2024-01-02"},
	} {
		var src platform.Posting
		src.OfferDate("workday.postedOn", step.age)
		p.DateFact = src.ResolveDate(*platform.PublicationTime("2024-02-01"))
		if _, err := st.ApplyBoard(ctx, ApplyInput{CompanyID: c, BoardID: b, Platform: platform.Workday, Company: "Acme", Postings: []Posting{p}}); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT d.date_kind=$1 AND j.posted_at IS NULL AND s.source_posted_at IS NULL AND q.posted_on IS NULL AND d.publication_instant IS NULL
 AND NOT d.newness_eligible AND NOT d.freshness_eligible AND NOT d.posted_within_eligible
 AND d.effective_posted_at IS NULL AND p.listed_at=d.first_seen_at AND CASE WHEN $2::text='' THEN NOT d.approximate AND d.date_value=(d.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date ELSE d.approximate AND d.date_value::text=$2 AND d.observed_at IS NOT NULL END
 FROM jobs.jobs j JOIN jobs.job_sources s ON j.id=s.job_id JOIN jobs.job_search q ON j.id=q.job_id JOIN jobs.published_jobs p ON j.id=p.id JOIN jobs.published_job_dates d ON j.id=d.id`, step.kind, step.day).Scan(&ok)
		if err != nil || !ok {
			t.Fatal(step, ok, err)
		}
	}
}

func TestCreationThresholdAcrossWindows(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	board := quillBoard(t, st, "lever")
	c, b, err := st.EnsureBoard(ctx, "Other", "other.test", "lever", "other", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	other := ApplyInput{CompanyID: c, BoardID: b, Platform: "lever", Company: "Other"}
	job := func(i int, source string) Posting {
		p := quillJob(i, fmt.Sprintf("Engineer %d", i))
		p.Plain = p.Title
		p.ApplyNorm = p.ApplyURL
		var src platform.Posting
		stamp := "2024-01-02T02:00:00Z"
		if i == 41 {
			stamp = "2024-01-01T20:00:00Z"
		}
		if source != "" {
			src.OfferDate(source, stamp)
		}
		p.DateFact = src.ResolveDate(time.Time{})
		p.PostedAt = src.PostedAt
		return p
	}
	const creation = "lever.createdAt"
	applyQuill(t, st, other, job(42, creation))
	var ps []Posting
	for i := 1; i <= 41; i++ {
		source := ""
		if i <= 4 {
			source = creation
		}
		if i == 5 {
			source = "lever.publishedAt"
		}
		ps = append(ps, job(i, source))
	}
	ps = append(ps, ps[0])
	applyQuill(t, st, board, ps...)
	check := func(n int) {
		t.Helper()
		var muted, explicit, isolated int
		err := st.pool.QueryRow(ctx, `SELECT count(*) FILTER(WHERE d.date_kind='online_since' AND d.creation_cluster AND d.raw_posted_at=j.posted_at AND d.effective_posted_at IS NULL AND NOT d.posted_within_eligible AND NOT d.freshness_eligible AND NOT d.newness_eligible AND d.publication_instant IS NULL),
 count(*) FILTER(WHERE d.date_source='lever.publishedAt' AND d.date_kind='posted' AND d.posted_within_eligible),
 count(*) FILTER(WHERE j.company_id=$1 AND d.date_kind='posted')
 FROM jobs.published_job_dates d JOIN jobs.jobs j ON j.id=d.id`, c).Scan(&muted, &explicit, &isolated)
		if err != nil || muted != n || explicit != 1 || isolated != 1 {
			t.Fatal(n, muted, explicit, isolated, err)
		}
	}
	check(0)
	seedBoard := seed.Board{Company: board.Company, Domain: "quill.test", Token: "quill", Platform: "lever"}
	window := func(cursor int64) []PublicationRow {
		rows, err := st.PublicationWindow(ctx, seedBoard, board.BoardID, cursor, 40)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	first := window(0)
	if len(first) != 40 {
		t.Fatal(len(first))
	}
	rows := window(first[39].SourceID)
	if len(rows) != 1 {
		t.Fatal(len(rows))
	}
	src := platform.Posting{SourceJobID: "41", Title: ps[40].Title}
	src.OfferDate(creation, "2024-01-01T20:00:00Z")
	rows[0].Assess("lever", src)
	if err := st.PlanPublication(ctx, rows); err != nil || !rows[0].CreationCluster || rows[0].EffectiveKind != "online_since" {
		t.Fatal(rows, err)
	}
	check(0)
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	check(5)
	var restored int
	if err := st.pool.QueryRow(ctx, "SELECT jobs.undo_publication($1,$2)", board.BoardID, rows[0].BatchID).Scan(&restored); err != nil || restored != 1 {
		t.Fatal(restored, err)
	}
	check(0)
	ps[40] = job(41, creation)
	for range 2 {
		applyQuill(t, st, board, ps...)
		check(5)
	}
}

func TestStoredOnlyPublicationAndUndoConflict(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	in := quillBoard(t, st, "lever")
	board := seed.Board{Company: in.Company, Platform: in.Platform, Domain: "quill.test", Token: "quill"}
	first, second, relative := quillJob(1, "Software Engineer"), quillJob(2, "Data Engineer"), quillJob(3, "Developer")
	first.Plain = "Posted on 2024-02-29\nUpdated 2025-01-01"
	second.Plain = "Published: 2024-01-02"
	relative.Plain = "Posted 2 days ago"
	applyQuill(t, st, in, first, second, relative)
	run := func(apply bool) []PublicationRow {
		rows, err := st.StoredPublication(ctx, board, in.BoardID, 0, 3, apply)
		if err != nil || len(rows) != 3 {
			t.Fatal(rows, err)
		}
		return rows
	}
	checkEligibility := func(expected int) {
		t.Helper()
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT count(*)=3 AND count(effective_posted_at)=$1
 AND bool_and(posted_within_eligible=(effective_posted_at IS NOT NULL)
 AND freshness_eligible=(effective_posted_at IS NOT NULL)
 AND newness_eligible=(effective_posted_at IS NOT NULL))
 FROM jobs.published_job_dates`, expected).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("expected %d eligible jobs: %v %v", expected, ok, err)
		}
	}
	preview := run(false)
	checkEligibility(0)
	counts := CountPublication(board.Platform, preview)
	if counts.Kind["posted"] != 2 || counts.Kind["first_seen"] != 1 || counts.Evidence["text.label"] != 2 || counts.Status["unsupported"] != 1 {
		t.Fatal(counts)
	}
	snapshot := func() string {
		var value string
		if err := st.pool.QueryRow(ctx, `SELECT jsonb_agg(jsonb_build_array(j.id,j.updated_at,j.first_seen_at,s.id,s.last_seen_at,s.apply_url,s.missed_runs,s.content_hash,b.last_ok_at,b.etag,j.description_hash) ORDER BY s.id)::text FROM jobs.jobs j JOIN jobs.job_sources s ON j.id=s.job_id JOIN jobs.boards b ON b.id=s.board_id`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	old := snapshot()
	applied := run(true)
	checkEligibility(2)
	id := applied[0].BatchID
	if id == 0 || applied[1].BatchID != id || run(true)[0].BatchID != 0 || snapshot() != old {
		t.Fatal(applied)
	}
	if err := st.ApplyPublicationWindow(ctx, preview); err == nil {
		t.Fatal("stale preview succeeded")
	}
	if _, err := st.pool.Exec(ctx, "UPDATE jobs.job_search SET posted_on=NULL WHERE job_id=$1", applied[1].JobID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UndoPublication(ctx, in.BoardID, id); err == nil {
		t.Fatal("stale undo succeeded")
	}
	if run(false)[0].Status != "unchanged" {
		t.Fatal("partial rollback")
	}
	if _, err := st.pool.Exec(ctx, "UPDATE jobs.job_search SET posted_on=DATE '2024-01-02' WHERE job_id=$1", applied[1].JobID); err != nil {
		t.Fatal(err)
	}
	n, err := st.UndoPublication(ctx, in.BoardID, id)
	if n != 2 || err != nil || snapshot() != old || run(false)[0].Status != "fill" {
		t.Fatal(n, err)
	}
	checkEligibility(0)
}

func TestCreationFirstSeenAndStrength(t *testing.T) {
	defer publicationFailure(t)
	first := *platform.PublicationTime("2024-01-01T01:00:00Z")
	for _, source := range []string{"lever.createdAt", "careerpage.createdAt", "created_at", "jsonld.createdAt"} {
		p := platform.Posting{Title: "Developer", SourceJobID: "A"}
		r := PublicationRow{FirstSeen: first, SourceJobID: "A", title: p.Title}
		p.OfferDate(source, "2024-01-01T02:00:00Z")
		r.Assess(platform.Ashby, p)
		if r.Status != "after_first_seen" {
			t.Fatal(source, r)
		}
		p = platform.Posting{Title: "Developer", SourceJobID: "A"}
		p.OfferDate(source, "2023-10-10")
		r.Assess(platform.Lever, p)
		if r.Status != "fill" || !r.Fact.Creation {
			t.Fatal(r)
		}
		r.Stored, r.SourceDate, r.StoredFact, r.SourceFact = r.Proposed, r.Proposed, r.Fact, r.Fact
		p.OfferDate("publishedAt", "2023-10-10")
		r.Assess(platform.Lever, p)
		if !r.Eligible() || r.Fact.Creation {
			t.Fatal("stronger date not restored", r)
		}
	}
}

func TestPublicationSameDayFutureInstant(t *testing.T) {
	defer publicationFailure(t)
	r := PublicationRow{FirstSeen: *platform.PublicationTime("2024-03-02T10:00:00Z"), SourceJobID: "job", title: "Developer"}
	p := platform.Posting{SourceJobID: "job", Title: r.title}
	p.OfferDate("jsonld.datePosted", "2024-03-02 10:01:00 UTC")
	r.Assess(platform.Freshteam, p)
	if r.Status != "after_first_seen" {
		t.Fatal(r)
	}
	p = platform.Posting{SourceJobID: "job", Title: r.title}
	p.OfferDate("Date_Opened", "2024-03-02")
	r.Assess(platform.ZohoRecruit, p)
	if !r.Eligible() {
		t.Fatal(r)
	}
}

func TestCoarsePeriodAndStrongerPosting(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	in := quillBoard(t, st, "lever")
	p := quillJob(1, "Software Engineer")
	src := platform.Posting{DescriptionPlain: "Posted 3 years ago"}
	p.DateFact = src.ResolveDate(*platform.PublicationTime("2025-07-18"))
	applyQuill(t, st, in, p)
	var ok bool
	if err := st.pool.QueryRow(ctx, `SELECT date_value IS NULL AND date_period='2022' AND date_precision='year' AND approximate AND raw_posted_at IS NULL AND effective_posted_at IS NULL AND NOT freshness_eligible AND NOT newness_eligible AND NOT posted_within_eligible FROM jobs.published_job_dates`).Scan(&ok); err != nil || !ok {
		t.Fatal(err, ok)
	}
	for _, source := range []string{"lever.createdAt", "label", "lever.createdAt"} {
		src = platform.Posting{}
		if source == "label" {
			src.LabelledDates("Posted: 2024-03-03")
		} else {
			src.OfferDate(source, "2024-01-02")
		}
		p.DateFact = src.ResolveDate(time.Time{})
		p.PostedAt = src.PostedAt
		applyQuill(t, st, in, p)
	}
	if err := st.pool.QueryRow(ctx, `SELECT date_kind='posted' AND date_source='label' AND date_value=DATE '2024-03-03' AND date_period IS NULL AND NOT creation_cluster FROM jobs.published_job_dates`).Scan(&ok); err != nil || !ok {
		t.Fatal(err, ok)
	}
}

func TestDuplicateSourceEvidenceOrder(t *testing.T) {
	defer publicationFailure(t)
	for _, reverse := range []bool{true, false} {
		st := testStore(t)
		in := quillBoard(t, st, "lever")
		a := quillJob(1, "Web Developer")
		b := a
		var p platform.Posting
		p.OfferDate("lever.createdAt", "2023-08-01")
		a.DateFact, a.PostedAt = p.ResolveDate(time.Time{}), p.PostedAt
		p.OfferDate("lever.publishedAt", "2023-08-02")
		b.DateFact, b.PostedAt = p.ResolveDate(time.Time{}), p.PostedAt
		if reverse {
			a, b = b, a
		}
		applyQuill(t, st, in, a, b)
		var ok bool
		if err := st.pool.QueryRow(t.Context(), `SELECT count(*)=1 AND bool_and(date_source='lever.publishedAt' AND date_value=DATE '2023-08-02') FROM jobs.published_job_dates`).Scan(&ok); err != nil || !ok {
			t.Fatal(reverse, ok, err)
		}
	}
}

// Report only the failing synthetic assertion's location, never its row or connection.
func publicationFailure(t *testing.T) {
	if !t.Failed() {
		return
	}
	var pc [20]uintptr
	frames := runtime.CallersFrames(pc[:runtime.Callers(2, pc[:])])
	for {
		f, more := frames.Next()
		if strings.HasSuffix(f.File, "_test.go") {
			fmt.Printf("::error file=%s,line=%d,title=%s::Publication assertion failed\n", f.File, f.Line, t.Name())
			return
		}
		if !more {
			break
		}
	}
	fmt.Printf("::error title=%s::Synthetic publication fixture failed\n", t.Name())
}

func TestOriginalVersusRepostAfterCreation(t *testing.T) {
	defer publicationFailure(t)
	first := *platform.PublicationTime("2024-06-10T03:00:00Z")
	var created platform.Posting
	created.OfferDate("lever.createdAt", "2024-01-01")
	basis := created.ResolveDate(first)
	for _, tc := range []struct{ source, day, status string }{
		{"original.firstPublishedAt", "2024-02-01", "stronger"},
		{"original.firstPublishedAt+reposted", "2024-02-01", "stronger"},
		{"datePosted+reposted", "2024-03-01", "conflict"},
		{"ashby.publishedAt", "2024-03-01", "conflict"},
		{"original.firstPublishedAt", "2024-06-10T03:01:00Z", "after_first_seen"},
	} {
		p := platform.Posting{SourceJobID: "42", Title: "Engineer"}
		p.OfferDate(tc.source, tc.day)
		r := PublicationRow{SourceJobID: p.SourceJobID, title: p.Title, FirstSeen: first, Stored: created.PostedAt, SourceDate: created.PostedAt, StoredFact: basis, SourceFact: basis}
		r.Assess(platform.Lever, p)
		if r.Status != tc.status {
			t.Errorf("%s got %s want %s", tc.source, r.Status, tc.status)
		}
		row := Posting{PostedAt: p.PostedAt, DateFact: p.ResolveDate(first)}
		row.resolveSource(platform.Lever, existingSource{FirstSeen: first, SourceDate: created.PostedAt, SourceFact: basis}, time.Now())
		if tc.status == "stronger" {
			if !sameDate(row.PostedAt, p.PostedAt) || row.DateFact.Creation {
				t.Error(tc, "missing original")
			}
		} else if !sameDate(row.PostedAt, created.PostedAt) || !row.DateFact.Creation {
			t.Error(tc, "creation advanced")
		}
	}
	var original platform.Posting
	original.OfferDate("original.firstPublishedAt", "2024-02-01")
	var earlier platform.Posting
	earlier.OfferDate("datePosted", "2024-01-20")
	at, f := chooseDate(earlier.PostedAt, earlier.ResolveDate(first), original.PostedAt, original.ResolveDate(first))
	if !sameDate(at, earlier.PostedAt) || f.Source != "datePosted" {
		t.Fatal("true earlier posting overwritten")
	}
}

func TestOriginalPublicationRecoveryAndRepeat(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	in := quillBoard(t, st, platform.Lever)
	b := seed.Board{Company: in.Company, Domain: "quill.test", Platform: in.Platform, Token: "quill"}
	post := quillJob(1, "Engineer")
	src := platform.Posting{SourceJobID: post.SourceJobID, Title: post.Title}
	src.OfferDate("lever.createdAt", "2024-01-02")
	post.DateFact, post.PostedAt = src.ResolveDate(time.Time{}), src.PostedAt
	applyQuill(t, st, in, post)
	src.OfferDate("original.firstPublishedAt", "2024-02-03")
	src.OfferDate("publishedAt", "2024-03-04")
	for _, status := range []string{"stronger", "unchanged"} {
		rows, err := st.PublicationWindow(ctx, b, in.BoardID, 0, 1)
		if err != nil || len(rows) != 1 {
			t.Fatal(rows, err)
		}
		rows[0].Assess(in.Platform, src)
		if rows[0].Status != status {
			t.Fatal(status, rows)
		}
		if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
			t.Fatal(err)
		}
	}
	// Neither a later repost nor a later omission may advance the original.
	src = platform.Posting{}
	src.OfferDate("publishedAt", "2024-04-05")
	post.DateFact, post.PostedAt = src.ResolveDate(time.Time{}), src.PostedAt
	applyQuill(t, st, in, post)
	post.DateFact, post.PostedAt = nil, nil
	applyQuill(t, st, in, post)
	var ok bool
	err := st.pool.QueryRow(ctx, `SELECT d.date_source='original.firstPublishedAt+reposted' AND d.date_value=DATE '2024-02-03'
 AND d.effective_posted_at=s.source_posted_at AND q.posted_on=d.date_value AND NOT d.creation_cluster
 FROM jobs.published_job_dates d JOIN jobs.job_sources s ON s.job_id=d.id JOIN jobs.job_search q ON q.job_id=d.id`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
}

// Losing a confirmed job is different from retracting a mistaken creation.
// Use the real two-miss path, including a 304 for the second confirmation.
func TestCreationClusterSurvivesExpiry(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	in := quillBoard(t, st, platform.Lever)
	b := seed.Board{Company: in.Company, Domain: "quill.test", Platform: in.Platform, Token: "quill"}
	var posts []Posting
	for i := 1; i <= 6; i++ {
		p := quillJob(i, fmt.Sprintf("Engineer %d", i))
		p.ApplyNorm = p.ApplyURL
		var src platform.Posting
		if i == 6 {
			src.OfferDate("original.firstPublishedAt", "2024-05-01")
		} else {
			src.OfferDate("lever.createdAt", "2024-05-01")
		}
		p.PostedAt, p.DateFact = src.PostedAt, src.ResolveDate(time.Time{})
		posts = append(posts, p)
	}
	check := func(want int) {
		t.Helper()
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT count(*)=$1+1 AND count(*) FILTER(WHERE creation_cluster AND date_kind='online_since'
 AND raw_posted_at='2024-05-01'::timestamptz AND date_source='lever.createdAt'
 AND effective_posted_at IS NULL AND NOT newness_eligible AND NOT freshness_eligible AND NOT posted_within_eligible)=$1
 AND count(*) FILTER(WHERE NOT creation_cluster AND date_source='original.firstPublishedAt' AND newness_eligible)=1
 FROM jobs.published_job_dates`, want).Scan(&ok)
		if err != nil || !ok {
			t.Fatal(want, ok, err)
		}
		// Only one source in each preview. None of the other members is in scope.
		var after int64
		clustered := 0
		for range want + 1 {
			rows, err := st.StoredPublication(ctx, b, in.BoardID, after, 1, false)
			if err != nil || len(rows) != 1 {
				t.Fatal(rows, err)
			}
			if rows[0].CreationCluster && rows[0].EffectiveKind == "online_since" {
				clustered++
			}
			after = rows[0].SourceID
		}
		if clustered != want {
			t.Fatalf("preview found %d clustered jobs, want %d", clustered, want)
		}
	}
	applyQuill(t, st, in, posts...)
	check(5)
	for _, want := range []int{4, 3} {
		posts = posts[1:]
		if r := applyQuill(t, st, in, posts...); r.Expired != 0 {
			t.Fatal(r)
		}
		check(want + 1)
		confirm := in
		confirm.NotModified = true
		if r := applyQuill(t, st, confirm); r.Expired != 1 {
			t.Fatal(r)
		}
		check(want)
		applyQuill(t, st, in, posts...)
		check(want)
	}
}

// An intentional correction of a bad vote must undo its effect even if
// a different member of the group has expired in the meantime.
func TestCreationClusterUndoAfterAnotherExpiry(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	in := quillBoard(t, st, platform.Lever)
	b := seed.Board{Company: in.Company, Domain: "quill.test", Platform: in.Platform, Token: "quill"}
	var posts []Posting
	for i := 1; i <= 5; i++ {
		p := quillJob(i, fmt.Sprintf("Developer %d", i))
		p.ApplyNorm = p.ApplyURL
		if i < 5 {
			var src platform.Posting
			src.OfferDate("lever.createdAt", "2024-04-01")
			p.PostedAt, p.DateFact = src.PostedAt, src.ResolveDate(time.Time{})
		}
		posts = append(posts, p)
	}
	applyQuill(t, st, in, posts...)
	rows, err := st.PublicationWindow(ctx, b, in.BoardID, 0, 5)
	if err != nil || len(rows) != 5 {
		t.Fatal(err)
	}
	rows = rows[4:]
	src := platform.Posting{Title: posts[4].Title, SourceJobID: posts[4].SourceJobID}
	src.OfferDate("lever.createdAt", "2024-04-01")
	rows[0].Assess(in.Platform, src)
	if err := st.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		applyQuill(t, st, in, posts[1:]...)
	}
	var clustered int
	if err := st.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.published_job_dates WHERE creation_cluster").Scan(&clustered); err != nil || clustered != 4 {
		t.Fatal(clustered, err)
	}
	n, err := st.UndoPublication(ctx, in.BoardID, rows[0].BatchID)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	var ok bool
	err = st.pool.QueryRow(ctx, `SELECT count(*)=4 AND bool_and(NOT creation_cluster)
 AND count(*) FILTER(WHERE newness_eligible)=3
 AND count(*) FILTER(WHERE date_kind='first_seen' AND NOT newness_eligible)=1 FROM jobs.published_job_dates`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
}

func TestRetainEarlierPublicationAcrossWeakerRepeat(t *testing.T) {
	defer publicationFailure(t)
	var published, creation, original platform.Posting
	published.OfferDate("datePosted", "2024-01-15")
	published.OfferDate("publishedAt", "2024-02-10")
	creation.OfferDate("lever.createdAt", "2024-01-01")
	original.OfferDate("original.firstPublishedAt", "2024-01-15")
	original.OfferDate("publishedAt", "2024-02-10")
	first := *platform.PublicationTime("2024-02-15")
	at, f := chooseDate(published.PostedAt, published.ResolveDate(first), creation.PostedAt, creation.ResolveDate(first))
	if !sameDate(at, published.PostedAt) || f.Creation {
		t.Fatal("lost earlier verified posting on creation-only repeat", at, f)
	}
	at, f = chooseDate(at, f, original.PostedAt, original.ResolveDate(first))
	if !sameDate(at, published.PostedAt) || f.Source != "original.firstPublishedAt+reposted" {
		t.Fatal("original evidence lost on equal day", at, f)
	}
}

func TestStoredPublicationTextDays(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	in := quillBoard(t, st, platform.Lever)
	board := seed.Board{Company: in.Company, Platform: in.Platform, Domain: "quill.test", Token: "quill"}
	a, b, c, d, e := quillJob(1, "Developer"), quillJob(2, "Designer"), quillJob(3, "Engineer"), quillJob(4, "Architect"), quillJob(5, "Analyst")
	a.Plain = "Posted yesterday\nPosted on:\n\n- 21st July, 2024."
	b.Plain = "Job ID: 2 | Published: 18/May/2024"
	c.Plain = "Published 4 weeks ago"
	d.Plain = "Posted on\n03-04-2024"
	e.Plain = "Posted:\n21 July, 2024"
	e.ApplyNorm = ""
	applyQuill(t, st, in, a, b, c, d, e)
	rows, err := st.StoredPublication(t.Context(), board, in.BoardID, 0, 5, false)
	if err != nil || len(rows) != 5 {
		t.Fatal(rows, err)
	}
	for _, r := range rows {
		want := map[string]string{"1": "2024-07-21", "2": "2024-05-18"}[r.SourceJobID]
		if want == "" {
			if r.Status != "unsupported" || r.Fact != nil || r.Proposed != nil {
				t.Errorf("unexpected evidence: %+v", r)
			}
		} else if r.Status != "fill" || r.Proposed == nil || r.Proposed.Format(time.DateOnly) != want || r.Fact == nil || r.Fact.Date != want || r.Fact.Precision != "day" || r.Fact.Source != "text.label" || r.Fact.Approximate || r.Fact.ObservedAt != "" {
			t.Errorf("want %s for %s: %+v", want, r.SourceJobID, r)
		}
	}
}
