package store

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

type leverHistoryCase struct {
	name             string
	peers, votes     int
	url, hash, stamp bool // change only the second link of the last job
	seenDelta        time.Duration
}

func TestLegacyLeverConflicts(t *testing.T) {
	cases := []leverHistoryCase{
		{name: "four_with_duplicate", peers: 3, votes: 4, seenDelta: time.Hour},
		{name: "five_with_duplicate", peers: 4, votes: 5, seenDelta: time.Hour},
		{name: "at_discovery", peers: 4, votes: 5},
		{name: "after_discovery", peers: 4, votes: 4, seenDelta: -time.Millisecond},
	}
	for _, conflict := range []leverHistoryCase{
		{name: "url", url: true},
		{name: "hash", hash: true},
		{name: "stamp", stamp: true},
		{name: "url_hash", url: true, hash: true},
		{name: "url_stamp", url: true, stamp: true},
		{name: "hash_stamp", hash: true, stamp: true},
		{name: "url_hash_stamp", url: true, hash: true, stamp: true},
	} {
		// Test both a false fifth vote and false membership in a real cluster.
		for _, n := range []int{4, 5} {
			c := conflict
			c.name = fmt.Sprintf("%s_with_%d_peers", c.name, n)
			c.peers, c.votes, c.seenDelta = n, n, time.Hour
			cases = append(cases, c)
		}
	}

	// One 047 installation, one employer, isolated India days. The shared
	// job and its peers straddle UTC midnight within each India day.
	var sql strings.Builder
	sql.WriteString(`
 INSERT INTO jobs.companies(name,domain) VALUES ('Orchard','orchard.test');
 INSERT INTO jobs.boards(company_id,platform,token,site,tenant) VALUES
 (1,'lever','orchard','',''),(1,'lever','grove','','');`)
	base := time.Date(2024, 2, 1, 19, 0, 0, 0, time.UTC)
	last := 0
	for i, c := range cases {
		last += c.peers + 1
		at := base.AddDate(0, 0, i)
		fmt.Fprintf(&sql, `
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
                       content_hash,description_hash,posted_at,first_seen_at,apply_url)
 SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}','x','x',
        CASE WHEN i=%[1]d THEN '%[2]s' ELSE '%[3]s' END::timestamptz,
        CASE WHEN i=%[1]d THEN '%[4]s' ELSE '%[5]s' END::timestamptz,
        'https://orchard.test/jobs/'||i
 FROM generate_series(%[6]d,%[1]d) i ORDER BY i;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,
                              content_hash,source_posted_at,first_seen_at,last_seen_at)
 SELECT id,1,id::text,title,apply_url,apply_url,content_hash,posted_at,first_seen_at,now()
 FROM jobs.jobs AS j WHERE j.id BETWEEN %[6]d AND %[1]d ORDER BY j.id;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,
                              content_hash,source_posted_at,first_seen_at,last_seen_at)
 SELECT id,2,'copy-'||id,title,link,link,CASE WHEN %[7]t THEN 'y'::bytea ELSE content_hash END,
        CASE WHEN %[8]t THEN posted_at+interval '1 millisecond' ELSE posted_at END,first_seen_at,now()
 FROM jobs.jobs CROSS JOIN LATERAL (SELECT CASE WHEN %[9]t THEN apply_url||'/other' ELSE apply_url END AS link) l
 WHERE id=%[1]d;`, last, at.Format(time.RFC3339), at.Add(6*time.Hour).Format(time.RFC3339),
			at.Add(c.seenDelta).Format(time.RFC3339Nano), at.Add(7*time.Hour).Format(time.RFC3339),
			last-c.peers, c.hash, c.stamp, c.url)
	}
	sql.WriteString(`
 INSERT INTO jobs.job_search(job_id,subdomains,job_type,work_mode,fresher_friendly,posted_on)
 SELECT id,subdomains,job_type,work_mode,false,(posted_at AT TIME ZONE 'UTC')::date FROM jobs.jobs;`)
	st := migrateDateFixture(t, sql.String())
	var cursor int64
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer publicationFailure(t)
			c.check(t, st, base.AddDate(0, 0, i), cursor)
		})
		cursor += int64(c.peers + 2) // primary links followed by one sibling
	}
}

