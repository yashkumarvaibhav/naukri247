package enterprise

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestOracleCountry(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		total, cap, calls, want int
	}{
		{"three pages", 401, 0, 4, 2},
		{"foreign only", 1, 0, 2, 0},
		{"empty", 0, 0, 1, 0},
		{"oversize", 5001, 0, 1, -1},
		{"capped", 401, 1, 2, -1},
		{"changed", 201, 0, 3, -1},
		{"changed after discovery", 2, 0, 2, -1},
		{"failed", 201, 0, 3, -1},
		{"duplicate foreign", 201, 0, 5, -1},
		{"repaired", 201, 0, 4, 1},
		{"missing country", 1, 0, 2, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_1", PageCap: tc.cap}
			calls := 0
			res, err := list(platform.Oracle, b, func(u string, _ []byte) ([]byte, error) {
				calls++
				if calls == 1 {
					return fmt.Appendf(nil, `{"items":[{"locationsFacet":[{"Name":"Germany","Id":7}],"TotalJobsCount":%d}]}`, tc.total), nil
				}
				if calls > tc.calls || !strings.Contains(u, "requisitionList.secondaryLocations") || !strings.Contains(u, "siteNumber=CX_1,limit=200,sortBy=POSTING_DATES_DESC") || strings.Contains(u, "selectedLocationsFacet") {
					t.Fatal(u)
				}
				offset := 0
				if _, s, ok := strings.Cut(u, ",offset="); ok {
					if _, err := fmt.Sscan(s, &offset); err != nil {
						t.Fatal(err)
					}
				}
				total := tc.total
				if tc.name == "changed after discovery" || tc.name == "changed" && offset == 200 {
					total--
				}
				if tc.name == "failed" && offset == 200 {
					return nil, errMissingPage
				}
				var rows []string
				for i := offset; i < min(offset+200, total); i++ {
					id := i
					if i == 200 && (tc.name == "duplicate foreign" || tc.name == "repaired" && calls == 3) {
						id = 0
					}
					country, secondary := "DE", "[]"
					if id == 1 {
						secondary = `[{"Name":"Pune","CountryCode":"IN"}]`
					}
					if id == 400 {
						country = "IN"
					}
					if tc.name == "missing country" {
						country = ""
					}
					rows = append(rows, fmt.Sprintf(`{"Id":%d,"Title":"Developer","PrimaryLocationCountry":%q,"secondaryLocations":%s}`, id, country, secondary))
				}
				return fmt.Appendf(nil, `{"items":[{"TotalJobsCount":%d,"Offset":%d,"requisitionList":[%s]}]}`, total, offset, strings.Join(rows, ",")), nil
			})
			if calls != tc.calls {
				t.Fatalf("calls=%d want %d err=%v", calls, tc.calls, err)
			}
			if tc.want < 0 {
				if err == nil && !res.Truncated || res.ListedTotal != nil {
					t.Fatalf("unsafe result %+v err=%v", res, err)
				}
				for _, p := range res.Postings {
					if p.SourceJobID != "1" {
						t.Fatal(p)
					}
				}
				return
			}
			if err != nil || res.Truncated || res.ListedTotal == nil || *res.ListedTotal != tc.want || len(res.Postings) != tc.want {
				t.Fatal(res, err)
			}
			if tc.want == 2 {
				p := res.Postings[0]
				if p.SourceJobID != "1" || len(p.Locations) != 2 || p.Locations[0].Country != "DE" || p.Locations[1].Country != "IN" || res.Postings[1].SourceJobID != "400" {
					t.Fatal(res)
				}
			}
		})
	}
}

func TestOracleUnknownFacet(t *testing.T) {
	for _, item := range []string{`{"TotalJobsCount":0}`, `{"TotalJobsCount":0,"locationsFacet":null}`, `{"locationsFacet":[]}`} {
		_, err := oracle(platform.Board{}, func(string, []byte) ([]byte, error) { return []byte(`{"items":[` + item + `]}`), nil })
		if err == nil {
			t.Fatal(item)
		}
	}
}
