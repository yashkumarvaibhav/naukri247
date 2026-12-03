package parse

import "testing"

func TestStructuredExperience(t *testing.T) {
	type want struct {
		ok             bool
		min, max       int
		maxNil, months bool
	}
	for in, w := range map[string]want{
		"5+":                  {ok: true, min: 5, maxNil: true},
		"5 - 7 Years":         {ok: true, min: 5, max: 7},
		"3- 5 yrs":            {ok: true, min: 3, max: 5},
		"4 to 6":              {ok: true, min: 4, max: 6},
		"8-15":                {ok: true, min: 8, max: 15},
		"1.5+ years":          {ok: true, min: 1, maxNil: true},
		"20+ years":           {ok: true, min: 20, maxNil: true},
		"15":                  {ok: true, min: 15, max: 15},
		"5 Years":             {ok: true, min: 5, max: 5},
		"0-1 years":           {ok: true, min: 0, max: 1},
		"1-3 years":           {ok: true, min: 1, max: 3},
		"7 - 5":               {ok: true, min: 5, max: 7},
		"Fresher":             {ok: true, min: 0, max: 1},
		"6 months":            {ok: true, min: 0, max: 1, months: true},
		"18-24 months":        {ok: true, min: 1, max: 2, months: true},
		"1 year 6 months":     {ok: true, min: 1, max: 2, months: true},
		"1 year and 6 months": {ok: true, min: 1, max: 2, months: true},
		"2 yrs 3 mos":         {ok: true, min: 2, max: 3, months: true},
		"1 year to 6 months":  {},
		"6 months to 1 year":  {},
		"1 year - 6 months":   {},
		"1 year or 6 months":  {},
		"1 yr or 6 mos":       {},
		"Experienced":         {},
		"Open for Both":       {},
		"":                    {},
		"-":                   {},
		"2-4-6 years":         {},
		"100+ years":          {},
		"Java 8, 5 yrs":       {},
	} {
		e, ok := StructuredExperience(in)
		if ok != w.ok {
			t.Errorf("%q ok=%v want %v (%+v)", in, ok, w.ok, e)
			continue
		}
		if !ok {
			continue
		}
		if !e.Known || e.Min != w.min || e.MaxNil != w.maxNil || e.MonthsKnown != w.months || (!w.maxNil && e.Max != w.max) {
			t.Errorf("%q got %+v want %+v", in, e, w)
		}
	}
	e, ok := StructuredExperience("1 year 6 months")
	if !ok || e.MonthsMin != 18 || e.MonthsMax != 18 {
		t.Fatalf("mixed months %+v ok=%v", e, ok)
	}
}
