package store

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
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
		if gunzipText(got) != p.Plain {
			t.Fatalf("lost application change at cut %d", cut)
		}
	}
}
