package store

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
)

func quillBoard(t *testing.T, s *Store, platform string) ApplyInput {
	t.Helper()
	c, b, err := s.EnsureBoard(context.Background(), "Quill Orchard", "quill.test", platform, "quill", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	return ApplyInput{CompanyID: c, BoardID: b, Company: "Quill Orchard", Platform: platform}
}

func quillJob(n int, title string) Posting {
	id := strconv.Itoa(n)
	p := sample(id, "https://quill.test/job?gh_jid="+id, "")
	p.ApplyNorm = normalize.ApplyURL(p.ApplyURL)
	p.Title = title
	p.Plain = strings.Repeat("Develop software for our orchard management system and collaborate with colleagues. ", 20)
	return p
}

func applyQuill(t *testing.T, s *Store, in ApplyInput, posts ...Posting) ApplyResult {
	t.Helper()
	in.Postings = posts
	r, err := s.ApplyBoard(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDistinctQuillLinks(t *testing.T) {
	s := testStore(t)
	in := quillBoard(t, s, "greenhouse")
	var rows []Posting
	for i := 1; i <= 63; i++ {
		rows = append(rows, quillJob(i, "Engineer"))
	}
	if r := applyQuill(t, s, in, rows...); r.New != 63 {
		t.Fatal(r)
	}
}

func TestQuillTitles(t *testing.T) {
	s := testStore(t)
	a, b := quillBoard(t, s, "greenhouse"), quillBoard(t, s, "lever")
	p, q := quillJob(1, "Content Editor"), quillJob(2, "Software Engineer")
	p.RequisitionID, q.RequisitionID = "R1", "R1"
	if r := applyQuill(t, s, a, p, q); r.New != 2 {
		t.Fatal(r)
	}
	senior := quillJob(3, "Senior Software Engineer")
	copyJob := quillJob(4, "Software Engineer")
	copyJob.RequisitionID = "R1"
	if r := applyQuill(t, s, b, senior, copyJob); r.New != 1 || r.Merged != 1 {
		t.Fatal(r)
	}
}

func TestQuillCitiesAndReplacement(t *testing.T) {
	s := testStore(t)
	in := quillBoard(t, s, "greenhouse")
	var rows []Posting
	for i, city := range []string{"Delhi", "Pune", "Mumbai", "Chennai", "Bengaluru"} {
		p := quillJob(i+1, "Cloud Engineer")
		p.Locations = []string{city}
		rows = append(rows, p)
	}
	if r := applyQuill(t, s, in, rows...); r.New != 1 || r.Merged != 4 {
		t.Fatal(r)
	}
	if r := applyQuill(t, s, in, rows...); r.Unchanged != 5 {
		t.Fatal(r)
	}
	if r := applyQuill(t, s, in, quillJob(6, "Cloud Engineer")); r.Merged != 1 {
		t.Fatal(r)
	}
}

func TestHealQuillSavedJob(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	in := quillBoard(t, s, "greenhouse")
	p, q := quillJob(1, "Senior Software Engineer"), quillJob(2, "Content Editor")
	applyQuill(t, s, in, p)
	var saved int64
	if err := s.pool.QueryRow(ctx, "SELECT id FROM jobs.jobs").Scan(&saved); err != nil {
		t.Fatal(err)
	}
	// Simulate a saved reference and a legacy fold with no independent title.
	if _, err := s.pool.Exec(ctx, `CREATE TABLE jobs.quill_saved (job_id bigint REFERENCES jobs.jobs);
 INSERT INTO jobs.quill_saved SELECT id FROM jobs.jobs`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,apply_url,apply_url_norm,content_hash,first_seen_at)
 SELECT job_id,board_id,'2',$1,'https://quill.test/job',content_hash,'2025-03-04' FROM jobs.job_sources`, q.ApplyURL); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = s.pool.Exec(ctx, "DROP TABLE jobs.quill_saved") }()
	posted := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	q.PostedAt = &posted
	for i := 0; i < 2; i++ {
		applyQuill(t, s, in, q, p)
		q.PostedAt = nil
		var ok bool
		err := s.pool.QueryRow(ctx, `SELECT count(*)=2 AND bool_and(CASE WHEN s.source_job_id='1' THEN j.id=$1 AND j.title=$2 AND j.id IN (SELECT job_id FROM jobs.quill_saved)
 ELSE j.id<>$1 AND j.title=$3 AND j.posted_at=$4 AND j.first_seen_at=s.first_seen_at END)
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id`, saved, p.Title, q.Title, posted).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("crawl %d: %v %v", i, ok, err)
		}
	}
}

func TestQuillPreviewAndCrossBoardText(t *testing.T) {
	s := testStore(t)
	a, b := quillBoard(t, s, "greenhouse"), quillBoard(t, s, "lever")
	p := quillJob(1, "Cloud Engineer")
	q := quillJob(2, "ENGINEER, Cloud")
	senior := quillJob(3, "Senior Cloud Engineer")
	applyQuill(t, s, a, p)
	if r := applyQuill(t, s, b, q, senior); r.New != 1 || r.Merged != 1 {
		t.Fatal(r)
	}
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.job_sources SET source_title='Editor' WHERE source_job_id='2'`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		var got []FoldedCompany
		if err := s.FoldedJobs(ctx, func(r FoldedCompany) error { got = append(got, r); return nil }); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Entries != 3 || got[0].Today != 2 || got[0].After != 3 || got[0].Projected[1] != "Editor" {
			t.Fatalf("%+v", got)
		}
	}
	q.Title = "Editor"
	if r := applyQuill(t, s, b, q, senior); r.New != 1 {
		t.Fatal(r)
	}
}

func TestQuillBoardBridge(t *testing.T) {
	group := []storedEntry{
		{identity: identity{board: 2, title: "editor", req: "R"}, canonical: "Engineer", label: "Editor"},
		{identity: identity{board: 1, title: "engineer", req: "R", url: "a"}, canonical: "Engineer", label: "Engineer", link: "a"},
		{identity: identity{board: 2, title: "engineer", req: "R"}, canonical: "Engineer", label: "Engineer"},
	}
	if parts := partition(group); len(parts) != 2 || len(parts[0]) != 2 || parts[1][0].label != "Editor" {
		t.Fatal(parts)
	}
}

func TestQuillNearText(t *testing.T) {
	var words []string
	for i := 0; i < 100; i++ {
		words = append(words, "task"+strconv.Itoa(i))
	}
	body := strings.Join(words, " ")
	if !similarBody(body, body+" updated") || similarBody(body, strings.Repeat("Other duties ", 100)) {
		t.Fatal("unexpected near-text verdict")
	}
}
