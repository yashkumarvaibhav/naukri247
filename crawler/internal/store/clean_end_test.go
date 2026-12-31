package store

import (
	"bytes"
	"testing"
)

const sampleDuties = "Build reliable data services for the reporting team.\nReview production changes with colleagues and document incidents.\nMaintain Linux systems and test recovery procedures."

func TestCareerEdges(t *testing.T) {
	for _, block := range []string{
		"First Name *\nLast Name *\nUpload Resume (PDF, max 2MB) *\nSubmit",
		"Full name\nEmail address\nLocation\nExperience\nPhone number\nSubmit application",
		"Name *\nEmail *\nPhone *\nMessage *\nSend",
		"Upload CV *\nChoose file\nPDF, DOCX (max 5 MB)\nSubmit",
		"First Name * Last Name * Upload Resume (PDF, max 2MB) * Submit",
		"I agree to the processing of my personal data under the privacy policy.\nThis site is protected by reCAPTCHA.",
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
		"Name *\nEmail *\nPhone *\nUpload file\nYou can upload only 1 file (5mb max).\nSubmit",
		"Name *\nEmail *\nPhone *\nUpload CV\nBy using this form you agree with the storage and handling of your data.",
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
