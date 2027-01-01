package careerpage

import (
	"slices"
	"testing"
)

func TestCountryMenuBesideShortRoles(t *testing.T) {
	card := func(title string) string {
		return "<article><h3>" + title + "</h3><p>Location: Pune</p><p>Experience: 2 years</p><button>Apply</button></article>"
	}
	body := `<div class="country-selector">` + card("MY") + card("AU") + card("IT") + `</div><div aria-label="Language menu">` + card("English") + card("QA") + `</div>`
	for _, code := range []string{"MY", "AU", "fr", "en-US"} {
		body += card(code)
	}
	want := []string{"SRE", "QA", "CTO", "PMO", "SAP", "IT", "BDM", "GET", "IC design"}
	for _, title := range want {
		body += card(title)
	}
	var got []string
	for _, p := range parse(t, "page", body, nil).Postings {
		got = append(got, p.Title)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
