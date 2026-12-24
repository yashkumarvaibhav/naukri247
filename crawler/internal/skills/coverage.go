package skills

import "strings"

func (d *Dictionary) splitSlash(toks []string) []string {
	var out []string
	for _, tok := range toks {
		if _, exact := d.alias[tok]; exact || !strings.Contains(tok, "/") {
			out = append(out, tok)
			continue
		}
		parts := strings.Split(tok, "/")
		hasSkill := false
		valid := true
		for i, part := range parts {
			part = strings.Trim(part, ".")
			if part == "" {
				valid = false // URL syntax and paths are not skill lists.
				break
			}
			parts[i] = part
			hasSkill = hasSkill || d.alias[part] != ""
		}
		if valid && hasSkill {
			out = append(out, parts...)
		} else {
			out = append(out, tok)
		}
	}
	return out
}

func anyCovered(tokens []bool) bool {
	for _, covered := range tokens {
		if covered {
			return true
		}
	}
	return false
}

func (d *Dictionary) contextOK(toks []string, covered []bool, i int) bool {
	before, after := "", ""
	if i > 0 {
		before = toks[i-1]
	}
	if i+1 < len(toks) {
		after = toks[i+1]
	}
	switch after {
	case "language", "programming", "developer", "framework":
		return true
	case "in", "with":
		// "Strong Go in production" names a language; "go in" in ordinary prose does not.
		return toks[i] == "go" && before == "strong"
	case "to", "through", "beyond", "across", "from":
		// Ordinary verbs ("excel in", "react to", "go with") and prose.
		return false
	}
	if toks[i] == "excel" && (after == "formulas" || after == "macros" || after == "spreadsheet" || after == "spreadsheets") {
		return true
	}
	if after != "" && !skillListWord[after] && !covered[i+1] && d.alias[after] == "" {
		return false
	}
	switch before {
	case "in", "with", "using", "of":
		for p := max(0, i-4); p < i-1; p++ {
			if skillContextWord[toks[p]] {
				return true
			}
		}
	}
	for _, dir := range []int{-1, 1} {
		for p := i + dir; p >= 0 && p < len(toks) && p >= i-5 && p <= i+5; p += dir {
			if covered[p] {
				return true
			}
			if !skillListWord[toks[p]] && d.alias[toks[p]] == "" {
				break
			}
		}
	}
	for _, tok := range toks {
		if d.alias[tok] == "" && !skillListWord[tok] {
			return false
		}
	}
	return true
}

var skillListWord = map[string]bool{
	"and": true, "or": true, "also": true,
	"required": true, "preferred": true, "mandatory": true, "optional": true, "is": true, "are": true,
}

var skillContextWord = map[string]bool{
	"experience": true, "experienced": true, "proficient": true, "proficiency": true,
	"fluency": true, "fluent": true, "written": true, "coding": true, "familiarity": true,
	"programming": true, "knowledge": true, "skills": true, "expertise": true, "hands": true,
}
