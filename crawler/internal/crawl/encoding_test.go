package crawl

import (
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"testing"
)

func TestStoreTextEncoding(t *testing.T) {
	p := platform.Posting{Title: "Lead \x96 IB Tech", DescriptionPlain: "भारत\xa0team", Department: "R&D – दिल्ली"}
	row := toStore(p, filter.Place{}, filter.Decision{}, true)
	if row.Title != "Lead – IB Tech" || row.Plain != "भारत\u00a0team" || row.Department != p.Department {
		t.Fatalf("%q %q %q", row.Title, row.Plain, row.Department)
	}
}
