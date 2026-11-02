package filter

import "testing"

func TestTechTable(t *testing.T) {
	cases := []struct {
		title, dept, cat string
		keep, unsure     bool
	}{
		{"Software Engineer", "", CatSoftware, true, false},
		{"Backend Engineer", "", CatSoftware, true, false},
		{"Frontend Engineer", "Engineering", CatSoftware, true, false},
		{"Full Stack Developer", "", CatSoftware, true, false},
		{"Engineering Manager", "Engineering", CatSoftware, true, false},
		{"Data Scientist", "", CatML, true, false},
		{"Data Engineer", "", CatData, true, false},
		{"Machine Learning Engineer", "", CatML, true, false},
		{"MLOps Engineer", "", CatML, true, false},
		{"DevOps Engineer", "", CatDevOps, true, false},
		{"Site Reliability Engineer", "", CatDevOps, true, false},
		{"QA Engineer", "", CatQA, true, false},
		{"SDET", "", CatQA, true, false},
		{"Security Engineer", "", CatSecurity, true, false},
		{"Product Manager", "", CatProduct, true, false},
		{"Product Designer", "", CatDesign, true, false},
		{"UX Designer", "", CatDesign, true, false},
		{"Technical Program Manager", "", CatTPM, true, false},
		{"Embedded Software Engineer", "", CatHardware, true, false},
		{"IT Support Engineer", "", CatIT, true, false},
		{"Firmware Engineer", "", CatHardware, true, false},
		{"Cloud Engineer", "", CatDevOps, true, false},
		{"Data Analyst", "", CatData, true, false},
		{"Android Engineer", "", CatSoftware, true, false},
		{"iOS Engineer", "", CatSoftware, true, false},
		{"Platform Engineer", "", CatDevOps, true, false},
		{"Test Engineer", "", CatQA, true, false},
		{"Application Security Engineer", "", CatSecurity, true, false},
		{"Technical Support Engineer", "", CatIT, true, false},
		{"Member of Technical Staff", "", CatSoftware, true, false},
		{"Account Executive", "", "", false, false},
		{"Sales Manager", "Sales", "", false, false},
		{"Sales Engineer", "", "", false, false},
		{"Recruiter", "", "", false, false},
		{"HR Business Partner", "Human Resources", "", false, false},
		{"Financial Analyst", "Finance", "", false, false},
		{"Legal Counsel", "Legal", "", false, false},
		{"Marketing Manager", "Marketing", "", false, false},
		{"Customer Success Manager", "", "", false, false},
		{"Office Manager", "", "", false, false},
		{"Business Development Manager", "", "", false, false},
		{"Talent Acquisition Partner", "", "", false, false},
		{"Operations Manager", "Operations", "", false, false},
		{"Nurse Practitioner", "", "", false, false},
		{"Fashion Designer", "", "", false, false},
		{"Analyst", "Engineering", CatUnsure, true, true},
		{"Analyst", "Sales", "", false, false},
		{"Consultant", "", CatUnsure, true, true},
		{"Business Analyst", "", CatUnsure, true, true},
		{"Technical Writer", "", CatUnsure, true, true},
		{"Program Manager", "", CatUnsure, true, true},
		{"Graphic Designer", "Design", CatUnsure, true, true},
		{"Specialist", "", CatUnsure, true, true},
		{"Manager", "Human Resources", "", false, false},
	}
	if len(cases) < 40 {
		t.Fatalf("need >=40, have %d", len(cases))
	}
	for _, tc := range cases {
		cat, keep, unsure := ClassifyTech(tc.title, tc.dept)
		if keep != tc.keep || unsure != tc.unsure || (tc.keep && cat != tc.cat) {
			t.Errorf("%q dept %q → cat=%s keep=%v unsure=%v, want cat=%s keep=%v unsure=%v",
				tc.title, tc.dept, cat, keep, unsure, tc.cat, tc.keep, tc.unsure)
		}
	}
}
