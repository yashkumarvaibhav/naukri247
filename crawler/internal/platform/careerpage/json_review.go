package careerpage

import (
	"crypto/sha256"
	"encoding/json"
	"reflect"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// JSONReview records the winning list before distinct removes duplicates.
// Count even rejected records that claim the same ID. Never treat a generated
// hash or a URL fallback as a publisher-issued identifier.
type JSONReview struct {
	Selected          map[string]bool
	CheckLanding      bool
	cleanLanding      bool
	Digest            [sha256.Size]byte
	byID              map[string]fields
	ambiguous         map[string]bool
	endpoint, landing string
	fallback          map[string]bool
	bulkRows          map[string]bool
	uuidClaims        map[string]int
}

func (r *JSONReview) capture(body []byte, selected []any, posts []platform.Posting, endpoint, landing string) {
	r.endpoint, r.landing = endpoint, landing
	r.fallback = make(map[string]bool)
	r.Digest = sha256.Sum256(body)
	r.bulkRows = make(map[string]bool)
	r.uuidClaims = make(map[string]int)
	if r.CheckLanding {
		for id := range r.Selected {
			if uuidV4.MatchString(id) {
				r.uuidClaims[compactUUID(id)] = 0
			}
		}
	}
	r.cleanLanding = r.CheckLanding && r.uniqueMembers(body)
	r.byID = make(map[string]fields)
	r.ambiguous = make(map[string]bool)
	for _, v := range selected {
		m, ok := v.(map[string]any)
		if !ok {
			continue
		}
		f := jobFields(m)
		id := f.first(idFields...)
		if r.cleanLanding {
			r.captureFallback(m, f, id)
		}
		if !r.Selected[id] || isPlaceholder(id) {
			continue
		}
		if _, exists := r.byID[id]; exists {
			r.byID[id] = nil
			continue
		}
		r.byID[id] = f
		if r.cleanLanding && len(r.uuidClaims) != 0 {
			r.bulkRows[id] = bulkRecord(m, id)
		}
		// The normal reader flattens wrappers and normalizes key spellings.
		// A different value hidden by either operation invalidates proof.
		r.ambiguous[id] = shadowed(m, f)
		for _, key := range jobWrappers {
			if nested, ok := m[key].(map[string]any); ok && shadowed(nested, f) {
				r.ambiguous[id] = true
			}
		}
	}
	// A derived key colliding with a direct ID also makes that ID unsafe.
	seen := make(map[string]bool)
	for _, p := range posts {
		if id := p.SourceJobID; r.Selected[id] {
			if seen[id] {
				r.byID[id] = nil
			}
			seen[id] = true
		}
	}
}

func shadowed(m map[string]any, f fields) bool {
	for k, v := range m {
		if !reflect.DeepEqual(v, f[fieldName(k)]) {
			return true
		}
	}
	return false
}

func (r JSONReview) Duplicate(id string) bool {
	f, found := r.byID[id]
	return found && f == nil
}

func (r JSONReview) Direct(id string) bool {
	f := r.byID[id]
	for _, k := range idFields {
		if scalar(f[k]) != "" {
			switch f[k].(type) {
			case string, json.Number:
				return true
			}
			return false
		}
	}
	return false
}

// Ordinary crawling can retain the earliest repost. Partial recovery needs
// concordant evidence, including clocks that differ within a single day.
func (r JSONReview) Conflict(p platform.Posting) bool {
	if r.ambiguous[p.SourceJobID] {
		return true
	}
	f := r.byID[p.SourceJobID]
	for _, names := range [][]string{originalFields, postingFields} {
		for _, key := range names {
			if t := platform.PublicationTime(f.first(key)); t != nil && p.PostedAt != nil && !t.Equal(*p.PostedAt) {
				return true
			}
		}
	}
	return false
}
