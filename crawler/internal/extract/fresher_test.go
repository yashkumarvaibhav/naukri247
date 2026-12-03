package extract

import (
	"encoding/json"
	"testing"
)

func TestFresherEligibilityReasons(t *testing.T) {
	for _, tc := range []struct {
		title, text, reason, source string
	}{
		{"Backend Engineer", "0–1 years of experience", "low_experience_minimum", "rules"},
		{"Engineer", "1–4 years of experience", "low_experience_minimum", "rules"},
		{"Engineer", "12+ months of experience", "low_experience_minimum", "rules"},
		{"Engineer", "Up to six months of experience", "", ""},
		{"Engineer", "18+ months of experience", "", ""},
		{"Engineer", "No prior experience is required.", "no_experience_required", "rules"},
		{"Engineer", "Who can apply: Freshers can apply.", "freshers_can_apply", "rules"},
		{"Engineer", "Recent graduates are welcome and will receive training.", "graduate_eligibility", "rules"},
		{"Engineer", "We are open to new grads.", "graduate_eligibility", "rules"},
		{"Engineer", "Entry-level position.", "entry_level_eligibility", "rules"},
		{"Engineer", "Who can apply: 2025/2026 graduates are eligible.", "eligible_batch", "rules"},
		{"Engineer", "Eligible batches: 2025/2026.", "eligible_batch", "rules"},
		{"Engineer", "Who can apply: 2025/2026 graduates.", "eligible_batch", "rules"},
		{"Engineer", "Our CEO addressed the class of 2026 graduation ceremony.", "", ""},
		{"Engineer", "This role is an internship.", "internship", "rules"},
		{"Engineer", "This is a summer internship.", "internship", "rules"},
		{"Engineer", "You should have completed a six-month internship.", "", ""},
		{"Internship – Electrical Engineer", "", "internship", "title"},
		{"Electronics Apprentice", "", "apprenticeship", "title"},
		{"Graduate Software Engineer", "", "early_career_title", "title"},
		{"Entry Level Designer", "", "early_career_title", "title"},
		{"Jr. Data Analyst", "", "early_career_title", "title"},
		{"Engineering Trainee", "", "early_career_title", "title"},
		{"Internship Program Coordinator", "", "", ""},
		{"Mentor for Junior Engineers", "", "", ""},
		{"Junior Engineer – 3+ years", "Freshers can apply.", "", ""},
		{"Associate Engineer", "", "", ""},
		{"Software Engineer", "Mentor junior engineers and guide trainees.", "", ""},
		{"Software Engineer", "You will work with our interns and recent graduates.", "", ""},
		{"Software Engineer", "We manage recent graduates eligible for the training programme.", "", ""},
		{"Software Engineer", "Work with junior staff. Freshers can apply.", "freshers_can_apply", "rules"},
		{"Software Engineer", "Preferred Qualifications:\nNew grads welcome.", "", ""},
		{"Software Engineer", "Freshers can apply. Experienced candidates only.", "", ""},
		{"Junior Engineer", "New grads are not eligible.", "", ""},
		{"Junior Engineer", "Minimum 2 years of experience.", "", ""},
		{"Engineering Intern", "At least 24 months of experience in embedded software.", "", ""},
		{"Engineer", "1–2 years of overall experience. At least 2 years of experience with Python.", "", ""},
		{"Engineer", "Junior applicants welcome. 4 years of experience. 0–1 years of experience.", "", ""},
		{"Senior Engineer", "0–1 years of experience.", "", ""},
		{"Staff Engineer", "Freshers can apply.", "", ""},
		{"Platform Architect", "Freshers can apply.", "", ""},
		{"Technical Lead", "Recent graduates are welcome.", "", ""},
		{"Principal Analyst", "", "", ""},
		{"Assistant Manager", "Eligible batches: 2025/2026.", "", ""},
		{"Director of Engineering", "No experience required.", "", ""},
		{"Head of People", "Entry-level position.", "", ""},
		{"VP, Engineering", "Recent graduates are welcome.", "", ""},
	} {
		t.Run(tc.title+"/"+tc.text, func(t *testing.T) {
			res := Run(Input{Title: tc.title, Text: tc.text})
			var details Details
			if err := json.Unmarshal(res.DetailsJSON, &details); err != nil {
				t.Fatal(err)
			}
			want := tc.reason != ""
			if (details.FresherFriendly != nil) != want || res.Fresher != want || (details.FresherFriendlyReason != nil) != want {
				t.Fatalf("flag=%t details=%s", res.Fresher, res.DetailsJSON)
			}
			if want && (details.FresherFriendlyReason.Value != tc.reason || details.FresherFriendlyReason.Source != tc.source) {
				t.Fatalf("reason=%+v want %s from %s", details.FresherFriendlyReason, tc.reason, tc.source)
			}
			if canonical := CanonicalDetails(res.DetailsJSON); string(canonical) != string(res.DetailsJSON) {
				t.Fatalf("details lost on round trip: %s", canonical)
			}
		})
	}
}
