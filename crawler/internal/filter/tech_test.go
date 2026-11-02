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
		{"Analyst", "Engineering", CatSoftware, true, false},
		{"Analyst", "Sales", "", false, false},
		{"Consultant", "", CatUnsure, true, true},
		{"Business Analyst", "", CatUnsure, true, true},
		{"Technical Writer", "", CatIT, true, false},
		{"Program Manager", "", CatUnsure, true, true},
		{"Graphic Designer", "Design", "", false, false},
		{"Specialist", "", CatUnsure, true, true},
		{"Manager", "Human Resources", "", false, false},
		{"Finance Systems Engineer", "Finance", CatSoftware, true, false},
		{"Specialist", "Sales", "", false, false},

		// Real titles. The first thirteen are the Azure rows named in audit 01.
		// The rest were India postings on seeded boards on 2026-11-02
		// (Greenhouse India boards and Workday India facets).
		{"Pharmacy Intern", "", "", false, false},
		{"Fund Accounting Specialist", "", "", false, false},
		{"KYC Operations Intmd Analyst", "", "", false, false},
		{"Banking Operations Specialist", "", "", false, false},
		{"Care Management Associate", "", "", false, false},
		{"Regulatory Affairs Specialist", "", "", false, false},
		{"Logistics Sourcing Intelligence Manager", "", "", false, false},
		{"Securities & Derivatives Analyst", "", "", false, false},
		{"Credit Risk Researcher", "", "", false, false},
		{"Technical Lead", "", CatSoftware, true, false},
		{"Escalations Technical Leader", "", CatSoftware, true, false},
		{"Senior Manager – Product Management (AI Workflows)", "", CatProduct, true, false},
		{"Specialist IS Bus Sys Analyst", "", CatIT, true, false},

		{"Salesforce Technical Lead", "", CatSoftware, true, false},
		{"Clinical Trial Manager", "", "", false, false},
		{"Manager, Regulatory Affairs", "", "", false, false},
		{"Product Supply Planning Manager", "", "", false, false},
		{"Senior Supply Planner", "", "", false, false},
		{"Assistant Manager/Sr Specialist - Formulation R&D", "", "", false, false},
		{"Operations - Tax Operations - Analyst", "", "", false, false},
		{"Business Development - Business Services - Analyst", "", "", false, false},
		{"Compliance - Compliance Marketing Review - Associate", "", "", false, false},
		{"Account Executive, AI Native", "", "", false, false},
		{"Paralegal - Litigation/Arbitration", "", "", false, false},
		{"Payroll Specialist", "", "", false, false},
		{"Senior Counsel, Sanctions & AML", "", "", false, false},
		{"Art Director, Generative AI (Contract)", "", "", false, false},
		{"Manager, Indirect Tax Technology", "", CatIT, true, false},
		{"Sr. Business System Analyst, Compensation", "", CatIT, true, false},
		{"Workday Integrations Specialist", "", CatSoftware, true, false},
		{"QA and Triage Specialist - DoorDash Dot", "", CatQA, true, false},
		{"Database Administrator", "", CatIT, true, false},
		{"Scrum Master", "", CatSoftware, true, false},
		{"Lead Database Administrator", "", CatIT, true, false},
		{"Technical Account Manager", "", CatIT, true, false},
		{"Technical Presales Consultant – GSI Partnerships", "", "", false, false},
		{"Solutions Consultant", "", "", false, false},
		{"Senior Business Analyst", "", CatUnsure, true, true},
		{"Product Marketing Manager, II", "", "", false, false},
		{"Analyst, Banking Alliances", "", "", false, false},
		{"Senior Audit Finance", "", "", false, false},
		{"Procurement Specialist", "", "", false, false},
		{"Portfolio Specialist - Wealth", "", "", false, false},
		{"Relationship Manager", "", "", false, false},
		{"Customer Experience Representative", "", "", false, false},
		{"Hardware Fulfillment Associate", "", "", false, false},
		{"Accounting, Audit and Tax Manager", "", "", false, false},
		{"Principal Associate, L&D", "", "", false, false},
		{"Associate - Fund Accounting", "", "", false, false},
		{"Analyst, Business Partner Solutions, HR Team", "", "", false, false},
		{"Vice President, India Payroll", "", "", false, false},
		{"Associate Manager Quality Control", "", "", false, false},
		{"Medical Safety Dir", "", "", false, false},
		{"Medical Director", "", "", false, false},
		{"Sales Representative / Territory Account Specialist", "", "", false, false},
		{"Product Specialist", "", "", false, false},
		{"Head Medical Safety Assessment and External Engagement", "", "", false, false},
		{"Scaled AI & Solution Architect", "", CatSoftware, true, false},
		{"Platform & Solution Engineering Lead", "", CatSoftware, true, false},
		{"Senior Manager, Digital Product Owner", "", CatProduct, true, false},
		{"Forward Deployed Engineer - AI Prototyping & Product Engineering", "", CatSoftware, true, false},
		{"Sr Specialist Network Security Engineering", "", CatSecurity, true, false},
		{"Associate Director Legal Technology", "", CatIT, true, false},
		{"Java Application Development - Vice President", "", CatSoftware, true, false},
		{"Credit Card Marketing Data Analyst - Python and SQL", "", CatData, true, false},
		{"Global Marketing & Digital Wealth QA Engineer, Associate", "", CatQA, true, false},
		{"Director, Technical Program Management", "", CatTPM, true, false},
		{"Motion Designer (Consultant)", "", "", false, false},
		{"Applied Scientist III - Recommendations", "", CatML, true, false},
		{"SDE II - Gen AI", "", CatML, true, false},
		{"Lead - Product Design (UX/UI), Tokyo - Japan", "", CatDesign, true, false},
		{"AI Infrastructure Operations, Demand Planning", "", CatDevOps, true, false},
		{"Customer Threat Advisor (Offensive)", "", CatSecurity, true, false},
		{"Associate – Data Analytics", "", CatData, true, false},
		{"Vice President – Private Credit Fund Accounting, PFS", "", "", false, false},
		{"Analyst/Associate – Middle Office Operations (Public Credit)", "", "", false, false},
		{"Principal Associate, Risk Management", "", "", false, false},
		{"Quality Investigation Approver – Quality Assurance", "", "", false, false},
		{"Advanced SQL & Excel Analyst", "", CatData, true, false},
		{"Clinical Data Management SAS Programmer", "", CatSoftware, true, false},
		{"Rave Custom Function Programmer", "", CatSoftware, true, false},
		{"Solutions Engineer", "Sales", CatSoftware, true, false},
		{"Staff Engineer", "", CatSoftware, true, false},
		{"Director, Data Science", "", CatML, true, false},
		{"Applications Development - Assistant Vice President", "", CatSoftware, true, false},
		{"IT Project Manager", "", CatIT, true, false},
		{"Biostatistical Programming Senior Associate", "", CatSoftware, true, false},
		{"Senior Technical Consultant", "", CatIT, true, false},
		{"Store Associate", "", "", false, false},
		{"Shift Supervisor", "", "", false, false},
		{"Customer Care Advocate", "", "", false, false},
		{"Accounts Payable & Expense Specialist", "", "", false, false},
		{"Scientist I, Protein Biology", "", "", false, false},
		{"Co-op/Apprentice (Non-Tech)", "", "", false, false},
		{"Cash And Trade Proc Rep - C05", "", "", false, false},
	}
	if len(cases) < 60 {
		t.Fatalf("need >=60, have %d", len(cases))
	}
	var real, kept, unsureKept int
	for i, tc := range cases {
		if i >= 56 {
			real++
			if tc.keep {
				kept++
				if tc.unsure {
					unsureKept++
				}
			}
		}
		cat, keep, unsure := ClassifyTech(tc.title, tc.dept)
		if keep != tc.keep || unsure != tc.unsure || (tc.keep && cat != tc.cat) {
			t.Errorf("%q dept %q → cat=%s keep=%v unsure=%v, want cat=%s keep=%v unsure=%v",
				tc.title, tc.dept, cat, keep, unsure, tc.cat, tc.keep, tc.unsure)
		}
	}
	if real < 60 {
		t.Fatalf("real titles %d", real)
	}
	if kept == 0 || unsureKept*10 >= kept {
		t.Fatalf("unsure %d of %d kept real titles", unsureKept, kept)
	}
}
