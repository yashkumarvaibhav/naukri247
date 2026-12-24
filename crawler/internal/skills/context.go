package skills

import (
	"regexp"
	"strings"
)

// Exact product aliases bypass these rules. A bare name must co-occur with
// the cues for its own skill, rather than any word in the dictionary.
var contextualAlias = map[string]*regexp.Regexp{
	"retention":    contextRE(`retention (?:cells?|flops?|registers?|strategy for power)|(?:upf|power gating|low power).{0,38}retention\b`),
	"teams":        contextRE(`teams (?:admin(?:istration)?|rooms|phone|tenant|meetings)|(?:microsoft 365|m365|office 365) (?:and )?teams\b`),
	"linear":       contextRE(`linear (?:issues?|tickets?|workspace|integration)|(?:jira|asana|issue tracking) (?:or |and )?linear\b`),
	"hypothesis":   contextRE(`hypothesis (?:python|library|framework)|(?:python property.based testing|pytest) (?:with |and )?hypothesis\b`),
	"specify":      contextRE(`specify (?:app|design token sync)|(?:design token sync|tokens studio) (?:with |and )?specify\b`),
	"datasets":     contextRE(`(?:hugging face|huggingface) datasets\b|datasets library\b`),
	"assembly":     contextRE(`assembly (?:language|programming|code|instructions)|(?:x86|arm|risc v|mips) assembly\b`),
	"transformers": contextRE(`(?:hugging face|huggingface|neural|vision) transformers\b|transformers (?:library|models?|architecture)|(?:pytorch|tensorflow) (?:and |with )?transformers\b`),
	"express":      contextRE(`express (?:framework|middleware)|(?:node\.js|nodejs) (?:and |with |or )?express\b|express (?:and |with |or )?(?:node\.js|nodejs)\b`),
	"electron":     contextRE(`electron (?:js|framework|desktop (?:app|application))|(?:desktop app|desktop application) (?:using |with )?electron\b`),
	"metal":        contextRE(`(?:apple|ios|macos) metal\b|metal (?:api|shaders?|shading language|graphics programming)\b`),
	"cdc":          contextRE(`(?:clock domain crossing|change data capture) cdc\b|(?:rtl|rdc|sta|debezium|kafka connect|binlog) (?:and |with )?cdc\b|cdc (?:signoff|checks?|verification|pipelines?|replication|with debezium)\b`),
	"lean":         contextRE(`lean (?:theorem prover|proof assistant|programming language|4)\b|(?:theorem proving|formal proofs?) (?:with |in )?lean\b`),
	"spring":       contextRE(`spring (?:framework|mvc|security|data|cloud|integration|boot)|java (?:and |with |or )?spring\b|spring (?:and |with |or )?java\b`),
}

func contextRE(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`\b(?:` + pattern + `)\b`)
}

func (d *Dictionary) acceptAmbiguous(toks []string, hits []hit, covered []bool, i int) bool {
	token := toks[i]
	if cue := contextualAlias[token]; cue != nil {
		return cueAt(cue, toks, i)
	}
	if token == "go" || token == "c" || token == "r" {
		return d.programmingContext(toks, i)
	}
	if d.extraction {
		return d.contextOK(toks, covered, i)
	}
	return d.ambiguousOK(toks, hits, i)
}

// Anchor context to the occurrence being considered, not an unrelated use of
// the same word elsewhere in the clause.
func cueAt(cue *regexp.Regexp, toks []string, i int) bool {
	left, right := max(0, i-5), min(len(toks), i+6)
	start := len(strings.Join(toks[left:i], " "))
	if start > 0 {
		start++
	}
	window := strings.Join(toks[left:right], " ")
	for _, span := range cue.FindAllStringIndex(window, -1) {
		if span[0] <= start && span[1] >= start+len(toks[i]) {
			return true
		}
	}
	return false
}

var programmingCue = contextRE(`(?:programming|coding|scripting|code (?:written|developed)) (?:languages? )?(?:in |using |with )?(?:go|c|r)|(?:go|c|r) (?:programming|language|developer|compiler|code)\b`)

func (d *Dictionary) programmingContext(toks []string, i int) bool {
	if cueAt(programmingCue, toks, i) {
		return true
	}
	if toks[i] == "go" && i > 0 && toks[i-1] == "strong" {
		return true
	}
	// Walk adjacent list items only. "Go beyond Python" and "Python for
	// level C support" have intervening prose and are not language lists.
	for _, dir := range []int{-1, 1} {
		for j := i + dir; j >= 0 && j < len(toks) && j >= i-5 && j <= i+5; j += dir {
			word := toks[j]
			if word == "and" || word == "or" || word == "go" || word == "c" || word == "r" {
				continue
			}
			name := d.alias[word]
			category := d.cat[name]
			if category == "language" && name != "SQL" && name != "HTML" && name != "CSS" {
				return true
			}
			// "We use Go and PostgreSQL" names a language and its
			// neighboring technology. A bare letter beside a tool does not.
			if dir == 1 && i > 0 && (category == "database" || category == "framework") {
				switch toks[i-1] {
				case "use", "uses", "using":
					return true
				}
			}
			break
		}
	}
	return false
}

func init() {
	// These words are ordinary English as well as technology names.
	// They are not classifier aliases. Marking them ambiguous does not
	// change filter/tech.go, which only loads the classifier dictionary.
	for _, w := range []string{
		"ada", "julia", "elm", "hack", "carbon", "pony", "lean", "unity",
		"puppet", "chef", "salt", "crystal", "zig", "nim", "mojo", "gleam",
		"yarn", "bun", "realm", "vault", "consul", "nomad", "packer",
		"vagrant", "vim", "emacs", "zed", "sed", "awk",
	} {
		ambiguousAlias[w] = true
	}
}
