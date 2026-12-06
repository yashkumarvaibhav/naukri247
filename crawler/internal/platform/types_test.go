package platform

import "testing"

func TestIndiaHRBoardIdentity(t *testing.T) {
	ok := map[string][]Board{
		Keka:        {{Token: "coditude"}, {Token: "acme-labs"}, {Token: "a1"}},
		ZohoRecruit: {{Token: "radcube.zohorecruit.in"}, {Token: "acme.zohorecruit.com", Site: "Careers"}},
		Recruitee:   {{Token: "acme.recruitee.com"}, {Token: "acme-labs.recruitee.com"}},
		Teamtailor: {
			{Token: "https://careers.northwind.example/jobs.rss"},
			{Token: "https://acme.teamtailor.com/en/jobs.rss"},
			{Token: "https://acme.teamtailor.com/sv/jobs.rss"},
			{Token: "https://acme.teamtailor.com/en-gb/jobs.rss"},
		},
	}
	bad := map[string][]Board{
		Keka:        {{Token: ""}, {Token: "Coditude"}, {Token: "acme.keka.com"}, {Token: "-acme"}, {Token: "acme", Site: "x"}, {Token: "acme/../x"}, {Token: "www"}, {Token: "api"}, {Token: "app"}, {Token: "developers"}, {Token: "help"}, {Token: "cdn"}, {Token: "careers"}, {Token: "keka"}},
		ZohoRecruit: {{Token: "radcube"}, {Token: "radcube.zohorecruit.eu"}, {Token: "x.radcube.zohorecruit.in"}, {Token: "radcube.zohorecruit.in", Site: "a b"}, {Token: "radcube.zohorecruit.in", Tenant: "x"}},
		Recruitee:   {{Token: ""}, {Token: "acme"}, {Token: "Acme.recruitee.com"}, {Token: "api.recruitee.com"}, {Token: "www.recruitee.com"}, {Token: "jobs.recruitee.com"}, {Token: "acme.recruitee.co"}, {Token: "a.b.recruitee.com"}, {Token: "acme.recruitee.com", Site: "x"}},
		Teamtailor: {
			{Token: ""},
			{Token: "https://careers.northwind.example/jobs"},
			{Token: "http://careers.northwind.example/jobs.rss"},
			{Token: "https://api.teamtailor.com/jobs.rss"},
			{Token: "https://api.na.teamtailor.com/jobs.rss"},
			{Token: "https://api.au.teamtailor.com/jobs.rss"},
			{Token: "https://user:pass@careers.northwind.example/jobs.rss"},
			{Token: "https://careers.northwind.example/jobs.rss?offset=0"},
			{Token: "https://careers.northwind.example/jobs.rss#jobs"},
			{Token: "https://careers.northwind.example/EN/jobs.rss"},
			{Token: "https://careers.northwind.example/english/jobs.rss"},
			{Token: "https://linkedin.com/jobs.rss"},
			{Token: "https://jobs.indeed.com/jobs.rss"},
			{Token: "https://www.naukri.com/jobs.rss"},
			{Token: "https://careers.northwind.example/jobs.rss", Site: "en"},
			{Token: "https://careers.northwind.example/jobs.rss", Tenant: "northwind"},
			{Token: "https://careers.northwind.example/jobs.rss", WD: "wd1"},
		},
	}
	for p, boards := range ok {
		for _, b := range boards {
			if !b.Valid(p) {
				t.Errorf("%s rejected %+v", p, b)
			}
		}
	}
	for p, boards := range bad {
		for _, b := range boards {
			if b.Valid(p) {
				t.Errorf("%s accepted %+v", p, b)
			}
		}
	}
}
