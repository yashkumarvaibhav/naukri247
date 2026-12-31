package store

import (
	"bytes"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

const startJobBody = "Build reliable backend services for our payments platform. Review production changes with teammates, write automated tests, maintain Linux infrastructure, and document operational runbooks for on-call engineers."

func TestCleanCareerStartRealShapes(t *testing.T) {
	cases := []struct {
		name  string
		title string
		head  string
		body  string
	}{
		{
			name:  "skip-header-single-line",
			title: "Senior Developer",
			head:  "Skip to content info@example.com 1 Broadway, Cambridge Search Search Close this search box ",
			body:  "Senior Developer " + startJobBody,
		},
		{
			name:  "skip-header-multi-line",
			title: "Senior Developer",
			head:  "Skip to content\ninfo@example.com\n1 Broadway, Cambridge\nSearch\nSearch\nClose this search box\n",
			body:  "Senior Developer\n" + startJobBody,
		},
		{
			name:  "skip-header-no-close-button",
			title: "Senior Developer",
			head:  "Skip to main content info@example.com 1 Broadway, Cambridge Search Search ",
			body:  "Senior Developer\n" + startJobBody,
		},
		{
			name:  "chat-widget-single-line",
			title: "Oracle EBS Consultant",
			head:  "ASK EXPERT EN EN DE What are you curious about? | or press enter Can you integrate X with our systems? Sending... Failed to send. Please try again. ",
			body:  "Oracle EBS Consultant Location: Bengaluru Experience: 12+ Years " + startJobBody,
		},
		{
			name:  "chat-widget-multi-line",
			title: "Oracle EBS Consultant",
			head:  "ASK EXPERT\nEN\nEN\nDE\nWhat are you curious about? | or press enter\nCan you integrate X with our systems?\nCan it connect to ERP modules?\nFailed to send. Please try again.\nRetry\nClose\n",
			body:  "Oracle EBS Consultant\nExperience: 12+ Years\n" + startJobBody,
		},
		{
			name:  "chat-widget-without-title",
			title: "",
			head:  "ASK EXPERT EN EN DE What are you curious about? | or press enter Can you integrate X with our systems? Failed to send. Please try again. ",
			body:  "Oracle EBS Consultant Experience: 12+ Years " + startJobBody,
		},
		{
			name:  "cookie-notice-single-line",
			title: "Backend Engineer",
			head:  "Cookies on example.com We use essential cookies to run this site. With your permission we also use analytics cookies to help us improve our website. Accept Reject ",
			body:  "Backend Engineer " + startJobBody,
		},
		{
			name:  "cookie-notice-multi-line",
			title: "Backend Engineer",
			head:  "Cookies on example.com\nWe use essential cookies to run this site.\nWith your permission we also use analytics cookies to understand how you use the site.\nAccept\nReject\n",
			body:  "Backend Engineer\n" + startJobBody,
		},
		{
			name:  "cookie-notice-additional-buttons",
			title: "Backend Engineer",
			head:  "Cookies on sample.example\nWe use essential cookies to make this site work. We would also like to set analytics cookies to help us improve it.\nAccept additional cookies\nReject additional cookies\nHide this cookie message\n",
			body:  "Job Description\n" + startJobBody,
		},
		{
			name:  "qr-and-otp-login-single-line",
			title: "Senior Developer",
			head:  "x Scan the QR code to download the App Get it on Google Play Download on the App Store x Login Mobile Number * Email Id * Send OTP OTP * Verify Submit ",
			body:  "Senior Developer " + startJobBody,
		},
		{
			name:  "qr-and-otp-login-multi-line",
			title: "Senior Developer",
			head:  "×\nScan the QR code to download the App\nGoogle Play\nApp Store\n×\nLogin\nMobile Number *\nEmail Id *\nSend OTP\nOTP *\nVerify\n",
			body:  "About the Role\n" + startJobBody,
		},
		{
			name:  "login-modal-only",
			title: "Platform Engineer",
			head:  "× Login Mobile Number * Email Id * Send OTP OTP * Resend OTP Verify ",
			body:  "Platform Engineer\n" + startJobBody,
		},
		{
			name:  "nav-strip-single-line",
			title: "Senior Cloud Engineer",
			head:  "Home About Us IT Services AI Infrastructure Cloud & IT Solutions Data Analytics Cybersecurity Careers Contact Us Careers ",
			body:  "Senior Cloud Engineer " + startJobBody,
		},
		{
			name:  "nav-strip-multi-line",
			title: "Senior Cloud Engineer",
			head:  "Home\nAbout Us\nIT Services\nAI Infrastructure\nCloud & IT Solutions\nIndustries\nResources\nCareers\nContact Us\nCareers\n",
			body:  "Senior Cloud Engineer\n" + startJobBody,
		},
		{
			name:  "nav-strip-long-services",
			title: "Site Reliability Engineer",
			head:  "Home About Us IT Services " + strings.Repeat("AI Infrastructure Cloud & IT Solutions ", 12) + "Careers Contact Us Careers ",
			body:  "Site Reliability Engineer " + startJobBody,
		},
		{
			name:  "phone-copyright-contact-form-single-line",
			title: "Software Engineer",
			head:  "+1 (317) 701-3647 (c) 2010 - 2026 Example. All Rights Reserved. Hello, We are happy to see you! Name * Email * Phone Message Quick Enquiry careers job ",
			body:  "Software Engineer " + startJobBody,
		},
		{
			name:  "phone-copyright-contact-form-multi-line",
			title: "Software Engineer",
			head:  "+1 (317) 701-3647\n(c) 2010 - 2026 Example. All Rights Reserved.\nHello, We are happy to see you!\nName *\nEmail *\nPhone\nMessage\nQuick Enquiry\ncareers\njob\n",
			body:  "Software Engineer\n" + startJobBody,
		},
		{
			name:  "contact-form-without-copyright",
			title: "Java Developer",
			head:  "Hello, We are happy to see you! Name * Email * Phone * Message Send Message ",
			body:  "Responsibilities\n" + startJobBody,
		},
		{
			name:  "nav-with-job-title-heading",
			title: "",
			head:  "Home About Us IT Services AI Infrastructure Cloud & IT Solutions Careers Contact Us Careers ",
			body:  "Job Description\n" + startJobBody,
		},
		{
			name:  "current-openings-repeated-single-line",
			title: "Java Developer",
			head:  "Current Openings Java Developer Embedded Developer Current Openings Java Developer Embedded Developer ",
			body:  "Full-Time Position Java Developer " + startJobBody,
		},
		{
			name:  "current-openings-repeated-multi-line",
			title: "Java Developer",
			head:  "Current Openings\nJava Developer\nEmbedded Developer\nCurrent Openings\nJava Developer\nEmbedded Developer\n",
			body:  "Full-Time Position\nJava Developer\n" + startJobBody,
		},
		{
			name:  "current-openings-repeated-no-title",
			title: "",
			head:  "Current Openings Java Developer Embedded Developer Current Openings Java Developer Embedded Developer ",
			body:  "Full-Time Position Java Developer " + startJobBody,
		},
		{
			name:  "current-openings-single-list-with-title",
			title: "Java Developer",
			head:  "Current Openings\nJava Developer\nEmbedded Developer\nSystems Analyst\n",
			body:  "Full-Time Position\nJava Developer\n" + startJobBody,
		},
		{
			name:  "chained-cookie-and-nav",
			title: "Data Engineer",
			head:  "Cookies on example.com We use essential cookies to run this site. Accept Reject Home About Us IT Services AI Infrastructure Careers Contact Us Careers ",
			body:  "Data Engineer " + startJobBody,
		},
		{
			name:  "chained-skip-and-chat",
			title: "Oracle EBS Consultant",
			head:  "Skip to content info@example.com 1 Broadway, Cambridge Search Close this search box ASK EXPERT EN DE What are you curious about? | or press enter Failed to send. Please try again. ",
			body:  "Oracle EBS Consultant Experience: 12+ Years " + startJobBody,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.head + tc.body
			got := cleanCareerStart(in, tc.title)
			if got != tc.body {
				t.Fatalf("got %q, want %q", got, tc.body)
			}
			if again := cleanCareerStart(got, tc.title); again != got {
				t.Fatalf("not idempotent: second pass changed %q to %q", got, again)
			}
		})
	}
}

