package parse

import "strings"

const requirementLimit = 8

// ExperienceRequirement is private crawler evidence, in the employer's unit.
// A nil bound was not stated. Selected identifies the source of the floor
// (or the ceiling for a maximum-only job).
type ExperienceRequirement struct {
	Min      *int   `json:"min"`
	Max      *int   `json:"max"`
	Unit     string `json:"unit"`
	Kind     string `json:"kind"`
	Skill    string `json:"skill,omitempty"`
	Degree   string `json:"degree,omitempty"`
	Required bool   `json:"required"`
	Quote    string `json:"quote"`
	Selected bool   `json:"selected"`
}

type statement struct {
	exp                                Experience
	rank                               int
	degree, skill, quote               string
	leadership, preferred, alternative bool
	specific, relative                 bool
}

func (s statement) evidence() ExperienceRequirement {
	e := s.exp
	r := ExperienceRequirement{Kind: "overall", Unit: "years", Quote: s.quote, Required: !s.preferred}
	switch {
	case s.degree != "":
		r.Kind, r.Degree = "degree", s.degree
	case s.leadership:
		r.Kind = "leadership"
	case s.skill != "":
		r.Kind, r.Skill = "skill", s.skill
	}
	lo, hi := e.Min, e.Max
	if e.MonthsKnown {
		r.Unit, lo, hi = "months", e.MonthsMin, e.MonthsMax
	}
	if !e.MaxOnly && !e.MonthsMaxOnly {
		r.Min = &lo
	}
	if !e.MaxNil && !e.MonthsMinOnly {
		r.Max = &hi
	}
	return r
}

// Choose within an alternative before comparing independent minima. Degree
// paths can be on separate bullets with no "or" between them.
func applicable(all []statement) []int {
	var required []int
	degree := -1
	for i, s := range all {
		if s.preferred {
			continue
		}
		// An equivalent-experience arm can compete with a degree. Two
		// degree arms instead use the bachelor rule, even across bullets.
		if s.alternative && i > 0 && !all[i-1].preferred {
			prev := all[i-1]
			if prev.degree != "" && s.degree == "" && degree == i-1 {
				if lower(s.exp, prev.exp) {
					degree = i
				}
				continue
			}
			if prev.degree == "" && len(required) > 0 {
				last := len(required) - 1
				if lower(s.exp, all[required[last]].exp) {
					required[last] = i
				}
				continue
			}
		}
		if s.degree != "" {
			if degree < 0 || preferDegree(s, all[degree]) {
				degree = i
			}
		} else {
			required = append(required, i)
		}
	}
	if degree >= 0 {
		required = append(required, degree)
	}
	return required
}

func preferDegree(a, b statement) bool {
	if (a.degree == "bachelor") != (b.degree == "bachelor") {
		return a.degree == "bachelor"
	}
	return lower(a.exp, b.exp)
}

func lower(a, b Experience) bool {
	am, aOK := a.MinimumMonths()
	bm, bOK := b.MinimumMonths()
	return aOK && (!bOK || am < bm)
}

// The highest floor wins. Only explicit role bands and upper limits
// constrain another statement. "2 years of SQL" is not a career ceiling.
func resolve(all []statement) (Experience, int, int) {
	active := applicable(all)
	winner, fallback := -1, -1
	for _, i := range active {
		s := all[i]
		if _, ok := s.exp.MinimumMonths(); ok {
			if winner < 0 || stronger(s, all[winner]) {
				winner = i
			}
		} else if fallback < 0 || s.exp.Max < all[fallback].exp.Max {
			fallback = i
		}
	}
	if winner < 0 {
		winner = fallback
	}
	if winner < 0 {
		return Experience{}, 0, -1
	}

	best := all[winner]
	out := best.exp
	// Keep incompatible overall requirements unknown even when a third
	// skill has a higher minimum. A lower specialist band constrains only
	// that specialty, not the applicant's total time in the profession.
	roleFloor := 0
	for _, i := range active {
		s := all[i]
		if !s.exp.MonthsKnown && !s.specific {
			roleFloor = max(roleFloor, s.exp.Min)
		}
	}
	for _, i := range active {
		s := all[i]
		e := s.exp
		if e.MonthsKnown || e.MaxNil || !e.MaxOnly && e.Min == e.Max || s.rank < roleExperience {
			continue
		}
		narrower := best.rank == overallExperience && s.specific || !best.relative && s.relative
		if narrower && !e.MaxOnly && e.Min < out.Min {
			continue
		}
		if !s.specific && e.Max < roleFloor {
			return Experience{Conflict: true}, roleExperience, -1
		}
		if out.MonthsKnown || out.MaxOnly || e.Max < out.Min {
			continue
		}
		if out.MaxNil || out.Min == out.Max || e.Max < out.Max {
			out.Max, out.MaxNil = e.Max, false
		}
	}
	return out, best.rank, winner
}

func stronger(a, b statement) bool {
	am, _ := a.exp.MinimumMonths()
	bm, _ := b.exp.MinimumMonths()
	if am != bm {
		return am > bm
	}
	if a.rank != b.rank {
		return a.rank > b.rank
	}
	return a.exp.MaxNil && !b.exp.MaxNil
}

// Keep the winning statement even if it occurs after seven other excerpts.
func evidence(all []statement, winner int) []ExperienceRequirement {
	out := make([]ExperienceRequirement, 0, min(requirementLimit, len(all)))
	for i, s := range all {
		r := s.evidence()
		r.Selected = i == winner
		if len(out) < requirementLimit {
			out = append(out, r)
		} else if r.Selected {
			out[requirementLimit-1] = r
		}
	}
	return out
}

func quoteAround(text string, start, end int) string {
	const limit = 120
	prefix := []rune(text[max(0, start-120):start])
	suffix := []rune(text[start:min(len(text), start+480)])
	n := min(len(prefix), max(0, min(40, limit-len([]rune(text[start:end])))))
	return strings.TrimSpace(string(prefix[len(prefix)-n:]) + string(suffix[:min(limit-n, len(suffix))]))
}

// StructuredRequirements keeps supporting text for matching, but only the
// numeric ATS field can set the years. A qualitative cue has no number.
func StructuredRequirements(raw string, e Experience, text []ExperienceRequirement) []ExperienceRequirement {
	for i := range text {
		text[i].Selected = false
	}
	if StructuredExperienceCue(raw) != "" {
		return text
	}
	item := statement{exp: e, quote: raw}.evidence()
	item.Selected = true
	return append([]ExperienceRequirement{item}, text[:min(len(text), requirementLimit-1)]...)
}
