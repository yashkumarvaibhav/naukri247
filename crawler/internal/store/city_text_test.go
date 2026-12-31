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

func TestBackfillCityText(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Example", "example.test", "greenhouse", "example", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("one", "https://example.test/jobs/one", "ONE")
	p.Locations = nil
	p.Plain = "Location: Pune"
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Example", Platform: "greenhouse", Postings: []Posting{p}}
	if _, err = s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err = s.pool.Exec(ctx, `UPDATE jobs.jobs SET locations='{}',details=details-'city_source'; UPDATE jobs.job_search SET city_ids='{}'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.pool.Exec(ctx, `UPDATE jobs.job_sources SET raw_location='Thrissur, Kerala, India'`); err != nil {
		t.Fatal(err)
	}
	if counts, err := s.BackfillCities(ctx, false); err != nil || counts["source_pending"] != 1 {
		t.Fatalf("raw source: %v %v", counts, err)
	}
	if _, err = s.pool.Exec(ctx, `UPDATE jobs.job_sources SET raw_location='India'`); err != nil {
		t.Fatal(err)
	}
	for i, apply := range []bool{false, true, true} {
		counts, err := s.BackfillCities(ctx, apply)
		var ok bool
		if err != nil || counts["text"] != []int{1, 1, 0}[i] {
			t.Fatalf("step %d: %v %v", i, counts, err)
		}
		err = s.pool.QueryRow(ctx, `SELECT (j.locations=ARRAY['Pune'] AND cardinality(q.city_ids)=1 AND coalesce(j.details->>'city_source','')='text')=$1 AND cardinality(s.source_locations)=0
 FROM jobs.jobs j JOIN jobs.job_sources s ON j.id=s.job_id JOIN jobs.job_search q ON j.id=q.job_id`, apply).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	in.Postings = nil
	in.PresentSourceIDs = []string{"one"}
	in.ListCities = map[string][]string{"one": {"Mumbai"}}
	if _, err = s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var replaced bool
	if err = s.pool.QueryRow(ctx, `SELECT locations=ARRAY['Mumbai'] AND details->>'city_source'='source' FROM jobs.jobs`).Scan(&replaced); err != nil || !replaced {
		t.Fatalf("presence-only replacement: %v", err)
	}
}

func TestCityEligibility(t *testing.T) {
	for _, p := range []Posting{{CountryCodes: []string{"GB"}}, {CountryCodes: []string{"IN"}, RemoteScope: "india"}, {WorkMode: "remote", LocationUnknown: true}, {}} {
		p.Title = "Developer - BLR"
		if names, _ := displayLocations(p, nil); len(names) > 0 {
			t.Fatal(names)
		}
	}
}

func TestCityAbstentionCounts(t *testing.T) {
	var result ApplyResult
	c := cityWrites{result: &result}
	for _, text := range []string{"Location: Hyderabad / Dubai", "Location: Pune\nLocation: Mumbai", "Location: India"} {
		names, _ := c.canonicalLocations(Posting{CountryCodes: []string{"IN"}, Plain: text, HasPlain: true}, nil)
		if len(names) != 0 {
			t.Fatal(names)
		}
	}
	if result.CityForeign != 1 || result.CityConflicts != 1 {
		t.Fatal(result)
	}
}
