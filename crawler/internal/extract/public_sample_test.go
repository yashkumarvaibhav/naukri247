package extract

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

// Public excerpts were copied from saved postings on Mudit's server
// (~/Crypto_Paper_2/naukri247/out/decisions.csv, browserstack.jsonl,
// meesho.jsonl) on 2026-11-04. Labels below were written from the text
// before this test ran the parser, except browserstack-datacenter-boilerplate,
// which was corrected the same day from the archived posting. decisions.csv
// stores an 800-character requirements excerpt, not the full description.
type publicRow struct {
	name      string
	company   string
	url       string
	title     string
	text      string
	mode      string
	days      int
	expMin    int
	expMax    int
	expOpen   bool
	knowExp   bool
	fresher   bool
	shift     string
	edu       string
	job       string
	seniority string
	cgpa      float64
	batches   []int
	salary    bool
	foreign   string
}

func TestPublicSample(t *testing.T) {
	rows := publicSample()
	if len(rows) != 30 {
		t.Fatalf("sample %d", len(rows))
	}
	var emitted, correct, misses, falsePos int
	for _, row := range rows {
		got := Run(Input{Title: row.title, Text: row.text, LocationMode: "unknown"})
		sum := sha256.Sum256([]byte(row.company + "\n" + row.title + "\n" + row.text))
		t.Logf("snippet %s %s %s", row.name, hex.EncodeToString(sum[:])[:12], row.url)
		e, c, m, f := scorePublic(row, got)
		emitted += e
		correct += c
		misses += m
		falsePos += f
		if m+f > 0 {
			t.Errorf("%s misses=%d false=%d mode=%s days=%v exp=%+v fresher=%v shift=%q edu=%q job=%q seniority=%q cgpa=%v batch=%v salary=%v foreign=%q",
				row.name, m, f, got.WorkMode, got.OfficeDays, got.Exp, got.Fresher, got.Shift, got.EducationLevel, got.JobType, got.Seniority, got.MinCGPA, got.BatchYears, got.Pay.SalaryKnown, got.Pay.Foreign)
		}
	}
	prec := 1.0
	if emitted > 0 {
		prec = float64(correct) / float64(emitted)
	}
	fmt.Printf("public sample jobs=30 emitted=%d correct=%d precision=%.3f misses=%d false_pos=%d\n", emitted, correct, prec, misses, falsePos)
	if misses+falsePos > 0 || prec < 0.95 {
		t.Fatalf("public precision %.3f misses %d false %d", prec, misses, falsePos)
	}
}

func scorePublic(row publicRow, got Result) (emitted, correct, misses, falsePos int) {
	checkStr := func(gold, got string) {
		if gold == "unknown" {
			gold = ""
		}
		if gold == "" && (got == "" || got == "unknown") {
			return
		}
		if gold == "" {
			emitted++
			falsePos++
			return
		}
		if got == "" || got == "unknown" {
			misses++
			return
		}
		emitted++
		if got == gold {
			correct++
			return
		}
		falsePos++
	}
	checkStr(row.mode, got.WorkMode)
	if row.days < 0 && got.OfficeDays == nil {
	} else if row.days < 0 && got.OfficeDays != nil {
		emitted++
		falsePos++
	} else if got.OfficeDays == nil {
		misses++
	} else {
		emitted++
		if int(*got.OfficeDays) == row.days {
			correct++
		} else {
			falsePos++
		}
	}
	if !row.knowExp && !got.Exp.Known {
	} else if !row.knowExp && got.Exp.Known {
		emitted++
		falsePos++
	} else if !got.Exp.Known {
		misses++
	} else {
		emitted++
		ok := got.Exp.Min == row.expMin && got.Exp.MaxNil == row.expOpen
		if !row.expOpen {
			ok = ok && got.Exp.Max == row.expMax
		}
		if ok {
			correct++
		} else {
			falsePos++
		}
	}
	if row.fresher || got.Fresher {
		if got.Fresher {
			emitted++
		}
		if row.fresher && got.Fresher {
			correct++
		} else if row.fresher {
			misses++
		} else {
			falsePos++
		}
	}
	checkStr(row.shift, got.Shift)
	checkStr(row.edu, got.EducationLevel)
	checkStr(row.job, got.JobType)
	checkStr(row.seniority, got.Seniority)
	if row.cgpa == 0 && got.MinCGPA == nil {
	} else if row.cgpa == 0 && got.MinCGPA != nil {
		emitted++
		falsePos++
	} else if got.MinCGPA == nil {
		misses++
	} else {
		emitted++
		if *got.MinCGPA == row.cgpa {
			correct++
		} else {
			falsePos++
		}
	}
	if len(row.batches) == 0 && len(got.BatchYears) == 0 {
	} else if len(row.batches) == 0 {
		emitted++
		falsePos++
	} else if len(got.BatchYears) == 0 {
		misses++
	} else {
		emitted++
		same := len(row.batches) == len(got.BatchYears)
		for i := range row.batches {
			if !same || int(got.BatchYears[i]) != row.batches[i] {
				same = false
			}
		}
		if same {
			correct++
		} else {
			falsePos++
		}
	}
	if row.salary || got.Pay.SalaryKnown {
		if got.Pay.SalaryKnown {
			emitted++
		}
		if row.salary && got.Pay.SalaryKnown {
			correct++
		} else if row.salary {
			misses++
		} else {
			falsePos++
		}
	}
	checkStr(row.foreign, got.Pay.Foreign)
	return emitted, correct, misses, falsePos
}

