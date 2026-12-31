package careerpage

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func textList(t *testing.T, list string, replies map[string]string) []platform.Posting {
	t.Helper()
	b := platform.Board{Site: "json", Token: "https://lilac.example/api/jobs", Tenant: "https://lilac.example/careers"}
	r, err := Read(b, func(u string) ([]byte, error) {
		if u == b.Token {
			return []byte(list), nil
		}
		if v, ok := replies[u]; ok {
			return []byte(v), nil
		}
		t.Errorf("unexpected detail %s", u)
		return nil, fmt.Errorf("missing detail")
	})
	if err != nil {
		t.Fatal(err)
	}
	return r.Postings
}

func TestJSONMissingBody(t *testing.T) {
	prose := strings.Repeat("Requirements: build and maintain the test pipeline with Go and SQL. ", 6)
	shared := strings.Repeat("Our teams build products with years of experience in cloud services. ", 6)
	var records []string
	for i, extra := range []string{
		`"description":{"message":"<b>Build widgets</b>"}`,
		`"unusualSection":"` + prose + `"`,
		`"description":{"a":"` + prose + `","b":"` + prose + `Other"}`,
		`"applicationSettings":{"message":"` + strings.Repeat(prose, 6) + `"}`,
		`"description":"Keep this","notes":"` + prose + `"`,
	} {
		records = append(records, fmt.Sprintf(`{"id":"%d","title":"Software Engineer","location":"Pune","department":"Engineering","intro":%q,%s}`, i+1, shared, extra))
	}
	got := textList(t, "["+strings.Join(records, ",")+"]", nil)
	if len(got) != 5 {
		t.Fatal(len(got))
	}
	for i, want := range []string{"Build widgets", strings.TrimSpace(prose), "", "", "Keep this"} {
		if got[i].DescriptionPlain != want {
			t.Errorf("row %d got %d bytes want %d", i, len(got[i].DescriptionPlain), len(want))
		}
	}
}

func TestJSONLinkedText(t *testing.T) {
	const link = "https://jobs.smartrecruiters.com/Lilac/100001-engineer"
	const api = "https://api.smartrecruiters.com/v1/companies/Lilac/postings/100001"
	list := `[{"id":"local","title":"Software Engineer","location":"Pune","applyUrl":"` + link + `"}]`
	for _, tc := range []struct{ id, body, want string }{{"100001", "Build widgets", "Build widgets"}, {"100002", "Wrong job", ""}, {"100001", "", ""}} {
		reply := fmt.Sprintf(`{"id":%q,"releasedDate":"2024-01-01","applyUrl":"https://other.example/","jobAd":{"sections":{"companyDescription":{"text":"Company"},"jobDescription":{"text":%q}}}}`, tc.id, tc.body)
		p := textList(t, list, map[string]string{api: reply})[0]
		if p.DescriptionPlain != tc.want || p.ApplyURL != link || p.SourceJobID != "local" || p.PostedAt != nil {
			t.Errorf("linked job %+v", p)
		}
	}
}

func TestJSONDetailProof(t *testing.T) {
	const list = `[{"id":"1","slug":"first","title":"Software Engineer","location":"Pune","department":"IT"},{"id":"2","slug":"second","title":"Software Engineer","location":"Delhi","department":"IT"}]`
	const reply = `{"title":"Software Engineer","location":"Delhi","description":"Build widgets"}`
	const base = "https://lilac.example/api/jobs/"
	got := textList(t, list, map[string]string{base + "first": reply, base + "second": reply})
	if len(got) != 2 || got[0].DescriptionPlain != "" || got[1].DescriptionPlain != "Build widgets" {
		t.Errorf("city mismatch %+v", got)
	}
}
