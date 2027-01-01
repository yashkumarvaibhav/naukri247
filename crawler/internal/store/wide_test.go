package store

import "testing"

func TestWideRefresh(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	company, board, err := s.EnsureBoard(ctx, "Coral Finch", "coral.test", "greenhouse", "coral", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("one", "https://coral.test/jobs/one", "ONE")
	p.Locations = nil
	p.Plain = "Join our database engineering team."
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Coral Finch", Platform: "greenhouse", Postings: []Posting{p}}
	for _, v := range []struct{ raw, line, city string }{
		{"India India", "India", ""},
		{"Ernakulam, Kerala, India", "", "Ernakulam"},
		{"Gujarat, India", "Gujarat, India", ""},
	} {
		in.RawLocations = map[string]string{p.SourceJobID: v.raw}
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
		if _, err := s.pool.Exec(ctx, "SELECT jobs.prepare_browse()"); err != nil {
			t.Fatal(err)
		}
		var line, city string
		var n int
		if err := s.pool.QueryRow(ctx, `SELECT coalesce(j.place_line,''),coalesce(j.locations[1],''),cardinality(q.city_ids)
 FROM jobs.published_jobs j JOIN jobs.job_search q ON q.job_id=j.id
 JOIN jobs.published_browse_order b ON b.id=j.id AND b.locations=j.locations
 JOIN jobs.jobs original ON original.id=j.id AND cardinality(original.locations)=0`).Scan(&line, &city, &n); err != nil {
			t.Fatal(err)
		}
		if line != v.line || city != v.city || (n == 1) != (city != "") {
			t.Fatalf("%s: got %q %q %d", v.raw, line, city, n)
		}
	}
}
