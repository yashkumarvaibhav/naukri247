package main

import (
	"encoding/json"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/publicsuffix"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

type lead struct {
	System, Key, URL string
	Board            seed.Board
}

func cdxURL(line string) string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "{") {
		_, tail, found := strings.Cut(line, " ")
		if !found {
			return ""
		}
		_, line, _ = strings.Cut(tail, " ")
	}
	var capture struct{ URL, Status string }
	if json.Unmarshal([]byte(line), &capture) != nil || (capture.Status != "" && capture.Status != "200") {
		return ""
	}
	return capture.URL
}

var locale = regexp.MustCompile(`^[a-z]{2}(-[a-zA-Z]{2})?$`)
var tenantWD = regexp.MustCompile(`^([a-z0-9-]+)\.(wd[0-9]+)\.myworkdayjobs\.com$`)

var unreadable = []struct{ suffix, system string }{
	{"darwinbox.in", "darwinbox"}, {"darwinbox.com", "darwinbox"},
	{"freshteam.com", "freshteam"}, {"successfactors.com", "successfactors"},
	{"successfactors.eu", "successfactors"}, {"icims.com", "icims"},
	{"fa.oraclecloud.com", "oracle-hcm"}, {"bamboohr.com", "bamboohr"},
	{"recruitee.com", "recruitee"}, {"teamtailor.com", "teamtailor"},
	{"taleo.net", "taleo"}, {"myworkdaysite.com", "workday-other"},
}

func under(host, suffix string) bool {
	return host == suffix || strings.HasSuffix(host, "."+suffix)
}

func publicURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Port() != "" {
		return nil
	}
	u.Host = strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !platform.ValidCareerURL("https://" + u.Host) {
		return nil
	}
	for _, host := range []string{"linkedin.com", "indeed.com", "indeed.co.in", "naukri.com", "naukri.co.in", "naukri247.tech"} {
		if under(u.Host, host) {
			return nil
		}
	}
	u.Fragment = ""
	return u
}

func boardLead(raw string) lead {
	u := publicURL(raw)
	if u == nil {
		return lead{}
	}
	host := u.Host
	parts := strings.Split(strings.Trim(u.EscapedPath(), "/"), "/")
	for i, part := range parts {
		parts[i], _ = url.PathUnescape(part)
	}
	first := parts[0]
	var b seed.Board
	var route string
	switch {
	case host == "boards.greenhouse.io" || host == "job-boards.greenhouse.io":
		b.Platform, b.Token = platform.Greenhouse, first
		if first == "embed" {
			b.Token = u.Query().Get("for")
		}
	case host == "jobs.lever.co":
		b.Platform, b.Token = platform.Lever, first
	case host == "jobs.ashbyhq.com":
		b.Platform, b.Token = platform.Ashby, first
	case host == "careers.smartrecruiters.com" || host == "jobs.smartrecruiters.com":
		b.Platform, b.Token = platform.SmartRecruiters, first
	case host == "apply.workable.com":
		b.Platform, b.Token = platform.Workable, first
		if strings.HasPrefix(u.Path, "/api/v1/widget/accounts/") && len(parts) == 5 {
			b.Token = parts[4]
		}
	case strings.HasSuffix(host, ".keka.com") && first == "careers":
		b.Platform, b.Token = platform.Keka, strings.TrimSuffix(host, ".keka.com")
		route = "/careers"
	case (strings.HasSuffix(host, ".zohorecruit.com") || strings.HasSuffix(host, ".zohorecruit.in")) && first == "jobs" && len(parts) >= 2:
		b.Platform, b.Token, b.Site = platform.ZohoRecruit, host, parts[1]
		route = "/jobs/" + url.PathEscape(b.Site)
	default:
		if match := tenantWD.FindStringSubmatch(host); match != nil {
			if locale.MatchString(first) && len(parts) > 1 {
				first = parts[1]
			}
			if first != "" && !reserved(first) {
				b = seed.Board{Company: match[1], Domain: host, Platform: platform.Workday, Tenant: match[1], WD: match[2], Site: first}
				if b.Valid() == nil {
					return lead{System: b.Platform, Key: boardKey(b), URL: "https://" + host + "/" + url.PathEscape(first)}
				}
			}
			return lead{}
		}
		for _, rule := range unreadable {
			if strings.HasSuffix(host, "."+rule.suffix) {
				tenant := strings.TrimSuffix(host, "."+rule.suffix)
				if !reserved(tenant) {
					return lead{System: rule.system, Key: rule.system + "/" + tenant, URL: "https://" + host}
				}
			}
		}
		return lead{}
	}
	if reserved(b.Token) {
		return lead{}
	}
	b.Company, b.Domain = b.Token, host
	switch b.Platform {
	case platform.ZohoRecruit:
		b.Company = strings.SplitN(host, ".", 2)[0]
	case platform.Keka:
	default:
		route = "/" + url.PathEscape(b.Token)
		// Shared ATS hosts have no per-company DNS name. Use a board-specific
		// host/path identity when the employer domain is unavailable.
		b.Domain += route
	}
	if b.Valid() != nil {
		return lead{}
	}
	return lead{System: b.Platform, Key: boardKey(b), URL: "https://" + host + route, Board: b}
}

