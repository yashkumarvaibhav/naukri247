package careerpage

import (
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

func TestCardHeadingLine(t *testing.T) {
	// Trimmed Spintly disclosures. IDs and normalized facts from the live rows.
	cards := []struct{ title, line, id, cities, mode, extra string }{
		{"Backend Support Engineer", "Fatorda, Margao- India • Full-Time • Onsite / Remote",
			"15a3d89f037594a65a06d923f1d0170161efc1b41dab76e83064080999f34c3d", "Margao", "hybrid", "<ul><li>Experience: 1+ years</li></ul>"},
		{"Technical Support Engineer", "Bangalore - India • Full-Time • Onsite / Remote",
			"ca9c63a91df74a207bf130e6936aa7a9ac9ab2a74a5b7c0d396863faa1f1426c", "Bengaluru", "hybrid", ""},
		{"Lead Qualification Specialist", "Goa - India • Full-Time • Onsite",
			"477f957d26b23a31a93395244fcd37c583ff2aba0434ab1afa4dbb509b255f6d", "Goa", "onsite", ""},
	}
	var body strings.Builder
	for _, c := range cards {
		body.WriteString(`<details class="co-job"><summary><span><b>` + c.title + `</b><small>` + c.line +
			`</small></span><i></i></summary><div class="co-job__body"><p>Requirements: Support customer teams.</p>` + c.extra + `<button>Apply now</button></div></details>`)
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
			strings.Join(place.Cities, "; ") != c.cities || facts.WorkMode != c.mode {
			t.Errorf("%s: got %s %s %v %s %q", c.title, p.Title, p.SourceJobID, place.Cities, facts.WorkMode, p.DescriptionPlain)
		}
	}
}

func TestOtherCardHeadingLines(t *testing.T) {
	for _, c := range []struct{ title, header, line, id string }{
		{"AI Engineer", `<details><summary><b>AI Engineer</b><span>Phoenix AI</span><span>2–5 years · Jaipur · Full time</span><i>Details +</i></summary>`,
			"2–5 years · Jaipur · Full time", "f4fec08ae68d20d099eb84d7198e65348f5bf0eacafd0566ce1f1edff8673c30"},
		{"MDR Team Lead – IR", `<button class="cr-job-btn"><span class="cr-job-head"><span class="cr-job-title">MDR Team Lead – IR</span><span class="cr-job-meta"><span>Bengaluru (Preferred) | Work From Home</span><span>7–10 Years</span><span>MDR &amp; Incident Response</span></span></span></button>`,
			"Bengaluru (Preferred) | Work From Home", "179bdf3ca193a3267ce158b5f5983b65b1fdf4d162d62fea64af5f855c95daea"},
	} {
		body := c.header + `<p>Requirements: Build and maintain software systems.</p><button>Apply now</button>`
		if strings.HasPrefix(body, "<details>") {
			body += "</details>"
		}
		r := parse(t, "page", body, nil)
		if len(r.Postings) != 1 || r.Postings[0].Title != c.title || r.Postings[0].SourceJobID != c.id || !strings.Contains(r.Postings[0].DescriptionPlain, c.line) {
			t.Errorf("%s: got %+v", c.title, r.Postings)
		}
	}
}
