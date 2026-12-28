package careerpage

import (
	"crypto/sha256"
	"encoding/json"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// JSONReview records the winning list before distinct removes duplicates.
// Count even rejected records that claim the same ID. Never treat a generated
// hash or a URL fallback as a publisher-issued identifier.
type JSONReview struct {
	Selected map[string]bool
	Digest   [sha256.Size]byte
	byID     map[string]fields
}

func (r *JSONReview) capture(body []byte, selected []any) {
	r.Digest = sha256.Sum256(body)
	r.byID = make(map[string]fields)
	for _, v := range selected {
		m, ok := v.(map[string]any)
		if !ok {
			continue
		}
		f := jobFields(m)
		id := f.first(idFields...)
		if !r.Selected[id] || isPlaceholder(id) {
			continue
		}
		if _, exists := r.byID[id]; exists {
			r.byID[id] = nil
			continue
		}
		r.byID[id] = f
	}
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
