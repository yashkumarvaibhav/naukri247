package eightfold

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
)

var reviewed = map[string]struct {
	site string
	slot uint32
}{
	"https://careers.qualcomm.com": {"qualcomm.com", 0},
	"https://jobs.ericsson.com":    {"ericsson.com", 1},
	"https://jobs.infineon.com":    {"infineon.com", 2},
}

func SitemapSlot(origin string) (uint32, bool) {
	entry, ok := reviewed[strings.ToLower(origin)]
	return entry.slot, ok
}

var jobPath = regexp.MustCompile(`^/careers/job/([1-9][0-9]*)-([^/\\[:space:]]+)$`)

func address(raw, origin string) (string, string) {
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || u.Fragment != "" || u.Scheme != "https" || !strings.EqualFold("https://"+u.Host, origin) {
		return "", ""
	}
	parts := jobPath.FindStringSubmatch(u.Path)
	if parts == nil {
		return "", ""
	}
	return parts[1], strings.ToLower(parts[2])
}

func indiaTitle(slug string) string {
	slug = strings.TrimRight(slug, "-")
	title, country := strings.CutSuffix(slug, "-india")
	if country {
		slug = title
	}
	// Only reviewed city and site pairs count. Strip both before title triage.
	for _, suffix := range []string{"-bangalore-btp", "-bangalore-mg"} {
		if name, ok := strings.CutSuffix(slug, suffix); ok {
			return strings.ReplaceAll(strings.TrimRight(name, "-"), "-", " ")
		}
	}
	words := strings.Split(slug, "-")
	for i := max(1, len(words)-3); i < len(words); i++ {
		if filter.IndiaCity(strings.Join(words[i:], " ")) != "" {
			return strings.Join(words[:i], " ")
		}
	}
	if country {
		return strings.Join(words, " ")
	}
	return ""
}

func parseMap(data []byte, origin string, previous int) (platform.Result, error) {
	root, rows, err := platform.ParseSitemapXML(data)
	if err != nil || root != "urlset" {
		return platform.Result{}, platform.ErrInvalidPortal
	}
	var out platform.Result
	seen := map[string]bool{}
	modified := make([]time.Time, len(rows))
	for i, row := range rows {
		raw := strings.TrimSpace(row.Loc)
		id, slug := address(raw, origin)
		if id == "" {
			if raw == "" {
				out.Truncated = true
			}
			continue
		}
		if seen[id] {
			out.Truncated = true
			continue
		}
		seen[id] = true
		title := indiaTitle(slug)
		if title == "" {
			continue
		}
		d := filter.ClassifyListing(title, "")
		if !d.Keep && !d.NeedsJD {
			continue
		}
		lastMod := strings.TrimSpace(row.LastMod)
		if stamp := platform.ParseTime(lastMod); stamp != nil {
			modified[i] = *stamp
		}
		sig := sha256.Sum256([]byte(id + "\n" + lastMod))
		out.Postings = append(out.Postings, platform.Posting{SourceJobID: id, ApplyURL: raw, NeedsDetail: true, ListSignature: fmt.Sprintf("ef1:%x", sig), SitemapPosition: i})
	}
	out.SitemapCount = len(seen)
	if out.SitemapCount == 0 || out.SitemapCount*2 < previous || out.Truncated {
		return platform.Result{}, platform.ErrInvalidPortal
	}
	// Waiting and new jobs share the same order. Zero times sort last,
	// and stable ties retain the order of the publisher's XML.
	slices.SortStableFunc(out.Postings, func(a, b platform.Posting) int {
		return modified[b.SitemapPosition].Compare(modified[a.SitemapPosition])
	})
	return out, nil
}

func readPage(ctx context.Context, c *httpclient.Client, origin, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, platform.ErrInvalidPortal
	}
	target := platform.BaseURL(ctx, origin) + u.RequestURI()
	res, err := c.Get(httpclient.WithCareerRequestsNoRedirects(ctx), target, nil)
	if err != nil {
		return nil, err
	}
	if res.Status != http.StatusOK {
		return nil, &httpclient.StatusError{Status: res.Status, Path: u.Path}
	}
	return res.Body, nil
}

var ErrExcluded = errors.New("eightfold posting expired or outside India")

func parseJob(body, origin, id string, now time.Time) (platform.Posting, error) {
	expired := false
	jobLocations := 0
	p, ok := jsonld.ParseSingle(body, origin, now, func(v map[string]any) bool {
		// Eightfold publishes calendar days as local midnight without an offset.
		for _, key := range []string{"datePosted", "validThrough"} {
			if raw, ok := v[key].(string); ok {
				v[key] = strings.TrimSuffix(raw, "T00:00:00")
			}
		}
		// The shared parser appends remote eligibility after physical locations.
		switch locations := v["jobLocation"].(type) {
		case []any:
			jobLocations = len(locations)
		case map[string]any:
			jobLocations = 1
		}
		raw, _ := v["url"].(string)
		number, _ := address(raw, origin)
		if number == "" {
			u, err := url.Parse(raw)
			if err == nil && u.User == nil && "https://"+u.Host == origin && u.Path == "/careers" && len(u.Query()["pid"]) == 1 {
				number = u.Query().Get("pid")
			}
		}
		if number != id || id == "" {
			return false
		}
		if raw, ok := v["validThrough"].(string); ok {
			if t := platform.ParseTime(raw); t != nil && extract.IndiaDay(*t).Before(extract.IndiaDay(now)) {
				expired = true
				delete(v, "validThrough")
			}
		}
		return true
	})
	if !ok || p.DescriptionPlain == "" {
		return platform.Posting{}, platform.ErrInvalidPortal
	}
	if !expired {
		for _, loc := range p.Locations[:min(jobLocations, len(p.Locations))] {
			if strings.EqualFold(loc.Country, "IN") || strings.EqualFold(loc.Country, "India") {
				p.SourceJobID = id
				return p, nil
			}
		}
	}
	return platform.Posting{}, ErrExcluded
}
