package filter

import (
	"reflect"
	"testing"
)

func TestTaxonomyTitles(t *testing.T) {
	cases := []struct {
		title, dept string
		keep        bool
		unsure      bool
		needsJD     bool
		domains     []string
		subs        []string
		stage       string
		reason      string
	}{
		{"Software Engineer", "", true, false, false, []string{DomainSoftware}, []string{"software_general"}, StageTitle, ""},
		{"Backend Engineer", "", true, false, false, []string{DomainSoftware}, []string{"backend"}, StageTitle, ""},
		{"Full Stack Developer", "", true, false, false, []string{DomainSoftware}, []string{"full_stack"}, StageTitle, ""},
		{"Data Scientist", "", true, false, false, []string{DomainSoftware}, []string{"data_science"}, StageTitle, ""},
		{"ML Engineer - Full Stack", "", true, false, false, []string{DomainSoftware}, []string{"ai_ml", "full_stack"}, StageTitle, ""},
		{"SDE II - Gen AI", "", true, false, false, []string{DomainSoftware}, []string{"ai_ml", "software_general"}, StageTitle, ""},
		{"Embedded Software Engineer", "", true, false, false, []string{DomainHardware, DomainSoftware}, []string{"embedded_firmware"}, StageTitle, ""},
		{"Firmware Engineer", "", true, false, false, []string{DomainHardware, DomainSoftware}, []string{"embedded_firmware"}, StageTitle, ""},
		{"Hardware Engineer", "", true, false, false, []string{DomainHardware}, []string{"hardware_general"}, StageTitle, ""},
		{"Engineering Manager", "", true, false, false, []string{DomainSoftware}, []string{"engineering_management"}, StageTitle, ""},
		{"Finance Systems Engineer", "Finance", true, false, false, []string{DomainSoftware}, []string{"it_systems"}, StageTitle, ""},
		{"QA Engineer", "", true, false, false, []string{DomainSoftware}, []string{"qa_test"}, StageTitle, ""},
		{"DevOps Engineer", "", true, false, false, []string{DomainSoftware}, []string{"devops_cloud"}, StageTitle, ""},
		{"Product Manager", "", true, false, false, []string{DomainSoftware}, []string{"product_management"}, StageTitle, ""},
		{"UX Designer", "", true, false, false, []string{DomainSoftware}, []string{"ui_ux"}, StageTitle, ""},
		{"Technical Program Manager", "", true, false, false, []string{DomainSoftware}, []string{"technical_program"}, StageTitle, ""},
		{"Security Engineer", "", true, false, false, []string{DomainSoftware}, []string{"security"}, StageTitle, ""},
		{"Data Engineer", "", true, false, false, []string{DomainSoftware}, []string{"data_engineering"}, StageTitle, ""},
		{"Data Analyst", "", true, false, false, []string{DomainSoftware}, []string{"data_analytics"}, StageTitle, ""},
		{"Android Engineer", "", true, false, false, []string{DomainSoftware}, []string{"mobile"}, StageTitle, ""},
		{"Technical Writer", "", true, false, false, []string{DomainSoftware}, []string{"devrel_techwriting"}, StageTitle, ""},
		{"Solutions Architect", "", true, false, false, []string{DomainSoftware}, []string{"solutions_architecture"}, StageTitle, ""},

		{"Mechanical Engineer", "Engineering", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Civil Engineer", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Chemical Engineer", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Substation Engineer", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Pharmacy Intern", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Sales Engineer", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Solutions Consultant", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Graphic Designer", "Design", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Art Director, Generative AI", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Account Executive, AI Native", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Financial Analyst", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Nurse Practitioner", "", false, false, false, nil, nil, StageTitle, "excluded"},

		{"Engineer", "", false, false, true, nil, nil, "", ""},
		{"Staff Engineer", "", false, false, true, nil, nil, "", ""},
		{"Analyst", "", false, false, true, nil, nil, "", ""},
		{"Consultant", "", false, false, true, nil, nil, "", ""},
		{"Specialist", "", false, false, true, nil, nil, "", ""},
		{"Project Manager", "", false, false, true, nil, nil, "", ""},
		{"Electrical Engineer", "", false, false, true, nil, nil, "", ""},
		{"Financial Systems Lead", "", true, false, false, []string{DomainSoftware}, []string{"it_systems"}, StageTitle, ""},
		{"Senior Manager, Information Systems - Tax Technologies", "", true, false, false, []string{DomainSoftware}, []string{"it_systems"}, StageTitle, ""},
		{"Integration Architect – HR Applications", "", true, false, false, []string{DomainSoftware}, []string{"it_systems", "solutions_architecture"}, StageTitle, ""},
		{"Memory Circuit Design Engineer", "", true, false, false, []string{DomainHardware}, []string{"analog_mixed_signal"}, StageTitle, ""},
		{"Technical Service Desk Analyst L1", "", true, false, false, []string{DomainSoftware}, []string{"it_systems"}, StageTitle, ""},
		{"Manager, Technical Writing", "", true, false, false, []string{DomainSoftware}, []string{"devrel_techwriting"}, StageTitle, ""},
		{"Senior Technical Java Manager", "", true, false, false, []string{DomainSoftware}, []string{"backend", "engineering_management"}, StageTitle, ""},
		{"Presales Solution Architect", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"Production Engineering Manager", "", false, false, false, nil, nil, StageTitle, "excluded"},
		{"BA and Training Content Developer", "", false, false, false, nil, nil, StageTitle, "excluded"},

		{"Analyst", "Engineering", false, false, true, nil, nil, "", ""},
		{"Engineer", "Data", false, false, true, nil, nil, "", ""},
		{"Engineer", "Data Science", true, false, false, []string{DomainSoftware}, []string{"ai_ml"}, StageDepartment, ""},
		{"Analyst", "Sales", false, false, false, nil, nil, StageDepartment, "non_tech_department"},
		{"Solutions Engineer", "Sales", false, false, false, nil, nil, StageDepartment, "non_tech_department"},
		{"Manager", "Human Resources", false, false, false, nil, nil, StageDepartment, "non_tech_department"},
		{"Specialist", "Operations", false, false, false, nil, nil, StageDepartment, "non_tech_department"},
	}
	for _, tc := range cases {
		d := Classify(tc.title, tc.dept, "")
		if d.Keep != tc.keep || d.Unsure != tc.unsure || d.NeedsJD != tc.needsJD || d.Stage != tc.stage || d.DropReason != tc.reason || !reflect.DeepEqual(d.Domains, tc.domains) || !reflect.DeepEqual(d.Subdomains, tc.subs) {
			t.Errorf("%q dept %q → keep=%v unsure=%v needs=%v stage=%s reason=%s domains=%v subs=%v\n want keep=%v unsure=%v needs=%v stage=%s reason=%s domains=%v subs=%v",
				tc.title, tc.dept, d.Keep, d.Unsure, d.NeedsJD, d.Stage, d.DropReason, d.Domains, d.Subdomains,
				tc.keep, tc.unsure, tc.needsJD, tc.stage, tc.reason, tc.domains, tc.subs)
		}
	}
}

func TestJDDecidesAmbiguousAndRefines(t *testing.T) {
	req := "Requirements\nPython, Java, and Kubernetes.\nSQL.\n"
	d := Classify("Analyst", "", req)
	if !d.Keep || d.Stage != StageJD || d.Unsure || !reflect.DeepEqual(d.Subdomains, []string{"software_general"}) && !contains(d.Subdomains, "backend") && !contains(d.Subdomains, "devops_cloud") {
		t.Fatalf("ambiguous jd %+v", d)
	}
	if got := Classify("Analyst", "", "Requirements\nPython\n\nPreferred\nJava, Kubernetes, React, and SQL\n"); got.Keep {
		t.Fatalf("preferred skills kept a job: %+v", got)
	}
	ml := "Requirements\nBuild models in PyTorch and TensorFlow.\nPython and SQL.\n"
	got := Classify("Software Engineer", "", ml)
	if !got.Keep || got.Stage != StageTitle || !contains(got.Subdomains, "software_general") || !contains(got.Subdomains, "ai_ml") {
		t.Fatalf("refine %+v", got)
	}
	about := "About the company\nWe use Go every day.\n\nRequirements\nPython, Java, and Kubernetes.\n"
	if extra := Classify("Analyst", "", about); !extra.Keep {
		t.Fatalf("about section hid requirements: %+v", extra)
	}
	weak := "Requirements\nOwn the KYC review, IFRS filings, and pharmacy audits.\nPython, SQL, and Java.\n"
	if got := Classify("Associate", "", weak); got.Keep {
		t.Fatalf("non-tech signals lost: %+v", got)
	}
	if got := Classify("Associate", "", ""); !got.NeedsJD {
		t.Fatalf("missing jd %+v", got)
	}
	corroborated := "Requirements\nJava, Go, and Kubernetes.\n"
	if got := Classify("Engineer", "Engineering", corroborated); !got.Keep || !contains(got.Subdomains, "backend") {
		t.Fatalf("corroborated ambiguous title %+v", got)
	}
}

func TestScopeExclusionsAndEvidence(t *testing.T) {
	clinical := "Requirements\nProvide clinical consultation and bedside patient care.\n"
	if got := Classify("Consultant", "Weekday's Client via platform", clinical); got.Keep {
		t.Fatalf("clinical consultant kept %+v", got)
	}
	fitter := Classify("Industrial Insulation Fitter", "ENGINEERING", "")
	if fitter.Keep || !fitter.NeedsJD {
		t.Fatalf("fitter without a description %+v", fitter)
	}
	fitterDuties := Classify("Industrial Insulation Fitter", "ENGINEERING", "Requirements\nFit industrial insulation on piping.\n")
	if fitterDuties.Keep {
		t.Fatalf("fitter duties %+v", fitterDuties)
	}
	vague := Classify("Associate", "Software", "Requirements\nInstall industrial insulation on piping.\n")
	if vague.Keep || vague.Reason != "contrary_duties" || vague.EvidenceStrength != "contrary" {
		t.Fatalf("contrary duties %+v", vague)
	}
	intel := Classify("SOC Functional Validation", "", "Requirements\nC, C++, and Python.\n")
	if !intel.Keep || !contains(intel.Subdomains, "post_silicon_validation") || !contains(intel.Domains, DomainHardware) || intel.EvidenceStrength != "strong" {
		t.Fatalf("intel %+v", intel)
	}
	if intel.Primary[0].ID != "post_silicon_validation" || intel.Primary[0].Provenance != "title" {
		t.Fatalf("intel evidence %+v", intel.Primary)
	}
	support := Classify("Spanish Technical Support", "", "Requirements\nTroubleshoot the booking product for hotel staff.\n")
	if !support.Keep || !contains(support.Subdomains, "it_systems") || support.EvidenceStrength != "strong" {
		t.Fatalf("technical support %+v", support)
	}
	risk := "Requirements\nBuild credit-risk scorecards and estimate probability of default.\nPython and SQL for the portfolio analysis.\n"
	got := Classify("Risk Analyst", "Weekday's Client via platform", risk)
	if !got.Keep || !sameSet(got.Subdomains, []string{"data_analytics"}) || got.EvidenceStrength != "corroborated" {
		t.Fatalf("risk analyst %+v", got)
	}
	if got.Primary[0].ID != "data_analytics" || got.Primary[0].Provenance != "duties" {
		t.Fatalf("risk evidence %+v", got.Evidence())
	}
	collections := Classify("Risk Analyst", "Analytics", "Requirements\nOwn debt collection and collections consulting.\n")
	if collections.Keep {
		t.Fatalf("collections risk kept %+v", collections)
	}
	legacy := LegacyFlatEvidence([]string{"backend", "security"})
	if !legacy.LegacyFlat || legacy.EvidenceStrength != "legacy" || len(legacy.Primary) != 0 || len(legacy.Secondary) != 2 {
		t.Fatalf("legacy %+v", legacy)
	}
}

func TestChipsJD(t *testing.T) {
	text := "Requirements\nVerilog, SystemVerilog, and UVM.\n"
	d := Classify("Engineer", "Silicon", text)
	if !d.Keep || !contains(d.Domains, DomainHardware) {
		t.Fatalf("%+v", d)
	}
	if !contains(d.Subdomains, "asic_digital_design") && !contains(d.Subdomains, "design_verification") {
		t.Fatalf("subs %+v", d.Subdomains)
	}
}