func TestCleanCareerStartKeepsProtectedStarts(t *testing.T) {
	stays := []struct {
		name  string
		title string
		text  string
	}{
		{
			name:  "employer-intro-before-title",
			title: "Senior Developer",
			text:  "Example Corp is a leading cloud infrastructure company founded in 2015. We help engineering teams run distributed workloads reliably.\nSenior Developer\n" + startJobBody,
		},
		{
			name:  "employer-intro-about-us",
			title: "Senior Developer",
			text:  "About Example Corp: We build privacy-first software including cookie consent banners, chat APIs, and login security.\nSenior Developer\n" + startJobBody,
		},
		{
			name:  "applicant-outage-notice",
			title: "Backend Engineer",
			text:  "Notice: our recruitment system has an outage right now. Please email your CV to jobs@example.org while we restore the portal.\nBackend Engineer\n" + startJobBody,
		},
		{
			name:  "applicant-scam-alert",
			title: "Data Engineer",
			text:  "Important update for applicants: Example Ltd never charges a fee for interviews or job offers.\nData Engineer\n" + startJobBody,
		},
		{
			name:  "posting-date-before-title",
			title: "Java Developer",
			text:  "Posted on: 2026-05-12\nJava Developer\n" + startJobBody,
		},
		{
			name:  "reference-number-before-title",
			title: "Java Developer",
			text:  "Ref: ENG-2026-0412\nJob ID: 10924\nJava Developer\n" + startJobBody,
		},
		{
			name:  "location-before-title",
			title: "Systems Engineer",
			text:  "Location: Bengaluru (Hybrid)\nSystems Engineer\n" + startJobBody,
		},
		{
			name:  "pay-before-title",
			title: "Systems Engineer",
			text:  "Salary: ₹18–25 LPA\nCTC: 20 LPA fixed\nSystems Engineer\n" + startJobBody,
		},
		{
			name:  "shift-before-title",
			title: "Site Reliability Engineer",
			text:  "Night shift (6 PM - 3 AM IST), rotational weekends.\nSite Reliability Engineer\n" + startJobBody,
		},
		{
			name:  "walk-in-address-before-title",
			title: "Java Developer",
			text:  "Walk-in Drive: 22 May 2026, 10 AM to 2 PM at 14 MG Road, Indiranagar, Bengaluru 560038. Call +91 98765 43210 or email hr@example.org.\nJava Developer\n" + startJobBody,
		},
		{
			name:  "application-email-before-title",
			title: "Backend Engineer",
			text:  "Skip to your next role! Send your resume to jobs@example.org with subject Backend Engineer.\nBackend Engineer\n" + startJobBody,
		},
		{
			name:  "duties-mention-cookie-and-buttons",
			title: "Frontend Engineer",
			text:  "We use essential cookies to build privacy tooling. Design controls to accept or reject cookies across mobile and desktop apps. " + startJobBody,
		},
		{
			name:  "duties-mention-chat-widget",
			title: "Frontend Engineer",
			text:  "Build an Ask Expert chat widget where users see 'What are you curious about? | or press enter' and clear 'Failed to send. Please try again.' errors. " + startJobBody,
		},
		{
			name:  "duties-mention-otp-login",
			title: "Backend Engineer",
			text:  "Implement OTP login flows covering Mobile Number, Email Id, Send OTP, and OTP verification with rate limits. " + startJobBody,
		},
		{
			name:  "duties-mention-nav-words",
			title: "Full Stack Engineer",
			text:  "Maintain marketing pages including Home, About Us, IT Services, AI Infrastructure, Cloud & IT Solutions, Careers, and Contact Us. " + startJobBody,
		},
		{
			name:  "copyright-law-role",
			title: "Legal Tech Engineer",
			text:  "Copyright law experience is required for this engineering role building automated rights checks. " + startJobBody,
		},
		{
			name:  "multi-role-prose-current-openings",
			title: "Java Developer",
			text:  "Current Openings: We are hiring across backend and embedded teams. Java Developer and Embedded Developer roles are available now. " + startJobBody,
		},
		{
			name:  "current-openings-no-repeat",
			title: "Java Developer",
			text:  "Current Openings\nJava Developer\nEmbedded Developer\nLocation: Pune\n" + startJobBody,
		},
		{
			name:  "quick-enquiry-with-apply-sentence",
			title: "Software Engineer",
			text:  "Quick Enquiry: Interested in this role? Email your CV to hr@example.org with Name, Email, Phone, and Message. " + startJobBody,
		},
		{
			name:  "cookie-notice-with-deadline",
			title: "Backend Engineer",
			text:  "Cookies on example.com We use essential cookies to run this site. Apply by 10 May. Accept Reject Backend Engineer " + startJobBody,
		},
		{
			name:  "unknown-short-prefix",
			title: "Backend Engineer",
			text:  "Engineering Excellence Program — Batch of 2026.\nBackend Engineer\n" + startJobBody,
		},
		{
			name:  "phone-and-address-without-form-or-copyright",
			title: "Java Developer",
			text:  "+1 (317) 701-3647 120 Market Street, Suite 400. Call ahead for the interview venue.\nJava Developer\n" + startJobBody,
		},
		{
			name:  "non-latin-notice-in-prefix",
			title: "Backend Engineer",
			text:  "आवेदन की अंतिम तिथि 30 मई है। कृपया अपना बायोडाटा भेजें।\nBackend Engineer\n" + startJobBody,
		},
		{
			name:  "nav-cannot-clip-careers-title",
			title: "Careers Lead",
			text:  "Home About Us IT Services AI Infrastructure Cloud & IT Solutions Contact Us Careers Lead " + startJobBody,
		},
		{
			name:  "stipend-before-title",
			title: "Software Intern",
			text:  "Stipend: Rs. 30,000/month\nSoftware Intern\n" + startJobBody,
		},
		{
			name:  "employer-intro-we-are-company",
			title: "Backend Engineer",
			text:  "We are a fast-growing SaaS company building IT Services and Cloud & IT Solutions for startups.\nBackend Engineer\n" + startJobBody,
		},
		{
			name:  "nav-cannot-clip-job-title",
			title: "Job Coach",
			text:  "+1 (317) 701-3647 (c) 2010 - 2026 Example. All Rights Reserved. Hello, We are happy to see you! Name * Email * Phone Message Quick Enquiry careers Job Coach " + startJobBody,
		},
	}
	for _, tc := range stays {
		t.Run(tc.name, func(t *testing.T) {
			if got := cleanCareerStart(tc.text, tc.title); got != tc.text {
				t.Fatalf("unexpectedly modified text:\ngot:  %q\nwant: %q", got, tc.text)
			}
		})
	}
}

