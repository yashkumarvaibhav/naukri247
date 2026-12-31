package store

import (
	"fmt"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestWorkdaySecondSource(t *testing.T) {
	defer publicationFailure(t)
	ctx := t.Context()
	st := migrateDateFixture(t, `
 INSERT INTO jobs.companies(name,domain) VALUES ('Quill Orchard','quill.test');
 INSERT INTO jobs.boards(company_id,platform,token,tenant,site,wd) VALUES
 (1,'workday','','quill','Careers','wd5'),(1,'jsonld','https://quill.test/jobs','','radancy',''),
 (1,'phenom','quill','','',''),(1,'careerpage','https://quill.test/api','https://quill.test/jobs','json',''),
 (1,'greenhouse','quill','','','');
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,content_hash,description_hash,posted_at,first_seen_at,apply_url)
 SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}','x','x',
 '2024-11-27 00:17:34Z','2024-11-02 14:57Z','https://quill.test/jobs/'||i FROM generate_series(2,5) i;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,content_hash,source_posted_at,first_seen_at,last_seen_at)
 SELECT id,1,'wd-'||id,title,apply_url,apply_url,'x','2024-11-30 00:14Z',first_seen_at,now() FROM jobs.jobs;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,content_hash,source_posted_at,first_seen_at,last_seen_at,list_signature)
 SELECT id,id+1,(id+1)::text,title,apply_url,apply_url,'x','2024-10-21','2024-12-05',now(),'same' FROM jobs.jobs;
 INSERT INTO jobs.job_search(job_id,subdomains,job_type,work_mode,fresher_friendly,posted_on)
 SELECT id,subdomains,job_type,work_mode,false,posted_at::date FROM jobs.jobs;`)
	for i, name := range []string{platform.JSONLD, platform.Phenom, platform.CareerPage, platform.Greenhouse} {
		id := i + 1
		board := int64(id + 1)
		expectLegacy(t, st, id, "first_seen", "2024-11-02", false, false)
		post := quillJob(int(board), fmt.Sprintf("Engineer %d", board))
		post.ApplyURL = fmt.Sprintf("https://quill.test/jobs/%d", board)
		post.ApplyNorm, post.ListSignature = post.ApplyURL, "same"
		post.careerPage = name == platform.CareerPage
		desc, hash, skills := st.materialize(post, nil)
		sum := hashPosting(cleanPosting(post), hash, skills)
		if _, err := st.pool.Exec(ctx, `UPDATE jobs.jobs SET description=$2,description_hash=$3,content_hash=$4,
 date_fact=(SELECT fact FROM jobs.legacy_job_dates WHERE job_id=$1 AND job_id<>2) WHERE id=$1`, id, desc, hash, sum); err != nil {
			t.Fatal(err)
		}
		if _, err := st.pool.Exec(ctx, "UPDATE jobs.job_sources SET content_hash=$2 WHERE board_id=$1", board, sum); err != nil {
			t.Fatal(err)
		}
		history, err := st.KnownSources(ctx, board)
		if err != nil {
			t.Fatal(err)
		}
		in := ApplyInput{CompanyID: 1, BoardID: board, Company: "Quill Orchard", Platform: name, Truncated: true}
		// A matching detail signature reuses the body without reading datePosted.
		skip := name != platform.Greenhouse && history[post.SourceJobID].ListSignature == post.ListSignature
		if skip {
			warm := post
			warm.HasPlain, warm.Plain = false, ""
			if name != platform.CareerPage {
				applyQuill(t, st, in, warm)
			}
			fmt.Printf("::error title=%s::%s reused unchanged list without publication proof\n", t.Name(), name)
			t.Errorf("%s skipped detail", name)
		}
		// Control for the same body delivered with fresh proof.
		var page platform.Posting
		page.OfferDate([]string{"jsonld.datePosted", "phenom.postedDate", "postingdate", "original.first_published"}[i], "2024-10-21")
		post.PostedAt, post.DateFact = page.PostedAt, page.ResolveDate(time.Time{})
		applyQuill(t, st, in, post)
		var proved bool
		if err := st.pool.QueryRow(ctx, `SELECT coalesce(date_fact->>'kind'='posted',false)
 FROM jobs.job_sources WHERE board_id=$1`, board).Scan(&proved); err != nil || !proved {
			t.Fatalf("%s missing source proof: %v", name, err)
		}
		expectLegacy(t, st, id, "posted", "2024-10-21", true, false)
		if _, err := st.pool.Exec(ctx, "DELETE FROM jobs.job_sources WHERE board_id=$1", board); err != nil {
			t.Fatal(err)
		}
		expectLegacy(t, st, id, "posted", "2024-10-21", true, false)
	}
}

func TestSecondSourceIndiaDay(t *testing.T) {
	for _, tc := range []struct {
		first, raw, day string
		accept          bool
	}{
		{"2024-11-02T14:57:00Z", "2024-11-27T00:17:34Z", "2024-10-21", true},
		{"2024-11-19T08:03:00Z", "2024-11-26T16:39:00Z", "2024-11-19", true},
		{"2024-12-15T16:07:00Z", "2024-12-15T16:05:00Z", "2024-12-15", true},
		{"2024-11-02T00:00:00Z", "2024-12-20", "2024-12-10", false},
		{"2024-11-26T00:00:00Z", "2024-12-20", "2024-11-30", false},
		{"2024-11-02T22:26:00Z", "2024-11-27", "2024-11-03", true},
	} {
		var page platform.Posting
		page.OfferDate("phenom.postedDate", tc.day)
		p := Posting{PostedAt: page.PostedAt, DateFact: page.ResolveDate(time.Time{})}
		ex := existingSource{FirstSeen: *platform.PublicationTime(tc.first), SourceDate: page.PostedAt}
		p.resolveSource(platform.Phenom, ex, time.Now())
		prior := &platform.DateFact{Kind: "first_seen", Source: "legacy.workday.postedOn", Precision: "instant"}
		old := platform.PublicationTime(tc.raw)
		at, fact := chooseDate(old, prior, p.PostedAt, p.DateFact)
		if tc.accept {
			if !sameDate(at, page.PostedAt) || fact == nil || fact.Kind != "posted" || fact.Date != tc.day {
				t.Errorf("%s: expected posting, got %v %+v", tc.day, at, fact)
			}
		} else if fact != prior || at != old {
			t.Errorf("%s: accepted late day", tc.day)
		}
	}
}
