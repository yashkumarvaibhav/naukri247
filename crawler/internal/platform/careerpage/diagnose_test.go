package careerpage

import (
	"fmt"
	"strings"
	"testing"
)

func TestDiagnoseSavedCards(t *testing.T) {
	body := []byte(`<article><h3>Atlas Engineer</h3><p>Location: Pune</p>
		<a href="/role?id=7">Details</a><a href="/apply">Apply now</a></article>
		<article><h3>Cloud Engineer</h3><p>Location: Delhi</p>
		<a href="#open">Apply</a><a href="mailto:jobs@example.org">Apply</a>
		<a href="https://elsewhere.example/role">Details</a>
		<a href="/info.pdf">View more</a><a href="/roles/8">Explore this vacancy</a></article>
		<article><h3>Data Analyst</h3><p>Location: Pune</p><button>Apply now</button></article>`)
	rows, err := Diagnose(board("page"), body)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	if rows[0].Candidate != cardHost+"/role?id=7" || rows[0].Reason != "needs_detail" || len(rows[0].Links) != 2 ||
		rows[0].Links[0].Reason != "selected" || rows[0].Links[1].Reason != "form_or_login" {
		t.Fatal(rows[0])
	}
	if rows[1].Candidate != "" || rows[1].Reason != "no_eligible_link" || len(rows[1].Links) != 5 {
		t.Fatal(rows[1])
	}
	for i, want := range []string{"fragment", "email", "off_origin", "download", "unrecognized_label"} {
		if got := rows[1].Links[i].Reason; got != want {
			t.Errorf("link %d got %q want %q", i, got, want)
		}
	}
	if rows[2].Reason != "no_link" || len(rows[2].Links) != 0 {
		t.Fatal(rows[2])
	}
	// The trace must use the reader's IDs even when details are absent.
	result, err := Read(board("page"), func(u string) ([]byte, error) {
		if u == base {
			return body, nil
		}
		return nil, ErrMissingFile
	})
	if err != nil || len(result.Postings) != len(rows) {
		t.Fatal(result, err)
	}
	for i, p := range result.Postings {
		if p.SourceJobID != rows[i].ID || p.Title != rows[i].Title {
			t.Fatal(p, rows[i])
		}
	}
}

func TestDiagnoseSharedAndBudget(t *testing.T) {
	var body strings.Builder
	for i := range MaxDetails + 3 {
		fmt.Fprintf(&body, `<article><h3>Atlas Engineer %d</h3><p>Location: Pune</p><a href="/role/%d">Details</a></article>`, i, max(i, 1))
	}
	rows, err := Diagnose(board("page"), []byte(body.String()))
	if err != nil || len(rows) != MaxDetails+3 {
		t.Fatal(err, len(rows))
	}
	for _, r := range rows[:2] {
		if r.Reason != "shared_destination" || r.Candidate != "" || len(r.Links) != 1 || r.Links[0].Reason != r.Reason {
			t.Fatal(r)
		}
	}
	if rows[MaxDetails+1].Reason != "needs_detail" || rows[MaxDetails+2].Reason != "over_cold_budget" {
		t.Fatal(rows[MaxDetails+1:])
	}
}

func TestDiagnoseJSONPrecedence(t *testing.T) {
	body := []byte(`[{"id":42,"title":"Map Designer","location":"Pune","experience":"3 years","applyUrl":"#apply","jobUrl":"/roles/42"},
		{"title":"Map Developer","location":"Delhi","experience":"4 years","jobUrl":"/roles/43"},
		{"title":"Cloud Engineer","location":"Delhi","experience":"4 years"}]`)
	rows, err := Diagnose(board("json"), body)
	if err != nil || len(rows) != 3 {
		t.Fatal(rows, err)
	}
	if rows[0].ID != "42" || rows[0].Candidate != "" || len(rows[0].Links) != 2 ||
		rows[0].Links[0].Reason != "fragment" || rows[0].Links[1].Reason != "shadowed_field" ||
		rows[1].Candidate != "https://lilac.example/roles/43" || rows[2].Reason != "no_link" {
		t.Fatal(rows)
	}
}

func TestDiagnoseRequiredDetail(t *testing.T) {
	rows, err := Diagnose(board("links"), []byte(`<a href="/jobs/map-developer">Map Developer</a>`))
	if err != nil || len(rows) != 1 || rows[0].Reason != "required_detail" || rows[0].Candidate != cardHost+"/jobs/map-developer" {
		t.Fatal(rows, err)
	}
	if _, err := Diagnose(board("page"), []byte("<p>Loading...</p>")); err == nil {
		t.Fatal("unreadable page counted as empty")
	}
}

func TestDiagnoseIgnoredTargets(t *testing.T) {
	// These are useful clues to a human even when the reader cannot use
	// them. No selector, script or unsupported field may become a candidate.
	html := []byte(`<article><h3>Map Developer</h3><p>Location: Pune</p>
		<button data-bs-target="#panel">Details</button>
		<button data-url="/role/17">Apply</button>
		<form action="/submit-application"><input type="file"></form></article>
		<article><h3>Map Analyst</h3><p>Location: Pune</p>
		<a href="javascript:void(0)">Apply</a><a href="?lang=en&amp;utm_source=card">Details</a></article>`)
	rows, err := Diagnose(board("page"), html)
	if err != nil || len(rows) != 2 || len(rows[0].Links) != 3 || len(rows[1].Links) != 2 {
		t.Fatal(rows, err)
	}
	for i, reasons := range [][]string{{"panel_control", "non_anchor_control", "form_action"}, {"script", "same_page"}} {
		if rows[i].Candidate != "" || rows[i].Reason != "no_eligible_link" {
			t.Fatal(rows[i])
		}
		for j, reason := range reasons {
			if rows[i].Links[j].Reason != reason {
				t.Errorf("row %d link %d: %+v", i, j, rows[i].Links[j])
			}
		}
	}
}

func TestDiagnoseUnsupportedRowFields(t *testing.T) {
	body := []byte(`[{"id":17,"title":"Map Developer","location":"Pune","experience":"3 years",
		"details_url":"/role/17","permalink":"https://jobs.example/17","description":"https is a protocol"}]`)
	rows, err := Diagnose(board("json"), body)
	if err != nil || len(rows) != 1 || rows[0].Candidate != "" || rows[0].Reason != "no_eligible_link" || len(rows[0].Links) != 2 {
		t.Fatal(rows, err)
	}
	for i, want := range []string{"/role/17", "https://jobs.example/17"} {
		if h := rows[0].Links[i]; h.Ref != want || h.Reason != "unsupported_field" {
			t.Fatal(h)
		}
	}
}
