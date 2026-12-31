package careerpage

import (
	"slices"
	"testing"
)

func TestCountryMenuBesideShortRoles(t *testing.T) {
	body := `<div class="country-selector">` + actionCard("MY", "#", "Apply") + actionCard("AU", "#", "Apply") + actionCard("IT", "#", "Apply") + `</div><div aria-label="Language menu">` + actionCard("English", "#", "Apply") + `</div>`
	for _, code := range []string{"MY", "AU", "fr"} {
		body += actionCard(code, "#", "Apply")
	}
	want := []string{"SRE", "QA", "CTO", "PMO", "SAP", "IT", "BDM", "GET", "IC design"}
	for _, title := range want {
		body += actionCard(title, "#", "Apply")
	}
	var got []string
	for _, p := range parse(t, "page", body, nil).Postings {
		got = append(got, p.Title)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
