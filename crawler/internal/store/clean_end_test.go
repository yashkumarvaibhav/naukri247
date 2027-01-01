package store

import (
	"bytes"
	"strings"
	"testing"
)

const sampleDuties = "Build reliable data services for the reporting team.\nReview production changes with colleagues and document incidents.\nMaintain Linux systems and test recovery procedures."

func TestCareerEdges(t *testing.T) {
	for _, block := range []string{
		"Full name\nEmail address\nLocation\nExperience\nPhone number\nSubmit application",
		"Name *\nEmail *\nPhone *\nMessage *\nSend",
		"Get in touch\nLet’s discuss your requirements\nContact us",
		"Subscribe to our newsletter\nYour email\nSubscribe",
		"We use cookies to improve your browsing experience.\nAccept all\nReject all",
		"© 2026 Example. All rights reserved.",
		"Home\nAbout Us\nServices\nCareers\nContact Us",
		"Employee testimonials\n“Working here has been a wonderful journey.”\n— A. Person",
		"Frequently asked questions\nCan I apply for multiple roles?\nYes, you can apply for multiple positions.",
	} {
		for _, input := range []string{block + "\n\n" + sampleDuties, sampleDuties + "\n \n" + block} {
			if got := cleanCareerText(input); got != sampleDuties {
				t.Errorf("block %q left %q", block, got)
			}
		}
	}
}

func TestCareerKeepsEvidence(t *testing.T) {
	form := "Name *\nEmail *\nUpload Resume *\nSubmit"
	for _, input := range []string{
		"Developer\nApply now", "Developer\n" + form, form,
		sampleDuties + "\nRequired documents\nFull Name\nEmail\nResume\nCover Letter",
		sampleDuties + "\nExperience\nLocation\nPune\nNight shift\nInsurance provided",
		sampleDuties + "\nUpload your resume by Friday to jobs@example.org\nSubject: Developer",
		sampleDuties + "\nConsent to travel required\nBuild a captcha service",
		sampleDuties + "\nGet in touch\nWalk-in on 12 May at noon",
		sampleDuties + "\nManage our newsletter\nDesign cookie consent menus",
		sampleDuties + "\nCopyright law experience required",
		sampleDuties + "\nHome\nAbout us\nServices\nGo\nPython",
		sampleDuties + "\nEmployee testimonials\n“We offer paid leave.”",
		sampleDuties + "\nFAQ\nHow can I apply?\nSend a sample with your application.",
		sampleDuties + "\n" + form + "\nSecond engineer\nPay ₹50,000 per month",
		sampleDuties + "\n" + form + "\nआवेदन की अंतिम तिथि कल है",
		sampleDuties + "\nSubmit your application before 10 May",
	} {
		if got := cleanCareerText(input); got != input {
			t.Errorf("changed %q to %q", input, got)
		}
	}
	for _, fact := range []string{"Location", "Experience", "Apply by 1 June", "Subject: Engineer", "jobs@example.org"} {
		body := sampleDuties + "\n" + fact
		if got := cleanCareerText(body + "\n" + form); got != body {
			t.Errorf("lost %q or missed form", fact)
		}
	}
}

func TestCareerMaterialize(t *testing.T) {
	body := sampleDuties + "\nFull Name *\nPhone *\nEmail *\nSubmit"
	p := Posting{Plain: body, HasPlain: true, ExtractionVersion: 1}
	p.Details = []byte(`{"skills_required":{"value":["Linux"]}}`)
	s := &Store{skillID: map[string]int32{"Linux": 7}}
	raw, before, _ := s.materialize(p, nil)
	p.careerPage = true
	desc, after, skills := s.materialize(p, nil)
	if len(skills) != 1 || skills[0] != 7 {
		t.Fatal("lost original skill evidence")
	}
	if gunzipText(raw) != body || gunzipText(desc) != sampleDuties || bytes.Equal(before, after) ||
		bytes.Equal(hashPosting(p, before, nil), hashPosting(p, after, nil)) {
		t.Fatal("expected a career-only description and content hash change")
	}
	p.HasPlain = false
	kept, sum, _ := s.materialize(p, &existingSource{Desc: raw, DescHash: before})
	if !bytes.Equal(raw, kept) || !bytes.Equal(before, sum) || p.Plain != body {
		t.Fatal("cached body was rewritten")
	}
}

