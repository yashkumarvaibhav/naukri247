package crawl

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestObservedJSONTitle(t *testing.T) {
	for _, tc := range []struct {
		title, id string
		want      bool
	}{
		{"JDE Technical", "a", true}, {"Technical Lead-App Development", "b", true},
		{"Technical Lead", "c", false}, {"JDE Technical", "", false}, {"Automation Engineer", "d", false},
	} {
		p := platform.Posting{Title: tc.title, SourceJobID: tc.id}
		listing := filter.ClassifyListing(tc.title, "")
		observed := filter.ClassifyWithBoilerplate(tc.title, "", "", nil)
		if confirmedEmptyJSON(p, listing, observed) != tc.want {
			t.Errorf("%s / %s", tc.title, tc.id)
		}
		if confirmedEmptyJSON(p, listing, listing) {
			t.Error("unobserved listing confirmed")
		}
	}
}
