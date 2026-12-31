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
			if e != nil || json.Unmarshal([]byte(form.Get("careerSiteUrlParams")), &params) != nil || (mode != "changed" && params.Page != calls) || params.Page < 0 || params.Page >= 144 || params.Pagesize != 50 || params.Token != "Garden" || params.Search != "*:*" || params.Source != "CAREERSITE" || form.Get("lang") != "en" {
				t.Fatal("form")
			}
			calls++
			if mode == "xml" {
				return []byte("<jobs/>"), nil
			}
			total := 1438
			if mode == "changed" && calls >= 3 {
				total++
			}
			if calls == 3 && mode == "refused" {
				return nil, refused
			}
			var jobs []string
			for i := params.Page * 10; i < min(1438, params.Page*10+10); i++ {
				jobs = append(jobs, fmt.Sprintf(`{"jobSeq":%d,"jobTitle":"Developer","jobLocation":"IND","jobReqExp":"0 - 0 Years","jobMinExp":"0","jobMaxExp":"0"}`, i+1))
			}
			return []byte(fmt.Sprintf(`{"totalJobCount":%d,"jobVoList":[%s]}`, total, strings.Join(jobs, ","))), nil
		}, 50)
		if mode != "complete" {
			switch mode {
			case "changed":
				if err != nil || !r.Truncated {
					t.Fatalf("%s: err=%v truncated=%v", mode, err, r.Truncated)
				}
			case "refused":
				if !errors.Is(err, refused) || calls != 3 {
					t.Fatalf("%s: err=%v calls=%d", mode, err, calls)
				}
			default:
				if err == nil {
					t.Fatalf("%s: expected error", mode)
				}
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

func TestSmallDetails(t *testing.T) {
	const ld = `<script type="application/ld+json">{"@type":"JobPosting","title":"Developer","description":"<p>Design APIs</p>","datePosted":"2026-12-01","url":"https://outside.test/apply"}</script>`
	for _, tc := range []struct{ kind, host, site, path, job, body, detail string }{
		{"kula", "careers.kula.ai", "fern", "/fern", "/fern/45-dev", `<div><span><span>Tech</span><div><p>Developer</p></div><div><p>Pune, India</p><p>Full time • Remote</p></div><a href="/fern/45-dev"><span>Apply Now</span></a></span></div>`, ld},
		{"breezy", "fern.breezy.hr", "", "/json", "/p/abc-dev", `[{"id":"abc","name":"Developer","url":"https://fern.breezy.hr/p/abc-dev","locations":[{"city":"Boston","country":{"id":"US"}},{"city":"Pune","country":{"id":"IN"}}]}]`, ld},
		{"bamboohr", "fern.bamboohr.com", "", "/careers/list", "/careers/5/detail", `{"meta":{"totalCount":1},"result":[{"id":5,"jobOpeningName":"Developer","location":{},"atsLocation":{}}]}`, `{"result":{"jobOpening":{"description":"Design APIs","datePosted":"2026-12-01","location":{"city":"Pune"}}}}`},
	} {
		b := platform.Board{Token: tc.host, Site: tc.site}
		calls := 0
		read := func(u string, _ []byte) ([]byte, error) {
			calls++
			if calls == 1 && u == "https://"+tc.host+tc.path {
				return []byte(tc.body), nil
			}
			if calls == 2 && u == "https://"+tc.host+tc.job {
				return []byte(tc.detail), nil
			}
			t.Fatalf("%s unexpected request", tc.kind)
			return nil, errInvalid
		}
		r, err := list(tc.kind, b, read)
		if err != nil || r.Truncated || len(r.Postings) != 1 || calls != 1 {
			t.Fatal(tc.kind, err)
		}
		p := r.Postings[0]
		sig := p.ListSignature
		if !p.NeedsDetail || sig == "" {
			t.Fatal("missing list signature")
		}
		if err := detail(tc.kind, b, &p, read); err != nil || p.NeedsDetail || sig != p.ListSignature || p.PostedAt == nil || !strings.Contains(p.DescriptionPlain, "Design APIs") || !strings.HasPrefix(p.ApplyURL, "https://"+tc.host+"/") || len(p.Locations) == 0 {
			t.Fatal(tc.kind, err)
		}
		if tc.kind == "breezy" && (len(p.Locations) != 2 || p.Locations[1].Country != "IN") {
			t.Fatal("lost second location")
		}
	}
}

func TestSmallIncomplete(t *testing.T) {
	for _, tc := range []struct{ kind, host, site, body string }{
		{"kula", "careers.kula.ai", "fern", `<html><body><div><p>Developer</p><p>Pune</p><a href="/fern/45-dev">Apply Now</a></div>`},
		{"kula", "careers.kula.ai", "fern", `<div><p>Developer</p><p>Pune</p><a href="/fern/45-dev">Apply Now</a></div><button>Load more</button>`},
		{"kula", "careers.kula.ai", "fern", `<a href="/api/45">Apply Now</a>`},
		{"bamboohr", "fern.bamboohr.com", "", `{"meta":{"totalCount":2},"result":[]}`},
		{"breezy", "fern.breezy.hr", "", `[{"id":"abc","name":"Developer","url":"https://tree.breezy.hr/p/abc-dev"}]`},
	} {
		r, err := list(tc.kind, platform.Board{Token: tc.host, Site: tc.site}, func(_ string, _ []byte) ([]byte, error) { return []byte(tc.body), nil })
		if err == nil && !r.Truncated {
			t.Fatalf("accepted incomplete %s", tc.kind)
		}
	}
}

func TestRepostedBreezy(t *testing.T) {
	b := platform.Board{Token: "larkpond.breezy.hr"}
	read := func(u string, _ []byte) ([]byte, error) {
		if strings.HasSuffix(u, "/json") {
			return []byte(`[{"id":"abc","name":"Developer","url":"https://larkpond.breezy.hr/p/abc-dev","published_date":"2026-12-12"}]`), nil
		}
		return []byte(`<script type="application/ld+json">{"@type":"JobPosting","title":"Developer","description":"Design APIs","datePosted":"2026-09-10"}</script>`), nil
	}
	r, err := list(platform.Breezy, b, read)
	if err != nil || len(r.Postings) != 1 {
		t.Fatal(err, r)
	}
	p := r.Postings[0]
	if err := detail(platform.Breezy, b, &p, read); err != nil || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-09-10" || !strings.Contains(p.DateEvidence, "reposted") {
		t.Fatal(err, p)
	}
}

func TestRippleRepost(t *testing.T) {
	p := platform.Posting{SourceJobID: "900"}
	for _, day := range []string{"06-Aug-2015", "09-Apr-2026"} {
		j := rippleJob{JobSeq: "900", JobPostingDate: day}
		j.fields(&p)
	}
	if p.PostedAt == nil || p.PostedAt.Year() != 2015 || !strings.Contains(p.DateEvidence, "reposted") {
		t.Fatal(p)
	}
}

func TestBreezyBlockBoundaries(t *testing.T) {
	b := platform.Board{Token: "fern.breezy.hr"}
	read := func(u string, _ []byte) ([]byte, error) {
		if strings.HasSuffix(u, "/json") {
			return []byte(`[{"id":"abc","name":"Builder","url":"https://fern.breezy.hr/p/abc-dev"}]`), nil
		}
		return []byte(`<script type="application/ld+json">{"@type":"JobPosting","title":"Builder","description":"<table><tr><th>Level</th><td>Senior</td><td>Pune</td></tr></table><header>Tools</header>Dev<b>Ops</b> CloudWatch GitHub"}</script>`), nil
	}
	r, err := list(platform.Breezy, b, read)
	if err != nil || len(r.Postings) != 1 {
		t.Fatal(err, r)
	}
	p := r.Postings[0]
	if err := detail(platform.Breezy, b, &p, read); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(strings.Fields(p.DescriptionPlain), " "); got != "Level Senior Pune Tools DevOps CloudWatch GitHub" {
		t.Fatalf("joined blocks: %q", got)
	}
}
