package store

import (
	"slices"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

// Only the canonical job and search index see these names. Source rows,
// identity comparisons, and content hashes keep the original city list.
func displayLocations(p Posting, stored []byte) ([]string, string) {
	if len(p.Locations) > 0 {
		return p.Locations, "source"
	}
	if p.RemoteScope != "" || p.WorkMode == "remote" || (!slices.Contains(p.CountryCodes, "IN") && !p.LocationUnknown) || filter.ForeignWorksite(p.Title) {
		return []string{}, "ineligible"
	}
	text := p.Plain
	if !p.HasPlain {
		var err error
		text, err = readDescription(stored)
		if err != nil {
			return []string{}, "unclear"
		}
	}
	names, reason := filter.CityText(p.Title, text)
	if names == nil {
		names = []string{}
	}
	return names, reason
}

// A changed posting replaces an old inference. Never carry it forward
// through the normal union of source-supplied places.
func sourceLocations(names []string, origin string) []string {
	if origin == "text" || origin == "title" {
		return nil
	}
	return names
}

func canonicalLocations(p Posting, stored []byte) ([]string, string) {
	names, reason := displayLocations(p, stored)
	if len(names) == 0 {
		reason = ""
	}
	return names, string(extract.CityDetails(p.Details, reason))
}
