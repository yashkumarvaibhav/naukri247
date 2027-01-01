package store

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

func TestApplicantInstructionsAtStorage(t *testing.T) {
	const fields = "Full Name *\nThis field is required.\nEmail *\nPlease enter a valid email address.\n"
	const notice = "We use cookies to improve your browsing experience.\nAccept all\n"
	const footer = "\n© 2026 Example. All rights reserved."
	const menu = "Products and Services\nCompany Resources\n"
	for _, instruction := range []string{
		"Attach your résumé / profile / cover letter (.pdf / .odt / max 4MB)",
		"Upload CV/Resume * Allowed Type(s): .rtf, .pdf",
		"Select a document\n3 MB limit.\nAllowed types: pdf, odt.",
		"You may attach only two files (8 MB combined).",
		"Upload CV (PDF only, max 2MB)\nPortfolio summary (min 80 characters)",
		"Attach your résumé  /  profile\nMaximum file size 3 MB\nAllowed types: .odt, .pdf.",
	} {
		t.Run(instruction, func(t *testing.T) {
			form := fields + instruction + "\nSubmit"
			raw := sampleDuties + "\n" + form
			want := sampleDuties + "\n" + instruction
			s := new(Store)
			p := Posting{Plain: notice + raw + footer, HasPlain: true, ExtractionVersion: 1, careerPage: true, textPlatform: "careerpage"}
			desc, hash, _ := s.materialize(p, nil)
			if got := gunzipText(desc); got != want {
				t.Fatalf("stored %q, want %q", got, want)
			}
			ex := &existingSource{Desc: desc, DescHash: hash}
			p.keepSuffix = true
			p.Plain = menu + raw
			partial, digest, _ := s.materialize(p, ex)
			if !bytes.Equal(partial, desc) || !bytes.Equal(digest, hash) || gunzipText(partial) != want {
				t.Fatalf("partial %q", gunzipText(partial))
			}
			p.HasPlain = false
			cached, sum, _ := s.materialize(p, ex)
			if !bytes.Equal(cached, desc) || !bytes.Equal(sum, hash) {
				t.Fatal("skipped read changed stored body")
			}
			for _, text := range []string{raw, want} {
				if got := jobtext.Stored("careerpage", text); got != want {
					t.Errorf("preview %q", got)
				}
			}
		})
	}
}

func TestUncertainApplicantBoundary(t *testing.T) {
	const fields = "Name\nEmail\n"
	for _, instruction := range []string{
		"Use the link in your invitation to complete the exercise",
		"Bring the original certificate.",
		"Keep the two references in separate envelopes",
		"Email careers@example.test\nApply by 21 March",
		"Questions? Call +91 98765 43210 before Friday.",
		"Deadline: 12 May\nDo not include a photograph.",
		"Full Name * Email * Upload CV/Resume * Allowed Type(s): .rtf, .pdf",
		"You may attach only two files (8 MB combined).\nOnly signed copies count.",
	} {
		form := fields + instruction + "\nSubmit"
		for _, raw := range []string{sampleDuties + "\n" + form, form + "\n" + sampleDuties, sampleDuties + "\n" + form + "\nClose\nHours vary."} {
			p := Posting{Plain: raw, HasPlain: true, ExtractionVersion: 1, careerPage: true, textPlatform: "careerpage"}
			desc, _, _ := new(Store).materialize(p, nil)
			got := gunzipText(desc)
			for _, body := range []string{got, jobtext.Stored("careerpage", raw), jobtext.Stored("careerpage", got)} {
				if !strings.Contains(body, instruction) || !strings.Contains(body, sampleDuties) {
					t.Errorf("lost %q from %q in %q", instruction, raw, body)
				}
			}
		}
	}
}

func TestNewLeadingInstructionIsNotOldMenu(t *testing.T) {
	const instruction = "You may attach only two files (8 MB combined).\n"
	desc, sum := gzipText(sampleDuties)
	p := Posting{Plain: instruction + sampleDuties, HasPlain: true, ExtractionVersion: 1, careerPage: true, textPlatform: "careerpage", keepSuffix: true}
	for _, cut := range []int{0, len(instruction)} {
		p.startCut = cut
		got, _, _ := new(Store).materialize(p, &existingSource{Desc: desc, DescHash: sum})
		want := sampleDuties + "\n" + strings.TrimSpace(instruction)
		if gunzipText(got) != want {
			t.Fatalf("lost application change at cut %d", cut)
		}
	}
}

