package extract

import (
	"strings"
	"testing"
)

func TestStructuredExperienceWinsOverDescription(t *testing.T) {
	whole := Run(Input{Title: "Engineer", Text: "Experience: 8-11 years", Experience: "Fresher"})
	if whole.ExpSource != "rules" || whole.Exp.Min != 8 || whole.Fresher || whole.EarlyCareerCue != "" {
		t.Errorf("whole job %+v", whole.Coverage)
	}
	r := Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "5 - 7 Years"})
	if !r.Exp.Known || r.Exp.Min != 5 || r.Exp.Max != 7 || r.ExpSource != "api" {
		t.Fatalf("exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	if !strings.Contains(string(r.DetailsJSON), `"exp_min":{"value":5,"source":"api"`) {
		t.Fatalf("details %s", r.DetailsJSON)
	}
	stored, err := ExtractStoredCoverage("Backend Engineer", "Freshers can apply. We need 2-4 years of experience with Go.", "full-time", r.DetailsJSON)
	if err != nil || stored.Exp.Min != 5 || stored.Exp.Max != 7 || stored.ExpSource != "api" || stored.Fresher {
		t.Fatalf("stored coverage=%+v err=%v", stored, err)
	}
	// Unstructured values leave the description rules in charge.
	r = Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "Experienced"})
	if r.Exp.Min != 2 || r.Exp.Max != 4 || r.ExpSource != "rules" {
		t.Fatalf("fallback exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	if !strings.Contains(string(r.DetailsJSON), `"exp_min":{"value":2,"source":"rules"`) {
		t.Fatalf("details %s", r.DetailsJSON)
	}
	// A mixed-unit sum is read as months and still wins over the description.
	r = Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "1 year 6 months"})
	if !r.Exp.Known || r.Exp.Min != 1 || r.Exp.Max != 2 || !r.Exp.MonthsKnown || r.Exp.MonthsMin != 18 || r.ExpSource != "api" {
		t.Fatalf("mixed exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	// A range or an alternative that mixes years and months is unsupported, so the description decides.
	r = Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "1 year to 6 months"})
	if r.Exp.Min != 2 || r.Exp.Max != 4 || r.Exp.MonthsKnown || r.ExpSource != "rules" {
		t.Fatalf("mixed range exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	r = Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "1 year or 6 months"})
	if r.Exp.Min != 2 || r.Exp.Max != 4 || r.Exp.MonthsKnown || r.ExpSource != "rules" {
		t.Fatalf("mixed alternative exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	r = Run(Input{Title: "Backend Engineer", Text: "We need 2-4 years of experience with Go.", Experience: "1 year and 6 months"})
	if !r.Exp.Known || r.Exp.Min != 1 || r.Exp.Max != 2 || !r.Exp.MonthsKnown || r.Exp.MonthsMin != 18 || r.ExpSource != "api" {
		t.Fatalf("additive mixed exp=%+v source=%s", r.Exp, r.ExpSource)
	}
	r = Run(Input{Title: "Software Engineer", Text: "Build APIs.", Experience: "Fresher"})
	if !r.Exp.Known || r.Exp.Min != 0 || r.Exp.Max != 1 || !r.Fresher {
		t.Fatalf("fresher exp=%+v fresher=%v", r.Exp, r.Fresher)
	}
	if strings.Contains(string(r.DetailsJSON), "employer_numeric_experience") ||
		!strings.Contains(string(r.DetailsJSON), `"employer_early_career_cue":{"value":"fresher","source":"api"`) {
		t.Fatalf("qualitative experience details %s", r.DetailsJSON)
	}
}
