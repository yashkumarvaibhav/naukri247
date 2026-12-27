package platform

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DateFact is display evidence. Only an absolute posted fact has a
// corresponding PostedAt. Never reconstruct a timestamp from Date.
type DateFact struct {
	Creation    bool   `json:"creation,omitempty"`
	Kind        string `json:"kind"`
	Source      string `json:"source"`
	Date        string `json:"date"`
	Precision   string `json:"precision"`
	Approximate bool   `json:"approximate"`
	ObservedAt  string `json:"observed_at,omitempty"`
}

type postingAge struct {
	source, unit string
	observed     time.Time
	count        int
	bound        bool
}

var agePattern = regexp.MustCompile(`(?i)^(today|yesterday|([0-9]{1,4})(\+?) (minute|hour|day|week|month|year)s? ago)$`)
var labelledAge = regexp.MustCompile(`(?i)^` + publicationLabel + `(?:\s*[:–—-]\s*|\s+)(.+)$`)
var titleFact = regexp.MustCompile(`(?:^|\s+[|·•–—-]\s+|\s+[([])(?i:(?:job )?(?:posted|published|date posted|posting date|advertised on)\b[^|·•)\]]+)[)\]]?$`)
var india = time.FixedZone("IST", 19800)

func (p *Posting) offerAge(a postingAge) {
	if a.unit == "" {
		return
	}
	if p.age.unit != "" && (p.age.count != a.count || p.age.unit != a.unit || p.age.bound != a.bound) {
		p.ageConflict = true
		return
	}
	if p.age.unit == "" {
		p.age = a
	}
}

func (p *Posting) relative(source, raw string) {
	m := agePattern.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return
	}
	a := postingAge{observed: time.Now(), source: source, unit: strings.ToLower(m[4]), bound: m[3] == "+"}
	if a.unit == "" {
		a.unit = "day"
		if strings.EqualFold(m[1], "yesterday") {
			a.count = 1
		}
	} else {
		a.count, _ = strconv.Atoi(m[2])
	}
	if a.count > map[string]int{"minute": 59, "hour": 23, "day": 3650, "week": 520, "month": 120, "year": 10}[a.unit] || a.bound && a.count == 0 {
		return
	}
	p.offerAge(a)
}

func (a postingAge) fact(observed time.Time) *DateFact {
	if observed.IsZero() || a.unit == "" {
		return nil
	}
	t := observed.In(india)
	precision, layout := "day", time.DateOnly
	switch a.unit {
	case "minute":
		t = t.Add(-time.Duration(a.count) * time.Minute)
	case "hour":
		t = t.Add(-time.Duration(a.count) * time.Hour)
	case "day":
		t = t.AddDate(0, 0, -a.count)
	case "week":
		t = t.AddDate(0, 0, -7*a.count)
		precision = "week"
	case "month":
		// Use the displayed month, avoiding AddDate's end-of-month overflow.
		t = time.Date(t.Year(), t.Month()-time.Month(a.count), 1, 0, 0, 0, 0, india)
		precision, layout = "month", "2006-01"
	case "year":
		t = t.AddDate(-a.count, 0, 0)
		precision, layout = "year", "2006"
	}
	kind := "posted"
	if a.bound {
		kind = "online_since"
	}
	return &DateFact{Kind: kind, Source: a.source, Date: t.Format(layout), Precision: precision, Approximate: true, ObservedAt: observed.UTC().Format(time.RFC3339Nano)}
}

// Observation returns the first time the reader encountered an age. A
// bounded page pass can cross midnight before reaching storage.
func (p Posting) Observation() time.Time {
	if !p.age.observed.IsZero() {
		return p.age.observed
	}
	return time.Now()
}

// ResolveDate runs once on the job-local input, before any cached text is
// substituted. A zero observation expressly disables relative recovery.
func (p *Posting) ResolveDate(observed time.Time) *DateFact {
	if p.DateConflict {
		return nil
	}
	if p.PostedAt == nil || creationEvidence(p.DateEvidence) {
		var fallback Posting
		if title := titleFact.FindString(p.Title); title != "" {
			fallback.labelLines(strings.Trim(title, " |·•–—-()[]"), "title.label")
		}
		if !p.SharedApply && !p.ScopedDates {
			fallback.labelLines(p.DescriptionPlain, "text.label")
		}
		// Two inconsistent text fallbacks alone cannot prove a repost.
		if strings.HasSuffix(fallback.DateEvidence, "+reposted") {
			if p.PostedAt == nil {
				p.DateConflict = true
			}
		} else {
			p.MergeDate(fallback)
		}
	}
	if p.DateConflict {
		return nil
	}
	if p.PostedAt == nil {
		if p.ageConflict {
			p.DateConflict = true
			return nil
		}
		return p.age.fact(observed)
	}
	precision := p.datePrecision
	if precision == "" {
		precision = "unknown"
		if p.DateEvidence == "teamtailor.pubDate" {
			precision = "instant"
		}
	}
	day := p.PostedAt.In(india).Format(time.DateOnly)
	if precision == "day" {
		day = p.PostedAt.Format(time.DateOnly)
	}
	return &DateFact{Kind: "posted", Creation: creationEvidence(p.DateEvidence), Source: p.DateEvidence, Date: day, Precision: precision}
}
