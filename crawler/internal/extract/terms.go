package extract

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

func bond(text string) (*int16, *int32) {
	if noBond.MatchString(text) {
		v := int16(0)
		return &v, nil
	}
	if m := bondRe.FindStringSubmatch(text); m != nil {
		raw := m[1]
		if raw == "" && len(m) > 2 {
			raw = m[2]
		}
		n := wordNumber(raw)
		if n > 0 && n <= 5 {
			v := int16(n * 12)
			return &v, bondAmount(text)
		}
	}
	return nil, bondAmount(text)
}

func bondAmount(text string) *int32 {
	m := bondAmt.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	raw = strings.ReplaceAll(raw, ",", "")
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 || n > 2_000_000_000 {
		return nil
	}
	v := int32(n) // #nosec G109 G115 -- n is limited to 1..2e9, which fits in int32.
	return &v
}

func wordNumber(s string) int {
	switch strings.ToLower(s) {
	case "one":
		return 1
	case "two":
		return 2
	case "three":
		return 3
	case "four":
		return 4
	case "five":
		return 5
	default:
		n, _ := strconv.Atoi(s)
		return n
	}
}

var (
	noBond  = regexp.MustCompile(`(?i)\bno bond\b|\bwithout any bond\b`)
	bondRe  = regexp.MustCompile(`(?i)\b(one|two|three|four|five|\d+)\s*-?\s*years?\s+(?:of\s+)?(?:service agreement|bond)\b|\b(?:service agreement|bond)\s+of\s+(one|two|three|four|five|\d+)\s*-?\s*years?\b`)
	bondAmt = regexp.MustCompile(`(?i)(?:bond|service agreement)[^.]{0,40}?(?:₹|rs\.?|inr)\s*([\d,]+)|(?:₹|rs\.?|inr)\s*([\d,]+)[^.]{0,24}?bond`)
)

func agency(text string) (bool, string) {
	if agencyHigh.MatchString(text) {
		return true, "high"
	}
	if agencyMed.MatchString(text) {
		return true, "medium"
	}
	return false, ""
}

var (
	agencyHigh = regexp.MustCompile(`(?i)\bour client\b|\bon behalf of\b|\brecruitment agency\b|\bstaffing (?:partner|agency|firm)\b`)
	agencyMed  = regexp.MustCompile(`(?i)\bleading mnc\b|\ba leading (?:mnc|client|organization)\b`)
)

func dates(text string) (*time.Time, *time.Time) {
	apply := firstDate(text, applyRe)
	start := firstDate(text, startRe)
	return apply, start
}

func firstDate(text string, re *regexp.Regexp) *time.Time {
	m := re.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	raw := ""
	for i := 1; i < len(m); i++ {
		if strings.TrimSpace(m[i]) != "" {
			raw = strings.TrimSpace(m[i])
			break
		}
	}
	if t, ok := parseDate(raw); ok {
		return &t
	}
	return nil
}

var (
	applyRe = regexp.MustCompile(`(?i)(?:apply by|last date(?: to apply)?|closes on|valid through)\s*:?\s*(\d{1,2}\s+[A-Za-z]+\s+20\d{2}|\d{4}-\d{2}-\d{2})`)
	startRe = regexp.MustCompile(`(?i)(?:date of joining|joining date|start date)\s*:?\s*(\d{1,2}\s+[A-Za-z]+\s+20\d{2}|\d{4}-\d{2}-\d{2})`)
	months  = map[string]time.Month{
		"january": time.January, "jan": time.January,
		"february": time.February, "feb": time.February,
		"march": time.March, "mar": time.March,
		"april": time.April, "apr": time.April,
		"may":  time.May,
		"june": time.June, "jun": time.June,
		"july": time.July, "jul": time.July,
		"august": time.August, "aug": time.August,
		"september": time.September, "sep": time.September, "sept": time.September,
		"october": time.October, "oct": time.October,
		"november": time.November, "nov": time.November,
		"december": time.December, "dec": time.December,
	}
)

func parseDate(raw string) (time.Time, bool) {
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t, true
	}
	parts := strings.Fields(raw)
	if len(parts) != 3 {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(parts[0])
	if err != nil || day < 1 || day > 31 {
		return time.Time{}, false
	}
	mon, ok := months[strings.ToLower(parts[1])]
	if !ok {
		return time.Time{}, false
	}
	year, err := strconv.Atoi(parts[2])
	if err != nil {
		return time.Time{}, false
	}
	t := time.Date(year, mon, day, 0, 0, 0, 0, time.UTC)
	if t.Day() != day {
		return time.Time{}, false
	}
	return t, true
}
