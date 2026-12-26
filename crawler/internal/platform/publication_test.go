package platform

import (
	"testing"
	"time"
)

func TestPublicationEvidence(t *testing.T) {
	for _, raw := range []string{"03/04/2025", "March 2024", "2025-12", "0001-01-01T00:00:00", "1970-01-01T00:00:00Z", "9999-12-31", "2025-02-29"} {
		if PublicationTime(raw) != nil {
			t.Error(raw)
		}
	}
	p := Posting{}
	p.OfferDate("posted", "2024-03-01T00:30:00+05:30")
	if p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != "2024-02-29T19:00:00Z" {
		t.Fatal(p)
	}
	p.LabelledDates("Posted: 2024-03-02")
	if !p.DateConflict || p.PostedAt != nil {
		t.Fatal(p)
	}
	p.OfferDate("original.firstPublished", "2016-02-29")
	if p.DateConflict || p.PostedAt == nil || p.PostedAt.UTC().Format(time.DateOnly) != "2016-02-29" {
		t.Fatal(p)
	}
}

func TestScopedHTMLDates(t *testing.T) {
	for _, tc := range []struct{ body, day string }{
		{`<meta itemprop="datePosted" content="2022-01-03">`, "2022-01-03"},
		{`<span class="posted"><time datetime="2022-01-04"></time></span>`, "2022-01-04"},
		{`<script type="application/json">{"jobs":[{"id":"44","datePosted":"2021-12-01"},{"id":"42","datePosted":"2022-01-05"}]}</script>`, "2022-01-05"},
		{`<script>window.job = {"jobId":"42","postedOn":"2023-01-06"};</script>`, "2023-01-06"},
		{`<aside>Posted on 2023-01-01</aside><p>Closing date: 2023-11-01</p><time datetime="2023-06-01">Apply by</time>`, ""},
		{`<h1>Other Engineer</h1><div class="metadata"><span>2022-03-04</span></div>`, ""},
		{`<h1>Data Engineer</h1><div class="metadata"><span>2022-03-04</span></div>`, "2022-03-04"},
		{`<meta name="datePosted" content="2024-10-01"><p>Posted: 2023-10-03</p>`, ""},
	} {
		p := Posting{Title: "Data Engineer", SourceJobID: "42", ApplyURL: "https://jobs.example/jobs/42"}
		p.DetailDates([]byte(tc.body))
		day := ""
		if p.PostedAt != nil {
			day = p.PostedAt.Format(time.DateOnly)
		}
		if day != tc.day {
			t.Errorf("%q got %s want %s", tc.body, day, tc.day)
		}
	}
}
