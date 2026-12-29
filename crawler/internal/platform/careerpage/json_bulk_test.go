package careerpage

import (
	"fmt"
	"strings"
	"testing"
)

func TestJSONBulkCreation(t *testing.T) {
	const id = "bee722e1-b792-4132-a42a-66a7743215ab"
	const stamp = "2024-02-02T00:00:00.123456+05:30"
	const job = `{"id":"` + id + `","title":"Backend Engineer","department":"Engineering","location":"Pune","description":"Build services.","requirements":"Python","jobType":"Full-time","slug":"backend-engineer","benefits":"Health insurance","salaryRange":"INR 12-16 lakh","status":"ACTIVE","isActive":true,"closingDate":null,"deletedAt":null,"createdById":null,"createdAt":"` + stamp + `"}`
	b := board("json")
	check := func(raw, key string, want bool) {
		t.Helper()
		review := JSONReview{Selected: map[string]bool{key: true}, CheckLanding: true}
		list, err := (Source{JSONReview: &review}).read(b, func(string) ([]byte, error) {
			return []byte(`{"hasMore":true,"jobs":[` + raw + `]}`), nil
		})
		if err != nil || len(list.Postings) == 0 {
			if want {
				t.Fatal(err, raw)
			}
			return
		}
		p := list.Postings[0]
		if review.BulkCreation(p, b.Token, b.Tenant) != want || review.BulkCreation(p, b.Token+"/other", b.Tenant) ||
			review.BulkCreation(p, b.Token, b.Tenant+"/other") || review.FallbackLanding(p, b.Token, b.Tenant) {
			fmt.Printf("::error title=%s::Unexpected bulk decision for %s\n", t.Name(), raw)
			t.Fatal(raw)
		}
	}
	add := func(extra string) string { return "{" + extra + "," + job[1:] }
	check(job, id, true)
	check(add(`"updatedAt":"`+stamp+`"`), id, true)
	for _, key := range []string{"backend-engineer", "1234", "65bb14c68bf2a1c947b0d304", strings.Repeat("a1", 32),
		"00000000-0000-4000-8000-000000000000", "11111111-1111-4111-8111-111111111111",
		strings.Replace(id, "-4132", "-1132", 1), strings.Replace(id, "-a42a", "-742a", 1), strings.ReplaceAll(id, "-", ""), " " + id} {
		check(strings.Replace(job, id, key, 1), strings.TrimSpace(key), false)
	}
	for _, name := range []string{"link", "requisitionId", "applyURL", "applyEmail", "datePosted", "postedOn", "firstPublishedAt", "modifiedAt", "date", "created_at", "updated_at", "jobId", "uuid", "jobTitle", "jobLocation", "_id", "unknown", "attributes", "id", "status", "createdAt", "deletedAt"} {
		check(add(`"`+name+`":null`), id, false)
	}
	for _, extra := range []string{`"id":"` + id + `"`, `"ID":"` + id + `"`, `"publishedAt":"` + stamp + `"`, `"created_at":"` + stamp + `"`,
		`"fields":{"jobId":"` + id + `"}`, `"node":{"url":null}`, `"updatedAt":null`, `"updatedAt":false`, `"updatedAt":""`,
		`"updatedAt":"2024-02-01T18:30:00.123456Z"`, `"updatedAt":"` + stamp + `0"`, `"updatedAt":"2024-02-02T00:00:01Z"`} {
		check(add(extra), id, false)
	}
	for _, raw := range []string{"2024-02-02", "2024-02-02T00:00:00", "2024-02-30T00:00:00Z", "2024-02-02T00:00:00-00:00",
		"2024-02-02T00:00:00+24:00", "2024-02-02T00:00:00.1234560001Z", " " + stamp, "1706812200", "yesterday"} {
		check(strings.Replace(job, stamp, raw, 1), id, false)
	}
	for _, pair := range [][2]string{
		{`"id"`, `"jobId"`}, {`"id"`, `" id "`}, {`"id":"` + id + `",`, ""}, {`"` + id + `"`, `{"value":"` + id + `"}`},
		{"createdAt", "updatedAt"}, {"createdAt", "publishedAt"}, {"createdAt", "created_at"}, {`"` + stamp + `"`, `1706812200`},
		{"ACTIVE", "CLOSED"}, {"true", `"true"`}, {"true", "false"}, {`"deletedAt":null,`, ""}, {`"closingDate":null`, `"closingDate":""`},
		{`"createdById":null`, `"createdById":"other"`}, {"Pune", " "}, {"Build services.", "Posted: 2024-02-02"},
		{"Python", "Updated: 2024-02-02"}, {"Health insurance", " "}, {`"Python"`, `["Python"]`}, {`"INR 12-16 lakh"`, `{}`},
		{"backend-engineer", id}, {"Backend Engineer", "Backend Engineer " + id}, {"backend-engineer", "https://example.test/foo"},
	} {
		check(strings.Replace(job, pair[0], pair[1], 1), id, false)
	}
	for _, duplicate := range []string{job, `{"id":"` + id + `","active":false}`, `{"id":"other","job_id":"` + id + `"}`,
		`{"metadata":{"node":{"postingId":"` + strings.ToUpper(id) + `"}}}`, `{"id":"` + id + `","fields":{"id":"other"}}`} {
		check(job+","+duplicate, id, false)
	}
}
