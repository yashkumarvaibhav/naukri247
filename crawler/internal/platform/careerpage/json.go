package careerpage

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/url"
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
var formName = regexp.MustCompile(`(?i)^[a-z][a-z0-9_-]*(?:form|modal|popup)$`)

type fields map[string]any

func fieldName(k string) string {
	return strings.ToLower(keyCleaner.Replace(k))
}

func keys(m map[string]any) fields {
	f := fields{}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		f[fieldName(k)] = m[k]
	}
	return f
}

func scalar(v any) string {
	return scalarDepth(v, 0)
}

func scalarDepth(v any, depth int) string {
	if depth > 4 || v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case json.Number:
		return x.String()
	case map[string]any:
		fx := keys(x)
		for _, k := range []string{"rendered", "title", "name", "label", "city", "locationstr", "displayname", "text", "value", "department", "category", "state", "country", "address", "url"} {
			if s := scalarDepth(fx[k], depth+1); s != "" {
				return clean(s)
			}
		}
	case []any:
		var parts []string
		for _, item := range x {
			if s := scalarDepth(item, depth+1); s != "" && !isPlaceholder(s) {
				parts = append(parts, s)
			}
			if len(parts) >= 5 {
				break
			}
		}
		return strings.Join(parts, ", ")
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

func hasPositiveCount(s string) bool {
	if isPlaceholder(s) {
		return false
	}
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return n > 0
	}
	return false
}

// A bare "date" has publication semantics only on a WordPress REST
// collection with the fields of a published post. Use the original row,
// never attributes flattened from an unrelated nested object.
func wordpressPublication(p *platform.Posting, m map[string]any) {
	field := func(k string) string { v, _ := m[k].(string); return strings.TrimSpace(v) }
	if field("status") != "publish" || field("type") == "" || field("date") == "" || field("modified") == "" || field("link") == "" {
		return
	}
	// WordPress date_gmt is UTC even when serialized without a zone.
	gmt := field("date_gmt")
	if _, err := time.Parse("2006-01-02T15:04:05", gmt); err == nil {
		gmt += "Z"
	}
	if t := platform.PublicationTime(gmt); t != nil {
		p.OfferParsedDate("wordpress.date_gmt", gmt, t)
	} else {
		p.OfferDate("wordpress.date", field("date"))
	}
}

// Only for comparison to an unattributed raw stamp in a recovery preview.
// Reproduce b040d92's first-present precedence, never its publication output.
// Unknown historical formats require review, including partial dates.
func legacyEdit(f fields) *time.Time {
	if f.first("dateposted", "posteddate", "postedat", "publishedat", "publishedon",
		"createdat", "created", "createdon", "date", "startdate") != "" {
		return nil
	}
	raw := f.first("updatedat", "updated", "updatedon", "modifiedat", "modified", "lastmodified", "lastupdated")
	if raw == "" {
		return nil
	}
	if t := platform.ParseTime(raw); t != nil {
		return platform.Publication(*t)
	}
	for _, format := range []string{"2006-01-02T15:04:05-0700", "2006-01-02T15:04:05", "2006-01-02 15:04:05", time.RFC1123Z, time.RFC1123} {
		if t, err := time.Parse(format, raw); err == nil {
			return platform.Publication(t)
		}
	}
	return nil
}

var jobWrappers = []string{"fields", "attributes", "data", "node"}

func jobFields(m map[string]any) fields {
	f := keys(m)
	for _, k := range jobWrappers {
		if nested, ok := m[k].(map[string]any); ok {
			maps.Copy(f, keys(nested))
		}
	}
	return f
}

var addressFields = []string{"applyurl", "applicationurl", "applylink", "applicationlink", "joburl", "url", "link"}
var idFields = []string{"id", "jobid", "postingid", "requisitionid", "uuid", "jobcode"}
var originalFields = []string{"firstpublished", "firstpublishedat", "originalpostingdate", "originaldateposted", "originalpublishedat"}
var postingFields = []string{"dateposted", "posteddate", "postedat", "postedon", "publishedat", "publishedon", "postdate", "postingdate", "published", "publishdate", "publisheddate", "publicationdate", "datepublished", "jobpostingdate"}

