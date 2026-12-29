package careerpage

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// The ordinary decoder keeps the last occurrence of an object member.
// Refuse landing-page proof for an ambiguous response, even if the last
// value looks convincing. Only the opt-in review requests this check.
func (r JSONReview) uniqueMembers(body []byte) bool {
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	var value func(int) bool
	value = func(depth int) bool {
		t, err := d.Token()
		if err != nil || depth > 64 {
			return false
		}
		switch t {
		case json.Delim('{'):
			seen := make(map[string]bool)
			for d.More() {
				key, err := d.Token()
				k, ok := key.(string)
				if err != nil || !ok || seen[k] || !value(depth+1) {
					return false
				}
				seen[k] = true
			}
		case json.Delim('['):
			for d.More() {
				if !value(depth + 1) {
					return false
				}
			}
		default:
			// A secondary UUID anywhere in the response can veto a bulk
			// proof, even inside an ignored wrapper or a rejected row.
			if s, ok := t.(string); ok && len(r.uuidClaims) != 0 {
				key := compactUUID(s)
				if _, selected := r.uuidClaims[key]; selected {
					r.uuidClaims[key]++
				}
			}
			return true
		}
		_, err = d.Token()
		return err == nil
	}
	return value(0)
}

func directValue(v any) string {
	switch v.(type) {
	case string, json.Number:
		return scalar(v)
	}
	return ""
}

// Be conservative about publisher keys. Accept numeric IDs, short codes
// with a numeric component and UUIDs, never a URL or a generated digest.
var publisherKey = regexp.MustCompile(`(?i)^(?:(?:[a-z]{1,12}[-_]?)?[0-9]{1,20}|[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12})$`)

func independentKey(key, title string) bool {
	compact := func(s string) string { return strings.Join(normWords(s), "") }
	return publisherKey.MatchString(key) && strings.Trim(key, "0") != "" &&
		!strings.Contains(compact(key), compact(title))
}

// LandingRequisition requires a publisher ID in addition to a separate
// requisition field. Don't let the reader's base-URL fallback hide an
// absent, malformed or merely normalization-equivalent application link.
func (r JSONReview) LandingRequisition(p platform.Posting, landing string) string {
	id := p.SourceJobID
	f := r.byID[id]
	if !r.cleanLanding || !p.SharedApply || p.ApplyURL != landing || !r.Direct(id) ||
		r.ambiguous[id] || !independentKey(id, p.Title) {
		return ""
	}
	req := directValue(f["requisitionid"])
	if isPlaceholder(req) || req == id || req == "0" || strings.ContainsAny(req, "/:") {
		return ""
	}
	for _, key := range idFields {
		if key != "requisitionid" && f[key] != nil && directValue(f[key]) != id {
			return ""
		}
	}
	found := false
	for _, key := range addressFields {
		if f[key] != nil {
			if directValue(f[key]) != landing {
				return ""
			}
			found = true
		}
	}
	if !found {
		return ""
	}
	return req
}

// PostgreSQL stores microseconds. Reject fractional input that the time
// parser could silently truncate before the exact comparison.
var excessFraction = regexp.MustCompile(`[.,][0-9]{6}[0-9]*[1-9]`)

// A single scalar clock must account for the winning evidence itself.
// A second field, including an invalid or weaker one, needs manual review.
func (r JSONReview) LandingInstant(p platform.Posting) bool {
	f := r.byID[p.SourceJobID]
	if p.PostedAt == nil || p.LegacyDate != nil ||
		f.first("updatedat", "updated", "updatedon", "modifiedat", "modified", "lastmodified", "lastupdated") != "" {
		return false
	}
	found := false
	for _, names := range [][]string{originalFields, postingFields, {"createdat"}} {
		for _, k := range names {
			if f[k] == nil {
				continue
			}
			raw := directValue(f[k])
			if excessFraction.MatchString(raw) {
				return false
			}
			stamp := platform.PublicationTime(raw)
			source := strings.TrimPrefix(p.DateEvidence, "original.")
			if k == "createdat" {
				k = "careerpage.createdAt"
			}
			if found || stamp == nil || !stamp.Equal(*p.PostedAt) || source != k {
				return false
			}
			found = true
		}
	}
	return found
}
