package crawl

import (
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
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

func TestStructuredDeadlineSurvivesBodyReuse(t *testing.T) {
	old := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	next := old.AddDate(0, 0, 9)
	p := platform.Posting{Title: "Developer", ApplyBy: &next}
	row := reuseStoredBody(toStore(p, filter.Place{}, filter.Decision{}, false), store.SourceInfo{ApplyBy: &old, Details: []byte(`{"apply_by":{"value":"2026-11-10","source":"rules"},"shift":{"value":"night"}}`)})
	if row.ApplyBy == nil || !row.ApplyBy.Equal(next) || !strings.Contains(string(row.Details), "2026-11-19") || !strings.Contains(string(row.Details), "night") {
		t.Fatalf("%s", row.Details)
	}
}

func TestIgnoredValidityDoesNotFallBackToExpiredText(t *testing.T) {
	const body = `<script type="application/ld+json">{"@type":"JobPosting","title":"Developer","description":"Apply by 2026-11-01","validThrough":"2099-12-31","url":"https://example.test/jobs/42"}</script>`
	rows, broken := jsonld.ParseJobPostings(body, "https://example.test/jobs/42", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if broken || len(rows) != 1 {
		t.Fatal("open job lost")
	}
	got := toStore(rows[0], filter.Place{}, filter.Decision{}, true)
	if got.ApplyBy != nil || strings.Contains(string(got.Details), `"apply_by"`) {
		t.Fatalf("expired fallback: %s", got.Details)
	}
}