func (c leverHistoryCase) check(t *testing.T, st *Store, at time.Time, cursor int64) {
	ctx := t.Context()
	day := at.Add(6 * time.Hour).Format(time.DateOnly)
	var votes int
	if err := st.pool.QueryRow(ctx, `SELECT votes FROM jobs.creation_day_counts
 WHERE company_id=1 AND creation_day::text=$1`, day).Scan(&votes); err != nil || votes != c.votes {
		t.Errorf("India day %s votes=%d want %d, err=%v", day, votes, c.votes, err)
	}

	b := seed.Board{Company: "Orchard", Domain: "orchard.test", Platform: platform.Lever, Token: "orchard"}
	main, err := st.StoredPublication(ctx, b, 1, cursor, c.peers+1, false)
	if err != nil || len(main) != c.peers+1 {
		t.Fatalf("primary preview rows=%d err=%v", len(main), err)
	}
	b.Token = "grove"
	copyRows, err := st.StoredPublication(ctx, b, 2, cursor, 1, false)
	if err != nil || len(copyRows) != 1 || copyRows[0].JobID != main[c.peers].JobID {
		t.Fatalf("sibling preview missing or wrong canonical job, err=%v", err)
	}
	for i, r := range append(main, copyRows[0]) {
		shared, sibling := i >= c.peers, i > c.peers
		creation := !shared || c.votes > c.peers
		sourceProof := creation || shared && !sibling && c.seenDelta >= 0
		cluster := creation && c.votes == 5
		kind, review := "posted", ""
		if cluster {
			kind = "online_since"
		}
		if !creation {
			review = "legacy.lever.unverified"
		}
		stamp, seen := at.Add(6*time.Hour), at.Add(7*time.Hour)
		if shared {
			stamp, seen = at, at.Add(c.seenDelta)
		}
		sourceStamp := stamp
		if sibling && c.stamp {
			sourceStamp = stamp.Add(time.Millisecond)
		}
		proof := &platform.DateFact{Kind: "posted", Source: "lever.createdAt", Creation: true, Precision: "instant", Date: day}
		var jobFact, sourceFact *platform.DateFact
		if creation {
			jobFact = proof
		}
		if sourceProof {
			sourceFact = proof
		}
		wantURL, wantHash := fmt.Sprintf("https://orchard.test/jobs/%d", r.JobID), "x"
		if sibling && c.url {
			wantURL += "/other"
		}
		if sibling && c.hash {
			wantHash = "y"
		}
		if r.ApplyNorm != wantURL || string(r.hash) != wantHash {
			t.Errorf("source %d URL/hash got %s/%s want %s/%s", r.SourceID, r.ApplyNorm, r.hash, wantURL, wantHash)
		}
		if !sameFact(r.StoredFact, jobFact) || !sameFact(r.SourceFact, sourceFact) ||
			r.rawJobFact != nil || r.rawSourceFact != nil || !sameDate(r.Stored, &stamp) ||
			!sameDate(r.SourceDate, &sourceStamp) || !r.FirstSeen.Equal(seen) {
			t.Errorf("source %d job proof=%+v source proof=%+v, want %+v / %+v at %v / %v, got %v / %v seen %v",
				r.SourceID, r.StoredFact, r.SourceFact, jobFact, sourceFact, stamp, sourceStamp, r.Stored, r.SourceDate, r.FirstSeen)
		}
		if r.EffectiveKind != kind || r.CreationCluster != cluster || r.LegacyReview != review ||
			r.Eligible() || r.BatchID != 0 || shared && r.Status != "shared_review" {
			t.Errorf("stored preview source %d got %s %s cluster=%t review=%q want %s cluster=%t review=%q without write",
				r.SourceID, r.Status, r.EffectiveKind, r.CreationCluster, r.LegacyReview, kind, cluster, review)
		}
		if sibling {
			continue
		}
		usable := !cluster && !stamp.After(seen)
		source, precision := "legacy.posted_at", "unknown"
		if creation {
			source, precision = "lever.createdAt", "instant"
		}
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT d.date_kind=$2 AND d.date_source=$3 AND d.date_precision=$4
 AND d.date_value::text=$5 AND NOT d.approximate AND NOT d.after_first_seen AND d.creation_cluster=$6
 AND d.raw_posted_at=j.posted_at AND d.first_seen_at=j.first_seen_at
 AND q.posted_on=(j.posted_at AT TIME ZONE 'UTC')::date
 AND d.effective_posted_at IS NOT DISTINCT FROM CASE WHEN $7 THEN j.posted_at END
 AND d.publication_instant IS NOT DISTINCT FROM CASE WHEN $8 THEN j.posted_at END
 AND d.posted_within_eligible=$7 AND d.freshness_eligible=$7 AND d.newness_eligible=$7
 FROM jobs.published_job_dates d JOIN jobs.jobs j ON j.id=d.id JOIN jobs.job_search q ON q.job_id=j.id
 WHERE d.id=$1`, r.JobID, kind, source, precision, day, cluster, usable, creation && usable).Scan(&ok)
		if err != nil || !ok {
			t.Errorf("job %d want %s %s %s day=%s cluster=%t usable=%t, err=%v", r.JobID, kind, source, precision, day, cluster, usable, err)
		}
	}

	// Fresh one-row previews use the entire stored day. An exact repeat
	// on the good link alone cannot resolve a shared identity.
	b.Token = "orchard"
	for _, index := range []int{0, c.peers} {
		row := main[index]
		preview, err := st.PublicationWindow(ctx, b, 1, row.SourceID-1, 1)
		if err != nil || len(preview) != 1 || preview[0].SourceID != row.SourceID {
			t.Fatalf("preview cursor for source %d, err=%v", row.SourceID, err)
		}
		p := platform.Posting{SourceJobID: row.SourceJobID, Title: row.title, ApplyURL: row.ApplyNorm}
		stamp, status := at.Add(6*time.Hour), "unchanged"
		if index == c.peers {
			stamp, status = at, "shared_review"
		}
		p.OfferDate("lever.createdAt", stamp.Format(time.RFC3339))
		preview[0].Assess(platform.Lever, p)
		if err := st.PlanPublication(ctx, preview); err != nil {
			t.Fatal(err)
		}
		got := preview[0]
		if got.Fact == nil || !got.Fact.Creation || got.Status != status || got.Eligible() ||
			got.CreationCluster != row.CreationCluster || got.EffectiveKind != row.EffectiveKind {
			t.Errorf("one-link preview job %d got %s %s cluster=%t, want %s %s cluster=%t",
				got.JobID, got.Status, got.EffectiveKind, got.CreationCluster, status, row.EffectiveKind, row.CreationCluster)
		}
	}
}
