package careerpage

import (
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

func TestCardHeadingLine(t *testing.T) {
	// Trimmed Spintly disclosures. IDs and normalized facts from the live rows.
	cards := []struct{ title, line, id, cities, mode string }{
		{"Backend Support Engineer", "Fatorda, Margao- India • Full-Time • Onsite / Remote",
			"15a3d89f037594a65a06d923f1d0170161efc1b41dab76e83064080999f34c3d", "Margao", "hybrid"},
		{"Technical Support Engineer", "Bangalore - India • Full-Time • Onsite / Remote",
			"ca9c63a91df74a207bf130e6936aa7a9ac9ab2a74a5b7c0d396863faa1f1426c", "Bengaluru", "hybrid"},
		{"Lead Qualification Specialist", "Goa - India • Full-Time • Onsite",
			"477f957d26b23a31a93395244fcd37c583ff2aba0434ab1afa4dbb509b255f6d", "Goa", "onsite"},
	}
	var body strings.Builder
	for _, c := range cards {
		body.WriteString(`<details class="co-job"><summary><span><b>` + c.title + `</b><small>` + c.line +
			`</small></span><i></i></summary><div class="co-job__body"><p>Requirements: Support customer teams.</p><button>Apply now</button></div></details>`)
	}
	r := parse(t, "page", body.String(), nil)
	if len(r.Postings) != len(cards) {
		t.Fatalf("got %d postings, want %d", len(r.Postings), len(cards))
	}
	for i, p := range r.Postings {
		c := cards[i]
		var locs []filter.Loc
		for _, l := range p.Locations {
			locs = append(locs, filter.Loc{Text: l.Text})
		}
		place := filter.DecidePosting(p.Title, locs, true)
		facts := extract.Run(extract.Input{Title: p.Title, Text: p.DescriptionPlain, LocationMode: place.WorkMode})
		if p.Title != c.title || p.SourceJobID != c.id || !strings.HasPrefix(p.DescriptionPlain, c.line) ||
			strings.Join(place.Cities, "; ") != c.cities || facts.WorkMode != c.mode || facts.JobType != "full-time" {
			t.Errorf("%s: got %s %s %v %s %s %q", c.title, p.Title, p.SourceJobID, place.Cities, facts.WorkMode, facts.JobType, p.DescriptionPlain)
		}
	}
}
