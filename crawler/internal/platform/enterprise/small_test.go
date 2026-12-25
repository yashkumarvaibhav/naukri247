package enterprise

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var rippleBoard = platform.Board{Token: "fern.ripplehire.com", Site: "Garden"}

func TestRipplePages(t *testing.T) {
	for _, mode := range []string{"complete", "changed", "refused", "xml"} {
		calls := 0
		refused := errors.New("refused")
		r, err := rippleList(rippleBoard, func(_ string, body []byte) ([]byte, error) {
			form, e := url.ParseQuery(string(body))
			var params struct {
				Page, Pagesize        int
				Token, Search, Source string
			}
			if e != nil || json.Unmarshal([]byte(form.Get("careerSiteUrlParams")), &params) != nil || params.Page != calls || params.Pagesize != 50 || params.Token != "Garden" || params.Search != "*:*" || params.Source != "CAREERSITE" || form.Get("lang") != "en" {
				t.Fatal("form")
			}
			calls++
			if mode == "xml" {
				return []byte("<jobs/>"), nil
			}
			total := 1438
			if calls == 3 {
				if mode == "changed" {
					total++
				}
				if mode == "refused" {
					return nil, refused
				}
			}
			var jobs []string
			for i := params.Page * 10; i < min(total, params.Page*10+10); i++ {
				jobs = append(jobs, fmt.Sprintf(`{"jobSeq":%d,"jobTitle":"Developer","jobLocation":"IND","jobReqExp":"0 - 0 Years","jobMinExp":"0","jobMaxExp":"0"}`, i+1))
			}
			return []byte(fmt.Sprintf(`{"totalJobCount":%d,"jobVoList":[%s]}`, total, strings.Join(jobs, ","))), nil
		}, 50)
		if mode != "complete" {
			if err == nil || mode == "refused" && (!errors.Is(err, refused) || calls != 3) {
				t.Fatal(mode, err)
			}
			continue
		}
		if err != nil || r.Truncated || len(r.Postings) != 1438 || calls != 144 {
			t.Fatal(calls, err)
		}
		p, q := r.Postings[0], r.Postings[1]
		if !p.SharedApply || !q.SharedApply || p.ApplyURL == q.ApplyURL || p.SourceJobID == q.SourceJobID || p.Locations[0].Country != "IN" || p.Experience != "" {
			t.Fatal("identity or fields")
		}
		err = detail("ripplehire", rippleBoard, &p, func(_ string, _ []byte) ([]byte, error) {
			return []byte(`{"company":{"password":"never-emit"},"jobVO":{"jobSeq":"1","jobTitle":"Developer","jobDesc":"Build apps","jobSkills":"Go","jobPostingDate":"14-Dec-2026","jobCode":"ABC"}}`), nil
		})
		data, _ := json.Marshal(p)
		if err != nil || strings.Contains(string(data), "never-emit") || p.RequisitionID != "ABC" || p.PostedAt == nil || !strings.Contains(p.DescriptionPlain, "Go") || p.NeedsDetail {
			t.Fatal("detail")
		}
	}
}

func TestSmallLists(t *testing.T) {
	for _, tc := range []struct {
		kind, host, site, body string
		n                      int
	}{
		{"bamboohr", "fern.bamboohr.com", "", `{"result":[]}`, 0},
		{"bamboohr", "fern.bamboohr.com", "", `{"result":[{"id":"4","jobOpeningName":"Developer","atsLocation":{"city":"Pune"}}]}`, 1},
		{"breezy", "fern.breezy.hr", "", `[{"id":"abc","name":"Developer","url":"https://fern.breezy.hr/p/abc-dev","locations":[{"city":"Boston","country":{"id":"US"}},{"city":"Pune","country":{"id":"IN"}}]}]`, 2},
		{"kula", "careers.kula.ai", "fern", `<div><p>Developer</p><p>Tech • Pune, India • Full time</p><a href="/fern/12-dev">Apply Now</a></div>`, 1},
	} {
		b := platform.Board{Token: tc.host, Site: tc.site}
		r, e := list(tc.kind, b, func(_ string, _ []byte) ([]byte, error) { return []byte(tc.body), nil })
		if e != nil || r.Truncated || len(r.Postings) != min(1, tc.n) || tc.n > 0 && len(r.Postings[0].Locations) != tc.n {
			t.Fatal(tc.kind, e, len(r.Postings))
		}
		b.Token = "evil." + b.Token
		if b.Valid(tc.kind) {
			t.Fatal("nested host")
		}
	}
}
