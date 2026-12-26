package careerpage

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func vacancy(title string, id int) string {
	return fmt.Sprintf(`<div><div><div class="bold uppercase">%s</div><div><span>Location</span> Pune, India</div></div><div><span>Full Time</span><a href="/openings/detail?id=%d">View More <i></i></a></div></div>`, title, id)
}

func fullRole(title string) string {
	return `<main><h1>` + title + `</h1><div class="metadata"><span>2024-01-02</span><span>Full time</span></div><p>Location: Mumbai</p><p>Experience: 4-6 years</p><p>Responsibilities: Build reliable payment systems and maintain Go services.</p><a href="/apply">Apply now</a></main><footer>Posted on 2025-10-09</footer>`
}

func TestCousinCards(t *testing.T) {
	list := vacancy("Cloud Application Engineer", 73) + vacancy("Python", 74) + `<a href="/apply">Apply now</a>`
	details := map[string]string{"https://jobs.lilac.example/openings/detail?id=73": fullRole("Cloud Application Engineer"), "https://jobs.lilac.example/openings/detail?id=74": fullRole("Python")}
	for _, mode := range []string{"page", "links"} {
		r := parse(t, mode, list, details)
		if r.Truncated || len(r.Postings) != 2 {
			t.Fatalf("%s %+v", mode, r)
		}
		for i, p := range r.Postings {
			if !strings.HasSuffix(p.ApplyURL, fmt.Sprintf("?id=%d", 73+i)) || p.SharedApply || p.ListSignature == "" || !strings.Contains(p.DescriptionPlain, "payment systems") || !strings.Contains(p.Experience, "4-6") || len(p.Locations) != 1 || p.Locations[0].Text != "Mumbai" || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2024-01-02" {
				t.Errorf("%s %+v", mode, p)
			}
		}
		if mode == "page" {
			stub := parse(t, "page", strings.ReplaceAll(vacancy("Cloud Application Engineer", 73), "View More", "Apply now"), nil)
			if r.Postings[0].SourceJobID != stub.Postings[0].SourceJobID {
				t.Fatal("changed inline identity")
			}
		}
	}
}

func TestMixedCardFailure(t *testing.T) {
	list := vacancy("Data Engineer", 7) + `<section><h2>Backend Developer</h2><p>Posted on: 14 March 2020</p><p>Requirements: Go and SQL</p><button>Apply now</button></section>`
	r := parse(t, "page", list, map[string]string{"https://jobs.lilac.example/openings/detail?id=7": fullRole("Network Engineer")})
	if !r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Backend Developer" || r.Postings[0].PostedAt == nil || r.Postings[0].PostedAt.Year() != 2020 {
		t.Fatal(r)
	}
}

func TestCardProgress(t *testing.T) {
	var list strings.Builder
	for i := 0; i < 42; i++ {
		list.WriteString(vacancy(fmt.Sprintf("Software Engineer %d", i), i))
	}
	list.WriteString("<button>Apply now</button>")
	known := map[string]string{}
	s := Source{Known: func(p *platform.Posting) bool {
		return known[p.SourceJobID] != "" && known[p.SourceJobID] == p.ListSignature
	}}
	for pass, want := range []int{40, 2, 0} {
		calls := 0
		r, err := s.read(board("page"), func(u string) ([]byte, error) {
			if u == base {
				return []byte(list.String()), nil
			}
			calls++
			_, id, _ := strings.Cut(u, "?id=")
			return []byte(fullRole("Software Engineer " + id)), nil
		})
		if err != nil || calls != want || r.Truncated != (pass == 0) {
			t.Fatalf("pass %d err=%v calls=%d rows=%d partial=%v", pass, err, calls, len(r.Postings), r.Truncated)
		}
		for _, p := range r.Postings {
			known[p.SourceJobID] = p.ListSignature
		}
	}
	if len(known) != 42 {
		t.Fatal(len(known))
	}
}

func TestJobDateBoundaries(t *testing.T) {
	for _, bad := range []string{"updatedAt", "startDate", "modified", "date", "created_at"} {
		r := parse(t, "json", fmt.Sprintf(`[{"title":"Data Engineer","description":"Requirements: Go and SQL. Apply now","%s":"2025-04-02"}]`, bad), nil)
		if r.Postings[0].PostedAt != nil {
			t.Error(bad)
		}
	}
	for _, body := range []string{`<p>Posted: 03/04/2024</p>`, `<p>Apply by <time datetime="2024-04-03"></time></p>`, `<p>Posted on 2024-02-01</p><p>Posted on 2024-03-01</p>`} {
		r := parse(t, "page", "<h2>Data Engineer</h2>"+body+"<p>"+proof+"</p>", nil)
		if r.Postings[0].PostedAt != nil {
			t.Error(body)
		}
	}
}
