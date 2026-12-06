package platform

import "testing"

func TestIndiaHRBoardIdentity(t *testing.T) {
	ok := map[string][]Board{
		Keka:        {{Token: "coditude"}, {Token: "acme-labs"}, {Token: "a1"}},
		ZohoRecruit: {{Token: "radcube.zohorecruit.in"}, {Token: "acme.zohorecruit.com", Site: "Careers"}},
		Recruitee:   {{Token: "acme.recruitee.com"}, {Token: "acme-labs.recruitee.com"}},
	}
	bad := map[string][]Board{
		Keka:        {{Token: ""}, {Token: "Coditude"}, {Token: "acme.keka.com"}, {Token: "-acme"}, {Token: "acme", Site: "x"}, {Token: "acme/../x"}, {Token: "www"}, {Token: "api"}, {Token: "app"}, {Token: "developers"}, {Token: "help"}, {Token: "cdn"}, {Token: "careers"}, {Token: "keka"}},
		ZohoRecruit: {{Token: "radcube"}, {Token: "radcube.zohorecruit.eu"}, {Token: "x.radcube.zohorecruit.in"}, {Token: "radcube.zohorecruit.in", Site: "a b"}, {Token: "radcube.zohorecruit.in", Tenant: "x"}},
		Recruitee:   {{Token: ""}, {Token: "acme"}, {Token: "Acme.recruitee.com"}, {Token: "api.recruitee.com"}, {Token: "www.recruitee.com"}, {Token: "jobs.recruitee.com"}, {Token: "acme.recruitee.co"}, {Token: "a.b.recruitee.com"}, {Token: "acme.recruitee.com", Site: "x"}},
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
