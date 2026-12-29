package careerpage

import (
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var uuidV4 = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var bulkSlug = regexp.MustCompile(`^[A-Za-z0-9]+(?:[-_][A-Za-z0-9]+)*$`)

func compactUUID(s string) string {
	s = strings.TrimSpace(s)
	if len(s) != 36 && len(s) != 32 {
		return ""
	}
	return strings.ToLower(strings.ReplaceAll(s, "-", ""))
}

// Check the raw member spellings before normalization. Even an empty
// link, unknown property, alias or wrapper breaks this closed shape.
func bulkRecord(m map[string]any, id string) bool {
	if !uuidV4.MatchString(id) {
		return false
	}
	key := compactUUID(id)
	// Exclude constant filler disguised by the version and variant bits.
	payload := key[:12] + key[13:16] + key[17:]
	if strings.Trim(payload, payload[:1]) == "" || m["id"] != id || m["status"] != "ACTIVE" || m["isActive"] != true {
		return false
	}
	nullFields := [...]string{"closingDate", "deletedAt", "createdById"}
	textFields := [...]string{"title", "department", "location", "description", "requirements", "jobType", "slug", "benefits", "salaryRange"}
	for _, name := range nullFields {
		if value, ok := m[name]; !ok || value != nil {
			return false
		}
	}
	for _, name := range textFields {
		s, ok := m[name].(string)
		if !ok || s != strings.TrimSpace(s) || isPlaceholder(s) || strings.ContainsAny(s, "\x00\uFFFD") {
			return false
		}
		plain := htmltext.ToText(s)
		words := strings.Join(normWords(plain), "")
		if words == "" || isPlaceholder(plain) || otherClock.MatchString(plain) || strings.Contains(words, key) {
			return false
		}
		if name == "slug" && !bulkSlug.MatchString(s) || name == "location" && len(splitLocations(s)) == 0 {
			return false
		}
	}
	raw, ok := m["createdAt"].(string)
	if !ok || !strings.Contains(raw, "T") || !fallbackClock.MatchString(raw) ||
		strings.HasSuffix(raw, "-00:00") || excessFraction.MatchString(raw) {
		return false
	}
	// The four remaining required members are id, status, isActive
	// and createdAt. Compare the update literally without parsing it.
	const required = len(textFields) + len(nullFields) + 4
	if update, present := m["updatedAt"]; present {
		return len(m) == required+1 && update == raw
	}
	return len(m) == required
}

// BulkCreation only proves a candidate. The store must verify the retained
// posting and both snapshots, then require a full employer-day cohort.
func (r JSONReview) BulkCreation(p platform.Posting, endpoint, landing string) bool {
	id := p.SourceJobID
	if !r.cleanLanding || !r.bulkRows[id] || r.uuidClaims[compactUUID(id)] != 1 ||
		!r.Direct(id) || r.ambiguous[id] || r.endpoint != endpoint || r.landing != landing ||
		!p.SharedApply || p.ApplyURL != landing || p.RequisitionID != "" ||
		p.DateConflict || p.LegacyDate != nil || p.PostedAt == nil || p.DateEvidence != "careerpage.createdAt" ||
		!independentKey(id, p.Title) || r.byID[id]["title"] != p.Title {
		return false
	}
	stamp := platform.PublicationTime(r.byID[id].first("createdat"))
	return stamp != nil && stamp.Equal(*p.PostedAt)
}