func TestCareerBoundary(t *testing.T) {
	for _, tail := range []string{
		"Documents required:\nName *\nEmail *\nPhone *",
		"Required documents\nName\nEmail\nPhone\nCover Letter",
		"Name *\nEmail *\nPhone *\nSubmit\nAnalytics",
		"Upload your CV (by 14 June)\nSubmit",
		"Tools\nFacebook\nInstagram\nTwitter",
		"Employee testimonials\n“Working here includes paid leave.”\n— J. Example",
		"© 2026 Example. Apply at careers@jobs.example.org",
		"We use cookies for analytics. Apply before June 2.",
		"Upload Resume (subject Java Developer)\nSubmit",
		"Location\nExperience\nUpload CV\nSend by Friday",
	} {
		input := sampleDuties + "\n" + tail
		if cleanCareerText(input) != input {
			t.Errorf("lost evidence %q", tail)
		}
	}
	for _, block := range []string{
		"First Name *\nLast Name *\nUpload your Resume/CV *\nSubmit application",
		"Application form\nName *\nEmail *\nExperience in yrs\nAttach CV\nSubmit",
		"Privacy Overview\nThis site uses cookies to remember preferences.\nNecessary\nAlways Enabled\nAnalytics",
		"Get in touch, let's discuss your requirements",
		"Full Name *\nPhone *\nEmail *\nMessage *",
		"Download for Mac Download for Windows\nDownload for iOS Download for Android",
	} {
		input := block + "\n" + sampleDuties + "\n" + block
		if got := cleanCareerText(input); got != sampleDuties {
			t.Errorf("unexpected boundary %q", got)
		}
	}
}

func TestCareerForwardBoundary(t *testing.T) {
	body := sampleDuties + "\nRequires 3+ years of Linux."
	for _, tail := range []string{
		"\nFill out the form below\n👤 FULL NAME (optional):\n📧 Email address *\nOdd widget",
		"\nSend us your details\nUpload CV\nPortfolio\nMobile number:\nOther sites",
		"\nApply for this position\nYour name\nYour email\nMessage\nSend",
		"\nWe use cookies to improve performance.\nUnknown analytics vendor",
		"\nSubscribe to our newsletter\nArchive\nProducts",
		"\n© 2026 Example\nSee more products",
	} {
		if got := cleanCareerText(body + tail); got != body {
			t.Errorf("%q produced %q", tail, got)
		}
	}
	form := "Name\nEmail\nSubmit"
	for _, fact := range []string{"Send your CV to jobs@example.test with the subject Go Developer.", "Subject: Go Developer", "Phone: +91 98765 43210", "Walk-in on 4 March, 10 am"} {
		want := body + "\n" + fact
		for _, in := range []string{want + "\n" + form, body + "\n" + form + "\n" + fact + "\nProduct finder"} {
			if got := cleanCareerText(in); got != want {
				t.Errorf("contact %q became %q", in, got)
			}
		}
	}
	for _, tail := range []string{
		"Documents to bring:\nFull name on ID\nEmail printout\nResume",
		"Name the risk factors. Email clients. Phone vendors.",
		"Upload CVs to the system\nPhone customers each week",
		"Send us your details\nEmail a sample to hr@example.test",
		"Design a cookie choice popup and newsletter box.",
		"Name\nEmail\nSubmit\nData Engineer\nYou will build pipelines and need 4 years of Python.",
		"We use cookies to improve performance.\nRequired skills\n• Linux\n• SQL",
		"© 2026 Example\nNight shifts and medical insurance",
		"Subscribe to our newsletter\nApply by 31 March",
	} {
		in := body + "\n" + tail
		if got := cleanCareerText(in); got != in {
			t.Errorf("lost evidence in %q", tail)
		}
	}
	for _, head := range []string{"Name\nPhone\nCustom choice\nSubmit", "Cookie settings\nChoose partners\nAccept all", "Home\nAbout us\nServices\nCareers\nContact us"} {
		if got := cleanCareerText(head + "\n" + body); got != body {
			t.Errorf("prefix %q left %q", head, got)
		}
	}
}

func TestCareerDoNotCrossEvidence(t *testing.T) {
	for _, in := range []string{
		"Apply Now\nPune · nights\nRole overview\n" + sampleDuties,
		sampleDuties + "\nName\nEmail\nSubmit\nAbout our company\nWe make educational equipment.",
		sampleDuties + "\nName\nPhone\nSubmit\nKey skills\nRust\nC++",
		sampleDuties + "\nName\nEmail\nSubmit\n• Design APIs\n• Document changes",
		sampleDuties + "\nName\nEmail\nSubmit\nLocation: Surat",
		sampleDuties + "\nHome\nAbout us\nServices\nCareers\nRole requirements\nJava",
	} {
		if got := cleanCareerText(in); got != in {
			t.Errorf("changed %q to %q", in, got)
		}
	}
}

