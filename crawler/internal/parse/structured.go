package parse

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	structNumber  = regexp.MustCompile(`\d+(?:\.\d+)?`)
	structAllowed = regexp.MustCompile(`^(?:\d+(?:\.\d+)?|[\s+\-–—/.,()]|to|years?|yrs?|months?|mos|experience|exp|and|above|plus|minimum|min|or|more)+$`)
	structPlus    = regexp.MustCompile(`\+|\b(?:above|plus|more|minimum|min)\b`)
	structFresher = regexp.MustCompile(`^(?:freshers?|fresh graduates?|entry[\s-]?level|no experience)$`)
	structYear    = regexp.MustCompile(`\b(?:years?|yrs?)\b`)
	structMonth   = regexp.MustCompile(`\b(?:months?|mos)\b`)
	structRange   = regexp.MustCompile(`(?:\bto\b|[-–—/])`)
	structAlt     = regexp.MustCompile(`\bor\b`)
	structPair    = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(years?|yrs?|months?|mos)\b`)
)

// StructuredExperience reads a hiring system's own experience field, such as
// "5+", "3 - 5 Years", "3- 5 yrs", "4 to 6", "1.5+ years", "6 months" or
// "Fresher". Anything else ("Experienced", "Open for Both", free text) is not
// structured and returns false, so the description rules decide instead.
func StructuredExperience(s string) (Experience, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > 40 {
		return Experience{}, false
	}
	if structFresher.MatchString(s) {
		return Experience{Min: 0, Max: 1, Known: true}, true
	}
	if !structAllowed.MatchString(s) {
		return Experience{}, false
	}
	raw := structNumber.FindAllString(s, -1)
	if len(raw) == 0 || len(raw) > 2 {
		return Experience{}, false
	}
	nums := make([]float64, 0, len(raw))
	for _, r := range raw {
		n, err := strconv.ParseFloat(r, 64)
		if err != nil {
			return Experience{}, false
		}
		nums = append(nums, n)
	}
	plus := len(nums) == 1 && structPlus.MatchString(s)
	// Only dashed month-to-year ranges are accepted in structured fields.
	if strings.ContainsAny(s, "-–—") {
		if e, ok := monthYearRange(s); ok {
			return e, true
		}
	}
	// "1 year 6 months" and "1 year and 6 months" are one duration. A range or
	// an alternative, such as "1 year to 6 months" or "1 year or 6 months",
	// is unsupported and leaves the description in charge. A month word
	// alone must not turn the year number into months.
	if structYear.MatchString(s) && structMonth.MatchString(s) {
		return mixedExperience(s)
	}
	if strings.Contains(s, "month") || strings.Contains(s, "mos") {
		lo, hi := nums[0], nums[len(nums)-1]
		if lo > hi {
			lo, hi = hi, lo
		}
		if lo >= 12*excludedMinimumYears || hi > 600 {
			return Experience{}, false
		}
		return monthsToYears(int(lo), int(math.Ceil(hi)), plus), true
	}
	lo, hi := nums[0], nums[len(nums)-1]
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo >= excludedMinimumYears || hi > 50 {
		return Experience{}, false
	}
	e := Experience{Min: int(math.Floor(lo)), Max: int(math.Ceil(hi)), Known: true}
	if plus {
		e.Max = 0
		e.MaxNil = true
	}
	return e, true
}

// StructuredExperienceCue returns explicit early-career wording from an API field.
func StructuredExperienceCue(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if structFresher.MatchString(s) {
		return s
	}
	return ""
}

var monthYearPattern = regexp.MustCompile(`(?i)^(\d{1,3})\s*months?\s*(?:[-–—]|to)\s*(\d{1,2})\s*years?$`)

func monthYearRange(s string) (Experience, bool) {
	m := monthYearPattern.FindStringSubmatch(s)
	if m == nil {
		return Experience{}, false
	}
	lo, _ := strconv.Atoi(m[1])
	years, _ := strconv.Atoi(m[2])
	if lo >= 12*excludedMinimumYears || years > 50 || lo > 12*years {
		return Experience{}, false
	}
	return monthsToYears(lo, 12*years, false), true
}

// mixedExperience adds a year amount and a month amount. It does not choose
// between the two units when the text is a range or an alternative.
func mixedExperience(s string) (Experience, bool) {
	if structRange.MatchString(s) || structPlus.MatchString(s) || structAlt.MatchString(s) {
		return Experience{}, false
	}
	pairs := structPair.FindAllStringSubmatch(s, -1)
	nums := structNumber.FindAllString(s, -1)
	if len(pairs) == 0 || len(pairs) != len(nums) {
		return Experience{}, false
	}
	total := 0.0
	for _, p := range pairs {
		n, err := strconv.ParseFloat(p[1], 64)
		if err != nil {
			return Experience{}, false
		}
		if strings.HasPrefix(p[2], "m") {
			total += n
		} else {
			total += n * 12
		}
	}
	if total <= 0 || total >= 12*excludedMinimumYears {
		return Experience{}, false
	}
	lo := int(math.Floor(total + 1e-9))
	hi := int(math.Ceil(total - 1e-9))
	return monthsToYears(lo, hi, false), true
}
