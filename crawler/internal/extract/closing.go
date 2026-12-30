package extract

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	closingLabel   = regexp.MustCompile(`(?i)\b(?:apply\s+(?:by|before)|last\s+date(?:\s+(?:to\s+apply|for\s+applications?))?|applications?\s+deadline|(?:applications?\s+)?clos(?:e|es)(?:\s+on)?|closing\s+date|valid\s+through)\b[ \t]*[:–—-]?\s*`)
	foreignClosing = regexp.MustCompile(`(?i)\b(?:(?:financial|fiscal)\s+year|event|project|contract|registration|webinar|conference|tender|offer|visa|(?:other|another|all|related|similar|different)\s+(?:jobs?|roles?|vacanc(?:y|ies)|positions?|openings?)|careers?\s+(?:page|site|portal)|(?:hiring|recruitment|campus)\s+drive)\b`)
	thisJob        = regexp.MustCompile(`(?i)\bthis\s+(?:job|position|opening|role|vacancy)\b`)
	// Capture all three tokens so a numeric witness must use both the
	// same separator and the same year width as the deadline.
	numberDate = regexp.MustCompile(`\b(\d{1,2})([./-])(\d{1,2})([./-])(20\d\d|\d\d)\b`)
	wordDate   = regexp.MustCompile(`(?i)^([a-z]+|\d{1,2}(?:st|nd|rd|th)?)[\s./-]+([a-z]+|\d{1,2}(?:st|nd|rd|th)?),?[\s./-]+(20\d\d|\d\d)\b`)
	isoClosing = regexp.MustCompile(`^20\d\d-\d\d-\d\d\b`)
)

// IndiaDay represents a civil date as UTC midnight for PostgreSQL date.
func IndiaDay(stamp time.Time) time.Time {
	y, m, d := stamp.UTC().Add(5*time.Hour + 30*time.Minute).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func closingDate(text string, posted *time.Time, now time.Time) *time.Time {
	var latest *time.Time
	for _, span := range closingLabel.FindAllStringIndex(text, -1) {
		before := text[max(0, span[0]-120):span[0]]
		if foreignClosing.MatchString(before) && !thisJob.MatchString(before) {
			continue
		}
		raw := text[span[1]:]
		d, n := readClosing(raw, text)
		if n == 0 {
			continue
		}
		after := raw[n:min(len(raw), n+70)]
		if i := strings.IndexAny(after, ".;\n"); i >= 0 {
			after = after[:i]
		}
		if foreignClosing.MatchString(after) {
			continue
		}
		// An unresolved extension cannot safely be shortened to an older date.
		if d.IsZero() || d.After(IndiaDay(now).AddDate(2, 0, 0)) {
			return nil
		}
		if posted != nil && d.Before(IndiaDay(*posted)) {
			continue
		}
		if latest == nil || d.After(*latest) {
			latest = &d
		}
	}
	return latest
}

func readClosing(raw, text string) (time.Time, int) {
	if iso := isoClosing.FindString(raw); iso != "" {
		d, _ := time.Parse(time.DateOnly, iso)
		return d, len(iso)
	}
	if m := wordDate.FindStringSubmatch(raw); m != nil {
		month, day := months[strings.ToLower(m[2])], strings.ToLower(m[1])
		if month == 0 {
			month, day = months[day], strings.ToLower(m[2])
		}
		digits := strings.TrimRight(day, "stndrh")
		n, _ := strconv.Atoi(digits)
		if day != digits {
			suffix := "th"
			switch n {
			case 1, 21, 31:
				suffix = "st"
			case 2, 22:
				suffix = "nd"
			case 3, 23:
				suffix = "rd"
			}
			if day != digits+suffix {
				return time.Time{}, len(m[0])
			}
		}
		return closingCalendar(n, int(month), m[3]), len(m[0])
	}
	if len(raw) == 0 || raw[0] < '0' || raw[0] > '9' {
		return time.Time{}, 0
	}
	m := numberDate.FindStringSubmatch(raw[:min(len(raw), 11)])
	if m == nil || !strings.HasPrefix(raw, m[0]) || m[2] != m[4] {
		return time.Time{}, 0
	}
	a, b := numericChoices(m)
	if a.IsZero() || a.Equal(b) {
		return b, len(m[0])
	}
	if b.IsZero() {
		return a, len(m[0])
	}
	var dayFirst, monthFirst bool
	for _, other := range numberDate.FindAllStringSubmatch(text, -1) {
		if other[2] != m[2] || other[4] != m[4] || len(other[5]) != len(m[5]) {
			continue
		}
		x, y := numericChoices(other)
		dayFirst = dayFirst || !x.IsZero() && y.IsZero()
		monthFirst = monthFirst || !y.IsZero() && x.IsZero()
	}
	if dayFirst == monthFirst {
		return time.Time{}, len(m[0])
	}
	if dayFirst {
		return a, len(m[0])
	}
	return b, len(m[0])
}

func numericChoices(m []string) (time.Time, time.Time) {
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[3])
	return closingCalendar(a, b, m[5]), closingCalendar(b, a, m[5])
}

func closingCalendar(day, month int, year string) time.Time {
	y, _ := strconv.Atoi(year)
	if len(year) == 2 {
		y += 2000
	}
	d := time.Date(y, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if int(d.Month()) != month || d.Day() != day {
		return time.Time{}
	}
	return d
}