func publicSample() []publicRow {
	none := -1
	return []publicRow{
		{name: "pure-hybrid-cloud", company: "Pure Storage", url: "https://job-boards.greenhouse.io/purestorage/jobs/8210546", title: "Member of Technical Staff - DevOps", text: "optimizing our hybrid cloud infrastructure—spanning VMware, OpenStack", mode: "unknown", days: none, seniority: "lead/staff"},
		{name: "gehc-hybrid-cloud", company: "GE HealthCare", url: "https://gehc.wd5.myworkdayjobs.com/GEHC_ExternalSite/job/IND19-01-Bengaluru-EPIP-122-Phase-II/Digital-and-Cloud-Solution-Architect_R4048413-1", title: "Digital and Cloud Solution Architect", text: "AWS architecture, cloud-native services and hybrid cloud/on-premises integration.", mode: "unknown", days: none},
		{name: "hpe-hybrid-cloud", company: "HPE", url: "https://hpe.wd5.myworkdayjobs.com/Jobsathpe/job/Bengaluru-Karntaka-India/OS-Technical-Consultant_1199431-2", title: "Automation Support Staff _DevOps", text: "infrastructure and application delivery in on-premises or hybrid cloud environments", mode: "unknown", days: none, seniority: "lead/staff"},
		{name: "cisco-hybrid-cloud", company: "Cisco", url: "https://cisco.wd5.myworkdayjobs.com/Cisco_Careers/job/Bangalore-India/Senior-Technical-Leader---Quality---Automation--Python--Kubernetes--Cloud-_2028874-1", title: "Senior Technical Leader – Quality & Automation (Python, Kubernetes, Cloud)", text: "endurance, failover, and chaos testing across distributed hybrid cloud platforms.", mode: "unknown", days: none, seniority: "senior"},
		{name: "unisys-remote-support", company: "Unisys", url: "https://unisys.wd5.myworkdayjobs.com/External/job/Bangalore-KA-India/Sr-Technical-Service-Desk-Analyst--Level-2_REQ576456", title: "Sr Technical Service Desk Analyst -Level 2", text: "Familiarity with remote support tools and desktop management.", mode: "unknown", days: none, seniority: "senior"},
		{name: "hpe-remote-support", company: "HPE", url: "https://hpe.wd5.myworkdayjobs.com/Jobsathpe/job/Pune-Maharashtra-India/Service-Delivery-Manager_1213828-2", title: "Service Delivery Manager", text: "team of Technical Engineers delivering remote support to Compute/Storage for Global Clients.", mode: "unknown", days: none, seniority: "manager"},
		{name: "thermo-remote-support", company: "Thermo Fisher", url: "https://thermofisher.wd5.myworkdayjobs.com/ThermoFisherCareers/job/Hyderabad-India/Lead-Service-Engineer_R-01364041", title: "Lead Service Engineer", text: "provide remote support to the clients as needed.", mode: "unknown", days: none, seniority: "lead/staff"},
		{name: "amgen-remote-support", company: "Amgen", url: "https://amgen.wd1.myworkdayjobs.com/Careers/job/India---Hyderabad/Building-Automation-Systems---System-Owner_R-245882", title: "Building Automation Systems - System Owner", text: "Provide online remote support including investigating and problem-solving.", mode: "unknown", days: none},
		{name: "mongodb-hybrid", company: "MongoDB", url: "https://www.mongodb.com/careers/job/?gh_jid=8238617", title: "Associate TSE II", text: "We are looking to speak to candidates who are based in Gurugram for our hybrid working model.", mode: "hybrid", days: none},
		{name: "pubmatic-hybrid-days", company: "PubMatic", url: "https://pubmatic.com/job/?gh_jid=5466677008", title: "Business Intelligence Associate", text: "returned to our offices via a hybrid work schedule (3 days “in office” and 2 days “working remotely”)", mode: "hybrid", days: 3},
		{name: "okta-hybrid", company: "Okta", url: "https://www.okta.com/company/careers/opportunity/8022237?gh_jid=8022237", title: "Director, Product Management - Integrations", text: "Work Location: Bengaluru, Karnataka, India Work Mode: Hybrid (2-3 days Onsite per week)", mode: "hybrid", days: none, seniority: "director+"},
		{name: "cvs-office-days", company: "CVS Health", url: "https://cvshealth.wd1.myworkdayjobs.com/CVS_Health_Careers/job/TN---Franklin/Credentialing-Specialist--Franklin--TN_R1075576", title: "Credentialing Specialist- Franklin, TN.", text: "Able to work Franklin Hybrid work model, 3 days in office.", mode: "hybrid", days: 3},
		{name: "hpe-office-days", company: "HPE", url: "https://hpe.wd5.myworkdayjobs.com/Jobsathpe/job/Bengaluru-Karntaka-India/CX-Team-member_1217661", title: "CX Team member", text: "has been designed as 'Hybrid' with a requirement that you will work on average 2 days per week from an HPE office.", mode: "hybrid", days: 2},
		{name: "grafana-remote", company: "Grafana Labs", url: "https://job-boards.greenhouse.io/grafanalabs/jobs/6221032004", title: "Strategic Channel Manager | India | Remote", text: "We are a 100% remote company with team members across 40+ countries.", mode: "remote", days: none, seniority: "manager"},
		{name: "avoca-remote", company: "Avoca", url: "https://jobs.ashbyhq.com/avoca/6758ee84-51b4-4d0d-a3a6-d40ec164de49/application", title: "Deployment Engineer", text: "Ability to work remotely while collaborating with a high-performing team across US time zones.", mode: "remote", days: none},
		// Archived browserstack.jsonl row JR103748, read 2026-11-04: WorkMode
		// "unknown", Locations null, CountryCodes empty, LocationUnknown true,
		// RemoteScope empty. The sentence below is the company boilerplate at
		// plain offset 474. It is not this data-centre role's arrangement.
		{name: "browserstack-datacenter-boilerplate", company: "BrowserStack", url: "https://browserstack.wd3.myworkdayjobs.com/External/job/Newport-WFO/Engineer--Datacenter-Operations_JR103748", title: "Engineer- Datacenter Operations", text: "With over 1,200 employees and a remote-first approach, BrowserStack operates at the intersection of scale.", mode: "unknown", days: none},
		{name: "blackrock-hybrid", company: "BlackRock", url: "https://blackrock.wd1.myworkdayjobs.com/BlackRock_Professional/job/Mumbai-India/Associate--Private-Valuations-Team--Asset-Management----Associate_R265369", title: "Private Valuations Team (Asset Management) - Associate", text: "Hybrid Work Schedule. 4/1 split (M-Th in office, Friday optional work from home).", mode: "hybrid", days: none},
		{name: "elastic-either", company: "Elastic", url: "https://jobs.elastic.co/jobs?gh_jid=7447246&gh_jid=7447246", title: "Consulting Architect - Observability", text: "Comfortability working remotely or on-site in a highly distributed team.", mode: "hybrid", days: none},
		{name: "cred-lakh-loan", company: "CRED", url: "https://jobs.lever.co/cred/aa98a938-af3a-45f5-851d-966b2b5bad33/apply", title: "accounts payable manager", text: "with loan offerings ranging from ₹50,000 to ₹5 Lakh, we’re enabling instant personal loans and flexible pay-later credit lines", mode: "unknown", days: none, seniority: "manager"},
		{name: "aiprise-0-2", company: "AiPrise", url: "https://jobs.ashbyhq.com/aiprise/3763c791-a387-4078-9ca4-00cbfbf9b1a6/application", title: "Software Engineer I (Bangalore, India)", text: "0-2 years of professional software engineering experience building and shipping production", mode: "unknown", days: none, knowExp: true, expMin: 0, expMax: 2, fresher: true, seniority: "entry"},
		{name: "aiprise-2-4", company: "AiPrise", url: "https://jobs.ashbyhq.com/aiprise/02112df8-70fa-4133-a860-151b5f585ed9/application", title: "Software Engineer II (Bangalore, India)", text: "2-4 years of professional software engineering experience building and shipping production", mode: "unknown", days: none, knowExp: true, expMin: 2, expMax: 4, seniority: "mid"},
		{name: "aiprise-4-7", company: "AiPrise", url: "https://jobs.ashbyhq.com/aiprise/e7890d9f-8e1f-48a0-92be-071a282e7fe8/application", title: "Software Engineer III (Bangalore, India)", text: "4-7+ years of professional software engineering experience building and shipping production", mode: "unknown", days: none, knowExp: true, expMin: 4, expMax: 7, seniority: "mid"},
		{name: "atlan-14", company: "Atlan", url: "https://jobs.ashbyhq.com/atlan/9ba81415-2033-4b72-af4a-d9d2f288abaa/application", title: "Principal Software Engineer - Agent & App Platform", text: "14+ years of experience in platform engineering, infrastructure, or backend systems", mode: "unknown", days: none, knowExp: true, expMin: 14, expOpen: true, seniority: "principal"},
		{name: "browserstack-8-12", company: "BrowserStack", url: "https://browserstack.wd3.myworkdayjobs.com/External/job/Mumbai-Remote/Engineering-Manager_JR103751", title: "Engineering Manager", text: "Experience: 8-12 years of experience in good product based companies", mode: "unknown", days: none, knowExp: true, expMin: 8, expMax: 12, seniority: "manager"},
		{name: "meesho-batch", company: "Meesho", url: "https://jobs.lever.co/meesho/22c4a7a0-43be-439e-9473-2f8074b3e8d5/apply", title: "Assistant Manager - Business Finance | CA pass -out 2026", text: "Qualified CA Fresher from 2025/2026 batch.", mode: "unknown", days: none, knowExp: true, expMin: 0, expMax: 1, fresher: true, seniority: "manager", batches: []int{2025, 2026}},
		{name: "meraki-cgpa", company: "Meraki Labs", url: "https://jobs.ashbyhq.com/Meraki-Labs/93ff65d2-f0cd-4fd1-b76f-b2e350f2d6c8/application", title: "AI Engineer Intern", text: "or a CGPA of 9+ (department topper preferred).", mode: "unknown", days: none, knowExp: true, expMin: 0, expMax: 1, fresher: true, job: "internship", seniority: "intern", cgpa: 9},
		{name: "browserstack-night", company: "BrowserStack", url: "https://browserstack.wd3.myworkdayjobs.com/External/job/Mumbai-Remote/Associate---Deal-Desk--Night-Shift-_JR103615", title: "Associate - Deal Desk (Night Shift)", text: "Shift: This is a night shift role (Timings: 7 PM to 4 AM). Bachelor's degree or equivalent experience.", mode: "unknown", days: none, shift: "night", edu: "bachelor's"},
		{name: "jfrog-us-shift", company: "JFrog", url: "https://join.jfrog.com/job/?job=8255863&gh_jid=8255863", title: "Developer Support Engineer (US Shift)", text: "Developer Support Engineer (US Shift)", mode: "unknown", days: none, shift: "US shift"},
		{name: "lyft-day-shift", company: "Lyft", url: "https://app.careerpuck.com/job-board/lyft/job/8925486002?gh_jid=8925486002", title: "Fleet Operations Associate (Day Shift)", text: "Fleet Operations Associate (Day Shift)", mode: "unknown", days: none, shift: "day"},
		{name: "netomi-rotational", company: "Netomi", url: "https://jobs.lever.co/netomi/bd9d56b2-4ba4-4454-9e91-ab7ab63c110f/apply", title: "Product Support Engineer (AI Platform)", text: "Participate in a 24x7 rotational shift.", mode: "unknown", days: none, shift: "rotational"},
	}
}

