package careerpage

import (
	"testing"
)

func TestReadBoardPublicationEvidence(t *testing.T) {
	const first = `<article><h2>Data Engineer</h2><p>Requirements: Go. Apply now</p>`
	const second = `<article><h2>Backend Engineer</h2><p>Requirements: SQL. Apply now</p>`
	const end = "</article>"
	const graph = `<script type="application/ld+json">[{"@type":"JobPosting","title":"Backend Engineer","datePosted":"2024-03-02"},{"@type":"JobPosting","title":"Data Engineer","datePosted":"2024-02-01"}]</script>`
	for _, tc := range []struct{ body, a, b, source string }{
		{graph + first + end + second + end, "2024-02-01", "2024-03-02", "state.datePosted"},
		{first + end + second + end + graph, "2024-02-01", "2024-03-02", "state.datePosted"},
		{first + "<p>Job Posted Date: 01/Feb/2024</p>" + end + second + "<span>Date posted:</span><span>March 2nd, 2024</span>" + end, "2024-02-01", "2024-03-02", "label"},
		{first + "<p>Posted on</p>" + end + second + "<p>Published date: 2 Mar 2024</p>" + end, "", "2024-03-02", "label"},
	} {
		r := parse(t, "page", tc.body, nil)
		if len(r.Postings) != 2 {
			t.Fatal("unexpected roster", len(r.Postings))
		}
		checkReadSource(t, r.Postings[0], tc.a, tc.source)
		checkReadSource(t, r.Postings[1], tc.b, tc.source)
	}
}