func TestCleanCareerStartKeepsProtectedTextAfterChrome(t *testing.T) {
	cases := []struct {
		name  string
		title string
		head  string
		kept  string
	}{
		{
			name:  "outage-notice-after-skip-header",
			title: "Senior Developer",
			head:  "Skip to content info@example.com 1 Broadway, Cambridge Search Search Close this search box ",
			kept:  "Notice: our recruitment system has an outage. Please email your CV to jobs@example.org. Senior Developer " + startJobBody,
		},
		{
			name:  "outage-notice-after-cookie-notice",
			title: "Senior Developer",
			head:  "Cookies on example.com We use essential cookies to run this site. Accept Reject ",
			kept:  "Our recruitment system has an outage until Monday. Please send your resume to jobs@example.org. Senior Developer " + startJobBody,
		},
		{
			name:  "employer-intro-after-chat",
			title: "Oracle EBS Consultant",
			head:  "ASK EXPERT EN EN DE What are you curious about? | or press enter Failed to send. Please try again. ",
			kept:  "Example Systems is a leading enterprise software company founded in 2012. Oracle EBS Consultant " + startJobBody,
		},
		{
			name:  "date-ref-place-pay-shift-walkin-after-nav",
			title: "Java Developer",
			head:  "Home About Us IT Services AI Infrastructure Careers Contact Us Careers ",
			kept:  "Posted on: 2026-05-01\nRef: REQ-4410\nLocation: Pune\nSalary: ₹15 LPA\nNight shift\nWalk-in at 14 FC Road, Pune\nJava Developer\n" + startJobBody,
		},
		{
			name:  "walkin-stops-skip-header-scan",
			title: "Java Developer",
			head:  "Skip to content ",
			kept:  "1 Broadway, Cambridge Walk-in Drive at 10 AM Search Close this search box Java Developer " + startJobBody,
		},
		{
			name:  "nav-stops-before-outage-notice",
			title: "Senior Developer",
			head:  "Home About Us IT Services AI Infrastructure Careers Contact Us Careers ",
			kept:  "Notice: our recruitment system has an outage. Please email your CV to jobs@example.org. Senior Developer " + startJobBody,
		},
		{
			name:  "careers-title-kept-after-contact-us",
			title: "Careers Lead",
			head:  "Home About Us IT Services AI Infrastructure Cloud & IT Solutions Contact Us ",
			kept:  "Careers Lead " + startJobBody,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.head + tc.kept
			if got := cleanCareerStart(in, tc.title); got != tc.kept {
				t.Fatalf("got  %q\nwant %q", got, tc.kept)
			}
		})
	}
}

