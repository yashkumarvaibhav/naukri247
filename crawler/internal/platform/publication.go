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
	for _, format := range []string{"2006-01-02T15:04:05-0700", "2006-01-02 15:04:05 -0700", "2006-01-02 15:04:05Z07:00", "2006/01/02", "2 Jan 2006", "2 January 2006", "Jan 2, 2006", "January 2, 2006", "2-Jan-2006", "2-January-2006", time.RFC1123Z, "Mon, 02 Jan 2006 15:04:05 GMT"} {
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

// OfferDate combines evidence only within a single identified vacancy.
// Prefer explicitly original publication. Contradictory days at the same
// priority remain unresolved, including when a third value repeats one.
func (p *Posting) OfferDate(kind, raw string) {
	t := PublicationTime(raw)
	if t == nil {
		return
	}
	original := strings.HasPrefix(kind, "original.")
	if original != strings.HasPrefix(p.DateEvidence, "original.") {
		if !original {
			return
		}
		p.PostedAt = nil
		p.DateConflict = false
	}
	if p.DateConflict {
		return
	}
	if p.PostedAt != nil {
		if p.PostedAt.Equal(*t) || p.PostedAt.Format(time.DateOnly) == t.Format(time.DateOnly) {
			return
		}
		p.PostedAt = nil
		p.DateConflict = true
		p.DateEvidence += "+" + kind
		return
	}
	p.PostedAt = t
	p.DateEvidence = kind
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
