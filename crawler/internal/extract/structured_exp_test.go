package extract

import (
	"strings"
	"testing"
)

func TestStructuredExperienceWinsOverDescription(t *testing.T) {
	r := Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "5 - 7 Years"})
	if !r.Exp.Known || r.Exp.Min != 5 || r.Exp.Max != 7 || r.ExpSource != "api" {
		t.Fatalf("exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	if !strings.Contains(string(r.DetailsJSON), `"exp_min":{"value":5,"source":"api"`) {
		t.Fatalf("details %s", r.DetailsJSON)
	}
	// Unstructured values leave the description rules in charge.
	r = Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "Experienced"})
	if r.Exp.Min != 2 || r.Exp.Max != 4 || r.ExpSource != "rules" {
		t.Fatalf("fallback exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	if !strings.Contains(string(r.DetailsJSON), `"exp_min":{"value":2,"source":"rules"`) {
		t.Fatalf("details %s", r.DetailsJSON)
	}
	r = Run(Input{Title: "Software Engineer", Text: "Build APIs.", Experience: "Fresher"})
	if !r.Exp.Known || r.Exp.Min != 0 || r.Exp.Max != 1 || !r.Fresher {
		t.Fatalf("fresher exp=%+v fresher=%v", r.Exp, r.Fresher)
	}
}
