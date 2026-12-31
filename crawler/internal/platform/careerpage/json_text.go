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

func jobProse(f fields, repeated map[string]int) string {
	for _, key := range []string{"jobdescription", "description", "content", "jd", "details", "desc"} {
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