func TestCleanCareerStartNeverDropsOrShrinksBelow200(t *testing.T) {
	// Remaining body is under 200 characters: must keep original verbatim.
	shortBodies := []string{
		"Senior Developer Build APIs in Go.",
		"Senior Developer " + strings.Repeat("x", 180),
		"Senior Developer " + strings.Repeat("é", 180), // 197 runes even though > 200 bytes
	}
	chrome := "Cookies on example.com We use essential cookies to run this site. Accept Reject "
	for i, body := range shortBodies {
		in := chrome + body
		if got := cleanCareerStart(in, "Senior Developer"); got != in {
			t.Errorf("case %d shrank text to %d runes: %q", i, utf8.RuneCountInString(got), got)
		}
	}

	// Never return empty string or fewer than 200 runes on any synthetic input when cutting.
	allInputs := []string{
		chrome,
		"Skip to content info@example.com 1 Broadway, Cambridge Search Search Close this search box",
		"ASK EXPERT EN EN DE What are you curious about? | or press enter Failed to send. Please try again.",
		"x Scan the QR code to download the App x Login Mobile Number * Email Id * Send OTP OTP *",
		"Home About Us IT Services AI Infrastructure Cloud & IT Solutions Careers Contact Us Careers",
		"+1 (317) 701-3647 (c) 2010 - 2026 Example. All Rights Reserved. Hello, We are happy to see you! Name * Email * Phone Message Quick Enquiry careers job",
		"Current Openings Java Developer Embedded Developer Current Openings Java Developer Embedded Developer",
		"Short text",
		"",
		chrome + "Senior Developer " + strings.Repeat("a", 182), // 199 runes after cut
		chrome + "Senior Developer " + strings.Repeat("a", 183), // 200 runes after cut
	}
	for _, in := range allInputs {
		got := cleanCareerStart(in, "Senior Developer")
		if got == "" && in != "" {
			t.Fatalf("dropped job text for %q", in)
		}
		if got != in && utf8.RuneCountInString(got) < 200 {
			t.Fatalf("left %d runes (<200) for %q -> %q", utf8.RuneCountInString(got), in, got)
		}
	}
}

