package store_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// The first two UTC days below are one creation day in India. The last
// row is just outside that day and must never supply a fifth vote.
func bulkJobs() string {
	const format = `{"id":"%s","title":"%s Engineer","department":"Engineering","location":"Pune","description":"Develop %s services in Python for order fulfilment.","requirements":"Experience with SQL","jobType":"Full-time","slug":"%s-engineer","benefits":"Health insurance","salaryRange":"INR 12-16 lakh","status":"ACTIVE","isActive":true,"closingDate":null,"deletedAt":null,"createdById":null,"createdAt":"%s"%s}`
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
	stage = "five independently eligible canonical creations"
	rows, token, err := crawl.PartialJSONPublication(ctx, st, options(), b, 1, 0, 6, false, "")
	if err != nil || len(rows) != 6 || len(token) != 64 {
		t.Fatal(rows, err)
	}
	for _, r := range rows {
		if r.Stored == nil {
			t.Fatal("lost raw stamp")
		}
		if r.Stored.UTC().Format("2006-01-02T15:04:05Z") == "2024-02-02T18:30:00Z" {
			if r.Eligible() || r.EffectiveKind != "first_seen" {
				t.Fatal("next IST day voted", r)
			}
			continue
		}
		if r.Status != "verify_legacy" || r.EffectiveKind != "online_since" || !r.CreationCluster || r.CreationVotes != 5 ||
			r.Fact == nil || !r.Fact.Creation || r.Fact.Kind != "online_since" || r.Fact.Date != "2024-02-02" ||
			r.Proposed == nil || !r.Proposed.Equal(*r.Stored) || !r.Proposed.Equal(*r.SourceDate) {
			fmt.Printf("::error title=%s::Stored job %d expected verify_legacy online_since with five votes, got %s %s with %d votes\n", t.Name(), r.JobID, r.Status, r.EffectiveKind, r.CreationVotes)
			t.Fatal(r)
		}
	}
}
