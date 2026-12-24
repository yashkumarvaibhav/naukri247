package parse

import "testing"

func TestMixedExperienceRange(t *testing.T) {
	if e, ok := StructuredExperience("6 Months - 2 Years"); !ok || e.MonthsMin != 6 || e.MonthsMax != 24 {
		t.Errorf("structured: %+v", e)
	}
	for _, text := range []string{"6 Months - 2 Years", "Experience: 6 Months - 2 Years", "6 months to 2 years of experience"} {
		e := ParseExperience("", text)
		if !e.Known || !e.MonthsKnown || e.MonthsMin != 6 || e.MonthsMax != 24 || e.Min != 0 || e.Max != 2 || e.MaxNil {
			t.Errorf("%q: %+v", text, e)
		}
	}
	if e := ParseExperience("", "Contract duration: 6 months. Minimum 2 years of experience."); !e.Known || e.MonthsKnown || e.Min != 2 {
		t.Errorf("unrelated amounts: %+v", e)
	}
}
