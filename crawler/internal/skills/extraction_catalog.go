package skills

import "strings"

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

// dropExtractionName removes canonical names that are ordinary English and
// would match unrelated sentences even with a context check.
var dropExtractionName = map[string]bool{
	"Make": true, "Rome": true, "Clerk": true, "age": true, "hey": true,
	"Segment": true, "Tilt": true, "Garden": true, "Ko": true, "Boundary": true,
	"Mode": true, "Evidence": true, "Hex": true, "Cursor": true,
	"CAN": true, "Matter": true, "Thread": true, "Flash": true, "Heap": true,
	"Dash": true, "Panel": true, "Plumber": true, "Cube": true, "Canal": true,
	"Vector": true, "Phantom": true, "Shuffle": true, "Atlas": true, "perf": true,
	"Bit": true, "Trunk": true, "Fleet": true, "Aqua": true, "Space": true,
	"Danger": true, "Slab": true, "Outline": true, "Sketch": true, "Principle": true,
	"Marvel": true, "black": true, "ty": true, "Vale": true, "vacuum": true,
	"Prism": true, "Infer": true, "Lens": true, "Garage": true, "ack": true,
	"Finch": true, "lima": true, "TI": true, "n8n security": true,
}

// extraSkills is the extraction vocabulary (EX-F6). It is not part of the
// classifier dictionary. Names are canonical; optional aliases follow a pipe.
// Short English words are not used as aliases. Ambiguous classifier aliases
// stay on the classifier entries and are not retargeted.
func extraSkills() []Skill {
	var buckets [][]Skill
	seen := map[string]struct{}{}
	add := func(family, block string) {
		var bucket []Skill
		for _, line := range strings.Split(block, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			name := line
			var aliases []string
			if i := strings.Index(line, "|"); i >= 0 {
				name = strings.TrimSpace(line[:i])
				for _, a := range strings.Split(line[i+1:], ";") {
					a = strings.TrimSpace(a)
					if a != "" {
						aliases = append(aliases, a)
					}
				}
			}
			if name == "" || dropExtractionName[name] {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			bucket = append(bucket, Skill{Name: name, Category: family, Aliases: aliases})
		}
		buckets = append(buckets, bucket)
	}
	add("software", softwareVocab)
	add("data", dataVocab)
	add("cloud", cloudVocab)
	add("tools", toolsVocab)
	add("chips_electronics", chipsVocab)
	add("certification", certVocab)
	// Keep the extraction vocabulary near 2,000 including the classifier list.
	const extraCap = 1900
	var out []Skill
	pos := make([]int, len(buckets))
	for len(out) < extraCap {
		added := false
		for i := range buckets {
			if pos[i] >= len(buckets[i]) {
				continue
			}
			out = append(out, buckets[i][pos[i]])
			pos[i]++
			added = true
			if len(out) >= extraCap {
				break
			}
		}
		if !added {
			break
		}
	}
	return out
}
