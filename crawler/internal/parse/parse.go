// Package parse reads experience, job type, salary and fresher flags from text.
package parse

import (
	"regexp"
	"strconv"
	"strings"
)

// Experience is a years range. MaxNil means "N+".
type Experience struct {
	Min    int
	Max    int
	MaxNil bool
	Known  bool
}

var (
	rangeYears = regexp.MustCompile(`(?i)\b(\d+)\s*[-–—to]{1,3}\s*(\d+)\s*(?:\+\s*)?(?:years|yrs|yr)\b`)
	plusYears  = regexp.MustCompile(`(?i)\b(\d+)\s*\+\s*(?:years|yrs|yr)\b`)
	exactYears = regexp.MustCompile(`(?i)\b(\d+)\s*(?:years|yrs|yr)\b`)
	fresherRe  = regexp.MustCompile(`(?i)\b(freshers?|new grad|new graduate|entry[\s-]?level)\b`)
	internRe   = regexp.MustCompile(`(?i)\b(intern|internship|trainee)\b`)
	juniorRe   = regexp.MustCompile(`(?i)\b(junior|graduate engineer|recent graduate)\b`)
)

// ParseExperience reads a range from title and description.
func ParseExperience(title, text string) Experience {
	blob := title + "\n" + text
	if m := rangeYears.FindStringSubmatch(blob); m != nil {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if a > b {
			a, b = b, a
		}
		return Experience{Min: a, Max: b, Known: true}
	}
	if m := plusYears.FindStringSubmatch(blob); m != nil {
		a, _ := strconv.Atoi(m[1])
		return Experience{Min: a, MaxNil: true, Known: true}
	}
	if fresherRe.MatchString(blob) {
		return Experience{Min: 0, Max: 1, Known: true}
	}
	if m := exactYears.FindStringSubmatch(blob); m != nil {
		a, _ := strconv.Atoi(m[1])
		return Experience{Min: a, Max: a, Known: true}
	}
	if internRe.MatchString(title) || juniorRe.MatchString(title) {
		return Experience{Min: 0, Max: 1, Known: true}
	}
	return Experience{}
}

var (
	internWord  = regexp.MustCompile(`(?i)\bintern(?:ship|s)?\b`)
	regularWord = regexp.MustCompile(`(?i)\bregular\b`)
)

// JobType is one of full-time, internship, contract, part-time, unknown.
// Employment values from the boards are not consistent: "Full time",
// "Full-time", "FullTime", "Regular", "Intern (Fixed Term)", "Temporary".
func JobType(employment, title, text string) string {
	blob := strings.ToLower(employment + " " + title)
	compact := strings.NewReplacer("-", "", " ", "", "_", "").Replace(blob)
	switch {
	case internWord.MatchString(blob):
		return "internship"
	case strings.Contains(compact, "parttime"):
		return "part-time"
	case strings.Contains(blob, "contract") || strings.Contains(blob, "contractor") || strings.Contains(blob, "temporary") || strings.Contains(blob, "contingent") || strings.Contains(compact, "fixedterm"):
		return "contract"
	case strings.Contains(compact, "fulltime") || strings.Contains(blob, "permanent") || regularWord.MatchString(blob):
		return "full-time"
	}
	low := strings.ToLower(text)
	switch {
	case internRe.MatchString(title):
		return "internship"
	case strings.Contains(low, "this is an internship") || strings.Contains(low, "internship role"):
		return "internship"
	default:
		return "unknown"
	}
}

// FresherFriendly follows MA-5: minimum ≤ 1 year, or intern/fresher/junior wording, or "0-1 years".
func FresherFriendly(title, text string, exp Experience) bool {
	if exp.Known && exp.Min <= 1 {
		return true
	}
	blob := title + "\n" + text
	if fresherRe.MatchString(blob) || internRe.MatchString(blob) || juniorRe.MatchString(blob) {
		return true
	}
	if rangeYears.MatchString(blob) {
		m := rangeYears.FindStringSubmatch(blob)
		if m != nil {
			a, _ := strconv.Atoi(m[1])
			if a <= 1 {
				return true
			}
		}
	}
	return false
}

// Salary is a stated pay range in major units (rupees or dollars).
type Salary struct {
	Min, Max int
	Currency string
	Period   string
	Known    bool
}

var (
	lpaRange = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s*[-–—to]+\s*(\d+(?:\.\d+)?)\s*(?:lpa|lakhs?(?:\s+per\s+annum)?)\b`)
	lpaOne   = regexp.MustCompile(`(?i)(?:₹|inr\s*)?\s*(\d+(?:\.\d+)?)\s*(?:lpa|lakhs?(?:\s+per\s+annum)?)\b`)
	usdRange = regexp.MustCompile(`(?i)(?:usd\s*)?\$\s*([\d,]+)\s*(?:k)?\s*[-–—to]+\s*(?:usd\s*)?\$?\s*([\d,]+)\s*(k)?`)
	inrMonth = regexp.MustCompile(`(?i)(?:₹|inr)\s*([\d,]+)\s*(?:per month|/month|a month|pm)\b`)
)

// ParseSalary looks for an explicit currency. It ignores bare numbers.
func ParseSalary(text, structured string) Salary {
	blob := structured + "\n" + text
	if m := lpaRange.FindStringSubmatch(blob); m != nil {
		return Salary{Min: lakh(m[1]), Max: lakh(m[2]), Currency: "INR", Period: "year", Known: true}
	}
	if m := usdRange.FindStringSubmatch(blob); m != nil {
		mult := 1
		if strings.EqualFold(m[3], "k") || strings.Contains(strings.ToLower(m[0]), "k") {
			// the optional k is group 3 on the second number; also treat a trailing k
			if strings.Contains(strings.ToLower(m[0]), "k") {
				mult = 1000
			}
		}
		a := money(m[1]) * mult
		b := money(m[2]) * mult
		if a > b {
			a, b = b, a
		}
		return Salary{Min: a, Max: b, Currency: "USD", Period: "year", Known: true}
	}
	if m := inrMonth.FindStringSubmatch(blob); m != nil {
		v := money(m[1])
		return Salary{Min: v, Max: v, Currency: "INR", Period: "month", Known: true}
	}
	if m := lpaOne.FindStringSubmatch(blob); m != nil {
		v := lakh(m[1])
		return Salary{Min: v, Max: v, Currency: "INR", Period: "year", Known: true}
	}
	return Salary{}
}

func lakh(s string) int {
	f, _ := strconv.ParseFloat(s, 64)
	return int(f * 100000)
}

func money(s string) int {
	s = strings.ReplaceAll(s, ",", "")
	f, _ := strconv.ParseFloat(s, 64)
	return int(f)
}
