package careerpage

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var unrelated = regexp.MustCompile(`(?i)menu|navigation|staff|employees?|people|teamMembers|products?|courses?|training|emoji|templates?|testimonials?|blogs?|stories|services?|contactform|catalog|faculty|instructors?|profiles?`)
var keyCleaner = strings.NewReplacer("_", "", "-", "", " ", "")

type fields map[string]any

func keys(m map[string]any) fields {
	f := fields{}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		f[strings.ToLower(keyCleaner.Replace(k))] = m[k]
	}
	return f
}

func scalar(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case json.Number:
		return x.String()
	case map[string]any:
		for _, k := range []string{"rendered", "name", "label", "city", "location_str", "displayName", "text", "value", "url"} {
			if s, ok := x[k].(string); ok && strings.TrimSpace(s) != "" {
				return clean(s)
			}
		}
	}
	return ""
}

func (f fields) first(names ...string) string {
	for _, k := range names {
		if s := scalar(f[k]); s != "" {
			return s
		}
	}
	return ""
}

func isPlaceholder(s string) bool {
	switch strings.ToLower(clean(s)) {
	case "", "none", "null", "n/a", "na", "tbu", "tbd", "-":
		return true
	}
	return false
}

func parseDate(s string) *time.Time {
	if t := platform.ParseTime(s); t != nil {
		return t
	}
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil && t.Year() >= 2 {
			return &t
		}
	}
	return nil
}

func hasPositiveCount(s string) bool {
	if isPlaceholder(s) {
		return false
	}
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return n > 0
	}
	return false
}

func row(m map[string]any, base string) (platform.Posting, bool) {
	f := keys(m)
	for _, k := range []string{"fields", "attributes", "data", "node"} {
		if nested, ok := m[k].(map[string]any); ok {
			maps.Copy(f, keys(nested))
		}
	}
	var p platform.Posting
	for _, k := range []string{"sku", "skuid", "price", "productid", "courseid", "bio", "avatar", "employeeid", "emoji", "profileurl", "instructor", "permalinkauthor", "firstname", "lastname"} {
		if _, ok := f[k]; ok {
			return p, false
		}
	}
	if f["active"] == false || f["published"] == false || unrelated.MatchString(f.first("type", "category", "kind")) {
		return p, false
	}
	p.Title = title(htmltext.ToText(f.first("jobtitle", "positiontitle", "designation", "position", "rolename", "title", "role", "name", "label")))
	if p.Title == "" {
		return p, false
	}
	p.SourceJobID = f.first("id", "jobid", "postingid", "requisitionid", "uuid", "jobcode")
	if dept := f.first("department", "departmentname", "team", "jobcategory"); !isPlaceholder(dept) {
		p.Department = dept
	}
	if emp := f.first("employmenttype", "jobtype", "etdesc", "employment"); !isPlaceholder(emp) {
		p.Employment = emp
	}
	if exp := f.first("experience", "experiencelevel", "jobexperience", "experiencerequired", "requiredexperience"); !isPlaceholder(exp) {
		p.Experience = exp
	}
	if p.Experience == "" && !isPlaceholder(f.first("minexp")) {
		p.Experience = f.first("minexp")
		if upper := f.first("maxexp"); !isPlaceholder(upper) {
			p.Experience += "-" + upper
		} else {
			p.Experience += "+"
		}
		p.Experience += " years"
	}
	p.PostedAt = parseDate(f.first("dateposted", "posteddate", "postedat", "publishedat", "publishedon", "createdat", "date", "startdate"))
	p.DescriptionHTML = f.first("jobdescription", "description", "content", "jd", "details", "desc")
	var description strings.Builder
	description.WriteString(htmltext.ToText(p.DescriptionHTML))
	for _, k := range []string{"requirements", "responsibilities", "qualifications", "requiredskills", "duties"} {
		items, ok := f[k].([]any)
		if !ok {
			items = []any{f[k]}
		}
		for _, item := range items {
			if s := scalar(item); s != "" {
				label := k
				if k == "requiredskills" {
					label = "required skills"
				}
				description.WriteString("\n" + label + ": " + htmltext.ToText(s))
			}
		}
	}
	p.DescriptionPlain = strings.TrimSpace(description.String())
	address := f.first("applyurl", "applicationurl", "applylink", "applicationlink", "joburl", "url", "link")
	p.ApplyURL = resolve(base, address)
	if address != "" && p.ApplyURL == "" {
		return p, false
	}
	rowEmail := f.first("applyemail", "applicationemail", "contactmail", "pocemail")
	hasApplyAddr := (p.ApplyURL != "" && normalize.ApplyURL(p.ApplyURL) != normalize.ApplyURL(base)) || !isPlaceholder(rowEmail)
	if p.ApplyURL == "" || normalize.ApplyURL(p.ApplyURL) == normalize.ApplyURL(base) {
		p.ApplyURL = base
		p.SharedApply = true
	} else if p.SourceJobID == "" && f.first("joburl", "url", "link") != "" {
		p.SourceJobID = normalize.ApplyURL(p.ApplyURL)
	}
	topCountry := cleanLocation(f.first("country"))
	for _, k := range []string{"joblocations", "locations", "joblocation", "location", "city", "worklocation", "state"} {
		values, ok := f[k].([]any)
		if !ok {
			values = []any{f[k]}
		}
		for _, v := range values {
			loc := cleanLocation(scalar(v))
			country := topCountry
			if m, ok := v.(map[string]any); ok && country == "" {
				if c, ok := m["country"].(string); ok {
					country = cleanLocation(c)
				} else if c, ok := m["countryName"].(string); ok {
					country = cleanLocation(c)
				}
			}
			if loc != "" || country != "" {
				p.Locations = append(p.Locations, platform.Location{Text: loc, Country: country})
			}
		}
		if len(p.Locations) > 0 {
			break
		}
	}
	if len(p.Locations) == 0 {
		locate(&p, location(p.DescriptionPlain))
	}
	if len(p.Locations) == 0 && topCountry != "" {
		p.Locations = []platform.Location{{Country: topCountry}}
	}

	fieldCount := 0
	if len(p.Locations) > 0 {
		fieldCount++
	}
	if p.Experience != "" {
		fieldCount++
	}
	if p.Department != "" {
		fieldCount++
	}
	if p.Employment != "" {
		fieldCount++
	}
	if p.PostedAt != nil {
		fieldCount++
	}
	if len(p.DescriptionPlain) >= 4 && !isPlaceholder(p.DescriptionPlain) {
		fieldCount++
	}
	if hasPositiveCount(f.first("openings", "numberofopenings", "vacancies", "noofopenings", "headcount")) {
		fieldCount++
	}
	if hasApplyAddr {
		fieldCount++
	}
	if fieldCount < 2 {
		return p, false
	}

	identify(&p)
	return p, true
}

