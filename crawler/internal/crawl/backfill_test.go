package crawl

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestReportConfirmations(t *testing.T) {
	var notes bytes.Buffer
	ist := time.FixedZone("IST", 5*3600+30*60)
	latest, err := ReportConfirmations("testdata/last-checked/reports", "testdata/last-checked/seeds", "testdata/last-checked/logs",
		ist, time.Date(2026, 12, 4, 0, 0, 0, 0, ist), &notes)
	if err != nil {
		t.Fatal(err)
	}
	want := map[seed.ReportBoard]string{
		{Platform: "workday", Key: "acme/Careers"}: "2026-12-01T16:00:00Z",
		{Platform: "lever", Key: "confirmed"}:      "2026-12-02T00:00:00Z",
		{Platform: "workday", Key: "old/Careers"}:  "2026-12-01T08:00:00Z",
	}
	if len(latest) != len(want) {
		t.Fatalf("got %v, want %v", latest, want)
	}
	for board, at := range want {
		if got := latest[board].Format(time.RFC3339); got != at {
			t.Fatalf("%+v: %s, want %s", board, got, at)
		}
	}
	if !strings.Contains(notes.String(), "report-20261203-1330.json skipped") {
		t.Fatalf("incomplete receipt did not produce a diagnostic: %s", &notes)
	}
	if strings.Contains(notes.String(), "report-20261201-1330.json skipped") {
		t.Fatalf("reconciled legacy log was skipped: %s", &notes)
	}
}
