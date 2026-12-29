package careerpage

import (
	"regexp"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// A publisher object key, never a numeric sequence, title slug, URL or
// identify's SHA-256 digest. No part of this key is used as a clock.
var objectKey = regexp.MustCompile(`^[0-9a-fA-F]{24}$`)
var fallbackMember = regexp.MustCompile(`^(?:_id|[A-Za-z]+(?:[-_][A-Za-z]+)*)$`)

// Count even secondary claims on rejected rows and values hidden by the
// reader's normalization or wrappers. Retain only the requested window.
func (r *JSONReview) captureFallback(m map[string]any, f fields, id string) {
	// Only the literal top-level row can supply the positive proof.
	// Normalized aliases must not have displaced even an equal value.
	flat := len(m) == len(f)
	if r.Selected[id] && objectKey.MatchString(id) {
		for name := range m {
			if !fallbackMember.MatchString(name) {
				flat = false
				break
			}
		}
	}
	claim := func(raw map[string]any) {
		for name, v := range raw {
			k := fieldName(name)
			if !slices.Contains(idFields, k) {
				continue
			}
			key := scalar(v)
			if !r.Selected[key] || !objectKey.MatchString(key) {
				continue
			}
			_, prior := r.fallback[key]
			r.fallback[key] = !prior && flat && key == id && v == key &&
				(name == "id" || name == "_id" || k == "jobid" || k == "postingid")
		}
	}
	claim(m)
	for _, wrapper := range jobWrappers {
		if nested, ok := m[wrapper].(map[string]any); ok {
			claim(nested)
		}
	}
}

// Restrict fallback proof to an explicit flat job schema. The ordinary
// reader accepts many more shapes, including containers and placeholder
// values. None of those can establish that links and requisition are absent.
var fallbackClock = regexp.MustCompile(`^(?:[0-9]{10}|[0-9]{13}|[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?(?:Z|[+-](?:[01][0-9]|2[0-3]):[0-5][0-9]))$`)
var otherClock = regexp.MustCompile(`(?i)\b(?:posted|published|updated|modified|posting date|publication date|advertised on)\b`)

// FallbackLanding proves the current row, independently of the shared
// address. The store must still reproduce its content and both snapshots.
func (r JSONReview) FallbackLanding(p platform.Posting, endpoint, landing string) bool {
	id := p.SourceJobID
	if !r.cleanLanding || !r.fallback[id] || r.ambiguous[id] || !r.Direct(id) ||
		endpoint != r.endpoint || landing != r.landing || !p.SharedApply || p.ApplyURL != landing || p.RequisitionID != "" ||
		strings.Trim(id, "0123456789") == "" || strings.Trim(id, "abcdefABCDEF") == "" {
		return false
	}
	title := strings.Join(normWords(p.Title), "")
	if title == "" || strings.Contains(strings.ToLower(id), title) || strings.Contains(title, strings.ToLower(id)) {
		return false
	}
	var keys, titles, locations, descriptions, clocks int
	for k, v := range r.byID[id] {
		s, ok := v.(string)
		if k == "createdat" || slices.Contains(postingFields, k) || slices.Contains(originalFields, k) {
			if !ok {
				s = directValue(v)
			}
			if !fallbackClock.MatchString(s) || strings.HasSuffix(s, "-00:00") {
				return false
			}
			clocks++
			continue
		}
		if !ok || s != strings.TrimSpace(s) || isPlaceholder(s) {
			return false
		}
		switch k {
		case "id", "jobid", "postingid":
			keys++
		case "title", "jobtitle":
			if s != p.Title || otherClock.MatchString(s) {
				return false
			}
			titles++
		case "location", "joblocation", "city":
			if len(splitLocations(s)) == 0 {
				return false
			}
			locations++
		case "description", "jobdescription":
			if otherClock.MatchString(htmltext.ToText(s)) {
				return false
			}
			descriptions++
		case "country", "department", "employmenttype", "experience":
		default:
			return false
		}
	}
	return keys == 1 && titles == 1 && locations == 1 && descriptions == 1 && clocks == 1 && r.LandingInstant(p)
}
