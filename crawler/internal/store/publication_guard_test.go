package store

import (
	"fmt"
	"testing"
)

func TestPublicationViewDiscoveryBoundary(t *testing.T) {
	defer publicationFailure(t)
	// The first six rows are untouched 047 history. The rest receive explicit
	// facts only after migration. Discovery is at or just before midnight in India.
	st := migrateDateFixture(t, `
 INSERT INTO jobs.companies(name,domain) VALUES ('Orchard','orchard.test');
 INSERT INTO jobs.boards(company_id,platform,token,tenant,site,wd) VALUES
 (1,'ashby','orchard','','',''),(1,'workday','','orchard','Careers','wd5');
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,content_hash,description_hash,posted_at,first_seen_at)
 SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}','x','x',
 CASE WHEN i IN (1,7,14,15) THEN '2024-07-20 18:29:59.999999Z'::timestamptz
      WHEN i IN (2,6,8,16) THEN '2024-07-20 18:30:00Z'::timestamptz
      WHEN i IN (3,9,13) THEN '2024-07-20 18:30:00.000001Z'::timestamptz
      WHEN i IN (4,10) THEN '2024-07-21 18:30:00Z'::timestamptz
      WHEN i=12 THEN '2024-07-22 00:00Z'::timestamptz
      ELSE '2024-07-21 00:00Z'::timestamptz END,
 CASE WHEN i>=15 THEN '2024-07-20 18:29:59.999998Z'::timestamptz ELSE '2024-07-20 18:30:00Z'::timestamptz END
 FROM generate_series(1,16) i;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,content_hash,source_posted_at,last_seen_at)
 SELECT id,CASE WHEN id=6 THEN 2 ELSE 1 END,id::text,title,'x',posted_at,now() FROM jobs.jobs;`)
	ctx := t.Context()
	if _, err := st.pool.Exec(ctx, `UPDATE jobs.jobs SET date_fact=jsonb_build_object(
 'kind',CASE WHEN id=14 THEN 'online_since' ELSE 'posted' END,
 'source','fixture','date',to_char(posted_at AT TIME ZONE 'Asia/Kolkata','YYYY-MM-DD'),
 'precision',CASE WHEN id IN (11,12) THEN 'day' WHEN id=13 THEN 'unknown' ELSE 'instant' END)
 WHERE id>=7`); err != nil {
		t.Fatal(err)
	}
	for id := 1; id <= 16; id++ {
		usable := id == 1 || id == 2 || id == 7 || id == 8 || id == 11
		lateDay := id == 4 || id == 10 || id == 12 || id == 16
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT d.posted_within_eligible=$2 AND d.freshness_eligible=$2 AND d.newness_eligible=$2
 AND d.after_first_seen=$3 AND d.raw_posted_at=j.posted_at AND d.raw_posted_at=s.source_posted_at
 AND d.first_seen_at=j.first_seen_at
 AND d.effective_posted_at IS NOT DISTINCT FROM CASE WHEN $2 THEN j.posted_at END
 AND coalesce(d.effective_posted_at,d.first_seen_at)=CASE WHEN $2 THEN j.posted_at ELSE j.first_seen_at END
 AND d.publication_instant IS NOT DISTINCT FROM CASE WHEN j.id IN (7,8) THEN j.posted_at END
 AND (j.id<>6 OR d.date_kind='first_seen') AND (j.id<>14 OR d.date_kind='online_since')
 AND (j.id<>11 OR (d.date_precision='day' AND d.date_value=DATE '2024-07-21'))
 FROM jobs.published_job_dates d JOIN jobs.jobs j ON d.id=j.id JOIN jobs.job_sources s ON s.job_id=j.id
 WHERE d.id=$1`, id, usable, lateDay).Scan(&ok)
		if err != nil || !ok {
			fmt.Printf("::error title=%s::fixture %d expected usable=%t late day=%t\n", t.Name(), id, usable, lateDay)
			t.Error(id, ok, err)
		}
	}
}
