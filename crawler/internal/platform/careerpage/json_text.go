package careerpage

import (
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Look only in the selected job, after membership, identity, geography
// and date evidence have been decided. Never walk arbitrary child objects.
var nonBody = regexp.MustCompile(`company|organisation|organization|employer|about|brand|benefit|policy|privacy|disclaimer|equalopportunity|setting|config|application|template|formfield|question|metadata|url|link|address|location|country|city|office|department|category|title|label|name|slug|code|identifier|id$|email|image|logo|banner|salary|compensation|seo|footer|header`)

var descriptionKeys = []string{"jobdescription", "description", "content", "jd", "details", "desc"}

// Read just one level of role-owned metadata. A prose field inside
// a company, page, department or application object has a different owner.
var jobObject = regexp.MustCompile(`^(?:career|job|position|role|opening|vacancy|posting)(?:details?|data|info|information|profile|description)?$`)

func objectBody(f fields) (string, bool) {
	var only string
	for key, value := range f {
		m, ok := value.(map[string]any)
		if !ok || !jobObject.MatchString(key) {
			continue
		}
		inner := keys(m)
		if len(inner) != len(m) {
			return "", false
		}
		for _, k := range []string{"id", "jobid", "uuid", "title", "jobtitle"} {
			if v := directValue(inner[k]); v != "" && v != directValue(f[k]) {
				return "", false
			}
		}
		for _, k := range descriptionKeys {
			raw, ok := inner[k].(string)
			if !ok || isPlaceholder(htmltext.ToText(raw)) || strings.HasPrefix(strings.TrimSpace(raw), "http") {
				continue
			}
			if only != "" {
				return "", false
			}
			only = raw
		}
	}
	return only, true
}

func jobProse(f fields, repeated map[string]int) string {
	if body, ok := objectBody(f); !ok || body != "" {
		return body
	}
	for _, key := range descriptionKeys {
		obj, ok := f[key].(map[string]any)
		if !ok {
			continue
		}
		var only string
		for k, v := range obj {
			raw, ok := v.(string)
			if !ok || nonBody.MatchString(fieldName(k)) || isPlaceholder(raw) || strings.HasPrefix(strings.TrimSpace(raw), "http") {
				continue
			}
			if only != "" {
				return ""
			}
			only = raw
		}
		if only != "" {
			return only
		}
	}
	var only string
	for k, v := range f {
		raw, ok := v.(string)
		if !ok || len(raw) < 200 || nonBody.MatchString(k) || repeated[clean(raw)] > 1 {
			continue
		}
		text := htmltext.ToText(raw)
		evidence := duties.MatchString(text) || descEvidence.MatchString(text) && (proseCue.MatchString(text) || strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), "skills:"))
		if len(text) < 200 || len(strings.Fields(text)) < 20 || servicePitch.MatchString(text) || !evidence {
			continue
		}
		if only != "" {
			return ""
		}
		only = raw
	}
	return only
}

func fillListText(posts []platform.Posting, records map[string]fields) {
	repeated := map[string]int{}
	for _, f := range records {
		for _, v := range f {
			if raw, ok := v.(string); ok && len(raw) >= 200 {
				repeated[clean(raw)]++
			}
		}
	}
	candidates := make([]string, len(posts))
	counts := map[string]int{}
	for i, p := range posts {
		if p.DescriptionPlain != "" {
			continue
		}
		raw := jobProse(records[p.SourceJobID], repeated)
		candidates[i] = raw
		counts[clean(htmltext.ToText(raw))]++
	}
	for i, raw := range candidates {
		plain := htmltext.ToText(raw)
		if !isPlaceholder(plain) && counts[clean(plain)] == 1 {
			posts[i].DescriptionPlain = plain
			posts[i].DescriptionHTML = raw
			posts[i].ScopedDates = true
		}
	}
}
