package roles

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"slices"
	"strings"
)

// Token IDs keep the fitted vocabularies free of source text.
func tokenID(word string) string {
	h := sha256.Sum256([]byte(word))
	return hex.EncodeToString(h[:8])
}

type technicalFit struct {
	Vector       []float64
	Words        map[string][2]float64 // inverse document frequency and coefficient
	Base, Cutoff float64
}

// Only the description prefix common to the training export and stored job
// counts. Repeated terms contribute once, in stable token ID order.
func (f *technicalFit) lead(job *Features) float64 {
	text := *job.UnsureText
	n := 0
	for i := range text {
		if n == 6000 {
			text = text[:i]
			break
		}
		n++
	}
	if text == "" {
		return -1
	}
	seen := make(map[string]bool)
	var ids []string
	for word := range strings.FieldsFuncSeq(strings.ToLower(text), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if seen[word] {
			continue
		}
		seen[word] = true
		id := tokenID(word)
		if _, ok := f.Words[id]; ok {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	var norm, sum float64
	for _, id := range slices.Compact(ids) {
		w := f.Words[id]
		norm += w[0] * w[0]
		sum += w[0] * w[1]
	}
	z := f.Base
	for i, x := range job.unit {
		z += x * f.Vector[i]
	}
	if norm > 0 {
		z += sum / math.Sqrt(norm)
	}
	// Express the fitted cutoff on the existing CR-6 margin scale.
	return 0.2 + (z-f.Cutoff)/10
}
