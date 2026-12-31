package store

import "testing"

func TestMaterializeDisplayOnly(t *testing.T) {
	s := new(Store)
	p := Posting{Plain: "ExperienceBachelor\n\uf0b7 Go", DisplayPlain: "Experience Bachelor\n\uf0b7 Go", HasPlain: true, ExtractionVersion: 1}
	desc, hash, _ := s.materialize(p, nil)
	if got := gunzipText(desc); got != "Experience Bachelor\n• Go" {
		t.Fatal(got)
	}
	raw, sum := gzipText(p.Plain)
	p.HasPlain = false
	cached, _, _ := s.materialize(p, &existingSource{Desc: raw, DescHash: sum})
	if string(hash) == string(sum) || gunzipText(cached) != p.Plain {
		t.Fatal("unexpected digest or reuse")
	}
}

func TestPartialReadWithDisplayRepairs(t *testing.T) {
	s := new(Store)
	const prefix = "Products and Services\nCompany Resources\n"
	const body = "Engineer\n\uf0b7 " + sampleDuties
	p := Posting{Plain: body, HasPlain: true, ExtractionVersion: 1, careerPage: true, textPlatform: "careerpage"}
	desc, hash, _ := s.materialize(p, nil)
	p.Plain = prefix + body
	p.keepSuffix = true
	got, _, _ := s.materialize(p, &existingSource{Desc: desc, DescHash: hash})
	if gunzipText(got) != "Engineer\n• "+sampleDuties {
		t.Fatalf("prefix returned: %q", gunzipText(got))
	}
}

func TestApplicationLimitsSurviveCompression(t *testing.T) {
	const limits = "Upload CV (PDF only, max 2MB)\nPortfolio summary (min 80 characters)"
	p := Posting{Plain: sampleDuties + "\nName\nEmail\n" + limits + "\nSubmit", HasPlain: true, ExtractionVersion: 1, careerPage: true, textPlatform: "careerpage"}
	desc, _, _ := new(Store).materialize(p, nil)
	if got := gunzipText(desc); got != sampleDuties+"\n"+limits {
		t.Fatal(got)
	}
}