func TestCleanCareerStartAndEndMaterialize(t *testing.T) {
	head := "Cookies on example.com We use essential cookies to run this site. Accept Reject\n"
	core := "Senior Developer\n" + startJobBody
	tail := "\nFull Name *\nPhone *\nEmail *\nSubmit"
	body := head + core + tail

	p := Posting{Title: "Senior Developer", Plain: body, HasPlain: true, ExtractionVersion: 1}
	p.Details = []byte(`{"skills_required":{"value":["Linux"]}}`)
	s := &Store{skillID: map[string]int32{"Linux": 7}}

	raw, before, _ := s.materialize(p, nil)
	p.careerPage = true
	desc, after, skills := s.materialize(p, nil)
	if len(skills) != 1 || skills[0] != 7 {
		t.Fatal("lost original skill evidence")
	}
	if gunzipText(raw) != body || gunzipText(desc) != core || bytes.Equal(before, after) ||
		bytes.Equal(hashPosting(p, before, nil), hashPosting(p, after, nil)) {
		t.Fatalf("unexpected materialize result: raw=%q desc=%q", gunzipText(raw), gunzipText(desc))
	}
	// Cached description without fresh Plain is untouched.
	p.HasPlain = false
	kept, sum, _ := s.materialize(p, &existingSource{Desc: raw, DescHash: before})
	if !bytes.Equal(raw, kept) || !bytes.Equal(before, sum) || p.Plain != body {
		t.Fatal("cached body was rewritten or Plain mutated")
	}

	// Non-careerPage postings are never cleaned.
	p.HasPlain = true
	p.careerPage = false
	nonCareer, _, _ := s.materialize(p, nil)
	if gunzipText(nonCareer) != body {
		t.Fatal("non-career posting was rewritten")
	}

	// Combined start + end cleaning that would fall below 200 runes reverts part 1.
	shortCore := "Senior Developer " + strings.Repeat("build reliable software ", 7) // 185 runes
	shortBody := head + shortCore + tail
	pShort := Posting{Title: "Senior Developer", Plain: shortBody, HasPlain: true, ExtractionVersion: 1, careerPage: true}
	shortDesc, _, _ := s.materialize(pShort, nil)
	if got := gunzipText(shortDesc); got != cleanCareerText(shortBody) {
		t.Fatalf("combined start+end fell below 200 runes: got %q (%d runes), want cleanCareerText(before) %q",
			got, utf8.RuneCountInString(got), cleanCareerText(shortBody))
	}
}