func TestCareerSeparatedForm(t *testing.T) {
	company := "About our company\nWe build navigation aids."
	form := "Apply for this job\nFull name *\nEmail *\nPhone *\nAttach CV\nSubmit\nClose"
	if got := cleanCareerText(sampleDuties + "\n" + form + "\n" + company); got != sampleDuties+"\n"+company {
		t.Errorf("unexpected boundary %q", got)
	}
	question := "Name *\nEmail *\nCan you work on weekends?\nUpload CV\nSubmit\nClose"
	in := sampleDuties + "\n" + question + "\n" + company
	if got := cleanCareerText(in); got != in {
		t.Errorf("lost screening question %q", got)
	}
	for _, fact := range []string{"Email your portfolio by Friday.", "Pay: 15 LPA", "Build resilient systems and operate the production service.", "Subject Go Developer"} {
		in := sampleDuties + "\nName\nEmail\nSubmit\n" + fact
		if got := cleanCareerText(in); !strings.Contains(got, fact) {
			t.Errorf("lost fact %q", fact)
		}
	}
}

func TestCareerUploadAndNavigation(t *testing.T) {
	for _, tail := range []string{
		"Upload your résumé\nChoose a file\nOur other products",
		"Quick links\nRequest a demo\nFirst name\nLast name\nWork email\nSubmit",
		"Applicant name\nMobile number\nChoose job location\nSubmit",
		"Upload CV\nWe collect personal information in accordance with our privacy policy.",
		"Get in touch\nRequest a demo\nNewsletter\nSign up",
	} {
		if got := cleanCareerText(sampleDuties + "\n" + tail); got != sampleDuties {
			t.Errorf("left %q", got)
		}
	}
	for _, tail := range []string{
		"Upload your resume by Friday to the hiring portal.\nFile size limit 3 MB",
		"Quick links\nBenefits\nInsurance cover for family",
		"Application form\nName\nEmail\nSubmit\nAn equal opportunity employer, we welcome everyone.",
		"Full Name\nEmail\nOther requirements\n3 years of Rust",
	} {
		in := sampleDuties + "\n" + tail
		if got := cleanCareerText(in); got != in {
			t.Errorf("lost %q", tail)
		}
	}
}

func TestCareerKeepsTitleAndWorkplace(t *testing.T) {
	for _, tail := range []string{"This role supports hybrid work from our office.", "We offer remote work and flexible hours.", "Our company has offered childcare since 2004.", "You'll be responsible for release planning."} {
		in := sampleDuties + "\nYour Name\nEmail\nSubmit\n" + tail
		if got := cleanCareerText(in); got != in {
			t.Errorf("lost %q", tail)
		}
	}
	in := "Staff Developer\nPune\nQuick links\nHome\nAbout us\nServices\nCareers\n" + sampleDuties
	if got := cleanCareerText(in); !strings.HasPrefix(got, "Staff Developer\nPune") {
		t.Fatalf("lost title or place in %q", got)
	}
}

func TestCareerStableContact(t *testing.T) {
	const address = "Send your application to work@example.test"
	want := sampleDuties + "\n" + address
	got := cleanCareerText(sampleDuties + "\nFull name\nEmail\nSubmit\n" + address + "\nRequest a demo")
	if got != want || cleanCareerText(got) != want {
		t.Fatalf("unstable contact boundary %q", got)
	}
}

func TestCareerProtectCompactCard(t *testing.T) {
	for _, tail := range []string{
		"Careers\nContact us\nCurrent openings\nJob title\nJob type\nLocation\nDeveloper\nDelhi\nMid-level\nApply",
		"Name\nEmail\nSubmit\nSenior Developer\nMumbai\nFull-time",
		"Quick links\nGet updates\nWorking at our company\nOur culture and values",
		"Name\nEmail\nSubmit\nAbout the company\nWe support community projects.",
	} {
		in := sampleDuties + "\n" + tail
		if got := cleanCareerText(in); got != in {
			t.Errorf("lost card or company detail in %q", tail)
		}
	}
	place := "Mumbai\nHome\nProducts\nCareers\nContact us\nJob Title: Analyst\n" + sampleDuties
	if got := cleanCareerText(place); !strings.HasPrefix(got, "Mumbai") {
		t.Errorf("lost place before navigation in %q", got)
	}
	const choice = "Provide a portfolio, a CV, or both."
	in := sampleDuties + "\nName\nPhone\nUpload CV\n" + choice + "\nSubmit"
	if got := cleanCareerText(in); got != sampleDuties+"\n"+choice {
		t.Errorf("lost document choice in %q", got)
	}
}

