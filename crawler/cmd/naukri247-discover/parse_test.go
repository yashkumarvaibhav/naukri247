package main

import (
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestCDXLines(t *testing.T) {
	const u = "https://boards.greenhouse.io/acme/jobs/123"
	for _, input := range []string{
		`{"url":"` + u + `","status":"200"}`,
		`io,greenhouse,boards)/acme 20261119000000 {"url":"` + u + `","status":"200"}`,
	} {
		if got := cdxURL(input); got != u {
			t.Errorf("got %q for %q", got, input)
		}
	}
	for _, input := range []string{`<html>`, `{"url":"` + u + `","status":"404"}`, `invalid capture`} {
		if got := cdxURL(input); got != "" {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestBoardIdentity(t *testing.T) {
	tests := map[string]string{
		"https://boards.greenhouse.io/embed/job_board?for=Acme":                  "greenhouse/acme",
		"http://job-boards.greenhouse.io/acme/jobs/1?gh_src=abc":                 "greenhouse/acme",
		"https://jobs.lever.co/Acme/123":                                         "lever/acme",
		"https://jobs.ashbyhq.com/Meraki-Labs/embed":                             "ashby/meraki-labs",
		"https://jobs.smartrecruiters.com/Acme/123-title":                        "smartrecruiters/acme",
		"https://careers.smartrecruiters.com/acme":                               "smartrecruiters/acme",
		"https://apply.workable.com/api/v1/widget/accounts/Acme":                 "workable/acme",
		"https://apply.workable.com/j/123":                                       "",
		"https://acme.keka.com/careers/jobdetails/17":                            "keka/acme",
		"https://app.keka.com/careers/":                                          "",
		"https://acme.zohorecruit.in/jobs/Careers/1002":                          "zohorecruit/acme.zohorecruit.in/careers",
		"https://acme.zohorecruit.in/jobs/Care%2Fers/1002":                       "",
		"https://acme.wd5.myworkdayjobs.com/en-US/External/job/India/Engineer_1": "workday/acme/external",
		"https://acme.wd1.myworkdayjobs.com/External/":                           "workday/acme/external",
		"https://acme.darwinbox.in/jobs/123":                                     "darwinbox/acme",
		"https://naukri.com/jobs/acme":                                           "",
		"https://other.net/?x=https://boards.greenhouse.io/acme":                 "",
		"https://jobs.ashbyhq.com/a%2Fb":                                         "",
		"https://person@jobs.lever.co/acme":                                      "",
		"https://jobs.lever.co.evil.example/acme":                                "",
	}
	for raw, want := range tests {
		if got := boardLead(raw).Key; got != want {
			t.Errorf("%s: got %q, want %q", raw, got, want)
		}
	}
}

func TestOutboundLinks(t *testing.T) {
	base, err := url.Parse("https://jobfound.org/")
	if err != nil {
		t.Fatal(err)
	}
	body := `<a href="/job/acme?ref=home">Aggregator text</a>
<a href="https://boards.greenhouse.io/Acme/jobs/12?ref=aggregator">Apply</a>
<a href="https://careers.sample.co.in/jobs/123">Apply</a>
<a href="https://linkedin.com/jobs/1">Apply</a>
<a href="https://in.indeed.com/jobs/1">Apply</a>
<a href="https://www.naukri.com/jobs/1">Apply</a>
<script type="application/ld+json">{"applyUrl":"https://jobs.lever.co/Acme/12","description":"do not keep"}</script>
<script>self.__next_f.push([1,"{\"applyUrl\":\"https://acme.wd5.myworkdayjobs.com/en-US/External/job/India/1\"}"])</script>
<script>{"description":"https://jobs.ashbyhq.com/wrong"}</script>`
	want := map[string]string{
		"https://jobfound.org/job/acme":               "page",
		"https://boards.greenhouse.io/Acme":           "lead",
		"https://sample.co.in":                        "company",
		"https://jobs.lever.co/Acme":                  "lead",
		"https://acme.wd5.myworkdayjobs.com/External": "lead",
	}
	if got := outboundLinks(strings.NewReader(body), base); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCompanyIdentity(t *testing.T) {
	cases := map[string]string{
		"Careers at Acme Technologies Pvt. Ltd.": "acmetechnologies",
		"Good Co. India":                         "goodco",
		"Career Jobs":                            "",
	}
	for name, want := range cases {
		if got := companyKey(name); got != want {
			t.Errorf("%q → %q, want %q", name, got, want)
		}
	}
	idx := companyIndex{}
	idx.add(seed.Board{Company: "Acme Technologies Pvt. Ltd.", Domain: "jobs.acme.co.in", Token: "acme-india", Platform: "greenhouse"})
	for _, b := range []seed.Board{
		{Company: "acme-technologies", Domain: "jobs.lever.co/acme-technologies", Token: "acme-technologies", Platform: "lever"},
		{Company: "A different label", Domain: "www.acme.co.in", Token: "another", Platform: "ashby"},
		{Company: "acme", Domain: "acme.keka.com", Token: "acme", Platform: "keka"},
		{Company: "acmetechnologiesindia", Domain: "jobs.lever.co/acmetechnologiesindia", Token: "acmetechnologiesindia", Platform: "lever"},
	} {
		if idx.match(b) == "" {
			t.Errorf("missed existing identity %+v", b)
		}
	}
	if idx.match(seed.Board{Company: "Another", Domain: "jobs.lever.co/another", Token: "another", Platform: "lever"}) != "" {
		t.Fatal("shared ATS host incorrectly collapsed different companies")
	}
}
