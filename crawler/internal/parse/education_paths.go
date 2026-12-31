package parse

import (
	"regexp"
	"strings"
)

// BE is case sensitive to avoid treating the verb as a degree. A label
// can precede the duration or be attached to its right, including in a
// parenthesis. Keep the right-hand match local to this education arm.
const degreePattern = `(?:bachelor(?:['’]?s)?|master(?:['’]?s)?|doctoral|doctorate|ph\.?d|high school(?: diploma)?|ged|diploma|post[- ]graduate degree|advanced degree|associate(?:['’]?s| degree)|(?-i:BE|ME)|[bm]\.e|[bm]\.?\s?tech|[bm]\.?s(?:c|ee|cs|ce)?)`

var (
	degreeName        = regexp.MustCompile(`(?i)\b` + degreePattern + `\b`)
	degreeAfter       = regexp.MustCompile(`(?i)(?:\b(?:with|and|for|plus|paired with)\s+(?:an?\s+)?|[(\[]\s*|^\s*(?:of\s+)?experienced\s+)(` + degreePattern + `(?:\s*/\s*` + degreePattern + `)*)\b`)
	degreeInstead     = regexp.MustCompile(`(?i)\b(?:degree|university|college|` + degreePattern + `)\b.{0,130}\bor\s*$`)
	equivalentAfter   = regexp.MustCompile(`(?i)^\s*(?:of\s+)?equivalent\b`)
	alternativeDegree = regexp.MustCompile(`(?i)\bor\s+(?:an?\s+)?` + degreePattern + `\b`)
)

func degreeOf(before, after string) string {
	if degreeInstead.MatchString(before) && equivalentAfter.MatchString(after) {
		return "equivalent"
	}
	if m := degreeAfter.FindStringSubmatch(after); m != nil {
		before = m[1]
	}
	names := degreeName.FindAllString(before, -1)
	if len(names) == 0 {
		return ""
	}
	name := strings.ToLower(names[len(names)-1])
	switch name[0] {
	case 'b':
		return "bachelor"
	case 'm':
		return "master"
	case 'p':
		if strings.HasPrefix(name, "post") {
			return "master"
		}
		return "doctorate"
	}
	return name
}

func fallbackEducation(name string) bool {
	switch name {
	case "equivalent", "diploma", "ged", "high school", "high school diploma":
		return true
	}
	return strings.HasPrefix(name, "associate")
}

// Resolve degree choices separately from the requirements that apply to
// every applicant. A fallback credential cannot raise a regular minimum.
// A graduate-degree alternative cannot lower the ordinary path.
func applicable(all []statement) []int {
	var required []int
	degree, fallback := -1, -1
	for i, s := range all {
		if s.preferred {
			continue
		}
		linked := s.alternative && i > 0 && !all[i-1].preferred
		if s.degree != "" {
			if fallbackEducation(s.degree) {
				if fallback < 0 || lower(s.exp, all[fallback].exp) {
					fallback = i
				}
				continue
			}
			if linked && all[i-1].degree == "" && s.degree != "bachelor" && all[i-1].rank >= roleExperience {
				continue
			}
			if degree < 0 || preferDegree(s, all[degree]) {
				degree = i
			}
			continue
		}
		if linked {
			prev := all[i-1]
			switch {
			case prev.degree == "" && len(required) > 0:
				last := len(required) - 1
				if lower(s.exp, all[required[last]].exp) {
					required[last] = i
				}
				continue
			case prev.degree == "bachelor" || prev.degree != "" && s.equivalent:
				// "BS with X years (or Y years)" allows extra experience
				// in lieu of the credential, even without "equivalent".
				continue
			case prev.degree != "" && degree == i-1 && s.rank >= roleExperience:
				degree = -1
			}
		}
		required = append(required, i)
	}
	if degree >= 0 {
		required = append(required, degree)
	} else if len(required) == 0 && fallback >= 0 {
		required = append(required, fallback)
	}
	return required
}

func preferDegree(a, b statement) bool {
	if a.degree == b.degree {
		return stronger(a, b)
	}
	if a.degree == "bachelor" || b.degree == "bachelor" {
		return a.degree == "bachelor"
	}
	return lower(a.exp, b.exp)
}
