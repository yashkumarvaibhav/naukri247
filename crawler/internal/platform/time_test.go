package platform

import (
	"testing"
	"time"
)

func TestParsePublicationTime(t *testing.T) {
	got := ParseTime("2026-03-02 04:52:14 UTC")
	if got == nil || got.UTC().Format("2006-01-02T15:04:05Z07:00") != "2026-03-02T04:52:14Z" {
		t.Fatalf("freshteam timestamp %v", got)
	}
	if got := ParseTime("2026-11-28"); got == nil || got.Format("2006-01-02") != "2026-11-28" {
		t.Fatalf("date-only %v", got)
	}
	for _, raw := range []string{
		"",
		"yesterday",
		"3 days ago",
		"0001-01-01T00:00:00",
		"0001-01-01T00:00:00Z",
		"739955",
		"16 May 2024",
		"2026-03-02 04:52:14 GMT",
	} {
		if got := ParseTime(raw); got != nil {
			t.Fatalf("%q parsed as %v", raw, got)
		}
	}
}

func TestNoAgeOrEpoch(t *testing.T) {
	for _, s := range []string{"Posted Today", "Posted Yesterday", "Posted 30+ Days Ago", "3 Days Ago", "1970-01-01", "1900-01-01", "9999-12-31"} {
		if ParsePostedOn(s, time.Now()) != nil {
			t.Error(s)
		}
	}
}