func TestCleanCareerStartFallbackDictSeesOriginal(t *testing.T) {
	// With ExtractionVersion == 0, fallback dictionary extraction must still read original p.Plain.
	head := "Cookies on example.com We use essential cookies to run this site. Accept Reject\n"
	body := head + "Senior Developer\n" + startJobBody
	dict := skills.LoadExtraction()
	skillID := map[string]int32{}
	for i, sk := range dict.Skills() {
		skillID[sk.Name] = int32(i + 1)
	}
	s := &Store{dict: dict, skillID: skillID}
	p := Posting{Title: "Senior Developer", Plain: body, HasPlain: true, ExtractionVersion: 0, careerPage: false}
	_, _, rawSkills := s.materialize(p, nil)
	p.careerPage = true
	desc, _, cleanedSkills := s.materialize(p, nil)
	if gunzipText(desc) != "Senior Developer\n"+startJobBody {
		t.Fatalf("expected cleaned start, got %q", gunzipText(desc))
	}
	if len(rawSkills) != len(cleanedSkills) {
		t.Fatalf("skill IDs changed: raw=%v cleaned=%v", rawSkills, cleanedSkills)
	}
	for i := range rawSkills {
		if rawSkills[i] != cleanedSkills[i] {
			t.Fatalf("skill IDs changed: raw=%v cleaned=%v", rawSkills, cleanedSkills)
		}
	}
	if p.Plain != body {
		t.Fatal("materialize mutated p.Plain")
	}
}

func TestCleanCareerStartNoJobDisappears(t *testing.T) {
	// Every synthetic posting with >= 200 runes or shorter must keep a non-empty description
	// and never shrink below 200 runes when changed.
	fixtures := []struct {
		title string
		text  string
	}{
		{"Senior Developer", "Skip to content info@example.com 1 Broadway, Cambridge Search Search Close this search box Senior Developer " + startJobBody},
		{"Oracle EBS Consultant", "ASK EXPERT EN EN DE What are you curious about? | or press enter Can you integrate X with our systems? Failed to send. Please try again. Oracle EBS Consultant Experience: 12+ Years " + startJobBody},
		{"Backend Engineer", "Cookies on example.com We use essential cookies to run this site. With your permission we also use analytics cookies. Accept Reject Backend Engineer " + startJobBody},
		{"Senior Developer", "x Scan the QR code to download the App x Login Mobile Number * Email Id * Send OTP OTP * Senior Developer " + startJobBody},
		{"Cloud Engineer", "Home About Us IT Services AI Infrastructure Cloud & IT Solutions Careers Contact Us Careers Cloud Engineer " + startJobBody},
		{"Software Engineer", "+1 (317) 701-3647 (c) 2010 - 2026 Example. All Rights Reserved. Hello, We are happy to see you! Name * Email * Phone Message Quick Enquiry careers job Software Engineer " + startJobBody},
		{"Java Developer", "Current Openings Java Developer Embedded Developer Current Openings Java Developer Embedded Developer Full-Time Position Java Developer " + startJobBody},
		{"Java Developer", "Java Developer\nShort listing only."},
		{"Java Developer", "Cookies on example.com We use essential cookies to run this site. Accept Reject Java Developer"},
	}
	for i, fx := range fixtures {
		p := Posting{Title: fx.title, Plain: fx.text, HasPlain: true, careerPage: true, ExtractionVersion: 1}
		s := &Store{skillID: map[string]int32{}}
		desc, _, _ := s.materialize(p, nil)
		got := gunzipText(desc)
		if strings.TrimSpace(got) == "" {
			t.Fatalf("fixture %d disappeared", i)
		}
		if got != fx.text && utf8.RuneCountInString(got) < 200 {
			t.Fatalf("fixture %d shrank to %d runes", i, utf8.RuneCountInString(got))
		}
	}
}