func checkStoredCareer(t *testing.T, raw, want string) {
	t.Helper()
	p := Posting{HasPlain: true, ExtractionVersion: 1, careerPage: true, textPlatform: "careerpage"}
	for pass := 1; pass <= 2; pass++ {
		p.Plain = raw
		desc, _, _ := new(Store).materialize(p, nil)
		if got := gunzipText(desc); got != want {
			t.Errorf("pass %d: %q => %q, want %q", pass, raw, got, want)
			return
		}
		raw = want
	}
}

func TestCareerCutAtStorage(t *testing.T) {
	const limit = "PDF only, max 2MB"
	const consent = "By submitting this application, I consent to the processing of my personal data for recruitment."
	const fields = "Name\nEmail\nMobile\nUniversity\nDepartment\n" + limit + "\nAddress\nCity\nState\nCountry\nPostal code\n"
	const footer = "Submit\nShare this job\nLinkedIn\nSenior Analyst\nWe use cookies to improve performance.\nAccept all\nCookie settings"
	const body = sampleDuties + "\n"
	checkStoredCareer(t, body+fields+footer, body+limit)
	const facts = "Your answer must contain a minimum of 80 characters.\nApply via the candidate portal\njobs@example.test\nApplications close 20 May\n" + consent
	checkStoredCareer(t, body+fields+facts+"\n"+consent+"\n"+footer, body+limit+"\n"+facts)
	const prompt = "Write at least 100 words about your approach."
	const agreement = "I have read and agree to the recruitment privacy policy."
	checkStoredCareer(t, body+fields+"Click to upload or drag & drop\n"+prompt+"\n"+agreement+"\n"+footer, body+limit+"\n"+prompt+"\n"+agreement)
	const duty = "Design a validator that enforces a minimum of 80 characters for each response."
	checkStoredCareer(t, body+duty+"\n"+fields+footer, body+duty+"\n"+limit)
	const laterCut = body + "Required documents\nName\nEmail\nUpload CV (PDF only, max 2MB)\nSubmit"
	checkStoredCareer(t, laterCut, body+"Required documents\nName\nUpload CV (PDF only, max 2MB)")
	const checklist = body + "Required documents\nName\nEmail\nPDF only, max 2MB\nSubmit"
	checkStoredCareer(t, checklist, checklist)
	for _, n := range []int{12, 13} {
		var limits []string
		for i := range n {
			limits = append(limits, "Answer "+string(rune('A'+i))+" (minimum 80 characters)")
		}
		terms := strings.Join(limits, "\n")
		raw := body + "Name\nEmail\n" + terms + "\nSubmit"
		want := body + terms
		if n > 12 {
			want = raw
		}
		checkStoredCareer(t, raw, want)
	}
}

func TestCareerStoredSkills(t *testing.T) {
	const body = sampleDuties + "\nRequired skills\nPython"
	const limit = "Upload CV (Microsoft Word or PDF only, max 2MB)\nSubject: Java Developer"
	p := Posting{Plain: body + "\nName\nEmail\n" + limit + "\nSubmit", HasPlain: true, ExtractionVersion: 1, careerPage: true, textPlatform: "careerpage"}
	desc, _, _ := new(Store).materialize(p, nil)
	stored := gunzipText(desc)
	if stored != body+"\n"+limit {
		t.Fatal(stored)
	}
	legacy := &Store{dict: skills.LoadExtraction(), skillID: map[string]int32{"Python": 1, "Java": 2, "Microsoft Word": 3}}
	p.ExtractionVersion = 0
	_, _, ids := legacy.materialize(p, nil)
	if len(ids) != 1 || ids[0] != 1 {
		t.Fatalf("fallback skills %v", ids)
	}
	for _, text := range []string{p.Plain, stored} {
		coverage, err := extract.ExtractStoredCoverage("Engineer", text, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		details, err := coverage.CoverageDetails(nil)
		if err != nil {
			t.Fatal(err)
		}
		if names := extract.CoverageSkills(details); strings.Join(names, ",") != "Linux,Python" || strings.Contains(string(details), "Microsoft Word") || strings.Contains(string(details), "Java") {
			t.Errorf("unexpected skill evidence %s", details)
		}
	}
}
