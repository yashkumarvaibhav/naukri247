package platform

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	unrelatedSection = regexp.MustCompile(`(?i)^(?:(?:company|latest|recent|related|upcoming|more) )?(?:news(?: and events)?|events?|blog(?: posts)?|press releases?|walk[- ]?in(?: drive)?|jobs you may like|you may also like) *:?$`)
	jobIDLine        = regexp.MustCompile(`(?i)^(?:job (?:id|number|code)|requisition id) *(?:[:#]|$)`)
	dayMonth         = regexp.MustCompile(`(?i)^(\d{1,2})(st|nd|rd|th)? ([a-z]{3,9}),? (\d{4})$`)
	monthDay         = regexp.MustCompile(`(?i)^([a-z]{3,9}) (\d{1,2})(st|nd|rd|th)?,? (\d{4})$`)
	splitMonth       = regexp.MustCompile(`(?i)^(?:\d{1,2}(?:st|nd|rd|th)?[/-][a-z]{3,9}|[a-z]{3,9}[/-]\d{1,2}(?:st|nd|rd|th)?)[/-]\d{4}$`)
	numericDay       = regexp.MustCompile(`^\d{1,2}-\d{1,2}-\d{4}$`)
)

// PublicationDay accepts a complete calendar value in a posting label.
// Never offer a fragment to the structured period, epoch or age parsers.
func PublicationDay(raw string) *time.Time {
	if len(raw) < 8 || len(raw) > 24 {
		return nil
	}
	if numericDay.MatchString(raw) {
		dmy, err := time.Parse("2-1-2006", raw)
		if err != nil || dmy.Day() <= 12 && dmy.Day() != int(dmy.Month()) {
			return nil
		}
		return Publication(dmy)
	}
	if splitMonth.MatchString(raw) {
		if strings.Contains(raw, "/") && strings.Contains(raw, "-") {
			return nil
		}
		raw = strings.ReplaceAll(strings.ReplaceAll(raw, "/", " "), "-", " ")
	}
	if m := dayMonth.FindStringSubmatch(raw); m != nil {
		return englishDay(m[1], m[2], m[3], m[4])
	}
	if m := monthDay.FindStringSubmatch(raw); m != nil {
		return englishDay(m[2], m[3], m[1], m[4])
	}
	if fullDay.MatchString(raw) {
		return PublicationTime(raw)
	}
	return nil
}

func englishDay(day, suffix, month, year string) *time.Time {
	if suffix != "" {
		d, _ := strconv.Atoi(day)
		want := "th"
		switch d {
		case 1, 21, 31:
			want = "st"
		case 2, 22:
			want = "nd"
		case 3, 23:
			want = "rd"
		}
		if !strings.EqualFold(suffix, want) {
			return nil
		}
	}
	if strings.EqualFold(month, "Sept") {
		month = "Sep"
	}
	layout := "2 January 2006"
	if len(month) == 3 {
		layout = "2 Jan 2006"
	}
	t, err := time.Parse(layout, day+" "+month+" "+year)
	if err != nil {
		return nil
	}
	return Publication(t)
}

// A reference is a bounded prefix, never an identity or a source of dates.
// Require a numeric component and a second, explicit field delimiter.
const referenceLabel = `(?:job (?:id|code|number|no\.?)|(?:job )?(?:req(?:uisition)?|ref(?:erence)?\.?)(?: id| number| no\.?)?)`
const referenceCode = `(?:[a-z]{1,12}[-_]?)?\d{1,20}(?:[-_/]\d{1,12}){0,3}`

var jobReference = regexp.MustCompile(`(?i)^(?:` + referenceLabel + `(?: *[:#-] *| )` + referenceCode +
	`|(?:JR|REQ)[-_]?\d{1,20}) *(?:[|•·;,–—]| - ) *`)

func labelKind(source, qualifier string) string {
	if qualifier != "" {
		return "original.label"
	}
	return source
}

// Only the next nonempty line in this input can finish a bare label.
// Punctuation belongs to the field boundary, never to an arbitrary clause.
func (p *Posting) exactLabel(line, source, pending string) string {
	if pending != "" {
		if t := lineDay(line); t != nil {
			p.offer(pending, t, "day")
			return ""
		}
	}
	line = strings.TrimSpace(strings.TrimLeft(line, "•·*-–—:"))
	line = strings.TrimPrefix(line, jobReference.FindString(line))
	if m := labelOnly.FindStringSubmatch(line); m != nil {
		return labelKind(source, m[1])
	}
	if m := labelledValue.FindStringSubmatch(line); m != nil {
		if t := lineDay(m[2]); t != nil {
			p.offer(labelKind(source, m[1]), t, "day")
		}
	}
	return ""
}

func lineDay(value string) *time.Time {
	value = strings.TrimSpace(strings.TrimLeft(value, ":–—-•·"))
	value = strings.TrimSpace(strings.TrimRight(value, ".,;"))
	if strings.HasPrefix(value, "(") && strings.HasSuffix(value, ")") {
		value = strings.TrimSpace(value[1 : len(value)-1])
	}
	return PublicationDay(value)
}
