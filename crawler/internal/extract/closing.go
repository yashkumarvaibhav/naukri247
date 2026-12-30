package extract

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const rolePhrase = `this\s+(?:job|position|opening|role|vacancy|posting)\b`

var (
	closingLabel = regexp.MustCompile(`(?i)\b(?:apply\s+(?:by|before)|last\s+date(?:\s+(?:to\s+apply|for\s+applications?))?|` +
		`applications?\s+deadline|deadline\s+for\s+applications?|applications?(?:\s+for\s+` + rolePhrase + `)?\s+closes?(?:\s+on)?|` +
		`closes\s+on|closing\s+date|valid\s+through)\b(?:\s+for\s+` + rolePhrase + `)?[ \t]*[:–—-]?\s*`)
	foreignClosing = regexp.MustCompile(`(?i)\b(?:(?:financial|fiscal)\s+year|event|project|contract|registration|webinar|conference|tender|offer|visa|job\s+fair|` +
		`(?:other|another|all|related|similar|different|multiple)\s+(?:jobs?|roles?|vacanc(?:y|ies)|positions?|openings?|postings?)|` +
		`careers?\s+(?:page|site|portal)|(?:hiring|recruitment|campus|placement)\s+drive)\b`)
	thisJob      = regexp.MustCompile(`(?i)\b` + rolePhrase)
	dateFragment = regexp.MustCompile(`^(?:[./-]\d|\d)`)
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
	// Bound work on long lists masquerading as a single description.
	labels := closingLabel.FindAllStringIndex(text, 33)
	if len(labels) > 32 {
		return nil
	}
	var orders map[string]int
	for _, span := range labels {
		before := text[max(0, span[0]-160):span[1]]
		if own := thisJob.FindAllStringIndex(before, -1); len(own) > 0 {
			before = before[own[len(own)-1][1]:]
		}
		if foreignClosing.MatchString(before) {
			continue
		}
		raw := text[span[1]:]
		d, n := readClosing(raw, text, &orders)
		if dateFragment.MatchString(raw[n:]) {
			return nil
		}
		if n == 0 {
			if strings.TrimSpace(raw) == "" {
				return nil
			}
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

func readClosing(raw, text string, orders *map[string]int) (time.Time, int) {
	if iso := isoClosing.FindString(raw); iso != "" {
		d, _ := time.Parse(time.DateOnly, iso)
		return d, len(iso)
	}
	if m := wordDate.FindStringSubmatch(raw); m != nil && (m[1][0] > '9' || m[2][0] > '9') {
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
	if *orders == nil {
		*orders = numericOrders(text)
	}
	switch (*orders)[orderKey(m)] {
	case 1:
		return a, len(m[0])
	case 2:
		return b, len(m[0])
	default:
		return time.Time{}, len(m[0])
	}
}

func orderKey(m []string) string {
	return m[2] + strconv.Itoa(len(m[5]))
}

// A valid witness permits exactly one order. Combining opposing witnesses
// yields 3, which is as inconclusive as no evidence at all.
func numericOrders(text string) map[string]int {
	orders := make(map[string]int)
	for _, m := range numberDate.FindAllStringSubmatch(text, -1) {
		if m[2] != m[4] {
			continue
		}
		x, y := numericChoices(m)
		switch {
		case !x.IsZero() && y.IsZero():
			orders[orderKey(m)] |= 1
		case !y.IsZero() && x.IsZero():
			orders[orderKey(m)] |= 2
		}
	}
	return orders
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

// StoredClosing refreshes text evidence only. A date without provenance
// may have come from an employer field and is not safe to overwrite.
func StoredClosing(text string, details []byte, posted, current *time.Time, shared bool) (*time.Time, []byte, error) {
	if text == "" || shared {
		return current, details, nil
	}
	var prior struct {
		ApplyBy    *strFact `json:"apply_by"`
		Incomplete bool     `json:"closing_incomplete"`
	}
	if err := json.Unmarshal(details, &prior); err != nil {
		return nil, nil, err
	}
	if prior.Incomplete || (prior.ApplyBy != nil && prior.ApplyBy.Source != "rules") ||
		(current != nil && prior.ApplyBy == nil) {
		return current, details, nil
	}
	d := closingDate(text, posted, time.Now())
	if d == nil && prior.ApplyBy == nil {
		return nil, details, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(details, &fields); err != nil {
		return nil, nil, err
	}
	delete(fields, "apply_by")
	if d != nil {
		fields["apply_by"], _ = json.Marshal(strFact{Value: d.Format(time.DateOnly), Source: "rules", Confidence: "high"})
	}
	out, err := json.Marshal(fields)
	return d, out, err
}

// IncompleteClosing keeps only previously confirmed evidence during a
// truncated observation. Its stored text cannot prove a deadline later.
func IncompleteClosing(details, previous []byte) ([]byte, error) {
	fields := map[string]json.RawMessage{}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &fields); err != nil {
			return nil, err
		}
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	var old map[string]json.RawMessage
	if len(previous) > 0 {
		if err := json.Unmarshal(previous, &old); err != nil {
			return nil, err
		}
	}
	delete(fields, "apply_by")
	if v := old["apply_by"]; v != nil {
		fields["apply_by"] = v
	}
	fields["closing_incomplete"] = json.RawMessage("true")
	return json.Marshal(fields)
}

// ClosingIncomplete also applies when a second source fills a missing body.
func ClosingIncomplete(details []byte) bool {
	var state struct {
		Incomplete bool `json:"closing_incomplete"`
	}
	return json.Unmarshal(details, &state) != nil || state.Incomplete
}