func TestPublicShiftSnippets(t *testing.T) {
	rows := []struct{ text, shift string }{
		{"Developer Support Engineer (US Shift)", "US shift"},
		{"Digital Cobrand Acquisitions Risk & Controls Lead - US Shift - Vice President", "US shift"},
		{"This is a night shift role (Timings: 7 PM to 4 AM).", "night"},
		{"Product Support Consultant - Night Shift", "night"},
		{"Fleet Operations Associate (Day Shift)", "day"},
		{"Participate in a 24x7 rotational shift.", "rotational"},
	}
	if len(rows) < 5 {
		t.Fatal(len(rows))
	}
	for _, row := range rows {
		got := Run(Input{Title: row.text, Text: row.text})
		if got.Shift != row.shift {
			t.Errorf("%q shift %q", row.text, got.Shift)
		}
	}
}

func TestPublicEducationSnippets(t *testing.T) {
	// Five real degree sentences. "Bachelor's or Master's" keeps the lower degree.
	rows := []struct {
		name, text, level string
	}{
		{"deal-desk", "Bachelor's degree or equivalent experience", "bachelor's"},
		{"browserstack-am", "Bachelor's degree required; Engineering / Technology", "bachelor's"},
		{"meraki-bdo", "Bachelor's degree in Business Administration", "bachelor's"},
		{"meraki-research", "Bachelor's or Master's degree in Science", "bachelor's"},
		{"meesho-ds", "Bachelor's/Master's degree in computer science", "master's"},
	}
	if len(rows) < 5 {
		t.Fatal(len(rows))
	}
	for _, row := range rows {
		got := Run(Input{Text: row.text})
		if got.EducationLevel != row.level {
			t.Errorf("%s level %q", row.name, got.EducationLevel)
		}
	}
}
