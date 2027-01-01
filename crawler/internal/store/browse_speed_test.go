package store

import (
	_ "embed"
	"testing"
)

//go:embed testdata/browse_scale.sql
var browseScale string

//go:embed testdata/browse_compare.sql
var browseCompare string

func TestBrowseSpeed(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, sql := range []string{browseScale, browseCompare} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("%+v", err)
		}
	}
	rows, err := tx.Query(ctx, "SELECT label,ms::float8,blocks FROM measurements")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var label string
		var ms float64
		var blocks int64
		if err := rows.Scan(&label, &ms, &blocks); err != nil {
			t.Fatal(err)
		}
		t.Logf("browse %s %.2f ms %d buffers", label, ms, blocks)
		if blocks > 60000 {
			t.Errorf("%s exceeded 60000 buffers", label)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