func row(m map[string]any, base string, wordpress bool) (platform.Posting, bool) {
	f := jobFields(m)
	var p platform.Posting
	for _, k := range []string{"sku", "skuid", "price", "productid", "courseid", "bio", "avatar", "employeeid", "emoji", "profileurl", "instructor", "permalinkauthor", "firstname", "lastname"} {
		if _, ok := f[k]; ok {
			return p, false
		}
	}
	if f["active"] == false || f["published"] == false || unrelated.MatchString(f.first("type", "kind")) {
		return p, false
	}
	var titleMeta titleInfo
	for _, k := range []string{"jobtitle", "positiontitle", "positionname", "roletitle", "designation", "position", "rolename", "title", "role", "name", "label", "heading"} {
		if rawTitle := scalar(f[k]); rawTitle != "" {
			if info := parseTitle(htmltext.ToText(rawTitle)); info.title != "" {
				p.Title = info.title
				titleMeta = info
				break
			}
		}
	}
	if p.Title == "" {
		return p, false
	}
	p.SourceJobID = f.first(idFields...)
	if dept := clean(normalize.Title(htmltext.ToText(f.first("department", "departments", "departmentname", "team", "jobcategory", "category", "categories", "division", "businessunit")))); !isPlaceholder(dept) {
		p.Department = dept
	}
	if emp := clean(normalize.Title(htmltext.ToText(f.first("employmenttype", "jobtype", "etdesc", "employment")))); !isPlaceholder(emp) {
		p.Employment = emp
	}
	if exp := clean(normalize.Title(htmltext.ToText(f.first("experience", "experiencelevel", "jobexperience", "experiencerequired", "requiredexperience")))); !isPlaceholder(exp) {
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
	if p.Experience == "" && titleMeta.exp != "" {
		p.Experience = titleMeta.exp
	}
	for _, key := range originalFields {
		p.OfferDate("original."+key, f.first(key))
	}
	created, updated, published := f.first("createdat"), f.first("updatedat"), f.first("publishedat")
	cms := created != "" && updated != "" && published != ""
	for _, key := range postingFields {
		if cms && key == "publishedat" {
			continue
		}
		p.OfferDate(key, f.first(key))
	}
	p.DescriptionHTML = f.first("jobdescription", "description", "content", "jd", "details", "desc")
	var description strings.Builder
	description.WriteString(normalize.Title(htmltext.ToText(p.DescriptionHTML)))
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
				description.WriteString("\n" + label + ": " + normalize.Title(htmltext.ToText(s)))
			}
		}
	}
	p.DescriptionPlain = strings.TrimSpace(description.String())
	p.Closed = ClosedStatus(f.first("jobstatus", "status")) || ClosedStatus(htmltext.ToText(p.DescriptionHTML))
	address := strings.TrimSpace(f.first(addressFields...))
	isUnusableAddress := strings.HasPrefix(strings.ToLower(address), "mailto:") ||
		(!strings.ContainsAny(address, "/:?#.") && (strings.ContainsAny(address, " \t") || formName.MatchString(address)))
	if address != "" && !isUnusableAddress {
		p.ApplyURL = resolve(base, address)
	}
	rowEmail := f.first("applyemail", "applicationemail", "contactmail", "pocemail")
	hasApplyAddr := (p.ApplyURL != "" && normalize.ApplyURL(p.ApplyURL) != normalize.ApplyURL(base)) ||
		strings.HasPrefix(strings.ToLower(address), "mailto:") ||
		!isPlaceholder(rowEmail)
	if p.ApplyURL == "" || normalize.ApplyURL(p.ApplyURL) == normalize.ApplyURL(base) {
		p.ApplyURL = base
		p.SharedApply = true
	} else if p.SourceJobID == "" && f.first("joburl", "url", "link") != "" {
		p.SourceJobID = normalize.ApplyURL(p.ApplyURL)
	}
	// A top-level country applies to the first populated place field.
	// Missing higher-priority keys must not hide a later location label.
	topCountry := cleanLocation(normalize.Title(f.first("country")))
	for _, k := range []string{"joblocations", "locations", "joblocation", "location", "city", "worklocation", "state", "office", "offices", "region", "workplace", "address"} {
		values, ok := f[k].([]any)
		if !ok {
			values = []any{f[k]}
		}
		for _, v := range values {
			country := topCountry
			if m, ok := v.(map[string]any); ok && country == "" {
				mf := keys(m)
				if c := scalar(mf["country"]); c != "" {
					country = cleanLocation(normalize.Title(c))
				} else if c := scalar(mf["countryname"]); c != "" {
					country = cleanLocation(normalize.Title(c))
				}
			}
			parts := splitLocations(scalar(v))
			if len(parts) > 0 {
				for _, part := range parts {
					p.Locations = append(p.Locations, platform.Location{Text: part, Country: country})
				}
			} else if country != "" && topCountry == "" {
				p.Locations = append(p.Locations, platform.Location{Country: country})
			}
		}
		if len(p.Locations) > 0 {
			break
		}
	}
	if len(p.Locations) == 0 && topCountry != "" {
		p.Locations = []platform.Location{{Country: topCountry}}
	}
	if len(p.Locations) == 0 {
		locateAll(&p, locationsFromText(p.DescriptionPlain))
	}
	if len(p.Locations) == 0 && titleMeta.place != "" {
		locateAll(&p, splitPlaceText(titleMeta.place, true))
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
	p.LegacyDate = legacyEdit(f)
	if wordpress {
		wordpressPublication(&p, m)
	}
	// The original listing vote controls admission. Reconcile job-local
	// labels with structured fields only after checking their scope.
	admission := p
	admission.ListingLabels(p.DescriptionPlain)
	// Preserve original line boundaries for labels after the first paragraph.
	if admission.PostedAt == nil {
		admission.ListingLabels(htmltext.ToText(p.DescriptionHTML))
	}
	// Shared landing reviews use the original combination to detect
	// disagreement with a direct instant. They have no job-local fallback.
	if p.SharedApply {
		p = admission
	}
	if !cms {
		p.OfferDate("careerpage.createdAt", created)
	} else if !p.SharedApply && platform.CMSPublication(created, updated, published) {
		p.OfferDate("publishedat", published)
	}
	// Structural row evidence is separate from publication evidence.
	if admission.PostedAt != nil || p.PostedAt != nil || f.first("createdat", "created", "createdon", "updatedat", "updated", "updatedon", "postdate", "postingdate", "startdate", "date", "modified", "modifiedat", "lastmodified", "lastupdated") != "" {
		fieldCount++
	}
	if len(p.DescriptionPlain) >= 200 && (duties.MatchString(p.DescriptionPlain) || experienceCue.MatchString(p.DescriptionPlain) || descEvidence.MatchString(p.DescriptionPlain)) {
		fieldCount += 2
	} else if len(p.DescriptionPlain) >= 4 && !isPlaceholder(p.DescriptionPlain) {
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
	if !p.SharedApply {
		p.LabelledDates(p.DescriptionPlain)
		if !p.DateConflict && (p.PostedAt == nil || admission.PostedAt != nil && p.DateEvidence != admission.DateEvidence) {
			p.LabelledDates(htmltext.ToText(p.DescriptionHTML))
		}
	}
	p.CheckCareerDay()
	return p, true
}

// Search deterministically, keeping pagination evidence on the path to
// the winning array. Never combine fields or proof across sibling rows.
func rows(body []byte, base, endpoint string, review *JSONReview, records map[string]fields) (platform.Result, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return platform.Result{}, platform.ErrInvalidPortal
	}
	_, collection, wp := strings.Cut(u.Path, "/wp-json/wp/v2/")
	wordpress := wp && strings.Trim(collection, "/") != ""
	var data any
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if d.Decode(&data) != nil || d.Decode(new(any)) != io.EOF {
		return platform.Result{}, platform.ErrInvalidPortal
	}
	var best platform.Result
	var selected []any
	var accepted []map[string]any
	explicit := false
	var visit func(any, int, int, bool)
	visit = func(v any, depth, total int, partial bool) {
		if depth > 16 {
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
			var owners []map[string]any
			for _, item := range x {
				if m, ok := item.(map[string]any); ok {
					if p, valid := row(m, base, wordpress && depth == 0); valid {
						posts = append(posts, p)
						owners = append(owners, m)
					}
				}
				visit(item, depth+1, total, partial)
			}
			if len(posts) > len(best.Postings) {
				selected = x
				accepted = owners
				best = platform.Result{Postings: posts, Truncated: partial || total > len(posts) || len(posts) != len(x)}
			}
		}
	}
	visit(data, 0, 0, false)
	if len(best.Postings) == 0 && !explicit {
		return best, platform.ErrInvalidPortal
	}
	// Bind the winning array before distinct drops duplicate IDs.
	for i, p := range best.Postings {
		if _, seen := records[p.SourceJobID]; seen {
			records[p.SourceJobID] = nil
		} else {
			records[p.SourceJobID] = jobFields(accepted[i])
		}
	}
	if review != nil {
		review.capture(body, selected, best.Postings, endpoint, base)
	}
	return best, nil
}
