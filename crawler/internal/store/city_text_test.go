package store

import (
	"context"
	"testing"
)

func TestCityTextStorage(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Example", "example.test", "greenhouse", "example", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("one", "https://example.test/jobs/one", "ONE")
	p.Locations = nil
	p.Plain = "Location: Bangalore"
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Example", Platform: "greenhouse"}
	apply := func() {
		in.Postings = []Posting{p}
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	check := func(city, origin string, n int) {
		t.Helper()
		var ok bool
		err := s.pool.QueryRow(ctx, `SELECT coalesce(array_to_string(j.locations,','),'')=$1 AND
 coalesce(j.details->>'city_source','')=$2 AND cardinality(s.source_locations)=$3 AND
 cardinality(q.city_ids)=cardinality(j.locations) AND
 NOT EXISTS (SELECT FROM jobs.cities WHERE id=ANY(q.city_ids) AND name<>$1)
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id`, city, origin, n).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("expected %q from %q source count %d: %v", city, origin, n, err)
		}
	}
	apply()
	check("Bengaluru", "text", 0)
	apply()
	check("Bengaluru", "text", 0)
	p.Title = "Engineer - CHN"
	p.Plain = "Build services."
	apply()
	check("Chennai", "title", 0)
	p.WorkMode = "remote"
	p.RemoteScope = "india"
	apply()
	check("", "", 0)
	p.WorkMode = "onsite"
	p.RemoteScope = ""
	apply()
	check("Chennai", "title", 0)
	p.Locations = []string{"Pune"}
	apply()
	check("Pune", "source", 1)
}
