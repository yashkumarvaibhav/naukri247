// Package postingtest checks saved reader fixtures against the posting days
// and exact evidence names from 4aac3820, before the label merge.
package postingtest

import (
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Days checks every dated position in fixture order, including repeated titles.
func Days(t *testing.T, posts []platform.Posting, source string, days ...string) {
	t.Helper()
	if len(posts) != len(days) {
		t.Fatalf("got %d postings, want %d", len(posts), len(days))
	}
	for i, p := range posts {
		f := p.ResolveDate(time.Time{})
		if days[i] == "" && f == nil {
			continue
		}
		if f == nil || f.Date != days[i] || f.Source != source {
			t.Errorf("fixture row %d: got %+v, want %q %q", i, f, days[i], source)
		}
	}
}
