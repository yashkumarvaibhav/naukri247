package crawl

import (
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestClosingSource(t *testing.T) {
	d := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	p := platform.Posting{Title: "Developer", DescriptionPlain: "Apply by 2026-11-01", ApplyBy: &d}
	got := toStore(p, filter.Place{}, filter.Decision{}, true)
	if got.ApplyBy == nil || !got.ApplyBy.Equal(d) || !strings.Contains(string(got.Details), "jsonld.validThrough") {
		t.Fatalf("%s", got.Details)
	}
	p.ApplyBy = nil
	if toStore(p, filter.Place{}, filter.Decision{}, false).ApplyBy != nil {
		t.Fatal("incomplete detail")
	}
	p.SharedApply = true
	if toStore(p, filter.Place{}, filter.Decision{}, true).ApplyBy != nil {
		t.Fatal("shared application")
	}
}
