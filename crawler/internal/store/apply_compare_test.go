package store

import (
	"context"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Retain nulls and distinguish a clock carried forward from one set by this
// crawl. Publication stamps, dates, facts, deadlines and revisions stay exact.
var boardClock = regexp.MustCompile(`"([a-z_]+_at|first_seen|last_run)": "[0-9]{4}-[0-9]{2}-[0-9]{2}T[^"]+"`)

type boardImage struct {
	rows      map[string][]string
	result    ApplyResult
	snapshots []Snapshot
}

func boardRows(t *testing.T, s *Store, clocks map[string]string, step string) map[string][]string {
	t.Helper()
	ctx := t.Context()
	tables, err := s.pool.Query(ctx, "SELECT tablename FROM pg_tables WHERE schemaname='jobs' ORDER BY tablename")
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(tables, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, name := range names {
		expr := "to_jsonb(r)"
		// Compare marker counts. Separate writer runs receive different transaction IDs.
		if name == "browse_dirty" {
			expr += " - 'writer'"
		}
		// The serial writer iterates a Go map when assigning fingerprint IDs.
		if name == "expired_jobs" {
			expr += " - 'id'"
		}
		rows, err := s.pool.Query(ctx, "SELECT ("+expr+")::text FROM "+pgx.Identifier{"jobs", name}.Sanitize()+" r")
		if err != nil {
			t.Fatal(err)
		}
		data, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		for i, row := range data {
			data[i] = boardClock.ReplaceAllStringFunc(row, func(field string) string {
				if strings.HasPrefix(field, `"posted_at":`) || strings.HasPrefix(field, `"source_posted_at":`) {
					return field
				}
				if clocks[field] == "" {
					clocks[field] = boardClock.FindStringSubmatch(field)[1] + "@" + step
				}
				return clocks[field]
			})
		}
		slices.Sort(data)
		out[name] = data
	}
	return out
}

func TestBoardWriterParity(t *testing.T) {
	want := map[string]boardImage{}
	for _, version := range []string{"serial", "grouped"} {
		if !t.Run(version, func(t *testing.T) {
			s, admin := cutover047(t)
			ctx := t.Context()
			if err := s.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			if err := s.reset(ctx); err != nil {
				t.Fatal(err)
			}
			apply := s.ApplyBoard
			if version == "serial" {
				apply = s.oldApplyBoard
			}
			var snapshots []Snapshot
			s.SetPreDeleteHook(func(_ context.Context, ss []Snapshot) error {
				snapshots = slices.Clone(ss)
				slices.SortFunc(snapshots, func(a, b Snapshot) int { return int(a.JobID - b.JobID) })
				return nil
			})
			in := syntheticBoard(t, s)
			_, board, err := s.EnsureBoard(ctx, "Acme", "acme.test", "lever", "acme", "", "", "", true)
			if err != nil {
				t.Fatal(err)
			}
			clocks := map[string]string{}
			var previous map[string][]string
			check := func(step string, input ApplyInput) {
				t.Helper()
				snapshots = nil
				result, err := apply(ctx, input)
				if (err != nil) != (step == "rollback") {
					t.Fatalf("%s: %v", step, err)
				}
				if step == "304" && len(snapshots) != 5 {
					t.Fatalf("got %d snapshots", len(snapshots))
				}
				rows := boardRows(t, admin, clocks, step)
				if step == "rollback" && !reflect.DeepEqual(previous, rows) {
					t.Fatal("partial board committed")
				}
				previous = rows
				got := boardImage{rows, result, snapshots}
				if version == "serial" {
					want[step] = got
					return
				}
				ref := want[step]
				if !reflect.DeepEqual(got, ref) {
					for table, data := range rows {
						if !slices.Equal(data, ref.rows[table]) {
							for i, row := range data {
								if i < len(ref.rows[table]) && row != ref.rows[table][i] {
									old := ref.rows[table][i]
									k := 0
									for k < min(len(row), len(old)) && row[k] == old[k] {
										k++
									}
									t.Fatalf("%s %s row %d near byte %d: %.90s vs %.90s", step, table, i, k, row[max(0, k-25):], old[max(0, k-25):])
								}
								if i >= len(ref.rows[table]) {
									t.Fatalf("%s %s row %d differs (counts %d/%d)", step, table, i, len(data), len(ref.rows[table]))
								}
							}
							t.Fatalf("%s %s row count differs", step, table)
						}
					}
					t.Fatalf("%s results %+v/%+v or snapshots differ", step, result, ref.result)
				}
			}
			for i := range in.Postings {
				if i%3 == 0 {
					in.Postings[i].Locations = []string{"Delhi", "Mumbai"}
				}
			}
			in.Postings[4].Locations = nil
			in.Postings = append(in.Postings, in.Postings[1])
			check("seed", in)
			if n := fillVectors(t, s, 1); n != 300 {
				t.Fatalf("seeded %d vectors", n)
			}
			cutoverExec(t, s, `INSERT INTO jobs.apply_link_overrides(job_id,url,evidence_url,source_apply_url,reason)
                SELECT id,'https://example.com/replacement','https://example.com/proof','https://example.com/previous','fixture replacement'
                FROM jobs.jobs WHERE id<=5`)
			cutoverExec(t, s, `INSERT INTO jobs.publication_holds(job_id,reason,batch_id) SELECT min(id),'fixture','batch' FROM jobs.jobs`)
			other := in
			other.BoardID, other.Platform = board, "lever"
			other.Postings = slices.Clone(in.Postings[280:300])
			for i := range other.Postings {
				other.Postings[i].SourceJobID = "other-" + other.Postings[i].SourceJobID
			}
			check("shared", other)
			sibling := other.Postings[0]
			sibling.SourceJobID = "sibling"
			sibling.Locations = []string{"Kolkata"}
			other.Postings = append(other.Postings, sibling)
			check("attach", other)
			other.Postings[0].Plain += " updated"
			siblingDay := time.Date(2025, 6, 9, 0, 0, 0, 0, time.UTC)
			other.Postings[0].PostedAt = &siblingDay
			other.Postings[len(other.Postings)-1].Plain += " changed"
			check("siblings", other)
			day := time.Date(2025, 6, 10, 0, 0, 0, 0, time.UTC)
			for i := range in.Postings {
				p := &in.Postings[i]
				switch i % 4 {
				case 0:
					p.PostedAt = &day
				case 1:
					p.Plain += " Python"
					p.Locations = []string{"Chennai"}
					p.Subdomains = []string{"backend"}
				case 2:
					p.ListSignature = "new"
				}
			}
			partial := in
			partial.Truncated = true
			partial.Postings = in.Postings[:180]
			partial.ConfirmedPartialIDs = []string{"1", "2"}
			partial.ListCities = map[string][]string{"5": {"Kochi"}}
			partial.ScopeUpdates = []ScopeUpdate{{SourceJobID: "8"}, {SourceJobID: "9"}, {SourceJobID: "8"}, {SourceJobID: "unknown"}}
			check("partial", partial)
			bad := in
			bad.Postings = slices.Clone(in.Postings)
			for i := range bad.Postings {
				bad.Postings[i].Title += " changed"
			}
			bad.Postings[165].Title = "bad\x00title"
			check("rollback", bad)
			in.Postings = in.Postings[:285]
			check("first miss", in)
			in.Postings = in.Postings[:275]
			check("move", in)
			in.Postings = nil
			in.NotModified = true
			check("304", in)
			in.NotModified = false
			in.Postings = syntheticBoard(t, s).Postings
			check("return", in)
		}) {
			return
		}
	}
}
