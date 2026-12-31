package careerpage

import (
	"testing"
	"time"
)

func TestEmployerRowClocks(t *testing.T) {
	for _, tc := range []struct{ name, address, published, updated, explicit, want string }{
		{"launch", "/jobs/42", "2024-03-01T01:02:00Z", "2024-03-01T01:01:59Z", "", "2024-03-01"},
		{"edit", "/jobs/42", "2024-03-20T01:02:00Z", "2024-03-20T01:01:59Z", "", ""},
		{"unbound", "", "2024-03-01T01:02:00Z", "2024-03-01T01:01:59Z", "", ""},
		{"later edit", "/jobs/42", "2024-03-02T01:02:00Z", "2024-03-20T01:01:59Z", "", "2024-03-02"},
		{"explicit day", "/jobs/42", "2024-03-20T01:02:00Z", "2024-03-20T01:01:59Z", "2024-03-03", "2024-03-03"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, ok := row(map[string]any{"title": "Cloud Engineer", "url": tc.address, "location": "Pune", "description": "Build cloud tools.", "createdAt": "2024-03-01T01:00:00Z", "publishedAt": tc.published, "updatedAt": tc.updated, "datePosted": tc.explicit, "closingDate": "2024-03-31"}, base, false)
			if !ok {
				t.Fatal("job dropped")
			}
			f := p.ResolveDate(time.Now())
			if f == nil && tc.want == "" {
				return
			}
			if f == nil || f.Kind != "posted" || f.Date != tc.want || f.Creation {
				t.Errorf("got %+v want %q", f, tc.want)
			}
		})
	}
}
