// Package skills is the v0 tech-skill dictionary used when reading job text.
// The full ~2–3k list is a later milestone (MA-2); this set is what the crawler matches.
package skills

import (
	"sort"
	"strings"
	"unicode"
)

// Dictionary maps aliases to canonical skill names.
type Dictionary struct {
	alias map[string]string
	cat   map[string]string
	amb   map[string]bool
	maxN  int
}

// Skill is one canonical row plus its aliases.
type Skill struct {
	Name     string
	Category string
	Aliases  []string
}

// Load returns the embedded dictionary.
func Load() *Dictionary {
	d := &Dictionary{alias: map[string]string{}, cat: map[string]string{}, amb: map[string]bool{}, maxN: 1}
	for _, s := range catalog {
		d.cat[s.Name] = s.Category
		if n := normPhrase(s.Name); len(n) > 1 {
			d.add(s.Name, s.Name)
		}
		for _, a := range s.Aliases {
			d.add(a, s.Name)
		}
	}
	return d
}

func (d *Dictionary) add(alias, name string) {
	key := normPhrase(alias)
	if key == "" {
		return
	}
	d.alias[key] = name
	if ambiguousAlias[key] {
		d.amb[key] = true
	}
	n := 1 + strings.Count(key, " ")
	if n > d.maxN {
		d.maxN = n
	}
}

// Skills returns every canonical skill for storage.
func (d *Dictionary) Skills() []Skill {
	out := make([]Skill, 0, len(catalog))
	out = append(out, catalog...)
	return out
}

// ambiguousAlias is a bare word that is also ordinary English (EX-F3).
// "golang" and "go language" are separate aliases and stay exact matches.
var ambiguousAlias = map[string]bool{
	"go": true, "rust": true, "spark": true, "swift": true,
	"dart": true, "ruby": true, "c": true, "r": true,
}

// Extract returns canonical names found in text, sorted.
// An ambiguous alias counts only with context: an unambiguous form, another
// skill within a few words, a language cue ("Go language", "proficient in Go"),
// or a line that is only skills.
func (d *Dictionary) Extract(text string) []string {
	found := map[string]struct{}{}
	for _, line := range strings.Split(text, "\n") {
		for name := range d.lineSkills(line) {
			found[name] = struct{}{}
		}
	}
	out := make([]string, 0, len(found))
	for name := range found {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

type hit struct {
	name string
	i, n int
	amb  bool
}

func (d *Dictionary) lineSkills(line string) map[string]struct{} {
	toks := tokenize(line)
	var hits []hit
	for i := range toks {
		for n := 1; n <= d.maxN && i+n <= len(toks); n++ {
			phrase := strings.Join(toks[i:i+n], " ")
			name, ok := d.alias[phrase]
			if !ok {
				continue
			}
			hits = append(hits, hit{name: name, i: i, n: n, amb: d.amb[phrase]})
		}
	}
	covered := make([]bool, len(toks))
	found := map[string]struct{}{}
	for _, h := range hits {
		if h.amb {
			continue
		}
		found[h.name] = struct{}{}
		for k := h.i; k < h.i+h.n && k < len(covered); k++ {
			covered[k] = true
		}
	}
	for _, h := range hits {
		if !h.amb || covered[h.i] {
			continue
		}
		if d.ambiguousOK(toks, hits, h.i) {
			found[h.name] = struct{}{}
		}
	}
	return found
}

func (d *Dictionary) ambiguousOK(toks []string, hits []hit, i int) bool {
	for _, h := range hits {
		if h.amb {
			continue
		}
		if h.i >= i-8 && h.i <= i+8 {
			return true
		}
	}
	if i+1 < len(toks) {
		switch toks[i+1] {
		case "language", "programming", "programmer", "developer":
			return true
		}
	}
	if i > 0 && (toks[i-1] == "in" || toks[i-1] == "with" || toks[i-1] == "using") {
		cues := map[string]bool{
			"experience": true, "experienced": true, "proficient": true, "proficiency": true,
			"fluency": true, "fluent": true, "written": true, "coding": true,
			"programming": true, "knowledge": true, "skill": true, "skills": true,
		}
		for n := 2; n <= 4 && i-n >= 0; n++ {
			if cues[toks[i-n]] {
				return true
			}
		}
	}
	if len(toks) == 0 || len(toks) > 6 {
		return false
	}
	for _, t := range toks {
		if _, ok := d.alias[t]; ok || isNumber(t) {
			continue
		}
		return false
	}
	return true
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) && r != '.' {
			return false
		}
	}
	return true
}

func normPhrase(s string) string {
	toks := tokenize(s)
	return strings.Join(toks, " ")
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	var b strings.Builder
	var out []string
	flush := func() {
		if b.Len() == 0 {
			return
		}
		tok := strings.Trim(b.String(), ".")
		b.Reset()
		if tok != "" {
			out = append(out, tok)
		}
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#' || r == '.' || r == '/' {
			b.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return out
}
