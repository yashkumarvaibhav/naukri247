package store

import (
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Only the canonical job and search index see these names. Source rows,
// identity comparisons, and content hashes keep the original city list.
func displayLocations(p Posting, stored []byte) ([]string, string) {
	if p.RemoteScope != "" || p.WorkMode == "remote" {
		return append([]string{}, p.Locations...), "ineligible"
	}
	if len(p.Locations) > 0 {
		return p.Locations, "source"
	}
	if (!slices.Contains(p.CountryCodes, "IN") && !p.LocationUnknown) || filter.ForeignWorksite(p.Title) {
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
	parse := filter.CityText
	if p.textPlatform == platform.Phenom {
		parse = filter.PhenomCityText
	}
	names, reason := parse(p.Title, text)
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

type cityWrites struct {
	ids    map[string]int16
	result *ApplyResult
}

func (c cityWrites) count(reason string) {
	switch reason {
	case "conflict":
		c.result.CityConflicts++
	case "foreign":
		c.result.CityForeign++
	}
}

func (c cityWrites) canonicalLocations(p Posting, stored []byte) ([]string, string) {
	names, reason := displayLocations(p, stored)
	c.count(reason)
	if len(names) == 0 || reason == "ineligible" {
		reason = ""
	}
	return names, string(extract.CityDetails(p.Details, reason))
}

// PreviewLocations predicts a fresh insert only. Files have no stored body.
func PreviewLocations(kind string, p Posting) ([]string, string) {
	if !p.HasPlain || strings.TrimSpace(p.Plain) == "" {
		return []string{}, "unavailable"
	}
	p.textPlatform = kind
	return displayLocations(cleanPosting(p), nil)
}
