package seed

import (
	"encoding/csv"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestRepositoryCompanyDisplayNames(t *testing.T) {
	const path = "../../../data/seed_boards.csv"
	boards, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	// Load trims fields for the crawler. Use the raw CSV to catch padding too.
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != len(boards)+1 {
		t.Fatal("seed CSV records and loaded boards differ")
	}
	companyColumn := slices.Index(records[0], "company")
	if companyColumn < 0 {
		t.Fatal("seed CSV is missing the company column")
	}
	portalHeading := regexp.MustCompile(`(?i)^(?:jobs?|careers?|job openings|open positions|open roles)(?:$|\s*[:|@–—-]|\s+(?:at|with|for|in)\b)`)
	// Match both domain and spelling so a lowercase exception cannot hide an
	// unrelated board's slug. Each exception must be an actual brand spelling.
	lowercaseBrands := map[string]string{
		"10decoders.keka.com":                "10decoders",
		"disprz.ai":                          "disprz",
		"e6data.com":                         "e6data",
		"flydocs.aero":                       "flydocs",
		"iamneo.keka.com":                    "iamneo",
		"iion.keka.com":                      "iion",
		"job-boards.greenhouse.io/66degrees": "66degrees",
		"job-boards.greenhouse.io/6sense":    "6sense",
		"jobs.ashbyhq.com/adaption":          "adaption",
		"jobs.ashbyhq.com/qlub":              "qlub",
		"jobs.ashbyhq.com/quadric":           "quadric",
		"project44.com":                     "project44",
	}
	byDomain := make(map[string]string)
	for i, board := range boards {
		name := board.Company
		raw := records[i+1][companyColumn]
		if raw != strings.Join(strings.Fields(name), " ") || portalHeading.MatchString(name) {
			t.Errorf("%s: invalid company display name %q", board.Domain, raw)
		}
		domain := strings.ToLower(board.Domain)
		if earlier, ok := byDomain[domain]; ok && earlier != name {
			t.Errorf("%s: company display names disagree: %q and %q", board.Domain, earlier, name)
		}
		byDomain[domain] = name
		if lowercaseBrands[domain] == name {
			continue
		}
		host, path, _ := strings.Cut(strings.TrimPrefix(domain, "www."), "/")
		label, _, _ := strings.Cut(host, ".")
		token := board.Token
		if parsed, err := url.Parse(token); err == nil && parsed.Host != "" {
			token = strings.Trim(parsed.Path, "/")
		}
		for _, slug := range []string{token, board.Tenant, board.Site, label, path} {
			if slug != "" && name == strings.ToLower(slug) {
				t.Errorf("%s: company %q is a bare board or domain slug", board.Domain, name)
				break
			}
		}
	}
}
