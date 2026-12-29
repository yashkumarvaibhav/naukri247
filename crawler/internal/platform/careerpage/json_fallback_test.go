package careerpage

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestJSONFallbackLanding(t *testing.T) {
	const id = "65bb14c68bf2a1c947b0d304"
	const clock = "2024-02-01T00:00:00.123456Z"
	const job = `{"_id":"` + id + `","title":"Backend Engineer","location":"Pune","description":"Build our platform.","publishedAt":"` + clock + `"}`
	b := board("json")
	check := func(raw, key string, want bool) {
		t.Helper()
		review := JSONReview{Selected: map[string]bool{key: true}, CheckLanding: true}
		list, err := (Source{JSONReview: &review}).read(b, func(url string) ([]byte, error) {
			if url != b.Token {
				t.Fatal("unexpected detail")
			}
			return []byte(`{"hasMore":true,"publishedAt":"` + clock + `","jobs":[` + raw + `]}`), nil
		})
		if err != nil || !list.Truncated || len(list.Postings) == 0 {
			fmt.Printf("::error title=%s::Unusable test row %s\n", t.Name(), raw)
			t.Fatal("unusable test row", raw, err)
		}
		p := list.Postings[0]
		if p.RequisitionID != "" || review.FallbackLanding(p, b.Token, b.Tenant) != want ||
			review.FallbackLanding(p, b.Token+"/other", b.Tenant) || review.FallbackLanding(p, b.Token, b.Tenant+"/other") {
			fmt.Printf("::error title=%s::Unexpected landing decision for %s\n", t.Name(), raw)
			t.Fatal("fallback proof", raw, p)
		}
	}
	check(job, id, true)
	check(strings.Replace(job, "publishedAt", "created_at", 1), id, true)
	check(strings.Replace(job, `"`+clock+`"`, "1706745600123", 1), id, true)
	for _, key := range []string{"backend-engineer", "73421", "REQ-73421", strings.Repeat("0", 24), strings.Repeat("ab12", 16), strings.Repeat("af", 12), " " + id} {
		check(strings.Replace(job, id, key, 1), strings.TrimSpace(key), false)
	}
	check(strings.Replace(job, `"_id":"`+id+`",`, "", 1), id, false)
	for _, name := range append([]string{"requisition_id", "applyEmail", "updatedAt", "date", "createdOn", "startDate", "modifiedAt", "posted_on", "jobId"}, addressFields...) {
		for _, v := range []string{`null`, `""`, `"  "`, `false`, `[]`, `{"value":"bad"}`, `"https://lilac.example/careers"`} {
			check(`{"`+name+`":`+v+`,`+job[1:], id, false)
		}
	}
	for _, extra := range []string{
		`"attributes":{"link":null}`, `"fields":{"requisitionId":""}`, `"node":{"id":"` + id + `"}`,
		`"id":"` + id + `"`, `"_id":"bad"`, `"postingId":"another"`, `"jobId":"` + id + `"`,
		`"published_at":"` + clock + `"`, `"publishedAt":null`, `"created_at":"` + clock + `"`,
		`"location":"Mumbai"`, `"jobLocation":"Mumbai"`, `"jobTitle":"Backend Engineer"`,
	} {
		check("{"+extra+","+job[1:], id, false)
	}
	for _, raw := range []string{"2024-02-01", "2024-02-01T00:00:00", "2024-02-01T00:00:00.1234560001Z", "2024-02-01T00:00:00+24:00", "2024-02-01T00:00:00-00:00", "Yesterday", " " + clock} {
		check(strings.Replace(job, clock, raw, 1), id, false)
	}
	for _, pair := range [][2]string{
		{"publishedAt", " publishedAt"}, {"publishedAt", "updatedAt"}, {"publishedAt", "date"}, {`,"publishedAt":"` + clock + `"`, ""},
		{`"` + clock + `"`, `{"value":"` + clock + `"}`}, {`"` + id + `"`, `{"value":"` + id + `"}`},
		{"Build our platform.", "Posted: 2024-02-01"}, {"Build our platform.", " "},
		{`"location":"Pune",`, ""}, {"Pune", " "}, {"Backend Engineer", "Backend Engineer " + id},
	} {
		check(strings.Replace(job, pair[0], pair[1], 1), id, false)
	}
	for _, duplicate := range []string{job, `{"_id":"` + id + `","active":false}`, `{"id":"other","jobId":"` + id + `"}`, `{"_id":"` + id + `","fields":{"id":"other"}}`} {
		check(job+","+duplicate, id, false)
	}
}
