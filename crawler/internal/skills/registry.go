package skills

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

//go:embed registry.json
var registry []byte

// LoadExtraction shares an immutable dictionary across crawler and archive
// readers. It never seeds aliases from the classifier.
func LoadExtraction() *Dictionary { return extractionDictionary() }

var extractionDictionary = sync.OnceValue(func() *Dictionary {
	var doc struct {
		Skills  []Skill
		Context []struct {
			Aliases       []string
			Near, Pattern string
		}
	}
	if err := json.Unmarshal(registry, &doc); err != nil {
		panic(err)
	}
	d := &Dictionary{
		extraction: true, list: doc.Skills,
		cat: map[string]string{}, alias: map[string]string{}, amb: map[string]bool{},
		context: map[string]*regexp.Regexp{}, width: map[string]int{},
	}
	for _, s := range doc.Skills {
		d.cat[s.Name] = s.Category
		for _, a := range append([]string{s.Name}, s.Aliases...) {
			key := registryKey(a)
			if key == "" || d.alias[key] != "" {
				panic("duplicate or empty registry spelling: " + a)
			}
			d.alias[key] = s.Name
			first, _, _ := strings.Cut(key, " ")
			d.width[first] = max(d.width[first], 1+strings.Count(key, " "))
			d.amb[key] = key == "go" || key == "c" || key == "r"
		}
	}
	for _, rule := range doc.Context {
		pattern := rule.Pattern
		if (rule.Near == "") == (rule.Pattern == "") || len(rule.Aliases) == 0 {
			panic("context must declare aliases and one cue")
		}
		if rule.Near != "" {
			cue := "(?:" + rule.Near + ")"
			pattern = cue + ` (?:\S+ ){0,4}@|@ (?:\S+ ){0,4}` + cue
		}
		re := regexp.MustCompile(`(?:^| )(?:` + pattern + `)(?: |$)`)
		for _, key := range rule.Aliases {
			if d.alias[key] == "" || d.context[key] != nil {
				panic("invalid context spelling: " + key)
			}
			d.context[key] = re
			d.amb[key] = true
		}
	}
	return d
})

// Preserve the punctuation used by ProfileCatalog.norm and profile.ts,
// including the leading dot in .NET and the slash in PL/SQL.
func registryKey(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !strings.ContainsRune("+#./", r)
	}), " ")
}

// URLs and file paths are not lists. Recognize slash-bearing terms such as
// CI/CD even when they appear within a longer compact list.
func (d *Dictionary) slashItems(chunk string) []string {
	if !strings.Contains(chunk, "/") || d.width[chunk] != 0 {
		return []string{chunk}
	}
	if strings.Contains(chunk, "//") || strings.HasPrefix(chunk, "/") && strings.Count(chunk, "/") > 1 {
		return nil
	}
	parts := strings.Split(chunk, "/")
	var items []string
	for i := 0; i < len(parts); i++ {
		item := parts[i]
		if i+1 < len(parts) {
			if pair := item + "/" + parts[i+1]; d.width[pair] != 0 {
				item = pair
				i++
			}
		}
		items = append(items, item)
	}
	return items
}

var listMarkers = strings.NewReplacer(",", " , ", "(", " , ", ")", " , ", ";", " , ", "[", " , ", "]", " , ")

// Keep list boundaries separately so proximity cues can see adjacent items
// but a phrase cannot consume them ("AWS, Lambda" vs "AWS Lambda").
func (d *Dictionary) registryTokens(line string) ([]string, []bool) {
	var words []string
	var boundary []bool
	split := true
	for _, chunk := range strings.FieldsFunc(listMarkers.Replace(strings.ToLower(line)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !strings.ContainsRune("+#./,", r)
	}) {
		if chunk == "," {
			split = true
			continue
		}
		chunk = strings.TrimRight(chunk, ".")
		for j, item := range d.slashItems(chunk) {
			if j > 0 {
				split = true
			}
			if item == "" {
				continue
			}
			words = append(words, item)
			boundary = append(boundary, split)
			split = false
		}
	}
	return words, boundary
}

func (d *Dictionary) registrySkills(line string) map[string]struct{} {
	toks, boundary := d.registryTokens(line)
	var hits []hit
	for i, first := range toks {
		n := min(d.width[first], len(toks)-i)
		for j := 1; j < n; j++ {
			if boundary[i+j] {
				n = j
				break
			}
		}
		for ; n > 0; n-- {
			key := strings.Join(toks[i:i+n], " ")
			if name := d.alias[key]; name != "" {
				hits = append(hits, hit{name: name, i: i, n: n, amb: d.amb[key]})
			}
		}
	}
	// Resolve overlaps globally, including a longer phrase starting later.
	slices.SortStableFunc(hits, func(a, b hit) int { return b.n - a.n })
	covered := make([]bool, len(toks))
	found := map[string]struct{}{}
	for _, h := range hits {
		span := covered[h.i : h.i+h.n]
		if slices.Contains(span, true) {
			continue
		}
		if h.amb {
			key := strings.Join(toks[h.i:h.i+h.n], " ")
			if re := d.context[key]; re != nil {
				window := strings.Join(toks[max(0, h.i-7):h.i], " ") + " @ " + strings.Join(toks[h.i+h.n:min(len(toks), h.i+h.n+7)], " ")
				if !re.MatchString(window) {
					continue
				}
			} else if !d.programmingContext(toks, h.i) {
				continue
			}
		}
		found[h.name] = struct{}{}
		for j := range span {
			span[j] = true
		}
	}
	return found
}
