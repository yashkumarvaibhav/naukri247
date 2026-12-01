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
	structFresher = regexp.MustCompile(`^(?:freshers?|fresh graduates?|entry[\s-]?level|no experience|0)$`)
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
	if strings.Contains(s, "month") || strings.Contains(s, "mos") {
		lo, hi := nums[0], nums[len(nums)-1]
		if lo > hi {
			lo, hi = hi, lo
		}
		if hi > 600 {
			return Experience{}, false
		}
		return monthsToYears(int(lo), int(math.Ceil(hi)), plus), true
	}
	lo, hi := nums[0], nums[len(nums)-1]
	if lo > hi {
		lo, hi = hi, lo
	}
	if hi > 50 {
		return Experience{}, false
	}
	e := Experience{Min: int(math.Floor(lo)), Max: int(math.Ceil(hi)), Known: true}
	if plus {
		e.Max = 0
		e.MaxNil = true
	}
	return e, true
}
