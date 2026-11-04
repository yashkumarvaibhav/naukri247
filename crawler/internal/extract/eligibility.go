package extract

import (
	"regexp"
	"sort"
	"strconv"
)

type eduFacts struct {
	Level      string
	Equivalent bool
	CGPA       *float64
	Percent    *float64
	Backlogs   *bool
}

func eligibility(text string) (eduFacts, []string, []int16) {
	edu := eduFacts{Equivalent: equivalentExp.MatchString(text)}
	edu.Level = educationLevel(text)
	edu.CGPA = cgpaOf(text)
	edu.Percent = percentOf(text)
	edu.Backlogs = backlogsOf(text)
	return edu, educationFields(text), batchYears(text)
}

func educationLevel(text string) string {
	levels := map[int]bool{}
	if phdRe.MatchString(text) {
		levels[4] = true
	}
	if mastersRe.MatchString(text) {
		levels[3] = true
	}
	if bachelorsRe.MatchString(text) {
		levels[2] = true
	}
	if diplomaRe.MatchString(text) {
		levels[1] = true
	}
	if len(levels) == 0 {
		return ""
	}
	if len(levels) > 1 && orDegrees.MatchString(text) {
		for _, n := range []int{1, 2, 3, 4} {
			if levels[n] {
				return levelName(n)
			}
		}
	}
	for _, n := range []int{4, 3, 2, 1} {
		if levels[n] {
			return levelName(n)
		}
	}
	return ""
}

func levelName(n int) string {
	switch n {
	case 4:
		return "phd"
	case 3:
		return "master's"
	case 2:
		return "bachelor's"
	default:
		return "diploma"
	}
}

var (
	phdRe         = regexp.MustCompile(`(?i)\b(ph\.?d|doctorate)\b`)
	mastersRe     = regexp.MustCompile(`(?i)\b(master'?s|m\.?\s?tech|m\.sc|mba|mca|m\.s\.)\b`)
	bachelorsRe   = regexp.MustCompile(`(?i)\b(bachelor['’]?s|b\.?\s?tech|b\.e\.|b\.tech|b\.sc)\b`)
	diplomaRe     = regexp.MustCompile(`(?i)\bdiploma\b`)
	orDegrees     = regexp.MustCompile(`(?i)\b(bachelor|b\.?\s?tech|b\.?\s?e|master|m\.?\s?tech|mba|mca|ph\.?d|diploma)\b.{0,40}\bor\b.{0,40}\b(bachelor|b\.?\s?tech|master|m\.?\s?tech|mba|mca|ph\.?d|diploma|ms)\b`)
	equivalentExp = regexp.MustCompile(`(?i)\bor equivalent(?: experience)?\b`)
	cgpaRe        = regexp.MustCompile(`(?i)(?:cgpa\s*(?:of\s+|>=\s*|≥\s*|above\s+|at least\s+|minimum\s+)?(\d+(?:\.\d+)?)|(\d+(?:\.\d+)?)\s*(?:\+\s*)?cgpa)`)
	percentRe     = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*(?:and above|or above|throughout|aggregate|minimum)|minimum\s+(?:of\s+)?(\d+(?:\.\d+)?)\s*%`)
	noBacklog     = regexp.MustCompile(`(?i)\bno active backlogs?\b`)
	yesBacklog    = regexp.MustCompile(`(?i)\bbacklogs?\s+(?:are\s+)?allowed\b`)
)

func cgpaOf(text string) *float64 {
	m := cgpaRe.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 || v > 10 {
		return nil
	}
	return &v
}

func percentOf(text string) *float64 {
	m := percentRe.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 || v > 100 {
		return nil
	}
	return &v
}

func backlogsOf(text string) *bool {
	if noBacklog.MatchString(text) {
		v := false
		return &v
	}
	if yesBacklog.MatchString(text) {
		v := true
		return &v
	}
	return nil
}

func educationFields(text string) []string {
	var out []string
	add := func(name string, ok bool) {
		if ok {
			out = append(out, name)
		}
	}
	add("CS", csField.MatchString(text))
	add("IT", itField.MatchString(text))
	add("ECE", eceField.MatchString(text))
	add("EE", eeField.MatchString(text))
	add("any engineering", anyEng.MatchString(text))
	add("MCA", mcaField.MatchString(text))
	add("any degree", anyDegree.MatchString(text))
	sort.Strings(out)
	return out
}

var (
	csField   = regexp.MustCompile(`(?i)\bcomputer science\b|\bcse\b|\bin cs\b`)
	itField   = regexp.MustCompile(`(?i)\b(information technology|b\.?\s?tech\s+in\s+it|degree in it)\b`)
	eceField  = regexp.MustCompile(`(?i)\b(ece|electronics and communication)\b`)
	eeField   = regexp.MustCompile(`(?i)\b(electrical engineering|eee)\b`)
	anyEng    = regexp.MustCompile(`(?i)\bany engineering\b|\bengineering (?:discipline|stream|branch)\b`)
	mcaField  = regexp.MustCompile(`(?i)\bmca\b`)
	anyDegree = regexp.MustCompile(`(?i)\bany (?:graduate |bachelor'?s )?degree\b|\bany discipline\b`)
)

func batchYears(text string) []int16 {
	found := map[int]struct{}{}
	keep := func(raw string) {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1990 || n > 2100 {
			return
		}
		found[n] = struct{}{}
	}
	if m := batchPair.FindStringSubmatch(text); m != nil {
		for _, g := range m[1:] {
			keep(g)
		}
	}
	for _, m := range batchOne.FindAllStringSubmatch(text, -1) {
		for _, g := range m[1:] {
			keep(g)
		}
	}
	if len(found) == 0 {
		return nil
	}
	out := make([]int, 0, len(found))
	for n := range found {
		out = append(out, n)
	}
	sort.Ints(out)
	years := make([]int16, len(out))
	for i, n := range out {
		years[i] = int16(n) // #nosec G115 -- keep() only stores years in 1990..2100.
	}
	return years
}

var (
	batchPair = regexp.MustCompile(`(?i)\b(20\d{2})\s*/\s*(20\d{2})\b.{0,24}(?:batch|graduat|pass)|(?:batch|graduat|class of).{0,24}\b(20\d{2})\s*/\s*(20\d{2})\b`)
	batchOne  = regexp.MustCompile(`(?i)\bclass of (20\d{2})\b|\b(20\d{2})\s*(?:batch|graduates|pass-?outs|passing out)\b|\bbatch of (20\d{2})\b`)
)

func noticeDays(text string) *int16 {
	if m := noticeNum.FindStringSubmatch(text); m != nil {
		raw := ""
		for _, g := range m[1:] {
			if g != "" {
				raw = g
				break
			}
		}
		n, err := strconv.Atoi(raw)
		if err == nil && n >= 0 && n <= 365 {
			v := int16(n) // #nosec G109 -- n is limited to 0..365 days.
			return &v
		}
	}
	if immediate.MatchString(text) {
		v := int16(0)
		return &v
	}
	return nil
}

var (
	noticeNum = regexp.MustCompile(`(?i)\b(\d+)\s*days?\s*(?:notice|of notice)|\bnotice period\s*(?:of|is|:)?\s*(?:up to |upto |within |<=|≤)?\s*(\d+)\s*days?|(?:within|up to|upto|less than|<=|≤)\s*(\d+)\s*days?\s*notice`)
	immediate = regexp.MustCompile(`(?i)\bimmediate joiners?\b`)
)
