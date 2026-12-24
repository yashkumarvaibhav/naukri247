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
