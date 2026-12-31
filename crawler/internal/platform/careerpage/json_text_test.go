package careerpage

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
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
		`"description":"Keep this","notes":"` + prose + `Additional notes"`,
	} {
		records = append(records, fmt.Sprintf(`{"id":"sample.%d","title":"Software Engineer","location":"Pune","department":"Engineering","intro":%q,%s}`, i+1, shared, extra))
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

func TestJSONDetailProof(t *testing.T) {
	const list = `[{"id":"1","slug":"first","title":"Software Engineer","location":"Pune","department":"IT"},{"id":"2","slug":"second","title":"Software Engineer","location":"Delhi","department":"IT"}]`
	const reply = `{"title":"Software Engineer","location":"Delhi","description":"Build widgets"}`
	const base = "https://lilac.example/api/jobs/"
	got := textList(t, list, map[string]string{base + "first": reply, base + "second": reply})
	if len(got) != 2 || got[0].DescriptionPlain != "" || got[1].DescriptionPlain != "Build widgets" {
		t.Errorf("city mismatch %+v", got)
	}
}

func TestJSONCodePage(t *testing.T) {
	const list = `[{"code":"A-123","title":"Software Engineer","location":"Pune","department":"IT"}]`
	for _, city := range []string{"Pune", "Delhi"} {
		page := "<main><h4>Software Engineer</h4><div><p>" + city + "</p></div><div><h6>Responsibilities</h6><div>Build widgets and maintain APIs.</div></div><form>Do not copy</form></main>"
		got := textList(t, list, map[string]string{"https://lilac.example/apply/A-123": page})[0]
		if strings.Contains(got.DescriptionPlain, "Build widgets") != (city == "Pune") || strings.Contains(got.DescriptionPlain, "Do not copy") {
			t.Errorf("%s: %q", city, got.DescriptionPlain)
		}
	}
}

func TestJSONGroupedUUID(t *testing.T) {
	const id = "1234567890abcdef1234567890abcdef"
	b := platform.Board{Site: "json", Token: "https://lilac.example/api/v1/careers/lilac/groupByDepartment", Tenant: "https://lilac.example/lilac/careers"}
	r, err := Read(b, func(u string) ([]byte, error) {
		if u == b.Token {
			return []byte(`[{"jobs":[{"uuid":"` + id + `","title":"Software Engineer","location":"Pune","department":"IT"}]}]`), nil
		}
		if u != "https://lilac.example/api/v1/getJob/lilac/"+id {
			t.Errorf("bad link %s", u)
		}
		return []byte(`{"job":{"uuid":"` + id + `","jobId":"other namespace","description":"Build widgets"}}`), nil
	})
	if err != nil || len(r.Postings) != 1 || r.Postings[0].DescriptionPlain != "Build widgets" {
		t.Fatalf("grouped: %+v %v", r, err)
	}
}

func TestJSONBudgetAndEmptyCache(t *testing.T) {
	b := platform.Board{Token: "https://lilac.example/api/jobs", Tenant: "https://lilac.example/careers", Site: "json"}
	var records []string
	for n := range 109 {
		records = append(records, fmt.Sprintf(`{"id":"%d","title":"Software Engineer","location":"Pune","department":"Engineering"}`, n+1))
	}
	known := map[string]bool{}
	for pass, want := range []int{40, 40, 29, 0} {
		calls := 0
		s := Source{Known: func(p *platform.Posting) bool { return known[p.ListSignature] }, EmptyText: func(sig string) { known[sig] = true }}
		r, err := s.read(b, func(u string) ([]byte, error) {
			if u == b.Token {
				return []byte("[" + strings.Join(records, ",") + "]"), nil
			}
			calls++
			id := strings.TrimPrefix(u, b.Token+"/")
			return []byte(fmt.Sprintf(`{"id":%q,"description":""}`, id)), nil
		})
		if err != nil || calls != want || len(r.Postings) != 109 || r.Truncated {
			t.Fatalf("pass %d: calls %d, rows %d, err %v", pass, calls, len(r.Postings), err)
		}
	}
}

func TestJSONNoCrossJobProof(t *testing.T) {
	const list = `[{"id":"1","slug":"first","title":"Software Engineer","location":"Pune","department":"IT"}]`
	for _, reply := range []string{
		`{"id":"2","title":"Software Engineer","location":"Pune","description":"Wrong job"}`,
		`{"id":"2","id":"1","description":"Wrong job"}`,
		`{"id":"1","description":{"one":"Other","two":"Another"}}`,
		`<h2>Software Engineer</h2><p>Pune</p><h2>Data Engineer</h2><h3>Requirements</h3><p>Build widgets</p>`,
		`<h2>Software Engineer</h2><p>Pune</p><h2>Software Engineer</h2><p>Delhi</p><h3>Requirements</h3><p>Build widgets</p>`,
	} {
		if p := textList(t, list, map[string]string{"https://lilac.example/api/jobs/first": reply})[0]; p.DescriptionPlain != "" {
			t.Errorf("copied %q", p.DescriptionPlain)
		}
	}
}

func TestJSONRoleBoundaries(t *testing.T) {
	const list = `[{"id":"1","title":"Software Engineer","location":"Pune","department":"IT","slug":"engineer"}]`
	const target = "https://lilac.example/api/jobs/engineer"
	for _, bad := range []string{
		`{"slug":"engineer","title":"Software Engineer","location":"Delhi","description":"Other office"}`,
		`{"slug":"engineer","description":"No job identifier"}`,
		`{"id":"1","jobs":[{"id":"2"}],"description":"List introduction"}`,
		`{"id":"1","description":{"url":"https://example.org","label":"Link"}}`,
		`{"id":"1","description":{"message":"https://example.org"}}`,
		`{"id":"1","description":{"message":"About our company","text":"Something else"}}`,
	} {
		if p := textList(t, list, map[string]string{target: bad})[0]; p.DescriptionPlain != "" {
			t.Errorf("bad proof %s", bad)
		}
	}
}
func TestJSONRepeatedDetail(t *testing.T) {
	const list = `[{"id":"1","title":"Software Engineer","location":"Pune","department":"IT"},{"id":"2","title":"Cloud Architect","location":"Delhi","department":"IT"}]`
	const base = "https://lilac.example/api/jobs/"
	got := textList(t, list, map[string]string{base + "1": `{"id":"1","description":"Our team has great experience."}`, base + "2": `{"id":"2","description":"Our team has great experience."}`})
	for _, p := range got {
		if p.DescriptionPlain != "" {
			t.Fatal("accepted generic detail")
		}
	}
}

func TestJSONJobObject(t *testing.T) {
	const body = `{"experience":"5+ Years","excerpt":null,"content":"<p>Build and test widgets.</p>"}`
	for _, tc := range []struct{ extra, want string }{
		{`"career":` + body, "Build and test widgets."},
		{`"positionDetails":{"job_description":"Build widgets."}`, "Build widgets."},
		{`"career":` + body + `,"vacancy":` + body, ""},
		{`"employer":` + body + `,"company":` + body + `,"department":` + body, ""},
		{`"page":` + body + `,"form":` + body + `,"applicationSettings":` + body, ""},
		{`"job":{"title":"Accountant","id":"2","content":"Other job"}`, ""},
	} {
		list := `[{"id":"local.1","title":"Software Engineer","location":"Pune","employmentType":"Full-time","description":"",` + tc.extra + `}]`
		p := textList(t, list, nil)[0]
		if p.DescriptionPlain != tc.want || p.SourceJobID != "local.1" || p.Experience != "" {
			t.Errorf("extra=%s got %q id=%s experience=%s", tc.extra, p.DescriptionPlain, p.SourceJobID, p.Experience)
		}
	}
}

func TestJSONRefusedHostStops(t *testing.T) {
	b := platform.Board{Token: "https://lilac.example/feed", Tenant: "https://lilac.example/careers", Site: "json"}
	for _, host := range []string{"other.example", "lilac.example"} {
		var records []string
		for i := range 100 {
			records = append(records, fmt.Sprintf(`{"id":"%d","title":"Software Engineer","location":"Pune","applyUrl":"https://%s/jobs/%d"}`, i+1, host, i+1))
		}
		calls := 0
		r, err := (Source{}).read(b, func(raw string) ([]byte, error) {
			if raw == b.Token {
				return []byte("[" + strings.Join(records, ",") + "]"), nil
			}
			calls++
			return nil, httpclient.ErrRobotsDisallowed
		})
		want := 0
		if host == "lilac.example" {
			want = 1
		}
		if err != nil || len(r.Postings) != 100 || calls != want || r.Truncated {
			t.Fatalf("host %s calls %d rows %d err %v", host, calls, len(r.Postings), err)
		}
	}
}
