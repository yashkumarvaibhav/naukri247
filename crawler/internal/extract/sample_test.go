package extract

import (
	"fmt"
	"strings"
	"testing"
)

// TestFixedSample compares the previous rules with part-1 extraction on one
// fixed set of 30 pattern postings. These are not a saved public crawl.
func TestFixedSample(t *testing.T) {
	type row struct {
		title    string
		text     string
		city     bool
		oldMode  string
		wantMode string
		wantExp  bool
		wantPay  bool
	}
	rows := []row{
		{"Software Engineer", "Build APIs in Java and PostgreSQL.", true, "onsite", "unknown", false, false},
		{"Backend Engineer", "Hybrid role. 3 days a week in office.", true, "onsite", "hybrid", false, false},
		{"Platform Engineer", "This role is remote for India.", false, "remote", "remote", false, false},
		{"SRE", "5 days a week in office in Bengaluru.", true, "onsite", "onsite", false, false},
		{"Support Engineer", "This role follows a US shift.", true, "onsite", "unknown", false, false},
		{"Data Engineer", "3+ years of experience in Kubernetes.", true, "onsite", "unknown", true, false},
		{"Analyst", "0-2 yrs of relevant experience.", true, "onsite", "unknown", true, false},
		{"Backend Engineer", "Minimum of 5 years of experience.", true, "onsite", "unknown", true, false},
		{"Data Scientist", "18 months of experience with Python.", true, "onsite", "unknown", true, false},
		{"Software Engineer", "At least 2 years of experience in Go.", true, "onsite", "unknown", true, false},
		{"Fresher Software Engineer", "2025/2026 graduates. B.Tech in Computer Science.", true, "onsite", "unknown", false, false},
		{"Backend Intern", "6 month internship. Stipend of ₹25,000 per month.", true, "onsite", "unknown", true, false},
		{"Software Engineer", "India pay is 18-24 LPA CTC. USD $120,000 - $150,000.", true, "onsite", "unknown", false, true},
		{"Software Engineer", "USD $140,000 - $180,000 per year for US locations.", true, "onsite", "unknown", false, false},
		{"QA Engineer", "Salary of ₹80,000 per month.", true, "onsite", "unknown", false, true},
		{"Designer", "12 LPA fixed pay.", true, "onsite", "unknown", false, true},
		{"Associate", "Immediate joiners preferred.", true, "onsite", "unknown", false, false},
		{"Engineer", "Notice period of 30 days.", true, "onsite", "unknown", false, false},
		{"Engineer", "Two-year service agreement.", true, "onsite", "unknown", false, false},
		{"Engineer", "There is no bond.", true, "onsite", "unknown", false, false},
		{"Network Engineer", "CCNA and fluent in English.", true, "onsite", "unknown", false, false},
		{"Security Engineer", "CISSP and PMP are preferred. Night shift.", true, "onsite", "unknown", false, false},
		{"Program Manager", "Apply by 15 March 2026. Date of joining: 1 July 2026.", true, "onsite", "unknown", false, false},
		{"Consultant", "Hiring for our client, a leading MNC.", true, "onsite", "unknown", false, false},
		{"Software Engineer", "Requirements\nProficient in Go and Python.\nPreferred\nKubernetes.", true, "onsite", "unknown", false, false},
		{"Staff Engineer", "10+ years of experience. UK shift.", true, "onsite", "unknown", true, false},
		{"Junior Engineer", "Class of 2026. CGPA of 7.5. 60% throughout. No active backlogs.", true, "onsite", "unknown", false, false},
		{"Engineer", "Master's in ECE or equivalent experience. Flexible hours.", true, "onsite", "unknown", false, false},
		{"Engineer", "Rotational shift. Any degree.", true, "onsite", "unknown", false, false},
		{"Data Apprentice", "12 month apprenticeship. Japanese language required.", true, "onsite", "unknown", false, false},
	}
	if len(rows) != 30 {
		t.Fatalf("sample %d", len(rows))
	}
	var beforeMode, afterMode, beforeExp, afterExp, beforePay, afterPay int
	var detailsTotal int
	matched, predicted := 0, 0
	for i, row := range rows {
		got := Run(Input{Title: row.title, Text: row.text, LocationMode: "unknown"})
		if row.oldMode == "onsite" && row.city {
			beforeMode++
		}
		if got.WorkMode == row.wantMode {
			matched++
		} else {
			t.Errorf("row %d mode got %s want %s", i, got.WorkMode, row.wantMode)
		}
		predicted++
		if got.WorkMode != "" && got.WorkMode != "unknown" {
			afterMode++
		}
		oldExp := legacyExp(row.title, row.text)
		if oldExp {
			beforeExp++
		}
		if got.Exp.Known {
			afterExp++
		}
		if row.wantExp && !got.Exp.Known {
			t.Errorf("row %d missing exp", i)
		}
		oldPay := legacyPay(row.text)
		if oldPay {
			beforePay++
		}
		if got.Pay.SalaryKnown == row.wantPay {
			matched++
		} else {
			t.Errorf("row %d pay known %v want %v", i, got.Pay.SalaryKnown, row.wantPay)
		}
		predicted++
		if got.Pay.SalaryKnown {
			afterPay++
		}
		detailsTotal += len(got.DetailsJSON)
	}
	avg := detailsTotal / len(rows)
	prec := float64(matched) / float64(predicted)
	fmt.Printf("extraction sample jobs=%d details_avg=%d precision=%.3f before_mode=%d after_mode=%d before_exp=%d after_exp=%d before_pay=%d after_pay=%d\n",
		len(rows), avg, prec, beforeMode, afterMode, beforeExp, afterExp, beforePay, afterPay)
	if prec < 0.95 {
		t.Fatalf("precision %.3f", prec)
	}
	if avg > 1100 {
		t.Fatalf("details avg %d", avg)
	}
	// The legacy counter still treats the words fresher and intern as experience.
	// A qualitative range requires an explicit cue in the description (D-083).
	if afterExp+2 < beforeExp {
		t.Fatalf("experience fill regressed %d -> %d", beforeExp, afterExp)
	}
}

func legacyExp(title, text string) bool {
	blob := strings.ToLower(title + "\n" + text)
	if strings.Contains(blob, "years") || strings.Contains(blob, "yrs") || strings.Contains(blob, "fresher") || strings.Contains(blob, "intern") {
		return strings.Contains(blob, "year") || strings.Contains(blob, "yrs") || strings.Contains(blob, "fresher") || strings.Contains(title, "Intern")
	}
	return false
}

func legacyPay(text string) bool {
	low := strings.ToLower(text)
	return strings.Contains(low, "lpa") || strings.Contains(low, "$") || strings.Contains(text, "₹")
}
