package robots

import (
	"testing"
	"time"
)

func TestAllowed(t *testing.T) {
	body := `
User-agent: *
Disallow: /private
Allow: /private/public

User-agent: naukri247-bot
Disallow: /v1/boards
Allow: /v1/boards/open
Crawl-delay: 5

User-agent: otherbot
Disallow: /
`
	set := Parse(body)
	ua := "naukri247-bot/0.1 (+https://naukri247.tech/bot)"
	cases := []struct {
		ua, path string
		ok       bool
	}{
		{ua, "/v1/postings", true},
		{ua, "/v1/boards/stripe/jobs", false},
		{ua, "/v1/boards/open/jobs", true},
		{"otherbot/1.0", "/anything", false},
		{"random-bot/1", "/private/secret", false},
		{"random-bot/1", "/private/public/x", true},
		{"random-bot/1", "/jobs", true},
	}
	for _, tc := range cases {
		if got := set.Allowed(tc.ua, tc.path); got != tc.ok {
			t.Errorf("Allowed(%q, %q)=%v want %v", tc.ua, tc.path, got, tc.ok)
		}
	}
	if d := set.CrawlDelay(ua); d != 5*time.Second {
		t.Fatalf("crawl delay %s", d)
	}
	if Parse("").Allowed(ua, "/x") != true {
		t.Fatal("empty robots should allow")
	}
}

func TestDisallowAllForUs(t *testing.T) {
	set := Parse("User-agent: naukri247-bot\nDisallow: /\n")
	if set.Allowed("naukri247-bot/0.1", "/v1/boards/acme/jobs") {
		t.Fatal("expected disallow")
	}
}
