package crawl

import (
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// Only JSONL consumers see review flags. No changes to the applied posting.
type keptFile struct {
	store.Posting
	SeedCompany        string
	DisplayLocations   []string
	DisplayOrigin      string
	LocationReview     bool
	HiringOrganization string   `json:",omitempty"`
	CompanyName        string   `json:",omitempty"`
	EmployerReview     string   `json:",omitempty"`
	DetailLocalities   []string `json:",omitempty"`
}

func fileEvidence(b seed.Board, p store.Posting) keptFile {
	cities, why := store.PreviewLocations(b.Platform, p)
	row := keptFile{Posting: p, SeedCompany: b.Company, DisplayLocations: cities, DisplayOrigin: why,
		LocationReview: !slices.Equal(cities, p.Locations) || why == "conflict" || why == "unclear" || why == "foreign" || why == "unavailable"}
	if b.Platform != platform.Phenom {
		return row
	}
	e := p.Evidence
	row.HiringOrganization, row.CompanyName, row.DetailLocalities = e.HiringOrganization, e.CompanyName, e.Localities
	switch {
	case e.HiringOrganization == "":
		row.EmployerReview = "unresolved"
	case !strings.EqualFold(e.HiringOrganization, b.Company) || e.CompanyName != "" && !strings.EqualFold(e.CompanyName, e.HiringOrganization):
		row.EmployerReview = "hold"
	default:
		row.EmployerReview = "match"
	}
	for _, locality := range e.Localities {
		for _, part := range strings.FieldsFunc(locality, func(r rune) bool { return r == '/' || r == ',' }) {
			if !slices.Contains(cities, filter.IndiaCity(part)) {
				row.LocationReview = true
			}
		}
	}
	if len(cities) > 0 && filter.PhenomPlaceReview(p.Title, p.Plain, cities) {
		row.LocationReview = true
	}
	return row
}