func TestCareerConsentEdges(t *testing.T) {
	body := "Systems Engineer\n" + sampleDuties
	for _, block := range []string{
		"Clicking Accept indicates consent to cookies. " + strings.Repeat("These help us understand traffic. ", 12) + "\nAccept\nDecline",
		"More details are on the Privacy & Cookies page. Accept",
		"Clicking “Accept All” indicates consent to our use of cookies. Clicking “Decline All” disables tracking.\nAccept All\nDecline All",
		"Cookies on sample.test\nWe use essential cookies to operate this website.\nReject all\nAccept all\nSave my choices",
		"Your consent is needed to store information on your device.\nSave preferences",
	} {
		for _, in := range []string{block + "\n" + body, body + "\n" + block + "\nImage gallery"} {
			if got := cleanCareerText(in); got != body {
				t.Errorf("notice %q left %q", block, got)
			}
		}
	}
	for _, block := range []string{
		"You will build our cookie consent product.\nAccept",
		"Design controls that accept or reject cookies.",
		"We use essential cookies for authentication.",
		"Read our cookie policy.\nApply by Friday\nAccept",
		"Read our cookie policy.\nAccept\nSalary: 10 LPA",
	} {
		in := body + "\n" + block
		if got := cleanCareerText(in); got != in {
			t.Errorf("lost evidence %q", got)
		}
	}
}

func TestCareerApplicationSentences(t *testing.T) {
	for _, sentence := range []string{
		"Attach a CV if available. A short description of something you built helps us most.",
		"Send two writing samples.",
		"Please send something you made.",
		"Once you apply, our team reviews your submission.",
		"To apply, use the portal linked above.",
		"After applying, expect a call within a week.",
		"We will review your application and contact shortlisted candidates.",
	} {
		for _, block := range []string{
			"Applying\n" + sentence + "\nUpload CV *\nSubmit",
			"Name\nEmail\n" + sentence + "\nUpload CV *\nSubmit",
			"Name\nEmail\nSubmit\n" + sentence,
			"Name\nEmail\n" + sentence + "\nSubmit\n" + sampleDuties,
		} {
			in := sampleDuties + "\n" + block
			if strings.HasSuffix(block, sampleDuties) {
				in = block
			}
			if got := cleanCareerText(in); !strings.Contains(got, sentence) {
				t.Errorf("lost %q in %q", sentence, got)
			}
		}
	}
}

func TestCareerRetainedLines(t *testing.T) {
	for _, tc := range []struct{ block, want string }{
		{"First Name *\nLast Name *\nUpload Resume (PDF, max 2MB) *\nSubmit", "Upload Resume (PDF, max 2MB) *"},
		{"Upload CV *\nChoose file\nPDF, DOCX (max 5 MB)\nSubmit", "PDF, DOCX (max 5 MB)"},
		{"First Name * Last Name * Upload Resume (PDF, max 2MB) * Submit", "First Name * Last Name * Upload Resume (PDF, max 2MB) * Submit"},
		{"Name *\nEmail *\nPhone *\nUpload file\nYou can upload only 1 file (5mb max).\nSubmit", "You can upload only 1 file (5mb max)."},
		{"Apply for this job\nFirst Name *\nLast Name *\nEmail *\nWhy this role\nCV\nResume\nPDF up to 10 MB\nSubmit\nMore openings at our Pune office\nTalk to us", "PDF up to 10 MB"},
		{"Full Name * Email * Phone * Upload CV/Resume * Allowed type(s): .pdf By using this form you agree ... Product Finder", "Full Name * Email * Phone * Upload CV/Resume * Allowed type(s): .pdf By using this form you agree ... Product Finder"},
		{"Upload File\nMaximum file size 3 MB\nUnexpected validation hint", "Maximum file size 3 MB"},
		{"Upload CV * (.pdf, .docx)\nSubmit", "Upload CV * (.pdf, .docx)"},
		{"I agree to the processing of my personal data under the privacy policy.\nThis site is protected by reCAPTCHA.", "I agree to the processing of my personal data under the privacy policy."},
		{"Name *\nEmail *\nPhone *\nUpload CV\nBy using this form you agree with the storage and handling of your data.", "By using this form you agree with the storage and handling of your data."},
	} {
		for _, raw := range []string{sampleDuties + "\n" + tc.block, tc.block + "\n" + sampleDuties, tc.block + "\n" + sampleDuties + "\n" + tc.block} {
			want := sampleDuties + "\n" + tc.want
			// The original leading cut stops at Submit. The next two lines
			// are outside it, unlike the same lines in a trailing cut.
			if strings.HasPrefix(raw, "Apply for this job\n") {
				want = "More openings at our Pune office\nTalk to us\n" + want
			}
			checkStoredCareer(t, raw, want)
		}
	}
}
