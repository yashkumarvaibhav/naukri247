// Package skills holds two dictionaries. Load is the frozen classifier list
// used by filter/tech.go. LoadExtraction adds the larger extraction vocabulary
// and does not retarget classifier aliases.
package skills

import (
	"sort"
	"strings"
	"unicode"
)

// Dictionary maps aliases to canonical skill names.
// list is the vocabulary this dictionary was built from. The classifier
// dictionary and the extraction dictionary are separate lists.
type Dictionary struct {
	alias      map[string]string
	cat        map[string]string
	amb        map[string]bool
	maxN       int
	list       []Skill
	extraction bool
}

// Skill is one canonical row plus its aliases.
type Skill struct {
	Name     string
	Category string
	Aliases  []string
}

// Load returns the classifier dictionary. filter/tech.go depends on this
// list staying put. Extraction skills are added only by LoadExtraction.
func Load() *Dictionary {
	return compile(catalog, true)
}

// LoadExtraction returns the classifier skills plus the extraction vocabulary.
// An alias already owned by the classifier dictionary is not retargeted.
func LoadExtraction() *Dictionary {
	d := compile(catalog, true)
	d.extraction = true
	for key := range d.alias {
		if coverageAmbiguous[key] {
			d.amb[key] = true
		}
	}
	for i, skill := range d.list {
		if aliases := extractionAliases[skill.Name]; len(aliases) > 0 {
			d.list[i].Aliases = append(append([]string(nil), skill.Aliases...), aliases...)
			for _, alias := range aliases {
				d.add(alias, skill.Name, false)
			}
		}
	}
	seen := map[string]struct{}{}
	for _, s := range d.list {
		seen[s.Name] = struct{}{}
	}
	for _, s := range append(extraSkills(), coverageVocabulary...) {
		if duplicateCanonical[s.Name] {
			continue
		}
		if _, ok := seen[s.Name]; ok {
			continue
		}
		seen[s.Name] = struct{}{}
		if aliases := extractionAliases[s.Name]; len(aliases) > 0 {
			s.Aliases = append(append([]string(nil), s.Aliases...), aliases...)
		}
		d.list = append(d.list, s)
		d.cat[s.Name] = s.Category
		if n := normPhrase(s.Name); len(n) > 1 {
			d.add(s.Name, s.Name, false)
		}
		for _, a := range s.Aliases {
			d.add(a, s.Name, false)
		}
	}
	return d
}

func compile(list []Skill, overwrite bool) *Dictionary {
	d := &Dictionary{
		alias: map[string]string{},
		cat:   map[string]string{},
		amb:   map[string]bool{},
		maxN:  1,
		list:  append([]Skill(nil), list...),
	}
	for _, s := range list {
		d.cat[s.Name] = s.Category
		if n := normPhrase(s.Name); len(n) > 1 {
			d.add(s.Name, s.Name, overwrite)
		}
		for _, a := range s.Aliases {
			d.add(a, s.Name, overwrite)
		}
	}
	return d
}

func (d *Dictionary) add(alias, name string, overwrite bool) {
	key := normPhrase(alias)
	if key == "" {
		return
	}
	if _, exists := d.alias[key]; exists && !overwrite {
		return
	}
	d.alias[key] = name
	if ambiguousAlias[key] || d.extraction && coverageAmbiguous[key] {
		d.amb[key] = true
	}
	n := 1 + strings.Count(key, " ")
	if n > d.maxN {
		d.maxN = n
	}
}

// Skills returns every canonical skill for storage.
func (d *Dictionary) Skills() []Skill {
	out := make([]Skill, len(d.list))
	copy(out, d.list)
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
	if d.extraction {
		toks = d.splitSlash(toks)
	}
	var hits []hit
	for i := range toks {
		for n := min(d.maxN, len(toks)-i); n >= 1; n-- {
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
		if h.amb || d.extraction && anyCovered(covered[h.i:h.i+h.n]) {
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
		if (!d.extraction && d.ambiguousOK(toks, hits, h.i)) || (d.extraction && d.contextOK(toks, covered, h.i)) {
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