func TestCleanCareerStartTiming(t *testing.T) {
	corpus := []struct {
		title string
		text  string
	}{
		{"Senior Developer", "Skip to content info@example.com 1 Broadway, Cambridge Search Search Close this search box Senior Developer " + startJobBody},
		{"Oracle EBS Consultant", "ASK EXPERT EN EN DE What are you curious about? | or press enter Can you integrate X with our systems? Failed to send. Please try again. Oracle EBS Consultant Experience: 12+ Years " + startJobBody},
		{"Backend Engineer", "Cookies on example.com We use essential cookies to run this site. With your permission we also use analytics cookies. Accept Reject Backend Engineer " + startJobBody},
		{"Senior Developer", "x Scan the QR code to download the App x Login Mobile Number * Email Id * Send OTP OTP * Senior Developer " + startJobBody},
		{"Cloud Engineer", "Home About Us IT Services AI Infrastructure Cloud & IT Solutions Careers Contact Us Careers Cloud Engineer " + startJobBody},
		{"Software Engineer", "+1 (317) 701-3647 (c) 2010 - 2026 Example. All Rights Reserved. Hello, We are happy to see you! Name * Email * Phone Message Quick Enquiry careers job Software Engineer " + startJobBody},
		{"Java Developer", "Current Openings Java Developer Embedded Developer Current Openings Java Developer Embedded Developer Full-Time Position Java Developer " + startJobBody},
		{"Senior Developer", "About Example Corp: " + strings.Repeat(startJobBody+" ", 100)}, // ~20 KB clean text
		{"Backend Engineer", strings.Repeat("Home About Us Services ", 150) + "Careers Contact Us Careers Backend Engineer " + startJobBody},
		{"Oracle EBS Consultant", "ASK EXPERT EN DE What are you curious about? | or press enter " + strings.Repeat("Can you integrate module X with our ERP? ", 70) + "Failed to send. Please try again. Oracle EBS Consultant " + startJobBody},
	}
	// Warm up compiled patterns once, then measure.
	for _, c := range corpus {
		_ = cleanCareerStart(c.text, c.title)
	}
	const passes = 50
	start := time.Now()
	for range passes {
		for _, c := range corpus {
			_ = cleanCareerStart(c.text, c.title)
		}
	}
	perText := time.Since(start) / time.Duration(passes*len(corpus))
	t.Logf("cleanCareerStart mean: %v per text across %d texts x %d passes", perText, len(corpus), passes)
	if perText > 500*time.Microsecond {
		t.Fatalf("cleanCareerStart took %v per text, limit is 500µs", perText)
	}
}

func BenchmarkCleanCareerStart(b *testing.B) {
	inputs := []struct {
		title string
		text  string
	}{
		{"Senior Developer", "Skip to content info@example.com 1 Broadway, Cambridge Search Search Close this search box Senior Developer " + startJobBody},
		{"Oracle EBS Consultant", "ASK EXPERT EN EN DE What are you curious about? | or press enter Can you integrate X with our systems? Failed to send. Please try again. Oracle EBS Consultant Experience: 12+ Years " + startJobBody},
		{"Backend Engineer", "Cookies on example.com We use essential cookies to run this site. Accept Reject Backend Engineer " + startJobBody},
		{"Senior Developer", "About Example Corp: " + strings.Repeat(startJobBody+" ", 20)},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := inputs[i%len(inputs)]
		_ = cleanCareerStart(c.text, c.title)
	}
}