func reserved(slug string) bool {
	switch strings.ToLower(slug) {
	case "", "api", "app", "assets", "embed", "favicon.ico", "help", "home", "index.html", "j", "job", "jobs", "js", "login", "privacy", "robots.txt", "search", "sitemap.xml", "static", "terms", "www":
		return true
	}
	return false
}

func boardKey(b seed.Board) string {
	key := b.Platform + "/" + strings.ToLower(b.Token)
	switch b.Platform {
	case platform.Workday:
		return b.Platform + "/" + strings.ToLower(b.Tenant+"/"+b.Site)
	case platform.ZohoRecruit:
		site := b.Site
		if site == "" {
			site = "Careers"
		}
		key += "/" + strings.ToLower(site)
	}
	return key
}

// outboundLinks extracts navigation links and application fields. It never
// emits listing text, embedded non-application URLs or job-board job IDs.
func outboundLinks(r io.Reader, base *url.URL) map[string]string {
	out := make(map[string]string)

	z := html.NewTokenizer(r)
	for {
		switch z.Next() {
		case html.ErrorToken:
			return out
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data == "a" {
				for _, a := range t.Attr {
					if a.Key == "href" {
						collectLink(out, base, a.Val, false)
					}
				}
			}
			if t.Data == "script" && z.Next() == html.TextToken {
				payload := strings.ReplaceAll(string(z.Text()), `\"`, `"`)
				for _, m := range applyField.FindAllStringSubmatch(payload, -1) {
					var link string
					if json.Unmarshal([]byte(m[1]), &link) == nil {
						collectLink(out, base, link, true)
					}
				}
			}
		}
	}
}

func collectLink(out map[string]string, base *url.URL, raw string, application bool) {
	ref, err := url.Parse(raw)
	if err != nil {
		return
	}
	u := publicURL(base.ResolveReference(ref).String())
	if u == nil {
		return
	}
	if under(u.Host, base.Hostname()) || under(base.Hostname(), u.Host) {
		if strings.HasPrefix(u.Path, "/job/") || strings.HasPrefix(u.Path, "/jobs/") {
			u.RawQuery = ""
			out[u.String()] = "page"
		}
		return
	}
	if candidate := boardLead(u.String()); candidate.Key != "" {
		out[candidate.URL] = "lead"
	} else if (application && u.Path != "/") || looksLikeCareer(u.Path) {
		if domain, err := publicsuffix.EffectiveTLDPlusOne(u.Host); err == nil && !thirdParty(domain) {
			out["https://"+domain] = "company"
		}
	}
}

var applyField = regexp.MustCompile(`(?i)"(?:applyUrl|applyLink|applicationUrl)"\s*:\s*("(?:[^"\\]|\\.)*")`)

func looksLikeCareer(path string) bool {
	lower := strings.ToLower(path)
	for _, segment := range strings.Split(lower, "/") {
		switch segment {
		case "careers", "career", "jobs", "job", "vacancies", "openings", "apply":
			return true
		}
	}
	return false
}

func thirdParty(host string) bool {
	switch host {
	case "jobfound.org", "engineerhub.in", "interndoor.com", "hirastra.com", "facebook.com", "instagram.com", "youtube.com", "x.com", "twitter.com", "whatsapp.com", "t.me", "google.com", "surveymonkey.com", "bit.ly", "forms.gle", "linktr.ee", "workable.com", "greenhouse.io", "lever.co", "ashbyhq.com", "smartrecruiters.com", "keka.com", "zohorecruit.com", "zohorecruit.in", "myworkdayjobs.com", "darwinbox.com", "darwinbox.in", "freshteam.com":
		return true
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
