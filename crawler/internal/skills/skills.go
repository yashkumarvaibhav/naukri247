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
	d := &Dictionary{alias: map[string]string{}, cat: map[string]string{}, maxN: 1}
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

// Extract returns canonical names found in text, sorted.
func (d *Dictionary) Extract(text string) []string {
	toks := tokenize(text)
	found := map[string]struct{}{}
	for i := range toks {
		for n := 1; n <= d.maxN && i+n <= len(toks); n++ {
			phrase := strings.Join(toks[i:i+n], " ")
			if name, ok := d.alias[phrase]; ok {
				found[name] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(found))
	for name := range found {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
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