// Search deterministically, keeping pagination evidence on the path to
// the winning array. Never combine fields or proof across sibling rows.
func rows(body []byte, base string) (platform.Result, error) {
	var data any
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if d.Decode(&data) != nil || d.Decode(new(any)) != io.EOF {
		return platform.Result{}, platform.ErrInvalidPortal
	}
	var best platform.Result
	explicit := false
	var visit func(any, int, int, bool)
	visit = func(v any, depth, total int, partial bool) {
		if depth > 8 {
			return
		}
		switch x := v.(type) {
		case map[string]any:
			f := keys(x)
			if depth == 0 {
				explicit = empty.MatchString(f.first("message", "status", "notice"))
			}
			metadata := []fields{f}
			for _, key := range []string{"meta", "pagination", "pageinfo"} {
				if m, ok := f[key].(map[string]any); ok {
					metadata = append(metadata, keys(m))
				}
			}
			for _, meta := range metadata {
				if n, e := strconv.Atoi(meta.first("total", "totalcount", "totaljobs", "totalrecords", "totalresults")); e == nil {
					total = max(total, n)
				}
				pages, _ := strconv.Atoi(meta.first("totalpages", "pagecount", "lastpage"))
				partial = partial || pages > 1 || meta["hasmore"] == true || meta["hasnextpage"] == true || meta.first("next", "nextpage", "nexturl", "nextpagetoken") != ""
			}
			if depth == 0 && explicit && (total > 0 || partial) {
				best.Truncated = true
			}
			for _, k := range slices.Sorted(maps.Keys(x)) {
				if !unrelated.MatchString(keyCleaner.Replace(k)) {
					visit(x[k], depth+1, total, partial)
				}
			}
		case []any:
			var posts []platform.Posting
			for _, item := range x {
				if m, ok := item.(map[string]any); ok {
					if p, valid := row(m, base); valid {
						posts = append(posts, p)
					}
				}
				visit(item, depth+1, total, partial)
			}
			if len(posts) > len(best.Postings) {
				best = platform.Result{Postings: posts, Truncated: partial || total > len(posts) || len(posts) != len(x)}
			}
		}
	}
	visit(data, 0, 0, false)
	if len(best.Postings) == 0 && !explicit {
		return best, platform.ErrInvalidPortal
	}
	return best, nil
}
