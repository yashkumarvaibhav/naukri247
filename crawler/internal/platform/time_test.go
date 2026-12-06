package platform

import "testing"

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
