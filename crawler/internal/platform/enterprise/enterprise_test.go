package enterprise

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestClassic(t *testing.T) {
	body := []byte(`<div aria-label="Page 1 of 22">Results <b>1 – 25</b> of <b>548</b></div><table><tr><td><a href="/job/Engineer/123/">Software Engineer</a><span class="jobLocation">India Street, London, GB</span></td></tr></table>`)
	p, err := classic(body, "https://jobs.fable.test", 0)
	if err != nil || p.total != 548 || len(p.rows) != 1 || p.rows[0].Locations[0].Country != "GB" {
		t.Fatalf("%+v %v", p, err)
	}
}
func TestEnterprisePages(t *testing.T) {
	for _, repair := range []bool{true, false} {
		calls := 0
		result, err := pages(25, 10, func(offset int) (page, error) {
			calls++
			var rows []platform.Posting
			for i := offset; i < min(offset+25, 27); i++ {
				id := i
				if i == 25 && (!repair || calls == 2) {
					id = 24
				}
				rows = append(rows, platform.Posting{SourceJobID: fmt.Sprint(id), Title: "Developer"})
			}
			return page{total: 27, rows: rows}, nil
		})
		if err != nil || result.Truncated == repair || calls < 3 {
			t.Fatalf("%v %+v %v", calls, result, err)
		}
	}
}
func TestOracleFacet(t *testing.T) {
	b := platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_1"}
	for _, country := range []string{"France", "India"} {
		calls := 0
		res, err := list("oracle", b, func(u string, body []byte) ([]byte, error) {
			calls++
			if calls == 1 {
				return []byte(fmt.Sprintf(`{"items":[{"locationsFacet":[{"Name":%q,"Id":42}]}]}`, country)), nil
			}
			if !strings.Contains(u, "selectedLocationsFacet=42") {
				t.Fatal(u)
			}
			return []byte(`{"items":[{"SelectedLocationsFacet":"99","TotalJobsCount":0,"requisitionList":[]}]}`), nil
		})
		if country == "France" && (calls != 1 || err != nil || res.Truncated) {
			t.Fatal(res, err)
		}
		if country == "India" && err == nil && !res.Truncated {
			t.Fatal("lost facet accepted")
		}
	}
}
func TestModernRefusal(t *testing.T) {
	refused := errors.New("refused")
	calls := 0
	_, err := list("successfactors", platform.Board{Token: "jobs.fable.test"}, func(u string, body []byte) ([]byte, error) {
		calls++
		if calls == 1 {
			return []byte("<html></html>"), nil
		}
		if calls == 3 {
			return nil, refused
		}
		var rows []string
		for i := range 10 {
			rows = append(rows, fmt.Sprintf(`{"response":{"id":"%d","urlTitle":"Developer","unifiedStandardTitle":"Developer","jobLocationShort":["Pune, IN"]}}`, i+1))
		}
		return []byte(`{"totalJobs":11,"jobSearchResult":[` + strings.Join(rows, ",") + "]}"), nil
	})
	if calls != 3 || !errors.Is(err, refused) {
		t.Fatal(calls, err)
	}
}
