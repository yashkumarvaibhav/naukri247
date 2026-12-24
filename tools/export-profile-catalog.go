// CI-only exporter. Copied below crawler/ so Go's internal import boundary is respected.
// It never queries a database, extracts postings, or changes the classifier vocabulary.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	root := os.Args[1]
	rows := skills.LoadExtraction().Skills()
	sources := map[string]string{}
	paths, err := filepath.Glob(filepath.Join(root, "crawler/internal/skills/*.go"))
	must(err)
	paths = append(paths, filepath.Join(root, "crawler/internal/skills/registry.json"))
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		data, e := os.ReadFile(path)
		must(e)
		sum := sha256.Sum256(data)
		rel, e := filepath.Rel(root, path)
		must(e)
		sources[rel] = hex.EncodeToString(sum[:])
	}
	data, err := os.ReadFile(filepath.Join(root, "docs/TAXONOMY.md"))
	must(err)
	sum := sha256.Sum256(data)
	sources["docs/TAXONOMY.md"] = hex.EncodeToString(sum[:])
	roles := []map[string]any{}
	domain := "software_it"
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "## Domain `hardware_electronics`") {
			domain = "hardware_electronics"
		}
		m := regexp.MustCompile("^\\| `([a-z_]+)` \\| ([^|]+) \\|").FindStringSubmatch(line)
		if m == nil {
			continue
		}
		domains := []string{domain}
		if m[1] == "embedded_firmware" {
			domains = []string{"software_it", "hardware_electronics"}
		}
		roles = append(roles, map[string]any{"id": m[1], "name": strings.ReplaceAll(strings.TrimSpace(m[2]), " (**both domains**)", ""), "domains": domains})
	}
	out := map[string]any{"source": "crawler/internal/skills.LoadExtraction().Skills()", "sources": sources, "skills": rows, "roles": roles, "skillCount": len(rows), "roleCount": len(roles)}
	b, err := json.MarshalIndent(out, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(root, "api/src/main/resources/profile-catalog.json"), append(b, '\n'), 0644))
	fmt.Printf("Profile catalog: %d canonical skills, %d stable roles; source SHA256 recorded\n", len(rows), len(roles))
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
