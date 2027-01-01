package store

import (
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func sameFact(a, b *platform.DateFact) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// The +reposted suffix records multiple explicit days. A first-publication
// field still proves the original even when a later publication was also seen.
// A last-publication field alone cannot move established evidence forward.
func mayBeRepost(f *platform.DateFact) bool {
	if f == nil || strings.HasPrefix(f.Source, "original.") {
		return false
	}
	return f.Source == "ashby.publishedAt" || strings.HasSuffix(f.Source, "+reposted")
}

// First-seen facts are private legacy exclusions. Keep the raw timestamp
// for comparison and undo, but never let it outvote a verified publication.
func excludedLegacy(f *platform.DateFact) bool {
	return f != nil && f.Kind == "first_seen"
}

func knownEdit(f *platform.DateFact) bool {
	return excludedLegacy(f) && (f.Source == "legacy.greenhouse.updated_at" || f.Source == "legacy.careerpage.edit")
}

// Preserve raw dates on omissions, unsupported creation evidence and ages.
// A newly verified explicit posting wins over a creation-only fallback.
// On ties do not rewrite the original observation anchor.
func chooseDate(old *time.Time, prior *platform.DateFact, next *time.Time, fact *platform.DateFact) (*time.Time, *platform.DateFact) {
	if excludedLegacy(fact) {
		// A sibling's excluded source timestamp cannot replace any canonical
		// date, including a separately supported legacy date on the same day.
		return old, prior
	}
	// A literal label can fill an excluded Workday estimate even when
	// later than that estimate. resolveSource already checked first sight.
	if next != nil && fact != nil && fact.Kind == "posted" && fact.Precision == "day" &&
		(fact.Source == "text.label" || fact.Source == "label" || fact.Source == "original.label") {
		if prior != nil && (prior.Kind == "online_since" || excludedLegacy(prior) && prior.Source == "legacy.workday.postedOn") {
			return next, fact
		}
		if old != nil && !excludedLegacy(prior) && (prior == nil || !prior.Creation) {
			return old, prior
		}
	}
	if excludedLegacy(prior) {
		if next == nil || fact == nil || fact.Approximate || mayBeRepost(fact) {
			return old, prior
		}
		if knownEdit(prior) || old == nil || !next.After(*old) || strings.HasPrefix(fact.Source, "original.") {
			return next, fact
		}
		return old, prior
	}
	if next == nil {
		if old != nil || fact == nil || prior != nil && prior.Date <= fact.Date {
			return old, prior
		}
		return nil, fact
	}
	if old == nil {
		return next, fact
	}
	// A repeat creation (even a changed clock) cannot turn a reviewed
	// lower bound into a posting. An independent publication can still win.
	if prior != nil && prior.Creation && prior.Kind == "online_since" && fact != nil && fact.Creation {
		return old, prior
	}
	if sameDate(old, next) {
		if prior == nil || fact != nil && !fact.Creation && (prior.Creation ||
			strings.HasPrefix(fact.Source, "original.") && !strings.HasPrefix(prior.Source, "original.")) {
			return old, fact
		}
		return old, prior
	}
	// An earlier stored creation prevents an ambiguous repost from advancing
	// the job. Conversely, a creation-only refresh must never demote a
	// verified posting, even when we observed multiple publication days.
	if prior != nil && prior.Creation && mayBeRepost(fact) && next.After(*old) {
		return old, prior
	}
	if fact == nil || fact.Creation && (prior == nil || !prior.Creation) {
		return old, prior
	}
	if next.Before(*old) || prior != nil && prior.Creation && !fact.Creation {
		return next, fact
	}
	return old, prior
}

func dateAllowed(at *time.Time, f *platform.DateFact, first, now time.Time, ashby bool) bool {
	if f == nil {
		return false
	}
	if !f.Approximate && (f.Precision == "month" || f.Precision == "year") {
		layout := "2006-01"
		if f.Precision == "year" {
			layout = "2006"
		}
		v, err := time.Parse(layout, f.Date)
		return err == nil && platform.Publication(v) != nil && at == nil && f.Kind == "posted" &&
			f.Date <= first.In(indiaDay).Format(layout) && f.Date <= now.In(indiaDay).Format(layout)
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

// An exact comparison can resolve a withheld JSON date even when the
// authentic publication is later. Never reinterpret a confirmed posting.
func (p Posting) comparedFact(old *time.Time, prior *platform.DateFact) *platform.DateFact {
	if !excludedLegacy(prior) || p.LegacyDate == nil || !sameDate(old, p.LegacyDate) || p.PostedAt == nil ||
		p.DateFact == nil || excludedLegacy(p.DateFact) || p.DateFact.Approximate || mayBeRepost(p.DateFact) {
		return prior
	}
	switch prior.Source {
	case "legacy.careerpage.json":
		return &platform.DateFact{Kind: "first_seen", Source: "legacy.careerpage.edit"}
	case "legacy.greenhouse.review":
		return &platform.DateFact{Kind: "first_seen", Source: "legacy.greenhouse.updated_at"}
	}
	return prior
}

// A bare Workday clock is indistinguishable from b040d92's observation
// minus an age. Only the reader's absolute field can verify such a stamp.
// Ages and periods have no stamp and follow the normal observation guards.
func unprovedWorkdayClock(name string, at *time.Time, f *platform.DateFact) bool {
	return name == platform.Workday && at != nil && (f == nil || f.Source == "" ||
		f.Kind != "posted" || f.Precision != "day" && f.Precision != "instant")
}

func (p *Posting) resolveSource(name string, ex existingSource, now time.Time) {
	first := ex.FirstSeen
	if first.IsZero() {
		first = now
	}
	if unprovedWorkdayClock(name, p.PostedAt, p.DateFact) {
		p.PostedAt, p.DateFact = nil, nil
	} else if p.DateFact == nil && p.PostedAt != nil {
		p.DateFact = &platform.DateFact{Kind: "posted", Date: p.PostedAt.In(indiaDay).Format(time.DateOnly), Precision: "unknown", Source: name + ".publication"}
	}
	if !dateAllowed(p.PostedAt, p.DateFact, first, now, name == platform.Ashby && p.Republication) {
		p.PostedAt, p.DateFact = nil, nil
	}
	// The predecessor may have a canonical date but no source fields
	// (pre-045). Use the retained title in that case, just as preview does.
	title := ex.SourceTitle
	if name == platform.Workday && title == "" {
		title = ex.Title
	}
	if (excludedLegacy(ex.SourceFact) || name == platform.Workday) && (title != "" && titleKey(p.Title) != titleKey(title) ||
		ex.Req != "" && p.RequisitionID != "" && ex.Req != p.RequisitionID) {
		p.PostedAt, p.DateFact = ex.SourceDate, ex.SourceFact
		return
	}
	p.PostedAt, p.DateFact = chooseDate(ex.SourceDate, p.comparedFact(ex.SourceDate, ex.SourceFact), p.PostedAt, p.DateFact)
}
