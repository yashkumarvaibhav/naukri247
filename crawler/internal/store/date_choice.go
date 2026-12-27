package store

import (
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func sameFact(a, b *platform.DateFact) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// Preserve raw dates on omissions, unsupported creation evidence and ages.
// A newly verified explicit posting wins over a creation-only fallback.
// On ties do not rewrite the original observation anchor.
func chooseDate(old *time.Time, prior *platform.DateFact, next *time.Time, fact *platform.DateFact) (*time.Time, *platform.DateFact) {
	if next == nil {
		if old != nil || fact == nil || prior != nil && prior.Date <= fact.Date {
			return old, prior
		}
		return nil, fact
	}
	if old == nil {
		return next, fact
	}
	if sameDate(old, next) {
		if prior == nil || prior.Creation && fact != nil && !fact.Creation {
			return old, fact
		}
		return old, prior
	}
	if fact == nil || fact.Creation && (prior == nil || !prior.Creation) {
		return old, prior
	}
	if next.Before(*old) || prior != nil && prior.Creation && !fact.Creation && !laterDay(next, *old) {
		return next, fact
	}
	return old, prior
}

func dateAllowed(at *time.Time, f *platform.DateFact, first, now time.Time, ashby bool) bool {
	if f == nil {
		return false
	}
	if f.Approximate {
		return at == nil && f.Date != "" && f.Date <= first.In(indiaDay).Format(time.DateOnly) && f.Date <= now.In(indiaDay).Format(time.DateOnly)
	}
	if at == nil || platform.Publication(*at) == nil || laterDay(at, now) || f.Precision != "day" && at.After(now) {
		return false
	}
	if ashby && !f.Creation && f.Source == "ashby.publishedAt" && laterDay(at, first) {
		// Retain 302ecc5's raw last-publication stamp for compatibility.
		// The companion view excludes late stamps from all date eligibility.
		return true
	}
	if f.Precision == "instant" {
		return !at.After(first)
	}
	return !laterDay(at, first)
}

func (p *Posting) resolveSource(name string, ex existingSource, now time.Time) {
	first := ex.FirstSeen
	if first.IsZero() {
		first = now
	}
	if p.DateFact == nil && p.PostedAt != nil {
		p.DateFact = &platform.DateFact{Kind: "posted", Date: p.PostedAt.UTC().Format(time.DateOnly), Precision: "unknown", Source: name + ".publication"}
	}
	if !dateAllowed(p.PostedAt, p.DateFact, first, now, name == platform.Ashby && p.Republication) {
		p.PostedAt, p.DateFact = nil, nil
	}
	p.PostedAt, p.DateFact = chooseDate(ex.SourceDate, ex.SourceFact, p.PostedAt, p.DateFact)
}
