package crawl

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestOwnCardIsDisplayOnly(t *testing.T) {
	p := platform.Posting{Title: "Systems Engineer", DescriptionPlain: "Build reliable services.", ClosingText: "Mumbai, Maharashtra Experience: 3 years", ApplyURL: "https://jobs.example.test/systems-engineer-chennai"}
	place := filter.Place{Keep: true, LocationUnknown: true}
	for _, fresh := range []bool{false, true} {
		row := toStore(p, place, filter.Decision{}, fresh)
		if row.CareerCard != p.ClosingText || len(row.Locations) != 0 || !row.LocationUnknown || row.RemoteScope != "" || row.Title != p.Title || row.ApplyURL != p.ApplyURL || fresh && row.Plain != p.DescriptionPlain {
			t.Fatal(row)
		}
	}
}
