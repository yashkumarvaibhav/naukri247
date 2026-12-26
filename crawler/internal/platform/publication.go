package platform

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Publication filters placeholder years used by ATS exports. Old, real
// postings have no rolling age cutoff. Do not use this to parse expiry.
func Publication(t time.Time) *time.Time {
	if t.Year() < 1971 || t.Year() >= 2100 {
		return nil
	}
	return &t
}

// PublicationTime accepts complete days and absolute instants. Calendar-only
// inputs stay on that day in UTC. Never guess month/day order or a missing day.
func PublicationTime(raw string) *time.Time {
	s := strings.TrimSpace(raw)
	if t := ParseTime(s); t != nil {
		return Publication(*t)
	}
	if len(s) == 10 || len(s) == 13 {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
			if len(s) == 13 {
				return Publication(time.UnixMilli(n).UTC())
			}
			return Publication(time.Unix(n, 0).UTC())
		}
	}
	for _, format := range []string{"2006-01-02T15:04:05-0700", "2006-01-02 15:04:05 -0700", "2006-01-02 15:04:05Z07:00", "2006/01/02", "2 Jan 2006", "2 January 2006", "Jan 2, 2006", "January 2, 2006", "2-Jan-2006", "2-January-2006", time.RFC1123Z, time.RFC1123, "Mon, 02 Jan 2006 15:04:05 GMT"} {
		if t, err := time.Parse(format, s); err == nil {
			return Publication(t)
		}
	}
	// A timezone-free ATS datetime establishes its displayed day only.
	for _, format := range []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(format, s); err == nil {
			return Publication(t.Truncate(24 * time.Hour))
		}
	}
	return nil
}

func evidenceRank(kind string) int {
	switch {
	case strings.HasPrefix(kind, "original."):
		return 5
	case strings.HasPrefix(kind, "page."):
		return 0
	case kind == "heading.date" || kind == "lever.createdAt":
		return 1
	case kind == "label" || kind == "posted.element":
		return 2
	case strings.HasPrefix(kind, "data-") || strings.HasPrefix(kind, "itemprop.") || strings.HasPrefix(kind, "property.") || strings.HasPrefix(kind, "name."):
		return 3
	default:
		return 4
	}
}

func civilDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// OfferDate reconciles only evidence from one identified role. Two civil
// days may straddle midnight if either is date-only or offsets differ.
func (p *Posting) OfferDate(kind, raw string) {
	t := PublicationTime(raw)
	if t == nil {
		return
	}
	_, numericErr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	dayOnly := numericErr != nil && (!strings.Contains(raw, ":") || (!strings.HasSuffix(raw, "Z") && len(raw) >= 10 && !strings.ContainsAny(raw[10:], "+-") && !strings.HasSuffix(raw, "UTC") && !strings.HasSuffix(raw, "GMT")))
	rank, old := evidenceRank(kind), evidenceRank(p.DateEvidence)
	if p.PostedAt != nil || p.DateConflict {
		// Original publication takes precedence over reposts. Page timestamps
		// may only fill an otherwise unknown value.
		if rank != old && (rank == 5 || old == 5 || rank == 0 || old == 0) {
			if rank < old {
				return
			}
			p.PostedAt, p.DateConflict = nil, false
		}
	}
	if p.DateConflict {
		return
	}
	if p.PostedAt != nil {
		prev := *p.PostedAt
		delta := civilDay(*t).Sub(civilDay(prev)).Abs()
		_, a := t.Zone()
		_, b := prev.Zone()
		if !t.Equal(prev) && delta != 0 && (delta > 24*time.Hour || !p.dateOnly && !dayOnly && a == b) {
			p.PostedAt = nil
			p.DateConflict = true
			p.DateEvidence += "+" + kind
			return
		}
		earlier := civilDay(*t).Before(civilDay(prev)) || delta == 0 && t.Before(prev)
		if rank < old || rank == old && !earlier {
			return
		}
	}
	p.PostedAt, p.DateEvidence, p.dateOnly = t, kind, dayOnly
}

// MergeDate preserves day precision when moving from a list to a detail.
func (p *Posting) MergeDate(other Posting) {
	if other.DateConflict {
		if evidenceRank(other.DateEvidence) >= evidenceRank(p.DateEvidence) || p.PostedAt == nil || evidenceRank(p.DateEvidence) < 5 && evidenceRank(other.DateEvidence) > 0 {
			p.PostedAt, p.DateEvidence, p.DateConflict = nil, other.DateEvidence, true
		}
	} else if other.PostedAt != nil {
		format := time.RFC3339Nano
		if other.dateOnly {
			format = time.DateOnly
		}
		p.OfferDate(other.DateEvidence, other.PostedAt.Format(format))
	}
}

const calendarPattern = `(?:\d{4}-\d{2}-\d{2}|\d{1,2}[ -][a-z]{3,9}[ -]\d{4}|[a-z]{3,9} \d{1,2}, \d{4})`

var labelledDay = regexp.MustCompile(`(?i)^(?:job )?(originally |first )?(?:posted|published|advertised|date posted|date published|posting date|posted date|publication date|published date)(?: on)?\s*[:–-]?\s*(` + calendarPattern + `)(?:$|[ |·•,])`)

// LabelledDates takes job-local lines, never the flattened text of a board.
func (p *Posting) LabelledDates(text string) {
	for line := range strings.SplitSeq(text, "\n") {
		if m := labelledDay.FindStringSubmatch(strings.Join(strings.Fields(line), " ")); m != nil {
			kind := "label"
			if m[1] != "" {
				kind = "original.label"
			}
			p.OfferDate(kind, m[2])
		}
	}
}
